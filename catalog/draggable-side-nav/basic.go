package draggablesidenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var agents = []struct{ avatar, name, subtitle string }{
	{"👨‍💼", "LiJian", ""},
	{"👩‍💼", "Rene Wang", "Playing Cursor"},
	{"🤖", "Carl-bot", "Playing /games | carl.gg"},
	{"👔", "Arvin Xu", ""},
	{"🎨", "cy948", ""},
	{"💻", "Wuxh", "Coding"},
	{"🎬", "Brandon Studio", ""},
	{"🌙", "Tsuki", ""},
}

type state struct {
	width    *ui.Signal[float32]
	expanded *ui.Signal[bool]
	active   *ui.Signal[string]
}

func header(st *state, nav layout.SideNavState) {
	ui.Column().Children(func() {
		ui.Row().Style(s.Padding(4), s.Margin(4), s.Gap(8), s.Align(s.Center)).Children(func() {
			display.Avatar("🐶", display.AvatarProps{Size: 36, Background: theme.TokensOf().Blue})
			if nav.Expanded {
				ui.Row().Style(s.Grow(1), s.Basis(0), s.Gap(8), s.Align(s.Center), ui.LiveOpacity(func() float32 {
					return 1 - nav.CollapseReader.Get()
				})).Children(func() {
					ui.Text("Canis workspace").Style(s.SingleLine(true), s.Grow(1), s.Basis(0))
					action.ActionIcon(lucide.ChevronDown(), action.ActionIconProps{Size: theme.Small})
				})
			}
		})
		items := []display.ListItem{
			{Key: "home", Label: "Home", Icon: lucide.House()},
			{Key: "integrations", Label: "Integrations", Icon: lucide.SquareDashedBottom()},
			{Key: "community", Label: "Community", Icon: lucide.Users()},
		}
		display.List(rail(items, st, nav))
	})
}

func rail(items []display.ListItem, st *state, nav layout.SideNavState) display.ListProps {
	return display.ListProps{Items: items, ActiveReader: st.active, CollapseReader: nav.CollapseReader, RailWidth: nav.RailWidth, OnSelect: st.active.Set}
}

func body(st *state, nav layout.SideNavState) {
	items := []display.ListItem{
		{Key: "repo-1", Label: "Repo 1", Icon: lucide.Folder()},
		{Key: "repo-2", Label: "Repo 2", Icon: lucide.Folder()},
		{Divider: true},
	}
	for _, a := range agents {
		items = append(items, display.ListItem{Key: a.name, Label: a.name, Description: a.subtitle,
			Avatar: func() { display.Avatar(a.avatar, display.AvatarProps{Size: 36}) }})
	}
	display.List(rail(items, st, nav))
}

func Basic() {
	tk := theme.TokensOf()
	root := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Stretch))
	st := &state{width: ui.NewSignal(float32(300)), expanded: ui.NewSignal(true), active: ui.NewSignal("home")}
	root.Children(func() {
		layout.DraggableSideNav(st.width, st.expanded, layout.DraggableSideNavProps{
			MaxWidth: 320,
			MinWidth: 54,
			Header:   func(nav layout.SideNavState) { header(st, nav) },
			Footer:   func(layout.SideNavState) { ui.Row().Style(s.Padding(8)) },
		}, func(nav layout.SideNavState) { body(st, nav) })
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Padding(24), s.Gap(16), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Text("DraggableSideNav Demo").Style(s.FontSize(20), s.FontWeight(700))
				ui.Text("A workspace-style side panel with draggable resize").Style(s.TextColor(tk.TextSecondary))
			})
			ui.Textf("Active: %s", st.active).Style(s.FontWeight(500))
			ui.DynamicOn(st.expanded.Get, func(open bool) {
				label := "Collapse sidebar"
				if !open {
					label = "Expand sidebar"
				}
				action.Button(label, action.ButtonProps{Variant: action.Primary}).OnClick(func() {
					st.expanded.Set(!open)
				})
			})
			ui.Text("Hover the edge to reveal the toggle, drag it to resize, or drag it under a third of the way to collapse.").
				Style(s.FontSize(12), s.TextColor(tk.TextTertiary))
		})
	})
}
