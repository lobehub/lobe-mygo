package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type GuideCardProps struct {
	// Title and Desc are what the card says, the title bold above the description.
	Title, Desc string
	// Cover is a picture across the top of the card, CoverWidth wide (the card's width when
	// zero) and CoverHeight tall (its own height when zero).
	Cover                   ui.ImageSource
	CoverWidth, CoverHeight float32
	// Variant picks the surface: Filled is a soft gradient, Outlined a border, Borderless none.
	Variant BlockVariant
	// Shadow lifts the card with a soft shadow.
	Shadow bool
	// NoClose leaves out the close button.
	NoClose bool
	// OnClose runs when the close button hides the card.
	OnClose func()
}

// GuideCard is a dismissible tip, as a feature's introduction: a cover, a title and a
// description; the close button hides it for good.
func GuideCard(p GuideCardProps) ui.Element {
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Radius(tk.BorderRadiusLG), s.Overflow(s.Clip))
	switch p.Variant {
	case BlockOutlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary)).Style(s.Background(tk.BgContainer))
	case BlockBorderless:
	default:
		root.Style(s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			from, to := tk.FillQuaternary, tk.FillTertiary
			if tk.Dark {
				from, to = to, from
			}
			return ui.GradientFill(ui.LinearGradient{From: from, To: to, Angle: 180})
		}))
	}
	if p.Shadow {
		tk.Elevate(root, theme.BoxShadowSecondary)
	}
	return root.Children(func() {
		if p.Cover != nil {
			img := ui.Image(func() ui.ImageSource { return p.Cover }).Fit(ui.Cover).Style(s.AlignSelf(s.Center))
			if p.CoverWidth > 0 {
				img.Style(s.Width(p.CoverWidth))
			} else {
				img.Style(s.Width(s.Fill), s.AlignSelf(s.Stretch))
			}
			if p.CoverHeight > 0 {
				img.Style(s.Height(p.CoverHeight))
			}
		}
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			if p.Title != "" {
				ui.Text(p.Title).Style(s.FontSize(16), s.FontWeight(700))
			}
			if p.Desc != "" {
				ui.Text(p.Desc).Style(s.TextColor(tk.TextDescription))
			}
		})
		if !p.NoClose {
			action.ActionIcon(lucide.X(), action.ActionIconProps{Size: theme.Small}).Label(l10n.Text("close")).
				Style(s.Position(s.Absolute), s.Top(8), s.Right(8)).OnClick(func() {
				root.Hidden(true)
				if p.OnClose != nil {
					p.OnClose()
				}
			})
		}
	})
}
