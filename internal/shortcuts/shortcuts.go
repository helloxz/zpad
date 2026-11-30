// Package shortcuts parses the keys ZPad's settings store for its app
// actions: canonical accelerator strings such as "CmdOrCtrl+Shift+V", and
// the combinations the recorder reads from the keyboard.
//
// A spec names its modifiers and its key with MyGo's accelerator names, so
// the same string goes to a native menu item unchanged. CmdOrCtrl is the
// platform's command key, Command on macOS and Control elsewhere.
package shortcuts

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Mod is a set of modifiers in a portable spec: CmdOrCtrl is the platform's
// command modifier, Super is the Windows key on Windows and Linux.
type Mod uint8

const (
	CmdOrCtrl Mod = 1 << iota
	Ctrl
	Alt
	Shift
	Super
)

// Errors the recorder tells apart to name what went wrong.
var (
	ErrInvalid       = errors.New("shortcuts: invalid shortcut")
	ErrModifierOnly  = errors.New("shortcuts: a modifier alone is not a shortcut")
	ErrNeedsModifier = errors.New("shortcuts: needs Cmd, Ctrl, Alt or a function key")
	ErrUnknownKey    = errors.New("shortcuts: unsupported key")
)

// Combo is a parsed shortcut: the modifiers held and the key pressed.
type Combo struct {
	Mods Mod
	Key  string // canonical accelerator key name, as "V", "F5" or "PageUp"
}

// Parse reads a spec, or returns the zero Combo for an empty one, which
// means no shortcut. It accepts the five canonical modifier names and the
// keys KeyToUI knows.
func Parse(spec string) (Combo, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return Combo{}, nil
	}
	parts := strings.Split(spec, "+")
	var c Combo
	for i, raw := range parts {
		p := strings.TrimSpace(raw)
		if p == "" {
			return Combo{}, fmt.Errorf("%w: %q", ErrInvalid, spec)
		}
		if i < len(parts)-1 {
			switch strings.ToLower(p) {
			case "cmdorctrl":
				c.Mods |= CmdOrCtrl
			case "ctrl", "control":
				c.Mods |= Ctrl
			case "alt", "option":
				c.Mods |= Alt
			case "shift":
				c.Mods |= Shift
			case "super", "meta", "win":
				c.Mods |= Super
			default:
				return Combo{}, fmt.Errorf("%w: unknown modifier %q", ErrInvalid, p)
			}
			continue
		}
		k, ok := KeyToUI(p)
		if !ok {
			return Combo{}, fmt.Errorf("%w: unknown key %q", ErrInvalid, p)
		}
		c.Key = keyTokens[k]
	}
	if c.Key == "" {
		return Combo{}, fmt.Errorf("%w: %q", ErrInvalid, spec)
	}
	return c, nil
}

// Format writes c in the canonical form the settings store keeps.
func Format(c Combo) string {
	if c.Key == "" {
		return ""
	}
	var b strings.Builder
	for _, m := range []struct {
		bit  Mod
		name string
	}{
		{CmdOrCtrl, "CmdOrCtrl"},
		{Ctrl, "Ctrl"},
		{Alt, "Alt"},
		{Shift, "Shift"},
		{Super, "Super"},
	} {
		if c.Mods&m.bit != 0 {
			if b.Len() > 0 {
				b.WriteByte('+')
			}
			b.WriteString(m.name)
		}
	}
	if b.Len() > 0 {
		b.WriteByte('+')
	}
	b.WriteString(c.Key)
	return b.String()
}

// Display writes spec as the platform's menus do: "⌘⇧V" on macOS and
// "Ctrl+Shift+V" elsewhere. An empty or invalid spec is empty, so a caller
// can leave out the hint it would have shown.
func Display(spec, goos string) string {
	c, err := Parse(spec)
	if err != nil || c.Key == "" {
		return ""
	}
	mac := goos == "darwin"
	var b strings.Builder
	for _, m := range []struct {
		bit Mod
		mac string
		pc  string
	}{
		{CmdOrCtrl, "⌘", "Ctrl+"},
		{Ctrl, "⌃", "Ctrl+"},
		{Alt, "⌥", "Alt+"},
		{Shift, "⇧", "Shift+"},
		{Super, "⌘", "Super+"},
	} {
		if c.Mods&m.bit == 0 {
			continue
		}
		if mac {
			b.WriteString(m.mac)
		} else {
			b.WriteString(m.pc)
		}
	}
	b.WriteString(displayKey(c.Key, mac))
	return b.String()
}

// Validate reports whether c may be assigned to an action: a function key
// alone is allowed, and every other key needs Cmd, Ctrl or Alt. Shift alone
// is not enough, as Shift and a letter still types.
func Validate(c Combo) error {
	if c.Key == "" {
		return nil
	}
	if isFunctionKey(c.Key) {
		return nil
	}
	if c.Mods&(CmdOrCtrl|Ctrl|Alt) == 0 {
		return ErrNeedsModifier
	}
	return nil
}

// FromEvent reads a key the window pressed. A key the layout names with no
// Key, as on a non-Latin layout, is read by its position. Modifier keys
// alone come as ErrModifierOnly.
func FromEvent(ev ui.InputEvent) (Combo, error) {
	key := ev.Key
	if key == ui.KeyUnknown {
		key = ev.PhysicalKey
	}
	if key == ui.KeyUnknown {
		return Combo{}, ErrModifierOnly
	}
	token, ok := KeyFromUI(key)
	if !ok {
		return Combo{}, ErrUnknownKey
	}
	return Combo{Mods: ModsFromUI(ev.Mods), Key: token}, nil
}

