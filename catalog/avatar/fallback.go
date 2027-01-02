package avatar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Fallback() {
	ui.Row().Style(s.Gap(12)).Children(func() {
		display.Avatar("Lobe", display.AvatarProps{Fallback: display.AvatarText})
		display.Avatar("AI", display.AvatarProps{Fallback: display.AvatarText, Background: s.Hex("#7858f9")})
		display.Avatar("🤯", display.AvatarProps{})
		display.Avatar("🦊", display.AvatarProps{Background: s.Hex("#fde68a")})
		display.Avatar("Lobe", display.AvatarProps{Fallback: display.AvatarText, Shape: display.AvatarCircle})
	})
}
