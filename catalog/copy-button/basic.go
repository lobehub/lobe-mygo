package copybutton

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text("npm i @lobehub/ui").Style(s.Font("monospace"), s.FontSize(13))
		action.CopyButton("npm i @lobehub/ui", action.CopyButtonProps{})
		action.CopyButton("npm i @lobehub/ui", action.CopyButtonProps{Variant: action.ActionIconFilled, Size: theme.Small}).Key("filled")
	})
}
