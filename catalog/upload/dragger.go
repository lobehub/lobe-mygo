package upload

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

type picture struct {
	name string
	src  ui.ImageSource
}

func Dragger() {
	root := ui.Column().Style(s.Gap(16), s.Width(420))
	pics := ui.NewSignalFunc([]picture(nil), nil)
	root.Children(func() {
		field.Upload(field.UploadProps{
			Dragger: true, Multiple: true, MaxCount: 6, Accept: "image/*",
			Description: "PNG, JPG or GIF, up to 6 at once",
			OnFiles: func(files []field.File) {
				current := pics.Peek()
				for _, f := range files {
					data, err := f.ReadAll()
					if err != nil {
						continue
					}
					if img, err := ui.DecodeImage(data); err == nil {
						current = append(current, picture{f.Name, img})
					}
				}
				pics.Set(current)
			},
		}, nil)
		ui.Show(func() bool { return len(pics.Get()) > 0 }, func() {
			display.ImageGroup(func(g *display.ImageGallery) {
				ui.Dynamic(func() {
					for i, p := range pics.Get() {
						display.Image(p.src, display.ImageProps{Size: 64, Alt: p.name, Gallery: g}).Key(i)
					}
				})
			}).Style(s.Direction(s.Horizontal)).Style(s.Wrap(true)).Style(s.Gap(8))
		})
	})
}
