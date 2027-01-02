//go:build js

package display

import (
	"strings"
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

func appleDevice() bool {
	nav := js.Global().Get("navigator")
	if nav.IsUndefined() {
		return false
	}
	p := nav.Get("platform")
	if p.Type() != js.TypeString || p.String() == "" {
		p = nav.Get("userAgent")
	}
	s := strings.ToLower(p.String())
	return strings.Contains(s, "mac") || strings.Contains(s, "iphone") || strings.Contains(s, "ipad")
}

func browserOnMac() bool { return isApple() }

func imageClipboardAvailable() bool {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		return false
	}
	clipboard := nav.Get("clipboard")
	return clipboard.Truthy() && clipboard.Get("write").Type() == js.TypeFunction &&
		js.Global().Get("ClipboardItem").Type() == js.TypeFunction
}

func writeImageClipboard(c *ui.Context, src ui.ImageSource, dark bool, done func()) {
	// MyGo's web clipboard adapter writes text. Start the browser's image
	// write during the click and resolve the PNG once it has been encoded.
	const mime = "image/png"
	global := js.Global()
	executor := js.FuncOf(func(_ js.Value, args []js.Value) any {
		resolve, reject := args[0], args[1]
		prepareImagePNG(c, src, dark, func(data []byte) {
			if len(data) == 0 {
				reject.Invoke(global.Get("Error").New("Could not encode the image"))
				return
			}
			array := global.Get("Uint8Array").New(len(data))
			js.CopyBytesToJS(array, data)
			resolve.Invoke(global.Get("Blob").New([]any{array}, map[string]any{"type": mime}))
		})
		return nil
	})
	png := global.Get("Promise").New(executor)
	executor.Release()
	item := global.Get("ClipboardItem").New(map[string]any{mime: png})
	var settle js.Func
	settle = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		settle.Release()
		c.Post(done)
		return nil
	})
	global.Get("navigator").Get("clipboard").Call("write", []any{item}).Call("then", settle, settle)
}
