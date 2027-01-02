package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "github.com/lobehub/lobe-mygo/catalog/accordion"
	_ "github.com/lobehub/lobe-mygo/catalog/action-icon"
	_ "github.com/lobehub/lobe-mygo/catalog/action-icon-group"
	_ "github.com/lobehub/lobe-mygo/catalog/agent-avatar"
	_ "github.com/lobehub/lobe-mygo/catalog/alert"
	_ "github.com/lobehub/lobe-mygo/catalog/auto-complete"
	_ "github.com/lobehub/lobe-mygo/catalog/avatar"
	_ "github.com/lobehub/lobe-mygo/catalog/badge"
	_ "github.com/lobehub/lobe-mygo/catalog/block"
	_ "github.com/lobehub/lobe-mygo/catalog/breadcrumb"
	_ "github.com/lobehub/lobe-mygo/catalog/burger"
	_ "github.com/lobehub/lobe-mygo/catalog/button"
	_ "github.com/lobehub/lobe-mygo/catalog/checkbox"
	_ "github.com/lobehub/lobe-mygo/catalog/color-picker"
	_ "github.com/lobehub/lobe-mygo/catalog/color-swatches"
	_ "github.com/lobehub/lobe-mygo/catalog/context-menu"
	_ "github.com/lobehub/lobe-mygo/catalog/copy-button"
	_ "github.com/lobehub/lobe-mygo/catalog/date-picker"
	_ "github.com/lobehub/lobe-mygo/catalog/divider"
	_ "github.com/lobehub/lobe-mygo/catalog/draggable-panel"
	_ "github.com/lobehub/lobe-mygo/catalog/draggable-side-nav"
	_ "github.com/lobehub/lobe-mygo/catalog/drawer"
	_ "github.com/lobehub/lobe-mygo/catalog/dropdown-menu"
	_ "github.com/lobehub/lobe-mygo/catalog/editable-text"
	_ "github.com/lobehub/lobe-mygo/catalog/empty"
	_ "github.com/lobehub/lobe-mygo/catalog/floating-panel"
	_ "github.com/lobehub/lobe-mygo/catalog/floating-sheet"
	_ "github.com/lobehub/lobe-mygo/catalog/form"
	_ "github.com/lobehub/lobe-mygo/catalog/grid"
	_ "github.com/lobehub/lobe-mygo/catalog/group-avatar"
	_ "github.com/lobehub/lobe-mygo/catalog/guide-card"
	_ "github.com/lobehub/lobe-mygo/catalog/header"
	_ "github.com/lobehub/lobe-mygo/catalog/highlighter"
	_ "github.com/lobehub/lobe-mygo/catalog/home"
	_ "github.com/lobehub/lobe-mygo/catalog/hotkey"
	_ "github.com/lobehub/lobe-mygo/catalog/hotkey-input"
	_ "github.com/lobehub/lobe-mygo/catalog/icon"
	_ "github.com/lobehub/lobe-mygo/catalog/image"
	_ "github.com/lobehub/lobe-mygo/catalog/image-select"
	_ "github.com/lobehub/lobe-mygo/catalog/input"
	_ "github.com/lobehub/lobe-mygo/catalog/input-number"
	_ "github.com/lobehub/lobe-mygo/catalog/input-otp"
	_ "github.com/lobehub/lobe-mygo/catalog/input-password"
	_ "github.com/lobehub/lobe-mygo/catalog/layout"
	_ "github.com/lobehub/lobe-mygo/catalog/list"
	_ "github.com/lobehub/lobe-mygo/catalog/markdown"
	_ "github.com/lobehub/lobe-mygo/catalog/modal"
	_ "github.com/lobehub/lobe-mygo/catalog/motion"
	_ "github.com/lobehub/lobe-mygo/catalog/pagination"
	_ "github.com/lobehub/lobe-mygo/catalog/popover"
	_ "github.com/lobehub/lobe-mygo/catalog/progress"
	_ "github.com/lobehub/lobe-mygo/catalog/qr-code"
	_ "github.com/lobehub/lobe-mygo/catalog/radio"
	_ "github.com/lobehub/lobe-mygo/catalog/rate"
	"github.com/lobehub/lobe-mygo/catalog/registry"
	_ "github.com/lobehub/lobe-mygo/catalog/result"
	_ "github.com/lobehub/lobe-mygo/catalog/scroll-area"
	_ "github.com/lobehub/lobe-mygo/catalog/search-bar"
	_ "github.com/lobehub/lobe-mygo/catalog/segmented"
	_ "github.com/lobehub/lobe-mygo/catalog/select"
	_ "github.com/lobehub/lobe-mygo/catalog/side-nav"
	_ "github.com/lobehub/lobe-mygo/catalog/skeleton"
	_ "github.com/lobehub/lobe-mygo/catalog/slider"
	_ "github.com/lobehub/lobe-mygo/catalog/snippet"
	_ "github.com/lobehub/lobe-mygo/catalog/sortable-list"
	_ "github.com/lobehub/lobe-mygo/catalog/spin"
	_ "github.com/lobehub/lobe-mygo/catalog/steps"
	_ "github.com/lobehub/lobe-mygo/catalog/switch"
	_ "github.com/lobehub/lobe-mygo/catalog/tabs"
	_ "github.com/lobehub/lobe-mygo/catalog/tag"
	_ "github.com/lobehub/lobe-mygo/catalog/text"
	_ "github.com/lobehub/lobe-mygo/catalog/text-area"
	_ "github.com/lobehub/lobe-mygo/catalog/toast"
	_ "github.com/lobehub/lobe-mygo/catalog/toggle-group"
	_ "github.com/lobehub/lobe-mygo/catalog/tokens"
	_ "github.com/lobehub/lobe-mygo/catalog/tooltip"
	_ "github.com/lobehub/lobe-mygo/catalog/upload"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func main() {
	content := index
	if len(os.Args) > 1 && os.Args[1] != "" {
		view, ok := registry.Get(os.Args[1])
		if !ok {
			log.Fatalf("catalog: no demo named %q; have %v", os.Args[1], registry.Names())
		}
		content = func() { preview(view) }
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Lobe MyGo", Width: 720, Height: 480, Content: ui.View(content)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func preview(view func()) {
	theme.Apply()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20), s.Background(func() s.Color { return theme.TokensOf().BgContainer })).
		Children(view)
}

func index() {
	theme.Apply()
	names := registry.Names()
	chosen := ui.NewSignal("")
	if len(names) > 0 {
		chosen.Set(names[0])
	}
	tk := theme.TokensOf()
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.ScrollView().Style(s.Width(200), s.Background(tk.BgLayout)).Children(func() {
			ui.Column().Style(s.Padding(8), s.Gap(2)).Children(func() {
				for _, name := range names {
					ui.DynamicOn(func() bool { return chosen.Get() == name }, func(active bool) {
						variant := action.Text
						if active {
							variant = action.Filled
						}
						action.Button(name, action.ButtonProps{Variant: variant}).Key(name).
							Style(s.AlignSelf(s.Stretch)).OnClick(func() { chosen.Set(name) })
					})
				}
			})
		})
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.DynamicOn(chosen.Get, func(name string) {
				if view, ok := registry.Get(name); ok {
					preview(view)
				}
			})
		})
	})
}
