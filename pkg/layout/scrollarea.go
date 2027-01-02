package layout

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ScrollDirection int

const (
	Vertical ScrollDirection = iota
	Horizontal
	Both
)

type ScrollAreaProps struct {
	// Direction is the axis, or both, the content scrolls along.
	Direction ScrollDirection
	// Fade fades the content out over 40 DIPs toward each edge it can scroll toward, and not toward
	// an edge it is scrolled to.
	Fade bool
	// State, if set, keeps the scroll position in the app's state, to read it or scroll by setting
	// it; the area keeps its own otherwise.
	State *ui.ScrollState
}

const (
	fadeSize      = 40
	barInset      = 3
	barHit        = 12
	thumbRest     = 3
	thumbHover    = 6
	thumbMin      = 16
	scrollHold    = 500 * time.Millisecond
	barTransition = 150 * time.Millisecond
)

// ScrollArea scrolls content in a box with Lobe UI's scroll bars: thin thumbs inset from the edges
// that show at once while the content scrolls and for half a second after, fade in while the
// pointer is over the box, widen under the pointer, and scroll the content as they are dragged.
// Give the returned box its size.
func ScrollArea(p ScrollAreaProps, content func()) ui.Element {
	tk := theme.TokensOf()
	root := ui.Box()
	state := p.State
	if state == nil {
		state = ui.NewScrollState()
	}
	c := ui.Current()
	hovered := ui.NewSignal(false)
	scrolling := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	var cancelScroll func()
	ui.Watch(func() ui.Point { return ui.Point{X: state.X(), Y: state.Y()} }, func(at, previous ui.Point) {
		if at == previous {
			return
		}
		scrolling.Set(true)
		if cancelScroll != nil {
			cancelScroll()
		}
		cancelScroll = c.After(scrollHold, func() { scrolling.Set(false) })
	})
	ui.OnCleanup(func() {
		if cancelScroll != nil {
			cancelScroll()
		}
	})
	size := root.Size()

	root.Children(func() {
		var s ui.Element
		switch p.Direction {
		case Horizontal:
			s = ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX))
		case Both:
			s = ui.ScrollView().Style(style.Overflow(style.ScrollBoth))
		default:
			s = ui.ScrollView()
		}
		s.Style(style.Width(style.Fill), style.Height(style.Fill)).Scrollbars(false).TrackScroll(state).Children(content)
		if p.Fade {
			ui.Effect(func() { fadeEdges(s, p.Direction, size.Get(), state) })
		}
		visible := func() bool { return scrolling.Get() || hovered.Get() }
		if p.Direction != Horizontal {
			ui.Show(func() bool { return state.MaxY() > 0 }, func() {
				scrollBar(tk, state, size, visible, scrolling.Get, true)
			})
		}
		if p.Direction != Vertical {
			ui.Show(func() bool { return state.MaxX() > 0 }, func() {
				scrollBar(tk, state, size, visible, scrolling.Get, false)
			})
		}
	})
	return root
}

func scrollBar(tk *theme.Tokens, state *ui.ScrollState, size ui.Reader[ui.Size], visible, scrolling func() bool, vertical bool) {
	strip := ui.Box().Key(vertical).Style(style.Position(style.Absolute))
	if vertical {
		strip.Style(style.Top(0), style.Bottom(0), style.Right(0), style.Width(barHit))
	} else {
		strip.Style(style.Left(0), style.Right(0), style.Bottom(0), style.Height(barHit))
	}
	hover := ui.NewSignal(false)
	drag := ui.NewSignal(false)
	strip.OnHover(hover.Set)
	measure := func() (track, length, offset, limit float32) {
		view, limit, at := size.Get().Height, state.MaxY(), state.Y()
		if !vertical {
			view, limit, at = size.Get().Width, state.MaxX(), state.X()
		}
		track = max(view-2*barInset, 0)
		length = min(track, max(thumbMin, track*view/max(view+limit, 1)))
		offset = barInset
		if limit > 0 {
			offset += (track - length) * at / limit
		}
		return
	}
	strip.Children(func() {
		var last ui.Point
		fade := ui.Animation{Duration: barTransition, Ease: motion.EaseOut}
		width := ui.AnimateTo(func() float32 {
			if hover.Get() || drag.Get() {
				return thumbHover
			}
			return thumbRest
		}, fade)
		shown := ui.AnimateTo(func() float32 {
			if visible() || hover.Get() || drag.Get() {
				return 1
			}
			return 0
		}, fade)
		thumb := ui.ButtonBase().Style(style.Position(style.Absolute), style.Background(tk.TextQuaternary),
			ui.LiveOpacity(func() float32 {
				if scrolling() || drag.Get() {
					return 1
				}
				return shown.Get()
			}), style.Dynamic(func() style.Attr {
				_, length, offset, _ := measure()
				w := width.Get()
				if vertical {
					return style.Of(style.Right(barInset), style.Top(offset), style.Width(w), style.Height(length), style.Radius(w/2))
				}
				return style.Of(style.Bottom(barInset), style.Left(offset), style.Height(w), style.Width(length), style.Radius(w/2))
			})).Label(l10n.Text("scrollThumb"))
		thumb.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				last = ev.Window
				drag.Set(true)
			case ui.PointerMove:
				if !drag.Peek() {
					return
				}
				track, length, _, limit := measure()
				if track > length {
					x, y := state.X(), state.Y()
					if vertical {
						y = clamp(y+(ev.Window.Y-last.Y)*limit/(track-length), 0, limit)
					} else {
						x = clamp(x+(ev.Window.X-last.X)*limit/(track-length), 0, limit)
					}
					state.ScrollTo(x, y)
				}
				last = ev.Window
			case ui.PointerRelease, ui.PointerCancel:
				drag.Set(false)
			}
		})
	})
}

func fadeEdges(el ui.Element, d ScrollDirection, size ui.Size, state *ui.ScrollState) {
	vertical := fade(180, size.Height, state.Y(), state.MaxY()-state.Y())
	horizontal := fade(90, size.Width, state.X(), state.MaxX()-state.X())
	switch d {
	case Horizontal:
		el.Mask(ui.Mask{Image: horizontal})
	case Both:
		el.Mask(ui.Mask{Image: vertical, Composite: ui.MaskIntersect}, ui.Mask{Image: horizontal})
	default:
		el.Mask(ui.Mask{Image: vertical})
	}
}

func fade(angle, length, before, after float32) ui.LinearGradient {
	black := style.RGB(0, 0, 0)
	if length <= 0 {
		return ui.LinearGradient{From: black, To: black}
	}
	start := min(fadeSize, max(before, 0)) / length
	end := 1 - min(fadeSize, max(after, 0))/length
	return ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
		{Color: style.Transparent, At: 0}, {Color: black, At: start}, {Color: black, At: end}, {Color: style.Transparent, At: 1},
	}}
}

func clamp(v, lo, hi float32) float32 { return min(max(v, lo), hi) }
