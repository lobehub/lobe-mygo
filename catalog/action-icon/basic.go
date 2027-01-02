package actionicon

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

func Basic() {
	pinned := ui.NewSignal(false)
	ui.Row().Style(s.Gap(4)).Children(func() {
		action.ActionIcon(lucide.Copy(), action.ActionIconProps{Title: "Copy"})
		action.ActionIcon(lucide.Share2(), action.ActionIconProps{Title: "Share"})
		ui.DynamicOn(pinned.Get, func(active bool) {
			action.ActionIcon(lucide.Pin(), action.ActionIconProps{Title: "Pin", Active: active}).OnClick(func() { pinned.Set(!active) })
		})
		action.ActionIcon(lucide.Trash(), action.ActionIconProps{Title: "Delete", Danger: true})
	})
}
