package router_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/ut"

	"example.com/go-api-starter/internal/boot/config"
	"example.com/go-api-starter/internal/cmd"
	"example.com/go-api-starter/internal/infrastructure"
)

func TestAPI(t *testing.T) {
	h := cmd.NewServer(config.Config{}, infrastructure.Resources{})
	h.GET("/test-panic", func(context.Context, *app.RequestContext) { panic("private failure") })
	for _, tc := range []struct {
		name, method, path string
		status, code       int
		message, data      string
	}{
		{"unknown route", "GET", "/missing", 404, 1404, "Route not found", "null"},
		{"wrong method", "POST", "/ping", 405, 1405, "Method not allowed", "null"},
		{"ready", "GET", "/ready", 200, 0, "OK", `"status":"ok"`},
		{"health", "GET", "/ping", 200, 0, "OK", `"status":"ok"`},
		{"panic", "GET", "/test-panic", 500, 1500, "Internal server error", "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := ut.PerformRequest(h.Engine, tc.method, tc.path, nil, ut.Header{Key: "X-Lang", Value: "en"})
			var got struct {
				Code      *int            `json:"code"`
				Message   string          `json:"message"`
				TraceID   string          `json:"traceID"`
				Timestamp int64           `json:"timestamp"`
				Data      json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || got.Code == nil || *got.Code != tc.code || got.Message != tc.message || !strings.Contains(string(got.Data), tc.data) {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body)
			}
			if got.Timestamp == 0 || got.TraceID == "" || string(w.Header().Peek("X-Trace-ID")) != got.TraceID {
				t.Fatalf("invalid metadata: %s", w.Body)
			}
		})
	}
}
