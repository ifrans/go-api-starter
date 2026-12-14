package middleware

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"

	"example.com/go-api-starter/internal/pkg/traceid"
)

func Trace() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		ctx = traceid.New(ctx)
		c.Response.Header.Set("X-Trace-ID", traceid.From(ctx))
		c.Next(ctx)
	}
}
