package display

import (
	"time"

	"github.com/egoist/mygo/style"

	"github.com/egoist/mygo/ui"
)

type IconSize int

const (
	IconInherit IconSize = iota
	IconSmall
	IconMiddle
	IconLarge
)

type IconProps struct {
	// Size picks 14, 20 or 24 DIPs; IconInherit follows the font size around the icon.
	Size IconSize
	// Spin turns the icon once a second, as a loading indicator.
	Spin bool
}

func iconPixels(s IconSize) float32 {
	switch s {
	case IconSmall:
		return 14
	case IconMiddle:
		return 20
	case IconLarge:
		return 24
	}
	return 0
}

func Icon(svg *ui.SVG, p IconProps) ui.Element {
	icon := ui.Icon(svg)
	if px := iconPixels(p.Size); px > 0 {
		icon.Style(style.FontSize(px))
	}
	if p.Spin {
		phase := ui.Loop(time.Second, ui.Linear)
		icon.Style(style.Rotate(func() float32 { return phase.Get() * 360 }))
	}
	return icon
}
