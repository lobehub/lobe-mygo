package badge

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(32), s.Align(s.Center)).Children(func() {
		square := func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.Radius(8), s.Background(tk.FillSecondary))
		}
		feedback.Badge(feedback.BadgeProps{Count: 5}, square)
		feedback.Badge(feedback.BadgeProps{Count: 120}, square).Key("over")
		feedback.Badge(feedback.BadgeProps{Dot: true}, square).Key("dot")
		feedback.Badge(feedback.BadgeProps{Count: 3, Small: true, Color: tk.Success}, square).Key("small")
		feedback.Badge(feedback.BadgeProps{Count: 12}, func() { display.Avatar("Ada", display.AvatarProps{Shape: display.AvatarCircle, Size: 40}) }).Key("avatar")
	})
}
