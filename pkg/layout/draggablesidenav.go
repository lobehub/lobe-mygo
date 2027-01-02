package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// SideNavState tells a DraggableSideNav's content how the nav shows.
type SideNavState struct {
	// Expanded is whether to build the expanded content: true from the moment the nav starts
	// expanding, and while it collapses until Collapse reaches 1.
	Expanded bool
	// Collapse is the slot's initial progress, from 0 fully open to 1 fully collapsed.
	Collapse float32
	// CollapseReader follows the current collapse progress. Read it in a binding, or pass it to
	// List to move the rows with the rail.
	CollapseReader ui.Reader[float32]
	// RailWidth is the content's width when collapsed.
	RailWidth float32
}

type DraggableSideNavProps struct {
	// Header and Footer build the rows above and under the body.
	Header, Footer func(nav SideNavState)
	// Right puts the nav at the right edge, resizing from its left.
	Right bool
	// MinWidth is the collapsed width and the least a drag leaves: 64 DIPs when zero.
	MinWidth float32
	// MaxWidth bounds the width a drag gives it; zero sets no bound.
	MaxWidth float32
	// NoExpand keeps the nav from collapsing: no handle, and a drag only resizes it.
	NoExpand bool
	// NoResize leaves out the seam that resizes it.
	NoResize bool
	// NoBorder leaves out the line along its inner edge.
	NoBorder bool
	// NoHandle leaves out the tab on the inner edge that collapses and expands it.
	NoHandle bool
	// ShowHandleWhenCollapsed keeps the tab shown while collapsed, not only on hover.
	ShowHandleWhenCollapsed bool
	// HighlightHandle lights the resize seam in the primary color on hover.
	HighlightHandle bool
	// Background fills the nav: the layout background when zero.
	Background s.Color
}

type sideNavDrag struct {
	pressing bool
	raw      float32
}

const (
	sideNavCollapsed = 64
	sideNavExpanded  = 280
)

var (
	sideNavResize = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
	sideNavFade   = ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
)

// DraggableSideNav is an app's side navigation, width DIPs wide (280 when zero) while expanded is
// true and MinWidth wide while not. The tab on its inner edge toggles it; dragging that edge
// resizes it, and leaving it under a third of the way from MinWidth to width collapses it. body
// builds the content, told how the nav shows: on collapse the expanded content stays until the
// width is down, kept at its width and clipped.
func DraggableSideNav(width *ui.Signal[float32], expanded *ui.Signal[bool], p DraggableSideNavProps, body func(nav SideNavState)) ui.Element {
	tk := theme.TokensOf()
	ui.Watch(width.Get, func(w, _ float32) {
		if w <= 0 {
			width.Set(sideNavExpanded)
		}
	})
	minW := p.MinWidth
	if minW <= 0 {
		minW = sideNavCollapsed
	}
	bg := p.Background
	if bg == (s.Color{}) {
		bg = tk.BgLayout
	}

	root := ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Stretch), s.ZIndex(1))
	drag := new(sideNavDrag)
	var border float32
	if !p.NoBorder {
		border = 1
	}
	pressing, hovered := ui.NewSignal(false), ui.NewSignal(false)
	root.OnHover(hovered.Set)
	fullWidth := func() float32 {
		if w := width.Get(); w > 0 {
			return w
		}
		return sideNavExpanded
	}
	target := func() float32 {
		if expanded.Get() {
			return fullWidth()
		}
		return minW
	}
	collapseTarget := func() float32 {
		if expanded.Get() {
			return 0
		}
		return 1
	}
	current := ui.AnimateTo(target, sideNavResize)
	collapse := ui.AnimateTo(collapseTarget, sideNavResize)
	root.Style(s.Dynamic(func() s.Attr { return s.Width(current.Get()) }))
	root.Children(func() {
		frame := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(bg))
		if !p.NoBorder {
			if p.Right {
				frame.Style(s.BorderWidth(0, 0, 0, 1))
			} else {
				frame.Style(s.BorderWidth(0, 1, 0, 0))
			}
			frame.Style(s.BorderColor(tk.BorderSecondary))
		}
		frame.Children(func() {
			shown := func() bool { return expanded.Get() || (!pressing.Get() && collapse.Get() < 1) }
			content := ui.Column().Style(s.AlignSelf(s.Stretch), s.Dynamic(func() s.Attr {
				width := minW
				if pressing.Get() {
					width = current.Get()
				} else if shown() {
					width = fullWidth()
				}
				if p.Right {
					return s.Of(s.Width(max(width-border, 0)), s.Margin(0, 0, 0, min(0, current.Get()-width)))
				}
				return s.Width(max(width-border, 0))
			}))
			content.Children(func() {
				ui.DynamicOn(shown, func(expanded bool) {
					nav := SideNavState{Expanded: expanded, Collapse: collapse.Peek(), CollapseReader: collapse, RailWidth: minW - border}
					if p.Header != nil {
						ui.Column().Style(s.NoShrink(true)).Children(func() { p.Header(nav) })
					}
					ui.ScrollView().Style(s.Grow(1), s.Basis(0)).Children(func() { body(nav) })
					if p.Footer != nil {
						ui.Column().Style(s.NoShrink(true)).Children(func() { p.Footer(nav) })
					}
				})
			})
		})
		if !p.NoResize {
			sideNavSeam(tk, p, func(dx float32, held bool) {
				if p.Right {
					dx = -dx
				}
				resizeSideNav(dx, held, width, expanded, drag, minW, p)
				pressing.Set(held)
				if held {
					w := clampSideNav(drag.raw, minW, p.MaxWidth)
					current.Jump(w)
					collapse.Jump(min(max(1-(w-minW)/max(ui.Untrack(fullWidth)-minW, 1), 0), 1))
				} else {
					current.Set(ui.Untrack(target))
					collapse.Set(ui.Untrack(collapseTarget))
					root.SetChanged()
				}
			})
		}
		if !p.NoHandle && !p.NoExpand {
			sideNavHandle(tk, expanded, hovered, bg, p, func() {
				expanded.Set(!expanded.Peek())
				root.SetChanged()
			})
		}
	})
	return root
}

