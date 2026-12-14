package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/internal/vim"
	"github.com/helloxz/zpad/locales"
)

func TestIsMarkdownPath(t *testing.T) {
	for _, c := range []struct {
		path string
		want bool
	}{
		{"/tmp/README.md", true},
		{"/tmp/notes.MARKDOWN", true},
		{"/tmp/notes.mkd", true},
		{"/tmp/notes.mdx", false},
		{"/tmp/notes.txt", false},
		{"/tmp/notes.md.bak", false},
		{"", false},
	} {
		if got := isMarkdownPath(c.path); got != c.want {
			t.Errorf("isMarkdownPath(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestCanPreviewTab(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	if a.canPreviewTab(nil) {
		t.Fatal("no tab can be previewed")
	}

	a.addDocument(docAt("/tmp/notes.txt", "x"))
	if a.canPreviewTab(a.activeTab()) {
		t.Fatal("a text file is not Markdown")
	}

	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tab := a.activeTab()
	if !a.canPreviewTab(tab) {
		t.Fatal("a Markdown file should be previewable")
	}

	big := docAt("/tmp/big.md", strings.Repeat("x\n", markdownPreviewMaxLines+1))
	a.addDocument(big)
	bigTab := a.activeTab()
	if a.canPreviewTab(bigTab) {
		t.Fatal("a Markdown file over the line limit should not start a preview")
	}
	bigTab.preview = true
	if !a.canPreviewTab(bigTab) {
		t.Fatal("a preview showing should always return to the source")
	}
}

func TestClearPreviewWhenPathStopsBeingMarkdown(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := docAt("/tmp/README.md", "# Hi")
	a.addDocument(doc)
	tab := a.activeTab()
	a.ToggleMarkdownPreview()
	if !tab.preview {
		t.Fatal("the tab is not previewing")
	}

	doc.Path = "/tmp/README.txt"
	a.clearPreviewIfNotMarkdown(doc)
	if tab.preview {
		t.Fatal("a tab kept previewing after its file stopped being Markdown")
	}

	doc.Path = "/tmp/README.md"
	tab.preview = true
	a.clearPreviewIfNotMarkdown(doc)
	if !tab.preview {
		t.Fatal("a Markdown tab lost its preview")
	}
}

func TestToggleMarkdownPreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tab := a.activeTab()

	a.ToggleMarkdownPreview()
	if !tab.preview {
		t.Fatal("the Markdown tab is not previewing")
	}
	a.ToggleMarkdownPreview()
	if tab.preview {
		t.Fatal("the Markdown tab did not return to the source")
	}

	a.addDocument(docAt("/tmp/notes.txt", "x"))
	text := a.activeTab()
	a.ToggleMarkdownPreview()
	if text.preview {
		t.Fatal("a text tab started a Markdown preview")
	}
}

// TestUntitledMarkdownCanPreview lets a new document's language choice stand
// in for the name it does not have yet: choosing Markdown in the status bar
// gives it the preview.
func TestUntitledMarkdownCanPreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := a.newUntitledDocument()
	doc.Buffer.Set("# Hi")
	a.addDocument(doc)
	tab := a.activeTab()

	if a.canPreviewTab(tab) {
		t.Fatal("an untitled plain document is previewable")
	}
	a.SelectLanguage(editor.LanguageNamed("markdown"))
	if !a.canPreviewTab(tab) {
		t.Fatal("an untitled Markdown document is not previewable")
	}

	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	if _, ok := tt.Access(locales.PreviewMarkdown()); !ok {
		t.Fatalf("the status bar shows no preview button for an untitled Markdown document; texts %q", tt.Texts())
	}

	a.ToggleMarkdownPreview()
	if !tab.preview {
		t.Fatal("the untitled Markdown document did not start a preview")
	}
	tt.Frame()
	if _, ok := tt.Access(locales.BackToSource()); !ok {
		t.Fatalf("the status bar has no way back to the source; texts %q", tt.Texts())
	}

	a.ToggleMarkdownPreview()
	if tab.preview {
		t.Fatal("the untitled Markdown document did not return to the source")
	}
}

