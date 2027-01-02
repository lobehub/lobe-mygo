package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
)

func Variants() {
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		action.Button("Primary", action.ButtonProps{Variant: action.Primary})
		action.Button("Default", action.ButtonProps{Variant: action.Default})
		action.Button("Dashed", action.ButtonProps{Variant: action.Dashed})
		action.Button("Filled", action.ButtonProps{Variant: action.Filled})
		action.Button("Text", action.ButtonProps{Variant: action.Text})
		action.Button("Link", action.ButtonProps{Variant: action.Link})
	})
}
