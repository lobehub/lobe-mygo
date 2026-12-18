package sidenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var tabs = []struct {
	key, title string
	icon       func() *ui.SVG
}{
	{"chat", "Chat", lucide.MessageSquare},
	{"discover", "Discover", lucide.Compass},
	{"files", "Files", lucide.Folder},
}

func Basic() {
	tk := theme.TokensOf()
	root := ui.Row().Style(s.AlignSelf(s.Stretch), s.Height(640), s.Radius(12), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary))
	active := ui.NewSignal("chat")
	root.Children(func() {
		layout.SideNav(layout.SideNavProps{
			Avatar: func() { display.Avatar("🤯", display.AvatarProps{Size: 40, Shape: display.AvatarCircle}) },
			TopActions: func() {
				for _, t := range tabs {
					ui.DynamicOn(func() bool { return active.Get() == t.key }, func(selected bool) {
						b := action.ActionIcon(t.icon(), action.ActionIconProps{Title: t.title, Size: theme.Large, Active: selected}).Key(t.key)
						b.OnClick(func() {
							active.Set(t.key)
						})
					})
				}
			},
			BottomActions: func() {
				action.ActionIcon(lucide.CircleHelp(), action.ActionIconProps{Title: "Help"})
				action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Settings"})
			},
		})
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Textf("Tab: %s", active).Style(s.TextColor(tk.TextSecondary))
		})
	})
}
