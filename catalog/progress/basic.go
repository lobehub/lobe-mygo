package progress

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	pct := ui.NewSignal(float32(40))
	ui.Column().Style(s.Gap(16), s.Width(360)).Children(func() {
		ui.DynamicOn(pct.Get, func(value float32) {
			feedback.Progress(value, feedback.ProgressProps{Label: "Uploading report.pdf", ShowInfo: true})
			feedback.Progress(value, feedback.ProgressProps{Status: feedback.ProgressActive, ShowInfo: true, Label: "Indexing"})
			feedback.Progress(100, feedback.ProgressProps{Status: feedback.ProgressSuccess, ShowInfo: true, Label: "Done"})
			feedback.Progress(62, feedback.ProgressProps{Status: feedback.ProgressException, ShowInfo: true, Label: "Failed"})
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				feedback.Progress(value, feedback.ProgressProps{Type: feedback.ProgressCircle, Size: theme.Small})
				feedback.Progress(value, feedback.ProgressProps{Type: feedback.ProgressCircle, ShowInfo: true})
				feedback.Progress(value, feedback.ProgressProps{Type: feedback.ProgressCircle, Size: theme.Large, ShowInfo: true})
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			action.Button("−10", action.ButtonProps{}).OnClick(func() {
				pct.Set(max(pct.Peek()-10, 0))
			})
			action.Button("+10", action.ButtonProps{}).OnClick(func() {
				pct.Set(min(pct.Peek()+10, 100))
			})
		})
	})
}
