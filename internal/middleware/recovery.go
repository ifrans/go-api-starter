package middleware

import (
	"context"
	"log/slog"
	"runtime/debug"

	"github.com/cloudwego/hertz/pkg/app"

	"example.com/go-api-starter/common/code"
	"example.com/go-api-starter/common/response"
	"example.com/go-api-starter/internal/pkg/traceid"
)

func Recovery() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		defer func() {
			if err := recover(); err != nil {
				slog.ErrorContext(ctx, "request panic", "traceID", traceid.From(ctx), "stack", string(debug.Stack()))
				c.Abort()
				c.Response.Reset()
				c.Response.Header.Set("X-Trace-ID", traceid.From(ctx))
				response.Fail(ctx, c, code.InternalError)
			}
		}()
		c.Next(ctx)
	}
}
