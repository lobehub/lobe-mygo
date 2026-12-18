package layout

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type SortableVariant int

const (
	SortableBorderless SortableVariant = iota
	SortableFilled
	SortableOutlined
)

type SortableListProps struct {
	// Gap is the space between rows: 8 DIPs when zero.
	Gap float32
	// Variant gives each row a surface: Filled tints it and Outlined borders it, both padded.
	Variant SortableVariant
	// Overlay builds what follows the pointer for the row at index while it is dragged: the row
	// itself when nil.
	Overlay func(index int)
}

type sortState struct {
	active, over int
	keyboard     bool
	dy           float32
	bounds       []ui.Rect
}

var sortShift = ui.Animation{Duration: 250 * time.Millisecond, Ease: motion.EaseOut}

// SortableList shows items as rows that drag into a new order by the handle each row builds: row
// gets an item and a func building its handle where it goes. key names an item for as long as it
// lives. The handle reorders from the keyboard too: Space picks the row up and drops it, the arrow
// keys move it, Escape puts it back.
func SortableList[T any](items *ui.Signal[[]T], key func(T) string, p SortableListProps, row func(item T, handle func())) ui.Element {
	tk := theme.TokensOf()
	gap := p.Gap
	if gap <= 0 {
		gap = 8
	}
	list := ui.Column().Style(style.Gap(gap), style.AlignSelf(style.Stretch))
	state := ui.NewSignalFunc(sortState{active: -1}, nil)
	rows := make(map[string]ui.Element)
	shifts := make(map[string]*ui.Animated)
	index := func(k string) int {
		return slices.IndexFunc(items.Peek(), func(it T) bool { return key(it) == k })
	}
	lift := func(i int, keyboard bool) sortState {
		bounds := make([]ui.Rect, len(items.Peek()))
		for j, it := range items.Peek() {
			bounds[j] = rows[key(it)].LayoutBounds()
		}
		return sortState{active: i, over: i, keyboard: keyboard, bounds: bounds}
	}
	drop := func(st sortState) {
		if st.active != st.over {
			out := slices.Clone(items.Peek())
			// Reordering commits the layout offsets. Keep any remaining travel
			// relative to the new slots, without applying the drag shift twice.
			for i := min(st.active, st.over); i <= max(st.active, st.over); i++ {
				shift := shifts[key(out[i])]
				shift.Jump(shift.Peek() - sortShiftOf(&st, i, gap))
				shift.Set(0)
			}
			moved := out[st.active]
			if st.active < st.over {
				copy(out[st.active:st.over], out[st.active+1:st.over+1])
			} else {
				copy(out[st.over+1:st.active+1], out[st.over:st.active])
			}
			out[st.over] = moved
			state.Set(sortState{active: -1})
			items.Set(out)
			list.SetChanged()
			return
		}
		state.Set(sortState{active: -1})
	}
	list.Children(func() {
		ui.WatchFunc(items.Get, func(_, _ []T) {
			if state.Peek().active >= 0 {
				state.Set(sortState{active: -1})
			}
		}, nil)
		ui.For(items, key, func(it T) {
			k := key(it)
			shift := ui.AnimateTo(func() float32 {
				st, items := state.Get(), items.Get()
				i := slices.IndexFunc(items, func(value T) bool { return key(value) == k })
				if i < 0 {
					return 0
				}
				return sortShiftOf(&st, i, gap)
			}, sortShift)
			r := sortRow(tk, p.Variant).Style(ui.LivePose(ui.AnimatedPose{Y: shift}),
				ui.LiveOpacity(func() float32 {
					st, items := state.Get(), items.Get()
					if st.active >= 0 && st.active < len(items) && key(items[st.active]) == k {
						return 0.4
					}
					return 1
				}))
			rows[k] = r
			shifts[k] = shift
			ui.OnCleanup(func() {
				delete(rows, k)
				delete(shifts, k)
			})
			r.Children(func() {
				row(it, func() {
					handle := sortHandle().Label(l10n.Text("sortReorder")).
						Style(style.Cursor(style.CursorGrab), style.Pressed(style.Cursor(style.CursorGrabbing)))
					trackPointer(handle, func(_, dy float32, held bool) {
						st, i := state.Peek(), index(k)
						if i < 0 {
							return
						}
						if held {
							if st.active != i || st.keyboard {
								st = lift(i, false)
							}
							st.dy += dy
							st.over = sortOver(st.bounds, i, st.dy)
							state.Set(st)
						} else if st.active == i && !st.keyboard {
							drop(st)
						}
					})
					handle.OnKey(func(ev ui.KeyEvent) bool {
						st, i := state.Peek(), index(k)
						if i < 0 || ev.Mods != 0 {
							return false
						}
						lifted := st.active == i && st.keyboard
						switch ev.Key {
						case ui.KeySpace, ui.KeyEnter:
							if lifted {
								drop(st)
							} else if st.active < 0 {
								state.Set(lift(i, true))
							}
							return true
						case ui.KeyDown, ui.KeyUp, ui.KeyEscape:
							if !lifted {
								return false
							}
							switch ev.Key {
							case ui.KeyDown:
								st.over = min(st.over+1, len(st.bounds)-1)
							case ui.KeyUp:
								st.over = max(st.over-1, 0)
							case ui.KeyEscape:
								st = sortState{active: -1}
							}
							state.Set(st)
							return true
						}
						return false
					})
				})
			})
		})
		ui.Show(func() bool { return state.Get().active >= 0 }, func() {
			ui.Overlay(func() {
				st := state.Peek()
				idx, b := st.active, st.bounds[st.active]
				it := items.Peek()[idx]
				r := sortRow(tk, p.Variant).Style(style.Position(style.Absolute), style.Left(b.X), style.Width(b.W),
					style.Dynamic(func() style.Attr {
						st := state.Get()
						top := b.Y + st.dy
						if st.active >= 0 && st.keyboard {
							top = sortSlotTop(&st)
						}
						return style.Top(max(0, top))
					})).IgnoreInput(true)
				r.Children(func() {
					if p.Overlay != nil {
						p.Overlay(idx)
					} else {
						row(it, func() { sortHandle() })
					}
				})
			})
		})
	})
	return list
}

