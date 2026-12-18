package list

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	active := ui.NewSignal("translator")
	actions := func() {
		action.ActionIcon(lucide.Pin(), action.ActionIconProps{Size: theme.Small, Title: "Pin"})
		action.ActionIcon(lucide.Ellipsis(), action.ActionIconProps{Size: theme.Small, Title: "More"})
	}
	avatar := func(text string) func() {
		return func() { display.Avatar(text, display.AvatarProps{Size: 32, Shape: display.AvatarCircle}) }
	}
	ui.Column().Style(s.Width(320)).Children(func() {
		display.List(display.ListProps{ActiveReader: active, OnSelect: active.Set, Items: []display.ListItem{
			{Key: "translator", Label: "Translator", Description: "Translate anything into 40 languages", Avatar: avatar("Translator"), Actions: actions},
			{Key: "writer", Label: "Writer", Description: "Drafts, edits and polishes", Avatar: avatar("Writer"), Actions: actions},
			{Key: "coder", Label: "Coder", Description: "Reads and writes code with you", Avatar: avatar("Coder"), Actions: actions},
		}})
	})
}
