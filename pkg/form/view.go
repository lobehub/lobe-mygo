package form

import (
	"context"
	"reflect"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type Variant int

const (
	Borderless Variant = iota
	Filled
	Outlined
)

type Layout int

const (
	// LayoutAuto takes the form's layout, which is Horizontal by default.
	LayoutAuto Layout = iota
	Horizontal
	Vertical
)

// Host is a *Form of any value type, as Group, Field and SubmitFooter take it.
type Host interface{ formHost() *host }

type Props[T any] struct {
	// Variant picks the groups' look: Borderless titles them over a line, Filled and Outlined box
	// them in cards that collapse.
	Variant Variant
	// Layout puts labels beside their controls (Horizontal) or above them (Vertical).
	Layout Layout
	// ItemMinWidth is the least width of a control beside its label; ItemMinWidthPercent, as a
	// percent of the field's row, raises it on wide rows, as Lobe UI's max(34%, 240px).
	ItemMinWidth        float32
	ItemMinWidthPercent float32
	// Gap spaces the groups: 16 DIPs, or 48 when Borderless, when zero.
	Gap float32
	// ValidateOn is when fields check their values; ValidateAuto by default.
	ValidateOn ValidateOn
	// OnSubmit gets the values once every field is valid. The values become the form's baseline
	// unless it returns an error.
	OnSubmit func(values T) error
	// OnValuesChange gets the values after a change, ChangeDebounce after the last one, as to
	// save as the user types.
	OnValuesChange func(values T)
	ChangeDebounce time.Duration
}

// View lays out the groups and fields content builds for f, and runs f's checks and submission.
func View[T any](f *Form[T], p Props[T], content func()) ui.Element {
	c := ui.Current()
	h := &f.host
	h.revision = ui.NewSignal(0)
	reset := ui.NewSignal(0)
	var cancelChange func()
	var finish func()
	h.wake = func() { c.Post(finish) }
	finish = func() {
		h.drain()
		if h.submitting && !h.busy() {
			h.submitting = false
			if !h.hasErrors() && p.OnSubmit != nil && p.OnSubmit(deepCopy(f.Values)) == nil {
				f.baseline = deepCopy(f.Values)
				for _, fs := range h.fields {
					fs.touched, fs.edited = false, false
				}
				h.submitCount = 0
			}
		}
		if h.changed {
			h.changed = false
			if cancelChange != nil {
				cancelChange()
			}
			if p.OnValuesChange != nil {
				if p.ChangeDebounce > 0 {
					cancelChange = c.After(p.ChangeDebounce, func() { p.OnValuesChange(deepCopy(f.Values)) })
				} else {
					p.OnValuesChange(deepCopy(f.Values))
				}
			}
		}
		h.refresh()
	}
	layout := p.Layout
	if layout == LayoutAuto {
		layout = Horizontal
	}
	h.view = viewSettings{variant: p.Variant, layout: layout, itemMinWidth: p.ItemMinWidth, itemMinWidthPercent: p.ItemMinWidthPercent, validateOn: p.ValidateOn}
	h.order = h.order[:0]
	h.groupFields = 0
	h.dirty = f.IsDirty
	h.reset = f.Reset
	h.resetView = func() {
		if cancelChange != nil {
			cancelChange()
			cancelChange = nil
		}
		h.order = h.order[:0]
		h.groupFields = 0
		reset.Set(reset.Peek() + 1)
		h.refresh()
	}
	h.submit = func() {
		h.validateAll()
		h.submitting = true
		finish()
	}
	ui.OnCleanup(func() {
		if cancelChange != nil {
			cancelChange()
		}
		h.wake, h.reset, h.resetView, h.submit = nil, nil, nil, nil
		h.revision = nil
		h.clear()
	})

	gap := p.Gap
	switch {
	case gap > 0:
	case p.Variant == Borderless:
		gap = 48
	default:
		gap = 16
	}
	root := ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
	root.Children(func() { ui.DynamicOn(reset.Get, func(int) { content() }) })
	return root
}

type FieldProps struct {
	// Name keys the field's state; a field without one only lays out its label and control.
	Name string
	// Label and Desc show beside the control, or above it in a vertical layout; Tag adds a small
	// tag after the label.
	Label, Desc, Tag string
	// Value is the field's value for validation. Use a func() any to read the current value.
	// The form watches signals read by the getter. For plain Go values, notify the form with
	// FieldChanged after the control writes the value.
	Value any
	// Required errs while Value is empty: "", nil, or an empty slice or map. RequiredText
	// replaces "This field is required".
	Required     bool
	RequiredText string
	// Validate returns the field's error, or "" when it is valid.
	Validate func() string
	// ValidateAsync checks the value off the UI thread once Validate passes, ValidateDebounce
	// after it changes; its context ends when a newer check starts.
	ValidateAsync    func(ctx context.Context, value any) string
	ValidateDebounce time.Duration
	// ValidateOn overrides the form's for this field.
	ValidateOn ValidateOn
	// Deps names fields whose changes check this one again once it was touched.
	Deps []string
	// Layout overrides the form's for this field.
	Layout Layout
	// MinWidth is the least width of the control beside its label.
	MinWidth float32
}

// Field lays out a control built by control with its label, description and error, and keeps the
// state of the field named p.Name: touched, edited, its error and its checks.
func Field(f Host, p FieldProps, control func()) ui.Element {
	tk := theme.TokensOf()
	h := f.formHost()
	layout := p.Layout
	if layout == LayoutAuto {
		layout = h.view.layout
	}
	if h.groupFields > 0 {
		line := tk.BorderSecondary.Alpha(0.66)
		if h.view.variant == Borderless {
			line = line.Alpha(0)
		}
		ui.Box().Key("divider-"+p.Name).Style(s.Height(1), s.AlignSelf(s.Stretch), s.Background(line))
	}
	h.groupFields++

	var root ui.Element
	if layout == Vertical {
		root = ui.Column().Key(p.Name).Style(s.Gap(8), s.Align(s.Stretch))
	} else {
		root = ui.Row().Key(p.Name).Style(s.Gap(12), s.Align(s.Center), s.Justify(s.SpaceBetween))
	}
	root.Style(s.Padding(16, 0)).Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		if p.Label != "" || p.Desc != "" {
			title := fieldTitle(tk, p)
			if layout == Horizontal {
				title.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinWidth(0))
			}
		}
		col := ui.Column().Style(s.Gap(4))
		if layout == Vertical {
			col.Style(s.Align(s.Stretch)).Style(s.AlignSelf(s.Stretch))
		} else {
			col.Style(s.Align(s.End)).Style(s.NoShrink(true))
			if p.MinWidth > 0 {
				col.Style(s.MinWidth(p.MinWidth))
			} else if h.view.itemMinWidth > 0 || h.view.itemMinWidthPercent > 0 {
				size := root.Size()
				col.Style(s.MinWidth(func() s.Length {
					return s.Px(max(h.view.itemMinWidth, size.Get().Width*h.view.itemMinWidthPercent/100))
				}))
			}
		}
		if p.Name != "" {
			if p.RequiredText == "" {
				p.RequiredText = l10n.Text("formRequired")
			}
			registered := h.register(p)
			col.OnFocusLeave(func() { h.checkEdit(p.Name, onBlur) })
			ui.OnCleanup(func() {
				if h.fields[p.Name] != registered {
					return
				}
				if registered.cancel != nil {
					registered.cancel()
				}
				delete(h.fields, p.Name)
				h.order = slices.DeleteFunc(h.order, func(name string) bool { return name == p.Name })
			})
			if current, ok := p.Value.(func() any); ok {
				ui.WatchFunc(current, func(_, _ any) {
					h.FieldChanged(p.Name)
				}, reflect.DeepEqual)
			}
		}
		col.Children(func() {
			control()
			if p.Name != "" {
				errText := func() string {
					h.revision.Get()
					return h.Error(p.Name)
				}
				ui.Show(func() bool { return errText() != "" }, func() {
					ui.Text(errText).Style(s.FontSize(12), s.TextColor(tk.Error))
				})
			}
		})
	})
	return root
}

func fieldTitle(tk *theme.Tokens, p FieldProps) ui.Element {
	return ui.Column().Style(s.Gap(8)).Children(func() {
		if p.Label != "" {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(p.Label).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Text))
				if p.Required {
					ui.Text("*").Style(s.FontSize(14), s.TextColor(tk.Error))
				}
				if p.Tag != "" {
					display.Tag(p.Tag, display.TagProps{Size: theme.Middle})
				}
			})
		}
		if p.Desc != "" {
			ui.Text(p.Desc).Style(s.FontSize(12), s.LineHeight(1.44), s.TextColor(tk.TextDescription))
		}
	})
}
