package motion

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func Springs() {
	played := ui.NewSignal(false)
	tk := theme.TokensOf()
	springs := []struct {
		name string
		anim ui.Animation
	}{
		{"Smooth", motion.Smooth(600 * time.Millisecond)},
		{"Snappy", motion.Snappy(600 * time.Millisecond)},
		{"Bouncy", motion.Bouncy(600 * time.Millisecond)},
		{"SwitchThumb", motion.SwitchThumb},
	}
	ui.Column().Style(style.Gap(10), style.Width(420)).Children(func() {
		for _, s := range springs {
			ui.Row().Key(s.name).Style(style.Gap(12)).Children(func() {
				ui.Text(s.name).Style(style.Width(90), style.FontSize(tk.FontSizeSM), style.TextColor(tk.TextSecondary))
				track := ui.Box().Style(style.Grow(1), style.Height(20), style.Radius(10), style.Background(tk.FillTertiary))
				track.Children(func() {
					dot := ui.Box().Style(style.Width(20), style.Height(20), style.Radius(10), style.Background(tk.Primary))
					x := ui.AnimateTo(func() float32 {
						if played.Get() {
							return 290
						}
						return 0
					}, s.anim)
					dot.Style(style.X(x.Get))
				})
			})
		}
	})
	action.Button("Play", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
		played.Set(!played.Peek())
	})
}
