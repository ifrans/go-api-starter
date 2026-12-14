package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Server struct {
	Address         string        `yaml:"address"`
	RequestTimeout  time.Duration `yaml:"requestTimeout"`
	ReadTimeout     time.Duration `yaml:"readTimeout"`
	WriteTimeout    time.Duration `yaml:"writeTimeout"`
	ShutdownTimeout time.Duration `yaml:"shutdownTimeout"`
}

type Logging struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type Database struct {
	MaxOpen     int           `yaml:"maxOpen"`
	MaxIdle     int           `yaml:"maxIdle"`
	MaxLifetime time.Duration `yaml:"maxLifetime"`
	MaxIdleTime time.Duration `yaml:"maxIdleTime"`
}

type Redis struct {
	PoolSize int           `yaml:"poolSize"`
	MaxIdle  int           `yaml:"maxIdle"`
	Timeout  time.Duration `yaml:"timeout"`
	Prefix   string        `yaml:"prefix"`
	TTL      time.Duration `yaml:"ttl"`
}

// Config 只允许在环境变量或本地 .env 中设置连接信息和密钥。
type Config struct {
	Env           string
	Server        Server
	Log           Logging
	Database      Database
	Redis         Redis
	PGLink        string
	RedisAddr     string
	RedisPassword string
	JWTSecret     string
}

func Load(ctx context.Context) (Config, error) {
	if err := ctx.Err(); err != nil {
		return Config{}, err
	}
	env := strings.TrimSpace(os.Getenv("APP_ENV"))
	switch env {
	case "":
		env = "dev"
	case "dev", "test", "prod":
	default:
		return Config{}, errors.New("APP_ENV must be dev, test or prod")
	}
	// Decode into the same value so that profiles only replace fields they set.
	var files struct {
		Application struct {
			Server Server `yaml:"server"`
		} `yaml:"application"`
		Log      Logging  `yaml:"log"`
		Database Database `yaml:"database"`
		Redis    Redis    `yaml:"redis"`
	}
	for _, name := range []string{"config.yaml", "config." + env + ".yaml"} {
		f, err := os.Open(filepath.Join("manifest", "config", name))
		if err != nil {
			return Config{}, err
		}
		decoder := yaml.NewDecoder(f)
		decoder.KnownFields(true)
		err = decoder.Decode(&files)
		f.Close()
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	cfg := Config{
		Env:           env,
		Server:        files.Application.Server,
		Log:           files.Log,
		Database:      files.Database,
		Redis:         files.Redis,
		PGLink:        strings.TrimSpace(os.Getenv("APP_PG_LINK")),
		RedisAddr:     strings.TrimSpace(os.Getenv("APP_REDIS_ADDR")),
		RedisPassword: os.Getenv("APP_REDIS_PASSWORD"),
	}
	if secret, ok := os.LookupEnv("APP_JWT_SECRET"); ok {
		if len(strings.TrimSpace(secret)) < 32 {
			return Config{}, errors.New("APP_JWT_SECRET must contain at least 32 bytes")
		}
		cfg.JWTSecret = secret
	}
	if err := cfg.override(); err != nil {
		return Config{}, err
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) override() error {
	for key, field := range map[string]*string{
		"APP_ADDR":         &c.Server.Address,
		"APP_LOG_LEVEL":    &c.Log.Level,
		"APP_LOG_FORMAT":   &c.Log.Format,
		"APP_CACHE_PREFIX": &c.Redis.Prefix,
	} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			*field = v
		}
	}
	for key, field := range map[string]*int{
		"APP_PG_MAX_OPEN":     &c.Database.MaxOpen,
		"APP_PG_MAX_IDLE":     &c.Database.MaxIdle,
		"APP_REDIS_POOL_SIZE": &c.Redis.PoolSize,
		"APP_REDIS_MAX_IDLE":  &c.Redis.MaxIdle,
	} {
		if raw, ok := os.LookupEnv(key); ok {
			n, err := strconv.Atoi(raw)
			if err != nil {
				return fmt.Errorf("%s must be an integer", key)
			}
			*field = n
		}
	}
	for key, field := range map[string]*time.Duration{
		"APP_REQUEST_TIMEOUT":  &c.Server.RequestTimeout,
		"APP_READ_TIMEOUT":     &c.Server.ReadTimeout,
		"APP_WRITE_TIMEOUT":    &c.Server.WriteTimeout,
		"APP_SHUTDOWN_TIMEOUT": &c.Server.ShutdownTimeout,
		"APP_PG_MAX_LIFETIME":  &c.Database.MaxLifetime,
		"APP_PG_MAX_IDLE_TIME": &c.Database.MaxIdleTime,
		"APP_REDIS_TIMEOUT":    &c.Redis.Timeout,
		"APP_CACHE_TTL":        &c.Redis.TTL,
	} {
		if raw, ok := os.LookupEnv(key); ok {
			d, err := time.ParseDuration(raw)
			if err != nil {
				return fmt.Errorf("%s must be a duration (e.g. 5s)", key)
			}
			*field = d
		}
		if *field <= 0 {
			return fmt.Errorf("%s must be positive", key)
		}
	}
	return nil
}

func (c Config) validate() error {
	_, port, err := net.SplitHostPort(c.Server.Address)
	n, parseErr := strconv.Atoi(port)
	if err != nil || parseErr != nil || n < 1 || n > 65535 {
		return errors.New("invalid application.server.address (expected host:port)")
	}
	if c.Server.WriteTimeout <= c.Server.RequestTimeout {
		return errors.New("writeTimeout must exceed requestTimeout")
	}
	if c.Database.MaxIdle < 1 || c.Database.MaxIdle > c.Database.MaxOpen {
		return errors.New("database requires 1 <= maxIdle <= maxOpen")
	}
	if c.Redis.MaxIdle < 1 || c.Redis.MaxIdle > c.Redis.PoolSize {
		return errors.New("redis requires 1 <= maxIdle <= poolSize")
	}
	if c.Redis.TTL < time.Millisecond || strings.TrimSpace(c.Redis.Prefix) == "" || strings.Contains(c.Redis.Prefix, ":") {
		return errors.New("cache requires ttl >= 1ms and a non-empty prefix without ':'")
	}
	if c.Log.Format != "json" && c.Log.Format != "text" {
		return errors.New("log.format must be json or text")
	}
	var level slog.Level
	return level.UnmarshalText([]byte(c.Log.Level))
}
