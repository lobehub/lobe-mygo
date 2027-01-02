package form

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/form"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type Agent struct {
	Name   string
	Stream bool
}

var (
	agentForm = form.New(Agent{Name: "Translator", Stream: true})
	saved     = ui.NewSignal("Not changed yet")
	settings  = form.New(Agent{Name: "Writer"})
)

func Autosave() {
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(32), s.Align(s.Start)).Children(func() {
		ui.Column().Key("autosave").Style(s.Width(340), s.Gap(8)).Children(func() {
			f := agentForm
			form.View(f, form.Props[Agent]{ChangeDebounce: 500 * time.Millisecond, OnValuesChange: func(a Agent) {
				saved.Set("Saved “" + a.Name + "” at " + time.Now().Format("15:04:05"))
			}}, func() {
				form.Group(f, form.GroupProps{Title: "Auto-save"}, func() {
					form.Field(f, form.FieldProps{Name: "name", Label: "Name", Value: func() any { return f.Values.Name }}, func() {
						field.Input(form.BindValue(f, "name", &f.Values.Name), field.InputProps{}).Style(s.Width(160))
					})
					form.Field(f, form.FieldProps{Name: "stream", Label: "Stream replies", Value: func() any { return f.Values.Stream }}, func() {
						choice.Switch(form.BindValue(f, "stream", &f.Values.Stream), choice.SwitchProps{})
					})
				})
			})
			ui.Text(saved).Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
		})
		ui.Column().Key("float").Style(s.Width(340)).Children(func() {
			f := settings
			form.View(f, form.Props[Agent]{OnSubmit: func(Agent) error { return nil }}, func() {
				form.Group(f, form.GroupProps{Title: "Floating footer"}, func() {
					form.Field(f, form.FieldProps{Name: "name", Label: "Name", Desc: "Edit to show the footer", Value: func() any { return f.Values.Name }}, func() {
						field.Input(form.BindValue(f, "name", &f.Values.Name), field.InputProps{}).Style(s.Width(160))
					})
				})
				form.SubmitFooter(f, form.SubmitFooterProps{Float: true, Texts: form.FooterTexts{Submit: "Save"}})
			})
		})
	})
}
