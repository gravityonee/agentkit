package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		usage()
		return 0
	}
	if args[0] == "help" {
		if len(args) > 1 {
			switch args[1] {
			case "init", "update", "diff", "doctor", "status":
				return run([]string{args[1], "--help"})
			case "list", "version":
				usage()
				return 0
			default:
				fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[1])
				usage()
				return 2
			}
		}
		usage()
		return 0
	}
	switch args[0] {
	case "version":
		fmt.Println("AgentKit " + version)
		return 0
	case "list":
		fmt.Println("Profiles: minimal, standard")
		fmt.Println("Providers: codex, claude, antigravity (or all)")
		fmt.Println("Skills (minimal): " + strings.Join(profileSkills["minimal"], ", "))
		fmt.Println("Skills (standard): " + strings.Join(profileSkills["standard"], ", "))
		return 0
	case "doctor":
		return doctor(args[1:])
	case "status":
		return status(args[1:])
	case "diff":
		return diffCmd(args[1:])
	case "update":
		return updateCmd(args[1:])
	case "init":
		return initProject(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[0])
		usage()
		return 2
	}
}

func usage() {
	fmt.Println(`AgentKit — portable project setup for AI coding agents

Usage:
  agentkit init [--provider all|codex,claude,antigravity] [--profile minimal|standard] [--target DIR] [--dry-run] [--lock] [--detect]
  agentkit update [--target DIR] [--dry-run] [--yes] [--backup]
  agentkit diff [--target DIR] [--strict] [--json]
  agentkit doctor [--target DIR] [--strict] [--json]
  agentkit status [--target DIR] [--strict] [--json]
  agentkit list
  agentkit version
  agentkit help [command]`)
}

func initProject(args []string) int {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	providerArg := flags.String("provider", "all", "all or comma-separated provider names")
	profile := flags.String("profile", "standard", "minimal or standard")
	targetArg := flags.String("target", ".", "existing project directory")
	dryRun := flags.Bool("dry-run", false, "show planned files without writing")
	withLock := flags.Bool("lock", false, "create agentkit.lock.json stub for manual upstream tool pins")
	withDetect := flags.Bool("detect", false, "append observed stack manifests/commands to newly created AGENTS.md")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "init does not accept positional arguments; use --target")
		return 2
	}
	if *profile != "minimal" && *profile != "standard" {
		fmt.Fprintln(os.Stderr, "profile must be minimal or standard")
		return 2
	}
	selected, err := parseProviders(*providerArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}
	target, err := filepath.Abs(*targetArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: target directory does not exist or is not a directory: %s\n", target)
		return 2
	}
	var stacks []detectedStack
	if *withDetect {
		stacks = detectProjectStacks(target)
	}
	fmt.Printf("AgentKit init -> %s | profile=%s | providers=%s\n", target, *profile, strings.Join(selected, ","))
	writes := 0
	for _, mf := range desiredManagedFiles(*profile, selected) {
		content, err := kit.ReadFile(mf.source)
		if err != nil {
			return reportErr(err)
		}
		if *withDetect && mf.rel == providerDest["codex"] && len(stacks) > 0 {
			content = append(append([]byte(nil), content...), []byte(formatDetectedSection(stacks))...)
		}
		created, err := writeIfMissing(filepath.Join(target, mf.rel), content, *dryRun)
		if err != nil {
			return reportErr(err)
		}
		if created {
			writes++
		}
	}
	profileBytes, err := kit.ReadFile("profiles/" + *profile + ".json")
	if err != nil {
		return reportErr(err)
	}
	var profileData struct {
		Rules []string `json:"rules"`
	}
	if err := json.Unmarshal(profileBytes, &profileData); err != nil {
		return reportErr(err)
	}
	config := projectConfig{SchemaVersion: 1, AgentKit: version, Profile: *profile, Providers: selected, Rules: profileData.Rules}
	config.Memory.Provider, config.Memory.Enabled, config.Memory.EndpointEnv, config.Memory.TokenEnv = "memora", false, "MEMORA_URL", "MEMORA_TOKEN"
	config.ParallelWork.RequiresHostDispatch, config.ParallelWork.Isolation, config.ParallelWork.FileOwnershipRequired = true, "git-worktree", true
	configBytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return reportErr(err)
	}
	configBytes = append(configBytes, '\n')
	created, err := writeIfMissing(filepath.Join(target, "agentkit.json"), configBytes, *dryRun)
	if err != nil {
		return reportErr(err)
	}
	if created {
		writes++
	}
	if *withLock {
		lockBytes, err := defaultLockFileContent()
		if err != nil {
			return reportErr(err)
		}
		created, err := writeIfMissing(filepath.Join(target, "agentkit.lock.json"), lockBytes, *dryRun)
		if err != nil {
			return reportErr(err)
		}
		if created {
			writes++
		}
	}
	if *dryRun {
		fmt.Printf("Preview complete: %d file(s) would be created; existing files were skipped.\n", writes)
	} else {
		fmt.Printf("Setup complete: %d file(s) created; existing files were skipped.\n", writes)
	}
	if cfg, state, _ := loadProjectManifest(target); state == "found" && cfg != nil {
		var missingInManifest []string
		for _, p := range selected {
			if !contains(cfg.Providers, p) {
				missingInManifest = append(missingInManifest, p)
			}
		}
		if len(missingInManifest) > 0 {
			fmt.Printf("Warning: existing agentkit.json does not list provider(s): %s (update providers in agentkit.json so status/diff/update track them)\n", strings.Join(missingInManifest, ","))
		}
	}
	if writes == 0 {
		fmt.Println("Nothing changed. Review existing files manually before updating them.")
	}
	return 0
}

