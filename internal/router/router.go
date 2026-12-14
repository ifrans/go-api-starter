package router

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"

	"example.com/go-api-starter/common/code"
	"example.com/go-api-starter/common/response"
	"example.com/go-api-starter/internal/boot/config"
	"example.com/go-api-starter/internal/handler"
	"example.com/go-api-starter/internal/infrastructure"
	"example.com/go-api-starter/internal/middleware"
)

func Register(h *server.Hertz, cfg config.Config, resources infrastructure.Resources) {
	h.Use(middleware.Trace(), middleware.AccessLog(), middleware.Recovery())
	if cfg.Server.RequestTimeout > 0 {
		h.Use(middleware.Timeout(cfg.Server.RequestTimeout))
	}
	h.NoRoute(func(ctx context.Context, c *app.RequestContext) { response.Fail(ctx, c, code.RouteNotFound) })
	h.NoMethod(func(ctx context.Context, c *app.RequestContext) { response.Fail(ctx, c, code.MethodNotAllowed) })
	h.GET("/ping", handler.Ping)
	h.GET("/ready", handler.Ready(resources.Check))

	v1 := h.Group("/api/v1")
	if cfg.JWTSecret != "" {
		v1.Use(middleware.JWT(cfg.JWTSecret))
	}
	registerModules(v1, resources)
}
