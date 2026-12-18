package home

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/markdown"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

const streamStep = 12 * time.Millisecond

func chatPane(tk *theme.Tokens, st *showcase) {
	cv := st.convs[st.active]
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.Height(56), s.NoShrink(true), s.Padding(0, 20, 0, 20), s.Gap(10), s.Align(s.Center), s.BorderColor(tk.BorderSecondary), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			agentAvatar(cv, 32, st.streaming >= 0)
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				ui.Text(cv.name).Style(s.FontWeight(600), s.SingleLine(true))
				ui.Text(cv.topic).Style(s.FontSize(12), s.TextColor(tk.TextTertiary), s.SingleLine(true))
			})
			action.ActionIcon(lucide.Share2(), action.ActionIconProps{Title: "Share"})
			action.ActionIcon(lucide.Ellipsis(), action.ActionIconProps{Title: "More"})
		})
		ui.ScrollView().Key("messages-"+cv.name).Style(s.Grow(1), s.Basis(0)).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Padding(24, 24, 8, 24)).Children(func() {
				ui.Column().Style(s.Width(720), s.MaxWidth(s.Percent(100)), s.Gap(24)).Children(func() {
					for i, m := range cv.messages {
						messageRow(tk, st, cv, i, m)
					}
				})
			})
		})
		composer(tk, st)
	})
}

func streamReply(text string) (func() string, func() bool) {
	c := ui.Current()
	start := c.Now()
	n := ui.NewSignal(0)
	var cancel func()
	var tick func()
	tick = func() {
		next := min(len(text), int(c.Now().Sub(start)/streamStep))
		for next > 0 && next < len(text) && text[next]&0xC0 == 0x80 {
			next++
		}
		n.Set(next)
		if next < len(text) {
			cancel = c.After(16*time.Millisecond, tick)
		}
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return func() string { return text[:n.Get()] }, func() bool { return n.Get() == len(text) }
}

func messageRow(tk *theme.Tokens, st *showcase, cv conversation, i int, m message) {
	if m.user {
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.Box().Style(s.Padding(10, 14), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillTertiary), s.MaxWidth(s.Percent(80))).Children(func() {
				ui.Text(m.text).Style(s.LineHeight(1.6))
			})
		})
		return
	}
	live := i == st.streaming
	ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		agentAvatar(cv, 32, live)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(4, 0, 0, 0)).Children(func() {
			if !live {
				markdown.Markdown(m.text, markdown.MarkdownProps{Variant: markdown.Chat})
				return
			}
			text, done := streamReply(m.text)
			md := markdown.Markdown(text, markdown.MarkdownProps{Variant: markdown.Chat, Animated: true, Done: done})
			ui.Effect(func() {
				if done() && md.Revealed().Get() && i == st.streaming {
					st.streaming = -1
				}
			})
		})
	})
}

func composer(tk *theme.Tokens, st *showcase) {
	ui.Column().Style(s.NoShrink(true), s.Align(s.Center), s.Padding(8, 24, 20, 24)).Children(func() {
		box := ui.Column().Style(s.Width(720), s.MaxWidth(s.Percent(100)), s.Padding(8), s.Gap(4), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
		tk.Elevate(box, theme.BoxShadowTertiary)
		box.Children(func() {
			field.TextArea(st.draft, field.TextAreaProps{Variant: field.InputBorderless, MinRows: 2, MaxRows: 6,
				Placeholder: "Message " + st.convs[st.active].name + "…"}).Label("Message")
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				action.ActionIcon(lucide.Paperclip(), action.ActionIconProps{Title: "Attach", Size: theme.Small})
				action.ActionIcon(lucide.Globe(), action.ActionIconProps{Title: "Search the web", Size: theme.Small})
				ui.Spacer()
				send := action.Button("Send", action.ButtonProps{Variant: action.Primary, Size: theme.Small})
				send.OnClick(func() {
					if strings.TrimSpace(st.draft.Peek()) != "" {
						sendDraft(st)
					}
				})
			})
		})
	})
}

func sendDraft(st *showcase) {
	cv := &st.convs[st.active]
	cv.messages = append(cv.messages, message{user: true, text: strings.TrimSpace(st.draft.Peek())},
		message{text: replies[st.sent%len(replies)]})
	st.sent++
	st.draft.Set("")
	st.streaming = len(cv.messages) - 1
	st.revision.Set(st.revision.Peek() + 1)
}
