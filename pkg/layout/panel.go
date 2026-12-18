package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// Placement is the edge of its container a DraggablePanel sits at; it resizes from the edge
// opposite.
type Placement int

const (
	Right Placement = iota
	Left
	Top
	Bottom
)

type DraggablePanelProps struct {
	// Placement is the edge the panel sits at.
	Placement Placement
	// MinSize and MaxSize bound the size a drag gives it; a MaxSize of zero sets no bound.
	MinSize, MaxSize float32
	// CollapseThreshold collapses the panel when a drag leaves it this size or smaller, and keeps
	// the size it had before the drag to expand to; zero never collapses it by dragging.
	CollapseThreshold float32
	// NoToggle hides the button on the seam that collapses and expands the panel.
	NoToggle bool
	// NoBorder leaves the seam undrawn at rest, as Lobe UI's showBorder false: it still lights while
	// hovered and resized.
	NoBorder bool
}

type panelDrag struct {
	pressing   bool
	start, raw float32
}

var (
	panelResize = ui.Animation{Duration: 250 * time.Millisecond, Ease: motion.EaseOut}
	seamFade    = ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut}
)

// DraggablePanel shows content in a panel at an edge of its container, size DIPs wide (or tall at
// Top and Bottom) while expanded is true. Dragging the seam on its inner edge resizes it; the
// button on the seam collapses and expands it, and the content keeps its size and slides out with
// the inner edge.
func DraggablePanel(size *ui.Signal[float32], expanded *ui.Signal[bool], p DraggablePanelProps, content func()) ui.Element {
	tk := theme.TokensOf()
	horizontal := p.Placement == Right || p.Placement == Left

	root := ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Stretch), s.ZIndex(1))
	drag := new(panelDrag)
	hovered := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	target := func() float32 {
		if expanded.Get() {
			return size.Get()
		}
		return 0
	}
	current := ui.AnimateTo(target, panelResize)
	if horizontal {
		root.Style(s.Dynamic(func() s.Attr { return s.Width(current.Get()) }))
	} else {
		root.Style(s.Dynamic(func() s.Attr { return s.Height(current.Get()) }))
	}
	root.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
			body := ui.Column().Style(s.Position(s.Absolute))
			switch p.Placement {
			case Left:
				body.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Dynamic(func() s.Attr { return s.Width(size.Get()) }))
			case Top:
				body.Style(s.Bottom(0), s.Left(0), s.Right(0), s.Dynamic(func() s.Attr { return s.Height(size.Get()) }))
			case Bottom:
				body.Style(s.Top(0), s.Left(0), s.Right(0), s.Dynamic(func() s.Attr { return s.Height(size.Get()) }))
			default:
				body.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Dynamic(func() s.Attr { return s.Width(size.Get()) }))
			}
			body.Children(content)
		})

		handle := edge(ui.ButtonBase().Style(s.Position(s.Absolute)), p.Placement, -4, 8).
			Role(ui.RoleSeparator).Label(l10n.Text("panelResize"))
		if horizontal {
			handle.Style(s.Cursor(s.CursorResizeColumn))
		} else {
			handle.Style(s.Cursor(s.CursorResizeRow))
		}
		seamHover, pressing := ui.NewSignal(false), ui.NewSignal(false)
		handle.OnHover(seamHover.Set)
		trackPointer(handle, func(dx, dy float32, held bool) {
			resize(dx, dy, held, size, expanded, drag, p)
			pressing.Set(held)
			if held {
				current.Jump(ui.Untrack(target))
			} else {
				root.SetChanged()
			}
		})
		line := tk.BorderSecondary
		if p.NoBorder {
			line = line.Alpha(0)
		}
		seam := ui.AnimateColorTo(func() s.Color {
			switch {
			case pressing.Get():
				return tk.Primary
			case seamHover.Get():
				return tk.Fill
			default:
				return line
			}
		}, seamFade)
		edge(ui.Box().Style(s.Position(s.Absolute)).IgnoreInput(true), p.Placement, 0, 1).Style(s.Background(seam.Get))

		if !p.NoToggle {
			panelToggle(tk, expanded, hovered, p.Placement, func() {
				expanded.Set(!expanded.Peek())
				root.SetChanged()
			})
		}
	})
	return root
}

