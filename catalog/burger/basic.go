package burger

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var items = []display.ListItem{
	{Key: "chat", Label: "Chat", Icon: lucide.MessageSquare()},
	{Key: "discover", Label: "Discover", Icon: lucide.Compass()},
	{Key: "files", Label: "Files", Icon: lucide.Folder()},
	{Divider: true},
	{Key: "settings", Label: "Settings", Icon: lucide.Settings()},
}

func Basic() {
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))
	active, fullscreen := ui.NewSignal("chat"), ui.NewSignal(false)
	open := ui.NewSignal(false)
	root.Children(func() {
		ui.Row().Style(s.Height(64), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.Gap(8), s.NoShrink(true), s.BorderColor(tk.BorderSecondary), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("LobeHub").Style(s.FontSize(16), s.FontWeight(700), s.Grow(1))
			ui.Dynamic(func() {
				nav.Burger(open, nav.BurgerProps{Items: items, Active: active.Get(), Fullscreen: fullscreen.Get(),
					OnSelect: active.Set,
					Footer: func() {
						action.Button("Sign in", action.ButtonProps{Variant: action.Primary}).Style(s.Grow(1))
					}})
			})
		})
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Textf("Page: %s", active).Style(s.TextColor(tk.TextSecondary))
			ui.DynamicOn(fullscreen.Get, func(enabled bool) {
				label := "Fullscreen menu"
				if enabled {
					label = "Drawer under the header"
				}
				action.Button(label, action.ButtonProps{}).OnClick(func() {
					fullscreen.Set(!enabled)
				})
			})
		})
	})
}
