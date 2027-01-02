package spin

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var (
	thirty     float32 = 30
	seventyTwo float32 = 72
	sizes              = []theme.Size{theme.Small, theme.Middle, theme.Large}
)

func Basic() {
	ui.Column().Style(style.Gap(16)).Children(func() {
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			for _, s := range sizes {
				feedback.Spin(feedback.SpinProps{Size: s}, nil).Key(s)
			}
		})
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			feedback.Spin(feedback.SpinProps{Percent: &thirty}, nil)
			feedback.Spin(feedback.SpinProps{Percent: &seventyTwo, Size: theme.Large}, nil)
		})
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			for _, s := range sizes {
				feedback.Spin(feedback.SpinProps{Variant: feedback.SpinNetwork, Size: s}, nil).Key(s)
			}
		})
	})
}
