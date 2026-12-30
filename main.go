package main

import (
	"bytes"
	"embed"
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

//go:embed templates skills profiles
var kit embed.FS

// version can be overridden at build time with -ldflags "-X main.version=x.y.z".
var version = "0.0.1"

var providers = []string{"codex", "claude", "antigravity"}
var allSkills = []string{
	"agentkit-spec-first", "agentkit-parallel-work", "agentkit-memory",
	"agentkit-quality-gate", "agentkit-project-bootstrap",
}
var profileSkills = map[string][]string{
	"minimal":  {"agentkit-project-bootstrap"},
	"standard": allSkills,
}
var providerDest = map[string]string{
	"codex":       "AGENTS.md",
	"claude":      "CLAUDE.md",
	"antigravity": ".agents/rules/agentkit.md",
}
var providerSource = map[string]string{
	"codex":       "templates/AGENTS.md",
	"claude":      "templates/CLAUDE.md",
	"antigravity": "templates/antigravity-rule.md",
}

type projectConfig struct {
	SchemaVersion int      `json:"schema_version"`
	AgentKit      string   `json:"agentkit"`
	Profile       string   `json:"profile"`
	Providers     []string `json:"providers"`
	Rules         []string `json:"rules"`
	Memory        struct {
		Provider   string `json:"provider"`
		Enabled    bool   `json:"enabled"`
		EndpointEnv string `json:"endpoint_env"`
		TokenEnv   string `json:"token_env"`
	} `json:"memory"`
	ParallelWork struct {
		RequiresHostDispatch bool   `json:"requires_host_dispatch"`
		Isolation            string `json:"isolation"`
		FileOwnershipRequired bool  `json:"file_ownership_required"`
	} `json:"parallel_work"`
}

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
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
  agentkit init [--provider all|codex,claude,antigravity] [--profile minimal|standard] [--target DIR] [--dry-run] [--lock]
  agentkit diff [--target DIR] [--strict]
  agentkit doctor [--target DIR] [--strict]
  agentkit status [--target DIR] [--strict]
  agentkit list
  agentkit version`)
}

type managedFile struct {
	rel    string
	source string
}

func codexTemplate(profile string) string {
	if profile == "minimal" {
		return "templates/AGENTS.minimal.md"
	}
	return "templates/AGENTS.md"
}

func desiredManagedFiles(profile string, selected []string) []managedFile {
	files := []managedFile{{rel: providerDest["codex"], source: codexTemplate(profile)}}
	for _, provider := range selected {
		if provider == "codex" {
			continue
		}
		if dest, ok := providerDest[provider]; ok {
			files = append(files, managedFile{rel: filepath.FromSlash(dest), source: providerSource[provider]})
		}
	}
	selectedSkills := profileSkills[profile]
	if len(selectedSkills) == 0 {
		selectedSkills = allSkills
	}
	for _, skill := range selectedSkills {
		source := "skills/" + skill + "/SKILL.md"
		files = append(files, managedFile{
			rel:    filepath.Join(".agents", "skills", skill, "SKILL.md"),
			source: source,
		})
		if contains(selected, "claude") {
			files = append(files, managedFile{
				rel:    filepath.Join(".claude", "skills", skill, "SKILL.md"),
				source: source,
			})
		}
	}
	return files
}

func defaultLockFileContent() ([]byte, error) {
	lock := struct {
		SchemaVersion int               `json:"schema_version"`
		Note          string            `json:"note"`
		Tools         map[string]*string `json:"tools"`
	}{
		SchemaVersion: 1,
		Note:          "Optional upstream tool pins. Fill exact versions after choosing project-compatible releases; AgentKit does not download tools.",
		Tools: map[string]*string{
			"openspec":     nil,
			"superpowers":  nil,
			"memora":       nil,
			"graphify":     nil,
			"rtk":          nil,
			"context_mode": nil,
			"ponytail":     nil,
			"anti_slop":    nil,
		},
	}
	b, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func initProject(args []string) int {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	providerArg := flags.String("provider", "all", "all or comma-separated provider names")
	profile := flags.String("profile", "standard", "minimal or standard")
	targetArg := flags.String("target", ".", "existing project directory")
	dryRun := flags.Bool("dry-run", false, "show planned files without writing")
	withLock := flags.Bool("lock", false, "create agentkit.lock.json stub for manual upstream tool pins")
	if err := flags.Parse(args); err != nil {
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
	fmt.Printf("AgentKit init -> %s | profile=%s | providers=%s\n", target, *profile, strings.Join(selected, ","))
	writes := 0
	for _, mf := range desiredManagedFiles(*profile, selected) {
		content, err := kit.ReadFile(mf.source)
		if err != nil { return reportErr(err) }
		created, err := writeIfMissing(filepath.Join(target, mf.rel), content, *dryRun)
		if err != nil { return reportErr(err) }
		if created { writes++ }
	}
	profileBytes, err := kit.ReadFile("profiles/" + *profile + ".json")
	if err != nil { return reportErr(err) }
	var profileData struct { Rules []string `json:"rules"` }
	if err := json.Unmarshal(profileBytes, &profileData); err != nil { return reportErr(err) }
	config := projectConfig{SchemaVersion: 1, AgentKit: version, Profile: *profile, Providers: selected, Rules: profileData.Rules}
	config.Memory.Provider, config.Memory.Enabled, config.Memory.EndpointEnv, config.Memory.TokenEnv = "memora", false, "MEMORA_URL", "MEMORA_TOKEN"
	config.ParallelWork.RequiresHostDispatch, config.ParallelWork.Isolation, config.ParallelWork.FileOwnershipRequired = true, "git-worktree", true
	configBytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil { return reportErr(err) }
	configBytes = append(configBytes, '\n')
	created, err := writeIfMissing(filepath.Join(target, "agentkit.json"), configBytes, *dryRun)
	if err != nil { return reportErr(err) }
	if created { writes++ }
	if *withLock {
		lockBytes, err := defaultLockFileContent()
		if err != nil { return reportErr(err) }
		created, err := writeIfMissing(filepath.Join(target, "agentkit.lock.json"), lockBytes, *dryRun)
		if err != nil { return reportErr(err) }
		if created { writes++ }
	}
	if *dryRun { fmt.Printf("Preview complete: %d file(s) would be created; existing files were skipped.\n", writes) } else { fmt.Printf("Setup complete: %d file(s) created; existing files were skipped.\n", writes) }
	if writes == 0 { fmt.Println("Nothing changed. Review existing files manually before updating them.") }
	return 0
}

func parseProviders(value string) ([]string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return nil, errors.New("select at least one provider")
	}
	if trimmed == "all" {
		return append([]string(nil), providers...), nil
	}
	parts := strings.Split(trimmed, ",")
	selected := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" {
			return nil, fmt.Errorf("empty provider entry in %q; choose codex, claude, antigravity, or all", value)
		}
		if _, ok := providerDest[name]; !ok {
			return nil, fmt.Errorf("unknown provider %q; choose codex, claude, antigravity, or all", name)
		}
		if !seen[name] {
			selected = append(selected, name)
			seen[name] = true
		}
	}
	if len(selected) == 0 {
		return nil, errors.New("select at least one provider")
	}
	return selected, nil
}

func writeIfMissing(path string, content []byte, dry bool) (bool, error) {
	if _, err := os.Lstat(path); err == nil {
		fmt.Println("SKIP existing:", path)
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("inspect %s: %w", path, err)
	}
	if dry { fmt.Println("WOULD WRITE:", path); return true, nil }
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { return false, fmt.Errorf("create directory for %s: %w", path, err) }
	// O_EXCL prevents accidental replacement if another process creates this file concurrently.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) { fmt.Println("SKIP existing:", path); return false, nil }
	if err != nil { return false, fmt.Errorf("write %s: %w", path, err) }
	if _, err := f.Write(content); err != nil { _ = f.Close(); _ = os.Remove(path); return false, fmt.Errorf("write %s: %w", path, err) }
	if err := f.Close(); err != nil { _ = os.Remove(path); return false, fmt.Errorf("close %s: %w", path, err) }
	fmt.Println("WRITE:", path)
	return true, nil
}

func parseTargetAndStrict(name string, args []string) (string, bool, int) {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	targetArg := flags.String("target", ".", "existing project directory")
	strict := flags.Bool("strict", false, "exit with status 1 if issues or drift are detected")
	if err := flags.Parse(args); err != nil {
		return "", false, 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "%s does not accept positional arguments; use --target\n", name)
		return "", false, 2
	}
	target, err := filepath.Abs(*targetArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return "", false, 2
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: target directory does not exist or is not a directory: %s\n", target)
		return "", false, 2
	}
	return target, *strict, 0
}

func validateLockFile(target string) (string, error) {
	path := filepath.Join(target, "agentkit.lock.json")
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "missing", nil
		}
		return "unreadable", err
	}
	if info.IsDir() {
		return "invalid", errors.New("agentkit.lock.json is a directory")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "unreadable", err
	}
	var obj struct {
		SchemaVersion int                `json:"schema_version"`
		Tools         map[string]*string `json:"tools"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "invalid", fmt.Errorf("invalid JSON: %w", err)
	}
	if obj.SchemaVersion <= 0 {
		return "invalid", errors.New("schema_version must be positive")
	}
	return "found", nil
}

