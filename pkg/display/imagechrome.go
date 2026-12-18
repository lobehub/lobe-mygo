package display

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/internal/surface"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func viewerPill(tk *theme.Tokens) ui.Element {
	return ui.Row().Style(s.Padding(4), s.Radius(999), s.Background(tk.BgLayout.Alpha(0.6)), s.Align(s.Center))
}

func (v *imageViewer) chrome(tk *theme.Tokens, items []viewerItem, viewport ui.Reader[ui.Size]) {
	c := ui.Current()
	icon := func(svg *ui.SVG, title string, fn func()) ui.Element {
		return ui.ButtonBase().Key(title).Label(title).Style(
			s.Width(36), s.Height(36), s.Radius(999), s.Justify(s.Center), s.Align(s.Center),
			s.Cursor(s.CursorPointer), s.TextColor(tk.TextSecondary), ui.Animate(listTransition),
			s.Hover(s.Background(tk.FillTertiary), s.TextColor(tk.Text)),
		).OnClick(fn).Children(func() { ui.Icon(svg).Style(s.FontSize(20)) })
	}
	naturalScale := func(st imageViewState, size ui.Size) float32 {
		item := items[st.index]
		nw, _ := st.natural(item.src)
		if fit := st.fit(item.src, size); fit.W > 0 {
			return nw / fit.W
		}
		return 1
	}
	zoom := func(factor float32) {
		v.change(func(st *imageViewState) {
			size := viewport.Get()
			st.zoomTo(st.fit(items[st.index].src, size), size, st.scale*factor, size.Width/2, size.Height/2)
		})
	}
	rotate := func(step int) {
		v.change(func(st *imageViewState) {
			st.quarter += step
			st.reset()
		})
	}

	viewerPill(tk).Style(s.Position(s.Absolute), s.Top(16), s.Right(16)).Children(func() {
		icon(lucide.X(), l10n.Text("close"), v.close)
	})
	if n := len(items); n > 1 {
		ui.Row().Style(s.Position(s.Absolute), s.Top(16), s.Left(0), s.Right(0), s.Justify(s.Center)).IgnoreInput(true).Children(func() {
			viewerPill(tk).Style(s.Padding(4, 12)).Children(func() {
				ui.Textf("%d / %d", ui.NewMemo(func() int { return v.state.Get().index + 1 }), n).
					Style(s.FontSize(12), s.TextColor(tk.TextSecondary), s.FontFeatures("tnum"))
			})
		})
		ui.Column().Style(s.Position(s.Absolute), s.Left(16), s.Top(0), s.Bottom(0), s.Justify(s.Center)).Children(func() {
			ui.Show(func() bool { return v.state.Get().index > 0 }, func() {
				viewerPill(tk).Children(func() {
					icon(lucide.ChevronLeft(), l10n.Text("imagePrevious"), func() { v.showIndex(v.state.Peek().index - 1) })
				})
			})
		})
		ui.Column().Style(s.Position(s.Absolute), s.Right(16), s.Top(0), s.Bottom(0), s.Justify(s.Center)).Children(func() {
			ui.Show(func() bool { return v.state.Get().index+1 < n }, func() {
				viewerPill(tk).Children(func() {
					icon(lucide.ChevronRight(), l10n.Text("imageNext"), func() { v.showIndex(v.state.Peek().index + 1) })
				})
			})
		})
	}
	ui.Row().Style(s.Position(s.Absolute), s.Bottom(16), s.Left(0), s.Right(0), s.Justify(s.Center)).Children(func() {
		pill := viewerPill(tk).Style(s.Padding(4, 6))
		(surface.Glass{Tint: tk.BgLayout}).Apply(pill).Children(func() {
			icon(lucide.RotateCcw(), l10n.Text("imageRotateLeft"), func() { rotate(-1) })
			icon(lucide.RotateCw(), l10n.Text("imageRotateRight"), func() { rotate(1) })
			icon(lucide.ZoomOut(), l10n.Text("imageZoomOut"), func() { zoom(1 / zoomStep) })
			ui.Row().Style(s.Width(56), s.Height(36), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				percent := ui.NewMemo(func() int {
					st, size := v.state.Get(), viewport.Get()
					return int(math.Round(float64(st.scale / naturalScale(st, size) * 100)))
				})
				ui.Textf("%d%%", percent).Style(s.FontSize(12), s.TextColor(tk.TextTertiary), s.FontFeatures("tnum"))
			})
			icon(lucide.ZoomIn(), l10n.Text("imageZoomIn"), func() { zoom(zoomStep) })
			ui.Show(func() bool { return naturalScale(v.state.Get(), viewport.Get()) > 1.001 }, func() {
				ui.Show(func() bool {
					st := v.state.Get()
					return math.Abs(float64(st.scale-naturalScale(st, viewport.Get()))) > 0.01
				}, func() {
					icon(lucide.Expand(), l10n.Text("imageActualSize"), func() {
						st := v.state.Peek()
						zoom(naturalScale(st, viewport.Get()) / st.scale)
					})
				}, func() {
					icon(lucide.Shrink(), l10n.Text("imageFitToScreen"), func() { v.change((*imageViewState).reset) })
				})
			})
			if imageClipboardAvailable() {
				ui.Show(func() bool { return copyableImage(items[v.state.Get().index].src) }, func() {
					icon(lucide.Copy(), l10n.Text("imageCopy"), func() {
						v.copying.Set(true)
						writeImageClipboard(c, items[v.state.Peek().index].src, tk.Dark, func() { v.copying.Set(false) })
					}).Disabled(v.copying.Get)
				})
			}
			ui.Show(func() bool { return items[v.state.Get().index].onDownload != nil }, func() {
				icon(lucide.Download(), l10n.Text("download"), func() {
					item := items[v.state.Peek().index]
					item.onDownload(item.src)
				})
			})
		})
	})
}
