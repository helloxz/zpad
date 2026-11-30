package app

import (
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/encoding"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

func TestThemedMenusOpen(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/a.txt", "a"))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()

	if err := tt.Click(locales.ToolsMenu()); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	// The toolbar menu is the window-level comparison, a rule, then the
	// text tools. The exact list pins their order (JSON first, since it
	// alone works with nothing selected) and keeps case conversion out,
	// which the editor's own Transform submenu covers.
	want := []string{
		locales.CompareText(), "-",
		locales.JsonGroup(), locales.Base64Group(), locales.Md5Group(), locales.LineNumberGroup(),
	}
	if !slices.Equal(menu, want) {
		t.Fatalf("tools menu is %q, want %q", menu, want)
	}
	if r, ok := tt.Find(locales.JsonGroup()); ok {
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("cursor over a menu item %v, want the pointing hand", got)
		}
	} else {
		t.Fatalf("tools menu has no %q item", locales.JsonGroup())
	}
	tt.Key(0, ui.KeyEscape)

	if err := tt.Click(encoding.Label(encoding.UTF8)); err != nil {
		t.Fatal(err)
	}
	menu = tt.Menu()
	found := false
	for _, item := range menu {
		if item == locales.ReopenWithEncoding() {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("encoding menu %q has no reopen item", menu)
	}
}

// The menu runs outside the view, so a tab it adds owes the frame that shows
// it: CmdOrCtrl+N pressed while Command stayed down used to add its tabs to a
// view nothing rebuilt, and they appeared only once Command was let go.
func TestNewFileMenuAsksForAFrame(t *testing.T) {
	var frames int
	old := askFrame
	askFrame = func(*mygo.Window) { frames++ }
	t.Cleanup(func() { askFrame = old })

	a := New(settings.Default(), t.TempDir())
	item := findMenuItem(a.menuItems(), locales.NewFile())
	if item == nil || item.Click == nil {
		t.Fatalf("the menu has no %q item with a click handler", locales.NewFile())
	}
	item.Click(item, nil)
	if len(a.left.tabs) != 1 || a.left.active != 0 {
		t.Fatalf("the menu added %d tabs, active %d, want one active tab", len(a.left.tabs), a.left.active)
	}
	if frames != 1 {
		t.Fatalf("the menu asked for %d frames, want 1", frames)
	}
}

// The app sets its own menu bar, so macOS would have no Window menu at all
// and Cmd+M did nothing. RoleMinimize brings the shortcut back.
func TestWindowMenuMinimizes(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	menu := mygo.NewMenu(a.menuItems())

	var window *mygo.MenuItem
	for _, it := range menu.Items() {
		if it.Label == locales.MenuWindow() {
			window = it
			break
		}
	}
	if runtime.GOOS != "darwin" {
		if window != nil {
			t.Fatalf("the menu bar has a %q menu on %s", locales.MenuWindow(), runtime.GOOS)
		}
		return
	}
	if window == nil || len(window.Submenu) == 0 {
		t.Fatalf("the menu bar has no %q menu", locales.MenuWindow())
	}
	item := window.Submenu[0]
	if item.Role != mygo.RoleMinimize {
		t.Fatalf("%q starts with role %q, want %q", locales.MenuWindow(), item.Role, mygo.RoleMinimize)
	}
	if item.Accelerator != "CmdOrCtrl+M" {
		t.Fatalf("minimize is %q, want CmdOrCtrl+M", item.Accelerator)
	}
}

func findMenuItem(items []*mygo.MenuItem, label string) *mygo.MenuItem {
	for _, it := range items {
		if it.Label == label {
			return it
		}
		if found := findMenuItem(it.Submenu, label); found != nil {
			return found
		}
	}
	return nil
}

// The update item is ours rather than the plugin's: the plugin's label
// would panic in tests, where the plugin is not used, and could not follow
// the app's own language the way the rest of the menu does. It and the
// toolbar button share the app's checkUpdates hook.
func TestCheckForUpdatesMenuEntry(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	calls := 0
	a.checkUpdates = func() { calls++ }
	var item *mygo.MenuItem
	var walk func(items []*mygo.MenuItem)
	walk = func(items []*mygo.MenuItem) {
		for _, it := range items {
			if it.Label == locales.CheckForUpdates() {
				item = it
			}
			walk(it.Submenu)
		}
	}
	walk(a.menuItems())
	if item == nil {
		t.Fatalf("the menu has no %q item", locales.CheckForUpdates())
	}
	if item.Click == nil {
		t.Fatalf("%q has no click handler", locales.CheckForUpdates())
	}
	item.Click(item, nil)
	if calls != 1 {
		t.Fatalf("the menu item checked %d times, want 1", calls)
	}
}

// The toolbar opens the same check as the menu.
func TestToolbarCheckForUpdatesButton(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	calls := 0
	a.checkUpdates = func() { calls++ }
	tt := ui.NewTester(a.View, 1200, 800)
	if err := tt.Click(locales.CheckForUpdates()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("the toolbar button checked %d times, want 1", calls)
	}
}

// The About item is ours rather than the system's, so that the dialog can
// show the license and the repository.
func TestAboutMenuEntry(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	var about *mygo.MenuItem
	var walk func(items []*mygo.MenuItem)
	walk = func(items []*mygo.MenuItem) {
		for _, it := range items {
			if it.Label == locales.AboutApp() {
				about = it
			}
			walk(it.Submenu)
		}
	}
	walk(a.menuItems())
	if about == nil {
		t.Fatalf("the menu has no %q item", locales.AboutApp())
	}
	if about.Click == nil {
		t.Fatalf("%q has no click handler", locales.AboutApp())
	}
	about.Click(about, nil)
	if !a.aboutOpen {
		t.Fatal("choosing About did not open the dialog")
	}
}
