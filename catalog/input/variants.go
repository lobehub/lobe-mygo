package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var variantValues = []*ui.Signal[string]{ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")}

func Variants() {
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		field.Input(variantValues[0], field.InputProps{Placeholder: "Outlined"})
		field.Input(variantValues[1], field.InputProps{Placeholder: "Filled", Variant: field.InputFilled})
		field.Input(variantValues[2], field.InputProps{Placeholder: "Borderless", Variant: field.InputBorderless})
	})
}
