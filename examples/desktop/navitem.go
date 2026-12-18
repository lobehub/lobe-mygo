package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type navItemProps struct {
	label  string
	icon   *ui.SVG
	avatar func()
	active bool
}

func navItem(tk *theme.Tokens, p navItemProps) ui.Element {
	row := ui.ButtonBase().Label(p.label).Style(s.Direction(s.Horizontal), s.Height(36), s.Padding(0, 4, 0, 4), s.Gap(8), s.Align(s.Center), s.Justify(s.Start), s.Radius(tk.BorderRadius), s.Cursor(s.CursorPointer))
	text, glyph := tk.TextSecondary, tk.TextDescription
	if p.active {
		text, glyph = tk.Text, tk.Text
		row.Style(s.Background(tk.FillTertiary), s.Hover(s.Background(tk.FillSecondary)))
	} else {
		row.Style(s.Hover(s.Background(tk.FillTertiary)))
	}
	row.Children(func() {
		ui.Row().Style(s.Width(28), s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.TextColor(glyph)).Children(func() {
			switch {
			case p.avatar != nil:
				p.avatar()
			case p.icon != nil:
				ui.Icon(p.icon).Style(s.FontSize(18))
			}
		})
		ui.Text(p.label).Style(s.TextColor(text), s.SingleLine(true))
	})
	return row
}
