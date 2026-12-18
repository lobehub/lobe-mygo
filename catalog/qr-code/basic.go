package qrcode

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/code"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		code.QRCode("https://lobehub.com", code.QRCodeProps{}).Key("plain")
		code.QRCode("https://lobehub.com", code.QRCodeProps{Icon: func() {
			display.Avatar("🤯", display.AvatarProps{Size: 36, Background: s.Hex("#ffffff")})
		}}).Key("icon")
		code.QRCode("https://mygo.lobehub.com", code.QRCodeProps{Size: 120,
			Color: s.Hex("#5b3cc4"), Background: s.Hex("#f4f0ff"), NoBorder: true}).Key("color")
	})
}
