package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/ut"

	"example.com/go-api-starter/common/code"
	"example.com/go-api-starter/common/errcode"
	"example.com/go-api-starter/common/response"
	"example.com/go-api-starter/internal/boot/config"
	"example.com/go-api-starter/internal/cmd"
	"example.com/go-api-starter/internal/infrastructure"
	"example.com/go-api-starter/internal/infrastructure/logger"
)

func TestFailErr(t *testing.T) {
	secret := errors.New("sensitive cause")
	wrapped := fmt.Errorf("lookup: %w", errcode.Wrap(code.Unavailable, secret))
	if !errors.Is(wrapped, secret) {
		t.Fatal("lost underlying error")
	}
	h := cmd.NewServer(config.Config{}, infrastructure.Resources{})
	for _, tc := range []struct {
		path         string
		err          error
		status, code int
	}{
		{"/invalid", errcode.New(code.InvalidPayload), 200, 1003},
		{"/wrapped", wrapped, 503, 1503},
		{"/deadline", context.DeadlineExceeded, 504, 1504},
		{"/unknown", secret, 500, 1500},
		{"/unregistered", errcode.New(99999), 500, 1500},
	} {
		h.GET(tc.path, func(ctx context.Context, c *app.RequestContext) { response.FailErr(ctx, c, tc.err) })
		w := ut.PerformRequest(h.Engine, "GET", tc.path, nil)
		var got response.Response
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Code != tc.code || w.Code != tc.status || strings.Contains(w.Body.String(), secret.Error()) {
			t.Fatalf("%s %d %s", tc.path, w.Code, w.Body)
		}
	}
}

func TestDeadlineAndAccessLog(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	h := cmd.NewServer(config.Config{Server: config.Server{RequestTimeout: 10 * time.Millisecond}}, infrastructure.Resources{})
	h.GET("/slow", func(ctx context.Context, c *app.RequestContext) {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("no deadline")
		}
		<-ctx.Done()
		c.Response.Header.Set("Set-Cookie", "late=1")
		response.Success(ctx, c, "late result")
	})
	slog.SetDefault(logger.New(&logs, config.Logging{Level: "warn", Format: "json"}, "test"))
	w := ut.PerformRequest(h.Engine, "GET", "/slow?value=private", nil, ut.Header{Key: "Authorization", Value: "Bearer private"})
	var resp response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || w.Code != 504 || resp.Code != 1504 || resp.Data != nil || len(w.Header().Peek("Set-Cookie")) != 0 || resp.TraceID == "" || resp.TraceID != string(w.Header().Peek("X-Trace-ID")) {
		t.Fatalf("timeout %d %s", w.Code, w.Body)
	}
	var event struct {
		Route, Env, TraceID string
		Status              int
	}
	if err := json.Unmarshal(logs.Bytes(), &event); err != nil || event.Route != "/slow" || event.Env != "test" || event.Status != 504 || event.TraceID != resp.TraceID || strings.Contains(logs.String(), "private") {
		t.Fatalf("access log: %s", logs.String())
	}
}
