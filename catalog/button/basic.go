package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	saved := ui.NewSignal(0)
	ui.Row().Style(s.Gap(8)).Children(func() {
		action.Button("Reset", action.ButtonProps{}).OnClick(func() {
			saved.Set(0)
		})
		action.Button("Save", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
			saved.Set(saved.Peek() + 1)
		})
	})
	ui.Textf("Saved %d times", saved).Style(s.TextColor(theme.TokensOf().TextSecondary))
}
