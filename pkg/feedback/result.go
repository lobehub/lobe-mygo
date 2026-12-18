package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ResultStatus int

const (
	ResultInfo ResultStatus = iota
	ResultSuccess
	ResultWarning
	ResultError
)

type ResultProps struct {
	// Status picks the icon and its color.
	Status ResultStatus
	// Title and SubTitle say what happened.
	Title, SubTitle string
	// Icon replaces the status's icon, without its circle.
	Icon *ui.SVG
	// Extra builds the actions below, as buttons.
	Extra func()
}

// Result shows the outcome of an operation: an icon in a tinted circle, a title, a subtitle and
// actions, centered.
func Result(p ResultProps) ui.Element {
	tk := theme.TokensOf()
	glyph, fg, bg := lucide.Info(), tk.TextSecondary, tk.FillTertiary
	switch p.Status {
	case ResultSuccess:
		glyph, fg, bg = lucide.Check(), tk.Success, tk.Success.Alpha(0.12)
	case ResultWarning:
		glyph, fg, bg = lucide.TriangleAlert(), tk.Warning, tk.Warning.Alpha(0.12)
	case ResultError:
		glyph, fg, bg = lucide.X(), tk.Error, tk.Error.Alpha(0.12)
	}
	root := ui.Column().Style(s.Gap(6), s.Padding(16, 8), s.Align(s.Center), s.Width(s.Fill))
	root.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(s.FontSize(72), s.TextColor(fg), s.Margin(0, 0, 12, 0))
		} else {
			ui.Row().Style(s.Width(72), s.Height(72), s.Radius(36), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.TextColor(fg), s.Margin(0, 0, 12, 0), s.NoShrink(true)).
				Children(func() { ui.Icon(glyph).Style(s.FontSize(36)) })
		}
		if p.Title != "" {
			ui.Text(p.Title).Style(s.FontSize(20), s.FontWeight(600), s.TextColor(tk.Text), s.TextAlign(s.Center))
		}
		if p.SubTitle != "" {
			ui.Text(p.SubTitle).Style(s.FontSize(13), s.TextColor(tk.TextTertiary), s.TextAlign(s.Center), s.MaxWidth(13*0.55*36))
		}
		if p.Extra != nil {
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Justify(s.Center), s.Align(s.Center), s.Margin(10, 0, 0, 0)).Children(p.Extra)
		}
	})
	return root
}
