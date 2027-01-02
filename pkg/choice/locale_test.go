package choice

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

func TestColorSwatchesSpeakChinese(t *testing.T) {
	v := ui.NewSignal(s.Hex("#f5222d"))
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() {
			ColorSwatches(v, ColorSwatchesProps{Colors: []ColorSwatch{{Color: v.Peek(), Title: "Red"}}, EnableColorPicker: true})
		})
	}, 300, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "自定义颜色"); !ok {
		t.Errorf("no 自定义颜色 button in %+v", tt.AccessAll())
	}
}
