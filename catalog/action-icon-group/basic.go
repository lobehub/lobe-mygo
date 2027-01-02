package actionicongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var (
	items = []action.ActionGroupItem{
		{Key: "copy", Icon: lucide.Copy(), Label: "Copy"},
		{Key: "edit", Icon: lucide.Pencil(), Label: "Edit"},
		{Key: "regenerate", Icon: lucide.RotateCw(), Label: "Regenerate"},
		{Key: "delete", Icon: lucide.Trash(), Label: "Delete", Danger: true},
	}
	menu = []overlay.MenuItem{
		{Key: "share", Label: "Share", Icon: lucide.Share2()},
		{Key: "export", Label: "Export as Markdown", Icon: lucide.Download(), Hotkey: "mod+e"},
	}
)

func Basic() {
	lastAction := ui.NewSignal("nothing yet")
	tk := theme.TokensOf()
	group := func(key string, p action.ActionIconGroupProps) {
		p.Items, p.Menu, p.Size = items, menu, theme.Small
		p.OnChoose = lastAction.Set
		action.ActionIconGroup(p).Key(key)
	}
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
			group("filled", action.ActionIconGroupProps{})
			group("outlined", action.ActionIconGroupProps{Variant: action.GroupOutlined, Shadow: true})
			group("borderless", action.ActionIconGroupProps{Variant: action.GroupBorderless})
			group("vertical", action.ActionIconGroupProps{Vertical: true})
		})
		ui.Textf("Last action: %s", lastAction).Style(s.TextColor(tk.TextSecondary))
	})
}