// trackPointer reports movement in window coordinates so a moving handle can
// keep following the pointer.
func trackPointer(el ui.Element, change func(dx, dy float32, held bool)) {
	var last ui.Point
	var held bool
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			last, held = ev.Window, true
			change(0, 0, true)
		case ui.PointerMove:
			if held {
				change(ev.Window.X-last.X, ev.Window.Y-last.Y, true)
				last = ev.Window
			}
		case ui.PointerRelease, ui.PointerCancel:
			if held {
				held = false
				change(0, 0, false)
			}
		}
	})
}

func resize(dx, dy float32, held bool, size *ui.Signal[float32], expanded *ui.Signal[bool], d *panelDrag, p DraggablePanelProps) {
	if held && !d.pressing {
		d.pressing, d.start = true, size.Peek()
		d.raw = d.start
	}
	if held {
		switch p.Placement {
		case Right:
			d.raw -= dx
		case Left:
			d.raw += dx
		case Bottom:
			d.raw -= dy
		case Top:
			d.raw += dy
		}
		next := max(d.raw, p.MinSize)
		if p.MaxSize > 0 {
			next = min(next, p.MaxSize)
		}
		size.Set(next)
	}
	if !held && d.pressing {
		d.pressing = false
		if p.CollapseThreshold > 0 && d.raw <= p.CollapseThreshold {
			expanded.Set(false)
			size.Set(d.start)
		}
	}
}

func edge(e ui.Element, placement Placement, offset, thickness float32) ui.Element {
	switch placement {
	case Left:
		return e.Style(s.Top(0), s.Bottom(0), s.Right(offset), s.Width(thickness))
	case Top:
		return e.Style(s.Left(0), s.Right(0), s.Bottom(offset), s.Height(thickness))
	case Bottom:
		return e.Style(s.Left(0), s.Right(0), s.Top(offset), s.Height(thickness))
	}
	return e.Style(s.Top(0), s.Bottom(0), s.Left(offset), s.Width(thickness))
}

func panelToggle(tk *theme.Tokens, open, parentHover *ui.Signal[bool], placement Placement, toggle func()) {
	buttonHover := ui.NewSignal(false)
	collapseLabel, expandLabel := l10n.Text("panelCollapse"), l10n.Text("panelExpand")
	label := func() string {
		if open.Get() {
			return collapseLabel
		}
		return expandLabel
	}
	offset := func() s.Length {
		if open.Get() {
			return s.Offset(-8)
		}
		return s.Offset(-16)
	}
	b := ui.ButtonBase().Label(label).Style(s.Position(s.Absolute), s.Radius(8), s.Cursor(s.CursorPointer),
		s.Background(tk.BgContainer), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary),
		s.TextColor(tk.TextTertiary), s.Hover(s.TextColor(tk.TextSecondary))).
		OnHover(buttonHover.Set).OnClick(toggle)
	switch placement {
	case Left:
		b.Style(s.Right(offset), s.Top(s.Percent(50)), s.TranslatePercent(0, -50), s.Width(16), s.Height(40))
	case Top:
		b.Style(s.Bottom(offset), s.Left(s.Percent(50)), s.TranslatePercent(-50, 0), s.Width(40), s.Height(16))
	case Bottom:
		b.Style(s.Top(offset), s.Left(s.Percent(50)), s.TranslatePercent(-50, 0), s.Width(40), s.Height(16))
	default:
		b.Style(s.Left(offset), s.Top(s.Percent(50)), s.TranslatePercent(0, -50), s.Width(16), s.Height(40))
	}
	shown := ui.AnimateTo(func() float32 {
		if !open.Get() || parentHover.Get() || buttonHover.Get() || b.FocusVisible() {
			return 1
		}
		return 0
	}, seamFade)
	b.Style(ui.LiveOpacity(shown.Get)).Children(func() {
		ui.DynamicOn(open.Get, func(expanded bool) {
			ui.Icon(collapseIcon(placement, expanded)).Style(s.FontSize(12))
		})
	})
}

func collapseIcon(placement Placement, expanded bool) *ui.SVG {
	toward := map[Placement]func() *ui.SVG{
		Right: lucide.ChevronRight, Left: lucide.ChevronLeft, Top: lucide.ChevronUp, Bottom: lucide.ChevronDown,
	}
	away := map[Placement]func() *ui.SVG{
		Right: lucide.ChevronLeft, Left: lucide.ChevronRight, Top: lucide.ChevronDown, Bottom: lucide.ChevronUp,
	}
	if expanded {
		return toward[placement]()
	}
	return away[placement]()
}
