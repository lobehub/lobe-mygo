package upload

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Basic() {
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Gap(12), s.Width(360))
	files := ui.NewSignalFunc([]field.File(nil), nil)
	root.Children(func() {
		ui.Row().Children(func() {
			up := field.Upload(field.UploadProps{Multiple: true, OnFiles: func(f []field.File) { files.Set(append(files.Peek(), f...)) }},
				func() {
					ui.Icon(lucide.Upload()).Style(s.FontSize(14))
					ui.Text("Choose files").Style(s.SingleLine(true))
				})
			action.StyleButton(up, "", action.ButtonProps{})
		})
		ui.Dynamic(func() {
			for i, f := range files.Get() {
				ui.Row().Key(i).Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Icon(lucide.File()).Style(s.FontSize(14), s.TextColor(tk.TextTertiary))
					ui.Text(f.Name).Style(s.FontSize(13), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
					ui.Text(sizeOf(f.Size)).Style(s.FontSize(12), s.TextColor(tk.TextTertiary), s.FontFeatures("tnum"))
					action.ActionIcon(lucide.X(), action.ActionIconProps{Size: theme.Small}).Label("Remove " + f.Name).OnClick(func() {
						current := files.Peek()
						files.Set(append(current[:i:i], current[i+1:]...))
					})
				})
			}
		})
	})
}

func sizeOf(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
