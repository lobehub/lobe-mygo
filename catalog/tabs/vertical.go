package tabs

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var verticalTab = ui.NewSignal(0)

func Vertical() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(420)).Children(func() {
		nav.Tabs(verticalTab, nav.TabsProps{Items: items[:3], Vertical: true}, func(i int) {
			ui.Text(panels[i]).Style(s.TextColor(tk.TextSecondary))
		})
	})
}
