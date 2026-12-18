package form

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type GroupProps struct {
	// Title heads the group, after Icon; Desc follows it in small type; Extra builds controls at
	// the end of the header.
	Title, Desc string
	Icon        *ui.SVG
	Extra       func()
	// Fixed keeps a Filled or Outlined group open; Borderless groups never collapse.
	Fixed bool
	// DefaultCollapsed starts a collapsible group closed.
	DefaultCollapsed bool
}

// Group heads a set of fields with a title, in the form's variant: over a line when Borderless,
// in a card that collapses when Filled or Outlined.
func Group(f Host, p GroupProps, content func()) ui.Element {
	tk := theme.TokensOf()
	h := f.formHost()
	h.groupFields = 0
	variant := h.view.variant
	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	if variant == Borderless {
		root.Children(func() {
			if p.Title != "" {
				ui.Row().Style(s.Gap(12), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(0, 0, 0, 0)).Children(func() {
					groupTitle(tk, p, 18)
					if p.Extra != nil {
						p.Extra()
					}
				})
				ui.Box().Style(s.Height(1), s.Margin(16, 0, 0, 0), s.AlignSelf(s.Stretch), s.Background(tk.BorderSecondary))
			}
			ui.Column().Style(s.AlignSelf(s.Stretch)).Children(content)
		})
		return root
	}

	root.Style(s.Radius(tk.BorderRadiusLG))
	if variant == Filled {
		bg := tk.FillQuaternary
		if tk.Dark {
			bg = tk.BgLayout
		}
		root.Style(s.Background(bg))
	} else {
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary)).Style(s.Background(tk.BgContainer))
	}
	open := ui.NewSignal(p.Fixed || !p.DefaultCollapsed)
	root.Children(func() {
		col := ui.CollapsibleBase(open)
		if p.Title == "" {
			col.Trigger.Disabled(true).Hidden(true)
		}
		tr := col.Trigger.Style(s.Direction(s.Horizontal)).Style(s.Gap(12)).Style(s.Align(s.Center)).Style(s.Justify(s.SpaceBetween)).Style(s.Padding(16)).Style(s.AlignSelf(s.Stretch)).
			Style(s.Cursor(s.CursorPointer))
		if p.Fixed {
			tr.Disabled(true).DimDisabled(false).Style(s.Cursor(s.CursorDefault))
		}
		tr.Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				groupTitle(tk, p, 16)
				if !p.Fixed {
					ui.Icon(lucide.ChevronDown()).Style(s.FontSize(16), s.TextColor(tk.TextDescription)).Style(s.Rotate(func() float32 {
						if open.Get() {
							return 180
						}
						return 0
					}))
				}
			})
			if p.Extra != nil {
				p.Extra()
			}
		})
		col.Panel(func(panel ui.Element) {
			panel.Style(s.AlignSelf(s.Stretch))
			h.groupFields = 0
			inner := ui.Column().Style(s.Padding(0, 16, 0, 16), s.AlignSelf(s.Stretch))
			if variant == Filled {
				inner.Style(s.Margin(0, 3, 3, 3)).Style(s.Radius(tk.BorderRadius)).Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary)).Style(s.Background(tk.BgContainer))
				if !tk.Dark {
					inner.Style(s.Shadow(
						s.BoxShadow{Y: 1, Spread: -1, Color: tk.Border},
						s.BoxShadow{Y: 1, Blur: 2, Spread: -0.5, Color: tk.Border},
						s.BoxShadow{Y: 2, Blur: 2, Spread: -1, Color: tk.BorderSecondary},
						s.BoxShadow{Y: 3, Blur: 6, Spread: -4, Color: tk.BorderSecondary},
					))
				}
			}
			inner.Children(content)
		})
	})
	return root
}

func groupTitle(tk *theme.Tokens, p GroupProps, size float32) {
	ui.Column().Style(s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			if p.Icon != nil {
				ui.Icon(p.Icon).Style(s.FontSize(size), s.TextColor(tk.Text))
			}
			ui.Text(p.Title).Style(s.FontSize(size), s.FontWeight(700), s.TextColor(tk.Text))
		})
		if p.Desc != "" {
			ui.Text(p.Desc).Style(s.FontSize(12), s.TextColor(tk.TextDescription))
		}
	})
}
