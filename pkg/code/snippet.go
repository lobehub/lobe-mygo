package code

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type SnippetProps struct {
	// Language highlights the line, as Highlighter's.
	Language string
	// Prefix shows before the code and is left out of what Copy copies, as "$" before a command.
	Prefix string
	// Variant picks the surface.
	Variant Variant
	// NoCopy leaves out the copy button.
	NoCopy bool
	// Shadow lifts the snippet with a soft shadow.
	Shadow bool
	// FontSize is the code's size in DIPs: 12 when zero.
	FontSize float32
}

// Snippet shows a line of code, as a command to run, highlighted and scrolling sideways when long,
// with a button copying it.
func Snippet(src string, p SnippetProps) ui.Element {
	tk := theme.TokensOf()
	src = strings.TrimSpace(src)
	root := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Height(38), s.Padding(0, 8, 0, 12), s.Radius(tk.BorderRadius), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(groupLabel(p.Language))
	switch p.Variant {
	case Filled:
		root.Style(s.Background(tk.FillTertiary))
	case Outlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary))
	}
	if p.Shadow {
		tk.Elevate(root, theme.BoxShadowSecondary)
	}
	shown := src
	if p.Prefix != "" {
		shown = p.Prefix + " " + src
	}
	spans := Spans(Theme(tk), p.Language, shown)
	return root.Children(func() {
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0), s.Font("monospace"), s.FontSize(fontSize(p.FontSize)), s.TabSize(4)).Children(func() {
			ui.Spans(spans)
		})
		if !p.NoCopy {
			action.CopyButton(src, action.CopyButtonProps{Size: theme.Small}).Style(s.NoShrink(true))
		}
	})
}
