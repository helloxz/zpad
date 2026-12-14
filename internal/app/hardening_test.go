package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

func TestLargeFileOpensReadOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "many-lines.txt")
	data := bytes.Repeat([]byte("a\n"), maxLines+1)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadDocument(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.ReadOnly {
		t.Fatal("a file over 1,000,000 lines is not read-only")
	}
	a := New(settings.Default(), dir)
	a.addDocument(doc)
	if !a.activeTab().state.ReadOnly {
		t.Fatal("the tab is not read-only")
	}
	tt := ui.NewTester(a.View, 900, 700)
	if !tt.HasText(locales.ReadOnly()) {
		t.Fatalf("status bar does not show read-only; texts %q", tt.Texts())
	}
}

// TestLargeFileWithoutHighlight opens a code file too long to highlight:
// the buffer keeps its text as plain text, while the status bar still names
// the language and says it is not highlighted.
func TestLargeFileWithoutHighlight(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "many.go")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x\n"), maxLines+1), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadDocument(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Language == nil || doc.Language.Name != "Go" {
		t.Fatalf("document language %v, want Go", doc.Language)
	}
	if doc.Buffer.Language() != nil {
		t.Fatal("a file over 1,000,000 lines is highlighted")
	}
	a := New(settings.Default(), dir)
	a.addDocument(doc)
	tt := ui.NewTester(a.View, 900, 700)
	if want := locales.LanguageNoHighlight("Go"); !tt.HasText(want) {
		t.Fatalf("status bar does not show %q; texts %q", want, tt.Texts())
	}
}

// TestHalfMillionLinesStaysEditableAndWraps verifies a file past the old
// 500k-line limit (such as a 526k-line poetry text) opens editable with soft
// wrap enabled when its size and line count are within the 20 MB / 1M limits.
func TestHalfMillionLinesStaysEditableAndWraps(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "poems.txt")
	if err := os.WriteFile(path, bytes.Repeat([]byte("a\n"), 600_000), 0o644); err != nil {
		t.Fatal(err)
	}
	prompted := false
	confirmMessageDialog = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
		prompted = true
		return mygo.MessageResult{Button: 0}, nil
	}
	t.Cleanup(func() { confirmMessageDialog = mygo.Dialog.Message })

	s := settings.Default()
	s.SoftWrap = true
	a := New(s, dir)
	a.loadPaths([]string{path}, -1, false)
	if prompted {
		t.Fatal("600,000-line file under 20 MB unexpectedly prompted for read-only")
	}
	tab := a.activeTab()
	if tab == nil {
		t.Fatal("expected file to open")
	}
	if tab.doc.ReadOnly || tab.state.ReadOnly {
		t.Fatal("600,000-line file under 20 MB opened read-only")
	}
	if tab.doc.noSoftWrap() {
		t.Fatal("600,000-line file under 20 MB disabled soft wrap")
	}
	a.configureEditor(tab, a.themeDefinition().UI)
	if !tab.state.SoftWrap {
		t.Fatal("editor state disabled SoftWrap on 600,000-line editable file")
	}
}

