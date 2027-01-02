package field

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type InputVariant int

const (
	InputOutlined InputVariant = iota
	InputFilled
	InputBorderless
)

type InputProps struct {
	// Variant picks the surface: Outlined sits on the container with a border, Filled uses a
	// neutral fill, Borderless has neither.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding, font size and corner radius.
	Size theme.Size
	// Placeholder shows while the input is empty.
	Placeholder string
	// Prefix shows an icon before the text.
	Prefix *ui.SVG
	// Suffix shows an icon after the text.
	Suffix *ui.SVG
	// Invalid draws the error border, and the error ring while focused.
	Invalid bool
	// InvalidReader supplies the current invalid state when it changes after mounting.
	InvalidReader ui.Reader[bool]
	// OnChange and OnSubmit receive the current text after a user edit or submit.
	OnChange, OnSubmit func(string)
}

type TextAreaProps struct {
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Placeholder shows while the text area is empty.
	Placeholder string
	// MinRows is the height in lines when empty; 0 is 2.
	MinRows int
	// MaxRows is how many lines it grows to before it scrolls; 0 is 8.
	MaxRows int
	// Invalid draws the error border, and the error ring while focused.
	Invalid bool
	// InvalidReader supplies the current invalid state when it changes after mounting.
	InvalidReader ui.Reader[bool]
}

var fieldTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true, Shadow: true})

func Input(value *ui.Signal[string], p InputProps) ui.Element {
	tk := theme.TokensOf()
	colors := theme.TokenReader()
	root := fieldRow(tk, p.Size).Style(s.Gap(8), s.Width(s.Fill), s.MinWidth(80))
	focused := ui.NewSignal(false)
	var input ui.Element
	root.Children(func() {
		affix(p.Prefix)
		input = ui.TextInputBase(value).Placeholder(p.Placeholder).
			OnChange(func() {
				if p.OnChange != nil {
					p.OnChange(value.Peek())
				}
			}).
			OnSubmit(func() {
				if p.OnSubmit != nil {
					p.OnSubmit(value.Peek())
				}
			}).
			Style(s.Grow(1), s.PlaceholderColor(func() s.Color { return colors().TextPlaceholder })).FocusRing(false)
		affix(p.Suffix)
	})
	input.OnFocus(focused.Set)
	styleField(root, p.Variant, fieldInvalid(p.Invalid, p.InvalidReader), focused.Get)
	return input
}

func TextArea(value *ui.Signal[string], p TextAreaProps) ui.Element {
	tk, colors := theme.TokensOf(), theme.TokenReader()
	minRows, maxRows := p.MinRows, p.MaxRows
	if minRows <= 0 {
		minRows = 2
	}
	if maxRows <= 0 {
		maxRows = 8
	}
	focused := ui.NewSignal(false)
	root := ui.Column().Style(s.Padding(8, 12), s.Radius(tk.BorderRadius), s.FontSize(14), s.Width(s.Fill),
		s.TextColor(func() s.Color { return colors().Text }), s.Cursor(s.CursorText), fieldTransition)
	var area ui.Element
	root.Children(func() {
		area = ui.TextAreaBase(value).Lines(minRows, maxRows).
			Placeholder(p.Placeholder).
			Style(s.PlaceholderColor(func() s.Color { return colors().TextPlaceholder }), s.Width(s.Fill), s.MinHeight(float32(minRows)*18)).FocusRing(false).OnFocus(focused.Set)
	})
	styleField(root, p.Variant, fieldInvalid(p.Invalid, p.InvalidReader), focused.Get)
	return area
}

func affix(svg *ui.SVG) {
	if svg != nil {
		colors := theme.TokenReader()
		ui.Icon(svg).Style(s.TextColor(func() s.Color { return colors().TextTertiary }))
	}
}

func fieldInvalid(invalid bool, reader ui.Reader[bool]) func() bool {
	if reader != nil {
		return reader.Get
	}
	return func() bool { return invalid }
}

func styleField(root ui.Element, v InputVariant, invalid, focused func() bool) {
	colors := theme.TokenReader()
	hovered := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	root.Style(
		s.Background(func() s.Color {
			tk := colors()
			switch v {
			case InputFilled:
				if hovered.Get() && !focused() {
					return tk.FillSecondary
				}
				return tk.FillTertiary
			case InputBorderless:
				return s.Transparent
			default:
				return tk.BgContainer
			}
		}),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			tk := colors()
			hover := hovered.Get() && !focused()
			if invalid != nil && invalid() {
				return tk.Error
			}
			if v == InputOutlined {
				switch {
				case hover:
					return tk.Border
				case focused():
					return tk.Primary
				default:
					return tk.BorderSecondary
				}
			}
			return s.Transparent
		}),
		s.Shadow(func() []s.BoxShadow {
			switch {
			case focused() && invalid != nil && invalid():
				return []s.BoxShadow{{Spread: 2, Color: colors().ErrorBg}}
			case focused() && v == InputOutlined:
				return []s.BoxShadow{{Spread: 2, Color: colors().PrimaryBg}}
			default:
				return nil
			}
		}),
	)
}

func fieldRow(tk *theme.Tokens, size theme.Size) ui.Element {
	return styleFieldRow(ui.Row(), tk, size)
}

func styleFieldRow(e ui.Element, tk *theme.Tokens, size theme.Size) ui.Element {
	colors := theme.TokenReader()
	minHeight, fontSize, radius, padding := float32(32), float32(14), tk.BorderRadius, float32(12)
	switch size {
	case theme.Small:
		minHeight, fontSize, radius, padding = 24, 12, tk.BorderRadiusSM, 8
	case theme.Large:
		minHeight, fontSize, radius = 40, 16, tk.BorderRadiusLG
	}
	return e.Style(s.MinHeight(minHeight), s.Padding(0, padding), s.Radius(radius), s.Align(s.Center),
		s.FontSize(fontSize), s.TextColor(func() s.Color { return colors().Text }), s.Cursor(s.CursorText), fieldTransition)
}
