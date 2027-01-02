package form

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/form"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

type Prefs struct {
	Sounds, Badges, Digest, Compact bool
}

var (
	filledForm   = form.New(Prefs{Sounds: true, Badges: true})
	outlinedForm = form.New(Prefs{Digest: true})
)

func prefs(f *form.Form[Prefs], v form.Variant) {
	form.View(f, form.Props[Prefs]{Variant: v}, func() {
		form.Group(f, form.GroupProps{Title: "Notifications", Icon: lucide.Bell()}, func() {
			form.Field(f, form.FieldProps{Name: "sounds", Label: "Sounds", Desc: "Play a sound for new messages", Value: func() any { return f.Values.Sounds }}, func() {
				choice.Switch(form.BindValue(f, "sounds", &f.Values.Sounds), choice.SwitchProps{})
			})
			form.Field(f, form.FieldProps{Name: "badges", Label: "Badges", Value: func() any { return f.Values.Badges }}, func() {
				choice.Switch(form.BindValue(f, "badges", &f.Values.Badges), choice.SwitchProps{})
			})
		})
		form.Group(f, form.GroupProps{Title: "Email", Icon: lucide.Mail(), DefaultCollapsed: true}, func() {
			form.Field(f, form.FieldProps{Name: "digest", Label: "Weekly digest", Value: func() any { return f.Values.Digest }}, func() {
				choice.Switch(form.BindValue(f, "digest", &f.Values.Digest), choice.SwitchProps{})
			})
		})
	})
}

func Variants() {
	ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
		ui.Column().Key("filled").Style(s.Width(360)).Children(func() { prefs(filledForm, form.Filled) })
		ui.Column().Key("outlined").Style(s.Width(360)).Children(func() { prefs(outlinedForm, form.Outlined) })
	})
}
