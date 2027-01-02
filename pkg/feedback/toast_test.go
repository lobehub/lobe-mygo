package feedback

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/testkit"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func toastTester(show *ui.Signal[[]ToastProps]) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ToastHost(ToastHostProps{})
		ui.WatchFunc(show.Get, func(toasts, _ []ToastProps) {
			for _, t := range toasts {
				ShowToast(t)
			}
		}, nil)
	}, 800, 600)
}

func TestToastShowsAtTheBottomRight(t *testing.T) {
	tk := theme.Light()
	show := ui.NewSignalFunc([]ToastProps{{Title: "Saved", Description: "Your draft is safe.", Type: ToastSuccess}}, nil)
	tt := toastTester(show)
	tt.Frame()
	tt.Advance(time.Second)
	info, ok := tt.AccessByRole(ui.RoleStatus, "Saved")
	if !ok {
		t.Fatal("no toast")
	}
	r := info.Bounds
	if r.X != 800-16-360 || r.W != 360 || r.Y+r.H != 600-16 {
		t.Errorf("toast bounds %+v, want a 360 DIP toast 16 DIPs from the bottom right", r)
	}
	desc, ok := tt.Find("Your draft is safe.")
	if !ok || desc.X != r.X+16+18+12 {
		t.Errorf("description at %+v, want after the 18 DIP icon and 12 DIP gap", desc)
	}
	if bottom := desc.Y + desc.H; bottom < 600-16-12-2 || bottom > 600-16-12+1 {
		t.Errorf("description ends at %v, want the toast 16 DIPs above the bottom", bottom)
	}
	if got := testkit.PixelAt(tt, 800, r.X+12, r.Y+r.H/2); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("toast surface %+v, want BgElevated", got)
	}
}

func TestToastEntersFromBelow(t *testing.T) {
	show := ui.NewSignalFunc([]ToastProps{{Title: "Saved"}}, nil)
	tt := toastTester(show)
	tt.Frame()
	tt.Advance(time.Second)
	rest, _ := tt.Find("Saved")
	show.Set([]ToastProps{{Title: "Copied"}})
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	if r, _ := tt.Find("Copied"); r.Y <= rest.Y+4 {
		t.Errorf("new toast at y %v 40 ms in, rest %v: want it rising from below", r.Y, rest.Y)
	}
}

func TestToastsStackAndExpandOnHover(t *testing.T) {
	tk := theme.Light()
	show := ui.NewSignalFunc([]ToastProps{{Title: "First"}}, nil)
	tt := toastTester(show)
	tt.Frame()
	tt.Advance(time.Second)
	show.Set([]ToastProps{{Title: "Second"}})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	front := toastBounds(t, tt, "Second")
	frontTop := front.Y
	if got := testkit.PixelAt(tt, 800, 600, frontTop-6); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("collapsed: %+v just above the front toast, want the older one peeking", got)
	}
	if got := testkit.PixelAt(tt, 800, 600, frontTop-20); !testkit.Near(got, tk.BgLayout) {
		t.Errorf("collapsed: %+v 20 DIPs above the front toast, want only a 12 DIP peek", got)
	}
	tt.MoveTo(ui.Point{X: 600, Y: front.Y + front.H/2})
	tt.Advance(time.Second)
	tt.Frame()
	older := toastBounds(t, tt, "First")
	front = toastBounds(t, tt, "Second")
	if gap := front.Y - (older.Y + older.H); gap < 11 || gap > 13 {
		t.Errorf("expanded: %v DIPs between toasts, want 12", gap)
	}
}

func TestToastCloseButton(t *testing.T) {
	show := ui.NewSignalFunc([]ToastProps{{Title: "Saved", Timeout: -1}}, nil)
	tt := toastTester(show)
	tt.Frame()
	tt.Advance(time.Second)
	info, ok := tt.AccessByRole(ui.RoleButton, "Close")
	if !ok {
		t.Fatal("no Close button")
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Advance(time.Second)
	tt.Frame()
	if tt.HasText("Saved") {
		t.Error("toast still shows after Close")
	}
}

func twoToasts(t *testing.T) (*ui.Tester, ui.Rect) {
	t.Helper()
	show := ui.NewSignalFunc([]ToastProps{{Title: "First"}}, nil)
	tt := toastTester(show)
	tt.Frame()
	tt.Advance(time.Second)
	show.Set([]ToastProps{{Title: "Second"}})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	return tt, toastBounds(t, tt, "Second")
}

func toastBounds(t *testing.T, tt *ui.Tester, title string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleStatus, title)
	if !ok {
		t.Fatalf("missing toast %q", title)
	}
	return info.Bounds
}

func TestToastOlderLayerPeeksExactly12(t *testing.T) {
	tk := theme.Light()
	tt, front := twoToasts(t)
	frontTop := front.Y
	if got := testkit.PixelAt(tt, 800, 600, frontTop-10.5); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("10.5 DIPs above the front toast %+v, want the older one", got)
	}
	if got := testkit.PixelAt(tt, 800, 600, frontTop-13.5); testkit.Near(got, tk.BgElevated) {
		t.Errorf("13.5 DIPs above the front toast %+v, want past the 12 DIP peek", got)
	}
}

func TestToastFrontStaysPutWhileTheStackSpreads(t *testing.T) {
	tt, front := twoToasts(t)
	tt.MoveTo(ui.Point{X: 600, Y: front.Y + front.H/2})
	for i := 0; i < 8; i++ {
		tt.Advance(25 * time.Millisecond)
		tt.Frame()
		if r := toastBounds(t, tt, "Second"); r.Y < front.Y-0.5 || r.Y > front.Y+0.5 {
			t.Fatalf("%d ms into spreading: front toast at y %v, want it to stay at %v", (i+1)*25, r.Y, front.Y)
		}
	}
}
