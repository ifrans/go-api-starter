package main

import (
	"bytes"
	"os"
	"testing"
)

func TestGenerate(t *testing.T) {
	base := []byte(`package router
import (
    "github.com/cloudwego/hertz/pkg/route"
    // module imports
)
func registerModules(v1 *route.RouterGroup) {
    // module routes
}
`)
	t.Chdir(t.TempDir())
	for _, dir := range []string{"internal/router", "internal/data/dto/conflict"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(registry, base, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("go.mod", []byte("module example.org/check\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "../bad", "ABC", "internal", "type", "conflict"} {
		if generate(name) == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	if _, err := os.Stat("internal/module/conflict"); !os.IsNotExist(err) {
		t.Fatal("failed generation left files")
	}
	for _, name := range []string{"test_one", "test_two"} {
		if err := generate(name); err != nil {
			t.Fatal(err)
		}
		if generate(name) == nil {
			t.Fatal("existing module overwritten")
		}
	}
	data, err := os.ReadFile(registry)
	if err != nil || bytes.Count(data, []byte("example.org/check/internal/module/")) != 4 || !bytes.Contains(data, []byte("test_onerouter.RegisterRoutes(v1, test_oneservice.New())")) {
		t.Fatalf("registry: %s %v", data, err)
	}
}
