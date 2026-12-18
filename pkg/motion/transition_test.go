package motion

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func playTime(tt *ui.Tester) time.Duration {
	const step = 16 * time.Millisecond
	elapsed := step
	for tt.FrameRequested() && elapsed < 3*time.Second {
		tt.Frame()
		elapsed += step
	}
	return elapsed
}

func enterExitTimes(t *testing.T, tr s.Attr) (enter, exit time.Duration) {
	t.Helper()
	shown := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(shown.Get, func() {
				ui.Box().Key("panel").Style(s.Width(120), s.Height(80), s.Background(s.RGB(30, 30, 30)), tr)
			})
		})
	}, 300, 300)
	shown.Set(true)
	tt.Frame()
	enter = playTime(tt)
	shown.Set(false)
	tt.Frame()
	exit = playTime(tt)
	return enter, exit
}

// The first frame applies the signal change. Subsequent frames advance the
// animation in 16 ms steps.
func near(got, want time.Duration) bool {
	d := got - want
	return d >= 0 && d <= 25*time.Millisecond
}

func TestPresetEnterAndExitDurations(t *testing.T) {
	cases := []struct {
		name        string
		tr          s.Attr
		enter, exit time.Duration
	}{
		{"popup", Popup(), 150 * time.Millisecond, 75 * time.Millisecond},
		{"modal", Modal(), 220 * time.Millisecond, 120 * time.Millisecond},
		{"backdrop", Backdrop(), 180 * time.Millisecond, 180 * time.Millisecond},
		{"drawer", Drawer(Right), 300 * time.Millisecond, 220 * time.Millisecond},
		{"collapse", Collapse(), 200 * time.Millisecond, 200 * time.Millisecond},
		{"toast", Toast(Bottom), 400 * time.Millisecond, 400 * time.Millisecond},
	}
	for _, c := range cases {
		enter, exit := enterExitTimes(t, c.tr)
		if !near(enter, c.enter) || !near(exit, c.exit) {
			t.Errorf("%s plays %v in and %v out, want %v and %v", c.name, enter, exit, c.enter, c.exit)
		}
	}
}

func TestTooltipExitsFast(t *testing.T) {
	_, exit := enterExitTimes(t, Tooltip())
	if !near(exit, 100*time.Millisecond) {
		t.Errorf("tooltip exits in %v, want 100ms", exit)
	}
}

func TestDrawerComesFromItsSide(t *testing.T) {
	for _, c := range []struct {
		side   Side
		xp, yp float32
	}{{Right, 100, 0}, {Left, -100, 0}, {Bottom, 0, 100}, {Top, 0, -100}} {
		m := drawerPose(c.side)
		if m.XPercent != c.xp || m.YPercent != c.yp {
			t.Errorf("Drawer(%v).Enter = %+v", c.side, m)
		}
	}
}

func TestDrawerKeepsItsSizeWhileEntering(t *testing.T) {
	shown := ui.NewSignal(false)
	var panel ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(shown.Get, func() {
				panel = ui.Box().Style(s.Width(120), s.Height(80), Drawer(Right))
			})
		})
	}, 300, 300)
	shown.Set(true)
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	if b := panel.Bounds(); b.X <= 90 || b.X >= 210 || b.W != 120 || b.H != 80 {
		t.Errorf("drawer while entering = %+v, want full size between the starting and resting positions", b)
	}
}

func TestPopupOffsetStartsAtTheAnchor(t *testing.T) {
	cases := []struct {
		side Side
		x, y float32
	}{{Bottom, 0, -6}, {Top, 0, 6}, {Right, -6, 0}, {Left, 6, 0}}
	for _, c := range cases {
		m := anchoredPose(0.96, -6, []Side{c.side})
		if m.X != c.x || m.Y != c.y || m.Scale != 0.96 {
			t.Errorf("side %v pose = %+v, want (%v, %v) at scale 0.96", c.side, m, c.x, c.y)
		}
	}
}
