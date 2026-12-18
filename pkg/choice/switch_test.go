package choice

import (
	"github.com/lobehub/lobe-mygo/pkg/internal/testkit"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func switchBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Wi-Fi")
	if !ok {
		t.Fatalf("no switch named Wi-Fi")
	}
	return info.Bounds
}

func TestSwitchSizes(t *testing.T) {
	for _, c := range []struct {
		size theme.Size
		w, h float32
	}{{theme.Middle, 36, 22}, {theme.Small, 28, 16}} {
		on := ui.NewSignal(false)
		tt := ui.NewTester(testkit.Centered(func() {
			Switch(on, SwitchProps{Size: c.size}).Label("Wi-Fi")
		}), 200, 100)
		if b := switchBounds(t, tt); b.W != c.w || b.H != c.h {
			t.Errorf("size %v = %vx%v, want %vx%v", c.size, b.W, b.H, c.w, c.h)
		}
	}
}

func TestSwitchTogglesTrackAndThumb(t *testing.T) {
	tk := theme.Light()
	on := ui.NewSignal(false)
	tt := ui.NewTester(testkit.Centered(func() {
		Switch(on, SwitchProps{}).Label("Wi-Fi")
	}), 200, 100)
	b := switchBounds(t, tt)
	right := func() s.Color { return testkit.PixelAt(tt, 200, b.X+b.W-6, b.Y+b.H/2) }
	left := func() s.Color { return testkit.PixelAt(tt, 200, b.X+6, b.Y+b.H/2) }
	if got := left(); !testkit.Near(got, tk.BgContainer) {
		t.Errorf("off: thumb side = %+v, want BgContainer thumb", got)
	}
	if got, want := right(), testkit.Over(tk.BgLayout, tk.FillSecondary); !testkit.Near(got, want) {
		t.Errorf("off: track = %+v, want FillSecondary over BgLayout %+v", got, want)
	}
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Advance(time.Second)
	if !on.Peek() {
		t.Fatal("click did not turn the switch on")
	}
	if got := right(); !testkit.Near(got, tk.BgContainer) {
		t.Errorf("on: thumb side = %+v, want BgContainer thumb", got)
	}
	if got := left(); !testkit.Near(got, tk.Primary) {
		t.Errorf("on: track = %+v, want Primary %+v", got, tk.Primary)
	}
	on.Set(false)
	tt.Advance(time.Second)
	if got := left(); !testkit.Near(got, tk.BgContainer) {
		t.Errorf("externally switched off: thumb side = %+v, want BgContainer thumb", got)
	}
}
