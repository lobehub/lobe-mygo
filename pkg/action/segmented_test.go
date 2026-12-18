package action

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/testkit"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var periods = []string{"Day", "Week", "Month"}

func segment(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleRadio, name)
	if !ok {
		t.Fatalf("no segment named %s; texts %q", name, tt.Texts())
	}
	return info.Bounds
}

func TestSegmentedItemHeights(t *testing.T) {
	for _, c := range []struct {
		size theme.Size
		want float32
	}{{theme.Small, 26}, {theme.Middle, 32}, {theme.Large, 36}} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(testkit.Centered(func() {
			Segmented(selected, periods, SegmentedProps{Size: c.size})
		}), 400, 120)
		if got := segment(t, tt, "Week").H; got != c.want {
			t.Errorf("size %v item height = %v, want %v", c.size, got, c.want)
		}
	}
}

func TestSegmentedIndicatorFollowsSelection(t *testing.T) {
	tk := theme.Light()
	selected := ui.NewSignal(0)
	tt := ui.NewTester(testkit.Centered(func() {
		Segmented(selected, periods, SegmentedProps{})
	}), 400, 120)
	week := segment(t, tt, "Week")
	day := segment(t, tt, "Day")
	edge := func(r ui.Rect) s.Color { return testkit.PixelAt(tt, 400, r.X+3, r.Y+r.H/2) }
	if got := edge(day); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("selected Day = %+v, want BgElevated indicator %+v", got, tk.BgElevated)
	}
	if got := edge(week); testkit.Near(got, tk.BgElevated) {
		t.Errorf("unselected Week already shows the indicator")
	}
	if err := tt.Click("Week"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Advance(time.Second)
	if selected.Peek() != 1 {
		t.Fatalf("selected = %d after clicking Week", selected.Peek())
	}
	if got := edge(week); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("selected Week = %+v, want BgElevated indicator", got)
	}
	if got := edge(day); testkit.Near(got, tk.BgElevated) {
		t.Errorf("Day still shows the indicator after Week was chosen")
	}
}

func TestSegmentedBlockStretches(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(testkit.Centered(func() {
		Segmented(selected, periods, SegmentedProps{Block: true})
	}), 400, 120)
	day, month := segment(t, tt, "Day"), segment(t, tt, "Month")
	if day.W != month.W {
		t.Errorf("block items differ in width: Day %v, Month %v", day.W, month.W)
	}
}

func TestSegmentedGlassFollowsTransparencyPreference(t *testing.T) {
	selected := ui.NewSignal(0)
	testkit.CheckGlass(t, theme.Light().BgLayout, func() {
		Segmented(selected, []string{"One", "", "", ""}, SegmentedProps{Block: true, Glass: true}).
			Style(s.Width(160), s.AlignSelf(s.Center))
	})
}

func TestSegmentedIndicatorSlides(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(testkit.Centered(func() {
		Segmented(selected, periods, SegmentedProps{})
	}), 400, 120)
	tt.Advance(time.Second)
	day, week := segment(t, tt, "Day"), segment(t, tt, "Week")
	gap := testkit.PixelAt(tt, 400, day.X+day.W+2, day.Y+day.H/2)
	tt.ClickAt(ui.Point{X: week.X + week.W/2, Y: week.Y + week.H/2})
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Advance(100 * time.Millisecond)
	mid := testkit.PixelAt(tt, 400, day.X+day.W+2, day.Y+day.H/2)
	if mid == gap {
		t.Error("the gap between Day and Week never shows the indicator: it jumped instead of sliding")
	}
}

func TestSegmentedSelectedLabelShowsOverIndicator(t *testing.T) {
	for _, v := range []SegmentedVariant{SegmentedFilled, SegmentedOutlined} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(testkit.Centered(func() {
			Segmented(selected, periods, SegmentedProps{Variant: v})
		}), 400, 120)
		day := segment(t, tt, "Day")
		darkest := 255
		for x := day.X; x < day.X+day.W; x++ {
			px := testkit.PixelAt(tt, 400, x, day.Y+day.H/2)
			darkest = min(darkest, int(px.R))
		}
		if darkest > 120 {
			t.Errorf("variant %v: the selected label is hidden (darkest pixel %d)", v, darkest)
		}
	}
}

func TestSegmentedFollowsExternalSelectionWithoutFiringChange(t *testing.T) {
	selected := ui.NewSignal(0)
	changes := 0
	tt := ui.NewTester(testkit.Centered(func() {
		Segmented(selected, periods, SegmentedProps{}).OnChange(func() { changes++ })
	}), 400, 120)
	selected.Set(2)
	tt.Advance(time.Second)
	hasIndicator := func(name string) bool {
		r := segment(t, tt, name)
		return testkit.Near(testkit.PixelAt(tt, 400, r.X+3, r.Y+r.H/2), theme.Light().BgElevated)
	}
	if !hasIndicator("Month") || hasIndicator("Day") || changes != 0 {
		t.Fatalf("external value left Month selected=%v, Day selected=%v, changes=%d", hasIndicator("Month"), hasIndicator("Day"), changes)
	}
	if err := tt.Click("Week"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 1 || changes != 1 {
		t.Fatalf("click left selection=%d and changes=%d", selected.Peek(), changes)
	}
}
