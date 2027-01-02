package inputnumber

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var (
	quantity = ui.NewSignal(3.0)
	price    = ui.NewSignal(19.9)
	small    = ui.NewSignal(1.0)
)

func Basic() {
	ui.Column().Style(s.Gap(12), s.Width(240)).Children(func() {
		field.InputNumber(quantity, field.InputNumberProps{Min: 1, Max: 10}).Label("Quantity")
		field.InputNumber(price, field.InputNumberProps{Step: 0.1, Precision: 2, Variant: field.InputFilled}).Label("Price")
		field.InputNumber(small, field.InputNumberProps{Size: theme.Small}).Label("Small")
		ui.Textf("Quantity %g · Price %.2f", quantity, price).Style(s.FontSize(12))
	})
}
