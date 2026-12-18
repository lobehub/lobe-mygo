package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

var presets = []display.TagColor{
	display.TagRed, display.TagVolcano, display.TagOrange, display.TagGold, display.TagYellow, display.TagLime, display.TagGreen,
	display.TagCyan, display.TagBlue, display.TagGeekblue, display.TagPurple, display.TagMagenta, display.TagGray,
}

var statuses = []display.TagColor{display.TagSuccess, display.TagProcessing, display.TagWarning, display.TagError}

func Colors() {
	ui.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.Center)).Children(func() {
		for _, color := range presets {
			display.Tag(string(color), display.TagProps{Color: color})
		}
	})
	ui.Row().Style(s.Gap(8)).Children(func() {
		for _, color := range statuses {
			display.Tag(string(color), display.TagProps{Color: color})
		}
		display.Tag("#7c3aed", display.TagProps{Color: display.TagColor("#7c3aed")})
	})
}