// TestUntitledMarkdownPreviewStopsWithTheLanguage returns the document to the
// source when its language changes away from Markdown, and offers the preview
// again when it changes back.
func TestUntitledMarkdownPreviewStopsWithTheLanguage(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := a.newUntitledDocument()
	doc.Buffer.Set("# Hi")
	a.addDocument(doc)
	tab := a.activeTab()
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	a.SelectLanguage(editor.LanguageNamed("markdown"))
	a.ToggleMarkdownPreview()
	tt.Frame()
	if !tab.preview {
		t.Fatal("the preview did not start")
	}
	if doc.md == nil {
		t.Fatal("the preview has no options")
	}

	a.SelectLanguage(editor.LanguageNamed("json"))
	tt.Frame()
	if tab.preview {
		t.Fatal("the document kept its preview after leaving Markdown")
	}
	if doc.md != nil {
		t.Fatal("the preview options stayed after leaving Markdown")
	}

	a.SelectLanguage(editor.LanguageNamed("markdown"))
	if !a.canPreviewTab(tab) {
		t.Fatal("the document is not previewable after choosing Markdown again")
	}
}

// TestUntitledMarkdownTabMenuPreviews offers the preview in the tab's menu,
// where a file with a path has it, and keeps the file actions away.
func TestUntitledMarkdownTabMenuPreviews(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := a.newUntitledDocument()
	doc.Buffer.Set("# Hi")
	a.addDocument(doc)
	a.SelectLanguage(editor.LanguageNamed("markdown"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	if err := tt.RightClick(doc.Name()); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	if !menuHas(menu, locales.PreviewMarkdown()) {
		t.Fatalf("tab menu %q does not show %q", menu, locales.PreviewMarkdown())
	}
	if menuHas(menu, locales.RevealInFileManager()) {
		t.Fatalf("an untitled document's menu shows the reveal action: %q", menu)
	}
	if err := tt.ChooseMenuItem(locales.PreviewMarkdown()); err != nil {
		t.Fatal(err)
	}
	if !a.activeTab().preview {
		t.Fatal("the tab menu did not start the preview")
	}
}

func TestStatusBarPreviewButtonFollowsTheActiveTab(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	tt := ui.NewTester(a.View, 800, 700)
	tt.Frame()

	if info, ok := tt.Access(locales.PreviewMarkdown()); ok {
		t.Fatalf("the status bar shows the preview button with no tab open: %+v", info)
	}

	a.addDocument(docAt("/tmp/notes.txt", "x"))
	tt.Frame()
	if info, ok := tt.Access(locales.PreviewMarkdown()); ok {
		t.Fatalf("the status bar shows the preview button for a text file: %+v", info)
	}

	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt.Frame()
	info, ok := tt.Access(locales.PreviewMarkdown())
	if !ok || info.Disabled {
		t.Fatalf("the status bar has no preview button for Markdown: %+v, found %v", info, ok)
	}
	if err := tt.Click(locales.PreviewMarkdown()); err != nil {
		t.Fatal(err)
	}
	tab := a.activeTab()
	if !tab.preview {
		t.Fatal("the preview button did not start the preview")
	}

	tt.Frame()
	info, ok = tt.Access(locales.BackToSource())
	if !ok || info.Disabled {
		t.Fatalf("the status bar has no back-to-source button: %+v, found %v", info, ok)
	}
	if err := tt.Click(locales.BackToSource()); err != nil {
		t.Fatal(err)
	}
	if tab.preview {
		t.Fatal("the button did not return to the source")
	}

	a.addDocument(docAt("/tmp/index.html", "<h1>x</h1>"))
	tt.Frame()
	if info, ok := tt.Access(locales.PreviewMarkdown()); ok {
		t.Fatalf("the status bar shows the preview button for HTML: %+v", info)
	}
}

func TestMarkdownPreviewShortcut(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	tab := a.activeTab()

	tt.Key(ui.Cmd|ui.Shift, ui.KeyV)
	tt.Frame()
	if !tab.preview {
		t.Fatal("the shortcut did not start the preview")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyV)
	tt.Frame()
	if tab.preview {
		t.Fatal("the shortcut did not return to the source")
	}

	a.addDocument(docAt("/tmp/notes.txt", "x"))
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyV)
	tt.Frame()
	if a.activeTab().preview {
		t.Fatal("the shortcut previewed a text file")
	}
}

func TestTabContextMenuTogglesMarkdownPreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	if err := tt.RightClick("README.md"); err != nil {
		t.Fatal(err)
	}
	if !menuHas(tt.Menu(), locales.PreviewMarkdown()) {
		t.Fatalf("tab menu %q does not show %q", tt.Menu(), locales.PreviewMarkdown())
	}
	if err := tt.ChooseMenuItem(locales.PreviewMarkdown()); err != nil {
		t.Fatal(err)
	}
	tab := a.activeTab()
	if !tab.preview {
		t.Fatal("the menu did not start the preview")
	}

	tt.Frame()
	if err := tt.RightClick("README.md"); err != nil {
		t.Fatal(err)
	}
	if !menuHas(tt.Menu(), locales.BackToSource()) {
		t.Fatalf("tab menu %q does not show %q", tt.Menu(), locales.BackToSource())
	}
}

