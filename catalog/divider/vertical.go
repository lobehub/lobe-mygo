package divider

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Vertical() {
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(10)).Children(func() {
		for i, label := range []string{"Edit", "View", "Help"} {
			if i > 0 {
				layout.Divider(layout.DividerProps{Vertical: true}).Key(i)
			}
			ui.Text(label).Key(label).Style(s.TextColor(tk.TextSecondary))
		}
	})
}
