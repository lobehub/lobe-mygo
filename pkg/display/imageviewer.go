package display

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

const (
	viewerMargin     = 24
	viewerMaxScale   = 8
	wheelSensitivity = 0.002
	zoomStep         = 1.5
	doubleClickHold  = 250 * time.Millisecond
)

var (
	viewerFade = ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}
	viewerPose = ui.Animation{Spring: ui.SpringOptions{Stiffness: 300, Damping: 30, Mass: 1}}
)

type viewerItem struct {
	src        ui.ImageSource
	onDownload func(ui.ImageSource)
	thumbnail  ui.Element
}

type imageViewState struct {
	open        bool
	index       int
	scale, x, y float32
	quarter     int
}

type imageViewer struct {
	state   *ui.Signal[imageViewState]
	flight  *ui.Animated
	copying *ui.Signal[bool]
}

func newImageViewer() *imageViewer {
	v := &imageViewer{state: ui.NewSignal(imageViewState{scale: 1}), copying: ui.NewSignal(false)}
	v.flight = ui.AnimateTo(v.target, viewerPose)
	return v
}

func (v *imageViewer) target() float32 {
	if v.state.Get().open {
		return 1
	}
	return 0
}

func (v *imageViewer) shown() bool {
	return v.state.Get().open || v.flight.Get() > 0.001
}

func (v *imageViewer) openAt(index int) {
	v.state.Set(imageViewState{open: true, index: index, scale: 1})
}

func (v *imageViewer) close() {
	st := v.state.Peek()
	st.open = false
	v.state.Set(st)
}

func (v *imageViewer) showIndex(index int) {
	v.state.Set(imageViewState{open: true, index: index, scale: 1})
}

func (st imageViewState) natural(src ui.ImageSource) (w, h float32) {
	w, h = ui.ImageSize(src)
	if st.quarter%2 != 0 {
		w, h = h, w
	}
	return w, h
}

func (st imageViewState) fit(src ui.ImageSource, viewport ui.Size) ui.Rect {
	nw, nh := st.natural(src)
	vw, vh := viewport.Width, viewport.Height
	if nw <= 0 || nh <= 0 || vw <= 0 || vh <= 0 {
		return ui.Rect{}
	}
	factor := max(min((vw-2*viewerMargin)/nw, (vh-2*viewerMargin)/nh, 1), 0)
	w, h := nw*factor, nh*factor
	return ui.Rect{X: (vw - w) / 2, Y: (vh - h) / 2, W: w, H: h}
}

func (st *imageViewState) zoomTo(fit ui.Rect, viewport ui.Size, scale, ax, ay float32) {
	scale = min(max(scale, 1), viewerMaxScale)
	cx, cy := fit.X+fit.W/2, fit.Y+fit.H/2
	ratio := scale / st.scale
	st.x = ax - cx - ratio*(ax-cx-st.x)
	st.y = ay - cy - ratio*(ay-cy-st.y)
	st.scale = scale
	st.clampPan(fit, viewport)
}

func (st *imageViewState) clampPan(fit ui.Rect, viewport ui.Size) {
	axis := func(at, center, size, view float32) float32 {
		scaled := size * st.scale
		if scaled <= view {
			return 0
		}
		return min(max(at, view-center-scaled/2), scaled/2-center)
	}
	st.x = axis(st.x, fit.X+fit.W/2, fit.W, viewport.Width)
	st.y = axis(st.y, fit.Y+fit.H/2, fit.H, viewport.Height)
}

func (st *imageViewState) reset() { st.scale, st.x, st.y = 1, 0, 0 }

func (st imageViewState) onScreen(fit ui.Rect, viewport ui.Size) ui.Rect {
	w, h := fit.W*st.scale, fit.H*st.scale
	return ui.Rect{X: viewport.Width/2 + st.x - w/2, Y: viewport.Height/2 + st.y - h/2, W: w, H: h}
}

func (v *imageViewer) change(fn func(*imageViewState)) {
	st := v.state.Peek()
	fn(&st)
	v.state.Set(st)
}

