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

func TestInitEnvironmentSelectionAndProviderValidation(t *testing.T) {
	localDir := t.TempDir()
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--environment", "local", "--target", localDir, "--dry-run"})
	})
	if code != 0 || !strings.Contains(out, "environment=local") {
		t.Fatalf("expected local environment dry-run, code=%d out=%s err=%s", code, out, errOut)
	}
	assertFileMissing(t, filepath.Join(localDir, "agentkit.json"))

	cloudDir := t.TempDir()
	code, out, errOut = captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--target", cloudDir, "--dry-run"})
	})
	if code != 0 || !strings.Contains(out, "providers=codex") || !strings.Contains(out, "environment=cloud") {
		t.Fatalf("expected cloud to select Codex, code=%d out=%s err=%s", code, out, errOut)
	}
	assertFileMissing(t, filepath.Join(cloudDir, "agentkit.json"))

	invalidDir := t.TempDir()
	code, _, errOut = captureOutput(t, func() int {
		return run([]string{"init", "--environment", "moon", "--target", invalidDir, "--dry-run"})
	})
	if code != 2 || !strings.Contains(errOut, "environment must be local or cloud") {
		t.Fatalf("expected invalid environment error, code=%d err=%s", code, errOut)
	}
	assertFileMissing(t, filepath.Join(invalidDir, "agentkit.json"))

	code, _, errOut = captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--provider", "claude", "--target", invalidDir, "--dry-run"})
	})
	if code != 2 || !strings.Contains(errOut, "only Codex") {
		t.Fatalf("expected cloud provider mismatch error, code=%d err=%s", code, errOut)
	}
}

func TestInitEnvironmentProfilesShareCoreRules(t *testing.T) {
	localDir := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--environment", "local", "--provider", "claude", "--target", localDir})
	})
	if code != 0 {
		t.Fatalf("local init failed: code=%d err=%s", code, errOut)
	}

	cloudDir := t.TempDir()
	code, _, errOut = captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--target", cloudDir})
	})
	if code != 0 {
		t.Fatalf("cloud init failed: code=%d err=%s", code, errOut)
	}

	readConfig := func(dir string) projectConfig {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, "agentkit.json"))
		if err != nil {
			t.Fatal(err)
		}
		var cfg projectConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	localCfg, cloudCfg := readConfig(localDir), readConfig(cloudDir)
	if strings.Join(localCfg.Rules, ",") != strings.Join(cloudCfg.Rules, ",") {
		t.Fatalf("expected shared core rules, local=%v cloud=%v", localCfg.Rules, cloudCfg.Rules)
	}
	if strings.Join(localCfg.Environments["local"].Providers, ",") != "claude" {
		t.Fatalf("unexpected local profile: %+v", localCfg.Environments["local"])
	}
	if cloudCfg.Environments["cloud"].Provider != "codex-cloud" || len(cloudCfg.Environments["cloud"].Components) != 0 {
		t.Fatalf("unexpected cloud profile: %+v", cloudCfg.Environments["cloud"])
	}
	assertFileExists(t, filepath.Join(localDir, "CLAUDE.md"))
	assertFileExists(t, filepath.Join(cloudDir, "AGENTS.md"))
}

func TestCuratedComponentCatalogAndSupportMatrix(t *testing.T) {
	selected, err := parseComponents("", "codex-cloud")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"openspec", "graphify", "codegraph", "rtk", "context-mode", "playwright"}
	if !sameNames(selected, want) || len(selected) != len(want) {
		t.Fatalf("codex-cloud bundle = %v, want %v", selected, want)
	}
	if contains(selected, "memora") {
		t.Fatal("Memora must remain outside the curated bundle")
	}
	if contains(selected, "superpowers") {
		t.Fatal("Superpowers must remain opt-in because it overlaps the curated workflow set")
	}
	for _, scanner := range securityScanComponents {
		if contains(selected, scanner) {
			t.Errorf("security scanner %q must be opt-in", scanner)
		}
	}
	optIn, err := parseComponents("superpowers", "")
	if err != nil || len(optIn) != 1 || optIn[0] != "superpowers" {
		t.Fatalf("Superpowers should remain selectable as an opt-in component: %v, %v", optIn, err)
	}
	if got := installComponent("superpowers", true, []string{"codex"}); got.Status != "not_configured" {
		t.Fatalf("Superpowers must report provider-plugin setup separately: %+v", got)
	}
	for _, name := range selected {
		c, ok := componentCatalog[name]
		if !ok || c.manager == "" || len(c.operatingSystems) == 0 || len(c.providers) == 0 || c.prerequisite == "" {
			t.Errorf("component %q lacks install/support/prerequisite metadata: %+v", name, c)
		}
		for _, osName := range c.operatingSystems {
			if !componentSupported(c, osName, "codex") {
				t.Errorf("component %q lists OS %q but does not support Codex", name, osName)
			}
		}
	}
	if componentSupported(componentCatalog["graphify"], "windows", "claude") {
		t.Fatal("Graphify CLI must not imply a Claude integration recipe")
	}
	if componentSupportedByAny(componentCatalog["graphify"], "windows", []string{"claude", "antigravity"}) {
		t.Fatal("Graphify must remain unsupported when no selected provider has an integration recipe")
	}
	if got := installComponent("graphify", true, []string{"claude"}); got.Status != "unsupported" {
		t.Fatalf("provider-incompatible component should not be planned for install: %+v", got)
	}
	for goos, want := range map[string]string{"windows": "winget", "linux": "brew", "darwin": "brew"} {
		if got := componentManagerForOS(componentCatalog["trivy"], goos); got != want {
			t.Errorf("Trivy manager on %s = %q, want %q", goos, got, want)
		}
	}
}

