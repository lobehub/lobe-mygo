package avatar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Basic() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		for _, name := range []string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Lobe", "Claude"} {
			display.Avatar(name, display.AvatarProps{}).Key(name)
		}
	})
}
