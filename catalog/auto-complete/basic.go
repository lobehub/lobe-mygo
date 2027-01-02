package autocomplete

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

var (
	model   = ui.NewSignal("")
	options = []field.AutoCompleteOption{
		{Value: "claude-opus-4", Label: "Claude Opus 4"},
		{Value: "claude-sonnet-4", Label: "Claude Sonnet 4"},
		{Value: "gpt-5", Label: "GPT-5"},
		{Value: "gemini-2.5-pro", Label: "Gemini 2.5 Pro"},
		{Value: "deepseek-r1", Label: "DeepSeek R1", Disabled: true},
	}
)

func Basic() {
	ui.Column().Style(s.Gap(8), s.Width(320), s.Height(280)).Children(func() {
		field.AutoComplete(model, field.AutoCompleteProps{
			Options: options, EmptyText: "No models found", Placeholder: "Type a model name", Prefix: lucide.Bot(),
		}).Label("Model")
		ui.Textf("Model: %s", model).Style(s.FontSize(12))
	})
}
