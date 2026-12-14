package middleware

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/app"

	"example.com/go-api-starter/common/response"
	"example.com/go-api-starter/internal/pkg/traceid"
)

// Timeout 将截止时间传给下游。Hertz 上下文只在请求协程中使用。
func Timeout(limit time.Duration) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		ctx, cancel := context.WithTimeout(ctx, limit)
		defer cancel()
		c.Next(ctx)
		if ctx.Err() == context.DeadlineExceeded {
			c.Abort()
			c.Response.Reset()
			c.Response.Header.Set("X-Trace-ID", traceid.From(ctx))
			response.FailErr(ctx, c, ctx.Err())
		}
	}
}
