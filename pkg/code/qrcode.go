package code

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"rsc.io/qr"
)

type QRLevel int

const (
	// QRLevelM recovers from 15% of the code damaged.
	QRLevelM QRLevel = iota
	// QRLevelL recovers from 7%, for the smallest code.
	QRLevelL
	// QRLevelQ recovers from 25%.
	QRLevelQ
	// QRLevelH recovers from 30%, as a code with an Icon over its middle needs.
	QRLevelH
)

type QRStatus int

const (
	QRActive QRStatus = iota
	// QRLoading covers the code with a spinner.
	QRLoading
	// QRExpired covers the code with "Expired" and, given OnRefresh, a Refresh button.
	QRExpired
)

type QRCodeProps struct {
	// Size is the code's width and height, without its 16 DIPs of padding: 160 DIPs when zero.
	Size float32
	// Color colors the modules: black when zero.
	Color style.Color
	// Background fills the card behind them: white when zero.
	Background style.Color
	// NoBorder leaves out the hairline around the card.
	NoBorder bool
	// ErrorLevel is how much of the code may be damaged and still read; an Icon raises it to H.
	ErrorLevel QRLevel
	// Icon builds a logo in a circle over the middle of the code, a fifth of its size, the
	// modules under it left out.
	Icon func()
	// Status covers an expired code or one being fetched.
	Status QRStatus
	// OnRefresh adds a Refresh button to an expired code.
	OnRefresh func()
}

const qrIconRatio = 0.22

var qrLevels = map[QRLevel]qr.Level{QRLevelL: qr.L, QRLevelM: qr.M, QRLevelQ: qr.Q, QRLevelH: qr.H}

func qrModules(value string, level QRLevel, icon bool) [][]bool {
	if icon {
		level = QRLevelH
	}
	code, err := qr.Encode(value, qrLevels[level])
	if err != nil {
		return nil
	}
	grid := make([][]bool, code.Size)
	for y := range grid {
		grid[y] = make([]bool, code.Size)
		for x := range grid[y] {
			grid[y][x] = code.Black(x, y)
		}
	}
	return grid
}

func qrPath(grid [][]bool, hole int) *ui.Path {
	unit := func(k int) float32 { return float32(k) }
	return qrPathAt(grid, hole, unit, unit)
}

func qrPathAt(grid [][]bool, hole int, atX, atY func(k int) float32) *ui.Path {
	n := len(grid)
	from := (n - hole) / 2
	inHole := func(x, y int) bool { return hole > 0 && x >= from && x < from+hole && y >= from && y < from+hole }
	path := new(ui.Path)
	for y, row := range grid {
		for x := 0; x < n; {
			if !row[x] || inHole(x, y) {
				x++
				continue
			}
			end := x
			for end < n && row[end] && !inHole(end, y) {
				end++
			}
			path.MoveTo(atX(x), atY(y)).LineTo(atX(end), atY(y)).LineTo(atX(end), atY(y+1)).LineTo(atX(x), atY(y+1)).Close()
			x = end
		}
	}
	return path
}

// QRCode shows value as a QR code on a white card, as a link to scan or a login to approve.
func QRCode(value string, p QRCodeProps) ui.Element {
	tk := theme.TokensOf()
	size := p.Size
	if size <= 0 {
		size = 160
	}
	ink, paper := p.Color, p.Background
	if ink == (style.Color{}) {
		ink = style.RGB(0, 0, 0)
	}
	if paper == (style.Color{}) {
		paper = style.RGB(255, 255, 255)
	}
	root := ui.Box().Style(style.Padding(16), style.Radius(16), style.Background(paper), style.NoShrink(true))
	if !p.NoBorder {
		root.Style(style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.BorderSecondary, Inset: true}))
	}
	icon := p.Icon != nil
	grid := qrModules(value, p.ErrorLevel, icon)
	hole := 0
	if icon {
		hole = int(float32(len(grid))*qrIconRatio+0.999) | 1
	}
	var d struct {
		r     ui.Rect
		scale float32
		path  *ui.Path
	}
	return root.Children(func() {
		code := ui.Box().Style(style.Width(size), style.Height(size)).Role(ui.RoleImage).Label(value)
		if len(grid) > 0 {
			code.Draw(func(pt *ui.Painter, r ui.Rect) {
				if d.path == nil || d.r != r || d.scale != pt.Scale() {
					s, unit := pt.Scale(), r.W/float32(len(grid))
					snap := func(v float32) float32 { return float32(int(v*s+0.5)) / s }
					d.r, d.scale = r, s
					d.path = qrPathAt(grid, hole,
						func(k int) float32 { return snap(r.X + float32(k)*unit) },
						func(k int) float32 { return snap(r.Y + float32(k)*unit) })
				}
				pt.FillPath(d.path, ink)
			})
		}
		if icon {
			d := size * qrIconRatio
			ui.Box().Style(style.Width(d), style.Height(d), style.Position(style.Absolute), style.Left(16+(size-d)/2), style.Top(16+(size-d)/2), style.Radius(d/2), style.Overflow(style.Clip), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 4, Color: style.RGB(255, 255, 255)})).Children(func() { p.Icon() })
		}
		switch p.Status {
		case QRLoading:
			qrOverlay().Children(func() {
				feedback.Spin(feedback.SpinProps{}, nil).Label(l10n.Text("loading")).Style(style.AlignSelf(style.Center)).Style(style.TextColor(style.Hex("#666666")))
			})
		case QRExpired:
			qrOverlay().Children(func() {
				ui.Text(l10n.Text("qrExpired")).Style(style.FontSize(17), style.FontWeight(600))
				if p.OnRefresh != nil {
					qrRefresh(p.OnRefresh)
				}
			})
		}
	})
}

func qrOverlay() ui.Element {
	return ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0), style.Radius(16), style.Gap(12), style.Align(style.Center), style.Justify(style.Center), style.Background(style.RGBA(255, 255, 255, 0.95)), style.TextColor(style.Hex("#080808")))
}

func qrRefresh(onRefresh func()) {
	refresh := l10n.Text("refresh")
	b := ui.ButtonBase().Label(refresh).Style(style.Direction(style.Horizontal), style.Gap(6), style.Align(style.Center), style.Height(32), style.Padding(0, 14, 0, 14), style.Radius(999), style.Background(style.Hex("#080808")), style.TextColor(style.RGB(255, 255, 255)), style.FontSize(13), style.FontWeight(500), style.Cursor(style.CursorPointer))
	b.OnClick(func() {
		onRefresh()
	})
	b.Children(func() {
		ui.Icon(lucide.RotateCw()).Style(style.FontSize(14))
		ui.Text(refresh)
	})
}
