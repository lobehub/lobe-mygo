package display

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type AccordionVariant int

const (
	AccordionBorderless AccordionVariant = iota
	AccordionFilled
	AccordionOutlined
)

type AccordionIndicator int

const (
	AccordionIndicatorStart AccordionIndicator = iota
	AccordionIndicatorEnd
	AccordionIndicatorNone
)

type AccordionItem struct {
	// Key names the section in the open map and to the panel function.
	Key string
	// Title labels the section's header.
	Title string
	// Disabled keeps the section from opening or closing.
	Disabled bool
}

type AccordionProps struct {
	// Items are the sections, in order.
	Items []AccordionItem
	// Variant picks the look: Borderless shows the headers on hover only, Filled tints them,
	// Outlined draws a border around the sections and dividers between them.
	Variant AccordionVariant
	// Single keeps one section open: opening one closes the others.
	Single bool
	// Indicator places the arrow before the title, turning right to down, or after it, turning
	// down to up, or hides it.
	Indicator AccordionIndicator
	// Gap is the space between sections.
	Gap float32
}

var (
	accordionHover = ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}
)

// Accordion shows sections that open and close below their headers; open[key] says which are
// open and changes as they are clicked. panel builds the content of the section key.
func Accordion(open map[string]bool, p AccordionProps, panel func(key string)) ui.Element {
	tk := theme.TokensOf()
	acc := ui.AccordionBase()
	root := acc.Root.Style(s.Width(s.Fill)).Style(s.Gap(p.Gap))
	if p.Variant == AccordionOutlined {
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Radius(tk.BorderRadiusLG), s.Overflow(s.Clip))
	}

	states := make([]*ui.Signal[bool], len(p.Items))
	for i, it := range p.Items {
		states[i] = ui.NewSignal(open[it.Key])
	}
	root.Children(func() {
		for i, it := range p.Items {
			accordionSection(tk, acc, states[i], it, p, i, panel, func() {
				on := states[i].Get()
				if open != nil {
					open[it.Key] = on
				}
				if p.Single && on {
					for j, other := range p.Items {
						if i != j {
							states[j].Set(false)
							if open != nil {
								open[other.Key] = false
							}
						}
					}
				}
			})
		}
	})
	return root
}

func accordionSection(tk *theme.Tokens, acc *ui.AccordionParts, open *ui.Signal[bool], it AccordionItem, p AccordionProps, index int, panel func(string), changed func()) {
	ui.Column().Key(it.Key).Style(s.Width(s.Fill)).Children(func() {
		if p.Variant == AccordionOutlined && index > 0 {
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(tk.BorderSecondary))
		}
		item := acc.Item(open)
		turn := ui.AnimateTo(func() float32 {
			if open.Get() {
				return 1
			}
			return 0
		}, accordionHover)
		tr := item.Trigger.Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.FontSize(14), s.TextColor(tk.Text), s.Cursor(s.CursorPointer))
		if it.Disabled {
			tr.Disabled(true).Style(s.TextColor(tk.TextDisabled)).Style(s.Cursor(s.CursorNotAllowed))
		}
		var bg, hover s.Color
		switch p.Variant {
		case AccordionFilled:
			tr.Style(s.Padding(8, 16)).Style(s.Radius(tk.BorderRadius))
			bg, hover = tk.FillTertiary, tk.FillSecondary
		case AccordionOutlined:
			tr.Style(s.Dynamic(func() s.Attr {
				if open.Get() {
					return s.Padding(12, 16, 8, 16)
				}
				return s.Padding(12, 16, 12, 16)
			}))
			hover = tk.FillTertiary
		default:
			tr.Style(s.Padding(8, 8), s.Margin(0, -8), s.Radius(tk.BorderRadius))
			hover = tk.FillTertiary
		}
		tr.OnChange(changed).Style(s.Background(bg), ui.Animate(&ui.Transition{Colors: true, Animation: accordionHover}))
		if !it.Disabled {
			tr.Style(s.Hover(s.Background(hover)))
		}

		tr.Children(func() {
			if p.Indicator == AccordionIndicatorStart {
				ui.Icon(lucide.ChevronRight()).Style(s.FontSize(16), s.TextColor(tk.TextDescription), s.NoShrink(true)).Style(s.Rotate(func() float32 { return 90 * turn.Get() }))
			}
			ui.Text(it.Title).Style(s.Grow(1), s.MinWidth(0))
			if p.Indicator == AccordionIndicatorEnd {
				ui.Icon(lucide.ChevronDown()).Style(s.FontSize(16), s.TextColor(tk.TextDescription), s.NoShrink(true)).Style(s.Rotate(func() float32 { return 180 * turn.Get() }))
			}
		})

		item.Panel(func(content ui.Element) {
			indent := float32(0)
			if p.Indicator == AccordionIndicatorStart {
				indent = 24
			}
			switch p.Variant {
			case AccordionOutlined:
				if indent > 0 {
					indent = 40
				} else {
					indent = 16
				}
				content.Style(s.Padding(4, 16, 14, indent))
			case AccordionFilled:
				content.Style(s.Padding(8, 16, 12, max(indent, 16)))
			default:
				content.Style(s.Padding(0, 0, 12, indent))
			}
			content.Style(s.FontSize(14), s.LineHeight(1.6),
				s.Enter(s.Collapse(true), s.Y(6), s.Opacity(0)), s.Exit(s.Collapse(true), s.Y(-6), s.Opacity(0)),
				ui.Animate(&ui.Transition{Animation: accordionHover, Pose: true, Opacity: true}))
			panel(it.Key)
		})
	})
}
