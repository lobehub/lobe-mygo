package choice

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

const (
	panelWidth = 240
	thumbSize  = 14
)

type pickerState struct {
	hsv      *ui.Signal[hsva]
	color    *ui.Signal[style.Color]
	original style.Color
}

var rainbow = []ui.GradientStop{
	{Color: style.RGB(255, 0, 0), At: 0}, {Color: style.RGB(255, 255, 0), At: 1.0 / 6}, {Color: style.RGB(0, 255, 0), At: 2.0 / 6},
	{Color: style.RGB(0, 255, 255), At: 3.0 / 6}, {Color: style.RGB(0, 0, 255), At: 4.0 / 6}, {Color: style.RGB(255, 0, 255), At: 5.0 / 6},
	{Color: style.RGB(255, 0, 0), At: 1},
}

func (st *pickerState) set(h hsva) {
	st.hsv.Set(h)
	st.color.Set(h.color())
}

func (st *pickerState) setColor(color style.Color) {
	st.color.Set(color)
}

func (st *pickerState) syncColor(color style.Color) {
	if st.hsv.Peek().color() == color {
		return
	}
	next := toHSV(color)
	if next.s == 0 || next.v == 0 {
		next.h = st.hsv.Peek().h
	}
	st.hsv.Set(next)
}

func colorPanel(tk *theme.Tokens, st *pickerState, p ColorPickerProps) {
	ui.Watch(st.color.Get, func(color, _ style.Color) { st.syncColor(color) })
	hue := ui.NewSignal(float64(st.hsv.Peek().h))
	alpha := ui.NewSignal(float64(st.hsv.Peek().a))
	ui.Watch(st.hsv.Get, func(h, _ hsva) {
		hue.Set(float64(h.h))
		alpha.Set(float64(h.a))
	})
	ui.Column().Style(style.Width(panelWidth), style.Gap(12)).Children(func() {
		saturationArea(tk, st)
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(10)).Children(func() {
				pickerSlider(tk, l10n.Text("colorHue"), hue, 0, 360,
					func() style.Color { return hsva{st.hsv.Get().h, 1, 1, 1}.color() },
					func(v float64) {
						h := st.hsv.Peek()
						h.h = float32(v)
						st.set(h)
					}, func(track ui.Element) {
						track.Style(ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: rainbow}))
					})
				if p.Alpha {
					pickerSlider(tk, l10n.Text("colorAlpha"), alpha, 0, 1, st.color.Get, func(v float64) {
						h := st.hsv.Peek()
						h.a = float32(v)
						st.set(h)
					}, func(track ui.Element) {
						track.Children(func() {
							checkerboard(tk, 4)
							ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill),
								style.Dynamic(func() style.Attr {
									opaque := st.color.Get().Alpha(1)
									return ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
										{Color: opaque.Alpha(0), At: 0}, {Color: opaque, At: 1},
									}})
								}))
						})
					})
				}
			})
			compare(tk, st, p.Alpha)
		})
		colorInputs(st, p.Alpha)
		if len(p.Presets) > 0 {
			presets(tk, st, p.Presets)
		}
	})
}

func saturationArea(tk *theme.Tokens, st *pickerState) {
	const height = 150
	area := ui.ButtonBase().Label(l10n.Text("colorSaturation")).Role(ui.RoleSlider).
		Style(style.Width(panelWidth), style.Height(height), style.Radius(10), style.Cursor(style.CursorCrosshair)).
		FocusRing(false)
	area.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button == 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
			h := st.hsv.Peek()
			h.s, h.v = clamp01(ev.X/panelWidth), 1-clamp01(ev.Y/height)
			st.set(h)
		}
	})
	for _, k := range []struct {
		key    ui.Key
		ds, dv float32
	}{{ui.KeyLeft, -0.01, 0}, {ui.KeyRight, 0.01, 0}, {ui.KeyUp, 0, 0.01}, {ui.KeyDown, 0, -0.01}} {
		area.OnShortcut(0, k.key, func() {
			h := st.hsv.Peek()
			h.s, h.v = clamp01(h.s+k.ds), clamp01(h.v+k.dv)
			st.set(h)
		})
	}
	area.Style(style.Background(func() style.Color { return hsva{st.hsv.Get().h, 1, 1, 1}.color() }),
		style.Shadow(style.BoxShadow{Spread: 1, Color: tk.FillSecondary, Inset: true}))
	area.Children(func() {
		ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Radius(10),
			ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: style.RGB(255, 255, 255), At: 0}, {Color: style.RGBA(255, 255, 255, 0), At: 1},
			}})).IgnoreInput(true)
		ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Radius(10),
			ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: style.RGBA(0, 0, 0, 0), At: 0}, {Color: style.RGB(0, 0, 0), At: 1},
			}})).IgnoreInput(true)
		thumb(func() style.Color { return st.color.Get().Alpha(1) }).
			Style(style.Left(func() style.Length { return style.Px(st.hsv.Get().s*panelWidth - thumbSize/2) }),
				style.Top(func() style.Length { return style.Px((1-st.hsv.Get().v)*height - thumbSize/2) }))
	})
}

