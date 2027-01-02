package switchdemo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var wifi, bluetooth, airplane = ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)

func Basic() {
	tk := theme.TokensOf()
	rows := []struct {
		label string
		on    *ui.Signal[bool]
		props choice.SwitchProps
		off   bool
	}{
		{"Wi-Fi", wifi, choice.SwitchProps{}, false},
		{"Bluetooth (small)", bluetooth, choice.SwitchProps{Size: theme.Small}, false},
		{"Airplane mode (disabled)", airplane, choice.SwitchProps{}, true},
	}
	ui.Column().Style(s.Gap(12), s.Width(260)).Children(func() {
		for _, r := range rows {
			ui.Row().Key(r.label).Children(func() {
				ui.Text(r.label).Style(s.Grow(1), s.TextColor(tk.TextSecondary))
				choice.Switch(r.on, r.props).Label(r.label).Disabled(r.off)
			})
		}
	})
}
