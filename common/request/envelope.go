package request

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
)

// Playload 沿用原项目的 Go 命名，业务字段统一放在 req 下。
type Playload[T any] struct {
	Platform    string `json:"platform"`
	Lang        string `json:"lang"`
	TimeZone    string `json:"timeZone"`
	DeviceKey   string `json:"deviceKey"`
	DeviceToken string `json:"deviceToken"`
	Req         T      `json:"req"`
}

func BindPlayload[T any](c *app.RequestContext) (*Playload[T], error) {
	var p Playload[*T]
	if err := json.Unmarshal(c.Request.Body(), &p); err != nil {
		return nil, err
	}
	p.Lang = strings.TrimSpace(p.Lang)
	if p.Lang != "" {
		c.Set("lang", p.Lang)
	} else {
		p.Lang = Language(c)
	}
	if p.Req == nil {
		return nil, errors.New("missing req")
	}
	return &Playload[T]{Platform: p.Platform, Lang: p.Lang, TimeZone: p.TimeZone, DeviceKey: p.DeviceKey, DeviceToken: p.DeviceToken, Req: *p.Req}, nil
}

func Language(c *app.RequestContext) string {
	if lang := c.GetString("lang"); lang != "" {
		return lang
	}
	for _, key := range []string{"X-Lang", "Accept-Language"} {
		if lang := strings.TrimSpace(string(c.Request.Header.Peek(key))); lang != "" {
			return lang
		}
	}
	return "zh-CN"
}
