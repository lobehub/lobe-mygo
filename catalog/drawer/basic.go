package drawer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var (
	mentions, digest = ui.NewSignal(true), ui.NewSignal(false)
)

func Basic() {
	settingsOpen := ui.NewSignal(false)
	tk := theme.TokensOf()
	action.Button("Open drawer", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
		settingsOpen.Set(true)
	})
	feedback.Drawer(settingsOpen, feedback.DrawerProps{
		Title: "Notification settings",
		Footer: func() {
			action.Button("Cancel", action.ButtonProps{}).OnClick(func() {
				settingsOpen.Set(false)
			})
			action.Button("Save", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
				settingsOpen.Set(false)
			})
		},
	}, func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			for _, row := range []struct {
				label string
				on    *ui.Signal[bool]
			}{{"Mentions and replies", mentions}, {"Daily digest", digest}} {
				ui.Row().Key(row.label).Children(func() {
					ui.Text(row.label).Style(s.Grow(1), s.TextColor(tk.TextSecondary))
					choice.Switch(row.on, choice.SwitchProps{}).Label(row.label)
				})
			}
		})
	})
}
