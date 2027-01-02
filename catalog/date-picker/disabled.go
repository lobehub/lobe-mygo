package datepicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var meeting = ui.NewSignal(time.Time{})

func Disabled() {
	ui.Column().Style(s.Width(260), s.Height(440)).Children(func() {
		field.DatePicker(meeting, field.DatePickerProps{
			Placeholder: "Pick a weekday",
			WeekStart:   time.Monday,
			DisabledDate: func(d time.Time) bool {
				return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
			},
		}).Label("Meeting")
	})
}
