package app

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

func TestPreviewOutlineHeadings(t *testing.T) {
	src := "# One\n\n" +
		"## Two *bold*\n\n" +
		"```md\n## Not a heading\n```\n\n" +
		"Setext\n======\n\n" +
		"> ### Quoted\n\n" +
		"####### Seven\n"
	d := docAt("/tmp/README.md", src)
	headings, ok := d.tocHeadings()
	if !ok {
		t.Fatal("the outline is too large for a short document")
	}
	want := []struct {
		level int
		text  string
	}{
		{1, "One"},
		{2, "Two bold"},
		{1, "Setext"},
		{3, "Quoted"},
	}
	if len(headings) != len(want) {
		t.Fatalf("headings %+v, want %d", headings, len(want))
	}
	p := parser.Parse(src)
	for i, h := range headings {
		if h.level != want[i].level || h.text != want[i].text {
			t.Errorf("heading %d = level %d %q, want level %d %q",
				i, h.level, h.text, want[i].level, want[i].text)
		}
		if !strings.HasPrefix(h.anchor, outlineAnchorPrefix) {
			t.Errorf("heading %d anchor %q lacks the outline prefix", i, h.anchor)
		}
		if tocAnchorBlock(p, h.anchor) != h.block {
			t.Errorf("heading %d anchor %q does not name block %d", i, h.anchor, h.block)
		}
		if p.Block(h.block).Kind != parser.Heading {
			t.Errorf("heading %d names block %d, which is not a heading", i, h.block)
		}
	}
}

// Duplicate headings are separate entries, each pointing at its own block:
// their GitHub slugs would be the same.
func TestPreviewOutlineDuplicateHeadings(t *testing.T) {
	d := docAt("/tmp/README.md", "## Example\n\nText.\n\n## Example\n\nMore.\n")
	headings, ok := d.tocHeadings()
	if !ok {
		t.Fatal("the outline is too large for a short document")
	}
	if len(headings) != 2 {
		t.Fatalf("headings %+v, want two", headings)
	}
	if headings[0].block == headings[1].block || headings[0].anchor == headings[1].anchor {
		t.Fatalf("duplicate headings share a place: %+v", headings)
	}
}

func TestPreviewOutlineRebuildsWithTheText(t *testing.T) {
	d := docAt("/tmp/README.md", "# One")
	first, _ := d.tocHeadings()
	if len(first) != 1 || first[0].text != "One" {
		t.Fatalf("headings %+v", first)
	}
	d.Buffer.Set("# Two\n\n## Three")
	second, _ := d.tocHeadings()
	if len(second) != 2 || second[0].text != "Two" || second[1].text != "Three" {
		t.Fatalf("headings after the edit %+v", second)
	}
}

func TestPreviewOutlineLeavesOtherAnchorsAlone(t *testing.T) {
	p := parser.Parse("# A\n\n# A\n\nPara\n")
	if got := tocAnchorBlock(p, "A"); got != -1 {
		t.Errorf("a heading slug went through the outline: %d", got)
	}
	if got := tocAnchorBlock(p, outlineAnchorPrefix+"0"); got != -1 {
		t.Errorf("the root block was an outline anchor: %d", got)
	}
	if got := tocAnchorBlock(p, outlineAnchorPrefix+"3"); got != -1 {
		t.Errorf("a paragraph was an outline anchor: %d", got)
	}
	if got := tocAnchorBlock(p, outlineAnchorPrefix+"x"); got != -1 {
		t.Errorf("a malformed outline anchor resolved to %d", got)
	}
}

func TestPreviewOutlineIsTooLarge(t *testing.T) {
	d := docAt("/tmp/README.md", strings.Repeat("x", outlineMaxBytes+1))
	if _, ok := d.tocHeadings(); ok {
		t.Fatal("a document over the outline size built headings")
	}
	if _, ok := d.tocHeadings(); ok {
		t.Fatal("the cached outline forgot that the document is too large")
	}
	d.Buffer.Set("# Hi")
	if headings, ok := d.tocHeadings(); !ok || len(headings) != 1 {
		t.Fatalf("a document that shrank did not build headings: %v, %v", headings, ok)
	}
}

