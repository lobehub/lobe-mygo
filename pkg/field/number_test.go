package field

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func numberTester(v *ui.Signal[float64], p InputNumberProps) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() {
			InputNumber(v, p).Label("count")
			ui.Button("Elsewhere")
		})
	}, 400, 200)
}

func clickRole(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	info, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("no %v %q", role, name)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Frame()
}

func TestInputNumberTypesAndCommits(t *testing.T) {
	v := ui.NewSignal(3.0)
	tt := numberTester(v, InputNumberProps{Min: 0, Max: 10})
	tt.Click("count")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("42")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if v.Peek() != 10 {
		t.Errorf("value %v after typing 42 into 0–10, want it clamped to 10", v.Peek())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if v.Peek() != 9 {
		t.Errorf("value %v after Down, want 9", v.Peek())
	}
}

func TestInputNumberControlsStep(t *testing.T) {
	v := ui.NewSignal(1.0)
	tt := numberTester(v, InputNumberProps{Step: 0.5, Precision: 2})
	clickRole(t, tt, ui.RoleButton, "Increase")
	clickRole(t, tt, ui.RoleButton, "Increase")
	if v.Peek() != 2 {
		t.Fatalf("value %v after two increases by 0.5, want 2", v.Peek())
	}
	clickRole(t, tt, ui.RoleButton, "Decrease")
	if v.Peek() != 1.5 {
		t.Errorf("value %v after a decrease, want 1.5", v.Peek())
	}
	if info, _ := tt.AccessByRole(ui.RoleTextField, "count"); info.Value != "1.50" {
		t.Errorf("field shows %q, want 1.50 at precision 2", info.Value)
	}
	v.Set(7.5)
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleTextField, "count"); info.Value != "7.50" {
		t.Errorf("field after external assignment shows %q, want 7.50", info.Value)
	}
}

func TestInputPasswordHidesUntilShown(t *testing.T) {
	v := ui.NewSignal("hunter2")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() { InputPassword(v, InputProps{}).Label("password") })
	}, 400, 200)
	shown := func() string { info, _ := tt.AccessByRole(ui.RoleTextField, "password"); return info.Value }
	if shown() == "hunter2" {
		t.Fatal("password shows in plain text")
	}
	clickRole(t, tt, ui.RoleButton, "Show password")
	if got := shown(); got != "hunter2" {
		t.Errorf("field holds %q after Show password", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide password"); !ok {
		t.Error("toggle not renamed to Hide password")
	}
}
