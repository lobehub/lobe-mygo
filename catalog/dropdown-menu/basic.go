package dropdownmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var fileItems = []overlay.MenuItem{
	{Key: "rename", Label: "Rename", Icon: lucide.Pencil(), Hotkey: "f2"},
	{Key: "duplicate", Label: "Duplicate", Icon: lucide.Copy(), Hotkey: "mod+d"},
	{Key: "share", Label: "Share", Icon: lucide.Share2(), Disabled: true},
	{Divider: true},
	{Key: "archive", Label: "Archive", Icon: lucide.Archive()},
	{Key: "delete", Label: "Delete", Icon: lucide.Trash(), Danger: true},
}

func Basic() {
	var menuOpen = ui.NewSignal(false)
	lastPick := ui.NewSignal("nothing yet")
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		overlay.DropdownMenu(menuOpen, overlay.DropdownMenuProps{Items: fileItems, OnChoose: lastPick.Set}, func(t ui.Element) {
			action.StyleButton(t, "Actions", action.ButtonProps{}).Children(func() {
				ui.Icon(lucide.ChevronDown()).Style(s.FontSize(14), s.TextColor(tk.TextTertiary))
			})
		})
		ui.Textf("Last chosen: %s", lastPick).Style(s.TextColor(tk.TextSecondary))
	})
}
