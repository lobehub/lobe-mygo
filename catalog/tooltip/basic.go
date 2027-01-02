package tooltip

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
)

func Basic() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		save := action.Button("Save", action.ButtonProps{Variant: action.Primary})
		overlay.Tooltip(save, "Save the draft", overlay.TooltipProps{Hotkey: "mod+s"})
		share := action.Button("Share", action.ButtonProps{})
		overlay.Tooltip(share, "Anyone with the link can view this page", overlay.TooltipProps{})
	})
}
