package actionicon

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

func Variants() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Borderless"})
		action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Filled", Variant: action.ActionIconFilled})
		action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Outlined", Variant: action.ActionIconOutlined})
	})
}
