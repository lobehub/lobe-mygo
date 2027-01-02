package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/examples/desktop/locales"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var workspaceStats = []struct {
	title text
	count string
	wide  bool
}{{locales.Messages.PanelProjects, "4", false}, {locales.Messages.PanelTasks, "86", false}, {locales.Messages.PanelDocs, "15.7K", true}}

func workspaceSwitcher(tk *theme.Tokens) {
	open := ui.NewSignal(false)
	t := ui.ButtonBase().Label(state.workspace).Style(style.Direction(style.Horizontal), style.Gap(8), style.Align(style.Center), style.Padding(2, 8, 2, 2), style.Radius(tk.BorderRadius), style.Cursor(style.CursorPointer), style.MinWidth(32), style.Shrink(1))
	t.Style(style.Hover(style.Background(tk.FillTertiary)))
	t.Children(func() {
		display.Avatar(state.workspace, display.AvatarProps{Size: 28, Shape: display.AvatarSquare})
		ui.Row().Style(style.Gap(4), style.Align(style.Center), style.MinWidth(0)).Children(func() {
			ui.Text(state.workspace).Style(style.FontWeight(500), style.TextColor(tk.Text), style.SingleLine(true))
			ui.Icon(lucide.ChevronDown()).Style(style.FontSize(14), style.TextColor(tk.TextDescription), style.NoShrink(true))
		})
	})
	t.OnClick(func() {
		open.Set(!open.Peek())
	})
	ui.PopoverBase(t, open, func(panel ui.Element) {
		panel.Role(ui.RoleDialog).Label(tr().PanelLabel()).Style(
			style.MinWidth(300), style.Radius(tk.BorderRadius), style.Background(tk.BgElevated),
			style.TextColor(tk.Text), motion.Popup(),
		)
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Children(func() {
			ui.Column().Style(style.Gap(2), style.Padding(0, 0, 4, 0)).Children(func() { workspacePanel(tk, open) })
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: -46, EdgeMargin: 8})
}

func workspacePanel(tk *theme.Tokens, open *ui.Signal[bool]) {
	ui.Row().Style(style.Padding(12), style.Gap(10), style.Align(style.Center)).Children(func() {
		display.Avatar(state.prefs.Name, display.AvatarProps{Size: 36, Shape: display.AvatarSquare, Background: tk.Fill})
		ui.Column().Children(func() {
			ui.Text(state.prefs.Name).Style(style.FontWeight(600), style.LineHeight(1.4))
			ui.Text("ada@acme.dev").Style(style.FontSize(12), style.LineHeight(1.4), style.TextColor(tk.TextSecondary))
		})
	})
	ui.Row().Style(style.Gap(4), style.Padding(0, 8, 0, 8), style.Margin(0, 0, 8, 0)).Children(func() {
		for _, s := range workspaceStats {
			card := ui.Column().Key(s.count).Style(style.Grow(1), style.Basis(0), style.Gap(2), style.Padding(6, 8), style.Radius(tk.BorderRadius), style.Background(tk.FillTertiary))
			if s.wide {
				card.Style(style.Grow(2))
			}
			card.Children(func() {
				ui.Text(s.count).Style(style.FontSize(16), style.FontWeight(600), style.LineHeight(1.2))
				ui.Text(s.title(tr())).Style(style.FontSize(12), style.LineHeight(1.2), style.TextColor(tk.TextDescription))
			})
		}
	})
	panelDivider(tk)
	for _, w := range workspaces {
		check := func() {}
		if w == state.workspace {
			check = func() {
				ui.Icon(lucide.Check()).Style(style.FontSize(16), style.TextColor(tk.TextSecondary))
			}
		}
		avatar := func() { display.Avatar(w, display.AvatarProps{Size: 16, Shape: display.AvatarSquare}) }
		panelRow(tk, w, avatar, check).Key(w).OnClick(func() {
			state.workspace = w
			open.Set(false)
			state.update()
		})
	}
	panelDivider(tk)
	icon := func(svg *ui.SVG) func() { return func() { ui.Icon(svg).Style(style.FontSize(16)) } }
	hotkey := func() { display.Hotkey("mod+,", display.HotkeyProps{}) }
	panelRow(tk, tr().RouteSettings(), icon(lucide.Settings2()), hotkey).OnClick(func() { open.Set(false); state.navigate(routeSettings) })
	panelRow(tk, tr().RouteDocs(), icon(lucide.BookOpen()), nil).OnClick(func() { open.Set(false); state.navigate(routeDocs) })
}

func panelDivider(tk *theme.Tokens) {
	ui.Box().Style(style.Height(1), style.Margin(4, 0), style.Background(tk.BorderSecondary))
}

func panelRow(tk *theme.Tokens, label string, lead, extra func()) ui.Element {
	row := ui.ButtonBase().Label(label).Style(style.Direction(style.Horizontal), style.MinHeight(32), style.Padding(6, 12), style.Margin(0, 4), style.Gap(12), style.Align(style.Center), style.Justify(style.Start), style.Radius(tk.BorderRadius), style.FontSize(14), style.TextColor(tk.Text), style.Cursor(style.CursorPointer))
	row.Style(style.Hover(style.Background(tk.FillTertiary)))
	row.Children(func() {
		ui.Row().Style(style.Width(16), style.Height(16), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(lead)
		ui.Text(label).Style(style.Grow(1), style.SingleLine(true))
		if extra != nil {
			ui.Row().Style(style.NoShrink(true), style.FontSize(12), style.TextColor(tk.TextDescription)).Children(extra)
		}
	})
	return row
}
