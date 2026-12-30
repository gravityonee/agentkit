package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureOutput(t *testing.T, fn func() int) (int, string, string) {
	t.Helper()
	origOut, origErr := os.Stdout, os.Stderr
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = outW, errW
	code := fn()
	_ = outW.Close()
	_ = errW.Close()
	os.Stdout, os.Stderr = origOut, origErr

	var outBuf, errBuf bytes.Buffer
	_, _ = io.Copy(&outBuf, outR)
	_, _ = io.Copy(&errBuf, errR)
	_ = outR.Close()
	_ = errR.Close()
	return code, outBuf.String(), errBuf.String()
}

func assertFileExists(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		t.Fatalf("expected file to exist: %s (err=%v)", path, err)
	}
}

func assertFileMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected file to be missing: %s (err=%v)", path, err)
	}
}

func TestParseProviders(t *testing.T) {
	got, err := parseProviders("ALL")
	if err != nil || len(got) != 3 {
		t.Fatalf("expected 3 providers for ALL, got %v (err=%v)", got, err)
	}
	got, err = parseProviders(" Claude , codex,claude ")
	if err != nil || strings.Join(got, ",") != "claude,codex" {
		t.Fatalf("expected claude,codex, got %v (err=%v)", got, err)
	}
	for _, bad := range []string{"", "   ", "codex,", "unknown", "codex,foo"} {
		if _, err := parseProviders(bad); err == nil {
			t.Errorf("expected error for %q, got nil", bad)
		}
	}
}

func TestInitStandardAllAndStatus(t *testing.T) {
	dir := t.TempDir()
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "all", "--profile", "standard", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init failed: code=%d stderr=%s", code, errOut)
	}
	if !strings.Contains(out, "Setup complete:") {
		t.Fatalf("unexpected stdout: %s", out)
	}
	for _, rel := range []string{"AGENTS.md", "CLAUDE.md", ".agents/rules/agentkit.md", "agentkit.json"} {
		assertFileExists(t, filepath.Join(dir, filepath.FromSlash(rel)))
	}
	for _, skill := range allSkills {
		assertFileExists(t, filepath.Join(dir, ".agents", "skills", skill, "SKILL.md"))
		assertFileExists(t, filepath.Join(dir, ".claude", "skills", skill, "SKILL.md"))
	}

	var cfg projectConfig
	data, err := os.ReadFile(filepath.Join(dir, "agentkit.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("invalid agentkit.json: %v", err)
	}
	if cfg.AgentKit != version || cfg.Profile != "standard" {
		t.Fatalf("unexpected manifest: %+v", cfg)
	}

	statusCode, statusOut, _ := captureOutput(t, func() int {
		return run([]string{"status", "--target", dir})
	})
	if statusCode != 0 {
		t.Fatalf("status failed: %d", statusCode)
	}
	if !strings.Contains(statusOut, ".claude\\skills\\agentkit-spec-first\\SKILL.md") && !strings.Contains(statusOut, ".claude/skills/agentkit-spec-first/SKILL.md") {
		t.Fatalf("expected status to include claude skills, got:\n%s", statusOut)
	}
	if strings.Contains(statusOut, "MISSING") {
		t.Fatalf("expected no missing files after standard/all init, got:\n%s", statusOut)
	}
}

func TestInitClaudeOnlyInstallsPortableCoreAGENTS(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "claude", "--profile", "standard", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init failed: code=%d stderr=%s", code, errOut)
	}
	assertFileExists(t, filepath.Join(dir, "AGENTS.md"))
	assertFileExists(t, filepath.Join(dir, "CLAUDE.md"))
	assertFileMissing(t, filepath.Join(dir, ".agents", "rules", "agentkit.md"))
	assertFileExists(t, filepath.Join(dir, ".claude", "skills", "agentkit-spec-first", "SKILL.md"))
}

func TestInitMinimalProfileInstallsSubsetOfSkills(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init failed: code=%d stderr=%s", code, errOut)
	}
	assertFileExists(t, filepath.Join(dir, "AGENTS.md"))
	agentsData, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(agentsData), "(minimal)") {
		t.Fatalf("expected minimal AGENTS.md template, got:\n%s", string(agentsData))
	}
	assertFileExists(t, filepath.Join(dir, ".agents", "skills", "agentkit-project-bootstrap", "SKILL.md"))
	assertFileMissing(t, filepath.Join(dir, ".agents", "skills", "agentkit-parallel-work", "SKILL.md"))
	assertFileMissing(t, filepath.Join(dir, ".claude", "skills", "agentkit-project-bootstrap", "SKILL.md"))
}

