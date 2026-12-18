package slider

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var (
	temperature = ui.NewSignal(0.7)
	maxTokens   = ui.NewSignal(4096.0)
	locked      = ui.NewSignal(30.0)
)

func Basic() {
	ui.Column().Style(s.Gap(20), s.Width(360)).Children(func() {
		row := func(label, format string, value *ui.Signal[float64], slider func()) {
			ui.Column().Key(label).Style(s.Gap(6)).Children(func() {
				ui.Row().Style(s.Justify(s.SpaceBetween), s.FontSize(12)).Children(func() {
					ui.Text(label)
					ui.Textf(format, value)
				})
				slider()
			})
		}
		row("Temperature", "%.1f", temperature, func() {
			choice.Slider(temperature, choice.SliderProps{Max: 2, Step: 0.1}).Label("Temperature")
		})
		row("Max tokens", "%.0f", maxTokens, func() {
			choice.Slider(maxTokens, choice.SliderProps{Min: 256, Max: 8192, Step: 256}).Label("Max tokens")
		})
		row("Disabled", "%.0f", locked, func() {
			choice.Slider(locked, choice.SliderProps{Disabled: true}).Label("Disabled")
		})
	})
}
