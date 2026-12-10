package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

// The switch is in the settings, next to the other window-wide choices, and
// describes what pinning does.
func TestSettingsShowAlwaysOnTop(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.showSettings = true
	tt := ui.NewTester(a.View, 900, 760)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleSwitch, locales.AlwaysOnTop()); !ok {
		t.Fatalf("the settings have no %q switch; texts %q", locales.AlwaysOnTop(), tt.Texts())
	}
	if !tt.HasText(locales.AlwaysOnTopDescription()) {
		t.Fatalf("the switch has no description; texts %q", tt.Texts())
	}
	if a.Settings.AlwaysOnTop {
		t.Fatal("the window starts pinned")
	}
}

// Every way of changing the pin reads the one setting and leaves the menu
// check mark in step with it, so the switch, the menu and a shortcut never
// disagree.
func TestSetAlwaysOnTopSyncsMenuAndSetting(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.InstallMenu()
	item := a.alwaysOnTopItem
	if item == nil {
		t.Fatal("the menu has no window pin item")
	}
	if item.Checked {
		t.Fatal("the menu item starts checked")
	}

	a.setAlwaysOnTop(true)
	if !a.Settings.AlwaysOnTop || !item.Checked {
		t.Fatalf("pinning left setting %v and menu %v", a.Settings.AlwaysOnTop, item.Checked)
	}
	a.setAlwaysOnTop(false)
	if a.Settings.AlwaysOnTop || item.Checked {
		t.Fatalf("unpinning left setting %v and menu %v", a.Settings.AlwaysOnTop, item.Checked)
	}
}

// A shortcut the user assigns to the action pins the window and lets it
// down again.
func TestAlwaysOnTopShortcut(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.Settings.Shortcuts = map[string]string{"alwaysOnTop": "CmdOrCtrl+Alt+T"}
	a.applyShortcuts()
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	tt.Key(ui.Cmd|ui.Alt, ui.KeyT)
	tt.Frame()
	if !a.Settings.AlwaysOnTop {
		t.Fatal("the shortcut did not pin the window")
	}
	tt.Key(ui.Cmd|ui.Alt, ui.KeyT)
	tt.Frame()
	if a.Settings.AlwaysOnTop {
		t.Fatal("the shortcut did not let the window down")
	}
}

// The choice is saved, so the next launch opens pinned.
func TestAlwaysOnTopPersists(t *testing.T) {
	dir := t.TempDir()
	a := New(settings.Default(), dir)
	a.setAlwaysOnTop(true)

	loaded, err := settings.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.AlwaysOnTop {
		t.Fatal("the pinned window was not saved")
	}
}
