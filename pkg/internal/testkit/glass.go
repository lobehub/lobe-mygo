package testkit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// CheckGlass samples a centered surface over a sharp division between two colors.
// Keep the surface clear of foreground content at (118, 72) and (121, 72).
func CheckGlass(t *testing.T, tint s.Color, view func()) {
	t.Helper()
	CheckGlassOpacity(t, tint, 0.6, view)
}

// CheckGlassOpacity checks a surface with a custom opacity using the same fixture.
func CheckGlassOpacity(t *testing.T, tint s.Color, opacity float32, view func()) {
	t.Helper()
	const width = 240
	left, right := s.RGB(0, 0, 255), s.RGB(255, 0, 0)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(left)).Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(120), s.Right(0), s.Top(0), s.Bottom(0), s.Background(right))
			view()
		})
	}, width, 160)
	const lx, rx, y = 118, 121, 72
	blurredLeft, blurredRight := PixelAt(tt, width, lx, y), PixelAt(tt, width, rx, y)
	if sharp := Over(left, tint.Alpha(opacity)); blurredLeft.R <= sharp.R+5 {
		t.Errorf("left pixel %+v, want red from the blurred backdrop across the edge of %+v", blurredLeft, sharp)
	}
	if sharp := Over(right, tint.Alpha(opacity)); blurredRight.B <= sharp.B+5 {
		t.Errorf("right pixel %+v, want blue from the blurred backdrop across the edge of %+v", blurredRight, sharp)
	}
	if want := Over(left.Mix(right, 0.5), tint.Alpha(opacity)); !Near(blurredLeft.Mix(blurredRight, 0.5), want) {
		t.Errorf("glass pixels %+v and %+v, want a %g%% tint over the blurred split (average %+v)", blurredLeft, blurredRight, opacity*100, want)
	}
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	for _, x := range []float32{lx, rx} {
		if got := PixelAt(tt, width, x, y); !Near(got, tint) {
			t.Errorf("reduced-transparency pixel at x=%g is %+v, want opaque %+v", x, got, tint)
		}
	}
	tt.SetPreferences(ui.Preferences{})
	if got := PixelAt(tt, width, lx, y); !Near(got, blurredLeft) {
		t.Errorf("restored glass pixel %+v, want %+v", got, blurredLeft)
	}
}
