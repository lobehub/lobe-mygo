package datepicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var (
	due      = ui.NewSignal(time.Time{})
	launch   = ui.NewSignal(time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local))
	reminder = ui.NewSignal(time.Time{})
)

func Basic() {
	ui.Column().Style(s.Gap(12), s.Width(260), s.Height(440)).Children(func() {
		field.DatePicker(due, field.DatePickerProps{AllowClear: true}).Label("Due date")
		field.DatePicker(launch, field.DatePickerProps{Format: "Jan 2, 2006", Variant: field.InputFilled}).Label("Launch")
		field.DatePicker(reminder, field.DatePickerProps{Size: theme.Small, Placeholder: "Remind me on"}).Label("Reminder")
	})
}
