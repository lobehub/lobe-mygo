package highlighter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/code"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func FullFeatured() {
	ui.Column().Style(s.Gap(16), s.Width(560)).Children(func() {
		code.Highlighter(goSample, code.HighlighterProps{
			Language: "go", FullFeatured: true, FileName: "greet.go",
			Actions: func() {
				action.ActionIcon(lucide.Play(), action.ActionIconProps{Size: theme.Small, Title: "Run"})
			},
		}).Key("go")
		code.Highlighter(tsSample, code.HighlighterProps{Language: "ts", FullFeatured: true, Wrap: true, DefaultCollapsed: true}).Key("ts")
	})
}
