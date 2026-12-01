package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

// stubShowItemInFolder records the paths the file manager would open in the
// order they were asked for.
func stubShowItemInFolder(t *testing.T, calls *[]string) {
	t.Helper()
	old := showItemInFolder
	showItemInFolder = func(path string) { *calls = append(*calls, path) }
	t.Cleanup(func() { showItemInFolder = old })
}

func TestShowActiveInFileManagerRevealsTheActiveFile(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/reveal.txt", "x"))
	var calls []string
	stubShowItemInFolder(t, &calls)

	a.ShowActiveInFileManager()

	if len(calls) != 1 || calls[0] != "/tmp/reveal.txt" {
		t.Fatalf("revealed %q, want [/tmp/reveal.txt]", calls)
	}
}

func TestShowActiveInFileManagerSkipsAnUntitledDocument(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(a.newUntitledDocument())
	var calls []string
	stubShowItemInFolder(t, &calls)

	if a.canRevealActive() {
		t.Fatal("an untitled document has no path to reveal")
	}
	a.ShowActiveInFileManager()
	if len(calls) != 0 {
		t.Fatalf("revealed %q, want nothing", calls)
	}
}

func TestShowActiveInFileManagerSkipsAnEmptyWindow(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	var calls []string
	stubShowItemInFolder(t, &calls)

	if a.canRevealActive() {
		t.Fatal("a window with no tabs has nothing to reveal")
	}
	a.ShowActiveInFileManager()
	if len(calls) != 0 {
		t.Fatalf("revealed %q, want nothing", calls)
	}
}

// The active pane decides which file the button reveals, so a split with a
// second file on the right reveals that one.
func TestShowActiveInFileManagerUsesTheActivePane(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/left.txt", "x"))
	a.toggleSplit()
	a.addDocument(docAt("/tmp/right.txt", "y"))
	var calls []string
	stubShowItemInFolder(t, &calls)

	a.ShowActiveInFileManager()

	if a.activePane != 1 {
		t.Fatalf("active pane %d, want 1", a.activePane)
	}
	if len(calls) != 1 || calls[0] != "/tmp/right.txt" {
		t.Fatalf("revealed %q, want [/tmp/right.txt]", calls)
	}
}

func TestStatusBarRevealButtonFollowsTheActiveTab(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()

	if info, ok := tt.Access(locales.RevealInFileManager()); ok {
		t.Fatalf("the status bar shows the reveal button with no tab open: %+v", info)
	}

	a.addDocument(docAt("/tmp/reveal.txt", "x"))
	tt.Frame()
	info, ok := tt.Access(locales.RevealInFileManager())
	if !ok || info.Disabled {
		t.Fatalf("the status bar has no reveal button for a saved file: %+v, found %v", info, ok)
	}

	var calls []string
	stubShowItemInFolder(t, &calls)
	if err := tt.Click(locales.RevealInFileManager()); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0] != "/tmp/reveal.txt" {
		t.Fatalf("the button revealed %q, want [/tmp/reveal.txt]", calls)
	}

	a.NewFile()
	tt.Frame()
	if info, ok := tt.Access(locales.RevealInFileManager()); ok {
		t.Fatalf("the status bar shows the reveal button for an untitled tab: %+v", info)
	}
}

func TestTabContextMenuRevealsSavedFile(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/reveal.txt", "x"))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	if err := tt.RightClick("reveal.txt"); err != nil {
		t.Fatal(err)
	}
	if !menuHas(tt.Menu(), locales.RevealInFileManager()) {
		t.Fatalf("tab menu %q does not show %q", tt.Menu(), locales.RevealInFileManager())
	}

	var calls []string
	stubShowItemInFolder(t, &calls)
	if err := tt.ChooseMenuItem(locales.RevealInFileManager()); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0] != "/tmp/reveal.txt" {
		t.Fatalf("the menu revealed %q, want [/tmp/reveal.txt]", calls)
	}
}

