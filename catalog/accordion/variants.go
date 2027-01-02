package accordion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
)

var variantOpen = []map[string]bool{{"general": true}, {"general": true}, {"general": true}}

var settings = []display.AccordionItem{
	{Key: "general", Title: "General"},
	{Key: "models", Title: "Models"},
	{Key: "billing", Title: "Billing", Disabled: true},
}

func Variants() {
	ui.Column().Style(s.Gap(24), s.Width(480)).Children(func() {
		for i, v := range []struct {
			name      string
			variant   display.AccordionVariant
			indicator display.AccordionIndicator
			gap       float32
		}{
			{"Borderless", display.AccordionBorderless, display.AccordionIndicatorStart, 0},
			{"Filled", display.AccordionFilled, display.AccordionIndicatorEnd, 4},
			{"Outlined", display.AccordionOutlined, display.AccordionIndicatorStart, 0},
		} {
			ui.Column().Key(v.name).Style(s.Gap(8)).Children(func() {
				ui.Text(v.name).Style(s.FontSize(12))
				display.Accordion(variantOpen[i], display.AccordionProps{Items: settings, Variant: v.variant, Indicator: v.indicator, Gap: v.gap}, func(key string) {
					ui.Text("Settings for " + key + " go here.")
				})
			})
		}
	})
}