func parseTargetStrictJSON(name string, args []string) (string, bool, bool, int) {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	targetArg := flags.String("target", ".", "existing project directory")
	strict := flags.Bool("strict", false, "exit with status 1 if issues or drift are detected")
	asJSON := flags.Bool("json", false, "output structured JSON")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return "", false, false, 0
		}
		return "", false, false, 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "%s does not accept positional arguments; use --target\n", name)
		return "", false, false, 2
	}
	target, err := filepath.Abs(*targetArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return "", false, false, 2
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: target directory does not exist or is not a directory: %s\n", target)
		return "", false, false, 2
	}
	return target, *strict, *asJSON, 0
}

func printJSON(v any) int {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return reportErr(err)
	}
	fmt.Println(string(b))
	return 0
}

func bumpManifestVersion(target string, newVersion string, dry bool) (bool, error) {
	path := filepath.Join(target, "agentkit.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return false, err
	}
	if _, hasPortableCore := raw["portable_core"]; hasPortableCore {
		if _, hasAgentKit := raw["agentkit"]; !hasAgentKit {
			return false, nil
		}
	}
	if cur, ok := raw["agentkit"].(string); ok && cur == newVersion {
		return false, nil
	}
	if dry {
		fmt.Printf("WOULD UPDATE manifest version: %s -> %s\n", path, newVersion)
		return true, nil
	}
	raw["agentkit"] = newVersion
	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return false, err
	}
	out = append(out, '\n')
	if err := os.WriteFile(path, out, 0o644); err != nil {
		return false, err
	}
	fmt.Printf("UPDATE manifest version: %s -> %s\n", path, newVersion)
	return true, nil
}

