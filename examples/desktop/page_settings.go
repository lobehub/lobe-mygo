package main

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/examples/desktop/locales"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/form"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func languages(m locales.Messages) []field.SelectOption {
	options := []field.SelectOption{{Value: "", Label: m.SettingsLanguageSystem()}}
	for _, tag := range []string{"en", "zh-Hans"} {
		options = append(options, field.SelectOption{Value: tag, Label: i18n.Autonym(tag)})
	}
	return options
}

func settingsPage() {
	tk := theme.TokensOf()
	m := tr()
	f := state.settings
	ui.Column().Style(style.Align(style.Center), style.Padding(24, 24, 128, 24)).Children(func() {
		ui.Column().Style(style.Width(1024), style.MaxWidth(style.Percent(100))).Children(func() {
			form.View(f, form.Props[settings]{
				Variant:             form.Filled,
				ItemMinWidth:        240,
				ItemMinWidthPercent: 34,
				Gap:                 36,
				ChangeDebounce:      300 * time.Millisecond,
				OnValuesChange:      saveSettings,
			}, func() {
				form.Group(f, form.GroupProps{Title: m.SettingsProfile(), Fixed: true, Extra: autoSaveHint(tk)}, func() {
					form.Field(f, form.FieldProps{Name: "name", Label: m.SettingsDisplayName(), Desc: m.SettingsDisplayNameDesc(), Required: true, Value: func() any { return f.Values.Name }}, func() {
						fill(func() {
							field.Input(form.BindValue(f, "name", &f.Values.Name), field.InputProps{InvalidReader: f.Invalid("name")}).Label(m.SettingsDisplayName())
						})
					})
					form.Field(f, form.FieldProps{Name: "language", Label: m.SettingsLanguage(), Desc: m.SettingsLanguageDesc(), Value: func() any { return f.Values.Language }}, func() {
						fill(func() {
							field.Select(form.BindValue(f, "language", &f.Values.Language), field.SelectProps{Options: languages(m)}).Label(m.SettingsLanguage())
						})
					})
				})
				form.Group(f, form.GroupProps{Title: m.SettingsNotifications(), Fixed: true, Extra: autoSaveHint(tk)}, func() {
					form.Field(f, form.FieldProps{Name: "notify", Label: m.SettingsDesktopNotifications(), Desc: m.SettingsDesktopNotificationsDesc(), Value: func() any { return f.Values.Notify }}, func() {
						choice.Switch(form.BindValue(f, "notify", &f.Values.Notify), choice.SwitchProps{}).Label(m.SettingsDesktopNotifications())
					})
				})
			})
		})
	})
}

// field.Input and field.Select return their inner element, so the column is what stretches the
// field to the width of the form's control column.
func fill(control func()) {
	ui.Column().Style(style.AlignSelf(style.Stretch), style.Align(style.Stretch)).Children(control)
}

func saveSettings(s settings) {
	if s.Language != state.prefs.Language {
		setAppLocale(s.Language)
		state.prefs.Language = s.Language
	}
	if s.Name == "" {
		return
	}
	state.prefs = s
	state.saved.Set(true)
}

func settingsTitle() {
	ui.Text(tr().SettingsGeneral()).Style(style.FontWeight(500), style.Padding(0, 4, 0, 4))
}

func autoSaveHint(tk *theme.Tokens) func() {
	return func() {
		ui.Show(state.saved.Get, func() {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.FontSize(12), style.TextColor(tk.TextDescription)).Children(func() {
				ui.Icon(lucide.CircleCheck()).Style(style.FontSize(12))
				ui.Text(tr().SettingsSaved())
			})
		})
	}
}
