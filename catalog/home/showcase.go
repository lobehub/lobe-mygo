package home

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type showcase struct {
	width     *ui.Signal[float32]
	expanded  *ui.Signal[bool]
	active    int
	convs     []conversation
	draft     *ui.Signal[string]
	streaming int
	revision  *ui.Signal[int]
	sent      int
}

func newShowcase() showcase {
	convs := make([]conversation, len(conversations))
	for i, cv := range conversations {
		cv.messages = slices.Clone(cv.messages)
		convs[i] = cv
	}
	return showcase{width: ui.NewSignal(float32(272)), expanded: ui.NewSignal(true), draft: ui.NewSignal(""), convs: convs, streaming: len(convs[0].messages) - 1, revision: ui.NewSignal(0)}
}

// Showcase is the home page's live app: a chat client built from Lobe MyGo components.
func Showcase() {
	tk := theme.TokensOf()
	root := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Stretch), s.Background(tk.BgContainer))
	state := newShowcase()
	st := &state
	root.Children(func() {
		layout.DraggableSideNav(st.width, st.expanded, layout.DraggableSideNavProps{
			MinWidth: 54,
			MaxWidth: 320,
			Header:   func(nav layout.SideNavState) { sideHeader(tk, nav) },
			Footer: func(layout.SideNavState) {
				ui.Row().Style(s.Padding(8, 9)).Children(func() {
					action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Settings"})
				})
			},
		}, func(nav layout.SideNavState) { agentList(st, nav) })
		ui.DynamicOn(st.revision.Get, func(int) { chatPane(tk, st) })
	})
}

func sideHeader(tk *theme.Tokens, nav layout.SideNavState) {
	ui.Row().Style(s.Height(56), s.Padding(0, 9), s.Gap(10), s.Align(s.Center)).Children(func() {
		display.Avatar("🤯", display.AvatarProps{Size: 36, Background: tk.FillTertiary})
		if nav.Expanded {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.Gap(4), s.Align(s.Center), ui.LiveOpacity(func() float32 {
				return 1 - nav.CollapseReader.Get()
			})).Children(func() {
				ui.Text("LobeHub").Style(s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Basis(0))
				action.ActionIcon(lucide.SquarePen(), action.ActionIconProps{Title: "New chat", Size: theme.Small})
			})
		}
	})
}

func agentAvatar(cv conversation, size float32, busy bool) ui.Element {
	state := display.AgentIdle
	if busy {
		state = display.AgentWorking
	}
	return display.AgentAvatar(display.AgentAvatarProps{Seed: cv.name, Shape: cv.shape, Color: cv.color,
		Size: size, State: state, Animated: true})
}

func agentList(st *showcase, nav layout.SideNavState) {
	items := make([]display.ListItem, len(st.convs))
	for i, cv := range st.convs {
		busy := i == st.active && st.streaming >= 0
		items[i] = display.ListItem{Key: cv.name, Label: cv.name, Description: cv.topic,
			Avatar: func() {
				agentAvatar(cv, 36, busy)
			}}
	}
	ui.Column().Style(s.Padding(0, 0, 8, 0)).Children(func() {
		display.List(display.ListProps{Items: items, ActiveReader: ui.NewMemo(func() string {
			st.revision.Get()
			return st.convs[st.active].name
		}),
			CollapseReader: nav.CollapseReader, RailWidth: nav.RailWidth, OnSelect: func(key string) {
				for i, cv := range st.convs {
					if key == cv.name && i != st.active {
						st.active, st.streaming = i, -1
						st.revision.Set(st.revision.Peek() + 1)
						return
					}
				}
			},
		})
	})
}
