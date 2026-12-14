package middleware

import (
	"context"
	"log/slog"
	"time"

	"github.com/cloudwego/hertz/pkg/app"

	"example.com/go-api-starter/internal/pkg/traceid"
)

// AccessLog 只记录路由模板，不记录请求体、原始 URL 和凭据。
func AccessLog() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		start := time.Now()
		c.Next(ctx)
		status := c.Response.StatusCode()
		level := slog.LevelInfo
		if status >= 500 {
			level = slog.LevelError
		} else if status >= 400 {
			level = slog.LevelWarn
		}
		slog.Log(ctx, level, "http", "traceID", traceid.From(ctx),
			"method", string(c.Method()), "route", c.FullPath(), "status", status,
			"elapsed_ms", float64(time.Since(start))/float64(time.Millisecond))
	}
}
