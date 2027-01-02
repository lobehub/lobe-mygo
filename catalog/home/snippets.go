package home

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/markdown"
)

// Snippet is a code sample of the home page with the scene it renders, kept side by side so the
// code shown is the code that drew the preview.
type Snippet struct {
	Key, Label, Code string
	Tile             Tile
}

var helloCount = 3

const snippetReply = "Rendered by **Lobe MyGo**:\n\n- Lists and `inline code`\n- Tables and code blocks\n\n```go\nfmt.Println(\"hello\")\n```"

var Snippets = []Snippet{
	{Key: "button", Label: "Button", Code: `var (
	count   = ui.NewSignal(0)
	primary = action.ButtonProps{Variant: action.Primary}
)

func Hello() {
	theme.Apply()
	ui.Column().Style(s.Gap(12)).Children(func() {
		action.Button("Hello", primary).OnClick(func() { count.Set(count.Peek() + 1) })
		ui.Textf("Clicked %d times", count)
	})
}`, Tile: Tile{"snippet-button", 480, 300, func() {
		ui.Column().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			action.Button("Hello", action.ButtonProps{Variant: action.Primary})
			ui.Textf("Clicked %d times", helloCount)
		})
	}}},
	{Key: "markdown", Label: "Markdown", Code: `func Reply() {
	theme.Apply()
	markdown.Markdown(reply, markdown.MarkdownProps{
		Variant:  markdown.Chat,
		Animated: streaming,
	})
}`, Tile: Tile{"snippet-markdown", 480, 300, func() {
		ui.Column().Style(style.Width(400)).Children(func() {
			markdown.Markdown(snippetReply, markdown.MarkdownProps{Variant: markdown.Chat})
		})
	}}},
	{Key: "agents", Label: "Agent avatar", Code: `var states = []display.AgentState{
	display.AgentIdle,
	display.AgentThinking,
	display.AgentDone,
}

func Agents() {
	theme.Apply()
	ui.Row().Style(s.Gap(16)).Children(func() {
		for _, s := range states {
			p := display.AgentAvatarProps{State: s}
			display.AgentAvatar(p).Key(s)
		}
	})
}`, Tile: Tile{"snippet-agents", 480, 300, func() {
		ui.Row().Style(style.Gap(16)).Children(func() {
			for _, s := range []display.AgentState{display.AgentIdle, display.AgentThinking, display.AgentDone} {
				display.AgentAvatar(display.AgentAvatarProps{State: s, Size: 72}).Key(s)
			}
		})
	}}},
}
