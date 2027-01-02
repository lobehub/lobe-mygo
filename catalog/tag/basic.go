package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var closed int

func Basic() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		display.Tag("Default", display.TagProps{})
		display.Tag("With icon", display.TagProps{Icon: lucide.Sparkles(), Color: display.TagPurple})
		display.Tag("Closable", display.TagProps{Closable: true, OnClose: func() { closed++ }})
	})
	ui.Textf("Closed %d tags", closed).Style(s.TextColor(theme.TokensOf().TextSecondary))
}
