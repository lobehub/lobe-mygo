package alert

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
)

func Basic() {
	ui.Column().Style(s.Gap(12), s.Width(480)).Children(func() {
		feedback.Alert("A new version is ready to install.", feedback.AlertProps{})
		feedback.Alert("Your changes were saved.", feedback.AlertProps{Type: feedback.Success})
		feedback.Alert("Your plan renews in 3 days.", feedback.AlertProps{Type: feedback.Warning})
		feedback.Alert("The upload failed. Check your connection.", feedback.AlertProps{Type: feedback.Error})
		feedback.Alert("This workspace is read only.", feedback.AlertProps{Type: feedback.Secondary})
	})
}
