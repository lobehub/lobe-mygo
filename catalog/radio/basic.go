package radio

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var plan = ui.NewSignal("pro")

func Basic() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		choice.RadioGroup(choice.RadioGroupProps{}, func() {
			choice.Radio(plan, "free", "Free", choice.RadioProps{})
			choice.Radio(plan, "pro", "Pro", choice.RadioProps{})
			choice.Radio(plan, "team", "Team", choice.RadioProps{})
			choice.Radio(plan, "enterprise", "Enterprise", choice.RadioProps{Disabled: true})
		}).Label("Plan")
		ui.Textf("Plan: %s", plan).Style(s.FontSize(12))
	})
}
