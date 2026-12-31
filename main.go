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
		fmt.Println("Bundles: codex-cloud (OpenSpec, Graphify, CodeGraph, RTK, Context Mode, Playwright)")
		fmt.Println("Environments: local, cloud (Codex Cloud)")
		fmt.Printf("Optional components on %s:\n", runtime.GOOS)
		for _, name := range []string{"openspec", "graphify", "codegraph", "rtk", "context-mode", "playwright", "semgrep", "gitleaks", "trivy", "superpowers", "memora"} {
			c := componentCatalog[name]
			status := "supported"
			if !componentSupported(c, runtime.GOOS, "codex") {
				status = "unsupported for this OS/provider"
			}
			fmt.Printf("  %-13s %-28s providers: %s; prerequisites: %s\n", name, status, strings.Join(c.providers, ","), c.prerequisite)
		}
		fmt.Println("Optional security scans: --security-scan (Semgrep, Gitleaks, Trivy) or choose individual scanners with --with.")
		fmt.Println("Skill and provider integration steps are separate; Memora is not in the bundle.")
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
  agentkit init [--environment local|cloud] [--provider all|codex,claude,antigravity] [--profile minimal|standard] [--target DIR] [--dry-run] [--lock] [--detect] [--bundle codex-cloud | --with COMPONENTS] [--security-scan]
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
	withComponents := flags.String("with", "", "install selected optional CLI components")
	bundle := flags.String("bundle", "", "install a named optional component bundle")
	securityScan := flags.Bool("security-scan", false, "also select Semgrep, Gitleaks, and Trivy")
	approve := flags.Bool("yes", false, "approve updating an existing environment profile or lock entry")
	environment := flags.String("environment", "", "select local or cloud (Codex Cloud) environment profile")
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
	envName := strings.ToLower(strings.TrimSpace(*environment))
	if envName != "" && envName != "local" && envName != "cloud" {
		fmt.Fprintln(os.Stderr, "Error: environment must be local or cloud (Codex Cloud)")
		return 2
	}
	if envName == "cloud" {
		providerExplicit := false
		flags.Visit(func(f *flag.Flag) {
			if f.Name == "provider" {
				providerExplicit = true
			}
		})
		if providerExplicit && (len(selected) != 1 || selected[0] != "codex") {
			fmt.Fprintln(os.Stderr, "Error: cloud environment currently supports only Codex; omit --provider or use --provider codex")
			return 2
		}
		selected = []string{"codex"}
	}
	components, err := parseComponents(*withComponents, *bundle)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}
	if *securityScan {
		components = mergeComponentNames(components, securityScanComponents)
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
	if envName != "" {
		if cfg, state, _ := loadProjectManifest(target); state == "found" && cfg != nil {
			wanted := environmentProfile{Providers: append([]string(nil), selected...), Components: append([]string(nil), components...)}
			if envName == "cloud" {
				wanted = environmentProfile{Provider: "codex-cloud", Components: append([]string(nil), components...)}
			}
			current, exists := cfg.Environments[envName]
			if (!exists || !sameEnvironmentProfile(current, wanted)) && !*dryRun && !*approve {
				fmt.Fprintf(os.Stderr, "Error: adding or changing the %s environment profile changes existing agentkit.json; preview with --dry-run, then rerun with --yes to approve and back up the change.\n", envName)
				return 1
			}
		} else if state == "invalid" || state == "unreadable" {
			fmt.Fprintln(os.Stderr, "Error: existing agentkit.json must be repaired before configuring an environment profile.")
			return 1
		}
	}
	if len(components) > 0 {
		if cfg, state, _ := loadProjectManifest(target); state == "found" && cfg != nil {
			existingComponents := cfg.Components
			if envName != "" {
				profile := cfg.Environments[envName]
				existingComponents = profile.Components
			}
			if envName == "" && !sameNames(existingComponents, components) {
				fmt.Fprintln(os.Stderr, "Error: existing agentkit.json has a different component selection; review and update it manually before installing components.")
				return 1
			}
		} else if state == "invalid" || state == "unreadable" {
			fmt.Fprintln(os.Stderr, "Error: existing agentkit.json must be repaired before installing optional components.")
			return 1
		}
		lockPath := filepath.Join(target, "agentkit.lock.json")
		if data, err := os.ReadFile(lockPath); err == nil {
			var lock struct {
				Tools map[string]*string `json:"tools"`
			}
			if json.Unmarshal(data, &lock) != nil {
				fmt.Fprintln(os.Stderr, "Error: existing agentkit.lock.json is invalid; repair it before installing optional components.")
				return 1
			}
			lockNeedsApproval := false
			for _, name := range components {
				if name == "memora" {
					continue
				}
				if envName == "cloud" || componentCatalog[name].manager == "manual" {
					continue
				}
				if lock.Tools[name] == nil || strings.TrimSpace(*lock.Tools[name]) == "" {
					if _, executableErr := exec.LookPath(componentCatalog[name].executable); executableErr != nil && commandAvailable(componentManager(componentCatalog[name])) {
						lockNeedsApproval = true
					}
					continue
				}
				observed := installedComponentVersion(componentCatalog[name])
				if observed == "" {
					if _, executableErr := exec.LookPath(componentCatalog[name].executable); executableErr != nil && commandAvailable(componentManager(componentCatalog[name])) {
						lockNeedsApproval = true
					}
				} else if observed != strings.TrimSpace(*lock.Tools[name]) {
					lockNeedsApproval = true
				}
			}
			if lockNeedsApproval && !*approve && !*dryRun {
				fmt.Fprintln(os.Stderr, "Error: updating existing agentkit.lock.json requires explicit approval; preview with --dry-run, then rerun with --yes.")
				return 1
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return reportErr(err)
		}
	}
	var stacks []detectedStack
	if *withDetect {
		stacks = detectProjectStacks(target)
	}
	fmt.Printf("AgentKit init -> %s | profile=%s | providers=%s", target, *profile, strings.Join(selected, ","))
	if envName != "" {
		fmt.Printf(" | environment=%s", envName)
	}
	fmt.Println()
	componentResults := make([]componentState, 0, len(components))
	componentFailures := 0
	for _, name := range components {
		var state componentState
		if envName == "cloud" {
			c := componentCatalog[name]
			if !componentSupported(c, "linux", "codex") {
				state = componentState{Name: name, Status: "unsupported", Detail: "no Codex Cloud Linux recipe; " + c.prerequisite}
			} else if c.manager == "manual" {
				state = componentState{Name: name, Status: "not_configured", Detail: "separate Codex Cloud setup required; " + c.prerequisite}
			} else {
				state = componentState{Name: name, Status: "planned", Detail: "included in generated Codex Cloud install script; not installed on this computer"}
			}
		} else {
			state = installComponent(name, *dryRun, selected)
		}
		componentResults = append(componentResults, state)
		fmt.Printf("COMPONENT %-10s %s", name, strings.ToUpper(state.Status))
		if state.Version != "" {
			fmt.Printf(" (%s)", state.Version)
		}
		if state.Detail != "" {
			fmt.Printf(" — %s", state.Detail)
		}
		fmt.Println()
		if state.Status == "failed" || state.Status == "unsupported" {
			componentFailures++
		}
	}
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
	config := projectConfig{SchemaVersion: 1, AgentKit: version, Profile: *profile, Providers: selected, Rules: profileData.Rules, Components: components}
	if envName != "" {
		config.Components = nil
		config.Environments = map[string]environmentProfile{}
		if envName == "local" {
			config.Environments["local"] = environmentProfile{Providers: append([]string(nil), selected...), Components: components}
		} else {
			config.Environments["cloud"] = environmentProfile{Provider: "codex-cloud", Components: components}
		}
	}
	config.Memory.Provider, config.Memory.Enabled, config.Memory.EndpointEnv, config.Memory.TokenEnv = "memora", false, "MEMORA_URL", "MEMORA_TOKEN"
	config.ParallelWork.RequiresHostDispatch, config.ParallelWork.Isolation, config.ParallelWork.FileOwnershipRequired = true, "git-worktree", true
	configBytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return reportErr(err)
	}
	configBytes = append(configBytes, '\n')
	manifestPath := filepath.Join(target, "agentkit.json")
	created := false
	if envName != "" {
		if existing, state, _ := loadProjectManifest(target); state == "found" && existing != nil {
			updated := *existing
			if updated.Environments == nil {
				updated.Environments = map[string]environmentProfile{}
			}
			wanted := environmentProfile{Providers: append([]string(nil), selected...), Components: append([]string(nil), components...)}
			if envName == "cloud" {
				wanted = environmentProfile{Provider: "codex-cloud", Components: append([]string(nil), components...)}
			}
			if !sameEnvironmentProfile(updated.Environments[envName], wanted) {
				updated.Environments[envName] = wanted
				merged, err := json.MarshalIndent(updated, "", "  ")
				if err != nil {
					return reportErr(err)
				}
				merged = append(merged, '\n')
				if *dryRun {
					fmt.Println("WOULD BACKUP:", manifestPath+".bak")
					fmt.Printf("WOULD UPDATE: agentkit.json environment profile %s\n", envName)
				} else {
					backupPath, err := backupAndWrite(manifestPath, merged)
					if err != nil {
						return reportErr(err)
					}
					fmt.Printf("UPDATED: agentkit.json environment profile %s (backup: %s)\n", envName, filepath.Base(backupPath))
					writes++
				}
			} else {
				fmt.Println("SKIP unchanged environment profile:", envName)
			}
		} else {
			created, err = writeIfMissing(manifestPath, configBytes, *dryRun)
			if err != nil {
				return reportErr(err)
			}
			if created {
				writes++
			}
		}
	} else {
		created, err = writeIfMissing(manifestPath, configBytes, *dryRun)
		if err != nil {
			return reportErr(err)
		}
		if created {
			writes++
		}
	}
	if *withLock || len(components) > 0 {
		lockBytes, err := defaultLockFileContent()
		if err != nil {
			return reportErr(err)
		}
		lockPath := filepath.Join(target, "agentkit.lock.json")
		if existing, readErr := os.ReadFile(lockPath); readErr == nil {
			lockBytes = existing
		} else if !errors.Is(readErr, os.ErrNotExist) {
			return reportErr(readErr)
		}
		if len(components) > 0 {
			var lock map[string]any
			if err := json.Unmarshal(lockBytes, &lock); err != nil {
				return reportErr(err)
			}
			tools, ok := lock["tools"].(map[string]any)
			if !ok {
				tools = map[string]any{}
				lock["tools"] = tools
			}
			for _, state := range componentResults {
				if state.Version != "" {
					tools[state.Name] = state.Version
				}
			}
			lockBytes, err = json.MarshalIndent(lock, "", "  ")
			if err != nil {
				return reportErr(err)
			}
			lockBytes = append(lockBytes, '\n')
		}
		created := false
		if _, statErr := os.Lstat(lockPath); errors.Is(statErr, os.ErrNotExist) {
			created, err = writeIfMissing(lockPath, lockBytes, *dryRun)
		} else if statErr != nil {
			return reportErr(statErr)
		} else if len(components) > 0 && !*dryRun {
			existing, err := os.ReadFile(lockPath)
			if err != nil {
				return reportErr(err)
			}
			if bytes.Equal(bytes.TrimSpace(existing), bytes.TrimSpace(lockBytes)) {
				fmt.Println("SKIP unchanged:", lockPath)
			} else {
				backupPath, err := backupAndWrite(lockPath, lockBytes)
				if err != nil {
					return reportErr(err)
				}
				fmt.Printf("UPDATED: %s (backup: %s)\n", lockPath, backupPath)
			}
		} else if len(components) > 0 {
			existing, err := os.ReadFile(lockPath)
			if err != nil {
				return reportErr(err)
			}
			if bytes.Equal(bytes.TrimSpace(existing), bytes.TrimSpace(lockBytes)) {
				fmt.Println("SKIP unchanged:", lockPath)
			} else {
				fmt.Println("WOULD BACKUP:", lockPath+".bak")
				fmt.Println("WOULD UPDATE:", lockPath)
			}
		}
		if err != nil {
			return reportErr(err)
		}
		if created {
			writes++
		}
	}
	if envName == "cloud" && len(components) > 0 {
		cloudScriptPath := filepath.Join(target, filepath.FromSlash(".agentkit/codex-cloud/install.sh"))
		created, err := writeIfMissing(cloudScriptPath, cloudInstallScript(components), *dryRun)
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
		if envName == "" {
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
		if envName != "" {
			if _, ok := cfg.Environments[envName]; !ok {
				fmt.Printf("Warning: existing agentkit.json does not record the %s environment profile; review it manually so status/doctor can track that environment.\n", envName)
			}
		}
	}
	if writes == 0 {
		fmt.Println("Nothing changed. Review existing files manually before updating them.")
	}
	if componentFailures > 0 {
		fmt.Printf("Setup recorded core files and supported components; %d selected component(s) need attention.\n", componentFailures)
		return 1
	}
	return 0
}

func sameNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, name := range a {
		if !contains(b, name) {
			return false
		}
	}
	return true
}

