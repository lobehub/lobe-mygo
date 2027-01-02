package guidecard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		for i, v := range []layout.BlockVariant{layout.BlockFilled, layout.BlockOutlined, layout.BlockBorderless} {
			layout.GuideCard(layout.GuideCardProps{Variant: v, Shadow: v == layout.BlockOutlined,
				Title: "Meet your agents", Desc: "Agents remember your context and pick up where you left off."}).Key(i).Style(s.Width(220))
		}
	})
}