func TestMarkdownPreviewRendersText(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Title\n\nHello **world**\n"))
	tt := ui.NewTester(a.View, 1100, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()

	for _, want := range []string{"Title", "Hello", "world", locales.PreviewMode()} {
		if !tt.HasText(want) {
			t.Fatalf("preview does not show %q; texts %q", want, tt.Texts())
		}
	}
}

// A split shows the source on one side and the preview on the other, both
// reading the same document as it changes.
func TestMarkdownPreviewInSplitSharesTheDocument(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# One"))
	a.toggleSplit()
	a.ToggleMarkdownPreview()

	right := a.right.activeTab()
	left := a.left.activeTab()
	if right == nil || left == nil || !right.preview || left.preview {
		t.Fatalf("split tabs: left preview %v, right preview %v", left != nil && left.preview, right != nil && right.preview)
	}
	if right.doc != left.doc {
		t.Fatal("the split does not share the document")
	}

	right.doc.Buffer.Set("# Two")
	if got := right.doc.PreviewText(); got != "# Two" {
		t.Fatalf("preview text %q, want %q", got, "# Two")
	}
}

func TestLargeMarkdownCannotPreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/big.md", strings.Repeat("x\n", markdownPreviewMaxLines+1)))
	tab := a.activeTab()
	if a.canPreviewTab(tab) {
		t.Fatal("a Markdown file over the line limit is previewable")
	}
	a.ToggleMarkdownPreview()
	if tab.preview {
		t.Fatal("the preview started for a file over the line limit")
	}
	if len(a.pendingToasts) != 1 || a.pendingToasts[0].Title != locales.PreviewTooLarge() {
		t.Fatalf("toasts %+v, want the size limit", a.pendingToasts)
	}

	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	info, ok := tt.Access(locales.PreviewMarkdown())
	if !ok || !info.Disabled {
		t.Fatalf("the preview button is not disabled: %+v, found %v", info, ok)
	}

	if err := tt.RightClick("big.md"); err != nil {
		t.Fatal(err)
	}
	if !menuHas(tt.Menu(), locales.PreviewTooLarge()) {
		t.Fatalf("tab menu %q does not explain the size limit", tt.Menu())
	}
	if err := tt.ChooseMenuItem(locales.PreviewTooLarge()); err == nil {
		t.Fatal("chose the disabled preview entry")
	}
}

func TestPreviewAllowsUndo(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := docAt("/tmp/README.md", "# One")
	a.addDocument(doc)
	doc.Buffer.Set("# Two")
	a.ToggleMarkdownPreview()

	a.Undo()

	if got := doc.Buffer.String(); got != "# One" {
		t.Fatalf("undo did not work in side-by-side preview: %q", got)
	}
}

