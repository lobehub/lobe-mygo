package contextmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var fileItems = []overlay.MenuItem{
	{Key: "open", Label: "Open", Icon: lucide.FolderOpen()},
	{Key: "rename", Label: "Rename", Icon: lucide.Pencil(), Hotkey: "f2"},
	{Key: "duplicate", Label: "Duplicate", Icon: lucide.Copy(), Hotkey: "mod+d"},
	{Divider: true},
	{Key: "delete", Label: "Delete", Icon: lucide.Trash(), Danger: true},
}

func Basic() {
	lastPick := ui.NewSignal("nothing yet")
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		area := ui.Column().Style(s.Width(360), s.Height(160), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(tk.Border), s.BorderStyle(s.Dashed), s.Justify(s.Center), s.Align(s.Center)).Focusable().Label("Right-click area")
		area.Children(func() {
			ui.Text("Right-click here").Style(s.TextColor(tk.TextSecondary))
		})
		overlay.ContextMenu(area, overlay.DropdownMenuProps{Items: fileItems, OnChoose: lastPick.Set})
		ui.Textf("Last chosen: %s", lastPick).Style(s.TextColor(tk.TextSecondary))
	})
}
