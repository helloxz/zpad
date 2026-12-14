package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/helloxz/zpad/internal/session"
	"github.com/helloxz/zpad/internal/settings"
	"github.com/helloxz/zpad/locales"
)

func TestTabMenuPinAndUnpinMovesSectionsAndKeepsActive(t *testing.T) {
	a, tt := tabMenuApp(t, "a", "b", "c")
	bDoc := a.left.tabs[1].doc
	a.left.active = 1
	tt.Frame()

	// Pin c.txt -> moves to front of pane, b.txt stays active.
	if err := tt.RightClick("c.txt"); err != nil {
		t.Fatal(err)
	}
	if !menuHas(tt.Menu(), locales.PinTab()) {
		t.Fatalf("tab menu %q missing %q", tt.Menu(), locales.PinTab())
	}
	if err := tt.ChooseMenuItem(locales.PinTab()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "c.txt", "a.txt", "b.txt") {
		t.Fatalf("tabs %q after pinning c.txt", got)
	}
	if !a.left.tabs[0].pinned || a.left.tabs[1].pinned || a.left.tabs[2].pinned {
		t.Fatalf("pinned flags %v %v %v", a.left.tabs[0].pinned, a.left.tabs[1].pinned, a.left.tabs[2].pinned)
	}
	if a.left.activeTab() == nil || a.left.activeTab().doc != bDoc {
		t.Fatalf("active tab changed to %v, want b.txt", a.left.activeTab())
	}

	// Pin b.txt -> lands at end of pinned section (after c.txt).
	if err := tt.RightClick("b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.PinTab()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "c.txt", "b.txt", "a.txt") {
		t.Fatalf("tabs %q after pinning b.txt", got)
	}
	if a.left.activeTab().doc != bDoc {
		t.Fatalf("active tab %v, want b.txt", a.left.activeTab().doc.Name())
	}

	// Unpin c.txt via menu -> moves to start of unpinned section (after b.txt).
	if err := tt.RightClick("c.txt"); err != nil {
		t.Fatal(err)
	}
	if !menuHas(tt.Menu(), locales.UnpinTab()) {
		t.Fatalf("pinned tab menu %q missing %q", tt.Menu(), locales.UnpinTab())
	}
	if err := tt.ChooseMenuItem(locales.UnpinTab()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt", "c.txt", "a.txt") {
		t.Fatalf("tabs %q after unpinning c.txt", got)
	}
	if !a.left.tabs[0].pinned || a.left.tabs[1].pinned || a.left.tabs[2].pinned {
		t.Fatalf("pinned flags %v %v %v", a.left.tabs[0].pinned, a.left.tabs[1].pinned, a.left.tabs[2].pinned)
	}
	if a.left.activeTab().doc != bDoc {
		t.Fatalf("active tab %v, want b.txt", a.left.activeTab().doc.Name())
	}
}

func TestPinnedTabButtonUnpinsOnClick(t *testing.T) {
	a, tt := tabMenuApp(t, "a", "b")
	a.setTabPinned(0, 1, true)
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt", "a.txt") {
		t.Fatalf("tabs %q", got)
	}

	r, ok := tt.Find(locales.UnpinTab())
	if !ok {
		t.Fatalf("no %q button on pinned tab", locales.UnpinTab())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if a.left.tabs[0].pinned || a.left.tabs[1].pinned {
		t.Fatal("tab remained pinned after clicking its pin icon")
	}
}

