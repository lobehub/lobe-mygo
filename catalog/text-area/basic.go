package textarea

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var notes, feedback = ui.NewSignal(""), ui.NewSignal("")

func Basic() {
	ui.Column().Style(s.Gap(12), s.Width(360)).Children(func() {
		field.TextArea(notes, field.TextAreaProps{Placeholder: "Grows from 2 to 6 lines", MaxRows: 6})
		field.TextArea(feedback, field.TextAreaProps{Placeholder: "Filled", Variant: field.InputFilled})
	})
}
