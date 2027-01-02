package highlighter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/code"
)

func Variants() {
	ui.Column().Style(s.Gap(16), s.Width(560)).Children(func() {
		for i, v := range []code.Variant{code.Filled, code.Outlined, code.Borderless} {
			code.Highlighter(`const answer = 42; // the answer`, code.HighlighterProps{Language: "js", Variant: v}).Key(i)
		}
		code.Highlighter(`const answer = 42; // with a shadow`, code.HighlighterProps{Language: "js", Variant: code.Outlined, Shadow: true}).Key("shadow")
	})
}