func TestMarkdownPreviewScrollsWithKeyboard(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", strings.Repeat("## Section\n\nSome text.\n\n", 400)))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()

	tab := a.activeTab()
	if tab.previewScroll.Y != 0 {
		t.Fatalf("preview starts at %v, want the top", tab.previewScroll.Y)
	}
	tt.Key(0, ui.KeyPageDown)
	tt.Frame()
	if tab.previewScroll.Y == 0 {
		t.Fatal("Page Down did not scroll the preview")
	}
}

func TestMarkdownPreviewLoadsEncodedImagePaths(t *testing.T) {
	dir := t.TempDir()
	image := filepath.Join(dir, "my image.svg")
	if err := os.WriteFile(image, []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"></svg>`), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := docAt(filepath.Join(dir, "README.md"), "![x](my%20image.svg)")
	a := New(settings.Default(), dir)
	a.addDocument(doc)

	opts := a.markdownOptions(doc, ui.LightTheme())
	if opts.LoadImage == nil {
		t.Fatal("the preview has no image loader")
	}
	src, err := opts.LoadImage("my%20image.svg")
	if err != nil {
		t.Fatalf("load image: %v", err)
	}
	if src == nil {
		t.Fatal("the encoded image path loaded nothing")
	}
}

func TestMarkdownPreviewTableWidthFollowsFontSize(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := docAt("/tmp/README.md", "| Date | Text |\n| --- | --- |\n| 2026-11-23 | Hello |")
	a.addDocument(doc)

	for _, size := range []float32{13, 20} {
		a.Settings.FontSize = size
		opts := a.markdownOptions(doc, ui.LightTheme())
		font := size + 2
		if got := opts.Theme.FontSize; got != font {
			t.Fatalf("preview font %v, want %v", got, font)
		}
		if got, want := opts.Theme.TableMaxColumn, markdownTableMaxPixels/font; got != want {
			t.Fatalf("TableMaxColumn at font %v = %v, want %v", font, got, want)
		}
	}
}

func TestLongPreviewKeepsTheStatusBarOnScreen(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", strings.Repeat("## Section\n\nSome text.\n\n", 120)))
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()

	rect, ok := tt.Find(locales.PreviewMode())
	if !ok {
		t.Fatalf("the status bar does not show the preview mode; texts %q", tt.Texts())
	}
	if rect.Y < 0 || rect.Y+rect.H > 600 {
		t.Fatalf("the status bar is outside the 800x600 window: %+v", rect)
	}
	if tab := a.activeTab(); tab.previewScroll.MaxY <= 0 {
		t.Fatal("the preview does not scroll")
	}

	info, ok := tt.Access(locales.BackToSource())
	if !ok {
		t.Fatal("the status bar has no back-to-source button")
	}
	if info.Bounds.Y < 0 || info.Bounds.Y+info.Bounds.H > 600 {
		t.Fatalf("the back-to-source button is outside the window: %+v", info.Bounds)
	}
}

func TestPreviewTabEyeTogglesPreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	tab := a.activeTab()
	if info, ok := tt.Access(locales.PreviewMarkdown() + ": README.md"); ok {
		t.Fatalf("a source tab shows the preview eye: %+v", info)
	}

	a.ToggleMarkdownPreview()
	tt.Frame()
	if !tab.preview {
		t.Fatal("the preview did not start")
	}
	if err := tt.Click(locales.BackToSource() + ": README.md"); err != nil {
		t.Fatal(err)
	}
	if tab.preview {
		t.Fatal("the tab eye did not return to the source")
	}
	if len(a.left.tabs) != 1 || a.left.tabs[0] != tab {
		t.Fatalf("tabs %d after the eye click, want the same one", len(a.left.tabs))
	}

	tt.Frame()
	if info, ok := tt.Access(locales.PreviewMarkdown() + ": README.md"); ok {
		t.Fatalf("the source tab kept its preview eye: %+v", info)
	}
}

