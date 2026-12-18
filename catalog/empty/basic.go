package empty

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

func Basic() {
	ui.Column().Style(s.Width(480)).Children(func() {
		display.Empty(display.EmptyProps{
			Icon:        lucide.Inbox(),
			Title:       "No messages yet",
			Description: "Start a conversation and the messages show here.",
			Action:      func() { action.Button("New chat", action.ButtonProps{Variant: action.Primary}) },
		})
	})
}
