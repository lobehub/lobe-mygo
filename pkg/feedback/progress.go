package feedback

import (
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ProgressType int

const (
	ProgressLine ProgressType = iota
	ProgressCircle
)

type ProgressVariant int

const (
	ProgressBar ProgressVariant = iota
	ProgressSegments
	ProgressInset
)

type ProgressStatus int

const (
	ProgressNormal ProgressStatus = iota
	ProgressActive
	ProgressSuccess
	ProgressException
)

type ProgressProps struct {
	// Type draws a line or a circle.
	Type ProgressType
	// Variant draws the line as one bar, as Segments blocks, or as a filled pill beside the rest.
	Variant ProgressVariant
	// Status colors it: Active adds a moving shine, Success and Exception show a check and a cross
	// instead of the percent.
	Status ProgressStatus
	// Size sets the line's thickness (2, 4 or 6) and the circle's diameter (20, 40 or 72).
	Size theme.Size
	// ShowInfo shows the percent, or the status's icon.
	ShowInfo bool
	// Label shows above the line, on the start side.
	Label string
	// Format writes the percent: "40%" when nil.
	Format func(percent float32) string
	// Segments is how many blocks the Segments variant has: 20 when zero.
	Segments int
	// Color fills the progress instead of the status color.
	Color s.Color
}

const progressShine = 1200 * time.Millisecond

var progressMove = ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.CSSEase}

// Progress shows how far along a task is, from 0 to 100 percent; the fill reflects the percent given.
func Progress(percent float32, p ProgressProps) ui.Element {
	return ProgressValue(func() float32 { return percent }, p)
}

// ProgressValue follows percent, animating its fill as the value changes.
func ProgressValue(percent func() float32, p ProgressProps) ui.Element {
	tk := theme.TokensOf()
	pct := func() float32 { return min(max(percent(), 0), 100) }
	value := func() float64 { return float64(pct()) }
	animated := ui.AnimateTo(pct, progressMove)
	shown := func() float32 { return animated.Get() / 100 }
	fill := p.Color
	if fill == (s.Color{}) {
		fill = map[ProgressStatus]s.Color{ProgressNormal: tk.Primary, ProgressActive: tk.Info,
			ProgressSuccess: tk.Success, ProgressException: tk.Error}[p.Status]
	}
	info := func(size float32) {
		switch p.Status {
		case ProgressSuccess:
			ui.Icon(lucide.Check()).Style(s.FontSize(size), s.TextColor(fill))
		case ProgressException:
			ui.Icon(lucide.X()).Style(s.FontSize(size), s.TextColor(fill))
		default:
			ui.Text(func() string {
				n := pct()
				if p.Format != nil {
					return p.Format(n)
				}
				return strconv.FormatFloat(float64(n), 'f', -1, 32) + "%"
			}).Style(s.SingleLine(true), s.FontFeatures("tnum"))
		}
	}
	if p.Type == ProgressCircle {
		return progressCircle(tk, value, animated, fill, p, info)
	}
	thick := map[theme.Size]float32{theme.Small: 2, theme.Middle: 4, theme.Large: 6}[p.Size]
	block := map[theme.Size]float32{theme.Small: 4, theme.Middle: 8, theme.Large: 12}[p.Size]

	root := ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Role(ui.RoleProgress).Range(0, 100, value)
	root.Children(func() {
		switch p.Variant {
		case ProgressSegments, ProgressInset:
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				if p.Variant == ProgressSegments {
					n := p.Segments
					if n <= 0 {
						n = 20
					}
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(2), s.Height(block)).Children(func() {
						for i := range n {
							ui.Box().Key(i).Style(s.Grow(1), s.Basis(0), s.Height(block), s.Radius(1), s.Background(func() s.Color {
								if i < int(math.Round(float64(n)*value()/100)) {
									return fill
								}
								return tk.FillTertiary
							}))
						}
					})
				} else {
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(3), s.Height(block)).Children(func() {
						ui.Show(func() bool { return shown() > 0 }, func() {
							ui.Box().Style(s.Grow(shown), s.Basis(0), s.MinWidth(block), s.Height(block), s.Radius(block/2), s.Background(fill))
						})
						ui.Show(func() bool { return pct() < 100 }, func() {
							ui.Box().Style(s.Grow(func() float32 { return 1 - shown() }), s.Basis(0), s.Height(block), s.Radius(block/2), s.Background(tk.FillSecondary))
						})
					})
				}
				if p.ShowInfo {
					ui.Row().Style(s.Justify(s.End), s.MinWidth(32), s.FontSize(12), s.Font("monospace"), s.TextColor(tk.TextSecondary)).
						Children(func() { info(14) })
				}
			})
		default:
			if p.Label != "" || p.ShowInfo {
				ui.Row().Style(s.Gap(12), s.Justify(s.SpaceBetween), s.FontSize(12), s.TextColor(tk.TextSecondary)).Children(func() {
					ui.Text(p.Label)
					if p.ShowInfo {
						ui.Row().Style(s.Font("monospace"), s.TextColor(tk.Text)).Children(func() { info(14) })
					}
				})
			}
			track := ui.Box().Style(s.Width(s.Fill), s.Height(thick), s.Radius(thick/2), s.Overflow(s.Clip), s.Background(tk.FillTertiary))
			track.Children(func() {
				bar := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(func() s.Length { return s.Percent(100 * shown()) }), s.Radius(thick/2), s.Background(fill))
				if p.Status == ProgressActive {
					t := ui.Loop(progressShine, ui.Linear)
					width := track.Size()
					bar.Style(s.Overflow(s.Clip)).Children(func() {
						ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(80), s.Left(func() s.Length { return s.Px(-80 + (width.Get().Width+80)*t.Get()) }), ui.GradientFill(ui.LinearGradient{
							Angle: 90, Stops: []ui.GradientStop{{Color: s.RGBA(255, 255, 255, 0), At: 0},
								{Color: s.RGBA(255, 255, 255, 0.35), At: 0.5}, {Color: s.RGBA(255, 255, 255, 0), At: 1}},
						}))
					})
				}
			})
		}
	})
	return root
}

