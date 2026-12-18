package spin

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var loading = ui.NewSignal(true)

func Content() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(12), s.Width(400)).Children(func() {
		choice.Switch(loading, choice.SwitchProps{})
		ui.Column().Style(s.Padding(16), s.Radius(8), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.BorderStyle(s.Dashed)).Children(func() {
			feedback.Spin(feedback.SpinProps{Tip: "Loading…", SpinningFunc: loading.Get}, func() {
				ui.Column().Style(s.Height(96)).Children(func() { ui.Text("content") })
			})
		})
	})
}
