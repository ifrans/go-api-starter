package config

import (
	"strings"
	"testing"
)

func TestJWTConfig(t *testing.T) {
	t.Chdir("../../..")
	t.Setenv("APP_ADDR", "127.0.0.1:8888")
	for _, secret := range []string{"", "short", strings.Repeat(" ", 32)} {
		t.Setenv("APP_JWT_SECRET", secret)
		if _, err := Load(t.Context()); err == nil {
			t.Fatal("accepted invalid JWT key")
		}
	}
	t.Setenv("APP_JWT_SECRET", strings.Repeat("k", 32))
	if _, err := Load(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestProfileAndOverrides(t *testing.T) {
	t.Chdir("../../..")
	t.Setenv("APP_ENV", "prod")
	t.Setenv("APP_LOG_FORMAT", "")
	t.Setenv("APP_LOG_LEVEL", "warn")
	t.Setenv("APP_PG_MAX_OPEN", "26")
	t.Setenv("APP_REQUEST_TIMEOUT", "2s")
	cfg, err := Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Log.Format != "json" || cfg.Log.Level != "warn" || cfg.Database.MaxOpen != 26 || cfg.Server.RequestTimeout.Seconds() != 2 || cfg.Server.Address == "" {
		t.Fatal("profile merge failed")
	}
	for key, value := range map[string]string{"APP_ENV": "../invalid", "APP_PG_MAX_OPEN": "0", "APP_REQUEST_TIMEOUT": "-1s", "APP_WRITE_TIMEOUT": "1s", "APP_LOG_FORMAT": "bad", "APP_REDIS_POOL_SIZE": "x", "APP_CACHE_TTL": "0s"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := Load(t.Context()); err == nil {
				t.Fatalf("accepted invalid %s", key)
			}
		})
	}
}