func TestCloudInstallScriptIsDeterministicAndSelectionScoped(t *testing.T) {
	selected := []string{"openspec", "graphify", "codegraph", "trivy"}
	first := cloudInstallScript(selected)
	second := cloudInstallScript(selected)
	if !bytes.Equal(first, second) {
		t.Fatal("generated cloud script is not deterministic")
	}
	text := string(first)
	for _, want := range []string{"@fission-ai/openspec@latest", "uv tool install graphifyy", "@colbymchenry/codegraph@latest", "Install trivy with the supported package manager", "tools[\"openspec\"]", "tools[\"codegraph\"] = subprocess.check_output([\"codegraph\", \"--version\"]", "agentkit.lock.json"} {
		if !strings.Contains(text, want) {
			t.Errorf("generated script missing %q:\n%s", want, text)
		}
	}
	for _, absent := range []string{"playwright-cli", "semgrep", "gitleaks", "context-mode"} {
		if strings.Contains(text, absent) {
			t.Errorf("generated script included unselected component %q:\n%s", absent, text)
		}
	}
}

func TestCloudInitGeneratesScriptWithoutInstallingOnLocalHost(t *testing.T) {
	target := t.TempDir()
	managerPath := t.TempDir()
	t.Setenv("PATH", managerPath)
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--with", "openspec,graphify,trivy", "--target", target})
	})
	if code != 0 {
		t.Fatalf("cloud init failed: code=%d stderr=%s out=%s", code, errOut, out)
	}
	if strings.Contains(out, "WOULD RUN:") {
		t.Fatalf("cloud init must not run or plan local installers:\n%s", out)
	}
	scriptPath := filepath.Join(target, ".agentkit", "codex-cloud", "install.sh")
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("expected generated cloud script: %v", err)
	}
	if !strings.Contains(string(script), "@fission-ai/openspec@latest") || !strings.Contains(string(script), "uv tool install graphifyy") {
		t.Fatalf("generated cloud script does not match selected components:\n%s", script)
	}
}

func TestInitCanAddCloudProfileWithoutLosingLocalProfile(t *testing.T) {
	target := t.TempDir()
	code, _, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--environment", "local", "--provider", "codex", "--profile", "minimal", "--target", target})
	})
	if code != 0 {
		t.Fatalf("local init failed: code=%d stderr=%s", code, errOut)
	}
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--with", "openspec,graphify", "--target", target, "--dry-run"})
	})
	if code != 0 || !strings.Contains(out, "WOULD UPDATE: agentkit.json environment profile cloud") {
		t.Fatalf("expected cloud profile preview, code=%d stderr=%s out=%s", code, errOut, out)
	}
	code, _, errOut = captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--with", "openspec,graphify", "--target", target, "--yes"})
	})
	if code != 0 {
		t.Fatalf("approved cloud profile init failed: code=%d stderr=%s", code, errOut)
	}
	cfg, state, err := loadProjectManifest(target)
	if err != nil || state != "found" {
		t.Fatalf("manifest failed to load: state=%s err=%v", state, err)
	}
	if _, ok := cfg.Environments["local"]; !ok {
		t.Fatalf("local profile was lost: %+v", cfg.Environments)
	}
	if cfg.Environments["cloud"].Provider != "codex-cloud" || !sameNames(cfg.Environments["cloud"].Components, []string{"openspec", "graphify"}) {
		t.Fatalf("cloud profile was not recorded: %+v", cfg.Environments["cloud"])
	}
	if _, err := os.Stat(filepath.Join(target, "agentkit.json.bak")); err != nil {
		t.Fatalf("expected a manifest backup after approved update: %v", err)
	}
	code, out, errOut = captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--with", "openspec,graphify", "--target", target})
	})
	if code != 0 || !strings.Contains(out, "Nothing changed.") {
		t.Fatalf("repeat cloud init should be idempotent without approval: code=%d stderr=%s out=%s", code, errOut, out)
	}
}

