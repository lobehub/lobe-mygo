package dropdownmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
)

var moreOpen = ui.NewSignal(false)
var moreItems = []overlay.MenuItem{
	{Key: "copy-link", Label: "Copy link", Icon: lucide.Link()},
	{Key: "search", Label: "Find in page", Icon: lucide.Search(), Hotkey: "mod+f"},
}

func ActionIconTrigger() {
	overlay.DropdownMenu(moreOpen, overlay.DropdownMenuProps{Items: moreItems}, func(t ui.Element) {
		action.StyleActionIcon(t, lucide.Ellipsis(), action.ActionIconProps{Active: moreOpen.Peek()}).Label("More")
	})
}
