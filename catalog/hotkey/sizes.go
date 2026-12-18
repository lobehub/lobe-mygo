package hotkey

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Sizes() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		for _, size := range []theme.Size{theme.Small, theme.Middle} {
			ui.Row().Key(size).Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				display.Hotkey("mod+k", display.HotkeyProps{Size: size})
				display.Hotkey("mod+k", display.HotkeyProps{Size: size, Compact: true})
			})
		}
	})
}
