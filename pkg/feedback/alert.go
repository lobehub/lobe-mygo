package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/internal/surface"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type AlertType int

const (
	Info AlertType = iota
	Success
	Warning
	Error
	Secondary
)

type AlertVariant int

const (
	Soft AlertVariant = iota
	Outlined
	Plain
)

type AlertProps struct {
	// Type picks the color and icon.
	Type AlertType
	// Variant picks the surface: Soft tints it with the type's color, Outlined draws a border,
	// Plain shows no surface.
	Variant AlertVariant
	// Description shows under the title in secondary text, and makes the alert roomier.
	Description string
	// NoIcon hides the type's icon.
	NoIcon bool
	// Closed, if set, shows a close button, which sets Closed to true; the alert shows nothing
	// while it is true.
	Closed *ui.Signal[bool]
	// Selectable lets people select and copy the title and description, for a message they may
	// pass on, such as an error's details.
	Selectable bool
	// Glass blurs the backdrop through a translucent surface.
	Glass bool
}

var closeTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut}, Colors: true, Pose: true})

// Alert shows a message with the icon and color of its type.
func Alert(title string, p AlertProps) ui.Element {
	tk := theme.TokensOf()
	accent, icon, share, ring := alertTone(tk, p.Type)
	detailed := p.Description != ""

	root := ui.Row().Style(s.Gap(10), s.AlignSelf(s.Stretch), s.Align(s.Start), s.Radius(tk.BorderRadius), s.FontSize(14), s.TextColor(tk.Text)).Style(motion.Collapse())
	switch {
	case p.Variant == Plain:
		root.Style(s.Padding(2, 0))
	case detailed:
		root.Style(s.Padding(12, 14))
	default:
		root.Style(s.Padding(10, 12))
	}
	tint := tk.BgLayout
	switch p.Variant {
	case Soft:
		tint = theme.Mix(tk.BgContainer, accent, share)
		root.Style(s.Background(tint)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: accent.Alpha(ring), Inset: true}))
	case Outlined:
		root.Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.BorderSecondary, Inset: true}))
	}
	if p.Glass {
		surface.Glass{Tint: tint}.Apply(root)
	}

	if p.Closed != nil {
		root.Hidden(p.Closed.Get)
	}
	root.Children(func() {
		if !p.NoIcon {
			glyph := float32(16)
			if detailed {
				glyph = 18
			}
			ui.Row().Style(s.Height(20), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Icon(icon()).Style(s.FontSize(glyph), s.TextColor(accent))
			})
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			heading := ui.Text(title).Style(s.FontWeight(500), s.LineHeight(20.0/14))
			if p.Selectable {
				heading.Selectable()
			}
			if detailed {
				description := ui.Text(p.Description).Style(s.FontSize(13), s.LineHeight(20.0/13), s.TextColor(tk.TextSecondary))
				if p.Selectable {
					description.Selectable()
				}
			}
		})
		if p.Closed != nil {
			closeButton(tk).OnClick(func() { p.Closed.Set(true) })
		}
	})
	return root
}

func alertTone(tk *theme.Tokens, t AlertType) (accent s.Color, icon func() *ui.SVG, share, ring float32) {
	switch t {
	case Success:
		return tk.Success, lucide.CircleCheck, 0.05, 0.14
	case Warning:
		return tk.Warning, lucide.TriangleAlert, 0.05, 0.14
	case Error:
		return tk.Error, lucide.CircleX, 0.05, 0.14
	case Secondary:
		return tk.TextSecondary, lucide.TriangleAlert, 0.04, 0.12
	}
	return tk.Info, lucide.Info, 0.05, 0.14
}

func closeButton(tk *theme.Tokens) ui.Element {
	b := ui.ButtonBase().Label(l10n.Text("close")).Style(s.Width(32), s.Height(32), s.Radius(tk.BorderRadiusSM), s.Margin(-6, -4, -6, 0), s.NoShrink(true), s.Cursor(s.CursorPointer)).Style(closeTransition)
	b.Style(s.TextColor(tk.TextTertiary), s.Hover(s.Background(tk.FillTertiary), s.TextColor(tk.Text)),
		s.Pressed(s.Scale(0.96)))
	b.Children(func() { ui.Icon(lucide.X()).Style(s.FontSize(16)) })
	return b
}
