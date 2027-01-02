package nav

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func pagerTester(cur *ui.Signal[int], p PaginationProps) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20)).Children(func() { Pagination(cur, p) })
	}, 600, 100)
}

func clickRole(t *testing.T, tt *ui.Tester, r ui.AccessRole, name string) {
	t.Helper()
	info, ok := tt.AccessByRole(r, name)
	if !ok {
		t.Fatalf("no %v %q; texts %q", r, name, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Frame()
}

func TestPaginationPagesAndEllipses(t *testing.T) {
	cur := ui.NewSignal(10)
	tt := pagerTester(cur, PaginationProps{Total: 500})
	for _, s := range []string{"1", "8", "9", "10", "11", "12", "50"} {
		if !tt.HasText(s) {
			t.Errorf("no page %s in %q", s, tt.Texts())
		}
	}
	if tt.HasText("7") || tt.HasText("13") {
		t.Errorf("pages beyond two either side show: %q", tt.Texts())
	}
	clickRole(t, tt, ui.RoleButton, "Next 5 pages")
	if cur.Peek() != 15 {
		t.Errorf("jump forward: %d, want 15", cur.Peek())
	}
	clickRole(t, tt, ui.RoleButton, "Previous page")
	if cur.Peek() != 14 {
		t.Errorf("previous: %d", cur.Peek())
	}
	tt.Click("50")
	tt.Frame()
	if cur.Peek() != 50 {
		t.Errorf("clicking 50: %d", cur.Peek())
	}
	clickRole(t, tt, ui.RoleButton, "Next page")
	if cur.Peek() != 50 {
		t.Errorf("next on the last page moved to %d", cur.Peek())
	}
}

func TestPaginationTotalAndSmallCounts(t *testing.T) {
	cur := ui.NewSignal(2)
	tt := pagerTester(cur, PaginationProps{Total: 45, PageSize: 20, ShowTotal: func(total, from, to int) string {
		return fmt.Sprintf("%d-%d of %d", from, to, total)
	}})
	if !tt.HasText("21-40 of 45") {
		t.Errorf("texts %q, want the range", tt.Texts())
	}
	_, three := tt.AccessByRole(ui.RoleButton, "3")
	_, four := tt.AccessByRole(ui.RoleButton, "4")
	if !three || four {
		t.Errorf("45 items by 20: %q, want pages 1–3", tt.Texts())
	}
	one := ui.NewSignal(1)
	tt = pagerTester(one, PaginationProps{Total: 5, HideOnSinglePage: true})
	if _, ok := tt.AccessByRole(ui.RoleButton, "1"); ok {
		t.Error("a single page shows despite HideOnSinglePage")
	}
}

func TestPaginationFollowsExternalPage(t *testing.T) {
	current := ui.NewSignal(1)
	tt := pagerTester(current, PaginationProps{Total: 500, ShowTotal: func(total, from, to int) string {
		return fmt.Sprintf("%d-%d of %d", from, to, total)
	}})
	current.Set(20)
	tt.Frame()
	if !tt.HasText("191-200 of 500") || tt.HasText("1-10 of 500") {
		t.Fatalf("external page left texts %q", tt.Texts())
	}
	clickRole(t, tt, ui.RoleButton, "Next page")
	if current.Peek() != 21 {
		t.Fatalf("Next changed the external page to %d, want 21", current.Peek())
	}
}