func mergeComponentNames(groups ...[]string) []string {
	var merged []string
	for _, group := range groups {
		for _, name := range group {
			if !contains(merged, name) {
				merged = append(merged, name)
			}
		}
	}
	return merged
}

func sameEnvironmentProfile(a, b environmentProfile) bool {
	return a.Provider == b.Provider && sameNames(a.Providers, b.Providers) && sameNames(a.Components, b.Components)
}

func backupAndWrite(path string, content []byte) (string, error) {
	original, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read existing %s: %w", path, err)
	}
	backupPath := path + ".bak"
	for suffix := 1; ; suffix++ {
		if _, err := os.Lstat(backupPath); errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			return "", fmt.Errorf("inspect backup path: %w", err)
		}
		backupPath = fmt.Sprintf("%s.bak.%d", path, suffix)
	}
	backup, err := os.OpenFile(backupPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", fmt.Errorf("create backup %s: %w", backupPath, err)
	}
	if _, err := backup.Write(original); err != nil {
		_ = backup.Close()
		return "", fmt.Errorf("write backup %s: %w", backupPath, err)
	}
	if err := backup.Close(); err != nil {
		return "", fmt.Errorf("close backup %s: %w", backupPath, err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return backupPath, fmt.Errorf("update %s (backup kept at %s): %w", path, backupPath, err)
	}
	return backupPath, nil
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
	selectedComponentStates := []componentState{}
	if cfg != nil {
		selectedComponentStates = manifestComponentStates(cfg)
		for _, state := range selectedComponentStates {
			if state.Status != "ready" {
				issues++
			}
		}
	}
	cloudState := cloudArtifacts(target, cfg)
	if cloudState.Status == "missing" {
		issues++
	}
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
			Version      string          `json:"version"`
			Runtime      string          `json:"runtime"`
			Target       string          `json:"target"`
			GitFound     bool            `json:"git_found"`
			ProviderCLIs map[string]bool `json:"provider_clis"`
			Memora       struct {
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
			Components            []componentState   `json:"components"`
			CodexCloud            cloudArtifactState `json:"codex_cloud"`
			DetectedStacks        []stackJSON        `json:"detected_stacks"`
			CrossProviderWarnings []string           `json:"cross_provider_warnings,omitempty"`
			BackupFiles           []string           `json:"backup_files,omitempty"`
			Issues                int                `json:"issues"`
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
		report.Components = selectedComponentStates
		report.CodexCloud = cloudState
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
	for _, state := range selectedComponentStates {
		fmt.Printf("Component %-10s %s", state.Name, strings.ToUpper(state.Status))
		if state.Environment != "" && state.Environment != "default" {
			fmt.Printf(" [%s]", state.Environment)
		}
		if state.Version != "" {
			fmt.Printf(" (%s)", state.Version)
		}
		if state.Detail != "" {
			fmt.Printf(" — %s", state.Detail)
		}
		fmt.Println()
	}
	if cloudState.Status != "not_selected" {
		fmt.Printf("Codex Cloud artifacts: %s; publication: %s\n", cloudState.Status, cloudState.Publication)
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
	componentReport := []componentState{}
	componentIssues := 0
	if cfg != nil {
		componentReport = manifestComponentStates(cfg)
		for _, state := range componentReport {
			if state.Status != "ready" {
				componentIssues++
			}
		}
	}
	cloudState := cloudArtifacts(target, cfg)
	if cloudState.Status == "missing" {
		componentIssues++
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
			Target         string             `json:"target"`
			ManifestStatus string             `json:"manifest_status"`
			Profile        string             `json:"profile"`
			Providers      []string           `json:"providers"`
			Present        int                `json:"present"`
			Total          int                `json:"total"`
			Files          []statusEntry      `json:"files"`
			Components     []componentState   `json:"components"`
			CodexCloud     cloudArtifactState `json:"codex_cloud"`
		}{
			Target:         target,
			ManifestStatus: manifestState,
			Profile:        profile,
			Providers:      selectedProviders,
			Present:        present,
			Total:          len(paths),
			Files:          entries,
			Components:     componentReport,
			CodexCloud:     cloudState,
		}
		if code := printJSON(report); code != 0 {
			return code
		}
		if strict && (present < len(paths) || manifestState == "invalid" || componentIssues > 0) {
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
	for _, c := range componentReport {
		fmt.Printf("COMPONENT %-10s %s", c.Name, strings.ToUpper(c.Status))
		if c.Environment != "" && c.Environment != "default" {
			fmt.Printf(" [%s]", c.Environment)
		}
		if c.Version != "" {
			fmt.Printf(" (%s)", c.Version)
		}
		if c.Detail != "" {
			fmt.Printf(" — %s", c.Detail)
		}
		fmt.Println()
	}
	if cloudState.Status != "not_selected" {
		fmt.Printf("Codex Cloud artifacts: %s; publication: %s\n", cloudState.Status, cloudState.Publication)
	}
	fmt.Printf("%d/%d checked paths present (provider-specific paths may be intentionally absent).\n", present, len(paths))
	if strict && (present < len(paths) || manifestState == "invalid" || componentIssues > 0) {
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
