package field

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type SelectOption struct {
	// Value is what choosing the option puts in the selection.
	Value string
	// Label is the option's text, in the popup and in the trigger once chosen.
	Label string
	// Icon shows before the label.
	Icon *ui.SVG
	// Disabled dims the option and keeps it from being chosen.
	Disabled bool
}

type SelectProps struct {
	// Options are the choices, in order.
	Options []SelectOption
	// Placeholder shows in the trigger while nothing is chosen.
	Placeholder string
	// Variant picks the trigger's surface, as Input's.
	Variant InputVariant
	// Size sets the trigger height (24, 32 or 40), padding and font size.
	Size theme.Size
	// Disabled keeps the select from opening.
	Disabled bool
}

var (
	optionTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})
	arrowTurn        = ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}
)

// Select chooses an option into the bound selection from a popup below its trigger. The arrows
// open the popup and move among the options, Enter or Space chooses one, and Escape closes it.
// Select returns the trigger.
func Select(selected *ui.Signal[string], p SelectProps) ui.Element {
	tk := theme.TokensOf()
	minHeight, fontSize, radius, padX, padY := float32(32), float32(14), tk.BorderRadius, float32(11), float32(4)
	switch p.Size {
	case theme.Small:
		minHeight, fontSize, radius, padX, padY = 24, 12, tk.BorderRadiusSM, 8, 0
	case theme.Large:
		minHeight, fontSize, radius, padX, padY = 40, 16, tk.BorderRadiusLG, 12, 6
	}
	open := ui.NewSignal(false)
	sel := ui.SelectBaseOpen(selected, open)
	tr := sel.Trigger.Style(s.MinHeight(minHeight)).Style(s.Padding(padY, padX)).Style(s.Gap(8)).Style(s.Radius(radius)).Style(s.FontSize(fontSize)).
		Style(s.Align(s.Center)).Style(s.TextColor(tk.Text)).Style(s.Cursor(s.CursorPointer)).Unselectable().Style(fieldTransition)
	if p.Disabled {
		tr.Disabled(true).Style(s.Cursor(s.CursorNotAllowed)).Style(s.TextColor(tk.TextDisabled))
	}
	styleField(tr, p.Variant, nil, open.Get)

	tr.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(selected.Get, func(value string) {
				for _, o := range p.Options {
					if o.Value != value {
						continue
					}
					if o.Icon != nil {
						ui.Icon(o.Icon).Style(s.TextColor(tk.TextSecondary))
					}
					ui.Text(o.Label).Style(s.SingleLine(true))
					return
				}
				ui.Text(p.Placeholder).Style(s.TextColor(tk.TextPlaceholder), s.SingleLine(true))
			})
		})
		turn := ui.AnimateTo(func() float32 {
			if open.Get() {
				return 180
			}
			return 0
		}, arrowTurn)
		ui.Icon(lucide.ChevronDown()).Style(s.FontSize(16), s.TextColor(tk.TextSecondary), s.NoShrink(true), s.Rotate(turn.Get))
	})

	sel.Popup(func(panel ui.Element) {
		room := ui.Current().Size()
		panel.Style(s.Padding(4), s.Radius(tk.BorderRadius), s.Overflow(s.Scroll), s.MaxHeight(func() s.Length {
			return s.Px(min(256, max(60, max(tr.Bounds().Y, room.Get().Height-tr.Bounds().Y-tr.Bounds().H)-8)))
		}), s.Background(tk.BgElevated), motion.Popup())
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Children(func() {
			selection := ui.NewSelector(selected)
			for _, o := range p.Options {
				chosen := func() bool { return selection.Is(o.Value) }
				item := selectOption(tk, sel, o, chosen)
				ui.Watch(chosen, func(on, _ bool) {
					if on {
						item.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
					}
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4, MatchWidth: true})
	return tr
}

func selectOption(tk *theme.Tokens, sel *ui.SelectParts[string], o SelectOption, chosen func() bool) ui.Element {
	item := sel.Item(o.Value).Key(o.Value).Label(o.Label).Disabled(o.Disabled).Style(s.Padding(6, 12)).Style(s.MinHeight(32)).Style(s.Gap(8)).Style(s.Align(s.Center)).
		Style(s.Radius(tk.BorderRadiusSM)).Style(s.AlignSelf(s.Stretch)).Style(s.FontSize(14)).Style(s.TextColor(tk.Text)).Style(optionTransition)
	switch {
	case o.Disabled:
		item.Style(s.TextColor(tk.TextDisabled)).Style(s.Cursor(s.CursorNotAllowed))
	default:
		item.Style(s.Cursor(s.CursorPointer), s.Focused(s.Background(tk.FillTertiary)), s.Hover(s.Background(tk.FillTertiary)))
	}
	item.Children(func() {
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(s.FontSize(14), s.TextColor(tk.TextSecondary))
		}
		ui.Text(o.Label).Style(s.Grow(1), s.SingleLine(true))
		ui.Show(chosen, func() {
			ui.Icon(lucide.Check()).Style(s.FontSize(14), s.TextColor(tk.Primary), s.Margin(0, 0, 0, 8))
		})
	})
	return item
}
