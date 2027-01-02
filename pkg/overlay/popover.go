package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type PopoverProps struct {
	// Placement is the side of the anchor the panel shows on, centered along it.
	Placement Placement
	// Style adds attributes to the mounted panel.
	Style s.Attr
}

// Popover shows content in a panel by anchor. Clicking anchor toggles it,
// and a press outside the panel or Escape closes it.
func Popover(anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) {
	anchor.OnClick(func() { open.Set(!open.Peek()) })
	tk := theme.TokensOf()
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(s.Padding(12), s.Radius(tk.BorderRadius), s.MinWidth(120),
			s.Background(tk.BgElevated), s.TextColor(tk.Text), s.FontSize(tk.FontSize),
			motion.Popup(p.Placement.side()))
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Style(p.Style)
		panel.Children(content)
	}, p.Placement.anchored(6))
}
