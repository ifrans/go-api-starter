package i18n

import (
	"strings"

	"example.com/go-api-starter/common/code"
)

var messages = map[int][2]string{
	code.OK:               {"成功", "OK"},
	code.InvalidPayload:   {"请求参数错误", "Invalid payload"},
	code.Unauthorized:     {"请先登录", "Unauthorized"},
	code.RouteNotFound:    {"路由不存在", "Route not found"},
	code.MethodNotAllowed: {"请求方法不支持", "Method not allowed"},
	code.Unavailable:      {"服务暂不可用", "Service unavailable"},
	code.Timeout:          {"请求超时", "Request timeout"},
	code.InternalError:    {"服务器内部错误", "Internal server error"},
}

func Known(result int) bool { _, ok := messages[result]; return ok }

func Message(lang string, result int) string {
	msg, ok := messages[result]
	if !ok {
		msg = messages[code.InternalError]
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "en") {
		return msg[1]
	}
	return msg[0]
}