func TestPinningPreviewTabMakesItPermanentAndRecordsRecent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "preview.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt(filepath.Join(dir, "keep.txt"), "keep"))
	a.addDocumentAtMode(0, docAt(path, "hello"), true)
	if !a.left.tabs[1].temporary {
		t.Fatal("expected preview tab")
	}

	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	if err := tt.RightClick("preview.txt"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	if !menuHas(menu, locales.KeepTabOpen()) || !menuHas(menu, locales.PinTab()) {
		t.Fatalf("preview tab menu %q should offer both keep open and pin", menu)
	}
	if err := tt.ChooseMenuItem(locales.PinTab()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if got := tabNames(a.left.tabs); !sameTabNames(got, "preview.txt", "keep.txt") {
		t.Fatalf("tabs %q after pinning preview tab", got)
	}
	if !a.left.tabs[0].pinned || a.left.tabs[0].temporary {
		t.Fatalf("pinned=%v temporary=%v, want pinned permanent tab", a.left.tabs[0].pinned, a.left.tabs[0].temporary)
	}
	if got := a.ensureRecentFiles().Paths(); len(got) == 0 || got[0] != path {
		t.Fatalf("recent files %q, want %s first", got, path)
	}
}

func TestPinnedTabIgnoresCloseActionsAndBatchClose(t *testing.T) {
	a, tt := tabMenuApp(t, "a", "b", "c", "d")
	a.setTabPinned(0, 0, true) // a.txt pinned
	a.setTabPinned(0, 1, true) // b.txt pinned -> [a, b, c, d]
	a.left.active = 0
	tt.Frame()

	// Cmd+W / CloseActiveTab / CloseTab ignore pinned tabs.
	a.CloseActiveTab()
	a.CloseTab(0, 1)
	if got := tabNames(a.left.tabs); !sameTabNames(got, "a.txt", "b.txt", "c.txt", "d.txt") {
		t.Fatalf("tabs %q after attempting CloseTab on pinned tabs", got)
	}

	// Middle click on pinned tab does not close it.
	r, ok := tt.Find("a.txt")
	if !ok {
		t.Fatal("a.txt tab not found")
	}
	tt.PressButton(2, r.X+r.W/2, r.Y+r.H/2)
	tt.ReleaseButton(2, r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "a.txt", "b.txt", "c.txt", "d.txt") {
		t.Fatalf("tabs %q after middle-clicking pinned tab", got)
	}

	// Right-click pinned tab: Close Tabs to the Left is disabled because
	// everything to its left is pinned.
	if err := tt.RightClick("b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.CloseTabsLeft()); err == nil {
		t.Fatal("Close Tabs to the Left should be disabled when all tabs on the left are pinned")
	}
	tt.CloseMenu()

	// Right-click c.txt (first unpinned tab): Close Tabs to the Left is disabled
	// because a.txt and b.txt are both pinned.
	if err := tt.RightClick("c.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.CloseTabsLeft()); err == nil {
		t.Fatal("Close Tabs to the Left should be disabled when only pinned tabs are to the left")
	}
	tt.CloseMenu()

	// Right-click d.txt: Close Tabs to the Left closes only c.txt, keeping a.txt & b.txt.
	if err := tt.RightClick("d.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.CloseTabsLeft()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "a.txt", "b.txt", "d.txt") {
		t.Fatalf("tabs %q after Close Tabs to the Left from d.txt", got)
	}

	// Right-click a.txt: Close Tabs to the Right closes only d.txt, keeping b.txt.
	if err := tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.CloseTabsRight()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "a.txt", "b.txt") {
		t.Fatalf("tabs %q after Close Tabs to the Right from a.txt", got)
	}

	// Now only pinned tabs remain: Close Tabs to the Right on a.txt is disabled,
	// while explicit Close Tab in the tab's context menu is allowed.
	if err := tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.CloseTabsRight()); err == nil {
		t.Fatal("Close Tabs to the Right should be disabled when only pinned tabs are to the right")
	}
	if err := tt.ChooseMenuItem(locales.CloseTab()); err != nil {
		t.Fatalf("explicit Close Tab on pinned tab failed: %v", err)
	}
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt") {
		t.Fatalf("tabs %q after explicit right-click Close Tab on pinned a.txt", got)
	}
}

func TestPinnedTabVimQuitAndWriteQuitDoNotClose(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pinned.txt")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := New(settings.Default(), t.TempDir())
	doc := docAt(path, "old")
	a.addDocument(doc)
	a.setTabPinned(0, 0, true)
	tab := a.left.tabs[0]

	a.runVimEx(tab, "q")
	if len(a.left.tabs) != 1 {
		t.Fatal(":q closed a pinned tab")
	}

	doc.Buffer.Edit(editor.Edit{Start: 0, End: 3, Text: "new"})
	a.runVimEx(tab, "wq")
	// saveTab runs asynchronously; wait briefly for disk write via direct save path.
	for range 200 {
		if data, err := os.ReadFile(path); err == nil && string(data) == "new" && !a.busy {
			break
		}
	}
	if len(a.left.tabs) != 1 {
		t.Fatal(":wq closed a pinned tab")
	}
}

func TestPinnedTabClosedWhenFileDeleted(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gone.txt")
	a := New(settings.Default(), t.TempDir())
	a.addDocument(docAt(path, "x"))
	a.setTabPinned(0, 0, true)

	a.closeTabsWithin(path)
	if len(a.left.tabs) != 0 {
		t.Fatalf("deleting a file left its pinned tab open: %v", tabNames(a.left.tabs))
	}
}