func doctor(args []string) int {
	target, strict, asJSON, code := parseTargetStrictJSON("doctor", args)
	if code != 0 || target == "" {
		return code
	}
	issues := 0
	gitFound := false
	if _, err := exec.LookPath("git"); err == nil {
		gitFound = true
	}
	checks := map[string][]string{"codex": {"codex"}, "claude": {"claude"}, "antigravity": {"agy", "antigravity"}}
	providerCLI := make(map[string]bool, len(providers))
	for _, provider := range providers {
		found := false
		for _, name := range checks[provider] {
			if _, err := exec.LookPath(name); err == nil {
				found = true
				break
			}
		}
		providerCLI[provider] = found
	}
	cfg, manifestState, manifestErr := loadProjectManifest(target)
	urlEnv, tokenEnv := "MEMORA_URL", "MEMORA_TOKEN"
	if cfg != nil {
		if strings.TrimSpace(cfg.Memory.EndpointEnv) != "" {
			urlEnv = cfg.Memory.EndpointEnv
		}
		if strings.TrimSpace(cfg.Memory.TokenEnv) != "" {
			tokenEnv = cfg.Memory.TokenEnv
		}
	}
	urlSet, tokenSet := os.Getenv(urlEnv) != "", os.Getenv(tokenEnv) != ""
	memoraState := "not_configured"
	switch {
	case urlSet && tokenSet:
		memoraState = "configured"
	case urlSet && !tokenSet:
		memoraState = "partial_token_missing"
		issues++
	case !urlSet && tokenSet:
		memoraState = "partial_url_missing"
		issues++
	}
	var manifestErrors []string
	versionNotice := ""
	switch manifestState {
	case "found":
		if errs := validateProjectManifest(cfg); len(errs) > 0 {
			manifestErrors = errs
			manifestState = "invalid"
			issues++
		} else if cfg.AgentKit != "" && cfg.AgentKit != version {
			versionNotice = fmt.Sprintf("manifest agentkit=%s differs from CLI version=%s", cfg.AgentKit, version)
		}
	case "invalid", "unreadable":
		if manifestErr != nil {
			manifestErrors = []string{manifestErr.Error()}
		}
		issues++
	}
	lockState, lockErr := validateLockFile(target)
	lockErrStr := ""
	if lockState != "found" && lockState != "missing" {
		if lockErr != nil {
			lockErrStr = lockErr.Error()
		}
		issues++
	}
	stacks := detectProjectStacks(target)
	var comboWarnings []string
	agentsPath := filepath.Join(target, "AGENTS.md")
	_, agentsErr := os.Stat(agentsPath)
	agentsMissing := errors.Is(agentsErr, os.ErrNotExist)
	if agentsMissing {
		for _, p := range []string{"CLAUDE.md", filepath.FromSlash(".agents/rules/agentkit.md")} {
			if info, err := os.Stat(filepath.Join(target, p)); err == nil && !info.IsDir() {
				comboWarnings = append(comboWarnings, fmt.Sprintf("%s exists but AGENTS.md is missing (broken portable core reference)", filepath.ToSlash(p)))
				issues++
			}
		}
	}
	var backupFiles []string
	checkProviders := providers
	checkProfile := "standard"
	if cfg != nil && manifestState == "found" {
		if len(cfg.Providers) > 0 {
			checkProviders = cfg.Providers
		}
		if _, ok := profileSkills[cfg.Profile]; ok {
			checkProfile = cfg.Profile
		}
	}
	for _, mf := range desiredManagedFiles(checkProfile, checkProviders) {
		bak := filepath.Join(target, mf.rel+".bak")
		if info, err := os.Stat(bak); err == nil && !info.IsDir() {
			backupFiles = append(backupFiles, filepath.ToSlash(mf.rel+".bak"))
		}
	}
	checkSkills := profileSkills[checkProfile]
	if len(checkSkills) == 0 {
		checkSkills = allSkills
	}
	for _, skill := range checkSkills {
		sharedPath := filepath.Join(target, ".agents", "skills", skill, "SKILL.md")
		claudePath := filepath.Join(target, ".claude", "skills", skill, "SKILL.md")
		sharedData, errS := os.ReadFile(sharedPath)
		claudeData, errC := os.ReadFile(claudePath)
		if errS == nil && errC == nil {
			if !bytes.Equal(normalizeLineEndings(sharedData), normalizeLineEndings(claudeData)) {
				comboWarnings = append(comboWarnings, fmt.Sprintf("skill %s differs between .agents/skills and .claude/skills", skill))
				issues++
			}
		}
	}

	if asJSON {
		type stackJSON struct {
			Name     string   `json:"name"`
			Manifest string   `json:"manifest"`
			Commands []string `json:"commands,omitempty"`
		}
		stackList := make([]stackJSON, 0, len(stacks))
		for _, s := range stacks {
			stackList = append(stackList, stackJSON{Name: s.Name, Manifest: s.Manifest, Commands: s.Commands})
		}
		report := struct {
			Version        string          `json:"version"`
			Runtime        string          `json:"runtime"`
			Target         string          `json:"target"`
			GitFound       bool            `json:"git_found"`
			ProviderCLIs   map[string]bool `json:"provider_clis"`
			Memora         struct {
				EndpointEnv string `json:"endpoint_env"`
				TokenEnv    string `json:"token_env"`
				Status      string `json:"status"`
			} `json:"memora"`
			Manifest struct {
				Status        string   `json:"status"`
				Profile       string   `json:"profile,omitempty"`
				Providers     []string `json:"providers,omitempty"`
				AgentKit      string   `json:"agentkit,omitempty"`
				Errors        []string `json:"errors,omitempty"`
				VersionNotice string   `json:"version_notice,omitempty"`
			} `json:"manifest"`
			Lockfile struct {
				Status string `json:"status"`
				Error  string `json:"error,omitempty"`
			} `json:"lockfile"`
			DetectedStacks       []stackJSON `json:"detected_stacks"`
			CrossProviderWarnings []string   `json:"cross_provider_warnings,omitempty"`
			BackupFiles          []string    `json:"backup_files,omitempty"`
			Issues               int         `json:"issues"`
		}{
			Version:               version,
			Runtime:               runtime.GOOS + "/" + runtime.GOARCH,
			Target:                target,
			GitFound:              gitFound,
			ProviderCLIs:          providerCLI,
			DetectedStacks:        stackList,
			CrossProviderWarnings: comboWarnings,
			BackupFiles:           backupFiles,
			Issues:                issues,
		}
		report.Memora.EndpointEnv = urlEnv
		report.Memora.TokenEnv = tokenEnv
		report.Memora.Status = memoraState
		report.Manifest.Status = manifestState
		if cfg != nil && manifestState == "found" {
			report.Manifest.Profile = cfg.Profile
			report.Manifest.Providers = cfg.Providers
			report.Manifest.AgentKit = cfg.AgentKit
		}
		report.Manifest.Errors = manifestErrors
		report.Manifest.VersionNotice = versionNotice
		report.Lockfile.Status = lockState
		report.Lockfile.Error = lockErrStr
		if code := printJSON(report); code != 0 {
			return code
		}
		if strict && issues > 0 {
			return 1
		}
		return 0
	}

	fmt.Println("AgentKit doctor (no credentials or environment values are printed)")
	fmt.Printf("Runtime: %s/%s (standalone binary, version %s)\n", runtime.GOOS, runtime.GOARCH, version)
	fmt.Printf("Target: %s\n", target)
	if gitFound {
		fmt.Println("Git CLI: found")
	} else {
		fmt.Println("Git CLI: not found (needed for git-worktree parallel isolation)")
	}
	for _, provider := range providers {
		found := "not found (optional)"
		if providerCLI[provider] {
			found = "found"
		}
		fmt.Printf("Provider CLI %s: %s\n", provider, found)
	}
	switch memoraState {
	case "configured":
		fmt.Printf("Memora env (%s, %s): URL and token present\n", urlEnv, tokenEnv)
	case "partial_token_missing":
		fmt.Printf("Memora env (%s, %s): partial (URL present, token missing)\n", urlEnv, tokenEnv)
	case "partial_url_missing":
		fmt.Printf("Memora env (%s, %s): partial (URL missing, token present)\n", urlEnv, tokenEnv)
	default:
		fmt.Printf("Memora env (%s, %s): not configured (optional)\n", urlEnv, tokenEnv)
	}
	switch manifestState {
	case "found":
		fmt.Printf("Project manifest: found (profile=%s, providers=%s, agentkit=%s)\n", cfg.Profile, strings.Join(cfg.Providers, ","), cfg.AgentKit)
		if versionNotice != "" {
			fmt.Printf("Version notice: %s (run agentkit diff to inspect)\n", versionNotice)
		}
	case "catalog":
		fmt.Println("Project manifest: AgentKit repository catalog detected (not an initialized project manifest)")
	case "missing":
		fmt.Println("Project manifest: not found in target directory")
	default:
		fmt.Printf("Project manifest: invalid (%s)\n", strings.Join(manifestErrors, "; "))
	}
	switch lockState {
	case "found":
		fmt.Println("Lockfile (agentkit.lock.json): valid")
	case "missing":
		fmt.Println("Lockfile (agentkit.lock.json): not present (optional)")
	default:
		fmt.Printf("Lockfile (agentkit.lock.json): invalid (%s)\n", lockErrStr)
	}
	if len(stacks) == 0 {
		fmt.Println("Detected stacks: none")
	} else {
		names := make([]string, 0, len(stacks))
		for _, s := range stacks {
			names = append(names, fmt.Sprintf("%s (%s)", s.Name, s.Manifest))
		}
		fmt.Println("Detected stacks: " + strings.Join(names, ", "))
	}
	for _, w := range comboWarnings {
		fmt.Println("Cross-provider warning: " + w)
	}
	if len(backupFiles) > 0 {
		fmt.Println("Backup files found (review and remove before committing): " + strings.Join(backupFiles, ", "))
	}
	if strict && issues > 0 {
		return 1
	}
	return 0
}