func TestPreviewOutlineButtonFollowsThePreview(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()

	if info, ok := tt.Access(locales.DocumentOutline()); ok {
		t.Fatalf("the status bar shows the outline outside the preview: %+v", info)
	}
	a.ToggleMarkdownPreview()
	tt.Frame()
	info, ok := tt.Access(locales.DocumentOutline())
	if !ok || info.Disabled {
		t.Fatalf("the status bar has no outline button in the preview: %+v, found %v", info, ok)
	}

	if err := tt.Click(locales.DocumentOutline()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tab := a.activeTab()
	if !tab.tocOpen {
		t.Fatal("the outline button did not open the panel")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hi"); !ok {
		t.Fatalf("the panel does not list the heading; texts %q", tt.Texts())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tab.tocOpen {
		t.Fatal("Escape kept the outline open")
	}
	if !tab.preview {
		t.Fatal("Escape left the preview instead of just the outline")
	}
}

func TestPreviewOutlineWithoutHeadings(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "Just text, no headings.\n"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()

	if err := tt.Click(locales.DocumentOutline()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(locales.NoHeadings()) {
		t.Fatalf("the empty outline does not say so; texts %q", tt.Texts())
	}
}

// hoverOutline rests the pointer on the outline button and advances the
// tester's clock past the delay, as a user does before the panel opens.
func hoverOutline(t *testing.T, tt *ui.Tester, a *App) {
	t.Helper()
	info, ok := tt.Access(locales.DocumentOutline())
	if !ok {
		t.Fatalf("the status bar has no outline button; texts %q", tt.Texts())
	}
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Frame()
	if tab := a.activeTab(); tab.tocOpen {
		t.Fatal("the outline opened before the pointer rested on it")
	}
	tt.Advance(outlineHoverDelay + 20*time.Millisecond)
	tt.Frame()
	tab := a.activeTab()
	if !tab.tocOpen {
		t.Fatal("resting on the button did not open the outline")
	}
	if tab.tocPinned {
		t.Fatal("hovering pinned the outline")
	}
}

func TestPreviewOutlineOpensOnHover(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi\n\n## Second\n"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()

	info, ok := tt.Access(locales.DocumentOutline())
	if !ok {
		t.Fatalf("the status bar has no outline button; texts %q", tt.Texts())
	}
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Frame()
	tt.Advance(outlineHoverDelay / 2)
	tt.Frame()
	if a.activeTab().tocOpen {
		t.Fatal("the outline opened before the pointer rested long enough")
	}
	tt.Advance(outlineHoverDelay/2 + 20*time.Millisecond)
	tt.Frame()
	if !a.activeTab().tocOpen {
		t.Fatal("the outline did not open after the hover delay")
	}
}

func TestPreviewOutlineStaysOverThePanelAndClosesAfterIt(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi\n\n## Second\n"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	hoverOutline(t, tt, a)
	tab := a.activeTab()

	row, ok := tt.AccessByRole(ui.RoleButton, "Hi")
	if !ok {
		t.Fatalf("the panel does not list the first heading; texts %q", tt.Texts())
	}
	tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
	tt.Frame()
	tt.Advance(outlineCloseDelay * 2)
	tt.Frame()
	if !tab.tocOpen {
		t.Fatal("the outline closed while the pointer was on its panel")
	}

	tt.Move(700, 150)
	tt.Frame()
	tt.Advance(outlineCloseDelay + 40*time.Millisecond)
	tt.Frame()
	if tab.tocOpen {
		t.Fatal("the outline stayed after the pointer left it")
	}
	if tab.tocPinned {
		t.Fatal("a hovered outline became pinned")
	}
}

func TestPreviewOutlineClickPinsAfterHover(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt("/tmp/README.md", "# Hi\n\n## Second\n"))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	hoverOutline(t, tt, a)
	tab := a.activeTab()

	if err := tt.Click(locales.DocumentOutline()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tab.tocPinned {
		t.Fatal("a click on the hovered outline did not pin it")
	}
	tt.Move(700, 150)
	tt.Frame()
	tt.Advance(outlineCloseDelay * 2)
	tt.Frame()
	if !tab.tocOpen {
		t.Fatal("the pinned outline closed when the pointer left")
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if tab.tocOpen || tab.tocPinned {
		t.Fatal("Escape kept the pinned outline")
	}
}

func TestPreviewOutlineJumpsToAHeading(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	src := "# Top\n\n" + strings.Repeat("A paragraph before the destination.\n\n", 40) +
		"## Bottom\n\nEnd.\n"
	a.addDocument(docAt("/tmp/README.md", src))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	tab := a.activeTab()

	if err := tt.Click(locales.DocumentOutline()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "Bottom")
	if !ok {
		t.Fatalf("the panel does not list the last heading; texts %q", tt.Texts())
	}
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Frame()
	if tab.tocOpen {
		t.Fatal("choosing a heading kept the outline open")
	}
	if tab.doc.md == nil {
		t.Fatal("the preview has no options after the click")
	}
	if tab.doc.md.AnchorVersion == 0 {
		t.Fatal("the click did not trigger an anchor jump")
	}
	if tab.doc.md.Anchor != "" {
		t.Fatalf("one-shot anchor %q stayed set after the preview consumed it", tab.doc.md.Anchor)
	}
	tt.Frame()
	if tab.previewScroll.Y <= 0 {
		t.Fatal("the preview did not scroll to the heading")
	}
	if tab.state.ScrollY() <= 0 {
		t.Fatal("the editor did not scroll to the heading")
	}
	wantLine := strings.Count(src[:strings.Index(src, "## Bottom")], "\n")
	if pos := tab.state.CursorPos(); pos.Line != wantLine || pos.Col != 0 {
		t.Fatalf("editor cursor at %+v, want line %d col 0", pos, wantLine)
	}
	if !tt.HasText("Bottom") {
		t.Fatalf("the preview does not show the heading; texts %q", tt.Texts())
	}
}

// TestPreviewOutlineJumpDoesNotResetScrollAfterTabSwitchOrEdit reproduces the
// user-reported bug: jumping via the outline, scrolling away, and switching
// tabs (or editing in the middle of the document) must keep the scrolled
// position rather than snapping back to the old outline heading.
func TestPreviewOutlineJumpDoesNotResetScrollAfterTabSwitchOrEdit(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	src := "# Top\n\n" + strings.Repeat("A paragraph before the destination.\n\n", 40) +
		"## Bottom\n\nEnd.\n"
	mdDoc := docAt("/tmp/README.md", src)
	a.addDocument(mdDoc)
	a.addDocument(docAt("/tmp/other.txt", "other"))
	a.activateTab(0, 0) // README.md

	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.ToggleMarkdownPreview()
	tt.Frame()
	tab := a.activeTab()

	// Jump to "## Bottom" through the outline.
	if err := tt.Click(locales.DocumentOutline()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "Bottom")
	if !ok {
		t.Fatalf("outline missing Bottom; texts %q", tt.Texts())
	}
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	if tab.previewScroll.Y <= 0 {
		t.Fatal("outline jump did not scroll the preview")
	}
	if tab.doc.md.Anchor != "" {
		t.Fatalf("anchor %q stayed set after markdown.View consumed it", tab.doc.md.Anchor)
	}

	// Scroll back to the top, then switch to another tab and back.
	tab.previewScroll.Y = 0
	tt.Frame()
	if tab.previewScroll.Y != 0 {
		t.Fatalf("preview scroll = %v before tab switch, want 0", tab.previewScroll.Y)
	}
	a.activateTab(0, 1) // other.txt
	tt.Frame()
	a.activateTab(0, 0) // back to README.md
	tt.Frame()
	tt.Frame()
	if tab.previewScroll.Y != 0 {
		t.Fatalf("switching tabs reset preview scroll to %v, want 0", tab.previewScroll.Y)
	}

	// Editing the middle of the document must not snap back to the old outline heading either.
	mdDoc.Buffer.Set(strings.Replace(src, "A paragraph", "An edited paragraph", 1))
	tt.Frame()
	tt.Frame()
	if tab.previewScroll.Y != 0 {
		t.Fatalf("editing mid-document reset preview scroll to %v, want 0", tab.previewScroll.Y)
	}
}
