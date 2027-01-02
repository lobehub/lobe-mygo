package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/surface"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type HeaderProps struct {
	// Logo builds the brand at the start, or in the middle of a mobile header.
	Logo func()
	// Nav builds the links after the logo, or the menu button first in a mobile header.
	Nav func()
	// Actions builds the buttons at the end, 8 DIPs apart.
	Actions func()
	// Mobile puts Nav first and lets Logo take the room left, with 12 DIPs of padding
	// instead of 24.
	Mobile bool
}

// Header is a site's 64 DIP top bar: logo, links and actions over a line.
func Header(p HeaderProps) ui.Element {
	tk := theme.TokensOf()
	pad := float32(24)
	if p.Mobile {
		pad = 12
	}
	root := ui.Row().Style(s.Height(64), s.Padding(0, pad, 0, pad), s.Align(s.Center), s.Justify(s.SpaceBetween), s.AlignSelf(s.Stretch), s.NoShrink(true), s.BorderColor(tk.BorderSecondary), s.BorderWidth(0, 0, 1, 0))
	(surface.Glass{Tint: tk.BgLayout, Opacity: 0.4}).Apply(root)
	slot := func(fn func()) {
		if fn != nil {
			fn()
		}
	}
	return root.Children(func() {
		if p.Mobile {
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() { slot(p.Nav) })
			ui.Row().Style(s.Align(s.Center), s.Grow(1), s.Basis(0), s.Overflow(s.Clip)).Children(func() { slot(p.Logo) })
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() { slot(p.Actions) })
			return
		}
		ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() { slot(p.Logo) })
		ui.Row().Style(s.Align(s.Center), s.Grow(1), s.Basis(0), s.MarginStart(48), s.Overflow(s.Clip)).Children(func() { slot(p.Nav) })
		ui.Row().Style(s.Align(s.Center), s.Grow(1), s.Basis(0), s.Justify(s.End), s.Gap(8)).Children(func() { slot(p.Actions) })
	})
}

type SideNavProps struct {
	// Avatar builds the account at the top.
	Avatar func()
	// TopActions builds the buttons under the avatar, 8 DIPs apart.
	TopActions func()
	// BottomActions builds the buttons at the bottom, 4 DIPs apart.
	BottomActions func()
}

// SideNav is an app's 58 DIP rail of icon buttons along the left edge, at least 640 DIPs tall.
func SideNav(p SideNavProps) ui.Element {
	tk := theme.TokensOf()
	return ui.Column().Style(s.Width(58), s.Height(s.Fill), s.MinHeight(640), s.AlignSelf(s.Stretch), s.NoShrink(true), s.Padding(12, 0, 12, 0), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Background(tk.BgContainer), s.BorderColor(tk.BorderSecondary), s.BorderWidth(0, 1, 0, 0)).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
			if p.Avatar != nil {
				p.Avatar()
			}
			ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				if p.TopActions != nil {
					p.TopActions()
				}
			})
		})
		ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			if p.BottomActions != nil {
				p.BottomActions()
			}
		})
	})
}
