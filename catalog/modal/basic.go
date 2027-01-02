package modal

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	publishOpen := ui.NewSignal(false)
	tk := theme.TokensOf()
	action.Button("Open modal", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
		publishOpen.Set(true)
	})
	feedback.Modal(publishOpen, feedback.ModalProps{Title: "Publish changes", OnConfirm: func() { publishOpen.Set(false) }}, func() {
		ui.Text("Your edits go live for everyone with access to this page. You can roll back from the history panel.").
			Style(s.TextColor(tk.TextSecondary), s.LineHeight(1.6))
	})
}
