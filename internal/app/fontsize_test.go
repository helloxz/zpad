package app

import (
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
