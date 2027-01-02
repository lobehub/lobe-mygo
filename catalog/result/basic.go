package result

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
)

var status = ui.NewSignal(1)

func Basic() {
	ui.Column().Style(s.Gap(16), s.Width(420), s.Align(s.Center)).Children(func() {
		action.Segmented(status, []string{"Info", "Success", "Warning", "Error"}, action.SegmentedProps{})
		texts := [][2]string{
			{"Your workspace is ready", "Invite your team to start building agents together."},
			{"Payment received", "A receipt for $20.00 is on its way to your inbox."},
			{"Your plan renews in 3 days", "Update your payment method to keep your agents running."},
			{"The deploy failed", "The build ran out of memory. Check the logs and try again."},
		}
		ui.DynamicOn(status.Get, func(status int) {
			feedback.Result(feedback.ResultProps{
				Status: feedback.ResultStatus(status), Title: texts[status][0], SubTitle: texts[status][1],
				Extra: func() {
					action.Button("Continue", action.ButtonProps{Variant: action.Primary})
					action.Button("Back", action.ButtonProps{})
				},
			})
		})
	})
}