func status(args []string) int {
	target, strict, asJSON, code := parseTargetStrictJSON("status", args)
	if code != 0 || target == "" {
		return code
	}
	cfg, manifestState, _ := loadProjectManifest(target)
	selectedProviders := providers
	profile := "standard"
	if manifestState == "found" && cfg != nil {
		if len(cfg.Providers) > 0 {
			selectedProviders = cfg.Providers
		}
		if _, ok := profileSkills[cfg.Profile]; ok {
			profile = cfg.Profile
		}
	}
	paths := []string{"agentkit.json"}
	for _, mf := range desiredManagedFiles(profile, selectedProviders) {
		paths = append(paths, mf.rel)
	}
	type statusEntry struct {
		Path   string `json:"path"`
		Status string `json:"status"`
	}
	entries := make([]statusEntry, 0, len(paths))
	present := 0
	for _, name := range paths {
		full := filepath.Join(target, name)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			entries = append(entries, statusEntry{Path: filepath.ToSlash(name), Status: "ok"})
			present++
		} else {
			entries = append(entries, statusEntry{Path: filepath.ToSlash(name), Status: "missing"})
		}
	}
	if asJSON {
		report := struct {
			Target         string        `json:"target"`
			ManifestStatus string        `json:"manifest_status"`
			Profile        string        `json:"profile"`
			Providers      []string      `json:"providers"`
			Present        int           `json:"present"`
			Total          int           `json:"total"`
			Files          []statusEntry `json:"files"`
		}{
			Target:         target,
			ManifestStatus: manifestState,
			Profile:        profile,
			Providers:      selectedProviders,
			Present:        present,
			Total:          len(paths),
			Files:          entries,
		}
		if code := printJSON(report); code != 0 {
			return code
		}
		if strict && (present < len(paths) || manifestState == "invalid") {
			return 1
		}
		return 0
	}
	fmt.Printf("AgentKit files in %s:\n", target)
	if manifestState == "found" && cfg != nil {
		fmt.Printf("Manifest: profile=%s | providers=%s\n", cfg.Profile, strings.Join(cfg.Providers, ","))
	} else if manifestState == "catalog" {
		fmt.Println("Manifest: AgentKit repository catalog (showing all provider paths)")
	} else if manifestState == "invalid" {
		fmt.Println("Manifest: invalid JSON or unreadable agentkit.json")
	}
	for _, e := range entries {
		if e.Status == "ok" {
			fmt.Printf("OK      %s\n", filepath.FromSlash(e.Path))
		} else {
			fmt.Printf("MISSING %s\n", filepath.FromSlash(e.Path))
		}
	}
	fmt.Printf("%d/%d checked paths present (provider-specific paths may be intentionally absent).\n", present, len(paths))
	if strict && (present < len(paths) || manifestState == "invalid") {
		return 1
	}
	return 0
}

