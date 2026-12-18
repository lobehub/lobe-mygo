package modal

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Texts() {
	deleteOpen := ui.NewSignal(false)
	tk := theme.TokensOf()
	action.Button("Delete project", action.ButtonProps{}).OnClick(func() {
		deleteOpen.Set(true)
	})
	p := feedback.ModalProps{Title: "Delete project?", Width: 400, OkText: "Delete", CancelText: "Keep it", OnConfirm: func() { deleteOpen.Set(false) }}
	feedback.Modal(deleteOpen, p, func() {
		ui.Text("The project and its 12 files are removed for good.").Style(s.TextColor(tk.TextSecondary))
	})
}
