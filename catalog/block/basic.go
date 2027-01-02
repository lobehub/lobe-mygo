package block

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	clicks := ui.NewSignal(0)
	tk := theme.TokensOf()
	card := func(title string, p layout.BlockProps) {
		b := layout.Block(p).Key(title).Style(s.Width(160), s.Height(96)).Style(s.Padding(16)).Style(s.Gap(4))
		b.Children(func() {
			ui.Text(title).Style(s.FontWeight(500))
			ui.Text("Block surface").Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
		})
		b.OnClick(func() {
			clicks.Set(clicks.Peek() + 1)
		})
	}
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			card("Filled", layout.BlockProps{})
			card("Outlined", layout.BlockProps{Variant: layout.BlockOutlined})
			card("Borderless", layout.BlockProps{Variant: layout.BlockBorderless})
		})
		ui.Row().Style(s.Gap(16)).Children(func() {
			card("Clickable", layout.BlockProps{Clickable: true})
			card("Outlined click", layout.BlockProps{Variant: layout.BlockOutlined, Clickable: true})
			card("Shadow", layout.BlockProps{Variant: layout.BlockOutlined, Shadow: true})
		})
		ui.Textf("Clicks: %d", clicks).Style(s.TextColor(tk.TextSecondary))
	})
}
