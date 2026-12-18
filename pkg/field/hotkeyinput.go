package field

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type HotkeyInputProps struct {
	// Placeholder shows while no shortcut is set: "Press keys to record shortcut" when empty.
	Placeholder string
	// ResetValue is the default shortcut; a reset button brings it back while the value differs.
	ResetValue string
	// AllowClear adds a button that removes the shortcut.
	AllowClear bool
	// Conflicts are shortcuts taken elsewhere, which recording refuses.
	Conflicts []string
	// OnConflict runs with a refused shortcut.
	OnConflict func(keys string)
	// Platform names the keys and picks what mod means, as display.HotkeyProps's.
	Platform display.HotkeyPlatform
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Disabled keeps the shortcut from changing.
	Disabled bool
}

type hotkeyRecord struct {
	invalid, conflict bool
}

// HotkeyInput records a keyboard shortcut into the bound value, written as display.Hotkey takes it: focus
// it and press the keys. A shortcut needs a modifier and one other key, and may not be one of
// p.Conflicts. It returns the focusable control.
func HotkeyInput(value *ui.Signal[string], p HotkeyInputProps) ui.Element {
	tk := theme.TokensOf()
	col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
	var control ui.Element
	col.Children(func() {
		box := ui.Row().Style(s.MinHeight(32), s.Padding(0, 12, 0, 12), s.Gap(8), s.Radius(tk.BorderRadius), s.Align(s.Center), s.FontSize(14), s.TextColor(tk.Text)).Style(fieldTransition)
		rec := ui.NewSignal(hotkeyRecord{})
		focused := ui.NewSignal(false)
		ui.Watch(value.Get, func(_, _ string) { rec.Set(hotkeyRecord{}) })
		set := func(text string) {
			value.Set(text)
			rec.Set(hotkeyRecord{})
		}
		box.Children(func() {
			control = ui.ButtonBase().Role(ui.RoleTextField).Style(s.Grow(1), s.MinWidth(0),
				s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorText)).
				FocusRing(false).OnFocus(focused.Set)
			if p.Disabled {
				control.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
				box.Style(ui.LiveOpacity(0.5))
			}
			control.OnKey(func(ev ui.KeyEvent) bool {
				if p.Disabled || ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
					return false
				}
				keys, ok := display.FormatHotkey(ev.Mods, ev.Key, p.Platform)
				if !ok {
					return true
				}
				mods, _, _ := display.HotkeyBinding(keys, p.Platform)
				switch {
				case mods == 0:
					rec.Set(hotkeyRecord{invalid: true})
				case slices.Contains(p.Conflicts, keys) && keys != p.ResetValue:
					rec.Set(hotkeyRecord{conflict: true})
					if p.OnConflict != nil {
						p.OnConflict(keys)
					}
				default:
					set(keys)
				}
				return true
			})
			control.Children(func() {
				ui.DynamicOn(value.Get, func(text string) {
					if text != "" {
						display.Hotkey(text, display.HotkeyProps{Platform: p.Platform})
						return
					}
					placeholder := p.Placeholder
					if placeholder == "" {
						placeholder = l10n.Text("hotkeyPlaceholder")
					}
					ui.Text(placeholder).Style(s.TextColor(tk.TextDescription), s.SingleLine(true))
				})
			})
			ui.Show(func() bool { return !p.Disabled && !focused.Get() && value.Get() != "" }, func() {
				ui.Row().Style(s.Gap(4), s.Margin(0, -6, 0, 0)).Children(func() {
					ui.Show(func() bool { return p.ResetValue != "" && value.Get() != p.ResetValue }, func() {
						action.ActionIcon(lucide.Undo2(), action.ActionIconProps{Size: theme.Small,
							Variant: action.ActionIconFilled, Title: l10n.Text("hotkeyReset")}).
							OnClick(func() { set(p.ResetValue) })
					})
					if p.AllowClear {
						action.ActionIcon(lucide.X(), action.ActionIconProps{Size: theme.Small,
							Variant: action.ActionIconFilled, Title: l10n.Text("hotkeyClear")}).
							OnClick(func() { set("") })
					}
				})
			})
		})
		styleField(box, p.Variant, func() bool {
			state := rec.Get()
			return state.invalid || state.conflict
		}, focused.Get)
		ui.DynamicOn(rec.Get, func(state hotkeyRecord) {
			switch {
			case state.conflict:
				ui.Text(l10n.Text("hotkeyConflict")).Style(s.FontSize(12), s.TextColor(tk.Error))
			case state.invalid:
				ui.Text(l10n.Text("hotkeyInvalid")).Style(s.FontSize(12), s.TextColor(tk.Error))
			}
		})
	})
	return control
}
