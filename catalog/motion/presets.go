package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Presets() {
	names := []string{"Popup", "Tooltip", "Modal", "Drawer", "Toast", "Collapse"}
	shown := make(map[string]*ui.Signal[bool], len(names))
	for _, name := range names {
		shown[name] = ui.NewSignal(false)
	}
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Justify(s.Center)).Children(func() {
		for _, name := range names {
			ui.DynamicOn(shown[name].Get, func(visible bool) {
				variant := action.Default
				if visible {
					variant = action.Primary
				}
				action.Button(name, action.ButtonProps{Variant: variant, Size: theme.Small}).Key(name).OnClick(func() {
					shown[name].Set(!shown[name].Peek())
				})
			})
		}
	})

	stage := ui.Box().Style(s.AlignSelf(s.Stretch), s.Height(260), s.Radius(tk.BorderRadiusLG), s.Background(tk.BgLayout), s.BorderWidth(1), s.BorderColor(tk.FillBorder()), s.Overflow(s.Clip))
	stage.Children(func() {
		ui.Show(shown["Collapse"].Get, func() {
			ui.Column().Key("collapse").Style(s.Position(s.Absolute), s.Top(16), s.Left(16), s.Width(200), s.Padding(12), s.Gap(6), s.Radius(tk.BorderRadius), s.Background(tk.BgContainer)).Style(motion.Collapse()).
				Children(func() {
					ui.Text("Collapse").Style(s.FontWeight(600))
					ui.Text("Height grows in while the content rises 6 DIPs.").Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.TextSecondary))
				})
		})
		ui.Show(shown["Popup"].Get, func() {
			card(tk, "popup", "Popup").Style(s.Position(s.Absolute), s.Top(16), s.Left(420)).Style(motion.Popup())
		})
		ui.Show(shown["Tooltip"].Get, func() {
			ui.Text("Tooltip").Key("tooltip").Style(s.Position(s.Absolute), s.Top(110), s.Left(32), s.Padding(4, 8), s.Radius(tk.BorderRadiusSM), s.Background(tk.BgSpotlight), s.TextColor(s.RGB(255, 255, 255)), s.FontSize(tk.FontSizeSM)).Style(motion.Tooltip())
		})
		ui.Show(shown["Toast"].Get, func() {
			card(tk, "toast", "Toast").Style(s.Position(s.Absolute), s.Bottom(16), s.Left(16)).Style(motion.Toast(motion.Bottom))
		})
		ui.Show(shown["Modal"].Get, func() {
			ui.Box().Key("backdrop").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Background(tk.BgMask)).Style(motion.Backdrop())
			card(tk, "modal", "Modal").Style(s.Position(s.Absolute), s.Top(80), s.Left(160), s.Width(220)).Style(motion.Modal())
		})
		ui.Show(shown["Drawer"].Get, func() {
			ui.Column().Key("drawer").Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Width(180), s.Padding(16), s.Background(tk.BgElevated), s.BorderColor(tk.FillBorder()), s.BorderWidth(0, 0, 0, 1)).
				Style(motion.Drawer(motion.Right)).
				Children(func() { ui.Text("Drawer").Style(s.FontWeight(600)) })
		})
	})
}

func card(tk *theme.Tokens, key, title string) ui.Element {
	return ui.Column().Key(key).Style(s.Padding(12), s.Gap(4), s.Radius(tk.BorderRadius), s.Background(tk.BgElevated), s.BorderWidth(1), s.BorderColor(tk.FillBorder()), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: s.RGBA(0, 0, 0, 0.12)})).
		Children(func() {
			ui.Text(title).Style(s.FontWeight(600))
			ui.Text("lobe motion preset").Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.TextSecondary))
		})
}
