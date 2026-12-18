package feedback

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type BadgeStatus int

const (
	BadgeDefault BadgeStatus = iota
	BadgeSuccess
	BadgeProcessing
	BadgeError
	BadgeWarning
)

type BadgeProps struct {
	// Count shows on the top right corner of the content; zero hides it unless ShowZero.
	Count int
	// OverflowCount caps the count shown, as "99+": 99 when zero.
	OverflowCount int
	// ShowZero shows a count of zero.
	ShowZero bool
	// Dot shows an 8 DIP dot instead of the count.
	Dot bool
	// Small makes the count 14 DIPs tall instead of 18.
	Small bool
	// Color fills the count or the dot: the error color when unset.
	Color style.Color
	// Status colors the status dot shown when the badge has no content; Processing pulses.
	Status BadgeStatus
	// Text shows beside the status dot.
	Text string
}

var badgePulse = 1200 * time.Millisecond

// Badge shows a count or a dot on the top right corner of what content builds, or, without
// content, a status dot beside p.Text.
func Badge(p BadgeProps, content func()) ui.Element {
	tk := theme.TokensOf()
	if content == nil {
		return badgeStatus(tk, p)
	}
	root := ui.Box().Style(style.AlignSelf(style.Start), style.NoShrink(true))
	root.Children(func() {
		content()
		max := p.OverflowCount
		if max <= 0 {
			max = 99
		}
		if !p.Dot && p.Count == 0 && !p.ShowZero {
			return
		}
		bg := p.Color
		if bg == (style.Color{}) {
			bg = tk.Error
		}
		pill := ui.Row().Style(style.Position(style.Absolute), style.Top(0), style.Right(0), style.Background(bg), style.Align(style.Center), style.Justify(style.Center)).Style(style.TranslatePercent(50, -50)).IgnoreInput(true)
		if p.Dot {
			pill.Style(style.Width(8), style.Height(8)).Style(style.Radius(4))
			return
		}
		h := float32(18)
		if p.Small {
			h = 14
		}
		text := strconv.Itoa(p.Count)
		if p.Count > max {
			text = strconv.Itoa(max) + "+"
		}
		pill.Style(style.Height(h)).Style(style.MinWidth(h)).Style(style.Padding(0, 5)).Style(style.Radius(h / 2)).Style(style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1.5, Color: tk.BgContainer})).
			Style(style.TextColor(style.RGB(255, 255, 255))).Style(style.FontSize(11)).Style(style.FontWeight(500)).Style(style.Font("monospace")).Style(style.FontFeatures("tnum"))
		pill.Children(func() { ui.Text(text).Style(style.SingleLine(true), style.LineHeight(1)) })
	})
	return root
}

func badgeStatus(tk *theme.Tokens, p BadgeProps) ui.Element {
	color := p.Color
	if color == (style.Color{}) {
		color = map[BadgeStatus]style.Color{
			BadgeDefault: tk.TextQuaternary, BadgeSuccess: tk.Success, BadgeProcessing: tk.Info,
			BadgeError: tk.Error, BadgeWarning: tk.Warning,
		}[p.Status]
	}
	root := ui.Row().Style(style.Gap(8), style.Align(style.Center), style.AlignSelf(style.Start))
	root.Children(func() {
		dot := ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(color), style.NoShrink(true))
		if p.Status == BadgeProcessing {
			phase := ui.Loop(badgePulse, ui.EaseOut)
			dot.Children(func() {
				ui.Box().Style(style.Position(style.Absolute), style.Left(-1), style.Top(-1), style.Width(8), style.Height(8), style.Radius(4), style.BorderWidth(1), style.BorderColor(color), style.Opacity(func() float32 { return 1 - phase.Get() }), style.Scale(func() float32 { return 1 + 1.4*phase.Get() }))
			})
		}
		if p.Text != "" {
			ui.Text(p.Text).Style(style.TextColor(tk.Text))
		}
	})
	return root
}
