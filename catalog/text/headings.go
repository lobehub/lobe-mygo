package text

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Headings() {
	ui.Column().Style(s.Gap(4)).Children(func() {
		for h := 1; h <= 5; h++ {
			display.Text("h"+strconv.Itoa(h)+". Lobe UI", display.TextProps{Heading: h}).Key(h)
		}
	})
}
