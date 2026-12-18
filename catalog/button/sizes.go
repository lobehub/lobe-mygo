package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Sizes() {
	for _, size := range []theme.Size{theme.Small, theme.Middle, theme.Large} {
		ui.Row().Style(s.Gap(8)).Children(func() {
			action.Button("Primary", action.ButtonProps{Variant: action.Primary, Size: size})
			action.Button("Default", action.ButtonProps{Size: size})
			action.Button("Filled", action.ButtonProps{Variant: action.Filled, Size: size})
		})
	}
}
