package display

import (
	"bytes"
	"image/png"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func copyableImage(src ui.ImageSource) bool {
	switch src.(type) {
	case *ui.Bitmap, *ui.SVG:
		w, h := ui.ImageSize(src)
		return w > 0 && h > 0 && w <= 16384 && h <= 16384
	default:
		return false
	}
}

// prepareImagePNG renders the current source at its natural size, with transparency.
func prepareImagePNG(c *ui.Context, src ui.ImageSource, dark bool, finish func([]byte)) {
	w, h := ui.ImageSize(src)
	// Build the isolated frame after the click handler, while the view can safely
	// read the source. PNG compression needs only the resulting pixels.
	c.Post(func() {
		theme := *ui.LightTheme()
		if dark {
			theme = *ui.DarkTheme()
		}
		theme.Background = style.Transparent
		pixels := ui.Render(func() {
			ui.Current().SetTheme(&theme)
			ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill))
		}, int(math.Ceil(float64(w))), int(math.Ceil(float64(h))), 1)
		if pixels.Bounds().Empty() {
			finish(nil)
			return
		}
		go func() {
			var buf bytes.Buffer
			encoder := png.Encoder{CompressionLevel: png.BestSpeed}
			if err := encoder.Encode(&buf, pixels); err != nil {
				c.Post(func() { finish(nil) })
				return
			}
			c.Post(func() { finish(buf.Bytes()) })
		}()
	})
}
