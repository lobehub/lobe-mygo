package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type FloatingPanelPlacement int

const (
	FloatingBottomRight FloatingPanelPlacement = iota
	FloatingBottomLeft
	FloatingTopRight
	FloatingTopLeft
)

type FloatingPanelProps struct {
	// Title shows in the header and names the panel.
	Title string
	// Actions builds buttons in the header before the close button, 4 DIPs apart.
	Actions func()
	// Footer builds a row under the content, over a line.
	Footer func()
	// Placement is the corner of the window the panel sits in.
	Placement FloatingPanelPlacement
	// Offset is how far in from the corner it sits: 8 DIPs when zero.
	Offset float32
	// Width is the panel's width, at most the window's less 32: 640 DIPs when zero.
	Width float32
	// Height is the panel's height: as tall as its content when zero, at most the window's less 32.
	Height float32
	// MinWidth and MinHeight bound the size a drag gives it: 320 and 180 DIPs when zero.
	MinWidth, MinHeight float32
	// MaxWidth and MaxHeight bound the size a drag gives it: the window's less 16 when zero.
	MaxWidth, MaxHeight float32
	// NoResize leaves out the edges that resize it. Those facing away from its corner do.
	NoResize bool
	// NoClose leaves out the close button.
	NoClose bool
	// NoKeyboard keeps Escape from closing it.
	NoKeyboard bool
	// NoOutsideClose keeps a press outside it from closing it.
	NoOutsideClose bool
	// Mask dims the window behind the panel and takes its presses.
	Mask bool
	// OnResize gets the size a drag gives it, as it changes.
	OnResize func(width, height float32)
}

type floatEdge struct {
	left, right, top, bottom bool
}

var (
	floatIn  = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}
	floatOut = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 1, 1)}
)

func (pl FloatingPanelPlacement) top() bool { return pl == FloatingTopLeft || pl == FloatingTopRight }
func (pl FloatingPanelPlacement) left() bool {
	return pl == FloatingTopLeft || pl == FloatingBottomLeft
}

func floatEdges(pl FloatingPanelPlacement) []floatEdge {
	v, h := floatEdge{top: true}, floatEdge{left: true}
	if pl.top() {
		v = floatEdge{bottom: true}
	}
	if pl.left() {
		h = floatEdge{right: true}
	}
	return []floatEdge{v, h, {left: h.left, right: h.right, top: v.top, bottom: v.bottom}}
}

// FloatingPanel shows content in a panel floating at a corner of the window.
// Its free edges resize it.
func FloatingPanel(open *ui.Signal[bool], p FloatingPanelProps, content func()) {
	tk := theme.TokensOf()
	size := ui.NewSignal(ui.Size{})
	shown := ui.NewSignal(false)
	phase := ui.NewAnimated(0, floatIn)
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			shown.Set(true)
			phase.Animate(1, floatIn)
		} else {
			phase.Animate(0, floatOut)
		}
	})
	ui.Watch(phase.Settled, func(settled, _ bool) {
		if settled && !open.Peek() {
			shown.Set(false)
		}
	})
	offset := orDefault(p.Offset, 8)
	far := max(0, 32-offset)
	ui.Show(shown, func() {
		ui.Overlay(func() {
			if p.Mask {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					s.Background(func() s.Color { return tk.BgMask.Alpha(phase.Get()) })).OnClick(func() {
					if !p.NoOutsideClose {
						open.Set(false)
					}
				})
			}
			frame := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).PassThrough(true)
			top, bottom := far, offset
			if p.Placement.top() {
				top, bottom = offset, far
			} else {
				frame.Style(s.Justify(s.End))
			}
			left, right := far, offset
			if p.Placement.left() {
				left, right = offset, far
				frame.Style(s.Align(s.Start))
			} else {
				frame.Style(s.Align(s.End))
			}
			frame.Style(s.Padding(top, right, bottom, left))
			frame.Children(func() { floatingBody(tk, frame, open, size, phase, p, content) })
		})
	})
}

func floatingBody(tk *theme.Tokens, frame ui.Element, open *ui.Signal[bool], size *ui.Signal[ui.Size], phase *ui.Animated, p FloatingPanelProps, content func()) {
	minW, minH := orDefault(p.MinWidth, 320), orDefault(p.MinHeight, 180)
	panel := ui.Box().Role(ui.RoleDialog).Label(p.Title).Style(s.Shrink(1), s.MaxWidth(s.Percent(100)),
		s.MaxHeight(s.Percent(100)), s.MinWidth(minW), s.MinHeight(minH),
		s.Width(func() s.Length { return s.Px(orDefault(size.Get().Width, orDefault(p.Width, 640))) }),
		s.Height(func() s.Length {
			if h := orDefault(size.Get().Height, p.Height); h > 0 {
				return s.Px(h)
			}
			return s.Auto
		}),
	)
	rise, origin := float32(12), float32(1)
	if p.Placement.top() {
		rise, origin = -12, 0
	}
	panel.Style(s.Origin(1, origin), s.Y(func() float32 { return rise * (1 - phase.Get()) }),
		s.Scale(func() float32 { return 0.98 + 0.02*phase.Get() }), s.Opacity(phase.Get))
	if !p.NoKeyboard {
		panel.OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })
	}
	if !p.NoOutsideClose && !p.Mask {
		panel.OnPressOutside(func() { open.Set(false) })
	}
	tk.Elevate(panel, theme.BoxShadowSecondary)
	panel.Style(s.Radius(12)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(12), s.Overflow(s.Clip), s.Background(tk.BgElevated), s.TextColor(tk.Text), s.FontSize(tk.FontSize)).Children(func() {
			floatHeader(tk, open, p)
			ui.ScrollView().Style(s.Grow(1), s.Shrink(1)).Children(content)
			if p.Footer != nil {
				ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Padding(12, 16), s.Align(s.Center), s.Justify(s.End), s.BorderColor(tk.BorderSecondary), s.BorderWidth(1, 0, 0, 0)).Children(p.Footer)
			}
		})
		if !p.NoResize {
			for i, e := range floatEdges(p.Placement) {
				floatResize(tk, i, e, panel, frame, size, minW, minH, p)
			}
		}
	})
}

