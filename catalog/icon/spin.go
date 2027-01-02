package icon

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

func Spin() {
	ui.Row().Style(s.Gap(16)).Children(func() {
		display.Icon(lucide.LoaderCircle(), display.IconProps{Size: display.IconLarge, Spin: true})
		display.Icon(lucide.RefreshCw(), display.IconProps{Size: display.IconLarge, Spin: true})
	})
}
