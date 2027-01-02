package theme

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func elevatedPixels(t *testing.T, dark bool, level Elevation) (bg, aboveTop, belowBottom style.Color) {
	t.Helper()
	tt := ui.NewTesterWith(func() {
		Apply()
		tk := TokensOf()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Background(tk.BgLayout)).Children(func() {
			tk.Elevate(ui.Box().Style(style.Width(100), style.Height(60), style.Background(tk.BgElevated)), level)
		})
	}, 200, 200, ui.TesterOptions{Dark: dark})
	img := tt.Image()
	s := img.Bounds().Dx() / 200
	at := func(x, y float32) style.Color {
		p := img.RGBAAt(int(x*float32(s)), int(y*float32(s)))
		return style.RGB(p.R, p.G, p.B)
	}
	return at(5, 5), at(100, 69.5), at(100, 150)
}

func luma(c style.Color) int { return int(c.R) + int(c.G) + int(c.B) }

func TestElevateDrawsTheRingAroundTheBox(t *testing.T) {
	for _, level := range []Elevation{BoxShadow, BoxShadowSecondary, BoxShadowTertiary} {
		bg, edge, _ := elevatedPixels(t, false, level)
		if luma(edge) >= luma(bg) {
			t.Errorf("light level %v: edge %+v not darker than background %+v", level, edge, bg)
		}
		bg, edge, _ = elevatedPixels(t, true, level)
		if luma(edge) <= luma(bg) {
			t.Errorf("dark level %v: edge %+v not lighter than background %+v", level, edge, bg)
		}
	}
}

func TestBoxShadowReachesFurtherThanTertiary(t *testing.T) {
	bg, _, deep := elevatedPixels(t, false, BoxShadow)
	_, _, shallow := elevatedPixels(t, false, BoxShadowTertiary)
	if luma(deep) >= luma(bg) {
		t.Errorf("BoxShadow 20 DIPs below = %+v, want darker than %+v", deep, bg)
	}
	if shallow != bg {
		t.Errorf("BoxShadowTertiary 20 DIPs below = %+v, want background %+v", shallow, bg)
	}
}