func TestComponentDryRunPlansWithoutWritingOrRequiringManagers(t *testing.T) {
	dir := t.TempDir()
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--bundle", "codex-cloud", "--target", dir, "--dry-run"})
	})
	if code != 0 {
		t.Fatalf("dry-run failed: code=%d stderr=%s out=%s", code, errOut, out)
	}
	for _, name := range []string{"openspec", "graphify", "codegraph", "rtk", "context-mode", "playwright"} {
		if !strings.Contains(out, name) {
			t.Errorf("dry-run did not list selected component %q:\n%s", name, out)
		}
	}
	for _, name := range securityScanComponents {
		if strings.Contains(out, "COMPONENT "+name) {
			t.Errorf("curated bundle unexpectedly selected security scanner %q:\n%s", name, out)
		}
	}
	for _, name := range []string{"agentkit.json", "AGENTS.md", "agentkit.lock.json", filepath.Join(".agentkit", "codex-cloud", "install.sh")} {
		assertFileMissing(t, filepath.Join(dir, name))
	}
}

func TestSecurityScanFlagSelectsOnlyOptionalScannerSet(t *testing.T) {
	dir := t.TempDir()
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--security-scan", "--target", dir, "--dry-run"})
	})
	if code != 0 {
		t.Fatalf("security scan dry-run failed: code=%d stderr=%s out=%s", code, errOut, out)
	}
	for _, name := range securityScanComponents {
		if !strings.Contains(out, "COMPONENT "+name) {
			t.Errorf("--security-scan did not select %q:\n%s", name, out)
		}
	}
	if strings.Contains(out, "COMPONENT openspec") {
		t.Fatalf("--security-scan alone should not select the workflow bundle:\n%s", out)
	}
	assertFileMissing(t, filepath.Join(dir, "agentkit.json"))
	code, _, errOut = captureOutput(t, func() int {
		return run([]string{"init", "--environment", "cloud", "--security-scan", "--target", dir})
	})
	if code != 0 {
		t.Fatalf("security scan setup failed: code=%d stderr=%s", code, errOut)
	}
	cfg, state, err := loadProjectManifest(dir)
	if err != nil || state != "found" || !sameNames(cfg.Environments["cloud"].Components, securityScanComponents) {
		t.Fatalf("security scanner selection was not recorded: state=%s cfg=%+v err=%v", state, cfg, err)
	}
}

