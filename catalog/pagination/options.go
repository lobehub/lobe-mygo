package pagination

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var optionPages = []*ui.Signal[int]{ui.NewSignal(3), ui.NewSignal(10), ui.NewSignal(2), ui.NewSignal(4)}

func Options() {
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		nav.Pagination(optionPages[0], nav.PaginationProps{Total: 85, PageSize: 20,
			ShowTotal: func(total, from, to int) string { return fmt.Sprintf("%d-%d of %d items", from, to, total) }}).Key("total")
		nav.Pagination(optionPages[1], nav.PaginationProps{Total: 500, ShowLessItems: true}).Key("less")
		nav.Pagination(optionPages[2], nav.PaginationProps{Total: 120, Size: theme.Small}).Key("small")
		nav.Pagination(optionPages[3], nav.PaginationProps{Total: 120, Disabled: true}).Key("disabled")
	})
}
