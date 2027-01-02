package breadcrumb

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var visited = "nothing yet"

func Basic() {
	tk := theme.TokensOf()
	visit := func(page string) func() { return func() { visited = page } }
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		nav.Breadcrumb(nav.BreadcrumbProps{Items: []nav.BreadcrumbItem{
			{Title: "Home", OnClick: visit("Home")},
			{Title: "Agents", OnClick: visit("Agents")},
			{Title: "Translator"},
		}}).Key("chevron")
		nav.Breadcrumb(nav.BreadcrumbProps{Separator: "/", Items: []nav.BreadcrumbItem{
			{Title: "Workspace", OnClick: visit("Workspace")},
			{Title: "Files", OnClick: visit("Files")},
			{Title: "Reports"},
			{Title: "2026"},
		}}).Key("slash")
		ui.Text("Last visited: " + visited).Style(s.TextColor(tk.TextSecondary))
	})
}
