package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/recent"
	"github.com/helloxz/zpad/internal/session"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

func TestRecentFilesSubmenuEmptyOpenAndClear(t *testing.T) {
	settingsDir := t.TempDir()
	dir := t.TempDir()
	f1 := filepath.Join(dir, "alpha.txt")
	f2 := filepath.Join(dir, "beta.txt")
	if err := os.WriteFile(f1, []byte("alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("beta"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New(settings.Default(), settingsDir)

	// Empty submenu shows a single disabled placeholder.
	sub := findMenuItem(a.menuItems(), locales.OpenRecentFiles())
	if sub == nil {
		t.Fatalf("file menu missing %q submenu", locales.OpenRecentFiles())
	}
	if len(sub.Submenu) != 1 || !sub.Submenu[0].Disabled || sub.Submenu[0].Label != locales.RecentFilesEmpty() {
		t.Fatalf("empty submenu = %+v, want disabled %q", sub.Submenu, locales.RecentFilesEmpty())
	}

	// Open both files permanently, then close alpha.txt.
	a.OpenPaths([]string{f1})
	a.OpenPaths([]string{f2})
	a.removeTab(0, 0) // close alpha.txt

	stored, err := recent.LoadFiles(settingsDir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored.Paths(), []string{f2, f1}) {
		t.Fatalf("stored recent files = %q, want [%q %q]", stored.Paths(), f2, f1)
	}

	// Submenu lists beta.txt, alpha.txt, separator, Clear History.
	sub = findMenuItem(a.menuItems(), locales.OpenRecentFiles())
	if len(sub.Submenu) != 4 {
		t.Fatalf("submenu length = %d, want 4", len(sub.Submenu))
	}
	if !strings.HasPrefix(sub.Submenu[0].Label, "beta.txt") || !strings.HasPrefix(sub.Submenu[1].Label, "alpha.txt") {
		t.Fatalf("submenu order = [%q %q], want beta.txt then alpha.txt", sub.Submenu[0].Label, sub.Submenu[1].Label)
	}
	if sub.Submenu[2].Type != mygo.MenuItemSeparator {
		t.Fatalf("item 2 type = %v, want separator", sub.Submenu[2].Type)
	}
	if sub.Submenu[3].Label != locales.RecentWorkspacesClear() {
		t.Fatalf("last item = %q, want %q", sub.Submenu[3].Label, locales.RecentWorkspacesClear())
	}

	// Clicking alpha.txt in submenu reopens it and moves it to the top.
	sub.Submenu[1].Click(sub.Submenu[1], nil)
	if a.findDocument(f1) == nil {
		t.Fatalf("clicking recent file did not reopen %q", f1)
	}
	stored, err = recent.LoadFiles(settingsDir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored.Paths(), []string{f1, f2}) {
		t.Fatalf("after reopen stored = %q, want [%q %q]", stored.Paths(), f1, f2)
	}

	// Clicking Clear History empties recent-files.json and the submenu.
	sub = findMenuItem(a.menuItems(), locales.OpenRecentFiles())
	clearItem := sub.Submenu[len(sub.Submenu)-1]
	clearItem.Click(clearItem, nil)
	stored, err = recent.LoadFiles(settingsDir)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Count() != 0 {
		t.Fatalf("after clear count = %d, want 0", stored.Count())
	}
}

func TestRecentFilesSkipsPreviewTabsAndLogUntilPinned(t *testing.T) {
	settingsDir := t.TempDir()
	dir := t.TempDir()
	previewFile := filepath.Join(dir, "peek.txt")
	editFile := filepath.Join(dir, "edit.txt")
	if err := os.WriteFile(previewFile, []byte("peek"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(editFile, []byte("edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(settingsDir, LogName)
	if err := os.WriteFile(logFile, []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New(settings.Default(), settingsDir)

	// Opening the diagnostic log must not pollute recent files.
	a.OpenLog()
	if a.ensureRecentFiles().Count() != 0 {
		t.Fatalf("OpenLog recorded recent files: %q", a.ensureRecentFiles().Paths())
	}

	// Preview tab click must not record the file yet.
	a.openPreview(previewFile)
	if a.ensureRecentFiles().Count() != 0 {
		t.Fatalf("preview tab recorded recent files prematurely: %q", a.ensureRecentFiles().Paths())
	}

	// Pinning the preview tab records it.
	a.pinPath(previewFile)
	if !slices.Equal(a.ensureRecentFiles().Paths(), []string{previewFile}) {
		t.Fatalf("after pin recent files = %q, want [%q]", a.ensureRecentFiles().Paths(), previewFile)
	}

	// Editing a preview tab pins it and records it.
	a.openPreview(editFile)
	if !slices.Equal(a.ensureRecentFiles().Paths(), []string{previewFile}) {
		t.Fatalf("second preview tab recorded prematurely: %q", a.ensureRecentFiles().Paths())
	}
	doc := a.findDocument(editFile)
	if doc == nil {
		t.Fatal("editFile not open")
	}
	doc.Buffer.Set("edited")
	a.pinModifiedTabs()
	if !slices.Equal(a.ensureRecentFiles().Paths(), []string{editFile, previewFile}) {
		t.Fatalf("after edit-pin recent files = %q, want [%q %q]", a.ensureRecentFiles().Paths(), editFile, previewFile)
	}
}

func TestRecentFilesMissingRenameDeleteAndSessionSeed(t *testing.T) {
	settingsDir := t.TempDir()
	dir := t.TempDir()
	f1 := filepath.Join(dir, "one.txt")
	f2 := filepath.Join(dir, "two.txt")
	for _, f := range []string{f1, f2} {
		if err := os.WriteFile(f, []byte("hi"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Upgrade seed: existing session with no recent-files.json seeds once.
	if err := session.Save(settingsDir, session.State{
		Left: session.PaneState{
			Tabs:   []session.TabState{{Path: f1}, {Path: f2}},
			Active: 1,
		},
	}); err != nil {
		t.Fatal(err)
	}
	a := New(settings.Default(), settingsDir)
	a.RestoreSession()
	if !slices.Equal(a.ensureRecentFiles().Paths(), []string{f2, f1}) {
		t.Fatalf("session seed = %q, want [%q %q]", a.ensureRecentFiles().Paths(), f2, f1)
	}

	// Rename f1 -> f1Renamed updates recent-files.json.
	f1Renamed := filepath.Join(dir, "one-renamed.txt")
	if err := os.Rename(f1, f1Renamed); err != nil {
		t.Fatal(err)
	}
	a.finishRename(f1, f1Renamed)
	if !slices.Equal(a.ensureRecentFiles().Paths(), []string{f2, f1Renamed}) {
		t.Fatalf("after rename = %q, want [%q %q]", a.ensureRecentFiles().Paths(), f2, f1Renamed)
	}

	// Delete f1Renamed inside ZPad removes it from recent-files.json.
	a.finishDelete(f1Renamed)
	if !slices.Equal(a.ensureRecentFiles().Paths(), []string{f2}) {
		t.Fatalf("after delete = %q, want [%q]", a.ensureRecentFiles().Paths(), f2)
	}

	// External deletion: clicking the submenu entry shows missing toast and removes it.
	a.removeTab(0, 0) // close f2 so clicking must stat disk
	if err := os.Remove(f2); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.View, 900, 600)
	a.openRecentFile(f2)
	tt.Frame()
	if !tt.HasText(locales.RecentFileMissing()) {
		t.Fatalf("expected missing file toast %q; texts %q", locales.RecentFileMissing(), tt.Texts())
	}
	if a.ensureRecentFiles().Count() != 0 {
		t.Fatalf("missing recent file was not pruned: %q", a.ensureRecentFiles().Paths())
	}
}
