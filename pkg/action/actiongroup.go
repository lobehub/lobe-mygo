package action

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/internal/surface"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ActionGroupItem struct {
	// Key is passed to OnChoose when the icon is clicked.
	Key string
	// Icon is the button's glyph; Label names it and shows as its tooltip.
	Icon  *ui.SVG
	Label string
	// Danger colors the glyph with the error color.
	Danger bool
	// Disabled keeps the icon from being clicked.
	Disabled bool
}

type ActionIconGroupVariant int

const (
	GroupFilled ActionIconGroupVariant = iota
	GroupOutlined
	GroupBorderless
)

type ActionIconGroupProps struct {
	// Items are the icons, in order.
	Items []ActionGroupItem
	// Menu, if set, adds a More icon at the end that opens a menu of these items.
	Menu []overlay.MenuItem
	// OnChoose receives the key of the icon or menu item clicked.
	OnChoose func(key string)
	// Variant picks the group's surface: Filled tints it, Outlined borders it on the container
	// color, Borderless shows a fill only under the pointer.
	Variant ActionIconGroupVariant
	// Size sets the icons' size, as ActionIcon's.
	Size theme.Size
	// Vertical stacks the icons in a column.
	Vertical bool
	// Disabled dims the group and keeps its icons and menu from being used.
	Disabled bool
	// Shadow lifts the group with a soft layered shadow in the border colors.
	Shadow bool
	// Glass blurs the backdrop through the group's shared translucent surface.
	Glass bool
}

// ActionIconGroup shows icon buttons on one surface, with an optional More menu.
func ActionIconGroup(p ActionIconGroupProps) ui.Element {
	tk := theme.TokensOf()
	root := ui.Row().Style(s.Padding(2), s.Radius(tk.BorderRadius), s.Align(s.Center), s.AlignSelf(s.Start), buttonTransition)
	if p.Vertical {
		root.Style(s.Direction(s.Vertical))
	}
	switch p.Variant {
	case GroupOutlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
	case GroupBorderless:
		root.Style(s.Hover(s.Background(tk.FillTertiary)))
	default:
		root.Style(s.Background(tk.FillTertiary))
	}
	if p.Glass {
		glass := surface.Glass{Tint: tk.BgLayout}
		switch p.Variant {
		case GroupOutlined:
			glass.Tint = tk.BgContainer
		case GroupBorderless:
			glass.Hover = layer(tk.BgLayout, tk.FillTertiary)
		}
		glass.Apply(root)
	}
	if p.Disabled {
		root.Style(s.Opacity(0.5), s.Cursor(s.CursorNotAllowed))
	}
	if p.Shadow {
		root.Style(s.Shadow(
			s.BoxShadow{Y: 1, Spread: -1, Color: tk.Border},
			s.BoxShadow{Y: 1, Blur: 2, Spread: -0.5, Color: tk.Border},
			s.BoxShadow{Y: 2, Blur: 2, Spread: -1, Color: tk.BorderSecondary},
			s.BoxShadow{Y: 3, Blur: 6, Spread: -4, Color: tk.BorderSecondary},
		))
	}
	root.Children(func() {
		for _, it := range p.Items {
			ip := ActionIconProps{Size: p.Size, Danger: it.Danger, Title: it.Label}
			b := ActionIcon(it.Icon, ip).Key(it.Key).Disabled(p.Disabled || it.Disabled)
			if p.OnChoose != nil {
				b.OnClick(func() { p.OnChoose(it.Key) })
			}
		}
		if len(p.Menu) > 0 {
			open := ui.NewSignal(false)
			overlay.DropdownMenu(open, overlay.DropdownMenuProps{Items: p.Menu, OnChoose: p.OnChoose}, func(t ui.Element) {
				StyleActionIcon(t.Disabled(p.Disabled), lucide.Ellipsis(), ActionIconProps{Size: p.Size, Title: l10n.Text("more")})
			})
		}
	})
	return root
}
