package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type detectedStack struct {
	Name     string
	Manifest string
	Commands []string
}

func detectProjectStacks(target string) []detectedStack {
	var stacks []detectedStack
	exists := func(rel string) bool {
		info, err := os.Stat(filepath.Join(target, rel))
		return err == nil && !info.IsDir()
	}
	if exists("go.mod") {
		stacks = append(stacks, detectedStack{
			Name:     "Go",
			Manifest: "go.mod",
			Commands: []string{"go vet ./...", "go test ./..."},
		})
	}
	if exists("package.json") {
		var cmds []string
		if data, err := os.ReadFile(filepath.Join(target, "package.json")); err == nil {
			var pkg struct {
				Scripts map[string]string `json:"scripts"`
			}
			if json.Unmarshal(data, &pkg) == nil {
				for _, name := range []string{"lint", "test", "build"} {
					if _, ok := pkg.Scripts[name]; ok {
						if name == "test" {
							cmds = append(cmds, "npm test")
						} else {
							cmds = append(cmds, "npm run "+name)
						}
					}
				}
			}
		}
		stacks = append(stacks, detectedStack{
			Name:     "Node.js",
			Manifest: "package.json",
			Commands: cmds,
		})
	}
	if exists("Cargo.toml") {
		stacks = append(stacks, detectedStack{
			Name:     "Rust",
			Manifest: "Cargo.toml",
			Commands: []string{"cargo check", "cargo test"},
		})
	}
	if exists("pyproject.toml") {
		stacks = append(stacks, detectedStack{
			Name:     "Python",
			Manifest: "pyproject.toml",
		})
	} else if exists("requirements.txt") {
		stacks = append(stacks, detectedStack{
			Name:     "Python",
			Manifest: "requirements.txt",
		})
	}
	if exists("pom.xml") {
		stacks = append(stacks, detectedStack{Name: "Java (Maven)", Manifest: "pom.xml"})
	} else if exists("build.gradle") {
		stacks = append(stacks, detectedStack{Name: "JVM (Gradle)", Manifest: "build.gradle"})
	} else if exists("build.gradle.kts") {
		stacks = append(stacks, detectedStack{Name: "JVM (Gradle)", Manifest: "build.gradle.kts"})
	}
	if exists("composer.json") {
		stacks = append(stacks, detectedStack{Name: "PHP", Manifest: "composer.json"})
	}
	return stacks
}

func formatDetectedSection(stacks []detectedStack) string {
	if len(stacks) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n" + detectedStartMarker + "\n")
	b.WriteString("## Detected project commands\n")
	b.WriteString("Observed from repository manifests during `agentkit init --detect` (verify before relying on them):\n")
	for _, s := range stacks {
		if len(s.Commands) > 0 {
			fmt.Fprintf(&b, "- **%s** (`%s`): `%s`\n", s.Name, s.Manifest, strings.Join(s.Commands, "`, `"))
		} else {
			fmt.Fprintf(&b, "- **%s** (`%s`)\n", s.Name, s.Manifest)
		}
	}
	b.WriteString(detectedEndMarker + "\n")
	return b.String()
}
