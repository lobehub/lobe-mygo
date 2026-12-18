package alert

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
)

var dismissed = ui.NewSignal(false)

func Description() {
	ui.Column().Style(s.Gap(12), s.Width(480)).Children(func() {
		feedback.Alert("Scheduled maintenance", feedback.AlertProps{
			Type:        feedback.Warning,
			Description: "The service is read only on Sunday from 02:00 to 03:00 UTC while the database moves to a new region.",
			Closed:      dismissed,
		})
		ui.Show(dismissed.Get, func() {
			ui.Text("Dismissed. Reload the demo to see it again.")
		})
	})
}
