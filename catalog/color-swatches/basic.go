package colorswatches

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var (
	accent  = ui.NewSignal(s.Hex("#1677ff"))
	label   = ui.NewSignal(s.Hex("#52c41a"))
	palette = []choice.ColorSwatch{
		{Color: s.Hex("#f5222d"), Title: "Red"}, {Color: s.Hex("#fa8c16"), Title: "Orange"},
		{Color: s.Hex("#fadb14"), Title: "Yellow"}, {Color: s.Hex("#52c41a"), Title: "Green"},
		{Color: s.Hex("#13c2c2"), Title: "Cyan"}, {Color: s.Hex("#1677ff"), Title: "Blue"},
		{Color: s.Hex("#722ed1"), Title: "Purple"}, {Color: s.Hex("#eb2f96"), Title: "Magenta"},
		{Color: s.Transparent, Title: "None"},
	}
)

func Basic() {
	ui.Column().Style(s.Gap(16), s.Height(440)).Children(func() {
		choice.ColorSwatches(accent, choice.ColorSwatchesProps{Colors: palette, EnableColorPicker: true}).Label("Accent")
		choice.ColorSwatches(label, choice.ColorSwatchesProps{Colors: palette, Square: true, Size: 28}).Label("Label")
	})
}
