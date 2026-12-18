package drawer

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Placement() {
	placementOpen := map[feedback.Placement]*ui.Signal[bool]{
		feedback.Left: ui.NewSignal(false), feedback.Right: ui.NewSignal(false),
		feedback.Top: ui.NewSignal(false), feedback.Bottom: ui.NewSignal(false),
	}
	tk := theme.TokensOf()
	sides := []struct {
		label     string
		placement feedback.Placement
	}{{"Left", feedback.Left}, {"Right", feedback.Right}, {"Top", feedback.Top}, {"Bottom", feedback.Bottom}}
	ui.Row().Style(style.Gap(12)).Children(func() {
		for _, s := range sides {
			action.Button(s.label, action.ButtonProps{}).Key(s.label).OnClick(func() {
				placementOpen[s.placement].Set(true)
			})
		}
	})
	for _, s := range sides {
		feedback.Drawer(placementOpen[s.placement], feedback.DrawerProps{Title: s.label + " drawer", Placement: s.placement, Size: 260}, func() {
			ui.Text("Slides in from the " + s.label + " edge.").Style(style.TextColor(tk.TextSecondary))
		})
	}
}
