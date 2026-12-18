package choice

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ColorPickerTrigger int

const (
	ColorTriggerSwatch ColorPickerTrigger = iota
	ColorTriggerField
	ColorTriggerChip
)

type ColorPickerProps struct {
	// Alpha adds an opacity slider and field.
	Alpha bool
	// Presets show as a grid of swatches under the inputs.
	Presets []s.Color
	// Trigger is what opens the picker: a color tile, an Input-like field with the hex value, or a
	// round chip for toolbars.
	Trigger ColorPickerTrigger
	// Size sets the trigger's size (24, 28 or 32 for the tile; Input's heights otherwise).
	Size theme.Size
	// Disabled keeps the picker from opening.
	Disabled bool
}

// ColorPicker chooses the bound value in a panel that opens below its trigger: a saturation and brightness
// area, a hue slider, an optional alpha slider, a hex field and presets. Its value changes as the
// controls move, and the half of the compare tile showing the color it opened with brings it back.
// It returns the trigger.
func ColorPicker(value *ui.Signal[s.Color], p ColorPickerProps) ui.Element {
	tk := theme.TokensOf()
	b := ui.ButtonBase().Style(s.Cursor(s.CursorPointer), s.NoShrink(true), s.AlignSelf(s.Start))
	if p.Disabled {
		b.Disabled(true).Style(s.Cursor(s.CursorNotAllowed)).Style(ui.LiveOpacity(0.5))
	}
	switch p.Trigger {
	case ColorTriggerField:
		fieldTrigger(tk, b, value, p)
	case ColorTriggerChip:
		chipTrigger(tk, b, value, p.Size)
	default:
		side := float32(28)
		switch p.Size {
		case theme.Small:
			side = 24
		case theme.Large:
			side = 32
		}
		b.Style(s.Width(side), s.Height(side)).Style(s.Radius(8)).Style(s.Overflow(s.Clip)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true})).Children(func() {
			colorTile(tk, value.Get)
		})
	}
	ColorPopover(b, value, p)
	return b
}

// ColorPopover opens the ColorPicker panel by anchor, a button, when it is clicked, choosing
// the bound color. ColorPicker and ColorSwatches open theirs with it.
func ColorPopover(anchor ui.Element, value *ui.Signal[s.Color], p ColorPickerProps) {
	if p.Disabled {
		return
	}
	tk := theme.TokensOf()
	open := ui.NewSignal(false)
	overlay.Popover(anchor, open, overlay.PopoverProps{Placement: overlay.Bottom}, func() {
		original := value.Peek()
		st := &pickerState{color: value, hsv: ui.NewSignal(toHSV(original)), original: original}
		colorPanel(tk, st, p)
	})
}

func colorTile(tk *theme.Tokens, col func() s.Color) {
	ui.Show(func() bool { return col().A < 255 }, func() { checkerboard(tk, 4) })
	ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Background(col)).IgnoreInput(true)
}

func fieldTrigger(tk *theme.Tokens, b ui.Element, color *ui.Signal[s.Color], p ColorPickerProps) {
	height, font, padL, padR, minW := float32(32), float32(14), float32(8), float32(10), float32(140)
	switch p.Size {
	case theme.Small:
		height, font, padL, padR, minW = 24, 12, 5, 8, 112
	case theme.Large:
		height, font, padL, padR, minW = 40, 16, 10, 12, 168
	}
	b.Style(s.Height(height)).Style(s.MinWidth(minW)).Style(s.Padding(0, padR, 0, padL)).Style(s.Gap(8)).Style(s.Align(s.Center)).Style(s.Radius(tk.BorderRadius)).
		Style(s.FontSize(font)).Style(s.TextColor(tk.Text)).Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary)).Style(s.Background(tk.BgContainer))
	b.Style(s.Hover(s.BorderColor(tk.Border)))
	b.Children(func() {
		ui.Box().Style(s.Width(height-12), s.Height(height-12), s.Radius(4), s.Overflow(s.Clip), s.NoShrink(true), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true})).
			Children(func() { colorTile(tk, color.Get) })
		ui.Text(func() string { return formatHex(color.Get()) }).Style(s.FontFeatures("tnum"), s.SingleLine(true))
		if p.Alpha {
			ui.Text(func() string { return strconv.Itoa(int(float32(color.Get().A)/255*100+0.5)) + "%" }).Style(s.FontFeatures("tnum"), s.TextColor(tk.TextTertiary), s.SingleLine(true))
		}
		ui.Box().Style(s.Grow(1))
		ui.Icon(lucide.ChevronDown()).Style(s.FontSize(14), s.TextColor(tk.TextTertiary))
	})
}

func chipTrigger(tk *theme.Tokens, b ui.Element, color *ui.Signal[s.Color], size theme.Size) {
	height, font, padL, padR := float32(32), float32(13), float32(6), float32(11)
	switch size {
	case theme.Small:
		height, font, padL, padR = 24, 12, 4, 8
	case theme.Large:
		height, font, padL, padR = 40, 14, 8, 14
	}
	b.Style(s.Height(height)).Style(s.Padding(0, padR, 0, padL)).Style(s.Gap(6)).Style(s.Align(s.Center)).Style(s.Radius(height/2)).
		Style(s.FontSize(font)).Style(s.TextColor(tk.Text)).Style(s.Background(tk.FillTertiary), s.Hover(s.Background(tk.FillSecondary)))
	b.Children(func() {
		dot := height - 2*padL - 4
		ui.Box().Style(s.Width(dot), s.Height(dot), s.Radius(dot/2), s.Overflow(s.Clip), s.NoShrink(true), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true})).
			Children(func() { colorTile(tk, color.Get) })
		ui.Text(func() string { return formatHex(color.Get()) }).Style(s.FontFeatures("tnum"), s.SingleLine(true))
	})
}
