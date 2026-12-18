package home

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/code"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// Tile is a bento tile of the home page: a scene of real components, rendered to an image.
type Tile struct {
	Name          string
	Width, Height float32
	View          func()
}

var tileDay = time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)

const tileCode = `func App() {
	theme.Apply()
	ui.Column().Style(s.Gap(12)).Children(func() {
		display.Avatar("🤖", display.AvatarProps{})
		action.Button("Ship it", action.ButtonProps{
			Variant: action.Primary,
		})
	})
}`

var Tiles = []Tile{
	{"agents", 520, 260, agentsTile},
	{"code", 520, 260, func() {
		code.Highlighter(tileCode, code.HighlighterProps{Language: "go", FullFeatured: true, FileName: "main.go"}).Style(s.Width(480))
	}},
	{"calendar", 260, 260, func() {
		day := ui.NewSignal(tileDay)
		field.Calendar(day, field.CalendarProps{NoToday: true})
	}},
	{"qr", 260, 260, func() {
		code.QRCode("https://mygo.lobehub.com", code.QRCodeProps{Size: 150})
	}},
	{"controls", 260, 260, controlsTile},
	{"buttons", 260, 120, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			action.Button("Primary", action.ButtonProps{Variant: action.Primary})
			action.Button("Default", action.ButtonProps{})
		})
	}},
	{"group", 260, 120, func() {
		items := []display.GroupAvatarItem{}
		for _, e := range []string{"🦊", "🐳", "🦄", "🐙"} {
			items = append(items, display.GroupAvatarItem{Avatar: e})
		}
		display.GroupAvatar(display.GroupAvatarProps{Avatars: items, Size: 72})
	}},
	{"alerts", 520, 120, func() {
		ui.Column().Style(s.Width(480), s.Gap(8)).Children(func() {
			feedback.Alert("Build finished: 3 platforms, 0 warnings", feedback.AlertProps{Type: feedback.Success})
			feedback.Alert("macOS signing certificate expires in 12 days", feedback.AlertProps{Type: feedback.Warning})
		})
	}},
	{"swatches", 520, 120, swatchesTile},
}

func agentsTile() {
	shapes := []display.AgentShape{display.AgentFace, display.AgentCloud, display.AgentHex, display.AgentCat,
		display.AgentGhost, display.AgentStar, display.AgentPudding, display.AgentCapsule}
	states := []display.AgentState{display.AgentIdle, display.AgentThinking, display.AgentWorking, display.AgentDone}
	ui.Column().Style(s.Gap(14)).Children(func() {
		for r := range 2 {
			ui.Row().Key(r).Style(s.Gap(18)).Children(func() {
				for i := range 4 {
					n := r*4 + i
					display.AgentAvatar(display.AgentAvatarProps{Seed: string(rune('a' + n)), Shape: shapes[n],
						Color: display.AgentColor(n%7) + display.AgentPurple, Size: 88, State: states[(n+r)%4]}).Key(n)
				}
			})
		}
	})
}

func controlsTile() {
	on, checked := ui.NewSignal(true), ui.NewSignal(true)
	level, stars := ui.NewSignal(64.0), ui.NewSignal(4.0)
	tab := ui.NewSignal(1)
	ui.Column().Style(s.Width(220), s.Gap(16)).Children(func() {
		action.Segmented(tab, []string{"Chat", "Files", "Agents"}, action.SegmentedProps{Block: true})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			choice.Switch(on, choice.SwitchProps{}).Label("Sync")
			ui.Text("Sync across devices")
		})
		choice.Slider(level, choice.SliderProps{}).Style(s.AlignSelf(s.Stretch))
		choice.Rate(stars, choice.RateProps{})
		choice.Checkbox(checked, "Remember me", choice.CheckboxProps{})
	})
}

func swatchesTile() {
	tk := theme.TokensOf()
	color := ui.NewSignal(tk.Purple)
	ui.Column().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
		var swatches []choice.ColorSwatch
		for _, col := range []s.Color{tk.Red, tk.Orange, tk.Gold, tk.Green, tk.Cyan, tk.Blue, tk.Geekblue, tk.Purple, tk.Magenta} {
			swatches = append(swatches, choice.ColorSwatch{Color: col})
		}
		choice.ColorSwatches(color, choice.ColorSwatchesProps{Colors: swatches})
		ui.Row().Style(s.Gap(6)).Children(func() {
			for _, t := range []struct {
				label string
				color display.TagColor
			}{{"stable", display.TagGreen}, {"go 1.27", display.TagBlue}, {"no cgo", "purple"}, {"MIT", "orange"}} {
				display.Tag(t.label, display.TagProps{Color: t.color}).Key(t.label)
			}
		})
	})
}
