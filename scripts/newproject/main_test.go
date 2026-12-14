package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	t.Chdir("../..")
	dir := t.TempDir()
	dest := filepath.Join(dir, "sample")
	name := "example.org/team/sample"
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(string(mod), "module "+name+"\n") {
		name += "-copy"
	}
	if err := generate("../bad", dest); err == nil {
		t.Fatal("accepted invalid module path")
	}
	if err := generate(name, dir); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("existing directory: %v", err)
	}
	if err := generate(name, dest); err != nil {
		t.Fatal(err)
	}
	registry, err := os.ReadFile(filepath.Join(dest, "internal/router/modules.go"))
	if err != nil || string(registry) != strings.ReplaceAll(emptyRegistry, "{{module}}", name) {
		t.Fatal("new project must have a clean module registry")
	}
	for path, want := range map[string]string{
		"go.mod":                         "module " + name + "\n",
		"README.md":                      "# " + name + "\n\n**简体中文** · [English](README.en.md)",
		"README.en.md":                   "# " + name + "\n\n[简体中文](README.md)",
		"AGENTS.en.md":                   "docs/collaboration.en.md",
		"docs/architecture.en.md":        "openapi.en.yaml",
		"docs/collaboration.en.md":       "collaboration.md",
		"docs/openapi.en.yaml":           "/ready:",
		"internal/data/dao/README.en.md": "docs/architecture.en.md",
		"AGENTS.md":                      "internal/router/modules.go",
		".starter-version":               ".",
		"main.go":                        name + "/internal/boot",
		"scripts/newmodule/templates/detail.tmpl": "{{.Module}}/internal/data/dto/",
	} {
		b, err := os.ReadFile(filepath.Join(dest, path))
		if err != nil || !strings.Contains(string(b), want) {
			t.Fatalf("%s: want %q, err=%v", path, want, err)
		}
	}
	for _, path := range []string{".env", "scripts/newproject", ".github/workflows/starter.yml"} {
		if _, err := os.Stat(filepath.Join(dest, path)); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("unexpected %s", path)
		}
	}
	for _, path := range []string{"Makefile", ".github/workflows/check.yml", "README.md", "README.en.md"} {
		b, err := os.ReadFile(filepath.Join(dest, path))
		if err != nil || strings.Contains(string(b), "scripts/newproject") || strings.Contains(string(b), "smoke") {
			t.Fatalf("template-only references in %s (%v)", path, err)
		}
	}
}
