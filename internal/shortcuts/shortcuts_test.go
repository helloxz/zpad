package shortcuts

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParseFormatRoundTrip(t *testing.T) {
	for _, spec := range []string{
		"CmdOrCtrl+Shift+V",
		"CmdOrCtrl+B",
		"CmdOrCtrl+\\",
		"Alt+Z",
		"F5",
		"Ctrl+Alt+PageDown",
		"CmdOrCtrl+Ctrl+F",
		"Super+Space",
	} {
		c, err := Parse(spec)
		if err != nil {
			t.Fatalf("Parse(%q): %v", spec, err)
		}
		if got := Format(c); got != spec {
			t.Errorf("Format(Parse(%q)) = %q", spec, got)
		}
	}
}

func TestParseEmptyIsNoShortcut(t *testing.T) {
	c, err := Parse("  ")
	if err != nil {
		t.Fatal(err)
	}
	if c != (Combo{}) {
		t.Fatalf("Parse empty = %+v, want zero", c)
	}
	if Format(c) != "" {
		t.Fatalf("Format zero = %q, want empty", Format(c))
	}
}

func TestParseRejectsUnknown(t *testing.T) {
	for _, spec := range []string{
		"CmdOrCtrl+Hyper+V",
		"CmdOrCtrl+NotAKey",
		"CmdOrCtrl+",
		"+V",
	} {
		if _, err := Parse(spec); err == nil {
			t.Errorf("Parse(%q) accepted an unknown key or an empty part", spec)
		}
	}
}

func TestDisplay(t *testing.T) {
	for _, c := range []struct {
		goos, spec, want string
	}{
		{"darwin", "CmdOrCtrl+Shift+O", "⌘⇧O"},
		{"darwin", "CmdOrCtrl+Alt+N", "⌘⌥N"},
		{"darwin", "Alt+Z", "⌥Z"},
		{"darwin", "Ctrl+F", "⌃F"},
		{"darwin", "CmdOrCtrl+Backspace", "⌘⌫"},
		{"windows", "CmdOrCtrl+Shift+V", "Ctrl+Shift+V"},
		{"windows", "Alt+Z", "Alt+Z"},
		{"linux", "Super+Space", "Super+Space"},
		{"windows", "F5", "F5"},
		{"darwin", "", ""},
		{"darwin", "Nope+X", ""},
	} {
		if got := Display(c.spec, c.goos); got != c.want {
			t.Errorf("Display(%q, %q) = %q, want %q", c.spec, c.goos, got, c.want)
		}
	}
}

func TestValidate(t *testing.T) {
	for _, c := range []struct {
		spec string
		ok   bool
	}{
		{"CmdOrCtrl+V", true},
		{"Ctrl+V", true},
		{"Alt+Z", true},
		{"CmdOrCtrl+Alt+Shift+P", true},
		{"F5", true},
		{"Shift+F5", true},
		{"V", false},
		{"Shift+V", false},
		{"Enter", false},
		{"Shift+Enter", false},
		{"PageDown", false},
		{"", true},
	} {
		combo, err := Parse(c.spec)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.spec, err)
		}
		err = Validate(combo)
		if c.ok && err != nil {
			t.Errorf("Validate(%q) = %v, want allowed", c.spec, err)
		}
		if !c.ok && !errors.Is(err, ErrNeedsModifier) {
			t.Errorf("Validate(%q) = %v, want ErrNeedsModifier", c.spec, err)
		}
	}
}

func TestKeysRoundTrip(t *testing.T) {
	for key := range keyTokens {
		token, ok := KeyFromUI(key)
		if !ok || token == "" {
			t.Errorf("KeyFromUI(%v) has no token", key)
			continue
		}
		back, ok := KeyToUI(token)
		if !ok || back != key {
			t.Errorf("KeyToUI(%q) = %v, want %v", token, back, key)
		}
	}
}

func TestFromEvent(t *testing.T) {
	combo, err := FromEvent(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyV, Mods: ui.Cmd | ui.Shift})
	if err != nil {
		t.Fatal(err)
	}
	if combo.Mods != CmdOrCtrl|Shift || combo.Key != "V" {
		t.Fatalf("FromEvent = %+v, want CmdOrCtrl|Shift and V", combo)
	}
	if _, err := FromEvent(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown, PhysicalKey: ui.KeyV, Mods: ui.Cmd}); err != nil {
		t.Fatalf("a key known by its position = %v", err)
	}
	if _, err := FromEvent(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown}); !errors.Is(err, ErrModifierOnly) {
		t.Fatalf("a modifier alone = %v, want ErrModifierOnly", err)
	}
	if _, err := FromEvent(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyContextMenu}); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("an unsupported key = %v, want ErrUnknownKey", err)
	}
}
