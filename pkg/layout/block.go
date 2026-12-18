package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/surface"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type BlockVariant int

const (
	BlockFilled BlockVariant = iota
	BlockOutlined
	BlockBorderless
)

type BlockProps struct {
	// Variant picks the surface: Filled tints it, Outlined puts it on the container color inside a
	// border, Borderless has none.
	Variant BlockVariant
	// Clickable makes the block a button that deepens its surface under the pointer; give the
	// returned element an OnClick handler.
	Clickable bool
	// Shadow lifts the block with a soft layered shadow in the border colors.
	Shadow bool
	// Glass blurs the backdrop through a translucent surface.
	Glass bool
}

var blockTransition = &ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true}

// Block is a rounded column on a Lobe UI surface; give it its size and children.
func Block(p BlockProps) ui.Element {
	tk := theme.TokensOf()
	var b ui.Element
	if p.Clickable {
		b = ui.ButtonBase().Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Cursor(s.CursorPointer))
	} else {
		b = ui.Box()
	}
	b.Style(s.Radius(tk.BorderRadius)).Style(ui.Animate(blockTransition))
	switch p.Variant {
	case BlockOutlined:
		b.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
		if p.Clickable {
			b.Style(s.Hover(s.BorderColor(tk.Border)))
		}
	case BlockBorderless:
		if p.Clickable {
			b.Style(s.Hover(s.Background(tk.FillTertiary)))
		}
	default:
		b.Style(s.Background(tk.FillTertiary))
		if p.Clickable {
			b.Style(s.Hover(s.Background(tk.FillSecondary)))
		}
	}
	if p.Glass {
		glass := surface.Glass{Tint: tk.BgLayout}
		if p.Variant == BlockOutlined {
			glass.Tint = tk.BgContainer
		} else if p.Clickable {
			fill := tk.FillSecondary
			if p.Variant == BlockBorderless {
				fill = tk.FillTertiary
			}
			glass.Hover = tk.BgLayout.Mix(s.RGB(fill.R, fill.G, fill.B), float32(fill.A)/255)
		}
		glass.Apply(b)
	}
	if p.Shadow {
		b.Style(s.Shadow(
			s.BoxShadow{Y: 1, Spread: -1, Color: tk.Border},
			s.BoxShadow{Y: 1, Blur: 2, Spread: -0.5, Color: tk.Border},
			s.BoxShadow{Y: 2, Blur: 2, Spread: -1, Color: tk.BorderSecondary},
			s.BoxShadow{Y: 3, Blur: 6, Spread: -4, Color: tk.BorderSecondary},
		))
	}
	return b
}
