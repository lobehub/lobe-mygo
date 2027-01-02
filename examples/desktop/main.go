package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/examples/desktop/locales"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var state = newApp()

var setAppLocale = func(tag string) { mygo.App.SetLocale(tag) }

func root() {
	c := ui.Current()
	theme.Apply()
	tk := theme.TokensOf()
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Dynamic(func() s.Attr {
		if c.Vibrancy().Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(tk.BgLayout)
	}))
	page.Children(func() {
		ui.DynamicOn(state.revision.Get, func(int) {
			ui.DynamicOn(c.TitleBar().Get, titleBar)
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				sidebar()
				contentCard()
			})
		})
		feedback.ToastHost(feedback.ToastHostProps{})
	})
}

func windowOptions() mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:                locales.AppName(),
		Width:                1280,
		Height:               820,
		MinWidth:             960,
		MinHeight:            600,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 12, Y: 12},
		Vibrancy:             mygo.VibrancySidebar,
		BackgroundColor:      "light-dark(#f8f8f8, #000000)",
		Content:              ui.View(root),
	}
}

func main() {
	mygo.App.WhenReady(func() { mygo.NewWindow(windowOptions()) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