func progressCircle(tk *theme.Tokens, pct func() float64, animated *ui.Animated, fill s.Color, p ProgressProps, info func(float32)) ui.Element {
	d := map[theme.Size]float32{theme.Small: 20, theme.Middle: 40, theme.Large: 72}[p.Size]
	stroke := map[theme.Size]float32{theme.Small: 2, theme.Middle: 3, theme.Large: 4}[p.Size]
	root := ui.Row().Style(s.Width(d), s.Height(d), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.AlignSelf(s.Start)).Role(ui.RoleProgress).Range(0, 100, pct)
	ui.Watch(animated.Get, func(_, _ float32) { root.Repaint() })
	track := tk.FillTertiary
	root.Draw(func(pt *ui.Painter, r ui.Rect) {
		shown := animated.Peek() / 100
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, d/2-stroke
		var ring ui.Path
		pt.StrokePath(ring.Circle(cx, cy, rad), stroke, track)
		if shown <= 0 {
			return
		}
		var arc ui.Path
		steps := max(2, int(96*shown))
		for i := 0; i <= steps; i++ {
			a := float64(shown) * 2 * math.Pi * float64(i) / float64(steps)
			x, y := cx+rad*float32(math.Sin(a)), cy-rad*float32(math.Cos(a))
			if i == 0 {
				arc.MoveTo(x, y)
			} else {
				arc.LineTo(x, y)
			}
		}
		pt.StrokePath(arc.Cap(ui.RoundCap), stroke, fill)
	})
	if p.ShowInfo && d >= 40 {
		font := float32(12)
		if d >= 72 {
			font = 17
		}
		root.Style(s.FontSize(font)).Style(s.TextColor(tk.Text)).Children(func() { info(font + 2) })
	}
	return root
}
