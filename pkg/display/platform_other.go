//go:build !js

package display

import (
	"runtime"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func appleDevice() bool { return runtime.GOOS == "darwin" || runtime.GOOS == "ios" }

func browserOnMac() bool { return false }

func imageClipboardAvailable() bool { return true }

func writeImageClipboard(c *ui.Context, src ui.ImageSource, dark bool, done func()) {
	prepareImagePNG(c, src, dark, func(data []byte) {
		if len(data) != 0 {
			c.Clipboard().SetData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
		}
		done()
	})
}
