package cmd

import (
	"context"
	"net"

	"github.com/cloudwego/hertz/pkg/app/server"
	hconfig "github.com/cloudwego/hertz/pkg/common/config"

	"example.com/go-api-starter/internal/boot/config"
	"example.com/go-api-starter/internal/infrastructure"
	"example.com/go-api-starter/internal/router"
)

// NewServer 保留独立构建 HTTP 服务的入口，测试无需监听端口。
func NewServer(cfg config.Config, resources infrastructure.Resources) *server.Hertz {
	return buildServer(cfg, resources, nil)
}

func buildServer(cfg config.Config, resources infrastructure.Resources, ln net.Listener) *server.Hertz {
	s := cfg.Server
	opts := []hconfig.Option{
		server.WithHostPorts(s.Address),
		server.WithHandleMethodNotAllowed(true),
		server.WithReadTimeout(s.ReadTimeout),
		server.WithWriteTimeout(s.WriteTimeout),
		server.WithExitWaitTime(s.ShutdownTimeout),
		server.WithSenseClientDisconnection(true),
	}
	if ln != nil {
		opts = append(opts, server.WithListener(ln))
	}
	h := server.New(opts...)
	router.Register(h, cfg, resources)
	return h
}

// Run 在启动前绑定地址，端口占用时返回错误。Hertz 在信号到达后等待在途请求结束。
func Run(ctx context.Context, cfg config.Config, resources infrastructure.Resources) error {
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", cfg.Server.Address)
	if err != nil {
		return err
	}
	defer ln.Close()
	h := buildServer(cfg, resources, ln)
	stopped := make(chan error, 1)
	go func() { stopped <- h.Run() }()
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := h.Shutdown(shutdown); err != nil {
			return err
		}
		return shutdown.Err()
	}
}
