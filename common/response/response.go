package response

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/cloudwego/hertz/pkg/app"

	"example.com/go-api-starter/common/code"
	"example.com/go-api-starter/common/errcode"
	"example.com/go-api-starter/common/i18n"
	"example.com/go-api-starter/common/request"
	"example.com/go-api-starter/internal/pkg/traceid"
)

type Response struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	Timestamp int64  `json:"timestamp"`
	TraceID   string `json:"traceID"`
}

func Success(ctx context.Context, c *app.RequestContext, data any) {
	write(ctx, c, code.OK, data)
}

func Fail(ctx context.Context, c *app.RequestContext, result int) {
	write(ctx, c, result, nil)
}

// FailErr 只向客户端返回已登记的国际化文案，不泄露底层错误。
func FailErr(ctx context.Context, c *app.RequestContext, err error) {
	result := errcode.Code(err)
	if !i18n.Known(result) {
		result = code.InternalError
	}
	if result == code.InternalError || result == code.Unavailable {
		slog.ErrorContext(ctx, "request failed", "traceID", traceid.From(ctx), "code", result, "errorType", fmt.Sprintf("%T", err))
	}
	Fail(ctx, c, result)
}

func write(ctx context.Context, c *app.RequestContext, result int, data any) {
	status := http.StatusOK
	switch result {
	case code.RouteNotFound:
		status = http.StatusNotFound
	case code.MethodNotAllowed:
		status = http.StatusMethodNotAllowed
	case code.Unauthorized:
		status = http.StatusUnauthorized
	case code.Unavailable:
		status = http.StatusServiceUnavailable
	case code.Timeout:
		status = http.StatusGatewayTimeout
	case code.InternalError:
		status = http.StatusInternalServerError
	}
	c.JSON(status, Response{
		Code: result, Message: i18n.Message(request.Language(c), result),
		Data: data, Timestamp: time.Now().Unix(), TraceID: traceid.From(ctx),
	})
}
