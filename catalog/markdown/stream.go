package markdown

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/markdown"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

const streamed = "Streaming fits a chat reply: text comes in at an **even pace**, each character fading in, and `half-written syntax` shows as it will most likely end.\n\n" +
	"- Lists grow item by item\n- Links like [LobeHub](https://lobehub.com) appear once complete\n- Code blocks grow line by line\n\n" +
	"```go\nfunc reply(w io.Writer, words []string) {\n\tfor _, w := range words {\n\t\tfmt.Fprint(w, w, \" \")\n\t}\n}\n```\n\n" +
	"| Preset | Catch-up |\n| --- | --- |\n| Realtime | 40 ms |\n| Balanced | 120 ms |\n| Silky | 170 ms |\n\n" +
	"That is the whole reply."

type streamRun struct {
	id        int
	smoothing markdown.Smoothing
}

func Stream() {
	c := ui.Current()
	tk := theme.TokensOf()
	run := ui.NewSignal(streamRun{})
	root := ui.Column().Style(s.Width(560), s.Height(600), s.Gap(12))
	root.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			action.Button("Restart", action.ButtonProps{Size: theme.Small}).OnClick(func() {
				run.Update(func(current streamRun) streamRun { current.id++; return current })
			})
			for i, name := range []string{"Balanced", "Realtime", "Silky"} {
				preset := markdown.Smoothing(i)
				ui.DynamicOn(func() bool { return run.Get().smoothing == preset }, func(active bool) {
					variant := action.Default
					if active {
						variant = action.Primary
					}
					action.Button(name, action.ButtonProps{Size: theme.Small, Variant: variant}).Key(name).
						OnClick(func() { run.Set(streamRun{id: run.Peek().id + 1, smoothing: preset}) })
				})
			}
		})
		ui.Column().Style(s.Padding(12, 16), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillQuaternary)).Children(func() {
			ui.DynamicOn(run.Get, func(current streamRun) {
				n := ui.NewSignal(0)
				start := c.Now()
				var cancel func()
				var tick func()
				tick = func() {
					next := min(len(streamed), int(c.Now().Sub(start)/(12*time.Millisecond)))
					for next > 0 && next < len(streamed) && streamed[next]&0xC0 == 0x80 {
						next++
					}
					n.Set(next)
					if next < len(streamed) {
						cancel = c.After(16*time.Millisecond, tick)
					}
				}
				tick()
				ui.OnCleanup(func() {
					if cancel != nil {
						cancel()
					}
				})
				done := func() bool { return n.Get() == len(streamed) }
				md := markdown.Markdown(func() string { return streamed[:n.Get()] }, markdown.MarkdownProps{
					Variant: markdown.Chat, Animated: true, Smoothing: current.smoothing, Done: done,
				})
				ui.Show(func() bool { return done() && md.Revealed().Get() }, func() {
					ui.Text("Done").Style(s.FontSize(12), s.TextColor(tk.TextTertiary))
				})
			})
		})
	})
}