// TestLargeFilePromptDistinguishesSizeAndLines verifies the read-only prompt
// names the line limit when a file is small in bytes but over maxLines, and
// names the MB limit when the file exceeds the size threshold.
func TestLargeFilePromptDistinguishesSizeAndLines(t *testing.T) {
	dir := t.TempDir()

	manyPath := filepath.Join(dir, "many-lines.txt")
	if err := os.WriteFile(manyPath, bytes.Repeat([]byte("a\n"), maxLines+1), 0o644); err != nil {
		t.Fatal(err)
	}
	bigPath := filepath.Join(dir, "big.txt")
	if err := os.WriteFile(bigPath, bytes.Repeat([]byte("a"), 10<<20+1), 0o644); err != nil {
		t.Fatal(err)
	}

	var prompts []mygo.MessageOptions
	answer := 0
	confirmMessageDialog = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
		prompts = append(prompts, opts)
		return mygo.MessageResult{Button: answer}, nil
	}
	t.Cleanup(func() { confirmMessageDialog = mygo.Dialog.Message })

	s := settings.Default()
	s.LargeFileMB = 10
	a := New(s, dir)

	// 1. Over 1,000,000 lines but ~2 MB (< 10 MB): prompt must cite line count.
	a.loadPaths([]string{manyPath}, -1, false)
	if len(prompts) != 1 {
		t.Fatalf("line-limit prompt count = %d, want 1", len(prompts))
	}
	wantLinesDetail := "many-lines.txt · " + locales.FileTooManyLines()
	if prompts[0].Detail != wantLinesDetail {
		t.Fatalf("line-limit detail = %q, want %q", prompts[0].Detail, wantLinesDetail)
	}
	if a.activeTab() == nil || !a.activeTab().doc.ReadOnly {
		t.Fatal("line-limit file did not open read-only after confirmation")
	}

	// 2. Over 10 MB with 1 line: prompt must cite the MB threshold.
	a.loadPaths([]string{bigPath}, -1, false)
	if len(prompts) != 2 {
		t.Fatalf("size-limit prompt count = %d, want 2", len(prompts))
	}
	wantSizeDetail := "big.txt · " + locales.FileTooLarge(10)
	if prompts[1].Detail != wantSizeDetail {
		t.Fatalf("size-limit detail = %q, want %q", prompts[1].Detail, wantSizeDetail)
	}

	// 3. Cancelling the line-limit prompt does not open the file.
	answer = 1
	a2 := New(s, dir)
	a2.loadPaths([]string{manyPath}, -1, false)
	if a2.activeTab() != nil {
		t.Fatal("cancelling line-limit prompt still opened the file")
	}
}

// TestSmallFileKeepsHighlight keeps the regression the other way: a file
// below the limit still gets its language.
func TestSmallFileKeepsHighlight(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadDocument(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Buffer.Language() == nil {
		t.Fatal("a short Go file is not highlighted")
	}
	if got := languageLabel(doc); got != "Go" {
		t.Fatalf("status bar language %q, want Go", got)
	}
}

// TestNoteFrameAllocatesNothing guards the per-frame cost of the frame log:
// the hot path must not allocate, and must not write unless a frame ran
// slow.
func TestNoteFrameAllocatesNothing(t *testing.T) {
	allocs := testing.AllocsPerRun(1000, func() { NoteFrame(time.Millisecond) })
	if allocs > 0 {
		t.Fatalf("NoteFrame allocates %v per frame, want 0", allocs)
	}
}

func TestLargeFileBySizeReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.txt")
	data := bytes.Repeat([]byte("a"), 1<<20+1)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadDocument(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.ReadOnly {
		t.Fatal("a file over the size limit is not read-only")
	}
}

func TestSaveToReadOnlyDirectoryFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadDocument(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	doc.Buffer.Set("two")
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	if _, err := writeDocument(doc, path); err == nil {
		t.Fatal("saving into a read-only directory succeeded")
	}
	if doc.Buffer.String() != "two" {
		t.Fatal("the buffer changed after a failed save")
	}
}

func TestReloadExternal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := loadDocument(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := New(settings.Default(), t.TempDir())
	a.reloadExternal(doc)
	if doc.Buffer.String() != "two" {
		t.Fatalf("buffer %q after reload", doc.Buffer.String())
	}
	if doc.Buffer.Modified() {
		t.Fatal("reloaded document is dirty")
	}
	if doc.Size != 3 {
		t.Fatalf("size %d after reload", doc.Size)
	}
}

func TestHandleOpenFileBeforeWindow(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.HandleOpenFile("/tmp/a.txt")
	a.HandleOpenFile("/tmp/b.txt")
	if len(a.pendingOpen) != 2 {
		t.Fatalf("pending files %v", a.pendingOpen)
	}
}
