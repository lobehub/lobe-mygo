package groupavatar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

var members = []display.GroupAvatarItem{
	{Avatar: "Ada Lovelace"}, {Avatar: "🤖"}, {Avatar: "Grace Hopper"}, {Avatar: "🧠"},
	{Avatar: "Alan Turing"}, {Avatar: "✨"}, {Avatar: "Claude"},
}

func Basic() {
	ui.Column().Style(s.Gap(20)).Children(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			for n := 1; n <= 4; n++ {
				display.GroupAvatar(display.GroupAvatarProps{Size: 56, Avatars: members[:n]}).Key(n)
			}
			display.GroupAvatar(display.GroupAvatarProps{Size: 56, Grid: display.GroupGridAuto, Avatars: members}).Key("auto")
		})
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			for i, corner := range []display.GroupCorner{display.GroupCornerSquare, display.GroupCornerCircle, display.GroupCornerSquircle, display.GroupCornerSmooth} {
				display.GroupAvatar(display.GroupAvatarProps{Size: 56, Corner: corner, Avatars: members[:4]}).Key(i)
			}
			display.GroupAvatar(display.GroupAvatarProps{Size: 56, Corner: display.GroupCornerCircle,
				AvatarShape: display.AvatarCircle, Avatars: members[:4]}).Key("round")
		})
	})
}
