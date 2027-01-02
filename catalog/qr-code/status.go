package qrcode

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/code"
)

func Status() {
	root := ui.Row().Style(s.Gap(16))
	expired := ui.NewSignal(true)
	root.Children(func() {
		code.QRCode("https://lobehub.com", code.QRCodeProps{Status: code.QRLoading}).Key("loading")
		ui.DynamicOn(expired.Get, func(isExpired bool) {
			status := code.QRActive
			if isExpired {
				status = code.QRExpired
			}
			code.QRCode("https://lobehub.com/login", code.QRCodeProps{Status: status,
				OnRefresh: func() { expired.Set(false) }}).Key("expired")
		})
	})
}
