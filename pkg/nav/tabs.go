package nav

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type TabsVariant int

const (
	TabsRounded TabsVariant = iota
	TabsSquare
	TabsPoint
)

type TabItem struct {
	// Label is the tab's text.
	Label string
	// Icon shows before the label.
	Icon *ui.SVG
	// Disabled dims the tab and keeps it from being chosen.
	Disabled bool
}

type TabsProps struct {
	// Items are the tabs, in order.
	Items []TabItem
	// Variant picks the look: Rounded slides a raised pill in a layout-colored track, Square
	// underlines the chosen tab in the primary color, Point puts a dot under it.
	Variant TabsVariant
	// Size sets the tab height (26, 32 or 36), padding and font size.
	Size theme.Size
	// Vertical stacks the tabs in a column beside the panel.
	Vertical bool
}

type tabsMatch struct{ selected *ui.Signal[int] }

var (
	tabSlide = 240 * time.Millisecond
	tabPress = ui.Animation{Duration: 120 * time.Millisecond, Ease: motion.EaseOut}
)

// Tabs shows p.Items as tabs with selected holding the chosen index, with an indicator that slides to
// the tab chosen, and the chosen tab's panel below them, or beside them when Vertical. panel builds
// the content of tab i; nil shows the tabs alone.
func Tabs(selected *ui.Signal[int], p TabsProps, panel func(i int)) ui.Element {
	tk := theme.TokensOf()
	height, padding, fontSize := float32(32), float32(12), float32(13)
	switch p.Size {
	case theme.Small:
		height, padding, fontSize = 26, 10, 12
	case theme.Large:
		height, padding, fontSize = 36, 16, 14
	}

	var root ui.Element
	if p.Vertical {
		root = ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Start))
	} else {
		root = ui.Column().Style(s.AlignSelf(s.Stretch))
	}
	slide := ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: tabSlide, Ease: motion.EaseOut},
		Match:     tabsMatch{selected}, Position: true, Size: true,
	})
	root.Children(func() {
		tabs := ui.TabsBase(selected)
		list := tabs.List.Style(s.Gap(2))
		if p.Vertical {
			list.Style(s.Direction(s.Vertical)).Style(s.Align(s.Stretch))
		} else {
			list.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Style(s.AlignSelf(s.Start))
		}
		switch p.Variant {
		case TabsRounded:
			list.Style(s.Padding(3)).Style(s.Gap(4)).Style(s.Radius(tk.BorderRadiusLG)).Style(s.Background(tk.BgLayout))
			if p.Vertical {
				list.Style(s.AlignSelf(s.Stretch))
			}
		case TabsSquare:
			list.Style(s.Gap(16))
			if p.Vertical {
				list.Style(s.Shadow(s.BoxShadow{X: -1, Y: 0, Blur: 0, Spread: 0, Color: tk.BorderSecondary, Inset: true}))
			} else {
				list.Style(s.Shadow(s.BoxShadow{X: 0, Y: -1, Blur: 0, Spread: 0, Color: tk.BorderSecondary, Inset: true}))
			}
		}
		list.Children(func() {
			for i, it := range p.Items {
				tab := tabs.Tab().Disabled(it.Disabled).Style(s.Gap(6)).Style(s.Align(s.Center)).Style(s.Justify(s.Center)).
					Style(s.FontSize(fontSize)).Style(s.FontWeight(500)).Style(s.NoShrink(true)).Style(ui.Animate(&ui.Transition{Animation: tabPress, Pose: true, Colors: true}))
				switch p.Variant {
				case TabsSquare:
					tab.Style(s.Padding(8, 0))
				case TabsPoint:
					tab.Style(s.Padding(8, padding, 14, padding)).Style(s.Radius(tk.BorderRadius))
				default:
					tab.Style(s.Height(height)).Style(s.Padding(0, padding)).Style(s.Radius(tk.BorderRadius))
				}
				if it.Disabled {
					tab.Style(s.TextColor(tk.TextDisabled), s.Cursor(s.CursorNotAllowed))
				} else {
					tab.Style(s.TextColor(tk.TextSecondary), s.Checked(s.TextColor(tk.Primary)),
						s.Hover(s.TextColor(tk.Text)), s.Pressed(s.Scale(0.98)), s.Cursor(s.CursorPointer))
				}
				tab.Children(func() {
					ui.Show(func() bool { return i == selected.Get() }, func() {
						tabIndicator(tk, p.Variant, p.Vertical, slide)
					})
					if it.Icon != nil {
						ui.Icon(it.Icon).Style(s.FontSize(fontSize + 2))
					}
					ui.Text(it.Label).Style(s.SingleLine(true))
				})
			}
		})
		if panel != nil {
			ui.DynamicOn(selected.Get, func(i int) {
				if i < 0 || i >= len(p.Items) {
					return
				}
				body := ui.Column().Style(s.Grow(1), s.MinWidth(0))
				if p.Vertical {
					body.Style(s.Padding(0, 0, 0, 12))
				} else {
					body.Style(s.Padding(12, 0, 0, 0))
				}
				body.Children(func() { panel(i) })
			})
		}
	})
	return root
}

func tabIndicator(tk *theme.Tokens, v TabsVariant, vertical bool, slide s.Attr) {
	ind := ui.Box().Style(s.Position(s.Absolute), s.ZIndex(-1)).IgnoreInput(true).Style(slide)
	switch v {
	case TabsSquare:
		ind.Style(s.Background(tk.Primary))
		if vertical {
			ind.Style(s.Top(0), s.Bottom(0), s.Right(0), s.Width(2))
		} else {
			ind.Style(s.Left(0), s.Right(0), s.Bottom(0), s.Height(2))
		}
	case TabsPoint:
		ind.Style(s.Width(5), s.Height(5)).Style(s.Radius(2.5)).Style(s.Background(tk.Primary)).Style(s.Bottom(6), s.Left(s.Percent(50)), s.Margin(0, 0, 0, -2.5))
	default:
		ind.Style(s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(tk.BorderRadius), s.Background(tk.BgElevated))
		tk.Elevate(ind, theme.BoxShadowTertiary)
	}
}