func TestMarkdownPreviewLinkHandling(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := docAt("/tmp/README.md", "# One")
	a.addDocument(doc)
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	if doc.md == nil {
		t.Fatal("the preview has no options")
	}

	var opened []string
	old := openExternal
	openExternal = func(raw string) error {
		opened = append(opened, raw)
		return nil
	}
	t.Cleanup(func() { openExternal = old })

	a.openMarkdownLink(doc, "https://example.com")
	a.openMarkdownLink(doc, "javascript:alert(1)")
	a.openMarkdownLink(doc, "#one")

	if len(opened) != 1 || opened[0] != "https://example.com" {
		t.Fatalf("opened %q, want only https://example.com", opened)
	}
	if doc.md.Anchor != "one" || doc.md.AnchorVersion == 0 {
		t.Fatalf("anchor %q version %d, want one", doc.md.Anchor, doc.md.AnchorVersion)
	}
}

// TestMarkdownPreviewEscapeKeepsSideBySidePreview checks that Escape stays
// with the live editor and does not dismiss side-by-side preview.
func TestMarkdownPreviewEscapeKeepsSideBySidePreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	if !a.activeTab().preview {
		t.Fatal("the preview is not showing")
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.activeTab().preview {
		t.Fatal("Escape closed the side-by-side preview")
	}

	// Escape still works for Vim in the left editor without closing preview.
	a.Settings.VimMode = true
	tt.Frame()
	tab := a.activeTab()
	if tab.vim == nil {
		t.Fatal("Vim session was not initialized while previewing")
	}
	tt.Type("i")
	tt.Frame()
	if tab.vim.Mode() != vim.Insert {
		t.Fatalf("Vim mode %v after typing i, want Insert", tab.vim.Mode())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tab.vim.Mode() != vim.Normal {
		t.Fatalf("Vim mode %v after Escape, want Normal", tab.vim.Mode())
	}
	if !tab.preview {
		t.Fatal("Vim Escape closed the side-by-side preview")
	}
}

// TestMarkdownPreviewEscapeClosesSearchWithoutClosingPreview checks that
// Escape closes overlays over a side-by-side preview and leaves the preview
// open afterward.
func TestMarkdownPreviewEscapeClosesSearchWithoutClosingPreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	a.openSearchPanel()
	tt.Frame()

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.searchOpen {
		t.Fatal("Escape kept the search panel")
	}
	if !a.activeTab().preview {
		t.Fatal("Escape closed the preview behind the search panel")
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.activeTab().preview {
		t.Fatal("the second Escape closed the side-by-side preview")
	}
}

// TestEditorContextMenuPreviewsMarkdown checks the editor's own context
// menu, the one a right click in the text opens: a Markdown file offers the
// preview there too.
func TestEditorContextMenuPreviewsMarkdown(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	tt.RightClickAt(450, 300)
	tt.Frame()
	menu := tt.Menu()
	if !menuHas(menu, locales.PreviewMarkdown()) {
		t.Fatalf("editor menu %q does not show %q", menu, locales.PreviewMarkdown())
	}
	if err := tt.ChooseMenuItem(locales.PreviewMarkdown()); err != nil {
		t.Fatalf("choose the preview: %v", err)
	}
	tt.Frame()
	if tab := a.activeTab(); tab == nil || !tab.preview {
		t.Fatal("the editor menu did not start the preview")
	}

	// While previewing, the editor remains on the left and its context menu
	// offers closing the preview.
	tt.RightClickAt(200, 300)
	tt.Frame()
	menu = tt.Menu()
	if !menuHas(menu, locales.BackToSource()) {
		t.Fatalf("editor menu %q while previewing does not show %q", menu, locales.BackToSource())
	}
	if err := tt.ChooseMenuItem(locales.BackToSource()); err != nil {
		t.Fatalf("choose close preview: %v", err)
	}
	tt.Frame()
	if a.activeTab().preview {
		t.Fatal("the editor menu did not close the preview")
	}
}

// TestMarkdownSideBySideLiveEditAndDebounce verifies that editing on the left
// updates the right preview immediately for short files and debounces larger
// files.
func TestMarkdownSideBySideLiveEditAndDebounce(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := docAt("/tmp/README.md", "# Alpha\n")
	a.addDocument(doc)
	tt := ui.NewTester(a.View, 1000, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()

	if !tt.HasText("Alpha") {
		t.Fatalf("initial preview missing Alpha; texts %q", tt.Texts())
	}
	doc.Buffer.Set("# BetaLive\n")
	tt.Frame()
	if !tt.HasText("BetaLive") {
		t.Fatalf("short document edit did not refresh preview immediately; texts %q", tt.Texts())
	}

	// Larger document (> previewDebounceThreshold) debounces edits.
	big := "# BigStart\n\n" + strings.Repeat("Paragraph line content for debounce test.\n\n", 500)
	doc.Buffer.Set(big)
	// Force initial snapshot of the large doc by toggling preview cleanly.
	a.ToggleMarkdownPreview()
	a.ToggleMarkdownPreview()
	tt.Frame()
	if !tt.HasText("BigStart") {
		t.Fatalf("large document initial preview missing BigStart")
	}

	doc.Buffer.Set(strings.Replace(big, "# BigStart", "# BigDebounced", 1))
	tt.Frame()
	if tt.HasText("BigDebounced") {
		t.Fatal("large document refreshed before debounce delay elapsed")
	}
	tt.Advance(previewDebounceDelay + 20*time.Millisecond)
	tt.Frame()
	if !tt.HasText("BigDebounced") {
		t.Fatalf("large document did not refresh after debounce delay")
	}
}

// TestMarkdownSideBySideOneWayScrollSync verifies that scrolling the left
// editor drives the right preview using collected block anchors, while
// scrolling the right preview alone does not move the left editor.
func TestMarkdownSideBySideOneWayScrollSync(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	var b strings.Builder
	for i := 1; i <= 80; i++ {
		b.WriteString("## Heading ")
		b.WriteString(strings.Repeat("word ", 4))
		b.WriteString("\n\nBody paragraph text for scrolling.\n\n")
	}
	doc := docAt("/tmp/README.md", b.String())
	a.addDocument(doc)
	tt := ui.NewTester(a.View, 1000, 600)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	tt.Frame() // Populate LayoutBounds -> previewAnchors.

	tab := a.activeTab()
	if len(tab.previewAnchors) == 0 {
		t.Fatal("expected top-level block anchors to be collected for scroll sync")
	}
	if tab.previewScroll.MaxY <= 0 {
		t.Fatal("expected scrollable preview")
	}
	if tab.previewScroll.Y != 0 {
		t.Fatalf("preview started at %v, want 0", tab.previewScroll.Y)
	}

	// Scroll editor down -> preview follows.
	midLine := doc.Buffer.LineCount() / 2
	targetEditorY := tab.state.LineTop(midLine)
	tab.state.SetScrollY(targetEditorY)
	tt.Frame()
	if tab.previewScroll.Y <= 0 {
		t.Fatalf("preview did not follow editor scroll: editorY=%v previewY=%v", tab.state.ScrollY(), tab.previewScroll.Y)
	}
	syncedPreviewY := tab.previewScroll.Y

	// Scroll editor further down -> preview advances monotonically.
	tab.state.SetScrollY(tab.state.LineTop(doc.Buffer.LineCount() * 3 / 4))
	tt.Frame()
	if tab.previewScroll.Y <= syncedPreviewY {
		t.Fatalf("preview did not advance on further editor scroll: was %v, now %v", syncedPreviewY, tab.previewScroll.Y)
	}
	editorBeforePreviewScroll := tab.state.ScrollY()

	// Scroll preview independently -> editor stays put and preview does not snap back.
	tab.previewScroll.Y = 0
	tt.Frame()
	if tab.state.ScrollY() != editorBeforePreviewScroll {
		t.Fatalf("scrolling preview moved editor from %v to %v", editorBeforePreviewScroll, tab.state.ScrollY())
	}
	if tab.previewScroll.Y != 0 {
		t.Fatalf("preview snapped back to %v without editor scrolling", tab.previewScroll.Y)
	}

	// Scrolling editor back to top returns preview to top.
	tab.state.SetScrollY(0)
	tt.Frame()
	if tab.previewScroll.Y != 0 {
		t.Fatalf("preview did not return to top: %v", tab.previewScroll.Y)
	}
}

// TestMarkdownSideBySideInitialSyncFromScrolledEditor verifies that enabling
// preview on an already-scrolled editor aligns the preview immediately.
func TestMarkdownSideBySideInitialSyncFromScrolledEditor(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := docAt("/tmp/README.md", strings.Repeat("## Section\n\nSome text.\n\n", 120))
	a.addDocument(doc)
	tt := ui.NewTester(a.View, 1000, 600)
	tt.Frame()

	tab := a.activeTab()
	tab.state.SetScrollY(tab.state.LineTop(doc.Buffer.LineCount() / 2))
	tt.Frame()

	a.ToggleMarkdownPreview()
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if tab.previewScroll.Y <= 0 {
		t.Fatalf("preview stayed at %v when opened on a scrolled editor (editorY=%v)", tab.previewScroll.Y, tab.state.ScrollY())
	}
}

// TestMarkdownSideBySideSplitsFiftyFiftyWithLongLines verifies that long
// Markdown lines in the preview do not inflate the right pane's flex basis and
// squeeze the left editor away from a 50/50 split.
func TestMarkdownSideBySideSplitsFiftyFiftyWithLongLines(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.Settings.SidebarOpen = false
	src := "# Changelog\n\n" + strings.Repeat("- 新增：这是一段很长的中文变更说明用来验证右侧预览的长行不会挤压左侧编辑区的百分之五十宽度占比。\n", 20)
	a.addDocument(docAt("/tmp/CHANGELOG.md", src))
	tt := ui.NewTester(a.View, 1200, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()

	tab := a.activeTab()
	if tab.previewSplitPct != 50 {
		t.Fatalf("previewSplitPct = %v, want 50", tab.previewSplitPct)
	}
	var splitX float32
	found := false
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleSplitter {
			splitX = info.Bounds.X
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected a splitter between editor and preview")
	}
	wantX := float32(600)
	if diff := splitX - wantX; diff < -3 || diff > 3 {
		t.Fatalf("markdown preview splitter at X=%v in 1200-wide window, want ~%v (50/50)", splitX, wantX)
	}
}

// TestMarkdownSideBySideExpandsOverMainSplitAndRestores verifies that when the
// main window split is open, enabling Markdown preview expands across the full
// content width (temporarily hiding the other split pane) and restores the main
// split when preview closes or another tab is selected.
func TestMarkdownSideBySideExpandsOverMainSplitAndRestores(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.Settings.SidebarOpen = false
	a.addDocument(docAt("/tmp/left-only.txt", "left content"))
	a.openSplit(false)
	// Replace the duplicated tab in the right pane with README.md + notes.txt
	// so left-only.txt exists exclusively in the left pane.
	a.addDocument(docAt("/tmp/README.md", "# FullWidth\n\nLong preview text.\n"))
	a.CloseTab(1, 0)
	a.addDocument(docAt("/tmp/right-other.txt", "other right tab"))
	a.activateTab(1, 0) // README.md active in right pane
	tt := ui.NewTester(a.View, 1200, 700)
	tt.Frame()

	if !tt.HasText("left-only.txt") || !tt.HasText("README.md") {
		t.Fatalf("expected both split panes visible before preview; texts %q", tt.Texts())
	}

	a.ToggleMarkdownPreview()
	tt.Frame()
	tab := a.activeTab()
	if !tab.preview || tab.previewSplitPct != 50 {
		t.Fatalf("preview=%v pct=%v, want true and 50", tab.preview, tab.previewSplitPct)
	}
	if !a.split {
		t.Fatal("enabling preview should preserve main split state")
	}
	if tt.HasText("left-only.txt") {
		t.Fatalf("other main split pane should be temporarily hidden while preview expands; texts %q", tt.Texts())
	}
	if !tt.HasText("FullWidth") {
		t.Fatalf("preview did not render; texts %q", tt.Texts())
	}
	splitters := 0
	var splitX float32
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleSplitter {
			splitters++
			splitX = info.Bounds.X
		}
	}
	if splitters != 1 {
		t.Fatalf("splitters = %d while preview expanded, want 1 (preview's own)", splitters)
	}
	if diff := splitX - 600; diff < -3 || diff > 3 {
		t.Fatalf("expanded preview splitter at X=%v in 1200-wide window, want ~600", splitX)
	}

	// Switching to a non-preview tab in the active pane restores the main split.
	a.activateTab(1, 1)
	tt.Frame()
	if !tt.HasText("left-only.txt") {
		t.Fatalf("switching to a non-preview tab did not restore main split; texts %q", tt.Texts())
	}

	// Switching back to the preview tab expands it again; closing preview restores main split.
	a.activateTab(1, 0)
	tt.Frame()
	if tt.HasText("left-only.txt") {
		t.Fatalf("returning to preview tab did not re-expand over main split; texts %q", tt.Texts())
	}
	a.ToggleMarkdownPreview()
	tt.Frame()
	if !a.split {
		t.Fatal("main split state was lost after closing preview")
	}
	if !tt.HasText("left-only.txt") || !tt.HasText("README.md") {
		t.Fatalf("main split did not restore after closing preview; texts %q", tt.Texts())
	}
}

// TestEditorContextMenuPreviewsUntitledMarkdown checks that the editor's own
// menu offers the preview for an untitled document whose language is
// Markdown.
func TestEditorContextMenuPreviewsUntitledMarkdown(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	doc := a.newUntitledDocument()
	doc.Buffer.Set("# Hi")
	a.addDocument(doc)
	a.SelectLanguage(editor.LanguageNamed("markdown"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	tt.RightClickAt(450, 300)
	tt.Frame()
	if menu := tt.Menu(); !menuHas(menu, locales.PreviewMarkdown()) {
		t.Fatalf("editor menu %q does not show %q", menu, locales.PreviewMarkdown())
	}
}

// TestEditorContextMenuLeavesTextFilesAlone checks that the item is for
// Markdown only.
func TestEditorContextMenuLeavesTextFilesAlone(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/notes.txt", "x"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	tt.RightClickAt(450, 300)
	tt.Frame()
	if menu := tt.Menu(); menuHas(menu, locales.PreviewMarkdown()) {
		t.Fatalf("a text file's editor menu shows the preview: %q", menu)
	}
}

// TestEditorContextMenuSaysWhenThePreviewIsTooLarge checks that a Markdown
// file over the limit says why it cannot preview, as the tab's menu does.
func TestEditorContextMenuSaysWhenThePreviewIsTooLarge(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/big.md", strings.Repeat("x\n", markdownPreviewMaxLines+1)))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	tt.RightClickAt(450, 300)
	tt.Frame()
	menu := tt.Menu()
	if !menuHas(menu, locales.PreviewTooLarge()) {
		t.Fatalf("editor menu %q does not say %q", menu, locales.PreviewTooLarge())
	}
	if menuHas(menu, locales.PreviewMarkdown()) {
		t.Fatalf("editor menu %q offers a preview it cannot show", menu)
	}
}

// TestEditorContextMenuHasOneSeparator checks that the editor's menu shows
// the app's items after a single line: MyGo draws one before the app's, so
// the app adds none of its own.
func TestEditorContextMenuHasOneSeparator(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	tt.RightClickAt(450, 300)
	tt.Frame()
	menu := tt.Menu()
	for i := 1; i < len(menu); i++ {
		if menu[i] == "-" && menu[i-1] == "-" {
			t.Fatalf("editor menu %q has two separators in a row", menu)
		}
	}
}
