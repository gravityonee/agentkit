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
		{"update", "--target", missing},
		{"update", "positional"},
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

func TestDetectProjectStacksAndInitDetect(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkg := `{"name":"demo","scripts":{"test":"vitest","lint":"eslint ."}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte("[package]\nname='demo'\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	stacks := detectProjectStacks(dir)
	if len(stacks) != 3 {
		t.Fatalf("expected 3 detected stacks, got %+v", stacks)
	}

	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir, "--detect"})
	})
	if code != 0 {
		t.Fatalf("init --detect failed: code=%d stderr=%s", code, errOut)
	}
	agentsData, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(agentsData)
	for _, want := range []string{"## Detected project commands", "go vet ./...", "npm run lint", "npm test", "cargo test", detectedStartMarker, detectedEndMarker} {
		if !strings.Contains(text, want) {
			t.Errorf("expected AGENTS.md to contain %q, got:\n%s", want, text)
		}
	}

	// diff --strict must treat AGENTS.md with the marked detected block as identical.
	diffCode, diffOut, _ := captureOutput(t, func() int {
		return run([]string{"diff", "--target", dir, "--strict"})
	})
	if diffCode != 0 || !strings.Contains(diffOut, "OK       AGENTS.md") {
		t.Fatalf("expected clean diff after init --detect, got code=%d out:\n%s", diffCode, diffOut)
	}

	// Modify body outside the detected block -> update --yes must preserve the detected block.
	modified := strings.Replace(text, "# Agent instructions (minimal)", "# Custom header", 1)
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(modified), 0o644); err != nil {
		t.Fatal(err)
	}
	upCode, _, _ := captureOutput(t, func() int {
		return run([]string{"update", "--target", dir, "--yes", "--backup=false"})
	})
	if upCode != 0 {
		t.Fatalf("update --yes --backup=false failed: %d", upCode)
	}
	assertFileMissing(t, filepath.Join(dir, "AGENTS.md.bak"))
	updatedData, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	updatedText := string(updatedData)
	if !strings.Contains(updatedText, "# Agent instructions (minimal)") || !strings.Contains(updatedText, "go vet ./...") {
		t.Fatalf("expected update to restore template AND preserve detected block, got:\n%s", updatedText)
	}

	docCode, docOut, _ := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir})
	})
	if docCode != 0 || !strings.Contains(docOut, "Detected stacks: Go (go.mod), Node.js (package.json), Rust (Cargo.toml)") {
		t.Fatalf("expected detected stacks in doctor output, got code=%d out:\n%s", docCode, docOut)
	}
}

func TestDetectAdditionalStacks(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"pyproject.toml", "pom.xml", "composer.json"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stacks := detectProjectStacks(dir)
	if len(stacks) != 3 {
		t.Fatalf("expected 3 stacks (Python, Java, PHP), got %+v", stacks)
	}
}

func TestDoctorDeepManifestValidationAndCustomEnv(t *testing.T) {
	dir := t.TempDir()
	invalidManifest := `{"schema_version":0,"profile":"bogus","providers":["unknown"],"memory":{"endpoint_env":"CUSTOM_URL","token_env":"CUSTOM_TOKEN"}}`
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte(invalidManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CUSTOM_URL", "https://custom.invalid")
	t.Setenv("CUSTOM_TOKEN", "dummy-token-value")
	code, out, _ := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir, "--strict"})
	})
	if code != 1 {
		t.Fatalf("expected strict doctor exit 1 for invalid manifest schema, got %d out:\n%s", code, out)
	}
	if !strings.Contains(out, "Memora env (CUSTOM_URL, CUSTOM_TOKEN): URL and token present") {
		t.Fatalf("expected custom env names in output, got:\n%s", out)
	}
	if strings.Contains(out, "dummy-token-value") {
		t.Fatalf("doctor leaked custom token value! out:\n%s", out)
	}
	for _, want := range []string{"schema_version must be positive", `unknown profile "bogus"`, `unknown provider "unknown"`} {
		if !strings.Contains(out, want) {
			t.Errorf("expected doctor output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestUpdateCommand(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init failed: code=%d stderr=%s", code, errOut)
	}

	agentsPath := filepath.Join(dir, "AGENTS.md")
	skillPath := filepath.Join(dir, ".agents", "skills", "agentkit-project-bootstrap", "SKILL.md")
	if err := os.WriteFile(agentsPath, []byte("# custom\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(skillPath); err != nil {
		t.Fatal(err)
	}

	// Default update creates missing file and skips modified file.
	upCode, upOut, _ := captureOutput(t, func() int {
		return run([]string{"update", "--target", dir})
	})
	if upCode != 0 || !strings.Contains(upOut, "SKIP modified:") {
		t.Fatalf("expected update skip modified, got code=%d out:\n%s", upCode, upOut)
	}
	assertFileExists(t, skillPath)
	got, _ := os.ReadFile(agentsPath)
	if string(got) != "# custom\n" {
		t.Fatalf("modified AGENTS.md should not be overwritten without --yes")
	}

	// Dry-run with --yes does not modify or create backup.
	upCode, upOut, _ = captureOutput(t, func() int {
		return run([]string{"update", "--target", dir, "--yes", "--dry-run"})
	})
	if upCode != 0 || !strings.Contains(upOut, "WOULD BACKUP:") || !strings.Contains(upOut, "WOULD UPDATE:") {
		t.Fatalf("expected dry-run backup/update output, got code=%d out:\n%s", upCode, upOut)
	}
	assertFileMissing(t, agentsPath+".bak")

	// Update with --yes backs up and replaces modified file.
	upCode, upOut, _ = captureOutput(t, func() int {
		return run([]string{"update", "--target", dir, "--yes"})
	})
	if upCode != 0 || !strings.Contains(upOut, "BACKUP:") || !strings.Contains(upOut, "UPDATE:") {
		t.Fatalf("expected backup/update output, got code=%d out:\n%s", upCode, upOut)
	}
	bak, err := os.ReadFile(agentsPath + ".bak")
	if err != nil || string(bak) != "# custom\n" {
		t.Fatalf("expected backup with original content, got %q (err=%v)", string(bak), err)
	}
	diffCode, _, _ := captureOutput(t, func() int {
		return run([]string{"diff", "--target", dir, "--strict"})
	})
	if diffCode != 0 {
		t.Fatalf("expected clean diff after update --yes, got code=%d", diffCode)
	}
}

func TestUpdateBumpsManifestVersionPreservingCustomFields(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init failed: code=%d stderr=%s", code, errOut)
	}
	manifestPath := filepath.Join(dir, "agentkit.json")
	oldManifest := `{"schema_version":1,"agentkit":"0.0.0","profile":"minimal","providers":["codex"],"custom_note":"keep-me"}`
	if err := os.WriteFile(manifestPath, []byte(oldManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	upCode, upOut, _ := captureOutput(t, func() int {
		return run([]string{"update", "--target", dir, "--yes"})
	})
	if upCode != 0 || !strings.Contains(upOut, "UPDATE manifest version:") {
		t.Fatalf("expected manifest version bump, got code=%d out:\n%s", upCode, upOut)
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["agentkit"] != version {
		t.Fatalf("expected agentkit=%s, got %v", version, raw["agentkit"])
	}
	if raw["custom_note"] != "keep-me" {
		t.Fatalf("expected custom_note preserved, got %v", raw["custom_note"])
	}
}

func TestJSONOutputsAndHelpSubcommand(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init failed: code=%d stderr=%s", code, errOut)
	}

	for _, cmd := range []string{"doctor", "status", "diff"} {
		c, out, e := captureOutput(t, func() int {
			return run([]string{cmd, "--target", dir, "--json"})
		})
		if c != 0 {
			t.Fatalf("%s --json failed: code=%d stderr=%s", cmd, c, e)
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Fatalf("%s --json produced invalid JSON: %v\n%s", cmd, err, out)
		}
	}

	helpCode, _, helpErr := captureOutput(t, func() int {
		return run([]string{"help", "init"})
	})
	if helpCode != 0 || !strings.Contains(helpErr, "-detect") {
		t.Fatalf("expected help init to print init flags, got code=%d stderr:\n%s", helpCode, helpErr)
	}
}

func TestDoctorCrossProviderWarningAndBackupFiles(t *testing.T) {
	dir := t.TempDir()
	// CLAUDE.md present without AGENTS.md -> broken portable core reference.
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("# Claude\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md.bak"), []byte("# old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir, "--strict"})
	})
	if code != 1 {
		t.Fatalf("expected strict doctor exit 1 for broken portable core, got %d out:\n%s", code, out)
	}
	if !strings.Contains(out, "Cross-provider warning: CLAUDE.md exists but AGENTS.md is missing") {
		t.Fatalf("expected cross-provider warning, got:\n%s", out)
	}
	if !strings.Contains(out, "Backup files found") || !strings.Contains(out, "AGENTS.md.bak") {
		t.Fatalf("expected backup files warning, got:\n%s", out)
	}
}

func TestUpdateAndDiffRejectInvalidManifest(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte("{bad-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"diff", "update"} {
		code, _, errOut := captureOutput(t, func() int {
			return run([]string{cmd, "--target", dir})
		})
		if code != 1 || !strings.Contains(errOut, "invalid agentkit.json") {
			t.Fatalf("expected %s to fail on invalid manifest, got code=%d stderr=%s", cmd, code, errOut)
		}
	}
	assertFileMissing(t, filepath.Join(dir, "AGENTS.md"))
}

func TestDoctorSkillParityDriftAndInitProviderMismatch(t *testing.T) {
	dir := t.TempDir()
	// Init with codex only, then run init with claude -> warns about agentkit.json missing claude.
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "codex", "--profile", "minimal", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init codex failed: code=%d stderr=%s", code, errOut)
	}
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--provider", "claude", "--profile", "minimal", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("init claude failed: code=%d stderr=%s", code, errOut)
	}
	if !strings.Contains(out, "does not list provider(s): claude") {
		t.Fatalf("expected warning about missing claude in agentkit.json, got:\n%s", out)
	}

	// Drift between .agents/skills and .claude/skills must trigger doctor --strict failure.
	claudeSkill := filepath.Join(dir, ".claude", "skills", "agentkit-project-bootstrap", "SKILL.md")
	if err := os.WriteFile(claudeSkill, []byte("# diverged skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docCode, docOut, _ := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir, "--strict"})
	})
	if docCode != 1 || !strings.Contains(docOut, "skill agentkit-project-bootstrap differs between .agents/skills and .claude/skills") {
		t.Fatalf("expected skill parity warning with exit 1, got code=%d out:\n%s", docCode, docOut)
	}
}
