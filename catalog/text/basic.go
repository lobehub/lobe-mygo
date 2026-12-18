package text

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Basic() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		display.Text("Lobe UI (default)", display.TextProps{})
		display.Text("Lobe UI (secondary)", display.TextProps{Type: display.TextSecondary})
		display.Text("Lobe UI (success)", display.TextProps{Type: display.TextSuccess})
		display.Text("Lobe UI (warning)", display.TextProps{Type: display.TextWarning})
		display.Text("Lobe UI (danger)", display.TextProps{Type: display.TextDanger})
		display.Text("Lobe UI (disabled)", display.TextProps{Disabled: true})
		ui.Row().Style(s.Gap(16)).Children(func() {
			display.Text("strong", display.TextProps{Strong: true})
			display.Text("italic", display.TextProps{Italic: true})
			display.Text("underline", display.TextProps{Underline: true})
			display.Text("delete", display.TextProps{Delete: true})
			display.Text("code", display.TextProps{Code: true})
			display.Text("mark", display.TextProps{Mark: true})
		})
		display.Text("Thinking…", display.TextProps{Shiny: true})
	})
}
