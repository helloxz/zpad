package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/recent"
	"github.com/helloxz/zpad/internal/session"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

func TestRecentWorkspacesFileMenuAndReservedShortcut(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	item := findMenuItem(a.menuItems(), locales.OpenRecentWorkspacesEllipsis())
	if item == nil {
		t.Fatalf("file menu has no %q item", locales.OpenRecentWorkspacesEllipsis())
	}
	if item.Accelerator != "CmdOrCtrl+Alt+O" {
		t.Fatalf("accelerator = %q, want CmdOrCtrl+Alt+O", item.Accelerator)
	}
	if item.Click == nil {
		t.Fatalf("%q has no click handler", locales.OpenRecentWorkspacesEllipsis())
	}
	item.Click(item, nil)
	if !a.recentWorkspacesOpen {
		t.Fatal("clicking file menu item did not open recent workspaces modal")
	}
	if !slices.Contains(reservedShortcuts(), "CmdOrCtrl+Alt+O") {
		t.Fatal("CmdOrCtrl+Alt+O must be in reservedShortcuts")
	}
}

func TestRecentWorkspacesSwitchKeepsOpenTabs(t *testing.T) {
	settingsDir := t.TempDir()
	ws1 := filepath.Join(t.TempDir(), "alpha-project")
	ws2 := filepath.Join(t.TempDir(), "beta-project")
	for _, dir := range []string{ws1, ws2} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file1 := filepath.Join(ws1, "note.txt")
	if err := os.WriteFile(file1, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New(settings.Default(), settingsDir)
	a.setWorkspace(ws1)
	a.addDocument(docAt(file1, "hello"))
	a.setWorkspace(ws2)

	// Verify persistence in recent-workspaces.json, most recent first.
	stored, err := recent.Load(settingsDir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored.Paths(), []string{ws2, ws1}) {
		t.Fatalf("stored recent workspaces = %q, want [%q %q]", stored.Paths(), ws2, ws1)
	}

	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()

	// Open modal via CmdOrCtrl+Alt+O shortcut.
	tt.Key(ui.Cmd|ui.Alt, ui.KeyO)
	tt.Frame()
	if !a.recentWorkspacesOpen {
		t.Fatal("CmdOrCtrl+Alt+O did not open recent workspaces modal")
	}
	for _, want := range []string{locales.OpenRecentWorkspaces(), "alpha-project", "beta-project", locales.RecentWorkspacesCurrent()} {
		if !tt.HasText(want) {
			t.Errorf("modal missing %q; texts %q", want, tt.Texts())
		}
	}

	// Arrow down to alpha-project and press Enter to switch.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if a.recentWorkspacesOpen {
		t.Fatal("modal stayed open after selecting workspace")
	}
	if a.root != ws1 {
		t.Fatalf("workspace root = %q, want %q", a.root, ws1)
	}
	// Existing open tab must remain open.
	if len(a.left.tabs) != 1 || a.left.tabs[0].doc.Path != file1 {
		t.Fatalf("open tabs = %v, want %q preserved", a.left.tabs, file1)
	}
	// alpha-project should now be at the top of recent-workspaces.json.
	stored, err = recent.Load(settingsDir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored.Paths(), []string{ws1, ws2}) {
		t.Fatalf("after switch stored = %q, want [%q %q]", stored.Paths(), ws1, ws2)
	}
}

