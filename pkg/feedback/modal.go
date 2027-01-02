package feedback

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ModalProps struct {
	// Title shows in the header; without one, the content starts at the top.
	Title string
	// Width is the panel's width, 520 DIPs when zero, and at most the window's less 32.
	Width float32
	// OkText labels the primary button, "OK" when empty.
	OkText string
	// CancelText labels the other button, "Cancel" when empty.
	CancelText string
	// NoFooter hides both buttons.
	NoFooter bool
	// OnConfirm runs when OK is clicked. It may close the modal by clearing open.
	OnConfirm func()
}

var dialogCloseTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.SoftEase}, Colors: true})

// Modal shows content in a dialog over the window. Cancel, the close button,
// Escape and a click on the backdrop close it.
func Modal(open *ui.Signal[bool], p ModalProps, content func()) {
	tk := theme.TokensOf()
	present(open, tk.BgContainer.Alpha(0.6), func(backdrop, panel ui.Element) {
		backdrop.Style(style.Padding(32, 16))
		width := p.Width
		if width == 0 {
			width = 520
		}
		panel.Style(style.Width(width), style.MaxWidth(style.Percent(100)), style.MaxHeight(style.Percent(100)),
			style.Radius(12), style.Overflow(style.Clip), style.Background(tk.BgElevated),
			style.TextColor(tk.Text), style.FontSize(tk.FontSize), motion.Modal())
		tk.Elevate(panel, theme.BoxShadow)
		panel.Children(func() {
			if p.Title != "" {
				ui.Row().Style(style.MinHeight(48), style.Padding(8, 56, 8, 16)).Children(func() {
					ui.Text(p.Title).Style(style.FontSize(14), style.FontWeight(600))
				})
			}
			ui.ScrollView().Style(style.Shrink(1)).Children(func() {
				col := ui.Column().Style(style.Padding(0, 16, 16, 16))
				if p.Title == "" {
					col.Style(style.Padding(16))
				}
				col.Children(content)
			})
			if !p.NoFooter {
				ui.Row().Style(style.Gap(8), style.Padding(12, 16), style.Justify(style.End)).Children(func() {
					action.Button(textOr(p.CancelText, l10n.Text("cancel")), action.ButtonProps{}).
						OnClick(func() { open.Set(false) })
					action.Button(textOr(p.OkText, l10n.Text("ok")), action.ButtonProps{Variant: action.Primary}).
						OnClick(p.OnConfirm)
				})
			}
			dialogClose(tk, 18).Style(style.Position(style.Absolute), style.Top(8), style.Right(12), style.Radius(12)).OnClick(func() {
				open.Set(false)
			})
		})
	})
}

func dialogClose(tk *theme.Tokens, glyph float32) ui.Element {
	b := ui.ButtonBase().Label(l10n.Text("close")).Style(style.Width(32), style.Height(32), style.Radius(8), style.Cursor(style.CursorPointer)).Style(dialogCloseTransition)
	b.Style(style.TextColor(tk.TextTertiary), style.Hover(style.Background(tk.FillSecondary), style.TextColor(tk.Text)))
	b.Children(func() { ui.Icon(lucide.X()).Style(style.FontSize(glyph)) })
	return b
}

func textOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