func sortHandle() ui.Element {
	return action.ActionIcon(lucide.GripVertical(), action.ActionIconProps{Size: theme.Small})
}

func sortRow(tk *theme.Tokens, v SortableVariant) ui.Element {
	r := ui.Row().Style(style.Gap(4), style.Align(style.Center), style.Radius(tk.BorderRadius), style.Overflow(style.Clip))
	switch v {
	case SortableFilled:
		r.Style(style.Background(tk.FillTertiary)).Style(style.Padding(4, 16, 4, 4))
	case SortableOutlined:
		r.Style(style.BorderWidth(1), style.BorderColor(tk.BorderSecondary), style.Background(tk.BgContainer), style.Padding(4, 16, 4, 4))
	}
	return r
}

func sortOver(bounds []ui.Rect, active int, dy float32) int {
	center := bounds[active].Y + bounds[active].H/2 + dy
	best := active
	for i, b := range bounds {
		if abs(b.Y+b.H/2-center) < abs(bounds[best].Y+bounds[best].H/2-center) {
			best = i
		}
	}
	return best
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func sortSlotTop(st *sortState) float32 {
	a, o := st.bounds[st.active], st.bounds[st.over]
	if st.over > st.active {
		return o.Y + o.H - a.H
	}
	return o.Y
}

func sortShiftOf(st *sortState, i int, gap float32) float32 {
	if st.active < 0 || len(st.bounds) <= max(st.active, st.over, i) {
		return 0
	}
	room := st.bounds[st.active].H + gap
	switch {
	case i == st.active:
		return sortSlotTop(st) - st.bounds[st.active].Y
	case st.active < i && i <= st.over:
		return -room
	case st.over <= i && i < st.active:
		return room
	}
	return 0
}
