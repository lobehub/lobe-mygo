package choice

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"time"
)

type RadioProps struct {
	// Size is the circle's diameter in DIPs; 0 is 16.
	Size float32
	// Disabled dims the radio and keeps it from being chosen.
	Disabled bool
}

type RadioGroupProps struct {
	// Vertical stacks the radios; they sit in a wrapping row otherwise.
	Vertical bool
	// Gap is the space between the radios: 12 DIPs when zero.
	Gap float32
}

// Radio shows a radio button choosing value into the bound selection, with a label. Build radios of one
// choice in a RadioGroup, where the arrows move between them.
func Radio[T comparable](selected *ui.Signal[T], value T, label string, p RadioProps) ui.Element {
	tk := theme.TokensOf()
	size := p.Size
	if size <= 0 {
		size = 16
	}
	checked := func() bool { return selected.Get() == value }
	row := ui.RadioBase(selected, value).Style(s.Gap(float32(int(size/2))), s.Align(s.Center),
		s.Cursor(s.CursorPointer)).Unselectable()
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	if p.Disabled {
		row.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
	}
	row.Children(func() {
		circle := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.BorderWidth(1),
			s.BorderColor(func() s.Color {
				switch {
				case p.Disabled:
					return tk.Fill
				case checked():
					return tk.Primary
				case hovered.Get():
					return tk.Border
				default:
					return tk.BorderSecondary
				}
			}), s.Background(func() s.Color {
				switch {
				case p.Disabled:
					return tk.Fill
				case checked():
					return tk.Primary
				default:
					return tk.BgContainer
				}
			}), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), checkboxTransition)
		if p.Disabled {
			circle.Style(ui.LiveOpacity(0.25))
		}
		circle.Children(func() {
			start := float32(0)
			if selected.Peek() == value {
				start = 1
			}
			scale := ui.NewAnimated(start, ui.Animation{})
			ui.Watch(checked, func(on, _ bool) {
				if on {
					scale.Animate(1, ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut})
				} else {
					scale.Animate(0, ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.ExitEase})
				}
			})
			size := float32(int(size*0.375 + 0.5))
			radius := func() float32 { return size * scale.Get() / 2 }
			length := func() s.Length { return s.Px(radius() * 2) }
			ui.Box().Style(s.Width(length), s.Height(length), s.Radius(radius), s.Background(tk.PrimaryForeground))
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return row
}

// RadioGroup holds the radios fn builds as one choice: Tab stops at the chosen one and the arrows
// choose among them.
func RadioGroup(p RadioGroupProps, fn func()) ui.Element {
	gap := p.Gap
	if gap == 0 {
		gap = 12
	}
	g := ui.RadioGroup(fn).Style(s.Gap(gap))
	if !p.Vertical {
		g.Style(s.Direction(s.Horizontal)).Style(s.Wrap(true)).Style(s.Align(s.Center))
	}
	return g
}
