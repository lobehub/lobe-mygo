package hotkey

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Variants() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		for _, v := range []display.HotkeyVariant{display.HotkeyFilled, display.HotkeyOutlined, display.HotkeyBorderless} {
			ui.Row().Key(v).Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				display.Hotkey("mod+shift+k", display.HotkeyProps{Variant: v})
				display.Hotkey("mod+shift+k", display.HotkeyProps{Variant: v, Compact: true})
			})
		}
	})
}
