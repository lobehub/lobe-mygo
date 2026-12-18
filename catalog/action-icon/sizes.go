package actionicon

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Sizes() {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		for _, size := range []theme.Size{theme.Small, theme.Middle, theme.Large} {
			action.ActionIcon(lucide.Bell(), action.ActionIconProps{Title: "Notifications", Size: size, Variant: action.ActionIconFilled})
		}
	})
}