func TestStatusReportsComponentStatePerEnvironment(t *testing.T) {
	dir := t.TempDir()
	manifest := `{"schema_version":1,"agentkit":"test","profile":"minimal","providers":["codex"],"environments":{"local":{"providers":["antigravity"],"components":["graphify"]},"cloud":{"provider":"codex-cloud","components":["trivy"]}}}`
	if err := os.WriteFile(filepath.Join(dir, "agentkit.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := captureOutput(t, func() int {
		return run([]string{"status", "--target", dir, "--json", "--strict"})
	})
	if code != 1 {
		t.Fatalf("strict status should fail for unsupported/unconfigured components; code=%d stderr=%s out=%s", code, errOut, out)
	}
	var report struct {
		Components []componentState   `json:"components"`
		CodexCloud cloudArtifactState `json:"codex_cloud"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("invalid JSON status: %v\n%s", err, out)
	}
	if len(report.Components) != 2 {
		t.Fatalf("expected 2 environment component rows, got %+v", report.Components)
	}
	if report.Components[0].Environment != "local" || report.Components[0].Status != "unsupported" {
		t.Errorf("expected local Graphify unsupported for Antigravity, got %+v", report.Components[0])
	}
	if report.Components[1].Environment != "cloud" || report.Components[1].Status != "not_configured" {
		t.Errorf("expected cloud Trivy setup to be not_configured, got %+v", report.Components[1])
	}
	if report.CodexCloud.Status != "missing" || report.CodexCloud.Publication != "unverified" {
		t.Errorf("expected missing artifact and unverified publication, got %+v", report.CodexCloud)
	}
	doctorCode, doctorOut, doctorErr := captureOutput(t, func() int {
		return run([]string{"doctor", "--target", dir, "--json"})
	})
	if doctorCode != 0 || doctorErr != "" {
		t.Fatalf("doctor JSON failed: code=%d stderr=%s out=%s", doctorCode, doctorErr, doctorOut)
	}
	var doctorReport struct {
		Components []componentState   `json:"components"`
		CodexCloud cloudArtifactState `json:"codex_cloud"`
	}
	if err := json.Unmarshal([]byte(doctorOut), &doctorReport); err != nil {
		t.Fatalf("doctor returned invalid JSON: %v", err)
	}
	if doctorReport.CodexCloud.Publication != "unverified" || len(doctorReport.Components) != 2 || doctorReport.Components[0].Environment != "local" || doctorReport.Components[1].Environment != "cloud" {
		t.Fatalf("doctor did not report environment component states and unverified publication: %+v", doctorReport)
	}
}

func TestMemoraReadinessNeverPrintsCredentialValues(t *testing.T) {
	const endpoint = "https://memora.example.invalid/private"
	const token = "memora-test-token-must-not-appear"
	t.Setenv("MEMORA_URL", endpoint)
	t.Setenv("MEMORA_TOKEN", token)
	ready := componentStatesFor([]string{"memora"}, "local", []string{"codex"})
	if len(ready) != 1 || ready[0].Status != "ready" {
		t.Fatalf("expected Memora configured when both env vars exist, got %+v", ready)
	}
	encoded, err := json.Marshal(ready)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), endpoint) || strings.Contains(string(encoded), token) {
		t.Fatalf("Memora state exposed credential values: %s", encoded)
	}
	t.Setenv("MEMORA_TOKEN", "")
	partial := componentStatesFor([]string{"memora"}, "local", []string{"codex"})
	if len(partial) != 1 || partial[0].Status != "not_configured" {
		t.Fatalf("expected partial Memora setup to be not_configured, got %+v", partial)
	}
}

func TestSharedSecurityPolicyAndProviderReferences(t *testing.T) {
	core, err := kit.ReadFile("templates/AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	minimal, err := kit.ReadFile("templates/AGENTS.minimal.md")
	if err != nil {
		t.Fatal(err)
	}
	security, err := os.ReadFile("docs/security.md")
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"standard": string(core), "minimal": string(minimal), "security guide": string(security)} {
		for _, required := range []string{"Semgrep", "Gitleaks", "Trivy", "documentation-only", "severity", "scanner", "reason"} {
			if !strings.Contains(strings.ToLower(content), strings.ToLower(required)) {
				t.Errorf("%s security policy is missing %q", name, required)
			}
		}
	}
	for _, required := range []string{"false positive", "timed out", "Block completion"} {
		if !strings.Contains(strings.ToLower(string(security)), strings.ToLower(required)) {
			t.Errorf("security guide fixture outcomes are missing %q", required)
		}
	}
	for _, name := range []string{"templates/CLAUDE.md", "templates/antigravity-rule.md"} {
		content, err := kit.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(content), "AGENTS.md") {
			t.Errorf("provider entrypoint %s does not reference shared AGENTS.md policy", name)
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

func TestValidateProjectManifestEnvironmentProfiles(t *testing.T) {
	legacy := &projectConfig{SchemaVersion: 1, Profile: "standard", Providers: []string{"codex"}}
	if errs := validateProjectManifest(legacy); len(errs) != 0 {
		t.Fatalf("legacy manifest should remain valid, got %v", errs)
	}

	configured := &projectConfig{
		SchemaVersion: 1,
		Profile:       "standard",
		Providers:     []string{"codex"},
		Environments: map[string]environmentProfile{
			"local": {Providers: []string{"claude", "codex"}, Components: []string{"openspec", "memora"}},
			"cloud": {Provider: "codex-cloud", Components: []string{"graphify", "playwright"}},
		},
	}
	if errs := validateProjectManifest(configured); len(errs) != 0 {
		t.Fatalf("valid environment profiles rejected: %v", errs)
	}

	invalid := &projectConfig{
		SchemaVersion: 1,
		Profile:       "standard",
		Providers:     []string{"codex"},
		Environments: map[string]environmentProfile{
			"edge":  {Providers: []string{"codex"}},
			"local": {Providers: []string{"unknown"}, Components: []string{"not-a-component"}},
			"cloud": {Provider: "other-cloud"},
		},
	}
	errs := strings.Join(validateProjectManifest(invalid), "\n")
	for _, want := range []string{"unknown environment", "unknown local provider", "invalid local components", "unknown cloud provider"} {
		if !strings.Contains(errs, want) {
			t.Errorf("expected validation error %q, got:\n%s", want, errs)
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
