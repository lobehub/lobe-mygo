package markdown

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/markdown"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

const reply = "### Sure, here is how\n\nInstall the package, then import it:\n\n" +
	"```sh\ngo get github.com/lobehub/lobe-mygo/pkg/markdown\n```\n\n" +
	"```go\nimport \"github.com/lobehub/lobe-mygo/pkg/markdown\"\n\nmarkdown.Markdown(reply, markdown.MarkdownProps{Variant: markdown.Chat})\n```\n\n" +
	"The **chat** variant uses 14 DIP text, headings barely larger than it, and tighter room between blocks.\n"

func Chat() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Width(520), s.Padding(12, 16), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillQuaternary)).Children(func() {
		markdown.Markdown(reply, markdown.MarkdownProps{Variant: markdown.Chat})
	})
}
