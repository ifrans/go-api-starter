// Package cache 提供按应用、环境和业务域隔离的 JSON 缓存。
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
)

type Store struct {
	client *gredis.Redis
	prefix string
	ttl    time.Duration
}

func New(client *gredis.Redis, prefix, env string, ttl time.Duration) *Store {
	return &Store{client: client, prefix: prefix + ":" + env + ":", ttl: ttl}
}

func (s *Store) key(scope, id string) (string, error) {
	if s == nil || s.client == nil {
		return "", errors.New("cache is disabled")
	}
	if strings.TrimSpace(scope) == "" || strings.Contains(scope, ":") || strings.TrimSpace(id) == "" {
		return "", errors.New("cache requires a scope without ':' and a non-empty id")
	}
	return s.prefix + scope + ":" + id, nil
}

// Get 在键不存在时返回 false, nil。连接或解码失败时返回错误。
func (s *Store) Get(ctx context.Context, scope, id string, dst any) (bool, error) {
	key, err := s.key(scope, id)
	if err != nil {
		return false, err
	}
	v, err := s.client.Do(ctx, "GET", key)
	if err != nil {
		return false, err
	}
	if v == nil || v.IsNil() {
		return false, nil
	}
	if err := json.Unmarshal(v.Bytes(), dst); err != nil {
		return false, err
	}
	return true, nil
}

// Set 的 ttl 为零时采用默认过期时间，不写入永久键。
func (s *Store) Set(ctx context.Context, scope, id string, value any, ttl time.Duration) error {
	key, err := s.key(scope, id)
	if err != nil {
		return err
	}
	if ttl == 0 {
		ttl = s.ttl
	}
	if ttl < time.Millisecond {
		return errors.New("cache ttl must be at least 1ms")
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = s.client.Do(ctx, "SET", key, data, "PX", ttl.Milliseconds())
	return err
}

func (s *Store) Delete(ctx context.Context, scope, id string) error {
	key, err := s.key(scope, id)
	if err != nil {
		return err
	}
	_, err = s.client.Do(ctx, "DEL", key)
	return err
}
