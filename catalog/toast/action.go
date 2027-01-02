package toast

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var archived, restored int

func Action() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		action.Button("Archive conversation", action.ButtonProps{}).OnClick(func() {
			archived++
			feedback.ShowToast(feedback.ToastProps{
				Title: "Conversation archived", Action: "Undo", Timeout: -1,
				OnAction: func() { restored++ },
			})
		})
		ui.Text("Undone " + strconv.Itoa(restored) + " of " + strconv.Itoa(archived)).Style(s.TextColor(tk.TextSecondary))
	})
	feedback.ToastHost(feedback.ToastHostProps{})
}
