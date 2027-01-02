package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

func Variants() {
	variants := []struct {
		name    string
		variant display.TagVariant
	}{
		{"Filled", display.TagFilled},
		{"Outlined", display.TagOutlined},
		{"Borderless", display.TagBorderless},
		{"Solid", display.TagSolid},
	}
	for _, color := range []display.TagColor{"", display.TagBlue, display.TagError} {
		ui.Row().Style(s.Gap(8)).Children(func() {
			for _, v := range variants {
				display.Tag(v.name, display.TagProps{Variant: v.variant, Color: color})
			}
		})
	}
}
