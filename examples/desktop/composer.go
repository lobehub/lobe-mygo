package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var sendGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 14 14"><path fill="currentColor" d="M.743 3.773c-.818-.555-.422-1.834.567-1.828l11.496.074a1 1 0 01.837 1.538l-6.189 9.689c-.532.833-1.822.47-1.842-.518L5.525 8.51a1 1 0 01.522-.9l1.263-.686a.808.808 0 00-.772-1.42l-1.263.686a1 1 0 01-1.039-.051L.743 3.773z"/></svg>`))

var (
	modelChoices = []overlay.MenuItem{{Key: "Acme Default", Label: "Acme Default"}, {Key: "Acme Fast", Label: "Acme Fast"}}
)

func composer() {
	tk := theme.TokensOf()
	card(tk)
}

func card(tk *theme.Tokens) {
	edge := tk.Fill
	if tk.Dark {
		edge = tk.FillSecondary
	}
	empty := func() bool { return strings.TrimSpace(state.draft.Get()) == "" }
	ui.Column().Style(s.Radius(20), s.BorderWidth(1), s.BorderColor(edge), s.Background(tk.BgElevated), s.ZIndex(1), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(0, 0, 0, 0.03)}, s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: s.RGBA(0, 0, 0, 0.04)})).
		Children(func() {
			// The borderless text area keeps a transparent 1 DIP border; the margin cancels it so the text
			// sits at lobe-chat's 12 DIP editor padding.
			ui.Box().Style(s.MinHeight(108), s.Margin(-1, -1, 0, -1)).Children(func() {
				field.TextArea(state.draft, field.TextAreaProps{
					Variant:     field.InputBorderless,
					Placeholder: tr().ComposerPlaceholder(),
					MinRows:     4,
					MaxRows:     12,
				}).Label(tr().ComposerPlaceholder()).Style(s.Padding(0)).Style(s.FontSize(14)).Style(s.LineHeight(1.4)).Style(s.LetterSpacing(0.28))
			})
			ui.Row().Style(s.Padding(4, 8, 8, 8), s.Gap(4), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					modeSelect(tk)
					plusButton(tk)
				})
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					modelChip(tk)
					sendButton(tk, empty)
				})
			})
		})
}

func chipLook(t ui.Element, tk *theme.Tokens, open func() bool, height, radius float32) {
	t.Style(s.Direction(s.Horizontal)).Style(s.Height(height)).Style(s.Padding(0, 8)).Style(s.Gap(6)).Style(s.Align(s.Center)).Style(s.Radius(radius)).Style(s.FontSize(12)).
		Style(s.TextColor(tk.TextSecondary)).Style(s.Cursor(s.CursorPointer))
	t.Style(s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
	t.Style(s.When(open, s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
}

func modeSelect(tk *theme.Tokens) {
	open := state.modeOpen
	m := tr()
	modes := []overlay.MenuItem{
		{Key: "agent", Label: m.ComposerModeAgent(), Icon: lucide.Infinity()},
		{Key: "task", Label: m.ComposerModeTask(), Icon: lucide.ListTodo()},
	}
	current := modes[0]
	if state.mode == "task" {
		current = modes[1]
	}
	overlay.DropdownMenu(open, overlay.DropdownMenuProps{Items: modes, OnChoose: func(key string) { state.mode = key; state.update() }}, func(t ui.Element) {
		chipLook(t.Label(m.ComposerMode()), tk, open.Get, 32, tk.BorderRadius)
		t.Children(func() {
			ui.Icon(current.Icon).Style(s.FontSize(14))
			ui.Text(current.Label)
			ui.Icon(lucide.ChevronDown()).Style(s.FontSize(12))
		})
	})
}

func plusButton(tk *theme.Tokens) {
	b := ui.ButtonBase().Label(tr().ComposerAttach()).Style(s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.Margin(0, 0, 0, 6), s.TextColor(tk.TextTertiary), s.Cursor(s.CursorPointer))
	b.Style(s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.TextSecondary)))
	b.Children(func() { ui.Icon(lucide.Plus()).Style(s.FontSize(18)) })
}

func modelChip(tk *theme.Tokens) {
	open := state.modelOpen
	overlay.DropdownMenu(open, overlay.DropdownMenuProps{Items: modelChoices, OnChoose: func(key string) { state.model = key; state.update() }}, func(t ui.Element) {
		chipLook(t.Label(tr().ComposerModel()), tk, open.Get, 28, tk.BorderRadiusSM)
		effort := func() s.Color {
			if open.Get() {
				return tk.TextSecondary
			}
			return tk.TextTertiary
		}
		t.Children(func() {
			ui.Text(state.model).Style(s.MaxWidth(200), s.SingleLine(true))
			ui.Text(tr().ComposerEffortHigh()).Style(s.TextColor(effort))
			ui.Icon(lucide.ChevronDown()).Style(s.FontSize(12))
		})
	})
}

func sendButton(tk *theme.Tokens, empty func() bool) {
	b := ui.ButtonBase().Label(tr().ComposerSend()).Disabled(empty).Style(
		s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
		s.Background(tk.Primary), s.TextColor(tk.BgLayout), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(tk.PrimaryHover)), s.Disabled(s.Opacity(0.5), s.Cursor(s.CursorNotAllowed)),
	)
	b.Children(func() { ui.Icon(sendGlyph).Style(s.FontSize(13)) })
	b.OnClick(func() {
		feedback.ShowToast(feedback.ToastProps{Title: tr().ComposerSent(), Description: state.draft.Peek(), Type: feedback.ToastSuccess})
		state.draft.Set("")
	})
}
