package choice

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type RateProps struct {
	// Count is how many stars show: 5 when zero.
	Count int
	// AllowHalf lets a click on a star's left half choose half of it.
	AllowHalf bool
	// Size is a star's size in DIPs: 20 when zero. The stars are half of it apart.
	Size float32
	// Character replaces the star.
	Character *ui.SVG
	// Color fills the chosen stars: the warning color when unset.
	Color style.Color
	// Disabled shows the rating without letting it change.
	Disabled bool
}

var (
	starGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11.525 2.295a.53.53 0 0 1 .95 0l2.31 4.679a2.123 2.123 0 0 0 1.595 1.16l5.166.756a.53.53 0 0 1 .294.904l-3.736 3.638a2.123 2.123 0 0 0-.611 1.878l.882 5.14a.53.53 0 0 1-.771.56l-4.618-2.428a2.122 2.122 0 0 0-1.973 0L6.396 21.01a.53.53 0 0 1-.77-.56l.881-5.139a2.122 2.122 0 0 0-.611-1.879L2.16 9.795a.53.53 0 0 1 .294-.906l5.165-.755a2.122 2.122 0 0 0 1.597-1.16z"/></svg>`))
	starHover = ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.CSSEase}
)

// Rate shows the bound rating out of p.Count stars, which a click on a star sets and the
// pointer previews; the arrows, Home and End move it while it has the focus.
func Rate(value *ui.Signal[float64], p RateProps) ui.Element {
	tk := theme.TokensOf()
	count := p.Count
	if count <= 0 {
		count = 5
	}
	size := p.Size
	if size <= 0 {
		size = 20
	}
	gap := size / 2
	step := 1.0
	if p.AllowHalf {
		step = 0.5
	}
	glyph, color := p.Character, p.Color
	if glyph == nil {
		glyph = starGlyph
	}
	if color == (style.Color{}) {
		color = tk.Warning
	}
	clamp := func(v float64) float64 { return math.Min(math.Max(math.Round(v/step)*step, 0), float64(count)) }

	root := ui.ButtonBase().Role(ui.RoleSlider).Style(style.Direction(style.Horizontal), style.Gap(gap), style.Align(style.Center), style.NoShrink(true), style.AlignSelf(style.Start))
	if p.Disabled {
		root.Disabled(true).Style(style.Cursor(style.CursorNotAllowed)).Style(ui.LiveOpacity(0.5))
	} else {
		root.Style(style.Cursor(style.CursorPointer))
	}
	at := func(x float32) float64 {
		i := max(0, min(int(x/(size+gap)), count-1))
		v := float64(i + 1)
		if p.AllowHalf && x-float32(i)*(size+gap) < size/2 {
			v -= 0.5
		}
		return v
	}
	hovered, x := ui.NewSignal(false), ui.NewSignal(float32(0))
	set := func(v float64) {
		value.Set(clamp(v))
		root.SetChanged()
	}
	if !p.Disabled {
		root.OnHover(hovered.Set).OnPointerMove(func(px, _ float32) { x.Set(px) }).
			OnPointer(func(ev ui.PointerEvent) { x.Set(ev.X) }).
			OnClick(func() {
				if hovered.Peek() {
					set(at(x.Peek()))
				}
			})
		for _, k := range []struct {
			key ui.Key
			to  func() float64
		}{
			{ui.KeyRight, func() float64 { return value.Peek() + step }}, {ui.KeyUp, func() float64 { return value.Peek() + step }},
			{ui.KeyLeft, func() float64 { return value.Peek() - step }}, {ui.KeyDown, func() float64 { return value.Peek() - step }},
			{ui.KeyHome, func() float64 { return 0 }}, {ui.KeyEnd, func() float64 { return float64(count) }},
		} {
			root.OnShortcut(0, k.key, func() { set(k.to()) })
		}
	}
	shown := func() float64 {
		if hovered.Get() {
			return at(x.Get())
		}
		return value.Get()
	}
	root.Range(0, float64(count), value).Step(step)
	root.Children(func() {
		for i := range count {
			scale := ui.AnimateTo(func() float32 {
				if hovered.Get() && i == min(int(x.Get()/(size+gap)), count-1) {
					return 1.1
				}
				return 1
			}, starHover)
			ui.Box().Key(i).Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Scale(scale.Get)).
				Children(func() {
					ui.Icon(glyph).Style(style.FontSize(size), style.TextColor(tk.Text), style.Opacity(0.12),
						style.Position(style.Absolute), style.Left(0), style.Top(0))
					ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Height(size),
						style.Width(func() style.Length {
							return style.Px(size * float32(math.Min(math.Max(shown()-float64(i), 0), 1)))
						}), style.Overflow(style.Clip)).Children(func() {
						ui.Icon(glyph).Style(style.FontSize(size), style.TextColor(color),
							style.Position(style.Absolute), style.Left(0), style.Top(0))
					})
				})
		}
	})
	return root
}
