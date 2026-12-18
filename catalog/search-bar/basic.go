package searchbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var (
	query, filter = ui.NewSignal(""), ui.NewSignal("")
	last          = ui.NewSignal("nothing yet")
)

func Basic() {
	ui.Column().Style(s.Gap(12), s.Width(360)).Children(func() {
		field.SearchBar(query, field.SearchBarProps{
			ShortKey:    "mod+k",
			Placeholder: "Search agents...",
			OnSearch:    func(q string) { last.Set(q) },
		}).Label("Search agents")
		field.SearchBar(filter, field.SearchBarProps{Variant: field.InputFilled, LoadingFunc: func() bool { return filter.Get() != "" }}).Label("Filter")
		ui.Textf("Searched: %s", last).Style(s.FontSize(12))
	})
}
