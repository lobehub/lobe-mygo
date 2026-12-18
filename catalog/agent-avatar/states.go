package agentavatar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func States() {
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(24)).Children(func() {
		for i, name := range []string{"Idle", "Working", "Waiting", "Blocked", "Thinking", "Done"} {
			ui.Column().Key(i).Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				display.AgentAvatar(display.AgentAvatarProps{Seed: "LobeChat", Shape: display.AgentFace,
					State: display.AgentState(i), Size: 64, Animated: true})
				ui.Text(name).Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
			})
		}
	})
}
