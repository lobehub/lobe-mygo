package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Side int

const (
	Bottom Side = iota
	Top
	Left
	Right
)

// Popup animates a panel from its anchor, which it sits below by default.
func Popup(side ...Side) s.Attr {
	pose := anchoredPose(0.96, -6, side)
	hidden := s.Of(s.Opacity(0), s.Pose(pose))
	return preset(ui.Transition{
		Animation:    ui.Animation{Duration: 150 * time.Millisecond, Ease: EaseOut},
		ExitDuration: 75 * time.Millisecond,
		ExitEase:     CSSEaseIn,
		Flip:         true,
	}, hidden, hidden)
}

// Tooltip animates a tooltip from its anchor, which it sits below by default.
func Tooltip(side ...Side) s.Attr {
	pose := anchoredPose(0.97, -3, side)
	hidden := s.Of(s.Opacity(0), s.Pose(pose))
	return preset(ui.Transition{
		Animation:    Bouncy(280 * time.Millisecond),
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     ExitEase,
		Flip:         true,
	}, hidden, hidden)
}

func anchoredPose(scale, offset float32, side []Side) s.Transform {
	pose := s.Transform{Scale: scale, Y: offset}
	if len(side) != 0 {
		switch side[0] {
		case Top:
			pose.Y = -offset
		case Left:
			pose.X, pose.Y = -offset, 0
		case Right:
			pose.X, pose.Y = offset, 0
		}
	}
	return pose
}

func Modal() s.Attr {
	return preset(ui.Transition{
		Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: SoftEase},
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ExitEase,
	}, s.Of(s.Opacity(0), s.Scale(0.97)), s.Of(s.Opacity(0), s.Scale(0.98)))
}

func Backdrop() s.Attr {
	hidden := s.Opacity(0)
	return preset(ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: SoftEase}}, hidden, hidden)
}

func Drawer(from Side) s.Attr {
	pose := drawerPose(from)
	offscreen := s.Of(s.Opacity(1), s.Pose(pose))
	return preset(ui.Transition{
		Animation:    ui.Animation{Duration: 300 * time.Millisecond, Ease: SoftEase},
		ExitDuration: 220 * time.Millisecond,
		ExitEase:     ExitEase,
	}, offscreen, offscreen)
}

func drawerPose(from Side) s.Transform {
	switch from {
	case Right:
		return s.Transform{XPercent: 100}
	case Left:
		return s.Transform{XPercent: -100}
	case Top:
		return s.Transform{YPercent: -100}
	default:
		return s.Transform{YPercent: 100}
	}
}

func Toast(from Side) s.Attr {
	offset := float32(150)
	if from == Top {
		offset = -150
	}
	hidden := s.Of(s.Opacity(0), s.TranslatePercent(0, offset))
	return preset(ui.Transition{Animation: ui.Animation{Duration: 400 * time.Millisecond, Ease: ToastEase}}, hidden, hidden)
}

func Collapse() s.Attr {
	return preset(
		ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut}},
		s.Of(s.Opacity(0), s.Height(0), s.Y(6)),
		s.Of(s.Opacity(0), s.Height(0), s.Y(-6)),
	)
}

func preset(tr ui.Transition, enter, exit s.Attr) s.Attr {
	tr.Position, tr.Size, tr.Colors, tr.Shadow = true, true, true, true
	tr.Opacity, tr.Radius, tr.Pose = true, true, true
	return s.Of(ui.Animate(&tr), s.Enter(enter), s.Exit(exit))
}
