package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func brand() *Config {
	light, dark := *Light(), *Dark()
	light.Primary, light.PrimaryHover, light.PrimaryActive = s.Hex("#0559ff"), s.Hex("#044ee0"), s.Hex("#0343c2")
	dark.Primary, dark.PrimaryHover, dark.PrimaryActive = s.Hex("#1e61e6"), s.Hex("#1c5ad6"), s.Hex("#174bb3")
	light.PrimaryForeground, dark.PrimaryForeground = light.TextLightSolid, dark.TextLightSolid
	return NewConfig(light, dark)
}

func TestDefaultTokensKeepLobeUIPrimaryForeground(t *testing.T) {
	for _, tk := range []*Tokens{Light(), Dark()} {
		if tk.PrimaryForeground != tk.BgLayout {
			t.Errorf("dark=%v PrimaryForeground = %+v, want BgLayout %+v", tk.Dark, tk.PrimaryForeground, tk.BgLayout)
		}
	}
}

func TestConfigTokensFollowAppearance(t *testing.T) {
	cfg := brand()
	var got *Tokens
	tt := ui.NewTester(func() {
		cfg.Apply()
		ui.Effect(func() { got = TokensOf() })
	}, 100, 100)
	if got.Dark || got.Primary != s.Hex("#0559ff") || got.PrimaryForeground != got.TextLightSolid {
		t.Errorf("light tokens = Dark %v Primary %+v PrimaryForeground %+v", got.Dark, got.Primary, got.PrimaryForeground)
	}
	tt.SetDark(true)
	if !got.Dark || got.Primary != s.Hex("#1e61e6") {
		t.Errorf("dark tokens = Dark %v Primary %+v", got.Dark, got.Primary)
	}
}

func TestConfigSetsTheWindowTheme(t *testing.T) {
	cfg := brand()
	var accent, text s.Color
	ui.NewTester(func() {
		cfg.Apply()
		th := ui.Current().Theme()
		accent, text = th.Accent, th.AccentText
	}, 100, 100)
	if accent != s.Hex("#0559ff") || text != Light().TextLightSolid {
		t.Errorf("theme accent %+v on %+v, want brand primary under TextLightSolid", accent, text)
	}
}

func TestTokensOfFollowsAThemedSubtree(t *testing.T) {
	cfg := brand()
	var outside, inside *Tokens
	ui.NewTester(func() {
		Apply()
		outside = TokensOf()
		ui.Themed(cfg.Theme(true)).Children(func() { inside = TokensOf() })
	}, 100, 100)
	if outside.Primary != Light().Primary {
		t.Errorf("outside Primary = %+v, want Lobe UI's %+v", outside.Primary, Light().Primary)
	}
	if !inside.Dark || inside.Primary != s.Hex("#1e61e6") {
		t.Errorf("inside = Dark %v Primary %+v, want the brand's dark tokens", inside.Dark, inside.Primary)
	}
}

func TestTokensOfAnotherThemeUsesLobeUIDefaults(t *testing.T) {
	var got *Tokens
	ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(ui.DarkTheme())
		got = TokensOf()
	}, 100, 100)
	if *got != *Dark() {
		t.Error("a theme no Config made should take Lobe UI's dark tokens")
	}
}

func TestConfigTokensAreCopies(t *testing.T) {
	cfg := brand()
	cfg.Tokens(false).Primary = s.Hex("#ff0000")
	if cfg.Tokens(false).Primary != s.Hex("#0559ff") {
		t.Error("changing returned tokens changed the Config")
	}
	if NewConfig(*Dark(), *Dark()).Tokens(false).Dark {
		t.Error("NewConfig should mark the light set as light")
	}
}