func floatHeader(tk *theme.Tokens, open *ui.Signal[bool], p FloatingPanelProps) {
	ui.Row().Style(s.NoShrink(true), s.MinHeight(48), s.Padding(8, 16), s.Gap(8), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderColor(tk.BorderSecondary), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Text(p.Title).Style(s.FontSize(14), s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Basis(0))
		ui.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center), s.Margin(s.Pad(0, -4, 0, 0).Logical())).Children(func() {
			if p.Actions != nil {
				p.Actions()
			}
			if !p.NoClose {
				dialogClose(tk, 16).OnClick(func() { open.Set(false) })
			}
		})
	})
}

func floatResize(tk *theme.Tokens, i int, edge floatEdge, panel, frame ui.Element, size *ui.Signal[ui.Size], minW, minH float32, p FloatingPanelProps) {
	h := floatHandle(tk, edge).Key(i)
	var start ui.Point
	var bounds ui.Rect
	dragging := false
	h.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				start, bounds = ev.Window, panel.LayoutBounds()
				dragging = true
			}
		case ui.PointerMove:
			if !dragging {
				return
			}
			win := frame.LayoutBounds()
			maxW, maxH := orDefault(p.MaxWidth, win.W-16), orDefault(p.MaxHeight, win.H-16)
			w, height := bounds.W, bounds.H
			dx, dy := ev.Window.X-start.X, ev.Window.Y-start.Y
			switch {
			case edge.left:
				w -= dx
			case edge.right:
				w += dx
			}
			switch {
			case edge.top:
				height -= dy
			case edge.bottom:
				height += dy
			}
			next := ui.Size{Width: clampFloat(w, minW, max(minW, maxW)), Height: clampFloat(height, minH, max(minH, maxH))}
			size.Set(next)
			if p.OnResize != nil {
				p.OnResize(next.Width, next.Height)
			}
		case ui.PointerRelease, ui.PointerCancel:
			dragging = false
		}
	})
}

func floatHandle(tk *theme.Tokens, e floatEdge) ui.Element {
	h := ui.Box().Style(s.Position(s.Absolute), s.ZIndex(1))
	corner := (e.left || e.right) && (e.top || e.bottom)
	switch {
	case corner:
		h.Style(s.Width(10), s.Height(10))
		if e.left {
			h.Style(s.Left(-5))
		} else {
			h.Style(s.Right(-5))
		}
		if e.top {
			h.Style(s.Top(-5))
		} else {
			h.Style(s.Bottom(-5))
		}
		if e.left == e.top {
			h.Style(s.Cursor(s.CursorResizeNWSE))
		} else {
			h.Style(s.Cursor(s.CursorResizeNESW))
		}
		return h
	case e.top || e.bottom:
		h.Style(s.Left(16), s.Right(16), s.Height(8), s.Cursor(s.CursorResizeNS))
		if e.top {
			h.Style(s.Top(-4))
		} else {
			h.Style(s.Bottom(-4))
		}
	default:
		h.Style(s.Top(16), s.Bottom(16), s.Width(8), s.Cursor(s.CursorResizeEW))
		if e.left {
			h.Style(s.Left(-4))
		} else {
			h.Style(s.Right(-4))
		}
	}
	lit := ui.NewSignal(false)
	h.OnHover(lit.Set)
	h.Children(func() {
		line := ui.Box().Style(s.Position(s.Absolute), s.Radius(999), s.Background(tk.Primary.Alpha(0.55)),
			s.Opacity(func() float32 {
				if lit.Get() {
					return 1
				}
				return 0
			})).IgnoreInput(true)
		switch {
		case e.top:
			line.Style(s.Left(0), s.Right(0), s.Top(3), s.Height(2))
		case e.bottom:
			line.Style(s.Left(0), s.Right(0), s.Bottom(3), s.Height(2))
		case e.left:
			line.Style(s.Top(0), s.Bottom(0), s.Left(3), s.Width(2))
		default:
			line.Style(s.Top(0), s.Bottom(0), s.Right(3), s.Width(2))
		}
	})
	return h
}

func orDefault(v, fallback float32) float32 {
	if v > 0 {
		return v
	}
	return fallback
}

func clampFloat(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}
