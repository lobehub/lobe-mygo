package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func tabItem(tk *theme.Tokens, r route, active, closable bool, activate, closeTab func()) ui.Element {
	title := r.label()
	row := ui.Row().Style(s.Height(26), s.Basis(200), s.Grow(0), s.Shrink(1), s.MinWidth(40), s.MaxWidth(200), s.Overflow(s.Clip), s.Radius(tk.BorderRadius), s.Align(s.Center))
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	switch {
	case active && tk.Dark:
		row.Style(s.MinWidth(150)).Style(s.Background(tk.FillSecondary)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.BorderSecondary, Inset: true}))
	case active:
		tk.Elevate(row.Style(s.MinWidth(150)).Style(s.Background(tk.BgElevated)), theme.BoxShadowTertiary)
	default:
		row.Style(s.Hover(s.Background(tk.FillQuaternary)))
	}
	row.Children(func() {
		b := ui.ButtonBase().Role(ui.RoleTab).AccessSelected(active).Label(title).
			Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Direction(s.Horizontal), s.Justify(s.Start), s.Align(s.Center), s.Gap(6), s.Padding(0, 6, 0, 8), s.Cursor(s.CursorPointer))
		b.Children(func() {
			ui.Icon(r.icon()).Style(s.FontSize(14), s.TextColor(tk.TextSecondary), s.NoShrink(true))
			ui.Text(title).Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.Text), s.SingleLine(true), s.Dynamic(func() s.Attr {
				if closable && hovered.Get() {
					return s.Margin(0, 17, 0, 0)
				}
				return s.Margin(0)
			}))
		})
		b.OnClick(activate)
		if !closable {
			return
		}
		action.ActionIcon(lucide.X(), action.ActionIconProps{Size: theme.Small, Title: tr().TitleBarCloseTab(title)}).
			Style(s.Position(s.Absolute), s.Right(3), s.Top(3), s.Width(20), s.Height(20), s.Radius(5),
				s.Opacity(func() float32 {
					if hovered.Get() {
						return 1
					}
					return 0
				}), s.FocusVisible(s.Opacity(1))).
			OnClick(closeTab)
	})
	return row
}
