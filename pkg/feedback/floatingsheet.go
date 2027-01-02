package feedback

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type FloatingSheetProps struct {
	// Title shows in the header, beside HeaderActions.
	Title string
	// HeaderActions builds buttons at the end of the header; a drag starting on them does not
	// resize the sheet.
	HeaderActions func()
	// SnapPoints are the heights a drag settles at: up to 1 a fraction of the container's height,
	// above it DIPs. The sheet rests at the lowest; a quick flick goes to the next one.
	SnapPoints []float32
	// ActiveSnapPoint is the snap point the sheet rests at, one of SnapPoints, as
	// OnSnapPointChange reported it.
	ActiveSnapPoint float32
	// ActiveSnapPointFunc follows a changing snap point and takes precedence over ActiveSnapPoint.
	ActiveSnapPointFunc func() float32
	// OnSnapPointChange gets the snap point a drag settled at.
	OnSnapPointChange func(snapPoint float32)
	// MinHeight is the least height a drag leaves: 200 DIPs when zero, a fraction of the
	// container's height up to 1.
	MinHeight float32
	// MaxHeight is the most: 0.8 of the container's height when zero.
	MaxHeight float32
	// RestingHeight is the height it opens at, between the two: MinHeight when zero.
	RestingHeight float32
	// CloseThreshold closes the sheet when a drag leaves it under this fraction of MinHeight, or of
	// the lowest snap point: 0.25 when zero.
	CloseThreshold float32
	// NoDismiss keeps a drag from closing it.
	NoDismiss bool
	// Inline puts the sheet in its container's flow under the content, which keeps the room it
	// rests at; dragged taller, it covers the content. Otherwise it floats over the content.
	Inline bool
	// Embedded draws a border instead of a shadow, for a sheet inside a panel.
	Embedded bool
	// Width is the sheet's width: the container's when zero.
	Width float32
}

const (
	sheetVelocity  = 0.4
	sheetFlickPart = 0.4
)

var sheetMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}

type sheetSizes struct {
	minH, maxH, resting, base float32
	snaps                     []float32
	resolve                   func(v float32) float32
}

func sheetSizesOf(p FloatingSheetProps, container, active float32) sheetSizes {
	resolve := func(v float32) float32 {
		if v > 0 && v <= 1 {
			return v * container
		}
		return v
	}
	s := sheetSizes{resolve: resolve, minH: resolve(orDefault(p.MinHeight, 200)), maxH: resolve(orDefault(p.MaxHeight, 0.8))}
	s.base = s.minH
	if p.RestingHeight > 0 {
		s.base = clampFloat(resolve(p.RestingHeight), s.minH, s.maxH)
	}
	for _, sp := range p.SnapPoints {
		h := clampFloat(resolve(sp), s.minH, s.maxH)
		if !slices.Contains(s.snaps, h) {
			s.snaps = append(s.snaps, h)
		}
	}
	slices.Sort(s.snaps)
	switch {
	case container <= 0:
	case len(s.snaps) > 0 && active > 0:
		s.resting = clampFloat(resolve(active), s.minH, s.maxH)
	case len(s.snaps) > 0:
		s.resting = s.snaps[0]
	default:
		s.resting = s.base
	}
	return s
}

func (s sheetSizes) closest(h float32) int {
	best := 0
	for i, v := range s.snaps {
		if abs32(v-h) < abs32(s.snaps[best]-h) {
			best = i
		}
	}
	return best
}

func (s sheetSizes) drag(h float32) float32 {
	if len(s.snaps) == 0 {
		return clampFloat(h, 0, s.maxH)
	}
	hi, lo := s.snaps[len(s.snaps)-1], s.snaps[0]
	switch {
	case h > hi:
		return hi + dampen(h-hi)
	case h < lo:
		return max(0, lo-dampen(lo-h))
	}
	return h
}

func dampen(v float32) float32 {
	return float32(8 * math.Log1p(float64(v)/8))
}

func abs32(v float32) float32 { return float32(math.Abs(float64(v))) }

// release returns the height a drag that ended at h settles at, or -1 to close the sheet.
func (s sheetSizes) release(start, dist, velocity float32, p FloatingSheetProps) float32 {
	threshold := orDefault(p.CloseThreshold, 0.25)
	h := start + dist
	if len(s.snaps) == 0 {
		if !p.NoDismiss && h < s.minH*threshold {
			return -1
		}
		return clampFloat(h, s.minH, s.maxH)
	}
	at := s.closest(start)
	last := len(s.snaps) - 1
	if velocity > sheetVelocity && abs32(dist) < s.snaps[at]*sheetFlickPart {
		switch {
		case dist > 0:
			return s.snaps[min(at+1, last)]
		case at > 0:
			return s.snaps[at-1]
		case !p.NoDismiss:
			return -1
		}
		return s.snaps[0]
	}
	if !p.NoDismiss && at == 0 && dist <= 0 && h < s.snaps[0]*threshold {
		return -1
	}
	return s.snaps[s.closest(h)]
}

