package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Sizes() {
	for _, round := range []bool{false, true} {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			display.Tag("Small", display.TagProps{Size: theme.Small, Round: round, Color: display.TagGeekblue})
			display.Tag("Middle", display.TagProps{Size: theme.Middle, Round: round, Color: display.TagGeekblue})
			display.Tag("Large", display.TagProps{Size: theme.Large, Round: round, Color: display.TagGeekblue})
		})
	}
}
