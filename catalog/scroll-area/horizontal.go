package scrollarea

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
)

var topics = []string{"Design", "Engineering", "Research", "Marketing", "Sales", "Support", "Finance", "Legal", "Operations", "People", "Data", "Security"}

func Horizontal() {
	layout.ScrollArea(layout.ScrollAreaProps{Direction: layout.Horizontal, Fade: true}, func() {
		ui.Row().Style(s.Gap(8), s.Padding(4, 4, 16, 4)).Children(func() {
			for _, topic := range topics {
				display.Tag(topic, display.TagProps{}).Key(topic)
			}
		})
	}).Style(s.Width(360)).Style(s.Height(48))
}
