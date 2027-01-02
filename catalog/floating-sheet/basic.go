package floatingsheet

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func notes(tk *theme.Tokens) {
	ui.Column().Style(s.Padding(4, 16, 16, 16), s.Gap(10)).Children(func() {
		for i := range 12 {
			ui.Textf("Note %d: drag the header to resize, or down to close.", i+1).Key(i).Style(s.TextColor(tk.TextSecondary))
		}
	})
}

func Basic() {
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(tk.BgLayout))
	open := ui.NewSignal(true)
	root.Children(func() {
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Text("Conversation").Style(s.FontSize(18), s.FontWeight(700))
			ui.Text("The sheet floats over this content and snaps to 30%, 60% and 90% of the container.").Style(s.TextColor(tk.TextSecondary))
			action.Button("Open sheet", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
				open.Set(true)
			})
		})
		feedback.FloatingSheet(open, feedback.FloatingSheetProps{
			Title:      "Notes",
			SnapPoints: []float32{0.3, 0.6, 0.9},
			MinHeight:  120,
			HeaderActions: func() {
				action.ActionIcon(lucide.X(), action.ActionIconProps{Title: "Close", Size: theme.Small}).OnClick(func() {
					open.Set(false)
				})
			},
		}, func() { notes(tk) })
	})
}

func Inline() {
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Padding(16), s.Gap(8), s.Background(tk.BgLayout))
	open := ui.NewSignal(true)
	root.Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Padding(8), s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Text("Inline mode keeps room for the sheet; dragged taller, it covers the content above.").Style(s.TextColor(tk.TextSecondary))
			action.Button("Open sheet", action.ButtonProps{}).OnClick(func() {
				open.Set(true)
			})
		})
		feedback.FloatingSheet(open, feedback.FloatingSheetProps{
			Title:         "Details",
			Inline:        true,
			Embedded:      true,
			RestingHeight: 160,
			MinHeight:     120,
		}, func() { notes(tk) })
	})
}
