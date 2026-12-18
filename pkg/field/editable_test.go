package field

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func editableTester(v *ui.Signal[string], editing *ui.Signal[bool], p EditableTextProps) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20), style.Width(360)).Children(func() { EditableText(v, editing, p) })
	}, 400, 200)
}

func TestEditableTextEditsAndSaves(t *testing.T) {
	v, editing := ui.NewSignal("Lobe"), ui.NewSignal(false)
	var ended []string
	tt := editableTester(v, editing, EditableTextProps{OnChangeEnd: func(s string) { ended = append(ended, s) }})
	if !tt.HasText("Lobe") {
		t.Fatalf("texts %q", tt.Texts())
	}
	clickRole(t, tt, ui.RoleButton, "Edit")
	if !editing.Peek() {
		t.Fatal("Edit did not start editing")
	}
	tt.Type(" UI")
	tt.Frame()
	if v.Peek() != "Lobe" {
		t.Errorf("value %q changed before saving", v.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Reset"); !ok {
		t.Error("no Reset button with a changed draft")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if v.Peek() != "Lobe UI" || editing.Peek() || len(ended) != 1 {
		t.Errorf("after Enter: value %q editing %v ended %q", v.Peek(), editing.Peek(), ended)
	}
}

func TestEditableTextEscapeCancels(t *testing.T) {
	v, editing := ui.NewSignal("Lobe"), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20), style.Width(360)).Children(func() {
			EditableTextSignal(v, editing, EditableTextProps{})
		})
	}, 400, 200)
	clickRole(t, tt, ui.RoleButton, "Edit")
	tt.Type("!!")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if v.Peek() != "Lobe" || editing.Peek() {
		t.Errorf("after Escape: value %q editing %v", v.Peek(), editing.Peek())
	}
	editing.Set(true)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "")
	if !ok || !info.Focused {
		t.Fatal("externally reopening the editor did not focus its input")
	}
	if info.Value != "Lobe" {
		t.Errorf("editing started from outside shows %q, want the value, not the cancelled draft", info.Value)
	}
	v.Set("Lobe Hub")
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleTextField, ""); info.Value != "Lobe Hub" {
		t.Errorf("draft after an external assignment = %q, want Lobe Hub", info.Value)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Lobe UI")
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != "Lobe UI" || editing.Peek() {
		t.Errorf("after reopening and typing: value %q, editing %v", v.Peek(), editing.Peek())
	}
}
