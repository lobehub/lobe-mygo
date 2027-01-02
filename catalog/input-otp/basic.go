package inputotp

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var (
	code     = ui.NewSignal("")
	invite   = ui.NewSignal("")
	verified = ui.NewSignal("Enter the 6-digit code")
)

func Basic() {
	ui.Column().Style(style.Gap(16)).Children(func() {
		field.InputOTP(code, field.InputOTPProps{OnComplete: func(s string) { verified.Set("Verified " + s) }}).Label("Code")
		ui.Text(verified.Get).Style(style.FontSize(12))
		field.InputOTP(invite, field.InputOTPProps{Length: 4, Alphanumeric: true, Variant: field.InputFilled}).Label("Invite")
	})
}
