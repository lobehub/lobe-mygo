package popover

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
)

func Placement() {
	sides := []struct {
		label     string
		placement overlay.Placement
	}{{"Top", overlay.Top}, {"Bottom", overlay.Bottom}, {"Left", overlay.Left}, {"Right", overlay.Right}}
	ui.Row().Style(style.Gap(12)).Children(func() {
		for _, s := range sides {
			b := action.Button(s.label, action.ButtonProps{}).Key(s.label)
			open := ui.NewSignal(false)
			overlay.Popover(b, open, overlay.PopoverProps{Placement: s.placement}, func() {
				ui.Text("Opens on the " + s.label)
			})
		}
	})
}
