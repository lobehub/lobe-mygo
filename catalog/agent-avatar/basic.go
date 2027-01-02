package agentavatar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

var agents = []string{"Research", "Writer", "Coder", "Designer", "Translator", "Planner", "Reviewer", "Tutor", "Analyst", "Scout", "Editor", "Critic"}

func Basic() {
	ui.Column().Style(style.Gap(16)).Children(func() {
		ui.Row().Style(style.Gap(12), style.Wrap(true), style.Width(520)).Children(func() {
			for s := display.AgentFace; s <= display.AgentCat; s++ {
				display.AgentAvatar(display.AgentAvatarProps{Shape: s, Seed: agents[int(s)-1], Size: 56, Animated: true}).Key(int(s))
			}
		})
		ui.Row().Style(style.Gap(12)).Children(func() {
			for i, name := range agents[:7] {
				display.AgentAvatar(display.AgentAvatarProps{Name: name, Shape: display.AgentFace,
					Color: display.AgentColor(i + 1), Size: 40, NoTilt: true}).Key(name)
			}
		})
	})
}
