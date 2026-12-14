// Package infrastructure manages the lifetime of optional connections.
package infrastructure

import (
	"context"
	"errors"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"

	"example.com/go-api-starter/internal/boot/config"
	"example.com/go-api-starter/internal/infrastructure/cache"
)

type Resources struct {
	DB    gdb.DB
	Redis *gredis.Redis
	Cache *cache.Store
}

// Open 仅在服务启动时调用。显式配置的连接不可用时停止启动。
func Open(ctx context.Context, cfg config.Config) (Resources, error) {
	var r Resources
	if cfg.PGLink != "" {
		// 保持默认分组与 GoFrame 生成的 DAO 共用同一连接池。
		node := gdb.ConfigNode{
			Link: cfg.PGLink, Type: "pgsql",
			MaxOpenConnCount: cfg.Database.MaxOpen,
			MaxIdleConnCount: cfg.Database.MaxIdle,
			MaxConnLifeTime:  cfg.Database.MaxLifetime,
			MaxIdleConnTime:  cfg.Database.MaxIdleTime,
		}
		if err := gdb.SetConfigGroup("default", gdb.ConfigGroup{node}); err != nil {
			return Resources{}, errors.New("invalid APP_PG_LINK")
		}
		db, err := gdb.Instance("default")
		if err != nil {
			return Resources{}, errors.New("cannot initialize PostgreSQL")
		}
		r.DB = db
	}
	if cfg.RedisAddr != "" {
		timeout := cfg.Redis.Timeout
		client, err := gredis.New(&gredis.Config{
			Address:      cfg.RedisAddr,
			Pass:         cfg.RedisPassword,
			MaxActive:    cfg.Redis.PoolSize,
			MaxIdle:      cfg.Redis.MaxIdle,
			DialTimeout:  timeout,
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
			WaitTimeout:  timeout,
		})
		if err != nil {
			r.Close()
			return Resources{}, errors.New("cannot initialize Redis")
		}
		r.Redis = client
		r.Cache = cache.New(client, cfg.Redis.Prefix, cfg.Env, cfg.Redis.TTL)
	}
	if err := r.Check(ctx); err != nil {
		r.Close()
		return Resources{}, err
	}
	return r, nil
}

func (r Resources) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if r.DB != nil {
		if _, err := r.DB.GetValue(ctx, "SELECT 1"); err != nil {
			return errors.New("PostgreSQL unavailable")
		}
	}
	if r.Redis != nil {
		if _, err := r.Redis.Do(ctx, "PING"); err != nil {
			return errors.New("Redis unavailable")
		}
	}
	return nil
}

func (r Resources) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var errs []error
	if r.Redis != nil {
		errs = append(errs, r.Redis.Close(ctx))
	}
	if r.DB != nil {
		errs = append(errs, r.DB.Close(ctx))
	}
	return errors.Join(errs...)
}