func diffCmd(args []string) int {
	target, strict, asJSON, code := parseTargetStrictJSON("diff", args)
	if code != 0 || target == "" {
		return code
	}
	cfg, manifestState, manifestErr := loadProjectManifest(target)
	if manifestState == "invalid" || manifestState == "unreadable" {
		fmt.Fprintf(os.Stderr, "Error: invalid agentkit.json (%v); fix manifest before running diff\n", manifestErr)
		return 1
	}
	selectedProviders := providers
	profile := "standard"
	if manifestState == "found" && cfg != nil {
		if len(cfg.Providers) > 0 {
			selectedProviders = cfg.Providers
		}
		if _, ok := profileSkills[cfg.Profile]; ok {
			profile = cfg.Profile
		}
	}
	type diffEntry struct {
		Path   string `json:"path"`
		Status string `json:"status"`
	}
	var entries []diffEntry
	identical, modified, missing := 0, 0, 0
	for _, mf := range desiredManagedFiles(profile, selectedProviders) {
		expected, err := kit.ReadFile(mf.source)
		if err != nil {
			return reportErr(err)
		}
		full := filepath.Join(target, mf.rel)
		actual, err := os.ReadFile(full)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				entries = append(entries, diffEntry{Path: filepath.ToSlash(mf.rel), Status: "missing"})
				missing++
				continue
			}
			return reportErr(err)
		}
		actualForCompare := normalizeLineEndings(actual)
		if mf.rel == providerDest["codex"] {
			actualForCompare = stripDetectedBlock(actualForCompare)
		}
		if bytes.Equal(normalizeLineEndings(expected), actualForCompare) {
			entries = append(entries, diffEntry{Path: filepath.ToSlash(mf.rel), Status: "ok"})
			identical++
		} else {
			entries = append(entries, diffEntry{Path: filepath.ToSlash(mf.rel), Status: "modified"})
			modified++
		}
	}
	if asJSON {
		report := struct {
			Target    string      `json:"target"`
			Profile   string      `json:"profile"`
			Providers []string    `json:"providers"`
			Identical int         `json:"identical"`
			Modified  int         `json:"modified"`
			Missing   int         `json:"missing"`
			Files     []diffEntry `json:"files"`
		}{
			Target:    target,
			Profile:   profile,
			Providers: selectedProviders,
			Identical: identical,
			Modified:  modified,
			Missing:   missing,
			Files:     entries,
		}
		if code := printJSON(report); code != 0 {
			return code
		}
		if strict && (modified > 0 || missing > 0) {
			return 1
		}
		return 0
	}
	fmt.Printf("AgentKit diff in %s (profile=%s, providers=%s):\n", target, profile, strings.Join(selectedProviders, ","))
	for _, e := range entries {
		switch e.Status {
		case "ok":
			fmt.Printf("OK       %s\n", filepath.FromSlash(e.Path))
		case "modified":
			fmt.Printf("MODIFIED %s\n", filepath.FromSlash(e.Path))
		default:
			fmt.Printf("MISSING  %s\n", filepath.FromSlash(e.Path))
		}
	}
	fmt.Printf("Summary: %d identical, %d modified, %d missing.\n", identical, modified, missing)
	if strict && (modified > 0 || missing > 0) {
		return 1
	}
	return 0
}

