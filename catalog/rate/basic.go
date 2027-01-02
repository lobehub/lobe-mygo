package rate

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

var (
	stars  = ui.NewSignal(3.0)
	hearts = ui.NewSignal(2.0)
)

func Basic() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		choice.Rate(stars, choice.RateProps{}).Label("Rating")
		choice.Rate(hearts, choice.RateProps{Character: lucide.Heart(), Color: s.Hex("#f5222d"), Size: 24}).Label("Love")
		fixed := ui.NewSignal(4.0)
		choice.Rate(fixed, choice.RateProps{Disabled: true}).Label("Read only")
		ui.Textf("%g stars · %g hearts", stars, hearts).Style(s.FontSize(12))
	})
}
