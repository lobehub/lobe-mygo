package colorpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var (
	brand   = ui.NewSignal(s.Hex("#1677ff"))
	overlay = ui.NewSignal(s.RGBA(114, 46, 209, 0.6))
	presets = []s.Color{
		s.Hex("#f5222d"), s.Hex("#fa541c"), s.Hex("#fa8c16"), s.Hex("#fadb14"), s.Hex("#52c41a"),
		s.Hex("#13c2c2"), s.Hex("#1677ff"), s.Hex("#722ed1"), s.Hex("#eb2f96"),
	}
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Height(420), s.Align(s.Start)).Children(func() {
		choice.ColorPicker(brand, choice.ColorPickerProps{Presets: presets}).Label("Brand color")
		choice.ColorPicker(overlay, choice.ColorPickerProps{Alpha: true, Presets: presets}).Label("Overlay color")
	})
}
