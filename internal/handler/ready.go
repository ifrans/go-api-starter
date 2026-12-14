package handler

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"

	"example.com/go-api-starter/common/code"
	"example.com/go-api-starter/common/errcode"
	"example.com/go-api-starter/common/response"
)

func Ready(check func(context.Context) error) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		if err := check(ctx); err != nil {
			response.FailErr(ctx, c, errcode.Wrap(code.Unavailable, err))
			return
		}
		Ping(ctx, c)
	}
}
