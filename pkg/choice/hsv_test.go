package choice

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
)

func TestHSVRoundTrips(t *testing.T) {
	for _, c := range []style.Color{style.RGB(255, 0, 0), style.RGB(22, 119, 255), style.RGB(250, 219, 20), style.RGB(0, 0, 0), style.RGB(255, 255, 255), style.RGBA(114, 46, 209, 0.5)} {
		if got := toHSV(c).color(); got != c {
			t.Errorf("%+v → %+v → %+v", c, toHSV(c), got)
		}
	}
	h := toHSV(style.RGB(0, 255, 0))
	if math.Abs(float64(h.h-120)) > 0.5 || h.s != 1 || h.v != 1 {
		t.Errorf("green %+v, want h 120 s 1 v 1", h)
	}
}

func TestHexParseAndFormat(t *testing.T) {
	for _, c := range []struct {
		in   string
		want style.Color
	}{
		{"#1677ff", style.RGB(22, 119, 255)}, {"1677FF", style.RGB(22, 119, 255)}, {"#f00", style.RGB(255, 0, 0)},
		{"#1677ff80", style.RGBA(22, 119, 255, float32(128)/255)},
	} {
		if got, ok := parseHex(c.in); !ok || got != c.want {
			t.Errorf("parseHex(%q) = %+v %v, want %+v", c.in, got, ok, c.want)
		}
	}
	for _, bad := range []string{"", "#12", "#gggggg", "#12345"} {
		if _, ok := parseHex(bad); ok {
			t.Errorf("parseHex(%q) accepted", bad)
		}
	}
	if got := formatHex(style.RGB(22, 119, 255)); got != "#1677FF" {
		t.Errorf("formatHex %q", got)
	}
}
