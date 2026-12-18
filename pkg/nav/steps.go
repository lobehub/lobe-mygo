package nav

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type StepStatus int

const (
	StepAuto StepStatus = iota
	StepWait
	StepProcess
	StepFinish
	StepError
)

type StepItem struct {
	// Title and Description are what the step says.
	Title, Description string
	// Icon replaces the step's number or check.
	Icon *ui.SVG
	// Status overrides the status Current gives the step.
	Status StepStatus
}

type StepsProps struct {
	// Items are the steps, in order.
	Items []StepItem
	// Current is the index of the step in process: the ones before it are finished and the ones
	// after wait. Negative leaves every step without a status, in a neutral look.
	Current int
	// Vertical stacks the steps with the connector running down beside them.
	Vertical bool
	// Dot shows a small dot for each step instead of a numbered circle.
	Dot bool
}

const stepGuide StepStatus = -1

func stepStatus(i, current int, it StepItem) StepStatus {
	switch {
	case it.Status != StepAuto:
		return it.Status
	case current < 0:
		return stepGuide
	case i < current:
		return StepFinish
	case i == current:
		return StepProcess
	}
	return StepWait
}

// Steps shows the steps of a process, numbered circles linked by connectors that turn primary
// after the steps finished.
func Steps(p StepsProps) ui.Element {
	return StepsValue(func() int { return p.Current }, p)
}

// StepsValue updates the step indicators and connectors as current changes.
// It uses current in place of p.Current.
func StepsValue(current func() int, p StepsProps) ui.Element {
	tk := theme.TokensOf()
	var root ui.Element
	if p.Vertical {
		root = ui.Column().Style(s.AlignSelf(s.Stretch))
	} else {
		root = ui.Row().Style(s.Gap(8), s.Align(s.Center), s.AlignSelf(s.Stretch))
	}
	root.Children(func() {
		for i, it := range p.Items {
			status := func() StepStatus { return stepStatus(i, current(), it) }
			last := i == len(p.Items)-1
			item := ui.Row().Key(i).Style(s.Gap(8), s.Align(s.Center), s.MinWidth(0))
			if p.Vertical {
				item.Style(s.Gap(12)).Style(s.Align(s.Start))
				if !last {
					item.Style(s.Padding(0, 0, 18, 0))
				}
			} else if !last {
				item.Style(s.Grow(1)).Style(s.Basis(0))
			}
			item.Children(func() {
				stepIndicator(tk, i, it, status, p.Dot)
				if it.Title != "" || it.Description != "" {
					body := ui.Column().Style(s.Gap(2), s.MinWidth(0))
					if p.Vertical {
						body.Style(s.Grow(1))
					}
					body.Children(func() {
						if it.Title != "" {
							title := ui.Text(it.Title).Style(s.FontSize(14), s.LineHeight(22.0/14), s.Dynamic(func() s.Attr {
								switch status() {
								case StepError:
									return s.TextColor(tk.Error)
								case StepWait:
									return s.TextColor(tk.TextDescription)
								case StepProcess:
									return s.Of(s.TextColor(tk.Text), s.FontWeight(500))
								default:
									return s.TextColor(tk.Text)
								}
							}))
							if !p.Vertical {
								title.Style(s.SingleLine(true))
							}
						}
						if it.Description != "" {
							ui.Text(it.Description).Style(s.FontSize(13), s.LineHeight(1.5), s.TextColor(tk.TextSecondary))
						}
					})
				}
				if !last {
					conn := ui.Box().Style(s.Background(func() s.Color {
						if status() == StepFinish {
							return tk.Primary
						}
						return tk.BorderSecondary
					}))
					switch {
					case p.Vertical && p.Dot:
						conn.Style(s.Position(s.Absolute)).Style(s.Top(20), s.Bottom(4), s.Left(3), s.Width(1))
					case p.Vertical:
						conn.Style(s.Position(s.Absolute)).Style(s.Top(26), s.Bottom(4), s.Left(11), s.Width(1))
					default:
						conn.Style(s.Height(1)).Style(s.Grow(1)).Style(s.MinWidth(16))
					}
				}
			})
		}
	})
	return root
}

func stepIndicator(tk *theme.Tokens, i int, it StepItem, status func() StepStatus, dot bool) {
	if dot {
		ui.Box().Style(s.Width(7), s.Height(7), s.Radius(3.5), s.NoShrink(true), s.Margin(8, 0, 0, 0),
			s.Background(func() s.Color {
				switch status() {
				case StepProcess, StepFinish:
					return tk.Primary
				default:
					return tk.TextQuaternary
				}
			}))
		return
	}
	ind := ui.Row().Style(s.Width(22), s.Height(22), s.Radius(11), s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center), s.FontSize(12), s.FontWeight(500),
		s.BorderWidth(1), s.Dynamic(func() s.Attr {
			switch status() {
			case StepError:
				return s.Of(s.BorderColor(tk.Error), s.TextColor(tk.Error))
			case StepFinish:
				return s.Of(s.BorderColor(tk.Primary), s.TextColor(tk.Primary))
			case StepProcess:
				return s.Of(s.BorderColor(tk.Primary), s.TextColor(tk.PrimaryForeground), s.Background(tk.Primary))
			case stepGuide:
				return s.Of(s.BorderColor(tk.Border), s.TextColor(tk.TextSecondary))
			default:
				return s.Of(s.BorderColor(tk.Border), s.TextColor(tk.TextDescription))
			}
		}))
	ind.Children(func() {
		if it.Icon != nil {
			ui.Icon(it.Icon).Style(s.FontSize(12))
			return
		}
		ui.DynamicOn(func() bool { return status() == StepFinish }, func(finished bool) {
			if finished {
				ui.Icon(lucide.Check()).Style(s.FontSize(12))
			} else {
				ui.Text(strconv.Itoa(i + 1)).Style(s.FontFeatures("tnum"))
			}
		})
	})
}
