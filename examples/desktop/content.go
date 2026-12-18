package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func contentCard() {
	tk := theme.TokensOf()
	key := state.current()
	r := routeOf(key)
	edge := tk.Border
	if tk.Dark {
		edge = tk.BorderSecondary
	}
	margin := s.Dynamic(func() s.Attr {
		if state.sidebarOpen.Get() {
			return s.Margin(0, 8, 8, 0)
		}
		return s.Margin(0, 8, 8, 8)
	})
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), margin, s.Radius(tk.BorderRadiusLG), s.Background(tk.BgContainer), s.BorderWidth(1), s.BorderColor(edge), s.Overflow(s.Clip)).
		Children(func() {
			ui.Row().Style(s.Height(46), s.NoShrink(true), s.Padding(8), s.Gap(4), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					if r.header != nil {
						r.header()
					}
				})
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					action.ActionIcon(lucide.SlidersHorizontal(), small(tr().HeaderCustomize()))
				})
			})
			ui.ScrollView().Key("page-"+key).Style(s.Grow(1), s.Basis(0)).Children(func() { r.view() })
		})
}
