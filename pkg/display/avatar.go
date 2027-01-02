package display

import (
	"hash/fnv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type AvatarShape int

const (
	AvatarSquare AvatarShape = iota
	AvatarCircle
)

type AvatarFallback int

const (
	AvatarMarble AvatarFallback = iota
	AvatarText
)

type AvatarProps struct {
	// Size is the width and height: 48 DIPs when zero.
	Size float32
	// Shape rounds the corners by a sixth of the size, or makes the avatar a circle.
	Shape AvatarShape
	// Image shows instead of the text, covering the avatar.
	Image ui.ImageSource
	// Fallback is what a name shows without an Image: marbled colors seeded by the name, the same
	// for the same name, or its first two letters.
	Fallback AvatarFallback
	// Full shows all of the text in the AvatarText fallback, not only its first two letters.
	Full bool
	// Background fills the avatar, and the text takes the color that reads on it.
	Background style.Color
}

var avatarPalette = []style.Color{style.Hex("#383838"), style.Hex("#7858f9"), style.Hex("#f8f7bf"), style.Hex("#ffdd1f"), style.Hex("#f88c13")}

// Avatar shows a user or an agent: an Image, an emoji, or a name drawn as the Fallback says.
func Avatar(avatar string, p AvatarProps) ui.Element {
	tk := theme.TokensOf()
	size := p.Size
	if size == 0 {
		size = 48
	}
	root := ui.Row().Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Overflow(style.Clip)).Unselectable()
	switch {
	case p.Shape == AvatarCircle:
		root.Style(style.Radius(size / 2))
	case size < 24:
		root.Style(style.Radius(size * 0.33))
	default:
		root.Style(style.Radius(max(size/6, 2)))
	}
	emoji := isEmoji(avatar)
	bg := p.Background
	if bg == (style.Color{}) && !emoji {
		bg = tk.Border
	}
	root.Style(style.Background(bg))

	root.Children(func() {
		switch {
		case p.Image != nil:
			ui.Image(func() ui.ImageSource { return p.Image }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
		case emoji:
			scale := float32(0.8)
			if p.Background != (style.Color{}) {
				scale *= 0.85
			}
			ui.Text(avatar).Style(style.FontSize(size*scale), style.LineHeight(1), style.SingleLine(true))
		case p.Fallback == AvatarText:
			text := strings.ToUpper(avatar)
			if !p.Full {
				text = string([]rune(text)[:min(2, utf8.RuneCountInString(text))])
			}
			ui.Text(text).Style(style.FontSize(size*0.5), style.FontWeight(700), style.LineHeight(1), style.SingleLine(true), style.TextColor(readable(bg)))
		default:
			marble(avatar, size)
		}
	})
	return root
}

func isEmoji(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return r >= 0x1F000 || unicode.Is(unicode.So, r)
}

func readable(bg style.Color) style.Color {
	if luminance(bg) > 0.4 {
		return style.RGB(0, 0, 0)
	}
	return style.RGB(255, 255, 255)
}

func luminance(c style.Color) float32 {
	return (0.2126*float32(c.R) + 0.7152*float32(c.G) + 0.0722*float32(c.B)) / 255
}

func marble(seed string, size float32) {
	h := fnv.New32a()
	h.Write([]byte(seed))
	n := h.Sum32()
	pick := func(i uint32) style.Color { return avatarPalette[(n>>(i*3)+i)%uint32(len(avatarPalette))] }
	unit := func(i uint32) float32 { return float32((n>>(i*4))&0xf)/15 - 0.5 }
	base, a, b := pick(0), pick(1), pick(2)
	if a == base {
		a = avatarPalette[(n+1)%uint32(len(avatarPalette))]
	}
	if b == a {
		b = avatarPalette[(n+2)%uint32(len(avatarPalette))]
	}
	blur := size * 7 / 80
	ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Background(base))
	ui.Box().Style(style.Position(style.Absolute), style.Width(size*0.9), style.Height(size*1.1), style.Radius(size*0.45), style.Background(a), style.Left(size*(0.35+0.3*unit(1))), style.Top(size*(-0.2+0.3*unit(2)))).Style(style.Rotate(180 * unit(3))).Blur(blur)
	ui.Box().Style(style.Position(style.Absolute), style.Width(size*0.8), style.Height(size*0.7), style.Radius(size*0.35), style.Background(b), style.Left(size*(-0.15+0.3*unit(4))), style.Top(size*(0.4+0.3*unit(5)))).Style(style.Rotate(180 * unit(6))).Blur(blur)
}
