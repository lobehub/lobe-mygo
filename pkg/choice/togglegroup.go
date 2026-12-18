package choice

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ToggleGroupVariant int

const (
	ToggleOutlined ToggleGroupVariant = iota
	ToggleBorderless
	ToggleSegmented
)

type ToggleItem struct {
	// Value is what the item puts in the selection.
	Value string
	// Label is the item's text, and its name to assistive technology.
	Label string
	// Icon shows before the label; an item may have either or both.
	Icon *ui.SVG
	// Disabled keeps the item from toggling.
	Disabled bool
}

type ToggleGroupProps struct {
	// Items are the toggles, in order.
	Items []ToggleItem
	// Variant picks the look: Outlined joins the items in a border with dividers, Borderless
	// spaces them apart, Segmented puts them on a track as Segmented does.
	Variant ToggleGroupVariant
	// Size sets the item height: 24 or 28 (26 or 32 Segmented).
	Size theme.Size
	// Multiple lets any number of items be pressed; one or none is otherwise.
	Multiple bool
}

var toggleFade = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})

// ToggleGroup shows toggle buttons using the bound selection, in the order of the items.
func ToggleGroup(selected *ui.Signal[[]string], p ToggleGroupProps) ui.Element {
	tk := theme.TokensOf()
	root := ui.Row().Style(s.Align(s.Center), s.AlignSelf(s.Start), s.NoShrink(true))
	switch p.Variant {
	case ToggleOutlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary)).Style(s.Radius(tk.BorderRadius)).Style(s.Overflow(s.Clip))
	case ToggleBorderless:
		root.Style(s.Gap(2))
	case ToggleSegmented:
		root.Style(s.Padding(3)).Style(s.Gap(4)).Style(s.Radius(tk.BorderRadiusLG)).Style(s.BorderWidth(1), s.BorderColor(tk.FillQuaternary)).Style(s.Background(tk.BgLayout))
	}

	change := func(index int, on bool) {
		next := []string{}
		current := selected.Peek()
		for i, it := range p.Items {
			switch {
			case i == index && on:
				next = append(next, it.Value)
			case i != index && (p.Multiple || !on) && slices.Contains(current, it.Value):
				next = append(next, it.Value)
			}
		}
		selected.Set(next)
		root.SetChanged()
	}

	root.Children(func() {
		for i, it := range p.Items {
			if p.Variant == ToggleOutlined && i > 0 {
				ui.Box().Key("div"+it.Value).Style(s.Width(1), s.AlignSelf(s.Stretch), s.Background(tk.BorderSecondary))
			}
			on := ui.NewSignal(slices.Contains(selected.Peek(), it.Value))
			ui.Watch(func() bool { return slices.Contains(selected.Get(), it.Value) }, func(value, _ bool) { on.Set(value) })
			toggleItem(tk, on, it, p, func() { change(i, on.Peek()) })
		}
	})
	return root
}

func toggleItem(tk *theme.Tokens, on *ui.Signal[bool], it ToggleItem, p ToggleGroupProps, change func()) {
	b := ui.ToggleBase(on).Key(it.Value).OnChange(change).Style(s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer)).Unselectable().Style(toggleFade)
	if it.Disabled {
		b.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
	}
	if it.Label != "" {
		b.Label(it.Label)
	}
	hover := ui.NewSignal(false)
	b.OnHover(hover.Set)
	if p.Variant == ToggleSegmented {
		height, padding, font := float32(32), float32(12), float32(13)
		if p.Size == theme.Small {
			height, padding, font = 26, 10, 12
		}
		b.Style(s.Height(height), s.Padding(0, padding), s.FontSize(font), s.FontWeight(500), s.Radius(tk.BorderRadius))
	} else {
		height, padding := float32(28), float32(8)
		if p.Size == theme.Small {
			height, padding = 24, 6
		}
		b.Style(s.Height(height), s.Padding(0, padding), s.FontSize(12))
		if p.Variant == ToggleBorderless {
			b.Style(s.Radius(tk.BorderRadius))
		}
	}
	b.Style(s.Dynamic(func() s.Attr {
		active, hovered := on.Get(), hover.Get()
		bg, fg := s.Transparent, tk.TextTertiary
		if p.Variant == ToggleSegmented {
			fg = tk.TextSecondary
			switch {
			case it.Disabled:
				fg = tk.TextDisabled
			case active:
				bg, fg = tk.BgElevated, tk.Text
			case hovered:
				fg = tk.Text
			}
		} else {
			switch {
			case it.Disabled && active:
				bg, fg = tk.FillSecondary, tk.TextDisabled
			case it.Disabled:
				fg = tk.TextDisabled
			case active && hovered:
				bg, fg = tk.Fill, tk.TextSecondary
			case active:
				bg, fg = tk.FillSecondary, tk.Text
			case hovered:
				bg, fg = tk.FillSecondary, tk.TextSecondary
			}
		}
		return s.Of(s.Background(bg), s.TextColor(fg))
	}))
	b.Children(func() {
		if it.Icon != nil {
			ui.Icon(it.Icon).Style(s.FontSize(16))
		}
		if it.Label != "" {
			ui.Text(it.Label).Style(s.SingleLine(true))
		}
	})
}
