package field

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type DatePickerProps struct {
	// Placeholder shows while no day is chosen: "Select date" when empty.
	Placeholder string
	// Format writes the chosen day in the trigger, as time.Format takes it: "2006-01-02" when
	// empty.
	Format string
	// AllowClear adds a button that empties the value.
	AllowClear bool
	// DisabledDate reports the days that cannot be chosen, as the Calendar's.
	DisabledDate func(day time.Time) bool
	// WeekStart is the first day of each week: Sunday when zero.
	WeekStart time.Weekday
	// NoToday hides the calendar's Today button.
	NoToday bool
	// Variant picks the trigger's surface, as Input's.
	Variant InputVariant
	// Size sets the trigger's height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
	// Disabled keeps the picker from opening.
	Disabled bool
}

// DatePicker chooses a day into the bound value, the zero time while none is chosen, from a Calendar that
// opens below its trigger and closes once a day is chosen. It returns the trigger.
func DatePicker(value *ui.Signal[time.Time], p DatePickerProps) ui.Element {
	tk := theme.TokensOf()
	format, placeholder := p.Format, p.Placeholder
	if format == "" {
		format = "2006-01-02"
	}
	if placeholder == "" {
		placeholder = l10n.Text("datePickerPlaceholder")
	}
	box := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center))
	open, focused := ui.NewSignal(false), ui.NewSignal(false)
	var trigger ui.Element
	box.Children(func() {
		trigger = styleFieldRow(ui.ButtonBase(), tk, p.Size).
			Style(s.Grow(1), s.Gap(8), s.Cursor(s.CursorPointer)).FocusRing(false).OnFocus(focused.Set)
		if p.Disabled {
			trigger.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
			box.Style(ui.LiveOpacity(0.5))
		}
		clearable := func() bool { return p.AllowClear && !value.Get().IsZero() && !p.Disabled }
		trigger.Children(func() {
			ui.Text(func() string {
				if date := value.Get(); !date.IsZero() {
					return date.Format(format)
				}
				return placeholder
			}).Style(s.TextColor(func() s.Color {
				if value.Get().IsZero() {
					return tk.TextPlaceholder
				}
				return tk.Text
			}), s.FontFeatures("tnum"), s.Grow(1), s.SingleLine(true))
			ui.Icon(lucide.Calendar()).Style(s.TextColor(tk.TextTertiary), s.NoShrink(true), s.Opacity(func() float32 {
				if clearable() {
					return 0
				}
				return 1
			}))
		})
		styleField(trigger, p.Variant, nil, func() bool { return open.Get() || focused.Get() })
		ui.Show(clearable, func() {
			ui.ButtonBase().Label(l10n.Text("clear")).Style(s.Position(s.Absolute), s.Right(10), s.Top(0),
				s.Bottom(0), s.Width(16), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.TextColor(tk.TextTertiary), s.Hover(s.TextColor(tk.TextSecondary))).
				OnClick(func() { value.Set(time.Time{}) }).Children(func() { ui.Icon(lucide.CircleX()).Style(s.FontSize(14)) })
		})
		if !p.Disabled {
			trigger.OnClick(func() { open.Set(!open.Peek()) })
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				panel.Style(s.Radius(16), s.Background(tk.BgElevated), motion.Popup())
				tk.Elevate(panel, theme.BoxShadowSecondary)
				panel.Children(func() {
					calendar(value, CalendarProps{DisabledDate: p.DisabledDate, WeekStart: p.WeekStart, NoToday: p.NoToday}, func() { open.Set(false) })
				})
			}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
		}
	})
	return trigger
}
