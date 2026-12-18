package image

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var downloads int

func Gallery() {
	tk := theme.TokensOf()
	pictures := []struct {
		src func() ui.ImageSource
		alt string
	}{{wave, "The Great Wave"}, {crest, "The crest"}, {fuji, "Mount Fuji"}}
	save := func(ui.ImageSource) { downloads++ }
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		display.ImageGroup(func(g *display.ImageGallery) {
			for i, p := range pictures {
				display.Image(p.src(), display.ImageProps{Width: 160, Height: 120, Alt: p.alt, Gallery: g, OnDownload: save}).Key(i)
			}
		}).Style(s.Direction(s.Horizontal)).Style(s.Gap(12))
		ui.Text("Downloads asked for: "+strconv.Itoa(downloads)).Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
	})
}
