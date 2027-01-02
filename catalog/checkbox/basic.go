package checkbox

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var agreed = ui.NewSignal(false)

func Basic() {
	choice.Checkbox(agreed, "I agree to the terms", choice.CheckboxProps{})
}
