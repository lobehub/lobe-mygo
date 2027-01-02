package skeleton

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Animation() {
	ui.Column().Style(s.Gap(20), s.Width(480)).Children(func() {
		for _, a := range []struct {
			name string
			anim display.SkeletonAnimation
		}{{"Fade", display.SkeletonFade}, {"Sweep", display.SkeletonSweep}, {"Static", display.SkeletonStatic}} {
			ui.Column().Key(a.name).Style(s.Gap(8)).Children(func() {
				ui.Text(a.name).Style(s.FontSize(12))
				display.SkeletonText(display.SkeletonTextProps{Rows: 2, Animation: a.anim})
			})
		}
	})
}
