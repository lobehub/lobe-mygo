package markdown

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mmd "github.com/egoist/mygo/ui/markdown"
	"github.com/lobehub/lobe-mygo/pkg/code"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type Variant int

const (
	// Default is for documents: 16 DIP text, large headings and generous room.
	Default Variant = iota
	// Chat is for messages: 14 DIP text, headings barely larger than it and tighter room.
	Chat
)

type Smoothing int

const (
	// Balanced paces text evenly, catching up within 120 ms of its arrival.
	Balanced Smoothing = iota
	// Realtime shows text closest to as it comes, within 40 ms.
	Realtime
	// Silky paces text the most smoothly, within 170 ms.
	Silky
)

type Granularity int

const (
	// ByChar shows a character at a time.
	ByChar Granularity = iota
	// ByWord shows a word at a time.
	ByWord
)

type MarkdownProps struct {
	// Variant picks the type scale and the room between blocks.
	Variant Variant
	// FontSize is the size of body text in DIPs: 16, or 14 in Chat, when zero.
	FontSize float32
	// HeaderMultiple scales how much larger headings are than text: 1, or 0.25 in Chat, when
	// zero. A heading of level 1 is 1 + 1.5 × HeaderMultiple times the text.
	HeaderMultiple float32
	// MarginMultiple scales the room between blocks: 2, or 1 in Chat, when zero.
	MarginMultiple float32
	// LineHeight is how many times its size a line of text is: 1.8, or 1.6 in Chat, when zero.
	LineHeight float32
	// FullFeaturedCodeBlock shows code blocks with Highlighter's full-featured header; without
	// it a block of one short line shows as a Snippet.
	FullFeaturedCodeBlock bool
	// Code overrides rendering for the listed fence languages, matched exactly by the first
	// word of the fence's info string. Read the block's Code and Open in bindings to follow it
	// while it streams. Unmatched languages use the usual Snippet or Highlighter.
	Code map[string]func(*mmd.CodeBlockView)
	// OnLink handles a click on a link, given its destination. Return true when the click is
	// handled; return false to defer to the built-in behavior, where web links open in the
	// browser and heading anchors scroll in place.
	OnLink func(url string) bool
	// LoadImage loads an image's URL off the UI goroutine; images show as their descriptions
	// without it.
	LoadImage func(url string) (ui.ImageSource, error)
	// Animated shows a source still being written at an even pace.
	Animated bool
	// Done, when provided, reports when an animated source is complete.
	// The view tracks it alongside the source until the last text is revealed.
	Done func() bool
	// Smoothing is how evenly an animated source comes in.
	Smoothing Smoothing
	// Granularity is what an animated source shows at a time.
	Granularity Granularity
}

type scale struct {
	fontSize, headerMultiple, marginMultiple, lineHeight float32
}

func scaleOf(p MarkdownProps) scale {
	s := scale{16, 1, 2, 1.8}
	if p.Variant == Chat {
		s = scale{14, 0.25, 1, 1.6}
	}
	set := func(v *float32, o float32) {
		if o > 0 {
			*v = o
		}
	}
	set(&s.fontSize, p.FontSize)
	set(&s.headerMultiple, p.HeaderMultiple)
	set(&s.marginMultiple, p.MarginMultiple)
	set(&s.lineHeight, p.LineHeight)
	return s
}

func themeFor(tk *theme.Tokens, p MarkdownProps) *mmd.Theme {
	s := scaleOf(p)
	th := &mmd.Theme{
		FontSize:         s.fontSize,
		CodeFont:         "monospace",
		LineHeight:       s.lineHeight,
		Text:             tk.Text,
		Muted:            tk.TextSecondary,
		Link:             tk.InfoText,
		Strong:           tk.Text,
		StrongWeight:     600,
		Code:             tk.Text,
		CodeBackground:   tk.FillSecondary,
		CodeSize:         0.875,
		BlockSpacing:     s.marginMultiple * 0.5,
		ItemSpacing:      s.marginMultiple * 0.33,
		QuoteBar:         tk.Border,
		QuoteText:        tk.TextSecondary,
		QuoteBarWidth:    4,
		Alerts:           [5]style.Color{tk.Info, tk.Success, tk.Purple, tk.Warning, tk.Error},
		Rule:             tk.Border,
		TableBorder:      tk.BorderSecondary,
		TableHeader:      tk.FillQuaternary,
		TableCellPadding: [2]float32{1, 0.75},
		Checkbox:         tk.Primary,
	}
	grow := [6]float32{1.5, 1, 0.5, 0.25, 0, 0}
	for i := range th.Headings {
		size := 1 + grow[i]*s.headerMultiple
		room := max(s.headerMultiple*s.marginMultiple*0.4*size, 1)
		th.Headings[i] = mmd.HeadingStyle{Size: size, Weight: 700, Color: tk.Text, Top: room, Bottom: room}
	}
	return th
}

// Markdown shows src in Lobe's typography, with selectable text and highlighted code blocks.
func Markdown[V ui.StringValue](src V, p MarkdownProps) *mmd.ViewElement {
	reveal := revealFor(p)
	o := mmd.Options{
		Theme:  themeFor(theme.TokensOf(), p),
		Reveal: &reveal,
		OnLink: p.OnLink,
		Code:   p.Code,
	}
	if loadImage := p.LoadImage; loadImage != nil {
		o.LoadImage = func(_ context.Context, url string) (ui.ImageSource, error) {
			return loadImage(url)
		}
	}
	size := o.Theme.FontSize * 0.85
	full := p.FullFeaturedCodeBlock
	o.CodeBlock = func(b *mmd.CodeBlockView) {
		ui.DynamicOn(b.Code, func(src string) {
			if !full && singleLine(src) {
				code.Snippet(src, code.SnippetProps{Language: b.Language, FontSize: size})
				return
			}
			code.Highlighter(src, code.HighlighterProps{Language: b.Language, FullFeatured: full, FontSize: size})
		})
	}
	var md *mmd.ViewElement
	ui.Column().Style(style.AlignSelf(style.Stretch)).Children(func() {
		switch {
		case p.Done != nil:
			md = mmd.Stream(src, p.Done, &o)
		case p.Animated:
			md = mmd.Stream(src, false, &o)
		default:
			md = mmd.View(src, &o)
		}
	})
	return md
}

// Revealed reports whether the Markdown view has shown all of its source.
func Revealed(el *mmd.ViewElement) bool { return el.Revealed().Get() }

func revealFor(p MarkdownProps) mmd.Reveal {
	r := mmd.Reveal{Unit: mmd.ByCharacter, CatchUp: 120 * time.Millisecond, Fade: 300 * time.Millisecond}
	switch p.Smoothing {
	case Realtime:
		r.CatchUp = 40 * time.Millisecond
	case Silky:
		r.CatchUp = 170 * time.Millisecond
	}
	if p.Granularity == ByWord {
		r.Unit = mmd.ByWord
	}
	return r
}

func singleLine(src string) bool {
	src = strings.TrimRight(src, "\n")
	return !strings.Contains(src, "\n") && utf8.RuneCountInString(src) <= 32
}
