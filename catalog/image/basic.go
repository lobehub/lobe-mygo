package image

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		display.Image(wave(), display.ImageProps{Width: 360, Height: 240, Alt: "The Great Wave off Kanagawa"}).Key("wave")
		display.Image(crest(), display.ImageProps{Size: 240, Alt: "The wave's crest"}).Key("crest")
	})
}
