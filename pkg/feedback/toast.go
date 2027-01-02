package feedback

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ToastType int

const (
	ToastDefault ToastType = iota
	ToastInfo
	ToastSuccess
	ToastWarning
	ToastError
	ToastLoading
)

var toastTypeNames = []string{"", "info", "success", "warning", "error", "loading"}

type ToastProps struct {
	// ID names the toast: showing one with the ID of a toast on screen changes it. ShowToast makes
	// one up when it is empty.
	ID string
	// Title and Description are what the toast says; a toast with only a Description shows it in
	// primary text.
	Title, Description string
	// Type picks the icon and its color.
	Type ToastType
	// Timeout is how long the toast shows: 5 seconds when zero, until it is closed when negative.
	// The time stops while the pointer rests on the toasts.
	Timeout time.Duration
	// Action labels a button that runs OnAction and closes the toast, as Undo.
	Action   string
	OnAction func()
}

// ShowToast shows a toast in the ToastHost and returns its ID.
func ShowToast(o ToastProps) string {
	c := ui.Current()
	timeout := o.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	return c.AddToast(ui.Toast{
		ID: o.ID, Title: o.Title, Description: o.Description, Type: toastTypeNames[o.Type],
		Timeout: timeout, Action: o.Action, OnAction: o.OnAction,
	})
}

type ToastPlacement int

const (
	ToastBottomRight ToastPlacement = iota
	ToastBottomLeft
	ToastBottom
	ToastTopRight
	ToastTopLeft
	ToastTop
)

type ToastHostProps struct {
	// Placement is the corner, or the middle of the edge, the toasts stack in.
	Placement ToastPlacement
}

const (
	toastWidth = 360
	toastGap   = 12
	toastPeek  = 12
)

var toastStackMotion = ui.Animation{Duration: 400 * time.Millisecond, Ease: motion.ToastEase}

type toastLayer struct {
	id     string
	height ui.Reader[ui.Size]
}

type toastStack struct {
	layers   *ui.Signal[[]*toastLayer]
	expanded *ui.Signal[bool]
}

func (st toastStack) add(l *toastLayer) {
	layers := slices.Clone(st.layers.Peek())
	i := slices.IndexFunc(layers, func(other *toastLayer) bool { return other.id == l.id })
	if i >= 0 {
		layers[i] = l
	} else {
		layers = append(layers, l)
	}
	st.layers.Set(layers)
}

func (st toastStack) remove(l *toastLayer) {
	layers := st.layers.Peek()
	if i := slices.Index(layers, l); i >= 0 {
		st.layers.Set(slices.Delete(slices.Clone(layers), i, i+1))
	}
}

func (st toastStack) height() float32 {
	layers := st.layers.Get()
	if len(layers) == 0 {
		return 0
	}
	if !st.expanded.Get() {
		return layers[len(layers)-1].height.Get().Height + toastPeek*float32(len(layers)-1)
	}
	h := toastGap * float32(len(layers)-1)
	for _, l := range layers {
		h += l.height.Get().Height
	}
	return h
}

type toastLayout struct {
	y, scale, height, opacity float32
}

func (st toastStack) layout(l *toastLayer) toastLayout {
	layers := st.layers.Get()
	out := toastLayout{scale: 1, height: l.height.Get().Height, opacity: 1}
	i := slices.Index(layers, l)
	if i < 0 || i == len(layers)-1 {
		return out
	}
	if st.expanded.Get() {
		for _, ahead := range layers[i+1:] {
			out.y += ahead.height.Get().Height + toastGap
		}
	} else {
		depth := float32(len(layers) - 1 - i)
		out.scale = 1 - 0.05*depth
		out.height = layers[len(layers)-1].height.Get().Height
		out.y = depth*toastPeek + (1-out.scale)*out.height
		out.opacity = 0
	}
	return out
}

// ToastHost places the window's toasts. Older ones peek behind the newest and spread on hover.
// Call it once in the view.
func ToastHost(p ToastHostProps) {
	tk := theme.TokensOf()
	c := ui.Current()
	size := c.Size()
	top := p.Placement >= ToastTopRight
	stack := toastStack{ui.NewSignalFunc[[]*toastLayer](nil, nil), ui.NewSignal(false)}
	var hovering int
	hover := func(on bool) {
		if on {
			hovering++
		} else {
			hovering--
		}
		stack.expanded.Set(hovering > 0)
	}
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(s.Position(s.Absolute), s.Width(toastWidth),
			s.MaxWidth(func() s.Length { return s.Px(max(0, size.Get().Width-32)) }),
			s.Height(func() s.Length { return s.Px(stack.height()) }))
		switch p.Placement {
		case ToastBottomLeft, ToastTopLeft:
			viewport.Style(s.Left(16))
		case ToastBottom, ToastTop:
			viewport.Style(s.Left(16), s.Right(16), s.Margin(0, s.AutoMargin))
		default:
			viewport.Style(s.Right(16))
		}
		if top {
			viewport.Style(s.Top(16))
		} else {
			viewport.Style(s.Bottom(16))
		}
		// Keep the gap between expanded toasts in the hover target. The native
		// viewport's hover handler also pauses toast timers.
		viewport.Children(func() {
			toastHover(ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)), hover)
		})
	}, func(parts ui.ToastParts) {
		toast(tk, parts, stack, top, hover)
	})
}

