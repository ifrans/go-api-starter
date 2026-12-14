package handler

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"

	"example.com/go-api-starter/common/response"
)

func Ping(ctx context.Context, c *app.RequestContext) {
	response.Success(ctx, c, map[string]string{"status": "ok"})
}
