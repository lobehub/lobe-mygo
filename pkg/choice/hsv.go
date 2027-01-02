package choice

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
)

type hsva struct{ h, s, v, a float32 }

func toHSV(c style.Color) hsva {
	r, g, b := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	var h float32
	switch {
	case d == 0:
	case hi == r:
		h = 60 * float32(math.Mod(float64((g-b)/d), 6))
	case hi == g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	s := float32(0)
	if hi > 0 {
		s = d / hi
	}
	return hsva{h, s, hi, float32(c.A) / 255}
}

func (x hsva) color() style.Color {
	c := x.v * x.s
	hp := float64(x.h) / 60
	k := c * float32(1-math.Abs(math.Mod(hp, 2)-1))
	var r, g, b float32
	switch int(hp) % 6 {
	case 0:
		r, g, b = c, k, 0
	case 1:
		r, g, b = k, c, 0
	case 2:
		r, g, b = 0, c, k
	case 3:
		r, g, b = 0, k, c
	case 4:
		r, g, b = k, 0, c
	default:
		r, g, b = c, 0, k
	}
	m := x.v - c
	ch := func(f float32) uint8 { return uint8(math.Round(float64((f + m) * 255))) }
	return style.RGBA(ch(r), ch(g), ch(b), x.a)
}

func parseHex(s string) (style.Color, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 && len(s) != 8 {
		return style.Color{}, false
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return style.Color{}, false
	}
	if len(s) == 6 {
		n = n<<8 | 0xff
	}
	return style.RGBA(uint8(n>>24), uint8(n>>16), uint8(n>>8), float32(uint8(n))/255), true
}

func formatHex(c style.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}