// FloatingSheet is a bottom sheet inside its container. Its header drags it
// taller or shorter, to its SnapPoints when given, and down to close.
func FloatingSheet(open *ui.Signal[bool], p FloatingSheetProps, content func()) ui.Element {
	tk := theme.TokensOf()
	probe := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Bottom(0), style.Width(0)).IgnoreInput(true)
	container := probe.Size()
	active := p.ActiveSnapPointFunc
	if active == nil {
		active = func() float32 { return p.ActiveSnapPoint }
	}
	sizes := func() sheetSizes { return sheetSizesOf(p, container.Get().Height, active()) }
	height := ui.NewSignal(float32(-1))
	heightOf := func() float32 {
		if h := height.Get(); h >= 0 {
			return h
		}
		return sizes().resting
	}
	ui.Watch(open.Get, func(shown, _ bool) {
		if !shown {
			height.Set(-1)
		}
	})
	if p.ActiveSnapPointFunc != nil {
		ui.Watch(active, func(_, _ float32) { height.Set(-1) })
	}
	held := ui.NewSignal(false)
	shown := ui.NewAnimated(0, sheetMotion)
	type sheetTarget struct {
		height, container float32
		held              bool
	}
	ui.Watch(func() sheetTarget {
		target := sheetTarget{container: container.Get().Height, held: held.Get()}
		if open.Get() {
			target.height = heightOf()
		}
		return target
	}, func(target, previous sheetTarget) {
		if target.held || previous.container == 0 && target.container > 0 {
			shown.Jump(target.height)
		} else {
			shown.Set(target.height)
		}
	})
	root := ui.Column().Hidden(func() bool { return !open.Get() && shown.Get() <= 0 }).Style(style.Overflow(style.Clip),
		style.Background(tk.BgContainer), style.TextColor(tk.Text), style.FontSize(tk.FontSize),
		style.Height(func() style.Length { return style.Px(shown.Get()) }))
	if p.Inline {
		root.Style(style.NoShrink(true), style.Radius(12), style.ZIndex(1), style.Margin(func() style.Edges {
			return style.Pad(-max(0, shown.Get()-sizes().base), 0, 0, 0)
		}))
	} else {
		root.Style(style.Position(style.Absolute), style.Left(0), style.Bottom(0), style.ZIndex(10), style.Radius(12, 12, 0, 0))
		if p.Width <= 0 {
			root.Style(style.Right(0))
		}
	}
	if p.Width > 0 {
		root.Style(style.Width(p.Width))
	} else {
		root.Style(style.AlignSelf(style.Stretch))
	}
	if p.Embedded {
		root.Style(style.BorderWidth(1), style.BorderColor(tk.BorderSecondary))
	} else {
		tk.Elevate(root, theme.BoxShadowSecondary)
	}
	return root.Children(func() {
		sheetHeader(tk, sizes, open, height, held, heightOf, p)
		ui.ScrollView().Style(style.Grow(1), style.Basis(0)).Children(content)
	})
}

func sheetHeader(tk *theme.Tokens, sizes func() sheetSizes, open *ui.Signal[bool], height *ui.Signal[float32], held *ui.Signal[bool], heightOf func() float32, p FloatingSheetProps) {
	c := ui.Current()
	header := ui.Column().Style(style.NoShrink(true), style.Padding(8, 16, 4, 16), style.Align(style.Center),
		style.Cursor(style.CursorGrab), style.Pressed(style.Cursor(style.CursorGrabbing)))
	var actions ui.Element
	header.Children(func() {
		ui.Box().Style(style.Width(32), style.Height(4), style.Radius(2), style.Margin(0, 0, 8, 0), style.Background(tk.BorderSecondary))
		ui.Row().Style(style.AlignSelf(style.Stretch), style.MinHeight(24), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text(p.Title).Style(style.Grow(1), style.Basis(0), style.SingleLine(true))
			if p.HeaderActions != nil {
				actions = ui.Row().Style(style.NoShrink(true), style.Gap(4), style.Align(style.Center)).Children(p.HeaderActions)
			}
		})
	})
	var startY, startHeight float32
	var startTime time.Time
	header.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if !open.Peek() || ev.Button != 0 || (actions.Valid() && actions.Bounds().Contains(ev.Window)) {
				return
			}
			startHeight = heightOf()
			startY, startTime = ev.Window.Y, c.Now()
			held.Set(true)
		case ui.PointerMove:
			if held.Peek() {
				height.Set(sizes().drag(startHeight + startY - ev.Window.Y))
			}
		case ui.PointerRelease:
			if !held.Peek() {
				return
			}
			held.Set(false)
			dist := startY - ev.Window.Y
			elapsed := float32(c.Now().Sub(startTime).Milliseconds())
			velocity := float32(0)
			if elapsed > 0 {
				velocity = abs32(dist) / elapsed
			}
			sz := sizes()
			h := sz.release(startHeight, dist, velocity, p)
			if h < 0 {
				open.Set(false)
				return
			}
			height.Set(h)
			if p.OnSnapPointChange != nil {
				for _, sp := range p.SnapPoints {
					if clampFloat(sz.resolve(sp), sz.minH, sz.maxH) == h {
						p.OnSnapPointChange(sp)
						break
					}
				}
			}
		case ui.PointerCancel:
			if held.Peek() {
				held.Set(false)
				height.Set(startHeight)
			}
		}
	})
}
