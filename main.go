package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed templates skills profiles docs
var kit embed.FS

var providers = []string{"codex", "claude", "antigravity"}
var skills = []string{
	"agentkit-spec-first", "agentkit-parallel-work", "agentkit-memory",
	"agentkit-quality-gate", "agentkit-project-bootstrap",
}
var providerFiles = map[string]map[string]string{
	"codex":      {"templates/AGENTS.md": "AGENTS.md"},
	"claude":     {"templates/CLAUDE.md": "CLAUDE.md"},
	"antigravity": {"templates/antigravity-rule.md": ".agents/rules/agentkit.md"},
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
		fmt.Println("AgentKit 1.0.0")
		return 0
	case "list":
		fmt.Println("Profiles: minimal, standard")
		fmt.Println("Providers: codex, claude, antigravity (or all)")
		fmt.Println("Skills: " + strings.Join(skills, ", "))
		return 0
	case "doctor":
		return doctor()
	case "status":
		return status()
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
  agentkit init [--provider all|codex,claude,antigravity] [--profile minimal|standard] [--target DIR] [--dry-run]
  agentkit doctor
  agentkit status
  agentkit list
  agentkit version`)
}

func initProject(args []string) int {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	providerArg := flags.String("provider", "all", "all or comma-separated provider names")
	profile := flags.String("profile", "standard", "minimal or standard")
	targetArg := flags.String("target", ".", "existing project directory")
	dryRun := flags.Bool("dry-run", false, "show planned files without writing")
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
	for _, provider := range selected {
		for source, dest := range providerFiles[provider] {
			content, err := kit.ReadFile(source)
			if err != nil { return reportErr(err) }
			created, err := writeIfMissing(filepath.Join(target, filepath.FromSlash(dest)), content, *dryRun)
			if err != nil { return reportErr(err) }
			if created { writes++ }
		}
	}
	for _, skill := range skills {
		content, err := kit.ReadFile("skills/" + skill + "/SKILL.md")
		if err != nil { return reportErr(err) }
		paths := []string{filepath.Join(target, ".agents", "skills", skill, "SKILL.md")}
		if contains(selected, "claude") { paths = append(paths, filepath.Join(target, ".claude", "skills", skill, "SKILL.md")) }
		for _, path := range paths {
			created, err := writeIfMissing(path, content, *dryRun)
			if err != nil { return reportErr(err) }
			if created { writes++ }
		}
	}
	profileBytes, err := kit.ReadFile("profiles/" + *profile + ".json")
	if err != nil { return reportErr(err) }
	var profileData struct { Rules []string `json:"rules"` }
	if err := json.Unmarshal(profileBytes, &profileData); err != nil { return reportErr(err) }
	config := projectConfig{SchemaVersion: 1, AgentKit: "portable-starter-kit", Profile: *profile, Providers: selected, Rules: profileData.Rules}
	config.Memory.Provider, config.Memory.Enabled, config.Memory.EndpointEnv, config.Memory.TokenEnv = "memora", false, "MEMORA_URL", "MEMORA_TOKEN"
	config.ParallelWork.RequiresHostDispatch, config.ParallelWork.Isolation, config.ParallelWork.FileOwnershipRequired = true, "git-worktree", true
	configBytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil { return reportErr(err) }
	configBytes = append(configBytes, '\n')
	created, err := writeIfMissing(filepath.Join(target, "agentkit.json"), configBytes, *dryRun)
	if err != nil { return reportErr(err) }
	if created { writes++ }
	if *dryRun { fmt.Printf("Preview complete: %d file(s) would be created; existing files were skipped.\n", writes) } else { fmt.Printf("Setup complete: %d file(s) created; existing files were skipped.\n", writes) }
	if writes == 0 { fmt.Println("Nothing changed. Review existing files manually before updating them.") }
	return 0
}

func parseProviders(value string) ([]string, error) {
	if value == "all" { return append([]string(nil), providers...), nil }
	parts := strings.Split(value, ",")
	selected := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if _, ok := providerFiles[name]; !ok { return nil, fmt.Errorf("unknown provider %q; choose codex, claude, antigravity, or all", name) }
		if !seen[name] { selected = append(selected, name); seen[name] = true }
	}
	if len(selected) == 0 { return nil, errors.New("select at least one provider") }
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

func doctor() int {
	fmt.Println("AgentKit doctor (no credentials or environment values are printed)")
	fmt.Printf("Runtime: %s/%s (standalone binary)\n", runtime.GOOS, runtime.GOARCH)
	checks := map[string][]string{"codex": {"codex"}, "claude": {"claude"}, "antigravity": {"agy", "antigravity"}}
	for _, provider := range providers {
		found := "not found (optional)"
		for _, name := range checks[provider] { if _, err := exec.LookPath(name); err == nil { found = "found"; break } }
		fmt.Printf("Provider CLI %s: %s\n", provider, found)
	}
	urlSet, tokenSet := os.Getenv("MEMORA_URL") != "", os.Getenv("MEMORA_TOKEN") != ""
	if urlSet && tokenSet { fmt.Println("Memora env: URL and token present") } else { fmt.Println("Memora env: not configured (optional)") }
	if _, err := os.Stat("agentkit.json"); err == nil { fmt.Println("Project manifest: found") } else if errors.Is(err, fs.ErrNotExist) { fmt.Println("Project manifest: not found in current directory") } else { fmt.Println("Project manifest: unable to read") }
	return 0
}

func status() int {
	paths := []string{"agentkit.json", "AGENTS.md", "CLAUDE.md", ".agents/rules/agentkit.md"}
	for _, skill := range skills { paths = append(paths, filepath.Join(".agents", "skills", skill, "SKILL.md")) }
	fmt.Println("AgentKit files in current project:")
	present := 0
	for _, name := range paths {
		if info, err := os.Stat(name); err == nil && !info.IsDir() { fmt.Printf("OK      %s\n", name); present++ } else { fmt.Printf("MISSING %s\n", name) }
	}
	fmt.Printf("%d/%d checked paths present (provider-specific paths may be intentionally absent).\n", present, len(paths))
	return 0
}

func contains(values []string, item string) bool { for _, value := range values { if value == item { return true } }; return false }
func reportErr(err error) int { fmt.Fprintln(os.Stderr, "Error:", err); return 1 }