func thumb(fill func() style.Color) ui.Element {
	return ui.Box().Style(style.Position(style.Absolute), style.Width(thumbSize), style.Height(thumbSize),
		style.Radius(thumbSize/2), style.BorderWidth(2), style.BorderColor(style.RGB(255, 255, 255)), style.Background(fill),
		style.Shadow(style.BoxShadow{Spread: 1, Color: style.RGBA(0, 0, 0, 0.18)},
			style.BoxShadow{Y: 1, Blur: 4, Color: style.RGBA(0, 0, 0, 0.3)})).IgnoreInput(true)
}

func pickerSlider(tk *theme.Tokens, label string, v *ui.Signal[float64], lo, hi float64, fill func() style.Color, onChange func(float64), track func(ui.Element)) {
	slider := ui.SliderBase(v, lo, hi).Key(label).Label(label).Style(style.Height(thumbSize), style.Width(style.Fill),
		style.Padding(0, thumbSize/2), style.Cursor(style.CursorPointer)).FocusRing(false).
		OnChange(func() { onChange(v.Peek()) })
	size := slider.Size()
	slider.Children(func() {
		t := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(2),
			style.Height(10), style.Radius(5), style.Overflow(style.Clip),
			style.Shadow(style.BoxShadow{Spread: 1, Color: tk.FillSecondary, Inset: true})).IgnoreInput(true)
		track(t)
		thumb(fill).Style(style.Top(0), style.Left(func() style.Length {
			frac := float32((v.Get() - lo) / (hi - lo))
			return style.Px(frac * (size.Get().Width - thumbSize))
		}))
	})
}

func checkerboard(tk *theme.Tokens, cell float32) {
	ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill)).IgnoreInput(true).Draw(func(pt *ui.Painter, r ui.Rect) {
		for y := float32(0); y < r.H; y += cell {
			for x := float32(0); x < r.W; x += cell {
				if int(x/cell+y/cell)%2 == 0 {
					pt.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: min(cell, r.W-x), H: min(cell, r.H-y)}, tk.FillSecondary, 0)
				}
			}
		}
	})
}

func compare(tk *theme.Tokens, st *pickerState, alpha bool) {
	h := float32(28)
	if alpha {
		h = 30
	}
	ui.Column().Style(style.Width(28), style.Height(h), style.Radius(8), style.Overflow(style.Clip),
		style.NoShrink(true), style.Shadow(style.BoxShadow{Spread: 1, Color: tk.FillSecondary, Inset: true})).Children(func() {
		checkerboard(tk, 4)
		ui.Column().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.ButtonBase().Label(l10n.Text("colorRestore")).Style(style.Grow(1), style.Width(style.Fill),
				style.Background(st.original), style.Cursor(style.CursorPointer)).
				OnClick(func() { st.setColor(st.original) })
			ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.Background(st.color.Get))
		})
	})
}

func colorInputs(st *pickerState, alpha bool) {
	ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		ui.DynamicOn(st.color.Get, func(value style.Color) {
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				hex := ui.NewSignal(formatHex(value))
				field.Input(hex, field.InputProps{Size: theme.Small, OnSubmit: func(text string) {
					if col, ok := parseHex(text); ok {
						if len(strings.TrimPrefix(strings.TrimSpace(text), "#")) <= 6 && alpha {
							col = col.Alpha(float32(st.color.Peek().A) / 255)
						}
						st.setColor(col)
					}
				}}).Label("Hex").Style(style.FontFeatures("tnum"))
			})
			if alpha {
				ui.Box().Style(style.Width(52), style.NoShrink(true)).Children(func() {
					text := ui.NewSignal(strconv.Itoa(int(float32(value.A)/255*100 + 0.5)))
					field.Input(text, field.InputProps{Size: theme.Small, OnSubmit: func(text string) {
						if n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(text), "%")); err == nil {
							h := st.hsv.Peek()
							h.a = clamp01(float32(n) / 100)
							st.set(h)
						}
					}}).Label(l10n.Text("colorAlphaPercent")).Style(style.FontFeatures("tnum"))
				})
			}
		})
	})
}

func presets(tk *theme.Tokens, st *pickerState, colors []style.Color) {
	ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Box().Style(style.Height(1), style.Width(style.Fill), style.Background(tk.BorderSecondary), style.Margin(0, 0, 4, 0))
		ui.Text(l10n.Text("colorPresets")).Style(style.FontSize(11), style.FontWeight(500), style.TextColor(tk.TextTertiary), style.Padding(0, 2))
		cell := float32(math.Floor((panelWidth-8*5)/9*100)) / 100
		ui.Row().Style(style.Wrap(true), style.Gap(5)).Children(func() {
			for i, col := range colors {
				ui.ButtonBase().Key(i).Label(formatHex(col)).Style(style.Width(cell), style.Height(cell), style.Radius(6),
					style.Overflow(style.Clip), style.Background(col), style.Cursor(style.CursorPointer),
					style.Shadow(func() []style.BoxShadow {
						if st.color.Get() == col {
							return []style.BoxShadow{{Spread: 2, Color: tk.BgElevated}, {Spread: 3.5, Color: tk.Text}}
						}
						return []style.BoxShadow{{Spread: 1, Color: tk.FillSecondary, Inset: true}}
					})).OnClick(func() { st.setColor(col) })
			}
		})
	})
}

func clamp01(v float32) float32 { return min(max(v, 0), 1) }
