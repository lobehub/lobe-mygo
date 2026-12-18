package field

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type InputOTPProps struct {
	// Length is how many characters the code has: 6 when zero.
	Length int
	// Alphanumeric takes letters as well as digits.
	Alphanumeric bool
	// Variant picks the cells' surface, as Input's.
	Variant InputVariant
	// Size sets the cells' height (24, 32 or 40) and font size, as Input's.
	Size theme.Size
	// OnComplete runs with the code once all of its characters are in.
	OnComplete func(code string)
}

// InputOTP edits a one-time code in a row of cells, one character each, which typing fills from the
// first and Backspace empties from the last. It returns the text input behind the cells.
func InputOTP(value *ui.Signal[string], p InputOTPProps) ui.Element {
	tk := theme.TokensOf()
	n := p.Length
	if n <= 0 {
		n = 6
	}
	sanitize := func(raw string) string {
		var clean []rune
		for _, r := range raw {
			if len(clean) == n {
				break
			}
			if unicode.IsDigit(r) || p.Alphanumeric && (unicode.IsLetter(r)) {
				clean = append(clean, r)
			}
		}
		return string(clean)
	}
	draft, focused := ui.NewSignal(sanitize(value.Peek())), ui.NewSignal(false)
	ui.Watch(value.Get, func(code, _ string) {
		clean := sanitize(code)
		value.Set(clean)
		draft.Set(clean)
	})
	root := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.AlignSelf(s.Start), s.NoShrink(true))
	var input ui.Element
	root.Children(func() {
		input = ui.TextInputBase(draft).MaxLength(n).OnChange(func() {
			before, code := value.Peek(), sanitize(draft.Peek())
			value.Set(code)
			draft.Set(code)
			if code != before && len([]rune(code)) == n && p.OnComplete != nil {
				p.OnComplete(code)
			}
		}).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Opacity(0)).
			FocusRing(false).OnFocus(focused.Set)
		for i := range n {
			cell := fieldRow(tk, p.Size).Key(i).Style(s.Width(32), s.Padding(0), s.Justify(s.Center)).IgnoreInput(true)
			styleField(cell, p.Variant, nil, func() bool {
				k := len([]rune(draft.Get()))
				return focused.Get() && (i == k || i == n-1 && k == n)
			})
			cell.Children(func() {
				ui.Text(func() string {
					if code := []rune(draft.Get()); i < len(code) {
						return string(code[i])
					}
					return ""
				}).Style(s.FontFeatures("tnum"))
			})
		}
	})
	return input
}
