package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed templates skills profiles
var kit embed.FS

// version can be overridden at build time with -ldflags "-X main.version=x.y.z".
var version = "0.0.1"

const (
	detectedStartMarker = "<!-- agentkit:detected-start -->"
	detectedEndMarker   = "<!-- agentkit:detected-end -->"
)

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
	SchemaVersion int                           `json:"schema_version"`
	AgentKit      string                        `json:"agentkit"`
	Profile       string                        `json:"profile"`
	Providers     []string                      `json:"providers"`
	Rules         []string                      `json:"rules"`
	Components    []string                      `json:"components,omitempty"`
	Environments  map[string]environmentProfile `json:"environments,omitempty"`
	Memory        struct {
		Provider    string `json:"provider"`
		Enabled     bool   `json:"enabled"`
		EndpointEnv string `json:"endpoint_env"`
		TokenEnv    string `json:"token_env"`
	} `json:"memory"`
	ParallelWork struct {
		RequiresHostDispatch  bool   `json:"requires_host_dispatch"`
		Isolation             string `json:"isolation"`
		FileOwnershipRequired bool   `json:"file_ownership_required"`
	} `json:"parallel_work"`
}

type environmentProfile struct {
	Provider   string   `json:"provider,omitempty"`
	Providers  []string `json:"providers,omitempty"`
	Components []string `json:"components,omitempty"`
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
		SchemaVersion int                `json:"schema_version"`
		Note          string             `json:"note"`
		Tools         map[string]*string `json:"tools"`
	}{
		SchemaVersion: 1,
		Note:          "Exact CLI versions observed by AgentKit after installation; skill and MCP setup may be separate.",
		Tools: map[string]*string{
			"openspec":     nil,
			"superpowers":  nil,
			"memora":       nil,
			"graphify":     nil,
			"rtk":          nil,
			"context_mode": nil,
			"ponytail":     nil,
			"anti_slop":    nil,
			"context-mode": nil,
			"playwright":   nil,
			"semgrep":      nil,
			"gitleaks":     nil,
			"trivy":        nil,
		},
	}
	b, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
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
	if dry {
		fmt.Println("WOULD WRITE:", path)
		return true, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, fmt.Errorf("create directory for %s: %w", path, err)
	}
	// O_EXCL prevents accidental replacement if another process creates this file concurrently.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		fmt.Println("SKIP existing:", path)
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("write %s: %w", path, err)
	}
	if _, err := f.Write(content); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return false, fmt.Errorf("write %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return false, fmt.Errorf("close %s: %w", path, err)
	}
	fmt.Println("WRITE:", path)
	return true, nil
}

func normalizeLineEndings(data []byte) []byte {
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

// extractDetectedBlock returns the marked project-specific detected commands block, if present.
func extractDetectedBlock(data []byte) ([]byte, bool) {
	norm := normalizeLineEndings(data)
	start := bytes.Index(norm, []byte(detectedStartMarker))
	if start < 0 {
		return nil, false
	}
	endRel := bytes.Index(norm[start:], []byte(detectedEndMarker))
	if endRel < 0 {
		return nil, false
	}
	end := start + endRel + len(detectedEndMarker)
	return norm[start:end], true
}

// stripDetectedBlock removes the marked detected commands block for clean template comparison.
func stripDetectedBlock(data []byte) []byte {
	norm := normalizeLineEndings(data)
	start := bytes.Index(norm, []byte(detectedStartMarker))
	if start < 0 {
		return norm
	}
	endRel := bytes.Index(norm[start:], []byte(detectedEndMarker))
	if endRel < 0 {
		return norm
	}
	end := start + endRel + len(detectedEndMarker)
	before := bytes.TrimRight(norm[:start], "\n")
	after := bytes.TrimLeft(norm[end:], "\n")
	if len(after) == 0 {
		return append(before, '\n')
	}
	out := make([]byte, 0, len(before)+len(after)+2)
	out = append(out, before...)
	out = append(out, '\n', '\n')
	out = append(out, after...)
	return out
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

func validateProjectManifest(cfg *projectConfig) []string {
	if cfg == nil {
		return []string{"manifest is empty"}
	}
	var errs []string
	if cfg.SchemaVersion <= 0 {
		errs = append(errs, "schema_version must be positive")
	}
	if _, ok := profileSkills[cfg.Profile]; !ok {
		errs = append(errs, fmt.Sprintf("unknown profile %q (expected minimal or standard)", cfg.Profile))
	}
	if len(cfg.Providers) == 0 {
		errs = append(errs, "providers must not be empty")
	} else {
		for _, p := range cfg.Providers {
			if _, ok := providerDest[p]; !ok {
				errs = append(errs, fmt.Sprintf("unknown provider %q", p))
			}
		}
	}
	for environment, profile := range cfg.Environments {
		switch environment {
		case "local":
			if len(profile.Providers) == 0 {
				errs = append(errs, "environments.local.providers must not be empty")
			}
			for _, provider := range profile.Providers {
				if _, ok := providerDest[provider]; !ok {
					errs = append(errs, fmt.Sprintf("unknown local provider %q", provider))
				}
			}
		case "cloud":
			if profile.Provider != "codex-cloud" {
				errs = append(errs, fmt.Sprintf("unknown cloud provider %q (expected codex-cloud)", profile.Provider))
			}
		default:
			errs = append(errs, fmt.Sprintf("unknown environment %q (expected local or cloud)", environment))
		}
		if _, err := parseComponents(strings.Join(profile.Components, ","), ""); err != nil {
			errs = append(errs, fmt.Sprintf("invalid %s components: %v", environment, err))
		}
	}
	return errs
}
