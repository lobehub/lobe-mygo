package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var picks = []*ui.Signal[int]{ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)}

func Variants() {
	options := []string{"List", "Board", "Calendar"}
	ui.Column().Style(s.Gap(12), s.Width(360), s.Align(s.Center)).Children(func() {
		action.Segmented(picks[0], options, action.SegmentedProps{Variant: action.SegmentedOutlined})
		action.Segmented(picks[1], options, action.SegmentedProps{Size: theme.Small})
		action.Segmented(picks[2], options, action.SegmentedProps{Size: theme.Large})
		action.Segmented(picks[3], options, action.SegmentedProps{Block: true})
	})
}