func (v *imageViewer) build(tk *theme.Tokens, items []viewerItem) {
	if len(items) == 0 {
		return
	}
	c := ui.Current()
	viewport := c.Size()
	fade := ui.AnimateTo(v.target, viewerFade)
	ui.Show(v.shown, func() {
		ui.Overlay(func() {
			layer := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(func() s.Color { return tk.BgLayout.Alpha(0.9 * fade.Get()) }), s.Cursor(s.CursorDefault))
			var drag ui.Point
			var moved bool
			var cancelClick func()
			ui.OnCleanup(func() {
				if cancelClick != nil {
					cancelClick()
				}
			})
			zoom := func(factor, x, y float32) {
				if !v.state.Peek().open {
					return
				}
				v.change(func(st *imageViewState) {
					size := viewport.Get()
					st.zoomTo(st.fit(items[st.index].src, size), size, st.scale*factor, x, y)
				})
			}
			layer.OnScroll(func(ev ui.ScrollEvent) bool {
				zoom(float32(math.Exp(float64(-ev.DY*wheelSensitivity))), ev.X, ev.Y)
				return true
			}).OnPinch(func(ev ui.Pinch) { zoom(ev.Scale, ev.X, ev.Y) })
			layer.OnPointer(func(ev ui.PointerEvent) {
				if ev.Button != 0 || !v.state.Peek().open {
					return
				}
				pos := ui.Point{X: ev.X, Y: ev.Y}
				st, size := v.state.Peek(), viewport.Get()
				item := items[st.index]
				fit := st.fit(item.src, size)
				switch ev.Kind {
				case ui.PointerPress:
					drag, moved = pos, false
				case ui.PointerMove:
					dx, dy := pos.X-drag.X, pos.Y-drag.Y
					if dx == 0 && dy == 0 {
						return
					}
					drag, moved = pos, true
					st.x, st.y = st.x+dx, st.y+dy
					st.clampPan(fit, size)
					v.state.Set(st)
				case ui.PointerRelease:
					if moved {
						return
					}
					if !st.onScreen(fit, size).Contains(pos) {
						v.close()
						return
					}
					if cancelClick != nil {
						cancelClick()
						cancelClick = nil
						if st.scale > 1.01 {
							st.reset()
						} else {
							nw, _ := st.natural(item.src)
							st.zoomTo(fit, size, max(2, nw/max(fit.W, 1)), pos.X, pos.Y)
						}
						v.state.Set(st)
					} else {
						cancelClick = c.After(doubleClickHold, func() {
							cancelClick = nil
							if v.state.Peek().scale <= 1.01 {
								v.close()
							}
						})
					}
				}
			})

			layer.Children(func() {
				ui.Image(func() ui.ImageSource { return items[v.state.Get().index].src }).Fit(ui.Cover).
					Label(l10n.Text("imagePreview")).IgnoreInput(true).
					Style(s.Position(s.Absolute), ui.Animate(&ui.Transition{Animation: viewerPose, Pose: true}),
						s.Dynamic(func() s.Attr {
							st, size := v.state.Get(), viewport.Get()
							fit := st.fit(items[st.index].src, size)
							r := st.onScreen(fit, size)
							if st.quarter%2 != 0 {
								r.X, r.Y = r.X+(r.W-r.H)/2, r.Y+(r.H-r.W)/2
								r.W, r.H = r.H, r.W
							}
							if k := v.flight.Get(); k < 1 {
								from := items[st.index].thumbnail.Bounds()
								if from.W > 0 && from.H > 0 {
									r = ui.Rect{X: lerp(from.X, r.X, k), Y: lerp(from.Y, r.Y, k),
										W: lerp(from.W, r.W, k), H: lerp(from.H, r.H, k)}
								}
							}
							angle := float32(st.quarter * 90)
							if !st.open {
								angle = float32(math.Round(float64(st.quarter)/4) * 360)
							}
							return s.Of(s.Left(r.X), s.Top(r.Y), s.Width(r.W), s.Height(r.H), s.Rotate(angle))
						}))
				ui.Show(func() bool { return v.state.Get().open }, func() {
					v.keys(len(items))
					v.chrome(tk, items, viewport)
				})
			})
		})
	})
}

func (v *imageViewer) keys(count int) {
	ui.Shortcut(0, ui.KeyEscape, func() {
		if v.state.Peek().scale > 1.01 {
			v.change((*imageViewState).reset)
		} else {
			v.close()
		}
	})
	ui.Shortcut(0, ui.KeyLeft, func() {
		if i := v.state.Peek().index; i > 0 {
			v.showIndex(i - 1)
		}
	})
	ui.Shortcut(0, ui.KeyRight, func() {
		if i := v.state.Peek().index; i+1 < count {
			v.showIndex(i + 1)
		}
	})
}
