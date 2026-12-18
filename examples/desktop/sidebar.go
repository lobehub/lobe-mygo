package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/examples/desktop/locales"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var navRoutes = []string{routeSearch, routeHome, routeTasks, routeProjects, routeDocs}

var workspaces = []string{"Acme", "Personal"}

type sidebarGroup struct {
	name    string
	label   text
	members []string
	people  bool
}

var sidebarGroups = []sidebarGroup{
	{name: "private", label: locales.Messages.GroupPrivate, members: []string{"Design", "Notes"}},
	{name: "workspace", label: locales.Messages.GroupWorkspace, members: []string{"Anna", "Ben", "Chloe"}, people: true},
}

func sidebar() {
	layout.DraggablePanel(state.sidebarWidth, state.sidebarOpen, layout.DraggablePanelProps{
		Placement: layout.Left,
		MinSize:   240,
		MaxSize:   400,
		NoToggle:  true,
		NoBorder:  true,
	}, func() {
		tk := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.TextColor(tk.TextSecondary)).Children(func() {
			sidebarHeader(tk)
			ui.ScrollView().Style(s.Grow(1), s.Basis(0)).Children(func() {
				ui.Column().Style(s.Padding(0, 4, 0, 4), s.Gap(8)).Children(func() {
					ui.Column().Style(s.Gap(1)).Children(func() {
						for _, key := range navRoutes {
							r := routeOf(key)
							navItem(tk, navItemProps{label: r.label(), icon: r.icon(), active: state.current() == key}).Key(key).OnClick(func() { state.navigate(key) })
						}
					})
					for _, g := range sidebarGroups {
						groupSection(tk, g)
					}
				})
			})
			sidebarFooter()
		})
	})
}

func sidebarHeader(tk *theme.Tokens) {
	ui.Row().Style(s.NoShrink(true), s.Padding(8, 6), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		workspaceSwitcher(tk)
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			ui.Box().Children(func() {
				bell := action.ActionIcon(lucide.Bell(), action.ActionIconProps{BlockSize: 28, GlyphSize: 16, Title: tr().RouteNotifications()})
				bell.OnClick(func() {
					state.navigate(routeNotifications)
				})
				ui.Box().Style(s.Position(s.Absolute), s.Top(2), s.Right(2), s.Width(8), s.Height(8), s.Radius(4), s.Background(tk.Error)).IgnoreInput(true)
			})
		})
	})
}

var caret = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M7 3.5v17a1 1 0 0 0 1.5.86l14-8.5a1 1 0 0 0 0-1.72l-14-8.5A1 1 0 0 0 7 3.5z" fill="currentColor"/></svg>`))

func groupSection(tk *theme.Tokens, g sidebarGroup) {
	folded := state.folded[g.name]
	label := g.label(tr())
	ui.Column().Style(s.Gap(1)).Children(func() {
		head := ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Justify(s.Start), s.Padding(4, 4, 4, 8), s.Radius(tk.BorderRadius), s.Cursor(s.CursorPointer), s.FontSize(tk.FontSizeSM), s.FontWeight(500), s.TextColor(tk.TextDescription))
		head.Style(s.Hover(s.Background(tk.FillTertiary)))
		head.Children(func() {
			ui.Text(label)
			turn := float32(90)
			if folded {
				turn = 0
			}
			ui.Row().Style(s.Width(18), s.Height(18), s.Margin(0, 0, 0, -6), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(caret).Style(s.FontSize(7)).Style(s.Rotate(turn))
			})
		})
		head.OnClick(func() {
			state.folded[g.name] = !folded
			state.update()
		})
		if folded {
			return
		}
		for _, m := range g.members {
			p := navItemProps{label: m, icon: lucide.Hash(), active: state.current() == pageRoute(m)}
			if g.people {
				p.icon = nil
				p.avatar = func() { display.Avatar(m, display.AvatarProps{Size: 22, Shape: display.AvatarSquare}) }
			}
			navItem(tk, p).Key(m).OnClick(func() { state.navigate(pageRoute(m)) })
		}
	})
}

func sidebarFooter() {
	ui.Row().Style(s.NoShrink(true), s.Padding(8), s.Gap(2), s.Align(s.Center)).Children(func() {
		action.ActionIcon(lucide.CircleHelp(), action.ActionIconProps{GlyphSize: 16, Title: tr().SidebarHelp()}).OnClick(func() {
			state.navigate(routeDocs)
		})
	})
}
