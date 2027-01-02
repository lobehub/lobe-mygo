package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ImageVariant int

const (
	ImageFilled ImageVariant = iota
	ImageOutlined
	ImageBorderless
)

type ImageProps struct {
	// Width and Height size the box; Size sets both. The image shows at its own size, at most its
	// parent's width, when none is set.
	Width, Height, Size float32
	// Contain fits the whole image inside the box instead of cropping it to cover the box.
	Contain bool
	// Variant picks the frame: Filled tints the box behind the image and borders it, Outlined
	// borders it on the container color, Borderless has neither.
	Variant ImageVariant
	// Loading shows a skeleton in the box, as while the image downloads.
	Loading bool
	// Failed shows a placeholder picture in the box, as when the image could not be loaded.
	Failed bool
	// NoPreview keeps a click from opening the image in the preview viewer.
	NoPreview bool
	// Alt names the image for assistive technology.
	Alt string
	// Actions builds buttons at the top right of the image, shown while the pointer is on it
	// unless AlwaysShowActions.
	Actions           func()
	AlwaysShowActions bool
	// OnDownload, if set, adds a Download button to the viewer's toolbar that calls it with the
	// image shown. Saving is the app's: the original file is its own, and a native app can ask
	// where with mygo's Dialog.Save, which a browser does not have.
	OnDownload func(src ui.ImageSource)
	// Gallery, from ImageGroup, opens the image in a viewer shared with the group's other images,
	// which steps between them.
	Gallery *ImageGallery
}

// ImageGallery is the state ImageGroup shares between its images.
type ImageGallery struct {
	items  []viewerItem
	viewer *imageViewer
}

// ImageGroup builds content, whose Images given the gallery open in one viewer that steps between
// them with its arrows, Left and Right, counting where it is. It returns the box content is built
// in, for the caller to lay out.
func ImageGroup(content func(g *ImageGallery)) ui.Element {
	tk := theme.TokensOf()
	root := ui.Box()
	g := &ImageGallery{viewer: newImageViewer()}
	root.Children(func() {
		content(g)
		g.viewer.build(tk, g.items)
	})
	return root
}

var (
	fallbackLight = [2]s.Color{s.RGB(0xEC, 0xEC, 0xEC), s.RGB(0xD7, 0xD7, 0xD7)}
	fallbackDark  = [2]s.Color{s.RGB(0x3B, 0x3B, 0x3B), s.RGB(0x62, 0x62, 0x62)}
)

// Image shows src in a rounded frame and, clicked, opens it in a viewer over the window that
// zooms with the wheel, a pinch, a double click or its toolbar and pans when dragged. The viewer
// can copy bitmaps and SVGs as PNG when the platform offers an image clipboard. Give src nil
// with Loading or Failed while there is no picture to show.
func Image(src ui.ImageSource, p ImageProps) ui.Element {
	tk := theme.TokensOf()
	w, h := p.Width, p.Height
	if w == 0 {
		w = p.Size
	}
	if h == 0 {
		h = p.Size
	}
	if p.Loading {
		return Skeleton(SkeletonProps{Width: w, Height: h})
	}
	previewable := !p.NoPreview && src != nil && !p.Failed
	var root ui.Element
	if previewable {
		root = ui.ButtonBase().Style(s.Direction(s.Vertical), s.Cursor(s.CursorZoomIn))
	} else {
		root = ui.Box()
	}
	root.Style(s.Radius(tk.BorderRadius), s.Overflow(s.Clip), s.NoShrink(true)).Unselectable()
	if p.Alt != "" {
		root.Label(p.Alt)
	}
	if w > 0 {
		root.Style(s.Width(w))
	}
	if h > 0 {
		root.Style(s.Height(h))
	}
	if w == 0 && h == 0 {
		root.Style(s.MaxWidth(s.Percent(100)))
	}
	switch p.Variant {
	case ImageOutlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary)).Style(s.Background(tk.BgContainer))
	case ImageBorderless:
	default:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary)).Style(s.Background(tk.FillTertiary))
	}

	var v *imageViewer
	index := 0
	item := viewerItem{src: src, onDownload: p.OnDownload, thumbnail: root}
	if previewable {
		if p.Gallery == nil {
			v = newImageViewer()
		} else {
			v, index = p.Gallery.viewer, len(p.Gallery.items)
			p.Gallery.items = append(p.Gallery.items, item)
		}
		root.OnClick(func() { v.openAt(index) })
	}
	root.Children(func() {
		switch {
		case p.Failed || src == nil:
			imageFallback(tk, w, h)
		default:
			img := ui.Image(func() ui.ImageSource { return src }).Fit(ui.Cover)
			if p.Contain {
				img.Fit(ui.Contain)
			}
			if w > 0 || h > 0 {
				img.Style(s.Width(s.Fill), s.Height(s.Fill))
			} else {
				img.Style(s.MaxWidth(s.Percent(100)))
			}
			if previewable {
				img.Style(ui.LiveOpacity(func() float32 {
					if v.state.Get().index == index && v.shown() {
						return 0
					}
					return 1
				}))
			}
		}
		if p.Actions != nil {
			hovered := ui.NewSignal(false)
			root.OnHover(hovered.Set)
			ui.Show(func() bool { return p.AlwaysShowActions || hovered.Get() || root.FocusWithin() }, func() {
				ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.ZIndex(1)).Children(p.Actions)
			})
		}
		if previewable && p.Gallery == nil {
			v.build(tk, []viewerItem{item})
		}
	})
	return root
}

func imageFallback(tk *theme.Tokens, w, h float32) {
	colors := fallbackLight
	if tk.Dark {
		colors = fallbackDark
	}
	box := ui.Row().Style(s.Background(colors[0]), s.TextColor(colors[1]), s.Justify(s.Center), s.Align(s.Center))
	if w > 0 || h > 0 {
		box.Style(s.Width(s.Fill), s.Height(s.Fill))
	} else {
		box.Style(s.Width(128), s.Height(128))
	}
	side := min(w, h)
	if side <= 0 {
		side = max(w, h, 128)
	}
	box.Children(func() { ui.Icon(lucide.Image()).Style(s.FontSize(max(16, side*0.28))) })
}
