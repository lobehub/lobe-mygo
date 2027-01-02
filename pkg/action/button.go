package action

import (
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ButtonVariant int

const (
	Default ButtonVariant = iota
	Primary
	Dashed
	Filled
	Text
	Link
)

type ButtonProps struct {
	// Variant picks the surface: Primary fills with the primary color, Default and Dashed sit on
	// the container with a border, Filled uses a neutral fill, Text and Link have no surface.
	Variant ButtonVariant
	// Size sets the height (24, 32 or 40), padding, font size and corner radius.
	Size theme.Size
}

type buttonMetrics struct {
	height, paddingX, fontSize float32
}

var buttonTransition = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)},
	Colors:    true,
})

func Button(label string, p ButtonProps) ui.Element {
	return StyleButton(ui.ButtonBase(), label, p)
}

// StyleButton gives b, a button of any kind, as a menu's trigger (ui.MenuBase), the look of Button
// with label.
func StyleButton(b ui.Element, label string, p ButtonProps) ui.Element {
	m, radius := buttonSize(ui.Untrack(theme.TokensOf), p.Size)

	b.Style(style.Height(m.height), style.Padding(0, m.paddingX), style.Gap(6), style.Radius(radius),
		style.FontSize(m.fontSize), style.FontWeight(500), style.Cursor(style.CursorPointer),
		style.BorderWidth(1), buttonTransition)
	b.Style(style.Dynamic(func() style.Attr {
		tk := theme.TokensOf()
		colors := func(state buttonState) style.Attr {
			bg, border, fg := buttonColors(tk, p.Variant, state)
			return style.Of(style.Background(bg), style.BorderColor(border), style.TextColor(fg))
		}
		return style.Of(colors(buttonRest), style.Hover(colors(buttonHover)), style.Pressed(colors(buttonActive)))
	}))
	switch p.Variant {
	case Dashed:
		b.Style(style.BorderStyle(style.Dashed))
	case Link:
		b.Style(style.Padding(0))
	}

	if label != "" {
		b.Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
	}
	return b
}

func buttonSize(tk *theme.Tokens, s theme.Size) (buttonMetrics, float32) {
	switch s {
	case theme.Small:
		return buttonMetrics{24, 8, 12}, tk.BorderRadiusSM
	case theme.Large:
		return buttonMetrics{40, 16, 14}, tk.BorderRadius
	default:
		return buttonMetrics{32, 14, 13}, tk.BorderRadiusSM
	}
}

type buttonState int

const (
	buttonRest buttonState = iota
	buttonHover
	buttonActive
)

func buttonColors(tk *theme.Tokens, v ButtonVariant, s buttonState) (bg, border, fg style.Color) {
	pick := func(rest, hover, active style.Color) style.Color {
		switch s {
		case buttonActive:
			return active
		case buttonHover:
			return hover
		}
		return rest
	}
	switch v {
	case Primary:
		c := pick(tk.Primary, tk.PrimaryHover, tk.PrimaryActive)
		return c, c, tk.PrimaryForeground
	case Filled:
		return pick(tk.FillTertiary, tk.FillSecondary, tk.Fill), style.Transparent, tk.Text
	case Text:
		return pick(style.Transparent, tk.FillSecondary, tk.FillSecondary), style.Transparent, tk.Text
	case Link:
		return style.Transparent, style.Transparent, pick(tk.Primary, tk.PrimaryHover, tk.PrimaryHover)
	default:
		bg = pick(tk.BgContainer, layer(tk.BgContainer, tk.FillTertiary), layer(tk.BgContainer, tk.FillSecondary))
		border = tk.Border
		if s != buttonRest {
			border = theme.Mix(tk.Border, tk.Text, 0.08)
		}
		return bg, border, tk.Text
	}
}

func layer(base, top style.Color) style.Color {
	return base.Mix(style.RGB(top.R, top.G, top.B), float32(top.A)/255)
}