func clampSideNav(v, minW, maxW float32) float32 {
	v = max(v, minW)
	if maxW > 0 {
		v = min(v, maxW)
	}
	return v
}

func resizeSideNav(dx float32, held bool, width *ui.Signal[float32], expanded *ui.Signal[bool], d *sideNavDrag, minW float32, p DraggableSideNavProps) {
	if held && !d.pressing {
		d.pressing, d.raw = true, minW
		if expanded.Peek() {
			d.raw = width.Peek()
		}
	}
	if held {
		d.raw += dx
		return
	}
	if !d.pressing {
		return
	}
	d.pressing = false
	w := clampSideNav(d.raw, minW, p.MaxWidth)
	if p.NoExpand {
		width.Set(w)
		return
	}
	threshold := minW + (width.Peek()-minW)/3
	switch {
	case d.raw <= minW || d.raw < threshold:
		expanded.Set(false)
	default:
		width.Set(w)
		expanded.Set(true)
	}
}

func sideNavSeam(tk *theme.Tokens, p DraggableSideNavProps, resize func(dx float32, held bool)) {
	seam := ui.ButtonBase().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(8), s.Cursor(s.CursorResizeColumn)).
		Role(ui.RoleSeparator).Label(l10n.Text("sideNavResize"))
	if p.Right {
		seam.Style(s.Left(-4))
	} else {
		seam.Style(s.Right(-4))
	}
	pressing, hover := ui.NewSignal(false), ui.NewSignal(false)
	seam.OnHover(hover.Set)
	trackPointer(seam, func(dx, _ float32, held bool) {
		pressing.Set(held)
		resize(dx, held)
	})
	if p.HighlightHandle {
		color := ui.AnimateColorTo(func() s.Color {
			switch {
			case pressing.Get():
				return tk.PrimaryActive
			case hover.Get():
				return tk.Primary
			default:
				return tk.Primary.Alpha(0)
			}
		}, sideNavFade)
		seam.Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(3), s.Width(2), s.Background(color.Get)).IgnoreInput(true)
		})
	}
}

func sideNavHandle(tk *theme.Tokens, open, parentHover *ui.Signal[bool], bg s.Color, p DraggableSideNavProps, toggle func()) {
	icon := lucide.ChevronLeft()
	if p.Right {
		icon = lucide.ChevronRight()
	}
	hover := ui.NewSignal(false)
	collapseLabel, expandLabel := l10n.Text("sideNavCollapse"), l10n.Text("sideNavExpand")
	label := func() string {
		if open.Get() {
			return collapseLabel
		}
		return expandLabel
	}
	b := ui.ButtonBase().Label(label).Style(s.Position(s.Absolute), s.Top(s.Percent(50)), s.Width(16), s.Height(54),
		s.Background(bg), s.BorderColor(tk.Border), s.Cursor(s.CursorPointer), s.ZIndex(50), s.TranslatePercent(0, -50),
		s.TextColor(tk.TextTertiary), s.Hover(s.TextColor(tk.TextSecondary)), s.Pressed(s.TextColor(tk.Text), s.Scale(0.95))).
		OnHover(hover.Set).OnClick(toggle)
	if p.Right {
		b.Style(s.Left(-15), s.Radius(8, 0, 0, 8), s.BorderWidth(1, 0, 1, 1))
	} else {
		b.Style(s.Right(-15), s.Radius(0, 8, 8, 0), s.BorderWidth(1, 1, 1, 0))
	}
	visible := ui.AnimateTo(func() float32 {
		if parentHover.Get() || hover.Get() || b.FocusVisible() || (!open.Get() && p.ShowHandleWhenCollapsed) {
			return 1
		}
		return 0
	}, sideNavFade)
	angle := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 0
		}
		return 180
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut})
	b.Style(ui.LiveOpacity(visible.Get)).Children(func() {
		ui.Icon(icon).Style(s.FontSize(16), s.Rotate(angle.Get))
	})
}
