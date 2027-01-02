package divider

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(16), s.Width(420)).Children(func() {
		ui.Text("Sign in with your work email.").Style(s.TextColor(tk.TextSecondary))
		layout.Divider(layout.DividerProps{})
		ui.Text("Or use a passkey on this device.").Style(s.TextColor(tk.TextSecondary))
		layout.Divider(layout.DividerProps{Dashed: true})
		layout.Divider(layout.DividerProps{Label: "OR"})
	})
}
