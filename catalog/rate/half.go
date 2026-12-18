package rate

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var half = ui.NewSignal(2.5)

func Half() {
	ui.Column().Style(s.Gap(12)).Children(func() {
		choice.Rate(half, choice.RateProps{AllowHalf: true, Size: 28}).Label("Half stars")
		ui.Textf("%g out of 5", half).Style(s.FontSize(12))
	})
}