func TestReorderTabStaysWithinPinnedAndUnpinnedSections(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	for _, name := range []string{"a", "b", "c", "d"} {
		a.addDocument(docAt("/tmp/"+name+".txt", name))
	}
	a.setTabPinned(0, 0, true) // a
	a.setTabPinned(0, 1, true) // b -> [a*, b*, c, d]

	// Dragging pinned a past unpinned d clamps to end of pinned section -> [b*, a*, c, d].
	a.moveTabAt(0, 0, 0, 4)
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt", "a.txt", "c.txt", "d.txt") {
		t.Fatalf("tabs %q after dragging pinned tab past boundary", got)
	}
	if !a.left.tabs[0].pinned || !a.left.tabs[1].pinned || a.left.tabs[2].pinned {
		t.Fatal("pinned section broken after reorder")
	}

	// Dragging unpinned d to index 0 clamps to start of unpinned section -> [b*, a*, d, c].
	a.moveTabAt(0, 3, 0, 0)
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt", "a.txt", "d.txt", "c.txt") {
		t.Fatalf("tabs %q after dragging unpinned tab past boundary", got)
	}
	if !a.left.tabs[0].pinned || !a.left.tabs[1].pinned || a.left.tabs[2].pinned || a.left.tabs[3].pinned {
		t.Fatal("pinned section broken after unpinned reorder")
	}

	// Single pinned tab dragged rightward does not move.
	a.setTabPinned(0, 1, false) // only b* is pinned -> [b*, a, d, c]
	a.moveTabAt(0, 0, 0, 4)
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt", "a.txt", "d.txt", "c.txt") {
		t.Fatalf("single pinned tab moved: %q", got)
	}
}

func TestMovePinnedTabAcrossPanesAndCloseSplitMerge(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	aDoc := docAt("/tmp/a.txt", "a")
	bDoc := docAt("/tmp/b.txt", "b")
	cDoc := docAt("/tmp/c.txt", "c")
	a.addDocument(aDoc)
	a.addDocument(bDoc)
	a.toggleSplit() // right has bDoc
	a.addDocumentAt(1, cDoc)

	// Pin a.txt in left and c.txt in right.
	a.setTabPinned(0, 0, true)
	a.setTabPinned(1, 1, true) // right: [c*, b]

	// Move pinned c.txt from right to left (unconstrained end) -> lands at end of left's pinned section.
	a.moveTabAt(1, 0, 0, -1)
	if got := tabNames(a.left.tabs); !sameTabNames(got, "a.txt", "c.txt", "b.txt") {
		t.Fatalf("left tabs %q after moving pinned c.txt", got)
	}
	if !a.left.tabs[0].pinned || !a.left.tabs[1].pinned || a.left.tabs[2].pinned {
		t.Fatal("pinned flags wrong after cross-pane move")
	}

	// Pin b.txt in right (where left already has unpinned b.txt) and close split:
	// left's active tab (c.txt) stays active, and b.txt becomes pinned in left's pinned section.
	a.setTabPinned(1, 0, true)
	a.left.active = 1 // c.txt
	a.closeSplit()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "a.txt", "c.txt", "b.txt") {
		t.Fatalf("left tabs %q after closeSplit", got)
	}
	if !a.left.tabs[0].pinned || !a.left.tabs[1].pinned || !a.left.tabs[2].pinned {
		t.Fatalf("expected all three tabs pinned after merge")
	}
	if a.left.activeTab() == nil || a.left.activeTab().doc != cDoc {
		t.Fatalf("active tab %v after closeSplit, want c.txt", a.left.activeTab())
	}
}

