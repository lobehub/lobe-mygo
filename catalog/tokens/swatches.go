package tokens

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var groups = []string{"Text", "Bg", "Fill", "Border", "Primary", "Error", "Warning", "Success", "Info"}

func Swatches() {
	tk := theme.TokensOf()
	names := theme.ColorTokenNames()
	ui.ScrollView().Style(s.AlignSelf(s.Stretch), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Gap(24), s.Padding(4)).Children(func() {
			for _, group := range groups {
				ui.Column().Style(s.Gap(12)).Children(func() {
					ui.Text(group).Style(s.FontSize(tk.FontSizeLG), s.FontWeight(600))
					ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
						for _, name := range names {
							if strings.HasPrefix(name, group) {
								color, _ := tk.Color(name)
								swatch(tk, name, color)
							}
						}
					})
				})
			}
		})
	})
}

func swatch(tk *theme.Tokens, name string, color s.Color) {
	ui.Row().Key(name).Style(s.Width(216), s.Gap(10)).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(tk.BorderRadiusSM), s.Background(color), s.BorderWidth(1), s.BorderColor(tk.FillBorder()))
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(name).Style(s.FontSize(tk.FontSizeSM), s.FontWeight(500))
			ui.Text(cssValue(color)).Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.TextTertiary))
		})
	})
}

func cssValue(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	alpha := strconv.FormatFloat(float64(c.A)/255, 'f', 2, 64)
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, alpha)
}