// treeDir makes sub inside dir and returns its path.
func treeDir(t *testing.T, dir, sub string) string {
	t.Helper()
	path := filepath.Join(dir, sub)
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// A folder row opens that folder itself in the file manager, rather than
// showing it inside its parent.
func TestWorkspaceFolderMenuOpensInFileManager(t *testing.T) {
	dir := t.TempDir()
	sub := treeDir(t, dir, "docs")
	_, tt := previewTestApp(t, dir)

	if err := tt.RightClick("docs"); err != nil {
		t.Fatal(err)
	}
	if menu := tt.Menu(); !menuHas(menu, locales.OpenInFileManager()) {
		t.Fatalf("folder menu %q does not show %q", menu, locales.OpenInFileManager())
	}
	var calls []string
	stubOpenWithSystem(t, &calls, nil)
	if err := tt.ChooseMenuItem(locales.OpenInFileManager()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []string{sub}) {
		t.Fatalf("opened %q, want [%q]", calls, sub)
	}
}

// A file row shows the file in its folder, as a tab's menu does.
func TestWorkspaceFileMenuRevealsInFileManager(t *testing.T) {
	dir := t.TempDir()
	path := treeFile(t, dir, "a.txt")
	_, tt := previewTestApp(t, dir)

	if err := tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	if menu := tt.Menu(); !menuHas(menu, locales.RevealInFileManager()) {
		t.Fatalf("file menu %q does not show %q", menu, locales.RevealInFileManager())
	}
	var calls []string
	stubShowItemInFolder(t, &calls)
	if err := tt.ChooseMenuItem(locales.RevealInFileManager()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []string{path}) {
		t.Fatalf("revealed %q, want [%q]", calls, path)
	}
}

// The Home tab's folder rows offer the same way into the file manager.
func TestHomeFolderMenuOpensInFileManager(t *testing.T) {
	dir := t.TempDir()
	sub := treeDir(t, dir, "docs")
	_, tt := homeTestApp(t, dir)

	if err := tt.RightClick("docs"); err != nil {
		t.Fatal(err)
	}
	if menu := tt.Menu(); !menuHas(menu, locales.OpenInFileManager()) {
		t.Fatalf("folder menu %q does not show %q", menu, locales.OpenInFileManager())
	}
	var calls []string
	stubOpenWithSystem(t, &calls, nil)
	if err := tt.ChooseMenuItem(locales.OpenInFileManager()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []string{sub}) {
		t.Fatalf("opened %q, want [%q]", calls, sub)
	}
}

// The open files list reveals a saved document, and keeps offering nothing
// for an untitled one.
func TestOpenFilesMenuRevealsInFileManager(t *testing.T) {
	dir := t.TempDir()
	path := treeFile(t, dir, "a.txt")
	a := New(settings.Default(), t.TempDir())
	a.setWorkspace(dir)
	a.sidebarTab = sidebarFiles
	a.addDocument(docAt(path, "a"))
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()

	if err := tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	if menu := tt.Menu(); !menuHas(menu, locales.RevealInFileManager()) {
		t.Fatalf("open files menu %q does not show %q", menu, locales.RevealInFileManager())
	}
	var calls []string
	stubShowItemInFolder(t, &calls)
	if err := tt.ChooseMenuItem(locales.RevealInFileManager()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []string{path}) {
		t.Fatalf("revealed %q, want [%q]", calls, path)
	}
}

// A folder the system cannot open reports it in a toast.
func TestFolderMenuOpenFailureToasts(t *testing.T) {
	dir := t.TempDir()
	treeDir(t, dir, "docs")
	_, tt := previewTestApp(t, dir)

	var calls []string
	stubOpenWithSystem(t, &calls, errors.New("no file manager"))
	if err := tt.RightClick("docs"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.OpenInFileManager()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(locales.OpenWithSystemFailed()) {
		t.Fatalf("no toast says %q; texts %q", locales.OpenWithSystemFailed(), tt.Texts())
	}
}
