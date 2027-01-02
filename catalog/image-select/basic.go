package imageselect

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

func Basic() {
	root := ui.Column()
	mode := ui.NewSignal("auto")
	root.Children(func() {
		choice.ImageSelect(mode, choice.ImageSelectProps[string]{Options: []choice.ImageSelectItem[string]{
			{Value: "light", Label: "Light", Icon: lucide.Sun, Image: lightPreview()},
			{Value: "dark", Label: "Dark", Icon: lucide.Moon, Image: darkPreview()},
			{Value: "auto", Label: "System", Icon: lucide.Monitor, Image: autoPreview()},
		}})
	})
}
