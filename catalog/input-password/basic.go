package inputpassword

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

var key = ui.NewSignal("example-api-key")

func Basic() {
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		field.InputPassword(key, field.InputProps{Prefix: lucide.KeyRound(), Placeholder: "API key"}).Label("API key")
	})
}