func updateCmd(args []string) int {
	flags := flag.NewFlagSet("update", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	targetArg := flags.String("target", ".", "existing project directory")
	dryRun := flags.Bool("dry-run", false, "show planned updates without writing")
	yes := flags.Bool("yes", false, "overwrite modified managed files with embedded templates")
	backup := flags.Bool("backup", true, "write a .bak copy before overwriting a modified file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "update does not accept positional arguments; use --target")
		return 2
	}
	target, err := filepath.Abs(*targetArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: target directory does not exist or is not a directory: %s\n", target)
		return 2
	}
	cfg, manifestState, manifestErr := loadProjectManifest(target)
	if manifestState == "invalid" || manifestState == "unreadable" {
		fmt.Fprintf(os.Stderr, "Error: invalid agentkit.json (%v); fix manifest before running update\n", manifestErr)
		return 1
	}
	selectedProviders := providers
	profile := "standard"
	if manifestState == "found" && cfg != nil {
		if len(cfg.Providers) > 0 {
			selectedProviders = cfg.Providers
		}
		if _, ok := profileSkills[cfg.Profile]; ok {
			profile = cfg.Profile
		}
	}
	fmt.Printf("AgentKit update -> %s (profile=%s, providers=%s)\n", target, profile, strings.Join(selectedProviders, ","))
	created, updated, skipped, identical, backups := 0, 0, 0, 0, 0
	for _, mf := range desiredManagedFiles(profile, selectedProviders) {
		expected, err := kit.ReadFile(mf.source)
		if err != nil {
			return reportErr(err)
		}
		full := filepath.Join(target, mf.rel)
		actual, err := os.ReadFile(full)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				wrote, err := writeIfMissing(full, expected, *dryRun)
				if err != nil {
					return reportErr(err)
				}
				if wrote {
					created++
				}
				continue
			}
			return reportErr(err)
		}
		actualForCompare := normalizeLineEndings(actual)
		var preservedBlock []byte
		if mf.rel == providerDest["codex"] {
			if block, ok := extractDetectedBlock(actualForCompare); ok {
				preservedBlock = block
			}
			actualForCompare = stripDetectedBlock(actualForCompare)
		}
		if bytes.Equal(normalizeLineEndings(expected), actualForCompare) {
			identical++
			continue
		}
		if !*yes {
			fmt.Printf("SKIP modified: %s (use --yes to replace)\n", full)
			skipped++
			continue
		}
		nextContent := expected
		if len(preservedBlock) > 0 {
			nextContent = append(append(bytes.TrimRight(normalizeLineEndings(expected), "\n"), '\n', '\n'), preservedBlock...)
			nextContent = append(nextContent, '\n')
		}
		if *dryRun {
			if *backup {
				fmt.Printf("WOULD BACKUP: %s.bak\n", full)
			}
			fmt.Printf("WOULD UPDATE: %s\n", full)
			updated++
			continue
		}
		if *backup {
			if err := os.WriteFile(full+".bak", actual, 0o644); err != nil {
				return reportErr(fmt.Errorf("backup %s: %w", full, err))
			}
			fmt.Printf("BACKUP: %s.bak\n", full)
			backups++
		}
		if err := os.WriteFile(full, nextContent, 0o644); err != nil {
			return reportErr(fmt.Errorf("update %s: %w", full, err))
		}
		fmt.Printf("UPDATE: %s\n", full)
		updated++
	}
	if manifestState == "found" && *yes {
		if _, err := bumpManifestVersion(target, version, *dryRun); err != nil {
			return reportErr(fmt.Errorf("update manifest version: %w", err))
		}
	}
	if *dryRun {
		fmt.Printf("Preview complete: %d would create, %d would update, %d skipped, %d identical.\n", created, updated, skipped, identical)
	} else {
		fmt.Printf("Update complete: %d created, %d updated, %d skipped, %d identical.\n", created, updated, skipped, identical)
		if backups > 0 {
			fmt.Printf("Note: %d .bak backup file(s) created; review and delete them before committing.\n", backups)
		}
	}
	return 0
}

func contains(values []string, item string) bool {
	for _, value := range values {
		if value == item {
			return true
		}
	}
	return false
}

func reportErr(err error) int {
	fmt.Fprintln(os.Stderr, "Error:", err)
	return 1
}
