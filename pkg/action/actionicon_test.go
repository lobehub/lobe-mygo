package action

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/testkit"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var solidGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect width="24" height="24" fill="currentColor"/></svg>`))

type actionIconHarness struct {
	t       *testing.T
	tt      *ui.Tester
	clicked bool
}

func newActionIconHarness(t *testing.T, p ActionIconProps) *actionIconHarness {
	h := &actionIconHarness{t: t}
	if p.Title == "" {
		p.Title = "Settings"
	}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ActionIcon(solidGlyph, p).OnClick(func() {
				h.clicked = true
			})
		})
	}, 200, 200)
	return h
}

func (h *actionIconHarness) bounds() ui.Rect {
	h.t.Helper()
	info, ok := h.tt.AccessByRole(ui.RoleButton, "Settings")
	if !ok {
		h.t.Fatalf("no button named Settings")
	}
	return info.Bounds
}

func (h *actionIconHarness) pixel(x, y float32) s.Color {
	img := h.tt.Image()
	scale := float32(img.Bounds().Dx()) / 200
	px := img.RGBAAt(int(x*scale), int(y*scale))
	return s.RGB(px.R, px.G, px.B)
}

func (h *actionIconHarness) surface() s.Color {
	b := h.bounds()
	return h.pixel(b.X+2, b.Y+b.H/2)
}

func (h *actionIconHarness) glyph() s.Color {
	b := h.bounds()
	return h.pixel(b.X+b.W/2, b.Y+b.H/2)
}

func TestActionIconSizes(t *testing.T) {
	for _, c := range []struct {
		size theme.Size
		want float32
	}{{theme.Small, 24}, {theme.Middle, 36}, {theme.Large, 44}} {
		b := newActionIconHarness(t, ActionIconProps{Size: c.size}).bounds()
		if b.W != c.want || b.H != c.want {
			t.Errorf("size %v = %vx%v, want %v", c.size, b.W, b.H, c.want)
		}
	}
}

func TestActionIconGlyphColorFollowsState(t *testing.T) {
	tk := theme.Light()
	h := newActionIconHarness(t, ActionIconProps{})
	if got := h.glyph(); !testkit.Near(got, tk.TextTertiary) {
		t.Errorf("rest glyph = %+v, want TextTertiary %+v", got, tk.TextTertiary)
	}
	b := h.bounds()
	h.tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	h.tt.Advance(time.Second)
	if got := h.glyph(); !testkit.Near(got, tk.TextSecondary) {
		t.Errorf("hover glyph = %+v, want TextSecondary %+v", got, tk.TextSecondary)
	}
	if got, want := h.surface(), testkit.Over(tk.BgLayout, tk.FillSecondary); !testkit.Near(got, want) {
		t.Errorf("hover surface = %+v, want FillSecondary over BgLayout %+v", got, want)
	}
}

func TestActionIconDangerGlyph(t *testing.T) {
	tk := theme.Light()
	h := newActionIconHarness(t, ActionIconProps{Danger: true})
	if got, want := h.glyph(), testkit.Over(tk.BgLayout, tk.Error.Alpha(0.66)); !testkit.Near(got, want) {
		t.Errorf("danger glyph = %+v, want Error 66%% over BgLayout %+v", got, want)
	}
}

func TestActionIconFilledAndActiveSurfaces(t *testing.T) {
	tk := theme.Light()
	if got, want := newActionIconHarness(t, ActionIconProps{Variant: ActionIconFilled}).surface(), testkit.Over(tk.BgLayout, tk.FillTertiary); !testkit.Near(got, want) {
		t.Errorf("filled surface = %+v, want %+v", got, want)
	}
	if got, want := newActionIconHarness(t, ActionIconProps{Active: true}).surface(), testkit.Over(tk.BgLayout, tk.FillSecondary); !testkit.Near(got, want) {
		t.Errorf("active surface = %+v, want %+v", got, want)
	}
}

func TestActionIconClicks(t *testing.T) {
	h := newActionIconHarness(t, ActionIconProps{})
	b := h.bounds()
	h.tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !h.clicked {
		t.Error("Clicked() did not report the click")
	}
}

func TestActionIconGlassFollowsTransparencyPreference(t *testing.T) {
	testkit.CheckGlass(t, theme.Light().BgLayout, func() {
		ActionIcon(solidGlyph, ActionIconProps{Glass: true, BlockSize: 96, GlyphSize: 10})
	})
}

func TestActionIconTitleShowsTheLobeTooltip(t *testing.T) {
	tk := theme.Light()
	tt := ui.NewTester(testkit.Centered(func() {
		ActionIcon(solidGlyph, ActionIconProps{Title: "Copy"})
	}), 300, 200)
	tt.MoveTo(ui.Point{X: 150, Y: 100})
	tt.Advance(time.Second)
	if got := testkit.PixelAt(tt, 300, 150, 100-18-6-1.5); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("tooltip surface above the icon %+v, want BgElevated %+v", got, tk.BgElevated)
	}
}

func TestActionIconCustomSizes(t *testing.T) {
	for _, c := range []struct {
		name       string
		p          ActionIconProps
		box, glyph float32
	}{
		{"glyph only", ActionIconProps{GlyphSize: 16}, 28.8, 16},
		{"block and glyph", ActionIconProps{BlockSize: 28, GlyphSize: 16}, 28, 16},
	} {
		h := newActionIconHarness(t, c.p)
		b := h.bounds()
		if math.Abs(float64(b.W-c.box)) > 0.001 || math.Abs(float64(b.H-c.box)) > 0.001 {
			t.Errorf("%s: box %vx%v, want %v", c.name, b.W, b.H, c.box)
		}
		mid := b.Y + b.H/2
		left, right := float32(-1), float32(-1)
		for x := b.X; x < b.X+b.W; x += 0.25 {
			if px := h.pixel(x, mid); px.R < 200 {
				if left < 0 {
					left = x
				}
				right = x
			}
		}
		if w := right - left; w < c.glyph-1.5 || w > c.glyph+0.5 {
			t.Errorf("%s: glyph %v wide, want %v", c.name, w, c.glyph)
		}
	}
}
