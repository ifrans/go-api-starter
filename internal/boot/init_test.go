package boot

import (
	"os"
	"testing"

	"example.com/go-api-starter/internal/boot/config"
)

func TestInitLoadsEnvBeforeConfig(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir+"/manifest/config", os.DirFS("../../manifest/config")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_ADDR", "")
	if err := os.Unsetenv("APP_ADDR"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".env", []byte("APP_ENV=prod\nAPP_ADDR=127.0.0.1:9001\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Init(t.Context())
	if err != nil || cfg.Env != "test" || cfg.Server.Address != "127.0.0.1:9001" {
		t.Fatalf("address=%q, err=%v", cfg.Server.Address, err)
	}
	t.Setenv("APP_ADDR", "bad-address")
	if _, err := Init(t.Context()); err == nil {
		t.Fatal("expected invalid environment override to fail")
	}
}

func TestDefaultConfig(t *testing.T) {
	t.Chdir("../..")
	t.Setenv("APP_ADDR", "")
	cfg, err := config.Load(t.Context())
	if err != nil || cfg.Server.Address == "" {
		t.Fatalf("read manifest/config/config.yaml: address=%q, err=%v", cfg.Server.Address, err)
	}
}
