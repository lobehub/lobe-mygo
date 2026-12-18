package nav

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type PaginationAlign int

const (
	AlignNone PaginationAlign = iota
	AlignStart
	AlignCenter
	AlignEnd
)

type PaginationProps struct {
	// Total is the number of items paged through.
	Total int
	// PageSize is how many items a page holds: 10 when zero.
	PageSize int
	// ShowLessItems shows one page on each side of the current page instead of two, and the
	// ellipses jump 3 pages instead of 5.
	ShowLessItems bool
	// ShowTotal, if set, gives the text before the pages from the total and the 1-based range of
	// items on the current page.
	ShowTotal func(total, from, to int) string
	// HideOnSinglePage hides the pager when every item fits on one page.
	HideOnSinglePage bool
	// Disabled dims the pager and keeps its pages from being chosen.
	Disabled bool
	// Size is Middle (28 DIP items) or Small (24).
	Size theme.Size
	// Align stretches the pager across its parent and puts it at the start, center or end.
	Align PaginationAlign
}

type pageItem int

const (
	ellipsisPrev pageItem = -1
	ellipsisNext pageItem = -2
)

func pageItems(current, count, buffer int) []pageItem {
	if count <= 1 {
		return []pageItem{1}
	}
	items := []pageItem{1}
	start, end := max(2, current-buffer), min(count-1, current+buffer)
	if start > 2 {
		items = append(items, ellipsisPrev)
	}
	for p := start; p <= end; p++ {
		items = append(items, pageItem(p))
	}
	if end < count-1 {
		items = append(items, ellipsisNext)
	}
	return append(items, pageItem(count))
}

var pageTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})

// Pagination pages through p.Total items, with current holding the 1-based page shown: previous and
// next buttons, the first and last pages, the pages around the current one, and ellipses between
// that jump several pages and show a double chevron under the pointer.
func Pagination(current *ui.Signal[int], p PaginationProps) ui.Element {
	tk := theme.TokensOf()
	size := p.PageSize
	if size <= 0 {
		size = 10
	}
	count := max(1, (p.Total+size-1)/size)
	buffer, jump := 2, 5
	if p.ShowLessItems {
		buffer, jump = 1, 3
	}
	side, fontSize := float32(28), float32(13)
	if p.Size == theme.Small {
		side, fontSize = 24, 12
	}

	root := ui.Row().Style(s.Gap(4), s.Align(s.Center)).Label(l10n.Text("pagination"))
	if p.HideOnSinglePage && count == 1 {
		return root
	}
	switch p.Align {
	case AlignStart:
		root.Style(s.AlignSelf(s.Stretch)).Style(s.Justify(s.Start))
	case AlignCenter:
		root.Style(s.AlignSelf(s.Stretch)).Style(s.Justify(s.Center))
	case AlignEnd:
		root.Style(s.AlignSelf(s.Stretch)).Style(s.Justify(s.End))
	}
	clamp := func(page int) int { return min(max(page, 1), count) }
	ui.Watch(current.Get, func(page, _ int) { current.Set(clamp(page)) })
	goTo := func(page int) { current.Set(clamp(page)) }

	button := func(label string, disabled, selected bool) ui.Element {
		b := ui.ButtonBase().Label(label).Disabled(disabled).Style(s.Height(side), s.MinWidth(side), s.Padding(0, 6, 0, 6), s.Radius(tk.BorderRadius), s.Justify(s.Center), s.Align(s.Center), s.FontSize(fontSize), s.FontWeight(500)).Style(pageTransition)
		fg := tk.TextSecondary
		if selected {
			fg = tk.Text
			b.Style(s.Background(tk.FillSecondary), s.FontWeight(600))
		}
		if disabled {
			fg = tk.TextQuaternary
			b.Style(s.Cursor(s.CursorDefault))
		} else {
			b.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(tk.FillTertiary), s.TextColor(tk.Text)))
		}
		return b.Style(s.TextColor(fg))
	}

	root.Children(func() {
		ui.DynamicOn(func() int { return clamp(current.Get()) }, func(current int) {
			if p.ShowTotal != nil {
				from, to := (current-1)*size+1, min(current*size, p.Total)
				if p.Total == 0 {
					from = 0
				}
				ui.Text(p.ShowTotal(p.Total, from, to)).Style(s.FontSize(12), s.TextColor(tk.TextTertiary), s.Margin(0, 8, 0, 0))
			}
			prev := button(l10n.Text("paginationPrevious"), p.Disabled || current == 1, false)
			prev.Children(func() { ui.Icon(lucide.ChevronLeft()).Style(s.FontSize(fontSize + 3)) })
			prev.OnClick(func() { goTo(current - 1) })
			for _, it := range pageItems(current, count, buffer) {
				switch it {
				case ellipsisPrev, ellipsisNext:
					label, icon, target := l10n.Format("paginationNextPages", map[string]any{"count": jump}), lucide.ChevronsRight, current+jump
					if it == ellipsisPrev {
						label, icon, target = l10n.Format("paginationPreviousPages", map[string]any{"count": jump}), lucide.ChevronsLeft, current-jump
					}
					e := ui.ButtonBase().Key(int(it)).Label(label).Disabled(p.Disabled).Style(s.Width(side), s.Height(side), s.Radius(tk.BorderRadius), s.Justify(s.Center), s.Align(s.Center))
					hover := ui.NewSignal(false)
					e.Style(s.TextColor(tk.TextQuaternary))
					if p.Disabled {
						e.Style(s.Cursor(s.CursorDefault))
					} else {
						e.Style(s.Cursor(s.CursorPointer), s.Hover(s.TextColor(tk.Text)))
						e.OnHover(hover.Set)
					}
					e.Children(func() {
						ui.Show(hover.Get, func() {
							ui.Icon(icon()).Style(s.FontSize(14))
						}, func() {
							ui.Text("•••").Style(s.FontSize(8), s.LetterSpacing(2), s.Margin(0, 0, 0, 2))
						})
					})
					e.OnClick(func() {
						goTo(target)
					})
				default:
					page := int(it)
					b := button(strconv.Itoa(page), p.Disabled, page == current)
					b.Selected(page == current).Children(func() { ui.Text(strconv.Itoa(page)).Style(s.FontFeatures("tnum")) })
					b.OnClick(func() { goTo(page) })
				}
			}
			next := button(l10n.Text("paginationNext"), p.Disabled || current == count, false)
			next.Children(func() { ui.Icon(lucide.ChevronRight()).Style(s.FontSize(fontSize + 3)) })
			next.OnClick(func() { goTo(current + 1) })
		})
	})
	return root
}