func normalizeLineEndings(data []byte) []byte {
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

func loadProjectManifest(target string) (*projectConfig, string, error) {
	path := filepath.Join(target, "agentkit.json")
	info, err := os.Stat(path)
	if err != nil {
		return nil, "missing", err
	}
	if info.IsDir() {
		return nil, "invalid", errors.New("agentkit.json is a directory")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "unreadable", err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, "invalid", fmt.Errorf("invalid JSON: %w", err)
	}
	var cfg projectConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, "invalid", err
	}
	// Distinguish a starter-kit catalog manifest from an initialized project config.
	if _, hasPortableCore := raw["portable_core"]; hasPortableCore && cfg.AgentKit == "" {
		return nil, "catalog", nil
	}
	return &cfg, "found", nil
}

func doctor(args []string) int {
	target, strict, code := parseTargetAndStrict("doctor", args)
	if code != 0 {
		return code
	}
	issues := 0
	fmt.Println("AgentKit doctor (no credentials or environment values are printed)")
	fmt.Printf("Runtime: %s/%s (standalone binary, version %s)\n", runtime.GOOS, runtime.GOARCH, version)
	fmt.Printf("Target: %s\n", target)
	if _, err := exec.LookPath("git"); err == nil {
		fmt.Println("Git CLI: found")
	} else {
		fmt.Println("Git CLI: not found (needed for git-worktree parallel isolation)")
	}
	checks := map[string][]string{"codex": {"codex"}, "claude": {"claude"}, "antigravity": {"agy", "antigravity"}}
	for _, provider := range providers {
		found := "not found (optional)"
		for _, name := range checks[provider] {
			if _, err := exec.LookPath(name); err == nil {
				found = "found"
				break
			}
		}
		fmt.Printf("Provider CLI %s: %s\n", provider, found)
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
	switch {
	case urlSet && tokenSet:
		fmt.Printf("Memora env (%s, %s): URL and token present\n", urlEnv, tokenEnv)
	case urlSet && !tokenSet:
		fmt.Printf("Memora env (%s, %s): partial (URL present, token missing)\n", urlEnv, tokenEnv)
		issues++
	case !urlSet && tokenSet:
		fmt.Printf("Memora env (%s, %s): partial (URL missing, token present)\n", urlEnv, tokenEnv)
		issues++
	default:
		fmt.Printf("Memora env (%s, %s): not configured (optional)\n", urlEnv, tokenEnv)
	}
	switch manifestState {
	case "found":
		fmt.Printf("Project manifest: found (profile=%s, providers=%s)\n", cfg.Profile, strings.Join(cfg.Providers, ","))
	case "catalog":
		fmt.Println("Project manifest: AgentKit repository catalog detected (not an initialized project manifest)")
	case "missing":
		fmt.Println("Project manifest: not found in target directory")
	default:
		fmt.Printf("Project manifest: invalid (%v)\n", manifestErr)
		issues++
	}
	lockState, lockErr := validateLockFile(target)
	switch lockState {
	case "found":
		fmt.Println("Lockfile (agentkit.lock.json): valid")
	case "missing":
		fmt.Println("Lockfile (agentkit.lock.json): not present (optional)")
	default:
		fmt.Printf("Lockfile (agentkit.lock.json): invalid (%v)\n", lockErr)
		issues++
	}
	if strict && issues > 0 {
		return 1
	}
	return 0
}

func status(args []string) int {
	target, strict, code := parseTargetAndStrict("status", args)
	if code != 0 {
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
	fmt.Printf("AgentKit files in %s:\n", target)
	if manifestState == "found" && cfg != nil {
		fmt.Printf("Manifest: profile=%s | providers=%s\n", cfg.Profile, strings.Join(cfg.Providers, ","))
	} else if manifestState == "catalog" {
		fmt.Println("Manifest: AgentKit repository catalog (showing all provider paths)")
	} else if manifestState == "invalid" {
		fmt.Println("Manifest: invalid JSON or unreadable agentkit.json")
	}
	present := 0
	for _, name := range paths {
		full := filepath.Join(target, name)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			fmt.Printf("OK      %s\n", name)
			present++
		} else {
			fmt.Printf("MISSING %s\n", name)
		}
	}
	fmt.Printf("%d/%d checked paths present (provider-specific paths may be intentionally absent).\n", present, len(paths))
	if strict && (present < len(paths) || manifestState == "invalid") {
		return 1
	}
	return 0
}

func diffCmd(args []string) int {
	target, strict, code := parseTargetAndStrict("diff", args)
	if code != 0 {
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
	fmt.Printf("AgentKit diff in %s (profile=%s, providers=%s):\n", target, profile, strings.Join(selectedProviders, ","))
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
				fmt.Printf("MISSING  %s\n", mf.rel)
				missing++
				continue
			}
			return reportErr(err)
		}
		if bytes.Equal(normalizeLineEndings(expected), normalizeLineEndings(actual)) {
			fmt.Printf("OK       %s\n", mf.rel)
			identical++
		} else {
			fmt.Printf("MODIFIED %s\n", mf.rel)
			modified++
		}
	}
	fmt.Printf("Summary: %d identical, %d modified, %d missing.\n", identical, modified, missing)
	if strict && (modified > 0 || missing > 0) {
		return 1
	}
	return 0
}

func contains(values []string, item string) bool { for _, value := range values { if value == item { return true } }; return false }
func reportErr(err error) int { fmt.Fprintln(os.Stderr, "Error:", err); return 1 }