// UI gives the modifiers and key the window's Shortcut and the editor's
// bindings take.
func (c Combo) UI() (ui.Modifiers, ui.Key, bool) {
	key, ok := KeyToUI(c.Key)
	if !ok {
		return 0, ui.KeyUnknown, false
	}
	return c.Mods.UI(), key, true
}

// UI gives the modifiers as the window reads them.
func (m Mod) UI() ui.Modifiers {
	var out ui.Modifiers
	if m&CmdOrCtrl != 0 {
		out |= ui.Cmd
	}
	if m&Ctrl != 0 {
		out |= ui.Ctrl
	}
	if m&Alt != 0 {
		out |= ui.Alt
	}
	if m&Shift != 0 {
		out |= ui.Shift
	}
	if m&Super != 0 {
		out |= ui.Super
	}
	return out
}

// ModsFromUI reads the modifiers of a key event in the portable form the
// settings store keeps: the platform's command key becomes CmdOrCtrl.
func ModsFromUI(mods ui.Modifiers) Mod {
	var out Mod
	if mods&ui.Cmd != 0 {
		out |= CmdOrCtrl
	}
	if runtime.GOOS == "darwin" {
		if mods&ui.Ctrl != 0 {
			out |= Ctrl
		}
	} else if mods&ui.Super != 0 {
		out |= Super
	}
	if mods&ui.Alt != 0 {
		out |= Alt
	}
	if mods&ui.Shift != 0 {
		out |= Shift
	}
	return out
}

// keyTokens maps the keys ZPad lets a shortcut use to the canonical names
// MyGo's accelerator parser reads. Letters, digits and punctuation are one
// character; the rest are MyGo's named keys.
var keyTokens = map[ui.Key]string{}

var keyByToken = map[string]ui.Key{}

func init() {
	for i := 0; i < 10; i++ {
		keyTokens[ui.Key0+ui.Key(i)] = strconv.Itoa(i)
	}
	for i := 0; i < 26; i++ {
		keyTokens[ui.KeyA+ui.Key(i)] = string(rune('A' + i))
	}
	for i := 0; i < 12; i++ {
		keyTokens[ui.KeyF1+ui.Key(i)] = "F" + strconv.Itoa(i+1)
	}
	for k, v := range map[ui.Key]string{
		ui.KeyEnter:        "Enter",
		ui.KeyEscape:       "Escape",
		ui.KeyBackspace:    "Backspace",
		ui.KeyTab:          "Tab",
		ui.KeySpace:        "Space",
		ui.KeyDelete:       "Delete",
		ui.KeyInsert:       "Insert",
		ui.KeyHome:         "Home",
		ui.KeyEnd:          "End",
		ui.KeyPageUp:       "PageUp",
		ui.KeyPageDown:     "PageDown",
		ui.KeyLeft:         "Left",
		ui.KeyRight:        "Right",
		ui.KeyUp:           "Up",
		ui.KeyDown:         "Down",
		ui.KeyMinus:        "-",
		ui.KeyEqual:        "=",
		ui.KeyComma:        ",",
		ui.KeyPeriod:       ".",
		ui.KeySlash:        "/",
		ui.KeySemicolon:    ";",
		ui.KeyQuote:        "'",
		ui.KeyBracketLeft:  "[",
		ui.KeyBracketRight: "]",
		ui.KeyBackslash:    "\\",
		ui.KeyBackquote:    "`",
	} {
		keyTokens[k] = v
	}
	for k, v := range keyTokens {
		keyByToken[strings.ToLower(v)] = k
	}
}

// KeyFromUI names a key the settings store can keep.
func KeyFromUI(k ui.Key) (string, bool) {
	v, ok := keyTokens[k]
	return v, ok
}

// KeyToUI reads a key name, in any case.
func KeyToUI(name string) (ui.Key, bool) {
	if name == "" {
		return ui.KeyUnknown, false
	}
	k, ok := keyByToken[strings.ToLower(name)]
	return k, ok
}

// isFunctionKey reports whether key is F1 to F12, which may stand alone.
func isFunctionKey(key string) bool {
	if len(key) < 2 || key[0] != 'F' {
		return false
	}
	n, err := strconv.Atoi(key[1:])
	return err == nil && n >= 1 && n <= 12 && strconv.Itoa(n) == key[1:]
}

// displayKey writes a key as a menu does on the platform.
func displayKey(key string, mac bool) string {
	if !mac {
		return key
	}
	switch key {
	case "Enter":
		return "↩"
	case "Tab":
		return "⇥"
	case "Space":
		return "Space"
	case "Backspace":
		return "⌫"
	case "Delete":
		return "⌦"
	case "Escape":
		return "Esc"
	case "Up":
		return "↑"
	case "Down":
		return "↓"
	case "Left":
		return "←"
	case "Right":
		return "→"
	case "Home":
		return "↖"
	case "End":
		return "↘"
	case "PageUp":
		return "⇞"
	case "PageDown":
		return "⇟"
	case "Insert":
		return "Ins"
	}
	return key
}
