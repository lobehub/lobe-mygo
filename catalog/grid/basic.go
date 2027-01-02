package grid

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	tk := theme.TokensOf()
	layout.Grid(layout.GridProps{}).Children(func() {
		for i := range 6 {
			ui.Column().Key(i).Style(s.Gap(4), s.Padding(16), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillQuaternary)).Children(func() {
				ui.Textf("Agent %d", i+1).Style(s.FontWeight(600))
				ui.Text("Drafts replies and keeps notes.").Style(s.TextColor(tk.TextSecondary))
			})
		}
	})
}
