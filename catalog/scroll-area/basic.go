package scrollarea

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	tk := theme.TokensOf()
	layout.ScrollArea(layout.ScrollAreaProps{Fade: true}, func() {
		ui.Column().Style(s.Gap(2), s.Padding(4)).Children(func() {
			for i := range 40 {
				ui.Row().Key(i).Style(s.Padding(8, 12), s.Radius(tk.BorderRadiusSM), s.Background(tk.FillQuaternary)).Children(func() {
					ui.Textf("Message %d", i+1)
				})
			}
		})
	}).Style(s.Width(360)).Style(s.Height(240))
}
