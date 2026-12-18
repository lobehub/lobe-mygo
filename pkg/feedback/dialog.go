package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
)

func present(open *ui.Signal[bool], color s.Color, build func(backdrop, panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// The panel is a child of the backdrop. Fade the mask's color so the
		// panel keeps its own opacity and exit duration.
		clear := s.Of(s.Background(color.Alpha(0)), s.Opacity(1))
		backdrop.Style(s.Background(color), s.Enter(clear), s.Exit(clear),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: motion.SoftEase}, Colors: true}))
		build(backdrop, panel)
	})
}
