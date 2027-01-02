package header

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func logo() {
	ui.Text("LobeHub").Style(s.FontSize(18), s.FontWeight(700))
}

func actions() {
	action.ActionIcon(lucide.Search(), action.ActionIconProps{Title: "Search"})
	action.ActionIcon(lucide.Moon(), action.ActionIconProps{Title: "Theme"})
}

func Basic() {
	tk := theme.TokensOf()
	ui.Column().Style(s.AlignSelf(s.Stretch), s.Gap(24)).Children(func() {
		layout.Header(layout.HeaderProps{
			Logo: func() { logo() },
			Nav: func() {
				ui.Row().Style(s.Gap(24)).Children(func() {
					for _, l := range []string{"Components", "Docs", "Changelog"} {
						ui.Text(l).Style(s.TextColor(tk.TextSecondary))
					}
				})
			},
			Actions: func() { actions() },
		})
		layout.Header(layout.HeaderProps{
			Mobile:  true,
			Nav:     func() { action.ActionIcon(lucide.Menu(), action.ActionIconProps{Title: "Menu"}) },
			Logo:    func() { ui.Row().Style(s.Grow(1), s.Justify(s.Center)).Children(func() { logo() }) },
			Actions: func() { actions() },
		})
	})
}
