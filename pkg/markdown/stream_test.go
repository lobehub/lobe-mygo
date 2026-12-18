package markdown

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mmd "github.com/egoist/mygo/ui/markdown"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func TestRevealFromPresetAndGranularity(t *testing.T) {
	cases := []struct {
		p    MarkdownProps
		want mmd.Reveal
	}{
		{MarkdownProps{}, mmd.Reveal{Unit: mmd.ByCharacter, CatchUp: 120 * time.Millisecond, Fade: 300 * time.Millisecond}},
		{MarkdownProps{Smoothing: Realtime}, mmd.Reveal{Unit: mmd.ByCharacter, CatchUp: 40 * time.Millisecond, Fade: 300 * time.Millisecond}},
		{MarkdownProps{Smoothing: Silky, Granularity: ByWord}, mmd.Reveal{Unit: mmd.ByWord, CatchUp: 170 * time.Millisecond, Fade: 300 * time.Millisecond}},
	}
	for _, k := range cases {
		if got := revealFor(k.p); got != k.want {
			t.Errorf("revealFor(%+v) = %+v, want %+v", k.p, got, k.want)
		}
	}
}

const answer = "Here is a reply that streams in, word by word, until its very last word: done."

type streamApp struct {
	src      *ui.Signal[string]
	done     *ui.Signal[bool]
	revealed ui.Reader[bool]
}

func streamTester(a *streamApp) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() {
			a.revealed = Markdown(a.src, MarkdownProps{Done: a.done.Get}).Revealed()
		})
	}, 600, 400)
}

func TestAnimatedRevealsOverTime(t *testing.T) {
	a := &streamApp{src: ui.NewSignal(answer), done: ui.NewSignal(false)}
	tt := streamTester(a)
	if a.revealed.Get() {
		t.Fatal("an animated reply is revealed on its first frame")
	}
	a.done.Set(true)
	for range 60 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("done.") || !a.revealed.Get() {
		t.Errorf("texts %q, revealed %v: want the whole reply in the end", tt.Texts(), a.revealed.Get())
	}
}

func TestNotAnimatedShowsAtOnce(t *testing.T) {
	a := &streamApp{src: ui.NewSignal(answer), done: ui.NewSignal(true)}
	tt := streamTester(a)
	if !tt.HasText("done.") || !a.revealed.Get() {
		t.Errorf("texts %q, revealed %v", tt.Texts(), a.revealed.Get())
	}
}

func TestStreamingGrowsInPlace(t *testing.T) {
	a := &streamApp{src: ui.NewSignal(""), done: ui.NewSignal(false)}
	tt := streamTester(a)
	words := strings.Fields(answer)
	for i := range words {
		a.src.Set(strings.Join(words[:i+1], " "))
		tt.Advance(30 * time.Millisecond)
		tt.Frame()
	}
	a.done.Set(true)
	for range 60 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("done.") || !a.revealed.Get() {
		t.Errorf("texts %q, revealed %v", tt.Texts(), a.revealed.Get())
	}
}

func TestMarkdownCodeHookFollowsStream(t *testing.T) {
	src := ui.NewSignal("```diagram\nfirst\n")
	done := ui.NewSignal(false)
	builds := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		Markdown(src, MarkdownProps{Done: done.Get, Code: map[string]func(*mmd.CodeBlockView){
			"diagram": func(block *mmd.CodeBlockView) {
				builds++
				ui.Text(func() string {
					state := "Closed"
					if block.Open() {
						state = "Open"
					}
					return state + ": " + strings.Join(strings.Fields(block.Code()), " ")
				})
			},
		}})
	}, 600, 400)
	advance := func() {
		for range 15 {
			tt.Advance(50 * time.Millisecond)
			tt.Frame()
		}
	}
	advance()
	if !tt.HasText("Open: first") {
		t.Fatalf("texts while fence is open: %q", tt.Texts())
	}
	src.Set("```diagram\nfirst\nsecond\n```\n")
	done.Set(true)
	advance()
	if !tt.HasText("Closed: first second") || builds != 1 {
		t.Errorf("texts after closing the fence: %q, hook calls: %d", tt.Texts(), builds)
	}
}
