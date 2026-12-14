package request

import (
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
)

func TestBindPlayload(t *testing.T) {
	for _, body := range []string{"{", "{}", `{"req":null}`} {
		c := app.NewContext(0)
		c.Request.SetBodyString(body)
		if _, err := BindPlayload[struct{}](c); err == nil {
			t.Fatalf("accepted %s", body)
		}
	}
	c := app.NewContext(0)
	c.Request.Header.Set("X-Lang", "en")
	c.Request.SetBodyString(`{"lang":"zh","req":{}}`)
	p, err := BindPlayload[struct{}](c)
	if err != nil || p.Lang != "zh" || Language(c) != "zh" {
		t.Fatalf("language: %+v %v", p, err)
	}
}
