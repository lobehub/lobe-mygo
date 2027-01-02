package popover

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	tk := theme.TokensOf()
	// Remount the anchor after copying to close its popover.
	copied := ui.NewSignal(false)
	ui.DynamicOn(copied.Get, func(previous bool) {
		open := ui.NewSignal(false)
		share := action.Button("Share", action.ButtonProps{})
		overlay.Popover(share, open, overlay.PopoverProps{Placement: overlay.Bottom}, func() {
			ui.Column().Style(s.Gap(8), s.Width(240)).Children(func() {
				ui.Text("Share this page").Style(s.FontWeight(600))
				ui.Text("Anyone with the link can view it.").Style(s.TextColor(tk.TextSecondary))
				action.Button("Copy link", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).
					Style(s.AlignSelf(s.End)).OnClick(func() { copied.Set(!previous) })
			})
		})
	})
}
