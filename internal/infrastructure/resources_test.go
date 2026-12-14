package infrastructure

import (
	"crypto/rand"
	"os"
	"testing"
	"time"

	"example.com/go-api-starter/internal/boot/config"
	"example.com/go-api-starter/internal/infrastructure/cache"
)

func TestOptionalConnections(t *testing.T) {
	r, err := Open(t.Context(), config.Config{})
	if err != nil || r.Cache != nil || r.DB != nil || r.Redis != nil {
		t.Fatal("unexpected connection")
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

// 使用独立的临时测试服务。只读 PostgreSQL，缓存测试仅使用随机前缀及短期键。
func TestConnections(t *testing.T) {
	pg, redis := os.Getenv("TEST_PG_LINK"), os.Getenv("TEST_REDIS_ADDR")
	if pg == "" || redis == "" {
		t.Skip("set TEST_PG_LINK and TEST_REDIS_ADDR for integration tests")
	}
	ctx := t.Context()
	prefix := rand.Text()
	cfg := config.Config{Env: "test", PGLink: pg, RedisAddr: redis,
		Database: config.Database{MaxOpen: 4, MaxIdle: 2, MaxLifetime: time.Minute, MaxIdleTime: 30 * time.Second},
		Redis:    config.Redis{PoolSize: 4, MaxIdle: 2, Timeout: time.Second, Prefix: prefix, TTL: 15 * time.Second}}
	r, err := Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := r.Check(ctx); err != nil {
		t.Fatal(err)
	}
	db, err := r.DB.Master()
	if err != nil {
		t.Fatal(err)
	}
	if got := db.Stats().MaxOpenConnections; got != 4 {
		t.Fatalf("max open connections=%d", got)
	}
	if err := r.Cache.Set(ctx, "test", "id", 42, 0); err != nil {
		t.Fatal(err)
	}
	var got int
	if ok, err := r.Cache.Get(ctx, "test", "id", &got); err != nil || !ok || got != 42 {
		t.Fatalf("cache hit: %v %v %v", ok, err, got)
	}
	ttl, err := r.Redis.Do(ctx, "PTTL", prefix+":test:test:id")
	if err != nil || ttl.Int64() <= 0 || ttl.Int64() > 15000 {
		t.Fatalf("ttl: %v %v", ttl, err)
	}
	other := cache.New(r.Redis, prefix, "dev", time.Second)
	if ok, err := other.Get(ctx, "test", "id", &got); err != nil || ok {
		t.Fatal("cache namespaces overlap")
	}
	if err := r.Cache.Delete(ctx, "test", "id"); err != nil {
		t.Fatal(err)
	}
	if ok, err := r.Cache.Get(ctx, "test", "id", &got); err != nil || ok {
		t.Fatal("delete failed")
	}
	if err := r.Cache.Set(ctx, "test", "short", 1, 20*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if ok, err := r.Cache.Get(ctx, "test", "short", &got); err != nil || ok {
		t.Fatal("expiration failed")
	}
}
