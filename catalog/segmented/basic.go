package segmented

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
)

var period = ui.NewSignal(0)

func Basic() {
	action.Segmented(period, []string{"Daily", "Weekly", "Monthly", "Yearly"}, action.SegmentedProps{})
}
