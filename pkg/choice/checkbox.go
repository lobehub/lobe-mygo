package choice

import (
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CheckboxShape int

const (
	CheckboxSquare CheckboxShape = iota
	CheckboxCircle
)

type CheckboxProps struct {
	// Indeterminate shows a dash instead of a check, for a box over a partly checked group.
	Indeterminate bool
	// Shape rounds the box: CheckboxSquare has 4 DIP corners, CheckboxCircle is round.
	Shape CheckboxShape
	// Size is the box's side in DIPs; 0 is 16.
	Size float32
}

var (
	checkGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	dashGlyph  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))

	checkboxTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.215, 0.61, 0.355, 1)}, Colors: true})
)

func Checkbox(checked *ui.Signal[bool], label string, p CheckboxProps) ui.Element {
	tk := theme.TokensOf()
	size := p.Size
	if size <= 0 {
		size = 16
	}

	checkState := func(on bool) ui.CheckState {
		if on {
			return ui.CheckOn
		}
		return ui.CheckOff
	}
	previous := checked.Peek()
	state := checkState(previous)
	if p.Indeterminate {
		state = ui.CheckMixed
	}
	checkedState := ui.NewSignal(state)
	ui.Watch(checked.Get, func(on, _ bool) {
		if on != previous {
			previous = on
			checkedState.Set(checkState(on))
		}
	})
	row := ui.CheckboxStateBase(checkedState).Style(s.Gap(8), s.Cursor(s.CursorPointer)).
		OnChange(func() { checked.Set(checkedState.Peek() == ui.CheckOn) })
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)

	radius := float32(4)
	glyphScale := float32(0.75)
	if p.Shape == CheckboxCircle {
		radius, glyphScale = size/2, 0.66
	}

	row.Children(func() {
		box := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(radius), s.BorderWidth(1), s.BorderColor(func() s.Color {
			switch {
			case checkedState.Get() != ui.CheckOff:
				return tk.Primary
			case hovered.Get():
				return tk.Border
			default:
				return tk.BorderSecondary
			}
		}), s.Background(func() s.Color {
			if checkedState.Get() != ui.CheckOff {
				return tk.Primary
			}
			return tk.BgContainer
		}), s.TextColor(tk.PrimaryForeground), s.Align(s.Center), s.Justify(s.Center)).Style(checkboxTransition)
		box.Children(func() {
			ui.DynamicOn(checkedState.Get, func(state ui.CheckState) {
				switch state {
				case ui.CheckOn:
					ui.Icon(checkGlyph).Style(s.FontSize(size * glyphScale))
				case ui.CheckMixed:
					ui.Icon(dashGlyph).Style(s.FontSize(size * glyphScale))
				}
			})
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
	return row
}
