//go:build !js

package display

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func TestImageViewerCopiesCurrentGalleryImage(t *testing.T) {
	tt := galleryTester()
	one, _ := tt.Find("one")
	tt.ClickAt(ui.Point{X: one.X + 40, Y: one.Y + 40})
	tt.Advance(time.Second)
	clickTitle(t, tt, "Next image")
	clickTitle(t, tt, "Rotate right")
	picture := viewerClipboardPNG(t, tt)
	if got := picture.Bounds(); got != image.Rect(0, 0, 400, 200) {
		t.Errorf("copied dimensions %v, want the original 400×200 image", got)
	}
	if got := color.NRGBAModel.Convert(picture.At(0, 0)); got != (color.NRGBA{R: green.R, G: green.G, B: green.B, A: 255}) {
		t.Errorf("copied pixel %v, want the second image's green pixel", got)
	}
}

func TestImageViewerCopiesSVGTransparency(t *testing.T) {
	src := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="20" height="20" fill="#ff0000"/></svg>`))
	tt := imageTester(src, ImageProps{Size: 80})
	openPreview(t, tt)
	picture := viewerClipboardPNG(t, tt)
	if got := picture.Bounds(); got != image.Rect(0, 0, 40, 20) {
		t.Errorf("copied dimensions %v, want 40×20", got)
	}
	if got := color.NRGBAModel.Convert(picture.At(10, 10)); got != (color.NRGBA{R: 255, A: 255}) {
		t.Errorf("copied pixel %v, want a red pixel from the SVG", got)
	}
	if _, _, _, a := picture.At(30, 10).RGBA(); a != 0 {
		t.Errorf("copied alpha %d, want a transparent pixel", a)
	}
}

func viewerClipboardPNG(t *testing.T, tt *ui.Tester) image.Image {
	t.Helper()
	clickTitle(t, tt, "Copy image")
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
		tt.Frame()
		data, err := tt.ClipboardData().Read(transfer.PNG)
		if err == nil {
			picture, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("invalid clipboard PNG: %v", err)
			}
			return picture
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("the clipboard did not receive a PNG")
	return nil
}
