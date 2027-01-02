package action

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type CopyButtonProps struct {
	// Variant picks the surface, as ActionIcon's.
	Variant ActionIconVariant
	// Size sets the button and icon size, as ActionIcon's.
	Size theme.Size
	// Icon replaces the copy icon.
	Icon *ui.SVG
}

const copiedFor = 2 * time.Second

// CopyButton copies content to the clipboard when clicked, and shows a check and says "Copied"
// for two seconds after.
func CopyButton(content string, p CopyButtonProps) ui.Element {
	c := ui.Current()
	b := ui.ButtonBase()
	copied := ui.NewSignal(false)
	var cancel func()
	b.OnClick(func() {
		c.WriteClipboard(content)
		copied.Set(true)
		if cancel != nil {
			cancel()
		}
		cancel = c.After(copiedFor, func() { copied.Set(false) })
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	icon := p.Icon
	if icon == nil {
		icon = lucide.Copy()
	}
	copyTitle, copiedTitle := l10n.Text("copy"), l10n.Text("copied")
	return styleActionIcon(b, func() *ui.SVG {
		if copied.Get() {
			return lucide.Check()
		}
		return icon
	}, func() string {
		if copied.Get() {
			return copiedTitle
		}
		return copyTitle
	}, copied.Get, ActionIconProps{Variant: p.Variant, Size: p.Size})
}
