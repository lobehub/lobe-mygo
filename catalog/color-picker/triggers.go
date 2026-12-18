package colorpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var (
	text      = ui.NewSignal(s.Hex("#13c2c2"))
	highlight = ui.NewSignal(s.RGBA(250, 219, 20, 0.5))
	small     = ui.NewSignal(s.Hex("#eb2f96"))
)

func Triggers() {
	ui.Row().Style(s.Gap(16), s.Height(420), s.Align(s.Start)).Children(func() {
		choice.ColorPicker(text, choice.ColorPickerProps{Trigger: choice.ColorTriggerField}).Label("Text color")
		choice.ColorPicker(highlight, choice.ColorPickerProps{Trigger: choice.ColorTriggerField, Alpha: true}).Label("Highlight")
		choice.ColorPicker(small, choice.ColorPickerProps{Trigger: choice.ColorTriggerChip, Size: theme.Small}).Label("Tag color")
	})
}
