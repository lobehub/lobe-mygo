package field

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/internal/testkit"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func hotkeyInputTester(v *ui.Signal[string], p HotkeyInputProps) *ui.Tester {
	p.Platform = display.HotkeyOther
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20), s.Width(320)).Children(func() {
			HotkeyInput(v, p).Label("shortcut")
			ui.Button("Elsewhere")
		})
	}, 400, 200)
}

func TestHotkeyInputRecords(t *testing.T) {
	v := ui.NewSignal("")
	tt := hotkeyInputTester(v, HotkeyInputProps{})
	if !tt.HasText("Press keys to record shortcut") {
		t.Fatalf("texts %q, want the placeholder", tt.Texts())
	}
	tt.Click("shortcut")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyP)
	tt.Frame()
	if v.Peek() != "mod+shift+p" {
		t.Fatalf("value %q after Ctrl+Shift+P, want mod+shift+p", v.Peek())
	}
	if !tt.HasText("Shift") || !tt.HasText("P") {
		t.Errorf("texts %q, want the keys as caps", tt.Texts())
	}
}

func TestHotkeyInputRejectsInvalidAndConflicts(t *testing.T) {
	v := ui.NewSignal("mod+k")
	var conflicted []string
	tt := hotkeyInputTester(v, HotkeyInputProps{Conflicts: []string{"mod+s"}, OnConflict: func(k string) { conflicted = append(conflicted, k) }})
	tt.Click("shortcut")
	tt.Key(0, ui.KeyJ)
	tt.Frame()
	if v.Peek() != "mod+k" || !tt.HasText("Shortcut must include a modifier key (Ctrl, Alt, Shift) and only one regular key.") {
		t.Errorf("J alone: value %q, texts %q", v.Peek(), tt.Texts())
	}
	tt.Key(ui.Ctrl, ui.KeyS)
	tt.Frame()
	if v.Peek() != "mod+k" || len(conflicted) != 1 || !tt.HasText("This shortcut conflicts with an existing one.") {
		t.Errorf("Ctrl+S: value %q conflicted %q texts %q", v.Peek(), conflicted, tt.Texts())
	}
	tt.Advance(time.Second)
	box := role(t, tt, ui.RoleTextField, "shortcut")
	border := func() s.Color { return testkit.PixelAt(tt, 400, box.X+box.W/2, box.Y-1) }
	if got, want := border(), theme.Light().Error; !testkit.Near(got, want) {
		t.Errorf("conflict border = %+v, want %+v", got, want)
	}
	v.Set("mod+l")
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	if got, want := border(), theme.Light().Primary; !testkit.Near(got, want) {
		t.Errorf("focused border after clearing conflict = %+v, want %+v", got, want)
	}
	if !tt.HasText("L") || tt.HasText("This shortcut conflicts with an existing one.") {
		t.Errorf("text after updating the shortcut = %q", tt.Texts())
	}
}

func TestHotkeyInputResetAndClear(t *testing.T) {
	v := ui.NewSignal("mod+j")
	tt := hotkeyInputTester(v, HotkeyInputProps{ResetValue: "mod+k", AllowClear: true})
	clickRole(t, tt, ui.RoleButton, "Reset to default")
	if v.Peek() != "mod+k" {
		t.Fatalf("value %q after reset", v.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Reset to default"); ok {
		t.Error("reset shows while the value is the default")
	}
	clickRole(t, tt, ui.RoleButton, "Clear binding")
	if v.Peek() != "" {
		t.Errorf("value %q after clear", v.Peek())
	}
}

func TestHotkeyInputAlignsToTheStart(t *testing.T) {
	v := ui.NewSignal("")
	tt := hotkeyInputTester(v, HotkeyInputProps{})
	if r, _ := tt.Find("Press keys to record shortcut"); r.X > 20+12+1 {
		t.Errorf("placeholder at x %v, want it at the start, after the 12 DIP padding", r.X)
	}
}
