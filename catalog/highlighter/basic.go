package highlighter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/code"
)

func Basic() {
	ui.Column().Style(s.Gap(16), s.Width(560)).Children(func() {
		code.Highlighter(goSample, code.HighlighterProps{Language: "go"}).Key("go")
		code.Highlighter(tsSample, code.HighlighterProps{Language: "ts"}).Key("ts")
	})
}
