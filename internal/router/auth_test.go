package router_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/golang-jwt/jwt/v5"

	"example.com/go-api-starter/internal/boot/config"
	"example.com/go-api-starter/internal/cmd"
	"example.com/go-api-starter/internal/infrastructure"
	"example.com/go-api-starter/internal/middleware"
)

func TestJWT(t *testing.T) {
	secret := strings.Repeat("k", 32)
	h := cmd.NewServer(config.Config{JWTSecret: secret}, infrastructure.Resources{})
	h.GET("/test-auth", middleware.JWT(secret), func(_ context.Context, c *app.RequestContext) {
		c.String(200, "%s", c.GetString("uid"))
	})
	for _, path := range []string{"/ping", "/ready"} {
		if w := ut.PerformRequest(h.Engine, "GET", path, nil); w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	sign := func(method jwt.SigningMethod, sub string, exp *jwt.NumericDate) string {
		token := jwt.NewWithClaims(method, jwt.RegisteredClaims{Subject: sub, ExpiresAt: exp})
		raw, err := token.SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + raw
	}
	future := jwt.NewNumericDate(time.Now().Add(time.Minute))
	for _, tc := range []struct {
		header string
		status int
	}{
		{"", 401},
		{sign(jwt.SigningMethodHS256, "", future), 401},
		{sign(jwt.SigningMethodHS256, "u", nil), 401},
		{sign(jwt.SigningMethodHS256, "u", jwt.NewNumericDate(time.Now().Add(-time.Minute))), 401},
		{sign(jwt.SigningMethodHS384, "u", future), 401},
		{sign(jwt.SigningMethodHS256, "u", future), 200},
	} {
		w := ut.PerformRequest(h.Engine, "GET", "/test-auth", nil, ut.Header{Key: "Authorization", Value: tc.header})
		if w.Code != tc.status || (tc.status == 200 && w.Body.String() != "u") || (tc.status == 401 && !strings.Contains(w.Body.String(), `"code":1401`)) {
			t.Fatalf("want %d got %d: %s", tc.status, w.Code, w.Body)
		}
	}
}
