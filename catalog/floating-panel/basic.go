package floatingpanel

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var placements = []feedback.FloatingPanelPlacement{
	feedback.FloatingBottomRight, feedback.FloatingBottomLeft, feedback.FloatingTopRight, feedback.FloatingTopLeft,
}

var steps = []string{
	"Read the task and its linked issue",
	"Searched the codebase for the failing test",
	"Found the race in the upload queue",
	"Wrote a fix and a test that covers it",
	"Running the suite",
}

func Basic() {
	tk := theme.TokensOf()
	root := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Padding(24), style.Gap(16))
	corner, draft := ui.NewSignal(0), ui.NewSignal("")
	placement := ui.NewSignal(placements[corner.Peek()])
	open := ui.NewSignal(true)
	root.Children(func() {
		ui.Text("Task detail workspace").Style(style.FontSize(18), style.FontWeight(700))
		ui.Text("Open a run panel beside the task; the page stays usable while it shows.").Style(style.TextColor(tk.TextSecondary))
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			action.Button("Open run panel", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
				open.Set(true)
			})
			action.Segmented(corner, []string{"Bottom right", "Bottom left", "Top right", "Top left"}, action.SegmentedProps{}).
				OnChange(func() {
					placement.Set(placements[corner.Peek()])
					open.Set(true)
				})
		})
	})
	ui.DynamicOn(placement.Get, func(at feedback.FloatingPanelPlacement) {
		feedback.FloatingPanel(open, feedback.FloatingPanelProps{
			Title:     "Agent run",
			Placement: at,
			Width:     420,
			Actions: func() {
				action.ActionIcon(lucide.RotateCw(), action.ActionIconProps{Title: "Rerun", Size: theme.Small})
			},
			Footer: func() {
				ui.Box().Style(style.Grow(1)).Children(func() {
					field.Input(draft, field.InputProps{Placeholder: "Ask a follow-up"})
				})
				action.Button("Send", action.ButtonProps{Variant: action.Primary})
			},
		}, func() {
			ui.Column().Style(style.Padding(16), style.Gap(12)).Children(func() {
				for i, s := range steps {
					ui.Row().Key(i).Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						icon, color := lucide.CircleCheck(), tk.Success
						if i == len(steps)-1 {
							icon, color = lucide.LoaderCircle(), tk.TextTertiary
						}
						ui.Icon(icon).Style(style.FontSize(16), style.TextColor(color))
						ui.Text(s)
					})
				}
			})
		})
	})
}
