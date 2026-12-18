package overlay

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type MenuItem struct {
	// Key is passed to OnChoose when the item is chosen.
	Key string
	// Label is the item's text.
	Label string
	// Icon shows before the label.
	Icon *ui.SVG
	// Hotkey shows a key combination in a key cap at the end of the row, written as display.Hotkey
	// takes it, as "mod+d"; it does not bind the keys.
	Hotkey string
	// Extra shows text at the end of the row, after the label.
	Extra string
	// Danger colors the item with the error color.
	Danger bool
	// Disabled dims the item and keeps it from being chosen.
	Disabled bool
	// Divider makes the item a line between groups; its other fields are ignored.
	Divider bool
}

type DropdownMenuProps struct {
	Items    []MenuItem
	OnChoose func(key string)
}

var menuItemTransition = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut},
	Colors:    true,
})

// DropdownMenu shows a menu of p.Items below a trigger. It updates open
// when the trigger opens the menu or the menu is dismissed.
func DropdownMenu(open *ui.Signal[bool], p DropdownMenuProps, trigger func(t ui.Element)) {
	tk := theme.TokensOf()
	m := ui.MenuBase(open)
	trigger(m.Trigger)
	m.Popup(func(panel ui.Element) {
		menuPanel(tk, panel, m, p)
	}, ui.Placement{Offset: 6})
}

// ContextMenu gives target a menu of p.Items opened by a secondary click
// or the context menu shortcut.
func ContextMenu(target ui.Element, p DropdownMenuProps) {
	tk := theme.TokensOf()
	m := ui.ContextMenuBase(target, ui.NewSignal(false))
	m.Popup(func(panel ui.Element) {
		menuPanel(tk, panel, m, p)
	})
}

func menuPanel(tk *theme.Tokens, panel ui.Element, m *ui.MenuParts, p DropdownMenuProps) {
	panel.Style(s.Padding(4), s.Radius(tk.BorderRadius), s.MinWidth(220),
		s.Background(tk.BgElevated), motion.Popup())
	tk.Elevate(panel, theme.BoxShadowSecondary)
	panel.Children(func() {
		for i, it := range p.Items {
			if it.Divider {
				m.Separator().Key(i).Style(s.Height(1), s.Margin(4, 0), s.AlignSelf(s.Stretch), s.Background(tk.Border))
				continue
			}
			item := menuItem(tk, m, it)
			if p.OnChoose != nil {
				item.OnClick(func() { p.OnChoose(it.Key) })
			}
		}
	})
}

func menuItem(tk *theme.Tokens, m *ui.MenuParts, it MenuItem) ui.Element {
	item := m.Item().Disabled(it.Disabled).Style(
		s.Padding(6, 12), s.MinHeight(32), s.Radius(tk.BorderRadiusSM), s.AlignSelf(s.Stretch),
		s.FontSize(14), menuItemTransition)
	fg, icon, highlight := tk.Text, tk.TextSecondary, tk.FillTertiary
	if it.Danger {
		fg, icon, highlight = tk.Error, tk.Error, tk.ErrorBg
	}
	if it.Disabled {
		fg, icon = tk.TextDisabled, tk.TextDisabled
		item.Style(s.Opacity(0.5))
	} else {
		item.Style(s.Focused(s.Background(highlight)), s.Pressed(s.Background(tk.FillSecondary)))
	}
	item.Style(s.TextColor(fg))
	item.Children(func() {
		ui.Row().Style(s.Grow(1)).Children(func() {
			if it.Icon != nil {
				ui.Icon(it.Icon).Style(s.FontSize(14), s.TextColor(icon), s.Margin(0, 12, 0, 0))
			}
			ui.Text(it.Label).Style(s.Grow(1), s.SingleLine(true))
			if it.Extra != "" {
				ui.Text(it.Extra).Style(s.Font("monospace"), s.FontSize(12), s.TextColor(tk.TextTertiary), s.Padding(0, 0, 0, 16), s.SingleLine(true))
			}
			if it.Hotkey != "" {
				// Keep the cap's inset aligned with the leading icon.
				display.Hotkey(it.Hotkey, display.HotkeyProps{Compact: true}).Style(s.Margin(-2, -7, -2, 16))
			}
		})
	})
	return item
}
