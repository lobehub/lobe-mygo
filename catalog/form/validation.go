package form

import (
	"context"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/form"
)

type Account struct {
	Email, Slug, Password, Confirm string
}

var accountForm = form.New(Account{})

func checkSlug(ctx context.Context, v any) string {
	select {
	case <-ctx.Done():
		return ""
	case <-time.After(600 * time.Millisecond):
	}
	switch strings.ToLower(v.(string)) {
	case "admin", "root", "lobe":
		return "This slug is taken"
	}
	return ""
}

func Validation() {
	f := accountForm
	ui.Column().Style(s.Width(480)).Children(func() {
		form.View(f, form.Props[Account]{Layout: form.Vertical}, func() {
			form.Group(f, form.GroupProps{Title: "Create account"}, func() {
				form.Field(f, form.FieldProps{Name: "email", Label: "Email", Required: true, Value: func() any { return f.Values.Email },
					Validate: func() string {
						if !strings.Contains(f.Values.Email, "@") {
							return "Enter an email address"
						}
						return ""
					}}, func() {
					field.Input(form.BindValue(f, "email", &f.Values.Email), field.InputProps{Placeholder: "you@example.com", InvalidReader: f.Invalid("email")})
				})
				form.Field(f, form.FieldProps{Name: "slug", Label: "Slug", Desc: "Checked against taken names as you type", Value: func() any { return f.Values.Slug },
					ValidateOn: form.ValidateChange, ValidateAsync: checkSlug, ValidateDebounce: 300 * time.Millisecond}, func() {
					suffix := ""
					if f.Validating("slug") {
						suffix = "Checking…"
					}
					field.Input(form.BindValue(f, "slug", &f.Values.Slug), field.InputProps{Placeholder: `try "admin"`, InvalidReader: f.Invalid("slug")})
					if suffix != "" {
						ui.Text(suffix).Style(s.FontSize(12))
					}
				})
				form.Field(f, form.FieldProps{Name: "password", Label: "Password", Required: true, Value: func() any { return f.Values.Password },
					Validate: func() string {
						if len(f.Values.Password) < 8 {
							return "At least 8 characters"
						}
						return ""
					}}, func() {
					field.InputPassword(form.BindValue(f, "password", &f.Values.Password), field.InputProps{InvalidReader: f.Invalid("password")})
				})
				form.Field(f, form.FieldProps{Name: "confirm", Label: "Confirm password", Required: true, Value: func() any { return f.Values.Confirm }, Deps: []string{"password"},
					Validate: func() string {
						if f.Values.Confirm != f.Values.Password {
							return "The passwords differ"
						}
						return ""
					}}, func() {
					field.InputPassword(form.BindValue(f, "confirm", &f.Values.Confirm), field.InputProps{InvalidReader: f.Invalid("confirm")})
				})
			})
			form.SubmitFooter(f, form.SubmitFooterProps{Texts: form.FooterTexts{Submit: "Create account"}})
		})
	})
}
