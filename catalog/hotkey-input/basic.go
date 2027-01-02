package hotkeyinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var (
	search  = ui.NewSignal("mod+k")
	newChat = ui.NewSignal("")
)

func Basic() {
	ui.Column().Style(s.Gap(16), s.Width(320)).Children(func() {
		row := func(label string, fn func()) {
			ui.Column().Key(label).Style(s.Gap(6)).Children(func() {
				ui.Text(label).Style(s.FontSize(12))
				fn()
			})
		}
		row("Search", func() {
			field.HotkeyInput(search, field.HotkeyInputProps{ResetValue: "mod+k", AllowClear: true, Conflicts: []string{"mod+s"}}).Label("Search")
		})
		row("New chat", func() {
			field.HotkeyInput(newChat, field.HotkeyInputProps{Variant: field.InputFilled, AllowClear: true}).Label("New chat")
		})
	})
}
