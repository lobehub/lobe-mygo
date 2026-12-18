package nav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type BurgerProps struct {
	// Items are the menu's rows, as List's: Key, Label, Icon, Disabled and Divider.
	Items []display.ListItem
	// Active is the Key of the page shown, its row filled.
	Active string
	// OnSelect gets the Key of the row clicked; the menu closes after.
	OnSelect func(key string)
	// Fullscreen covers the whole window with a header of its own and large rows without
	// icons, as a mobile site's menu, instead of a drawer under the app's header.
	Fullscreen bool
	// HeaderHeight is the height of the app's header the drawer opens under, or of the
	// fullscreen menu's own: 64 DIPs when zero.
	HeaderHeight float32
	// Footer builds actions at the bottom of the fullscreen menu, as Sign in.
	Footer func()
	// Size and Variant style the toggle, as ActionIcon's.
	Size    theme.Size
	Variant action.ActionIconVariant
}

// Burger is a mobile header's menu button: it opens a drawer of rows from the top while opened
// is true and turns into a close button.
func Burger(opened *ui.Signal[bool], p BurgerProps) ui.Element {
	tk := theme.TokensOf()
	header := p.HeaderHeight
	if header <= 0 {
		header = 64
	}
	openLabel, closeLabel := l10n.Text("menuOpen"), l10n.Text("menuClose")
	toggle := action.ActionIcon(lucide.Menu(), action.ActionIconProps{Size: p.Size, Variant: p.Variant})
	toggle.Label(func() string {
		if opened.Get() {
			return closeLabel
		}
		return openLabel
	}).OnClick(func() { opened.Set(!opened.Peek()) })
	burgerPanel(tk, opened, header, p)
	return toggle
}

func burgerRow(tk *theme.Tokens, it display.ListItem, current, large bool) ui.Element {
	b := ui.ButtonBase().Label(it.Label).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.AlignSelf(s.Stretch), s.Cursor(s.CursorPointer)).Disabled(it.Disabled)
	if it.Disabled {
		b.Style(ui.LiveOpacity(0.5)).Style(s.Cursor(s.CursorNotAllowed))
	}
	if large {
		fg := tk.TextQuaternary
		if current {
			fg = tk.Text
		}
		b.Style(s.MinHeight(48), s.Padding(0, 8), s.Radius(12), s.FontSize(32),
			s.FontWeight(600), s.LineHeight(1.15), s.TextColor(fg))
		if !it.Disabled && !current {
			b.Style(s.Hover(s.Background(tk.FillTertiary), s.TextColor(tk.Text)))
		}
		return b.Children(func() { ui.Text(it.Label) })
	}
	b.Style(s.Height(52), s.Gap(14), s.Padding(0, 16), s.Radius(999), s.FontSize(17), s.TextColor(tk.Text))
	if current {
		b.Style(s.Background(tk.Text), s.TextColor(tk.BgContainer), s.FontWeight(600))
	} else if !it.Disabled {
		b.Style(s.Hover(s.Background(tk.FillTertiary)))
	}
	return b.Children(func() {
		if it.Icon != nil {
			ui.Icon(it.Icon).Style(s.FontSize(20))
		}
		ui.Text(it.Label).Style(s.SingleLine(true))
	})
}

func burgerPanel(tk *theme.Tokens, shown *ui.Signal[bool], header float32, p BurgerProps) {
	top := header
	if p.Fullscreen {
		top = 0
	}
	ui.Show(shown.Get, func() {
		ui.Overlay(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(top), s.Bottom(0),
				s.Background(tk.BgMask), motion.Backdrop())
			frame := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(top), s.Bottom(0), s.Overflow(s.Clip))
			frame.Children(func() {
				panel := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tk.BgContainer),
					s.TextColor(tk.Text), motion.Drawer(motion.Top))
				panel.OverlayShortcut(0, ui.KeyEscape, func() { shown.Set(false) })
				if !p.Fullscreen {
					panel.Style(s.Padding(8, 12))
				}
				panel.Children(func() { burgerContent(tk, shown, header, p) })
			})
		})
	})
}

func burgerContent(tk *theme.Tokens, opened *ui.Signal[bool], header float32, p BurgerProps) {
	if p.Fullscreen {
		ui.Row().Style(s.Height(header), s.Padding(0, 12, 0, 12), s.Align(s.Center), s.Justify(s.End), s.NoShrink(true)).Children(func() {
			action.ActionIcon(lucide.X(), action.ActionIconProps{Size: p.Size}).Label(l10n.Text("menuClose")).
				OnClick(func() { opened.Set(false) })
		})
	}
	for i, it := range p.Items {
		if it.Divider {
			if !p.Fullscreen {
				ui.Box().Key(i).Style(s.Height(1), s.Margin(4, 16), s.AlignSelf(s.Stretch), s.Background(tk.Split))
			}
			continue
		}
		burgerRow(tk, it, it.Key == p.Active, p.Fullscreen).OnClick(func() {
			if p.OnSelect != nil {
				p.OnSelect(it.Key)
			}
			opened.Set(false)
		})
	}
	if p.Fullscreen && p.Footer != nil {
		ui.Spacer()
		ui.Row().Style(s.Padding(20), s.Gap(8)).Children(p.Footer)
	}
}
