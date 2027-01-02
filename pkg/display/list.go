package display

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ListVariant int

const (
	ListBorderless ListVariant = iota
	ListFilled
	ListOutlined
)

type ListItem struct {
	// Key identifies the item in OnSelect and Active.
	Key string
	// Label is the item's text, on one line; Description shows under it in small type.
	Label, Description string
	// Icon shows before the label; Avatar, if set, builds what shows there instead.
	Icon   *ui.SVG
	Avatar func()
	// Extra shows small text at the end of the row.
	Extra string
	// Actions builds buttons that show at the end of the row while the pointer is on it or the
	// focus is in it.
	Actions func()
	// ShowAction keeps the Actions shown.
	ShowAction bool
	// Danger colors the item with the error color.
	Danger bool
	// Disabled dims the item and keeps it from being clicked.
	Disabled bool
	// Divider makes the item a line between groups; its other fields are ignored.
	Divider bool
}

type ListProps struct {
	// Items are the rows, in order.
	Items []ListItem
	// Active is the Key of the row shown as chosen.
	Active string
	// ActiveReader supplies the chosen key as it changes after mounting.
	// When provided, it takes precedence over Active.
	ActiveReader ui.Reader[string]
	// Variant picks the container: Filled tints it and Outlined borders it, both padded by 4.
	Variant ListVariant
	// Compact narrows the rows' side padding from 12 to 8.
	Compact bool
	// Collapse turns the rows, from 0 to 1, into squares centered in RailWidth that show only
	// their icon or avatar, as a side nav collapsing to a rail: follow its progress for the rows
	// to slide along with its width.
	Collapse float32
	// CollapseReader supplies the current collapse progress when it changes after mounting.
	// When provided, it takes precedence over Collapse.
	CollapseReader ui.Reader[float32]
	// RailWidth is the width the collapsed rows center in: the list's own when zero.
	RailWidth float32
	// OnSelect runs when a row is activated.
	OnSelect func(key string)
}

var listTransition = &ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true}

// List shows rows of navigation or settings, each with an icon, a label, an optional description
// and extra text.
func List(p ListProps) ui.Element {
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Gap(2), s.AlignSelf(s.Stretch))
	active := func() string { return p.Active }
	if p.ActiveReader != nil {
		active = p.ActiveReader.Get
	}
	collapse := func() float32 { return min(max(p.Collapse, 0), 1) }
	if p.CollapseReader != nil {
		collapse = func() float32 { return min(max(p.CollapseReader.Get(), 0), 1) }
	}
	switch p.Variant {
	case ListFilled:
		root.Style(s.Padding(4), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillQuaternary))
	case ListOutlined:
		root.Style(s.Padding(4), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary))
	}
	root.Children(func() {
		for i, it := range p.Items {
			if it.Divider {
				ui.Box().Key(i).Style(s.Height(1), s.Margin(4, 0), s.AlignSelf(s.Stretch), s.Background(tk.BorderSecondary))
				continue
			}
			listRow(tk, it, func() bool { return it.Key == active() }, p, collapse)
		}
	})
	return root
}

