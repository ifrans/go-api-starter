package logger

import (
	"context"
	"io"
	"log/slog"

	"github.com/cloudwego/hertz/pkg/common/hlog"

	"example.com/go-api-starter/internal/boot/config"
)

func New(out io.Writer, cfg config.Logging, env string) *slog.Logger {
	var level slog.Level
	// 配置加载已校验日志级别。零值配置使用 info。
	if cfg.Level != "" {
		_ = level.UnmarshalText([]byte(cfg.Level))
	}
	options := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if cfg.Format == "json" {
		handler = slog.NewJSONHandler(out, options)
	} else {
		handler = slog.NewTextHandler(out, options)
	}
	return slog.New(handler).With("env", env)
}

// Configure 在启动时设置进程日志和 Hertz 系统日志的级别。
func Configure(out io.Writer, cfg config.Logging, env string) {
	l := New(out, cfg, env)
	slog.SetDefault(l)
	switch {
	case l.Enabled(context.Background(), slog.LevelDebug):
		hlog.SetLevel(hlog.LevelDebug)
	case l.Enabled(context.Background(), slog.LevelInfo):
		hlog.SetLevel(hlog.LevelInfo)
	case l.Enabled(context.Background(), slog.LevelWarn):
		hlog.SetLevel(hlog.LevelWarn)
	default:
		hlog.SetLevel(hlog.LevelError)
	}
}
