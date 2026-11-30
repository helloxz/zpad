package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/settings"
)

// The editor's font size steps with Cmd/Ctrl and the plus or minus key, and
// an open editor follows the setting on the next frame.
func TestFontSizeShortcuts(t *testing.T) {
	dir := t.TempDir()
	a := New(settings.Default(), dir)
	a.addDocument(docAt("/tmp/font.txt", "hello"))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()

	tab := a.activeTab()
	if tab == nil {
		t.Fatal("the app has no active tab")
	}
	// The editor takes the keyboard, as it does when a file opens: the
	// shortcut must still reach the window.
	if !tab.state.Focused() {
		t.Fatal("the editor does not have the keyboard")
	}

	tt.Key(ui.Cmd, ui.KeyEqual)
	tt.Frame()
	if a.Settings.FontSize != 14 {
		t.Fatalf("font size %v after plus, want 14", a.Settings.FontSize)
	}
	if tab.state.Font.Size != 14 {
		t.Fatalf("editor font size %v, want 14", tab.state.Font.Size)
	}

	// Most keyboards type the plus as Shift+=.
	tt.Key(ui.Cmd|ui.Shift, ui.KeyEqual)
	tt.Frame()
	if a.Settings.FontSize != 15 {
		t.Fatalf("font size %v after Shift plus, want 15", a.Settings.FontSize)
	}

	tt.Key(ui.Cmd, ui.KeyMinus)
	tt.Frame()
	if a.Settings.FontSize != 14 {
		t.Fatalf("font size %v after minus, want 14", a.Settings.FontSize)
	}

	loaded, err := settings.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.FontSize != 14 {
		t.Fatalf("saved font size %v, want 14", loaded.FontSize)
	}
}

// The size stays within 10 to 28, as the setting says.
func TestFontSizeShortcutsClamp(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()

	a.Settings.FontSize = 28
	tt.Key(ui.Cmd, ui.KeyEqual)
	tt.Frame()
	if a.Settings.FontSize != 28 {
		t.Fatalf("font size %v above the range, want 28", a.Settings.FontSize)
	}

	a.Settings.FontSize = 10
	tt.Key(ui.Cmd, ui.KeyMinus)
	tt.Frame()
	if a.Settings.FontSize != 10 {
		t.Fatalf("font size %v below the range, want 10", a.Settings.FontSize)
	}
}

// Cmd/Ctrl+0 goes back to the first launch's size.
func TestFontSizeShortcutResets(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.Settings.FontSize = 20
	a.fontSize = 20
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()

	tt.Key(ui.Cmd, ui.Key0)
	tt.Frame()
	if want := settings.Default().FontSize; a.Settings.FontSize != want {
		t.Fatalf("font size %v after reset, want %v", a.Settings.FontSize, want)
	}
	if want := float64(settings.Default().FontSize); a.fontSize != want {
		t.Fatalf("settings field %v after reset, want %v", a.fontSize, want)
	}
}

// Cmd/Ctrl and the wheel step the editor's font size once a notch, and the
// wheel without the modifier stays the editor's to scroll.
func TestFontSizeWheel(t *testing.T) {
	dir := t.TempDir()
	a := New(settings.Default(), dir)
	a.addDocument(docAt("/tmp/font.txt", "hello"))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	tab := a.activeTab()
	if tab == nil {
		t.Fatal("the app has no active tab")
	}

	if !a.editorInput(tab, ui.InputEvent{Kind: ui.InputScroll, Mods: ui.Cmd, DY: -30}) {
		t.Fatal("the editor kept the wheel with the modifier")
	}
	if a.Settings.FontSize != 14 {
		t.Fatalf("font size %v after the wheel, want 14", a.Settings.FontSize)
	}

	if a.editorInput(tab, ui.InputEvent{Kind: ui.InputScroll, DY: -30}) {
		t.Fatal("the wheel without the modifier was taken")
	}
	if a.Settings.FontSize != 14 {
		t.Fatalf("font size %v after the plain wheel, want 14", a.Settings.FontSize)
	}

	a.editorInput(tab, ui.InputEvent{Kind: ui.InputScroll, Mods: ui.Cmd, DY: 30})
	if a.Settings.FontSize != 13 {
		t.Fatalf("font size %v after the wheel down, want 13", a.Settings.FontSize)
	}

	loaded, err := settings.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.FontSize != 13 {
		t.Fatalf("saved font size %v, want 13", loaded.FontSize)
	}
}

// A touchpad's precise scrolls add up to a step. Turning the other way starts
// the count over, so the size answers at once.
func TestFontSizeWheelAddsUp(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/font.txt", "hello"))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	tab := a.activeTab()
	if tab == nil {
		t.Fatal("the app has no active tab")
	}
	scroll := func(dy float32) bool {
		return a.editorInput(tab, ui.InputEvent{Kind: ui.InputScroll, Mods: ui.Cmd, DY: dy, Precise: true})
	}

	for range 2 {
		if !scroll(-20) {
			t.Fatal("the editor kept the touchpad's scroll")
		}
	}
	if a.Settings.FontSize != 13 {
		t.Fatalf("font size %v before a whole step, want 13", a.Settings.FontSize)
	}
	if !scroll(-20) {
		t.Fatal("the editor kept the touchpad's scroll")
	}
	if a.Settings.FontSize != 14 {
		t.Fatalf("font size %v after a whole step, want 14", a.Settings.FontSize)
	}

	// 40 DIPs up, then 30 down: the count turns over at once, and 30 more
	// make the step down.
	scroll(-40)
	if !scroll(30) {
		t.Fatal("the editor kept the touchpad's scroll")
	}
	if a.Settings.FontSize != 14 {
		t.Fatalf("font size %v before the turn is done, want 14", a.Settings.FontSize)
	}
	scroll(30)
	if a.Settings.FontSize != 13 {
		t.Fatalf("font size %v after the turn, want 13", a.Settings.FontSize)
	}
}

// Windows sends a touchpad's pinch as zooming with Ctrl held; a pinch without
// the modifier is the system's.
func TestFontSizePinch(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/font.txt", "hello"))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	tab := a.activeTab()
	if tab == nil {
		t.Fatal("the app has no active tab")
	}

	if a.editorInput(tab, ui.InputEvent{Kind: ui.InputZoom, Scale: 1.1}) {
		t.Fatal("a pinch without the modifier was taken")
	}
	if !a.editorInput(tab, ui.InputEvent{Kind: ui.InputZoom, Mods: ui.Cmd, Scale: 1.1}) {
		t.Fatal("the editor kept the pinch with the modifier")
	}
	if a.Settings.FontSize != 14 {
		t.Fatalf("font size %v after the pinch, want 14", a.Settings.FontSize)
	}
}

// The new handler leaves a plain touchpad scroll to the editor.
func TestPlainWheelStillScrollsEditor(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/scroll.txt", strings.Repeat("line\n", 300)))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	tab := a.activeTab()
	if tab == nil {
		t.Fatal("the app has no active tab")
	}

	tt.Scroll(450, 300, 0, 200)
	tt.Frame()
	if got := tab.state.ScrollY(); got <= 0 {
		t.Fatalf("plain scroll left the editor at %v", got)
	}
	if a.Settings.FontSize != settings.Default().FontSize {
		t.Fatalf("plain scroll changed the font size to %v", a.Settings.FontSize)
	}
}