func TestRecentWorkspacesFilterRemoveAndClear(t *testing.T) {
	settingsDir := t.TempDir()
	ws1 := filepath.Join(t.TempDir(), "first-repo")
	ws2 := filepath.Join(t.TempDir(), "second-repo")
	ws3 := filepath.Join(t.TempDir(), "third-repo")
	for _, dir := range []string{ws1, ws2, ws3} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	a := New(settings.Default(), settingsDir)
	a.setWorkspace(ws1)
	a.setWorkspace(ws2)
	a.setWorkspace(ws3)

	tt := ui.NewTester(a.View, 1000, 700)
	a.openRecentWorkspaces()
	tt.Frame()

	// Filter for "second".
	tt.Type("second")
	tt.Frame()
	if len(a.recentWorkspacesRows) != 1 || a.recentWorkspacesRows[0] != ws2 {
		t.Fatalf("filtered rows = %q, want [%q]", a.recentWorkspacesRows, ws2)
	}

	// Clicking the row remove button removes second-repo.
	if err := tt.Click(locales.RecentWorkspacesRemove()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.recentWorkspacesRows) != 0 {
		t.Fatalf("after remove rows = %q, want empty", a.recentWorkspacesRows)
	}
	if !tt.HasText(locales.RecentWorkspacesNoMatch()) {
		t.Fatalf("expected no-match message; texts %q", tt.Texts())
	}

	// Clear search query to see remaining two workspaces.
	if err := tt.Click(locales.SearchClear()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(a.recentWorkspacesRows, []string{ws3, ws1}) {
		t.Fatalf("rows after clear query = %q, want [%q %q]", a.recentWorkspacesRows, ws3, ws1)
	}

	// Click Clear History in the footer.
	if err := tt.Click(locales.RecentWorkspacesClear()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.ensureRecentWorkspaces().Count() != 0 {
		t.Fatalf("count after clear = %d, want 0", a.ensureRecentWorkspaces().Count())
	}
	if !tt.HasText(locales.RecentWorkspacesEmpty()) {
		t.Fatalf("expected empty state message; texts %q", tt.Texts())
	}

	// Escape closes the modal.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.recentWorkspacesOpen {
		t.Fatal("Escape did not close recent workspaces modal")
	}
}

func TestRecentWorkspacesMissingDirectoryShowsToast(t *testing.T) {
	settingsDir := t.TempDir()
	wsKeep := filepath.Join(t.TempDir(), "keep-ws")
	wsGone := filepath.Join(t.TempDir(), "gone-ws")
	for _, dir := range []string{wsKeep, wsGone} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	a := New(settings.Default(), settingsDir)
	a.setWorkspace(wsGone)
	a.setWorkspace(wsKeep)

	if err := os.RemoveAll(wsGone); err != nil {
		t.Fatal(err)
	}

	tt := ui.NewTester(a.View, 1000, 700)
	a.openRecentWorkspaces()
	tt.Frame()
	if err := tt.Click("gone-ws"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if a.root != wsKeep {
		t.Fatalf("workspace changed to %q on missing directory, want %q kept", a.root, wsKeep)
	}
	if !tt.HasText(locales.RecentWorkspacesMissing()) {
		t.Fatalf("expected missing workspace toast %q; texts %q", locales.RecentWorkspacesMissing(), tt.Texts())
	}
}

func TestRecentWorkspacesEmptyPanelAndRestoreAndRename(t *testing.T) {
	settingsDir := t.TempDir()
	base := t.TempDir()
	ws := filepath.Join(base, "orig-ws")
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatal(err)
	}

	// Simulate an existing session before recent-workspaces.json existed.
	if err := session.Save(settingsDir, session.State{Root: ws, SidebarOpen: true}); err != nil {
		t.Fatal(err)
	}
	a := New(settings.Default(), settingsDir)
	a.RestoreSession()
	if !slices.Equal(a.ensureRecentWorkspaces().Paths(), []string{ws}) {
		t.Fatalf("restoreSession did not record workspace: %q", a.ensureRecentWorkspaces().Paths())
	}

	// Renaming the workspace folder updates recent-workspaces.json too.
	renamed := filepath.Join(base, "renamed-ws")
	if err := os.Rename(ws, renamed); err != nil {
		t.Fatal(err)
	}
	a.finishRename(ws, renamed)
	if !slices.Equal(a.ensureRecentWorkspaces().Paths(), []string{renamed}) {
		t.Fatalf("after rename recent workspaces = %q, want [%q]", a.ensureRecentWorkspaces().Paths(), renamed)
	}

	// Closing workspace leaves the Recent Workspaces button in the empty workspace panel.
	a.closeWorkspace()
	a.sidebarTab = sidebarWorkspace
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	if !tt.HasText(locales.OpenRecentWorkspaces()) {
		t.Fatalf("empty workspace panel missing %q button; texts %q", locales.OpenRecentWorkspaces(), tt.Texts())
	}
	if err := tt.Click(locales.OpenRecentWorkspaces()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.recentWorkspacesOpen {
		t.Fatal("clicking empty workspace panel button did not open recent workspaces modal")
	}
}

func TestRecentWorkspacesArrowNavigationAcrossFocusStates(t *testing.T) {
	settingsDir := t.TempDir()
	ws1 := filepath.Join(t.TempDir(), "ws-one")
	ws2 := filepath.Join(t.TempDir(), "ws-two")
	ws3 := filepath.Join(t.TempDir(), "ws-three")
	for _, dir := range []string{ws1, ws2, ws3} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	a := New(settings.Default(), settingsDir)
	a.setWorkspace(ws1)
	a.setWorkspace(ws2)
	a.setWorkspace(ws3)
	a.Settings.SidebarOpen = true
	a.sidebarTab = sidebarWorkspace

	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()

	// Open via sidebar ⋯ menu (popover menu -> modal transition).
	if err := tt.Click(locales.SidebarMenu()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(locales.OpenRecentWorkspacesEllipsis()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.recentWorkspacesOpen {
		t.Fatal("sidebar menu did not open recent workspaces modal")
	}
	if a.recentWorkspacesSel != 0 {
		t.Fatalf("initial selection = %d, want 0", a.recentWorkspacesSel)
	}

	// Press Down repeatedly (0 -> 1 -> 2 -> wrap 0) then Up (0 -> 2).
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.recentWorkspacesSel != 1 {
		t.Fatalf("after first Down sel = %d, want 1", a.recentWorkspacesSel)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.recentWorkspacesSel != 2 {
		t.Fatalf("after second Down sel = %d, want 2", a.recentWorkspacesSel)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.recentWorkspacesSel != 0 {
		t.Fatalf("after wrap Down sel = %d, want 0", a.recentWorkspacesSel)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if a.recentWorkspacesSel != 2 {
		t.Fatalf("after Up sel = %d, want 2", a.recentWorkspacesSel)
	}

	// Move focus away from the search input via Tab; Up/Down must still work.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if a.recentWorkspacesSel != 1 {
		t.Fatalf("after Tab + Up sel = %d, want 1", a.recentWorkspacesSel)
	}
}
