package alert

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
)

func Variants() {
	ui.Column().Style(s.Gap(12), s.Width(480)).Children(func() {
		feedback.Alert("Soft tints the surface with the type's color.", feedback.AlertProps{Type: feedback.Success})
		feedback.Alert("Outlined draws a border instead.", feedback.AlertProps{Type: feedback.Success, Variant: feedback.Outlined})
		feedback.Alert("Plain shows the icon and text alone.", feedback.AlertProps{Type: feedback.Success, Variant: feedback.Plain})
	})
}
