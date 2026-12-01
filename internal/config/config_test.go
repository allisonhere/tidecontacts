package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultsAndInvalidConfig(t *testing.T) {
	if e := Defaults().Validate(); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "config.toml")
	c, e := Load(p)
	if e != nil || c.DefaultWorkspace != "people" {
		t.Fatal(c, e)
	}
	for _, s := range []string{`theme="unknown"`, `default_workspace="missing"`, `log_level="loud"`, `[layout]
left=0.9`, `[keybindings]
quit=["j"]`, `[keybindings]
quit=["ctrl+i"]`, `[keybindings]
quit=["ctrl+c"]`, `[keybindings]
missing=["x"]`, `typo=true`, `[keybindings]
quit=["banana"]`} {
		if e = os.WriteFile(p, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = Load(p); e == nil {
			t.Fatalf("accepted %s", s)
		}
		b, _ := os.ReadFile(p)
		if string(b) != s {
			t.Fatal("modified invalid file")
		}
	}
}
func TestXDG(t *testing.T) {
	base := t.TempDir()
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME"} {
		t.Setenv(key, base)
	}
	p, e := Resolve()
	if e != nil {
		t.Fatal(e)
	}
	if p.Database != filepath.Join(base, "tidecontacts", "tidecontacts.db") {
		t.Fatal(p)
	}
	t.Setenv("XDG_DATA_HOME", "relative")
	if _, e = Resolve(); e == nil {
		t.Fatal("relative XDG accepted")
	}
}
func TestKeyOverride(t *testing.T) {
	c := Defaults()
	c.Keybindings["quit"] = []string{"x"}
	r, e := c.Registry()
	if e != nil {
		t.Fatal(e)
	}
	if r.Key("x") != "quit" || r.Key("q") != "" {
		t.Fatal("override failed")
	}
}

func TestUpdateChecksAreOffByDefaultAndConfigurable(t *testing.T) {
	d := Defaults()
	if d.Updates.CheckOnStartup || d.Updates.CheckIntervalHours != 24 {
		t.Fatalf("defaults must keep the app offline: %+v", d.Updates)
	}
	p := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(p, []byte("[updates]\ncheck_on_startup = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p)
	if err != nil || !c.Updates.CheckOnStartup || c.Updates.CheckIntervalHours != 24 {
		t.Fatalf("partial [updates] lost the interval default: %+v, %v", c.Updates, err)
	}
	for _, body := range []string{"[updates]\ncheck_interval_hours = 0\n", "[updates]\ncheck_interval_hours = 100000\n", "[updates]\ncheck_on_startup = \"yes\"\n", "[updates]\nauto_install = true\n"} {
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}
