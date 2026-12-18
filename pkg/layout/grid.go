package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type GridProps struct {
	// MaxItemWidth is the narrowest a column goes before the grid drops one: 240 DIPs when zero.
	MaxItemWidth float32
	// MaxColumns is the most columns the grid shows, however wide it is: 3 when zero.
	MaxColumns int
	// Gap is the room between columns and rows: 14 DIPs when zero.
	Gap float32
}

// Grid lays its children out in columns of equal width: as many as fit at MaxItemWidth or wider,
// up to MaxColumns, and at least one. It fills the width it is given; build the items in its
// Children.
func Grid(p GridProps) ui.Element {
	itemWidth, maxColumns, gap := p.MaxItemWidth, p.MaxColumns, p.Gap
	if itemWidth == 0 {
		itemWidth = 240
	}
	if maxColumns == 0 {
		maxColumns = 3
	}
	if gap == 0 {
		gap = 14
	}
	g := ui.Box().Style(s.AlignSelf(s.Stretch), s.Gap(gap))
	size := g.Size()
	columns := ui.NewMemo(func() int {
		return max(1, min(maxColumns, int((size.Get().Width+gap)/(itemWidth+gap))))
	})
	return g.Style(s.Columns(func() s.TrackList { return s.Repeat(columns.Get(), s.Fr(1)) }))
}
