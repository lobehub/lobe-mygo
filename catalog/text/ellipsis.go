package text

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

const paragraph = "Lobe UI is an open-source UI component library dedicated to building AIGC web applications. It inherits the design of LobeHub and keeps the components small, quiet and fast."

func Ellipsis() {
	ui.Column().Style(s.Gap(16), s.Width(360)).Children(func() {
		display.Text(paragraph, display.TextProps{Rows: 1}).Key(1)
		display.Text(paragraph, display.TextProps{Rows: 2, Type: display.TextSecondary}).Key(2)
	})
}
