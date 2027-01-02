package steps

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/nav"
)

func Vertical() {
	ui.Row().Style(s.Gap(48), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(220)).Children(func() {
			nav.Steps(nav.StepsProps{Vertical: true, Current: 2, Items: []nav.StepItem{
				{Title: "Upload", Description: "report.pdf, 2.4 MB"},
				{Title: "Parse", Description: "Split into 38 chunks"},
				{Title: "Embed", Description: "Failed to reach the model", Status: nav.StepError},
				{Title: "Index"},
			}}).Key("default")
		})
		ui.Column().Style(s.Width(220)).Children(func() {
			nav.Steps(nav.StepsProps{Vertical: true, Dot: true, Current: 1, Items: []nav.StepItem{
				{Title: "Ordered", Description: "Nov 6"},
				{Title: "Shipped", Description: "Nov 7"},
				{Title: "Delivered"},
			}}).Key("dot")
		})
	})
}
