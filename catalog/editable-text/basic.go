package editabletext

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var (
	title   = ui.NewSignal("Weekly planning")
	editing = ui.NewSignal(false)
)

func Basic() {
	ui.Column().Style(s.Width(360)).Children(func() {
		field.EditableText(title, editing, field.EditableTextProps{})
	})
}
