package choice

import (
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
)

type SwitchProps struct {
	// Size is theme.Middle (36 by 22 DIPs) or theme.Small (28 by 16).
	Size theme.Size
}

type switchMetrics struct {
	w, h, thumb, checkedX, pressedCheckedX, pressedWidth float32
}

var switchTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}, Colors: true, Shadow: true})

func Switch(on *ui.Signal[bool], p SwitchProps) ui.Element {
	tk := theme.TokensOf()
	m := switchMetrics{36, 22, 18, 14, 10, 22}
	if p.Size == theme.Small {
		m = switchMetrics{28, 16, 12, 12, 8, 16}
	}

	hovered, pressed := ui.NewSignal(false), ui.NewSignal(false)
	track := ui.SwitchBase(on).Style(s.Width(m.w), s.Height(m.h), s.Padding(2), s.Radius(100),
		s.Cursor(s.CursorPointer), switchTransition).
		OnHover(hovered.Set).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pressed.Set(true)
			case ui.PointerRelease, ui.PointerCancel:
				pressed.Set(false)
			}
		})
	track.Style(s.Background(func() s.Color {
		switch {
		case on.Get() && hovered.Get():
			return tk.PrimaryHover
		case on.Get():
			return tk.Primary
		case hovered.Get():
			return tk.Fill
		default:
			return tk.FillSecondary
		}
	}), s.Shadow(func() s.BoxShadow {
		if on.Get() {
			return s.BoxShadow{Y: 1.5, Blur: 3, Color: s.RGBA(0, 0, 0, 0.18), Inset: true}
		}
		return s.BoxShadow{Y: 1.5, Blur: 2, Color: s.RGBA(0, 0, 0, 0.08), Inset: true}
	}))

	track.Children(func() {
		w := ui.AnimateTo(func() float32 {
			if pressed.Get() {
				return m.pressedWidth
			}
			return m.thumb
		}, motion.SwitchThumb)
		x := ui.AnimateTo(func() float32 {
			if !on.Get() {
				return 0
			}
			if pressed.Get() {
				return m.pressedCheckedX
			}
			return m.checkedX
		}, motion.SwitchThumb)
		ui.Box().Style(s.Width(func() s.Length { return s.Px(w.Get()) }), s.X(x.Get),
			s.Height(m.thumb), s.Radius(m.thumb/2), s.Background(tk.BgContainer),
			s.Shadow(s.BoxShadow{Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.04)},
				s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.06)},
				s.BoxShadow{Y: 3, Blur: 8, Color: s.RGBA(0, 30, 80, 0.16)}))
	})
	return track
}