func TestInitWithLockAndDoctorLockValidation(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir, "--lock"})
	})
	if code != 0 {
		t.Fatalf("init --lock failed: code=%d stderr=%s", code, errOut)
	}
	lockPath := filepath.Join(dir, "agentkit.lock.json")
	assertFileExists(t, lockPath)

	docCode, docOut, _ := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir, "--strict"})
	})
	if docCode != 0 || !strings.Contains(docOut, "Lockfile (agentkit.lock.json): valid") {
		t.Fatalf("expected valid lockfile, got code=%d out=%s", docCode, docOut)
	}

	if err := os.WriteFile(lockPath, []byte(`{"schema_version":0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	docCode, docOut, _ = captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir, "--strict"})
	})
	if docCode != 1 || !strings.Contains(docOut, "Lockfile (agentkit.lock.json): invalid") {
		t.Fatalf("expected strict doctor failure for invalid lockfile, got code=%d out=%s", docCode, docOut)
	}
}

func TestDiffAndStrictStatus(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init failed: code=%d stderr=%s", code, errOut)
	}

	// Identical after init (even with CRLF line endings).
	agentsPath := filepath.Join(dir, "AGENTS.md")
	orig, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatal(err)
	}
	crlf := strings.ReplaceAll(string(orig), "\n", "\r\n")
	if err := os.WriteFile(agentsPath, []byte(crlf), 0o644); err != nil {
		t.Fatal(err)
	}
	diffCode, diffOut, _ := captureOutput(t, func() int {
		return run([]string{"diff", "--target", dir, "--strict"})
	})
	if diffCode != 0 || !strings.Contains(diffOut, "0 modified, 0 missing") {
		t.Fatalf("expected clean diff with CRLF, got code=%d out=%s", diffCode, diffOut)
	}

	// Modify AGENTS.md -> diff --strict exits 1.
	if err := os.WriteFile(agentsPath, []byte("# modified\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	diffCode, diffOut, _ = captureOutput(t, func() int {
		return run([]string{"diff", "--target", dir, "--strict"})
	})
	if diffCode != 1 || !strings.Contains(diffOut, "MODIFIED AGENTS.md") {
		t.Fatalf("expected MODIFIED AGENTS.md with exit 1, got code=%d out=%s", diffCode, diffOut)
	}

	// Remove AGENTS.md -> status --strict exits 1.
	if err := os.Remove(agentsPath); err != nil {
		t.Fatal(err)
	}
	statusCode, statusOut, _ := captureOutput(t, func() int {
		return run([]string{"status", "--target", dir, "--strict"})
	})
	if statusCode != 1 || !strings.Contains(statusOut, "MISSING AGENTS.md") {
		t.Fatalf("expected MISSING AGENTS.md with exit 1, got code=%d out=%s", statusCode, statusOut)
	}
}

func TestInitDryRunAndSkipExisting(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir, "--dry-run"})
	})
	if code != 0 || !strings.Contains(out, "WOULD WRITE:") {
		t.Fatalf("dry-run failed: code=%d out=%s", code, out)
	}
	assertFileMissing(t, filepath.Join(dir, "AGENTS.md"))

	custom := "# custom rules\n"
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir})
	})
	if code != 0 || !strings.Contains(out, "SKIP existing:") {
		t.Fatalf("expected skip message, got code=%d out=%s", code, out)
	}
	got, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil || string(got) != custom {
		t.Fatalf("existing AGENTS.md was modified: got=%q err=%v", string(got), err)
	}
}

func TestInitValidationErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	cases := [][]string{
		{"init", "--profile", "invalid"},
		{"init", "--provider", "unknown"},
		{"init", "positional"},
		{"init", "--target", missing},
		{"status", "--target", missing},
		{"doctor", "--target", missing},
		{"diff", "--target", missing},
	}
	for _, args := range cases {
		code, _, _ := captureOutput(t, func() int { return run(args) })
		if code != 2 {
			t.Errorf("expected exit 2 for %v, got %d", args, code)
		}
	}
}

func TestDoctorPartialMemoraAndInvalidManifest(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEMORA_URL", "https://example.invalid/secret-path")
	t.Setenv("MEMORA_TOKEN", "")
	code, out, _ := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("doctor returned %d", code)
	}
	if !strings.Contains(out, "partial (URL present, token missing)") {
		t.Fatalf("expected partial memora warning, got:\n%s", out)
	}
	if strings.Contains(out, "secret-path") {
		t.Fatalf("doctor leaked env value! out:\n%s", out)
	}
	if !strings.Contains(out, "Project manifest: invalid") {
		t.Fatalf("expected invalid manifest report, got:\n%s", out)
	}

	strictCode, _, _ := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir, "--strict"})
	})
	if strictCode != 1 {
		t.Fatalf("expected doctor --strict to exit 1, got %d", strictCode)
	}
}

func TestVersionMatchesConstant(t *testing.T) {
	code, out, _ := captureOutput(t, func() int {
		return run([]string{"version"})
	})
	if code != 0 || strings.TrimSpace(out) != "AgentKit "+version {
		t.Fatalf("unexpected version output: code=%d out=%q", code, out)
	}
}
