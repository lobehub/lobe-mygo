package form

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/form"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

type Profile struct {
	Name, Bio string
	Beta      bool
}

var profileForm = form.New(Profile{Name: "Ada"})

func Basic() {
	f := profileForm
	ui.Column().Style(s.Width(600)).Children(func() {
		form.View(f, form.Props[Profile]{ItemMinWidth: 240, OnSubmit: func(p Profile) error {
			feedback.ShowToast(feedback.ToastProps{Title: "Saved " + p.Name, Type: feedback.ToastSuccess})
			return nil
		}}, func() {
			form.Group(f, form.GroupProps{Title: "Profile", Icon: lucide.Settings()}, func() {
				form.Field(f, form.FieldProps{Name: "name", Label: "Name", Desc: "Shown to other members", Required: true, Value: func() any { return f.Values.Name }}, func() {
					field.Input(form.BindValue(f, "name", &f.Values.Name), field.InputProps{InvalidReader: f.Invalid("name")}).Style(s.Width(240))
				})
				form.Field(f, form.FieldProps{Name: "bio", Label: "Bio", Value: func() any { return f.Values.Bio }}, func() {
					field.TextArea(form.BindValue(f, "bio", &f.Values.Bio), field.TextAreaProps{Placeholder: "Introduce yourself", MinRows: 2, MaxRows: 4}).Style(s.Width(320))
				})
			})
			form.Group(f, form.GroupProps{Title: "Labs", Icon: lucide.Sparkles()}, func() {
				form.Field(f, form.FieldProps{Name: "beta", Label: "Beta features", Tag: "beta", Desc: "Enable experimental features", Value: func() any { return f.Values.Beta }}, func() {
					choice.Switch(form.BindValue(f, "beta", &f.Values.Beta), choice.SwitchProps{})
				})
			})
			form.SubmitFooter(f, form.SubmitFooterProps{})
		})
		feedback.ToastHost(feedback.ToastHostProps{})
	})
}