func toastHover(el ui.Element, hover func(bool)) {
	inside := false
	changed := func(on bool) {
		if inside != on {
			inside = on
			hover(on)
		}
	}
	el.OnHover(changed)
	ui.OnCleanup(func() { changed(false) })
}

func toast(tk *theme.Tokens, parts ui.ToastParts, stack toastStack, top bool, hover func(bool)) {
	direction, origin := float32(-1), float32(1)
	if top {
		direction, origin = 1, 0
	}
	away := s.Of(s.Opacity(0), s.TranslatePercent(0, -150*direction))
	root := parts.Root.Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Origin(0.5, origin),
		s.Radius(tk.BorderRadiusLG), s.Overflow(s.Clip), s.Background(tk.BgElevated),
		s.TextColor(tk.Text), s.FontSize(14),
		ui.Animate(&ui.Transition{Animation: toastStackMotion, Pose: true, Opacity: true}), s.Enter(away), s.Exit(away))
	if top {
		root.Style(s.Top(0))
	} else {
		root.Style(s.Bottom(0))
	}
	toastHover(root, hover)
	tk.Elevate(root, theme.BoxShadowSecondary)
	root.Children(func() {
		body := ui.Row().Style(s.Gap(12), s.Padding(12, 16), s.Align(s.Start), s.AlignSelf(s.Stretch), s.NoShrink(true))
		layer := &toastLayer{parts.ID, body.Size()}
		registered := false
		ui.Watch(layer.height.Get, func(size, _ ui.Size) {
			if !registered && size.Height > 0 {
				stack.add(layer)
				registered = true
			}
		})
		ui.OnCleanup(func() { stack.remove(layer) })
		layout := ui.NewMemo(func() toastLayout { return stack.layout(layer) })
		root.Style(s.Y(func() float32 { return layout.Get().y * direction }),
			s.Scale(func() float32 { return layout.Get().scale }),
			s.Height(func() s.Length {
				if h := layout.Get().height; h > 0 {
					return s.Px(h)
				}
				return s.Auto
			}),
		)
		body.Style(s.Opacity(func() float32 { return layout.Get().opacity }),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}, Opacity: true}),
		).Children(func() {
			icon, color := toastIcon(tk, parts.Type)
			ui.Row().Style(s.Width(18), s.Height(21), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Icon(icon()).Style(s.FontSize(18), s.TextColor(color))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
					if parts.Title != "" {
						ui.Text(parts.Title).Style(s.FontWeight(500), s.LineHeight(1.5), s.Grow(1))
					} else {
						ui.Text(parts.Description).Style(s.LineHeight(1.5), s.Grow(1))
					}
					toastClose(tk, parts.CloseButton())
				})
				if parts.Title != "" && parts.Description != "" {
					ui.Text(parts.Description).Style(s.FontSize(13), s.LineHeight(1.5), s.TextColor(tk.TextSecondary), s.Margin(4, 0, 0, 0))
				}
				if parts.Action != "" {
					ui.Row().Style(s.Justify(s.End), s.Margin(8, 0, 0, 0)).Children(func() {
						toastAction(tk, parts.ActionButton(), parts.Action)
					})
				}
			})
		})
	})
}

func toastIcon(tk *theme.Tokens, typ string) (func() *ui.SVG, s.Color) {
	switch typ {
	case "info":
		return lucide.Info, tk.Info
	case "success":
		return lucide.CircleCheck, tk.Success
	case "warning":
		return lucide.TriangleAlert, tk.Warning
	case "error":
		return lucide.CircleX, tk.Error
	case "loading":
		return lucide.LoaderCircle, tk.TextSecondary
	}
	return lucide.Info, tk.Text
}

func toastClose(tk *theme.Tokens, b ui.Element) {
	b.Label(l10n.Text("close")).Style(s.Width(20), s.Height(20), s.Radius(tk.BorderRadiusSM),
		s.NoShrink(true), s.Margin(1, 0, 0, 0), s.Cursor(s.CursorPointer), dialogCloseTransition,
		s.TextColor(tk.TextSecondary), s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
	b.Children(func() { ui.Icon(lucide.X()).Style(s.FontSize(14)) })
}

func toastAction(tk *theme.Tokens, b ui.Element, label string) {
	b.Style(s.Height(28), s.Padding(0, 12), s.Radius(tk.BorderRadiusSM),
		s.Background(tk.Primary), s.TextColor(tk.PrimaryForeground), s.Hover(s.Background(tk.PrimaryHover)),
		s.Pressed(s.Background(tk.PrimaryActive)), s.FontSize(12), s.FontWeight(500),
		s.Cursor(s.CursorPointer), dialogCloseTransition)
	b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
