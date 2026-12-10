package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func TestContextMenuOpensOnRightClick(t *testing.T) {
	var chosen []string
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(20).Children(func() {
			target := ui.Box(c).Size(200, 100).Label("file")
			if k := ContextMenu(c, target, DropdownMenuProps{Items: []MenuItem{{Key: "rename", Label: "Rename"}, {Key: "delete", Label: "Delete", Danger: true}}}); k != "" {
				chosen = append(chosen, k)
			}
		})
	}, 400, 300)
	if tt.HasText("Rename") {
		t.Fatal("menu shows before a right click")
	}
	tt.RightClickAt(120, 70)
	tt.Advance(time.Second)
	tt.Frame()
	r, ok := tt.Find("Rename")
	if !ok {
		t.Fatalf("no menu after right click: %q", tt.Texts())
	}
	if r.X < 120 || r.Y < 70 {
		t.Errorf("menu at %+v, want it where the click was", r)
	}
	tt.Click("Delete")
	tt.Advance(time.Second)
	tt.Frame()
	if len(chosen) != 1 || chosen[0] != "delete" || tt.HasText("Rename") {
		t.Errorf("chosen %q, texts %q", chosen, tt.Texts())
	}
}

func TestContextMenuAccessibleName(t *testing.T) {
	t.Run("explicit_label", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Padding(20).Children(func() {
				target := ui.Box(c).Size(200, 100).Label("file")
				ContextMenu(c, target, DropdownMenuProps{
					Label: "File actions",
					Items: []MenuItem{{Key: "rename", Label: "Rename"}},
				})
			})
		}, 400, 300)
		tt.RightClickAt(120, 70)
		tt.Advance(time.Second)
		tt.Frame()
		menu, ok := tt.AccessByRole(ui.RoleMenu, "")
		if !ok || menu.Name != "File actions" {
			t.Fatalf("RoleMenu = %+v (ok=%v), want Name File actions", menu, ok)
		}
	})

	t.Run("empty_label_leaves_target_role_unchanged", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Padding(20).Children(func() {
				target := ui.Box(c).Size(200, 100).Focusable().Label("file")
				ContextMenu(c, target, DropdownMenuProps{
					Items: []MenuItem{{Key: "rename", Label: "Rename"}},
				})
			})
		}, 400, 300)
		tt.RightClickAt(120, 70)
		tt.Advance(time.Second)
		tt.Frame()
		menu, ok := tt.AccessByRole(ui.RoleMenu, "")
		if !ok || menu.Name != "" {
			t.Fatalf("RoleMenu = %+v (ok=%v), want empty Name", menu, ok)
		}
		target, ok := tt.Access("file")
		if !ok || target.Role != ui.RoleGroup {
			t.Fatalf("target = %+v (ok=%v), want RoleGroup", target, ok)
		}
	})
}
