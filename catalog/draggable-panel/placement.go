package draggablepanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var (
	navSize     = ui.NewSignal(float32(220))
	navExpanded = ui.NewSignal(true)
)

func Placement() {
	tk := theme.TokensOf()
	frame(tk, func() {
		layout.DraggablePanel(navSize, navExpanded, layout.DraggablePanelProps{Placement: layout.Left, CollapseThreshold: 120}, func() {
			ui.Column().Style(s.Padding(16), s.Gap(6)).Children(func() {
				ui.Text("Sessions").Style(s.FontWeight(600))
				ui.Text("Drag below 120 DIPs to collapse.").Style(s.TextColor(tk.TextSecondary))
			})
		})
		ui.Column().Style(s.Grow(1), s.Padding(16)).Children(func() {
			ui.Text("Main content").Style(s.TextColor(tk.TextSecondary))
		})
	})
}