func TestPinnedTabsPersistAndNormalizeOnSessionRestore(t *testing.T) {
	dir := t.TempDir()
	filesDir := t.TempDir()
	pA := filepath.Join(filesDir, "a.txt")
	pB := filepath.Join(filesDir, "b.txt")
	pC := filepath.Join(filesDir, "c.txt")
	for _, p := range []string{pA, pB, pC} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	a := New(settings.Default(), dir)
	a.addDocument(docAt(pA, "x"))
	a.addDocument(docAt(pB, "x"))
	a.addDocument(docAt(pC, "x"))
	a.setTabPinned(0, 2, true) // [c*, a, b]
	a.left.active = 1          // a.txt
	a.saveSession()

	b := New(settings.Default(), dir)
	b.RestoreSession()
	if got := tabNames(b.left.tabs); !sameTabNames(got, "c.txt", "a.txt", "b.txt") {
		t.Fatalf("restored tabs %q", got)
	}
	if !b.left.tabs[0].pinned || b.left.tabs[1].pinned || b.left.tabs[2].pinned {
		t.Fatal("restored pinned flags do not match")
	}
	if b.left.active != 1 || b.left.activeTab().doc.Path != pA {
		t.Fatalf("restored active %d (%v), want a.txt", b.left.active, b.left.activeTab())
	}

	// Manually out-of-order session.json is normalized on restore while keeping active tab.
	st := session.Default()
	st.Left = session.PaneState{
		Tabs: []session.TabState{
			{Path: pA, Pinned: false},
			{Path: pB, Pinned: true},
			{Path: pC, Pinned: false},
		},
		Active: 0, // a.txt
	}
	if err := session.Save(dir, st); err != nil {
		t.Fatal(err)
	}
	c := New(settings.Default(), dir)
	c.RestoreSession()
	if got := tabNames(c.left.tabs); !sameTabNames(got, "b.txt", "a.txt", "c.txt") {
		t.Fatalf("normalized restored tabs %q", got)
	}
	if !c.left.tabs[0].pinned || c.left.tabs[1].pinned || c.left.tabs[2].pinned {
		t.Fatal("normalized pinned flags mismatch")
	}
	if c.left.activeTab() == nil || c.left.activeTab().doc.Path != pA {
		t.Fatalf("active tab %v after normalizing session, want a.txt", c.left.activeTab())
	}
}

func TestDragPinnedAndUnpinnedTabsClampToSection(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	for _, name := range []string{"a", "b", "c", "d"} {
		a.addDocument(docAt("/tmp/"+name+".txt", name))
	}
	a.setTabPinned(0, 0, true) // a*
	a.setTabPinned(0, 1, true) // b* -> [a*, b*, c, d]

	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()

	// Drag pinned a.txt past unpinned d.txt -> clamps to end of pinned section: [b*, a*, c, d].
	src, ok := tt.Find("a.txt")
	if !ok {
		t.Fatal("no a.txt tab")
	}
	last, ok := tt.Find("d.txt")
	if !ok {
		t.Fatal("no d.txt tab")
	}
	y := src.Y + src.H/2
	tt.Press(src.X+src.W/2, y)
	tt.Move(src.X+src.W/2+20, y)
	tt.Move(last.X+last.W+20, y)
	tt.Release(last.X+last.W+20, y)
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt", "a.txt", "c.txt", "d.txt") {
		t.Fatalf("tabs %q after dragging pinned tab past boundary", got)
	}

	// Drag unpinned d.txt to far left before b.txt -> clamps to start of unpinned section: [b*, a*, d, c].
	first, ok := tt.Find("b.txt")
	if !ok {
		t.Fatal("no b.txt tab")
	}
	last, ok = tt.Find("d.txt")
	if !ok {
		t.Fatal("no d.txt tab")
	}
	y = last.Y + last.H/2
	tt.Press(last.X+last.W/2, y)
	tt.Move(last.X+last.W/2-20, y)
	tt.Move(first.X+2, y)
	tt.Release(first.X+2, y)
	tt.Frame()
	if got := tabNames(a.left.tabs); !sameTabNames(got, "b.txt", "a.txt", "d.txt", "c.txt") {
		t.Fatalf("tabs %q after dragging unpinned tab into pinned section", got)
	}
}

func TestCaretForDropAt(t *testing.T) {
	rects := []ui.Rect{
		{X: 10, W: 80},
		{X: 90, W: 100},
		{X: 190, W: 60},
	}
	if got := caretForDropAt(rects, 0); got != 10 {
		t.Fatalf("idx 0 caret %v, want 10", got)
	}
	if got := caretForDropAt(rects, 1); got != 90 {
		t.Fatalf("idx 1 caret %v, want 90", got)
	}
	if got := caretForDropAt(rects, 2); got != 190 {
		t.Fatalf("idx 2 caret %v, want 190", got)
	}
	if got := caretForDropAt(rects, 3); got != 250 {
		t.Fatalf("idx 3 caret %v, want 250", got)
	}
}
