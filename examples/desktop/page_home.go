package main

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/examples/desktop/locales"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type recentItem struct {
	title, preview, date, owner string
}

var recentItems = []recentItem{
	{"Quarterly planning notes", "Goals for Q1 are drafted; the hiring plan still needs numbers from finance.", "Nov 7", "Anna"},
	{"Onboarding checklist", "Accounts, laptop setup and the first-week reading list for new members.", "Nov 7", "Ben"},
	{"Release 0.2 retro", "What went well: shorter review cycles. What to change: earlier QA sign-off.", "Nov 5", "Chloe"},
	{"Design review: settings page", "Group related switches, move danger actions to the bottom.", "Nov 4", "Anna"},
	{"Customer interview #12", "Wants keyboard shortcuts for every list action, and an offline mode.", "Nov 3", "Ben"},
}

var teamItems = []recentItem{
	{"Team handbook", "How we plan, review and ship. Edited by three people this week.", "Nov 8", "Chloe"},
	{"Roadmap 2027", "Draft themes: performance, collaboration, mobile companion app.", "Nov 6", "Anna"},
	{"Incident log", "No open incidents. Last one resolved on Oct 30.", "Nov 2", "Ben"},
}

func dayPeriod(hour int) string {
	switch {
	case hour < 5:
		return "evening"
	case hour < 12:
		return "morning"
	case hour < 18:
		return "afternoon"
	}
	return "evening"
}

var homeViews = []text{locales.Messages.HomeMine, locales.Messages.HomeTeam}

func homeTabs() {
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		for i, view := range homeViews {
			label := view(tr())
			active := state.homeTab == i
			b := ui.ButtonBase().Key(i).Role(ui.RoleTab).AccessSelected(active).Label(label).
				Style(s.Padding(4, 8), s.Cursor(s.CursorPointer))
			color, weight := tk.TextTertiary, 400
			switch {
			case active:
				color, weight = tk.Text, 600
			}
			b.Children(func() {
				ui.Text(label).Style(s.FontSize(14), s.LineHeight(22.0/14), s.FontWeight(s.Weight(weight)), s.TextColor(color))
				if active {
					ui.Box().Style(s.Position(s.Absolute), s.Bottom(-2), s.Left(0), s.Right(0), s.Direction(s.Vertical), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(4), s.Height(4), s.Radius(2), s.Background(tk.Text), s.AlignSelf(s.Center))
					})
				}
			})
			b.OnClick(func() {
				state.homeTab = i
				state.update()
			})
		}
	})
}

func homePage() {
	c := ui.Current()
	m := tr()
	title, items := m.HomeRecent(), recentItems
	if state.homeTab == 1 {
		title, items = m.HomeShared(), teamItems
	}
	ui.Column().Style(s.Align(s.Center), s.Padding(50, 24, 24, 24)).Children(func() {
		ui.Column().Style(s.Width(760), s.MaxWidth(s.Percent(100))).Children(func() {
			ui.Text(m.HomeGreeting(dayPeriod(c.Now().Hour()), state.prefs.Name)).
				Style(s.FontSize(22), s.LineHeight(1.4), s.LetterSpacing(-0.22), s.FontWeight(600), s.Margin(0, 0, 24, 0))
			composer()
			ui.Column().Style(s.Margin(24, 0, 0, 0), s.Gap(32)).Children(func() {
				itemList(title, items)
			})
		})
	})
}

func itemList(title string, items []recentItem) {
	tk := theme.TokensOf()
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.FontSize(12), s.LineHeight(18.0/12), s.FontWeight(600), s.LetterSpacing(0.48), s.TextColor(tk.TextSecondary))
			ui.Row().Style(s.MinWidth(20), s.Height(18), s.Padding(0, 5, 0, 5), s.Radius(5), s.Background(tk.FillTertiary), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(strconv.Itoa(len(items))).Style(s.FontSize(12), s.LineHeight(1), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(tk.TextTertiary))
			})
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			for i, it := range items {
				itemRow(tk, it).Key(i)
			}
		})
	})
}

func itemRow(tk *theme.Tokens, it recentItem) ui.Element {
	row := ui.ButtonBase().Label(it.title).Style(s.Direction(s.Horizontal), s.Gap(12), s.Padding(9, 10), s.Margin(0, -10), s.Radius(tk.BorderRadiusLG), s.Align(s.Start), s.Justify(s.Start), s.Cursor(s.CursorPointer))
	row.Style(s.Hover(s.Background(tk.FillQuaternary)))
	row.Children(func() {
		ui.Box().Style(s.Padding(3, 0, 3, 0), s.NoShrink(true)).Children(func() {
			display.Avatar(it.owner, display.AvatarProps{Size: 22, Shape: display.AvatarSquare}).Style(s.Margin(1, 0, 0, 0))
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(it.title).Style(s.FontSize(15), s.LineHeight(22.0/15), s.FontWeight(500), s.TextColor(tk.Text), s.SingleLine(true))
			ui.Text(it.preview).Style(s.FontSize(13), s.LineHeight(20.0/13), s.TextColor(tk.TextTertiary), s.SingleLine(true))
		})
		ui.Text(it.date).Style(s.FontSize(12), s.LineHeight(18.0/12), s.TextColor(tk.TextTertiary), s.MinWidth(56), s.TextAlign(s.End), s.NoShrink(true))
	})
	row.OnClick(func() {
		state.navigate(pageRoute(it.title))
	})
	return row
}
