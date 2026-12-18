package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

var query, email = ui.NewSignal(""), ui.NewSignal("")

func Basic() {
	invalid := ui.NewMemo(func() bool {
		value := email.Get()
		return value != "" && !validEmail(value)
	})
	ui.Column().Style(style.Gap(12), style.Width(320)).Children(func() {
		field.Input(query, field.InputProps{Placeholder: "Search", Prefix: lucide.Search()})
		field.Input(email, field.InputProps{Placeholder: "Email", InvalidReader: invalid})
	})
}

func validEmail(s string) bool {
	for i := 1; i < len(s)-1; i++ {
		if s[i] == '@' {
			return true
		}
	}
	return false
}
