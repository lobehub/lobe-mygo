package surface

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Glass tints a blurred backdrop. An unset Hover or Pressed tint uses Tint.
type Glass struct {
	Tint, Hover, Pressed style.Color
	// Opacity is the normal tint's opacity, 0.6 by default.
	Opacity float32
}

func (g Glass) Apply(el ui.Element) ui.Element {
	return ApplyGlass(el, func() Glass { return g })
}

// ApplyGlass lets the tint follow signals and repaints when transparency preferences change.
func ApplyGlass(el ui.Element, look func() Glass) ui.Element {
	c := ui.Current()
	return el.MaterialFunc(func() ui.Material {
		return glassMaterial{Glass: look(), opaque: c.Preferences().ReduceTransparency}
	})
}

type glassMaterial struct {
	Glass
	opaque bool
}

func (g glassMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	tint := g.Tint
	if g.Hover.IsSet() && p.Hovered() {
		tint = g.Hover
	}
	if g.Pressed.IsSet() && p.Pressed() {
		tint = g.Pressed
	}
	tint = p.Theme().Resolve(tint)
	tint.A = 255
	if !g.opaque {
		glass.Blur{Radius: 12}.PaintMaterial(p, box, radii)
		opacity := g.Opacity
		if opacity == 0 {
			opacity = 0.6
		}
		// Keep the tint when the renderer cannot draw the blur.
		tint = tint.Alpha(opacity)
	}
	p.FillRadii(box, radii, tint)
}
