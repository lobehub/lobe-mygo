package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// Placement is the edge of the window a Drawer slides in from.
type Placement int

const (
	Right Placement = iota
	Left
	Top
	Bottom
)

type DrawerProps struct {
	// Placement is the edge the drawer slides in from.
	Placement Placement
	// Title shows in the header.
	Title string
	// Size is the drawer's width, or height at Top and Bottom: 378 DIPs when zero.
	Size float32
	// NoCloseButton hides the header's close button; Escape and the backdrop still close it.
	NoCloseButton bool
	// Footer, if set, builds a row of actions along the bottom, aligned to the end.
	Footer func()
}

// Drawer slides a panel in from an edge of the window over a dimmed backdrop while open is true.
// The close button, Escape and a click on the backdrop close it.
func Drawer(open *ui.Signal[bool], p DrawerProps, content func()) {
	tk := theme.TokensOf()
	size := p.Size
	if size == 0 {
		size = 378
	}
	present(open, tk.BgMask, func(_, panel ui.Element) {
		panel.Style(s.Position(s.Absolute), s.Background(tk.BgContainer), s.TextColor(tk.Text),
			s.FontSize(tk.FontSize), motion.Drawer(p.Placement.side()))
		switch p.Placement {
		case Left:
			panel.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Width(size))
		case Top:
			panel.Style(s.Top(0), s.Left(0), s.Right(0), s.Height(size))
		case Bottom:
			panel.Style(s.Bottom(0), s.Left(0), s.Right(0), s.Height(size))
		default:
			panel.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Width(size))
		}
		drawerShadow(panel, p.Placement)
		panel.Children(func() {
			drawerEdge(tk, p.Placement)
			if p.Title != "" || !p.NoCloseButton {
				ui.Row().Style(s.MinHeight(56), s.Padding(12, 16), s.Gap(8)).Children(func() {
					ui.Text(p.Title).Style(s.FontSize(17), s.FontWeight(600), s.Grow(1))
					if !p.NoCloseButton {
						dialogClose(tk, 18).Style(s.Margin(-4, -8, -4, 0)).OnClick(func() { open.Set(false) })
					}
				})
				ui.Box().Style(s.Height(1), s.AlignSelf(s.Stretch), s.Background(tk.Split))
			}
			ui.ScrollView().Style(s.Grow(1), s.Shrink(1)).Children(func() {
				ui.Column().Style(s.Padding(12, 16)).Children(content)
			})
			if p.Footer != nil {
				ui.Box().Style(s.Height(1), s.AlignSelf(s.Stretch), s.Background(tk.Split))
				ui.Row().Style(s.Gap(8), s.Padding(12, 16), s.Justify(s.End)).Children(p.Footer)
			}
		})
	})
}

func (p Placement) side() motion.Side {
	switch p {
	case Left:
		return motion.Left
	case Top:
		return motion.Top
	case Bottom:
		return motion.Bottom
	}
	return motion.Right
}

func drawerEdge(tk *theme.Tokens, p Placement) {
	line := ui.Box().Style(s.Position(s.Absolute), s.Background(tk.Border))
	switch p {
	case Left:
		line.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Width(1))
	case Top:
		line.Style(s.Bottom(0), s.Left(0), s.Right(0), s.Height(1))
	case Bottom:
		line.Style(s.Top(0), s.Left(0), s.Right(0), s.Height(1))
	default:
		line.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Width(1))
	}
}

func drawerShadow(panel ui.Element, p Placement) {
	layers := []struct{ offset, blur, spread, alpha float32 }{{6, 16, 0, 0.08}, {3, 6, -4, 0.12}, {9, 28, 8, 0.05}}
	shadows := make([]s.BoxShadow, 0, len(layers))
	for _, l := range layers {
		x, y := float32(0), float32(0)
		switch p {
		case Left:
			x = l.offset
		case Top:
			y = l.offset
		case Bottom:
			y = -l.offset
		default:
			x = -l.offset
		}
		shadows = append(shadows, s.BoxShadow{X: x, Y: y, Blur: l.blur, Spread: l.spread, Color: s.RGBA(0, 0, 0, l.alpha)})
	}
	panel.Style(s.Shadow(shadows))
}
