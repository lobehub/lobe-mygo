package display

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/testkit"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func accordionTester(open map[string]bool, p AccordionProps) *ui.Tester {
	p.Items = []AccordionItem{{Key: "a", Title: "Billing"}, {Key: "b", Title: "Security"}, {Key: "c", Title: "Members"}}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(440), style.Padding(0, 20)).Children(func() {
			Accordion(open, p, func(key string) { ui.Text("Panel " + key) })
		})
	}, 440, 400)
}

func TestAccordionOpensAndClosesSections(t *testing.T) {
	open := map[string]bool{}
	tt := accordionTester(open, AccordionProps{})
	if tt.HasText("Panel a") {
		t.Fatal("panel shows while closed")
	}
	sec, _ := tt.Find("Security")
	if err := tt.Click("Billing"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if !open["a"] || !tt.HasText("Panel a") {
		t.Fatalf("clicking Billing: open %v, texts %q", open, tt.Texts())
	}
	if moved, _ := tt.Find("Security"); moved.Y <= sec.Y {
		t.Errorf("Security at %v after opening Billing, want pushed below %v", moved.Y, sec.Y)
	}
	if err := tt.Click("Security"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !open["a"] || !open["b"] {
		t.Errorf("sections open on their own: %v", open)
	}
	tt.Click("Billing")
	tt.Advance(time.Second)
	tt.Frame()
	if open["a"] || tt.HasText("Panel a") {
		t.Errorf("clicking Billing again: open %v", open)
	}
}

func TestAccordionSingleKeepsOneOpen(t *testing.T) {
	open := map[string]bool{}
	tt := accordionTester(open, AccordionProps{Single: true})
	tt.Click("Billing")
	tt.Advance(time.Second)
	tt.Click("Security")
	tt.Advance(time.Second)
	if open["a"] || !open["b"] {
		t.Errorf("single: %v, want only b", open)
	}
}

func TestAccordionPanelAnimatesOpen(t *testing.T) {
	open := map[string]bool{}
	tt := accordionTester(open, AccordionProps{})
	sec, _ := tt.Find("Security")
	tt.Click("Billing")
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	mid, _ := tt.Find("Security")
	tt.Advance(time.Second)
	tt.Frame()
	end, _ := tt.Find("Security")
	if !(mid.Y > sec.Y && mid.Y < end.Y) {
		t.Errorf("Security at %v 60 ms in, from %v to %v: want it on its way", mid.Y, sec.Y, end.Y)
	}
}

func TestAccordionVariants(t *testing.T) {
	tk := theme.Light()
	tt := accordionTester(map[string]bool{}, AccordionProps{Variant: AccordionFilled})
	b, _ := tt.Find("Billing")
	if got := testkit.PixelAt(tt, 440, 24, b.Y+b.H/2); !testkit.Near(got, testkit.Over(tk.BgLayout, tk.FillTertiary)) {
		t.Errorf("filled header %+v, want FillTertiary", got)
	}
	tt = accordionTester(map[string]bool{}, AccordionProps{Variant: AccordionOutlined})
	if got := testkit.PixelAt(tt, 440, 20.5, 30); !testkit.Near(got, testkit.Over(tk.BgLayout, tk.BorderSecondary)) {
		t.Errorf("outlined edge %+v, want BorderSecondary", got)
	}
	b, _ = tt.Find("Billing")
	s, _ := tt.Find("Security")
	if got := testkit.PixelAt(tt, 440, 200, (b.Y+b.H+s.Y)/2); !testkit.Near(got, testkit.Over(tk.BgLayout, tk.BorderSecondary)) {
		t.Errorf("outlined divider between sections %+v, want BorderSecondary", got)
	}
}

func darkestIn(tt *ui.Tester, width int, r ui.Rect) float32 {
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / float32(width)
	d := float32(1)
	for y := int(r.Y * scale); y < int((r.Y+r.H)*scale); y++ {
		for x := int(r.X * scale); x < int((r.X+r.W)*scale); x++ {
			px := img.RGBAAt(x, y)
			d = min(d, luminance(style.RGB(px.R, px.G, px.B)))
		}
	}
	return d
}

func TestAccordionContentFadesIn(t *testing.T) {
	open := map[string]bool{}
	tt := accordionTester(open, AccordionProps{})
	tt.Click("Billing")
	tt.Advance(time.Second)
	tt.Frame()
	r, _ := tt.Find("Panel a")
	settled := darkestIn(tt, 440, r)
	tt.Click("Billing")
	tt.Advance(time.Second)
	tt.Frame()
	tt.Click("Billing")
	// Advance includes a 16 ms frame, so sample within the fade.
	tt.Advance(34 * time.Millisecond)
	r, ok := tt.Find("Panel a")
	if !ok {
		t.Fatal("panel text missing during opening")
	}
	if fading := darkestIn(tt, 440, r); fading < settled+0.1 || fading > luminance(theme.Light().BgLayout)-0.05 {
		t.Errorf("panel text luminance during opening is %v, settled %v: want it fading in", fading, settled)
	}
}
