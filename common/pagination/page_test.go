package pagination

import "testing"

func TestNormalize(t *testing.T) {
	p := Request{}
	if !p.Normalize() || p.Page != 1 || p.PageSize != 20 {
		t.Fatalf("defaults: %+v", p)
	}
	for _, p := range []Request{{Page: -1}, {Page: 1000001}, {PageSize: -1}, {PageSize: 101}} {
		if p.Normalize() {
			t.Fatalf("unexpected valid request: %+v", p)
		}
	}
}
