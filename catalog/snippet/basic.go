package snippet

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/code"
)

func Basic() {
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		code.Snippet("go get github.com/lobehub/lobe-mygo/pkg/action", code.SnippetProps{Language: "sh", Prefix: "$"}).Key("filled")
		code.Snippet("bun run dev", code.SnippetProps{Language: "sh", Prefix: "$", Variant: code.Outlined}).Key("outlined")
		code.Snippet("npx wrangler deploy", code.SnippetProps{Language: "sh", Variant: code.Borderless}).Key("borderless")
	})
}
