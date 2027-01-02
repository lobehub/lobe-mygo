package home

import (
	_ "embed"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	//go:embed logo.png
	logoPNG []byte
	//go:embed og-art.png
	ogArtPNG []byte
	//go:embed banner-art.png
	bannerArtPNG []byte
)

func decoded(b []byte) func() ui.ImageSource {
	return sync.OnceValue(func() ui.ImageSource {
		img, err := ui.DecodeImage(b)
		if err != nil {
			panic(err)
		}
		return img
	})
}

var (
	logo      = decoded(logoPNG)
	ogArt     = decoded(ogArtPNG)
	bannerArt = decoded(bannerArtPNG)
)

var (
	ogHeadline    = [2]string{"The UI Kit For", "Native Go Apps"}
	ogDescription = [2]string{"LobeHub's open-source Go component library for", "native desktop apps, drawn on the GPU."}
)

var bangs = []struct {
	color string
	tilt  float32
}{{"#589CBC", 7}, {"#E67183", 9}, {"#40A844", 4}, {"#B2913B", 11}, {"#7777AA", -8}}

func bangMarks(k float32) {
	ui.Row().Style(s.Gap(7 * k)).Children(func() {
		for i, b := range bangs {
			color := s.Hex(b.color)
			ui.Column().Key(i).Style(s.Gap(5*k), s.Align(s.Center)).Style(s.Rotate(b.tilt)).Children(func() {
				ui.Box().Style(s.Width(14*k), s.Height(46*k), s.Radius(2*k), s.Background(color))
				ui.Box().Style(s.Width(14*k), s.Height(13*k), s.Radius(2*k), s.Background(color))
			})
		}
	})
}

// OG is the site's social preview, after lobe-ui's: the name and promise on the left over an
// illustration of the LobeHub mascot juggling MyGo's five marks.
func OG() {
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#050505")), s.Overflow(s.Clip)).Children(func() {
		ui.Image(ogArt).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(1280), s.Height(640)).Label("art")
		ogText()
	})
}

// Banner is the README's header, after lobe-ui's: the social card's text over a wider cut of the
// art, on a rounded card whose corners stay transparent.
func Banner() {
	ui.Box().Style(s.Width(1474), s.Height(602), s.Radius(24), s.Background(s.Hex("#050505")), s.Overflow(s.Clip)).Children(func() {
		ui.Image(bannerArt).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(1474), s.Height(602)).Label("banner-art")
		ogText()
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Radius(24), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.12))).IgnoreInput(true)
	})
}

func ogText() {
	white, grey := s.Hex("#FFFFFF"), s.Hex("#9B9BA1")
	ui.Column().Style(s.Position(s.Absolute), s.Left(64), s.Top(104)).Children(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Image(logo).Style(s.Width(56), s.Height(56))
			ui.Text("/").Style(s.FontSize(40), s.TextColor(s.Hex("#5A5A60")))
			bangMarks(0.62)
			ui.Text("lobe-mygo").Style(s.Font("Menlo"), s.FontSize(34), s.FontWeight(700), s.TextColor(white))
		})
	})
	ui.Column().Style(s.Position(s.Absolute), s.Left(64), s.Top(222)).Children(func() {
		for i, line := range ogHeadline {
			ui.Text(line).Key(i).Style(s.Font("Helvetica Neue"), s.FontSize(76), s.FontWeight(700), s.LetterSpacing(-1.5), s.LineHeight(1.12), s.TextColor(white))
		}
	})
	ui.Column().Style(s.Position(s.Absolute), s.Left(64), s.Top(486)).Children(func() {
		for i, line := range ogDescription {
			ui.Text(line).Key(i).Style(s.FontSize(23), s.LineHeight(1.5), s.TextColor(grey))
		}
	})
}