func listRow(tk *theme.Tokens, it ListItem, active func() bool, p ListProps, collapse func() float32) {
	cell := ui.Box().Key(it.Key).Style(s.AlignSelf(s.Stretch))
	cell.Children(func() {
		row := ui.ButtonBase().Label(it.Label).Disabled(it.Disabled).Style(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Center), s.Justify(s.Start), s.MinHeight(32), s.Padding(6, 12, 6, 12), s.Radius(tk.BorderRadius), s.FontSize(14), s.AlignSelf(s.Stretch)).Style(ui.Animate(listTransition))
		pad := float32(12)
		if p.Compact {
			pad = 8
			row.Style(s.Padding(0, 8, 0, 8))
		}
		canCollapse := p.CollapseReader != nil || p.Collapse > 0
		fg, hover := tk.TextSecondary, tk.Text
		if it.Danger {
			fg, hover = tk.Error, tk.Error
		}
		row.Style(s.TextColor(fg))
		if it.Disabled {
			row.Style(ui.LiveOpacity(0.45)).Style(s.Cursor(s.CursorNotAllowed))
		} else {
			row.Style(s.Cursor(s.CursorPointer),
				s.When(active, s.Background(tk.FillSecondary), s.TextColor(hover)),
				s.When(func() bool { return !active() }, s.Hover(s.Background(tk.FillTertiary), s.TextColor(hover))))
		}
		var lead ui.Element
		row.Children(func() {
			lead = ui.Row().Style(s.NoShrink(true)).Children(func() {
				switch {
				case it.Avatar != nil:
					it.Avatar()
				case it.Icon != nil:
					ui.Icon(it.Icon).Style(s.FontSize(16))
				}
			})
			text := ui.Column().Style(s.Gap(1), s.Grow(1), s.Basis(0), s.MinWidth(0))
			if canCollapse {
				text.Style(s.Dynamic(func() s.Attr {
					if collapse() > 0 {
						return s.Overflow(s.Clip)
					}
					return s.Of()
				}), ui.LiveOpacity(func() float32 { return 1 - collapse() }))
			}
			text.Children(func() {
				ui.Text(it.Label).Style(s.SingleLine(true), s.When(active, s.FontWeight(500)))
				if it.Description != "" {
					ui.Text(it.Description).Style(s.SingleLine(true), s.FontSize(12), s.LineHeight(1.4), s.TextColor(tk.TextDescription))
				}
			})
			if it.Extra != "" {
				ui.Show(func() bool { return collapse() < 1 }, func() {
					ui.Text(it.Extra).Style(s.FontSize(12), s.TextColor(tk.TextDescription), s.NoShrink(true),
						ui.LiveOpacity(func() float32 { return 1 - collapse() }))
				})
			}
		})
		if canCollapse {
			railRow(row, lead, collapse, pad, p.RailWidth, cell.Size())
		}
		if p.OnSelect != nil {
			row.OnClick(func() { p.OnSelect(it.Key) })
		}
		if it.Actions != nil {
			hovered := ui.NewSignal(false)
			cell.OnHover(hovered.Set)
			ui.Show(func() bool { return it.ShowAction || hovered.Get() || cell.FocusWithin() }, func() {
				ui.Row().Style(s.Position(s.Absolute), s.Right(8), s.Top(0), s.Bottom(0), s.Gap(4), s.Align(s.Center)).Children(it.Actions)
			})
		}
	})
}

// railRow narrows each row toward a square centered in the rail.
func railRow(row, lead ui.Element, collapse func() float32, pad, rail float32, cellSize ui.Reader[ui.Size]) {
	rowSize, leadSize := row.Size(), lead.Size()
	// A list mounted already collapsed needs its square geometry before
	// the first layout publishes the row and icon sizes.
	_, initialHeight := row.MeasureWithin(1e30, 1e30)
	initialGlyph, _ := lead.MeasureWithin(1e30, 1e30)
	row.Style(s.Dynamic(func() s.Attr {
		k := collapse()
		if k == 0 {
			return s.Of()
		}
		sq, glyph, width := rowSize.Get().Height, leadSize.Get().Width, cellSize.Get().Width
		if sq == 0 {
			sq, glyph = initialHeight, initialGlyph
		}
		if width <= 0 && k < 1 {
			return s.Of()
		}
		padding := s.Padding(6, lerp(pad, 0, k), 6, lerp(pad, (sq-glyph)/2, k))
		railWidth := rail
		if railWidth <= 0 {
			if k == 1 {
				return s.Of(s.AlignSelf(s.Center), s.Width(sq), s.Gap(0), padding)
			}
			railWidth = width
		}
		return s.Of(s.AlignSelf(s.Start), s.Width(lerp(width, sq, k)), s.Gap(lerp(12, 0, k)),
			s.Margin(0, 0, 0, k*(railWidth-sq)/2), padding)
	}))
}
