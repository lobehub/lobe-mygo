package checkbox

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var shapes = []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)}

func Shapes() {
	ui.Row().Style(s.Gap(20)).Children(func() {
		choice.Checkbox(shapes[0], "Square", choice.CheckboxProps{})
		choice.Checkbox(shapes[1], "Circle", choice.CheckboxProps{Shape: choice.CheckboxCircle})
		choice.Checkbox(shapes[2], "Large", choice.CheckboxProps{Size: 20})
		choice.Checkbox(shapes[3], "Disabled", choice.CheckboxProps{}).Disabled(true)
	})
}
