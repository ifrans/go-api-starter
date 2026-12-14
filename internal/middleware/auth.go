package middleware

import (
	"context"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/golang-jwt/jwt/v5"

	"example.com/go-api-starter/common/code"
	"example.com/go-api-starter/common/response"
)

// JWT 仅校验外部签发的 HS256 令牌，要求 exp 和非空 sub。
func JWT(secret string) app.HandlerFunc {
	key := []byte(secret)
	return func(ctx context.Context, c *app.RequestContext) {
		fields := strings.Fields(string(c.Request.Header.Peek("Authorization")))
		var claims jwt.RegisteredClaims
		if len(key) >= 32 && len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
			token, err := jwt.ParseWithClaims(fields[1], &claims, func(*jwt.Token) (any, error) { return key, nil },
				jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
			if err == nil && token.Valid && strings.TrimSpace(claims.Subject) != "" {
				c.Set("uid", claims.Subject)
				c.Next(ctx)
				return
			}
		}
		c.Response.Header.Set("WWW-Authenticate", "Bearer")
		c.Abort()
		response.Fail(ctx, c, code.Unauthorized)
	}
}
