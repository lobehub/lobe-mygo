package checkbox

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var fruits = []struct {
	name    string
	checked *ui.Signal[bool]
}{{"Apple", ui.NewSignal(true)}, {"Banana", ui.NewSignal(false)}, {"Cherry", ui.NewSignal(false)}}

func Group() {
	count := ui.NewMemo(func() int {
		count := 0
		for _, fruit := range fruits {
			if fruit.checked.Get() {
				count++
			}
		}
		return count
	})
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.DynamicOn(count.Get, func(count int) {
			all := ui.NewSignal(count == len(fruits))
			choice.Checkbox(all, "All fruits", choice.CheckboxProps{Indeterminate: count > 0 && count < len(fruits)}).OnChange(func() {
				for i := range fruits {
					fruits[i].checked.Set(all.Peek())
				}
			})
			ui.Row().Style(s.Gap(16), s.Padding(0, 24, 0, 24)).Children(func() {
				for i := range fruits {
					choice.Checkbox(fruits[i].checked, fruits[i].name, choice.CheckboxProps{}).Key(fruits[i].name)
				}
			})
		})
	})
}
