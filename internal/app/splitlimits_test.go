package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/settings"
)

// The divider of the sidebar stops at the width's own limits, both ways.
func TestSidebarDragStopsAtItsLimits(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.Settings.SidebarOpen = true
	a.Settings.SidebarWidth = settings.DefaultSidebarWidth
	a.addDocument(docAt("/tmp/a.txt", "hello\n"))
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()

	y := float32(400)
	tt.Press(settings.DefaultSidebarWidth, y)
	tt.Move(900, y)
	tt.Frame()
	if got := a.Settings.SidebarWidth; got != settings.MaxSidebarWidth {
		t.Fatalf("dragged past the maximum, sidebar %v wide, want %v",
			got, settings.MaxSidebarWidth)
	}

	tt.Press(settings.MaxSidebarWidth, y)
	tt.Move(20, y)
	tt.Frame()
	if got := a.Settings.SidebarWidth; got != settings.MinSidebarWidth {
		t.Fatalf("dragged past the minimum, sidebar %v wide, want %v",
			got, settings.MinSidebarWidth)
	}
}

// The divider of the split editor stops where a pane would get too narrow
// to read, rather than at the 40 DIPs a split keeps by itself.
func TestEditorSplitKeepsBothPanes(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.Settings.SidebarOpen = false
	a.addDocument(docAt("/tmp/a.txt", "hello\n"))
	a.toggleSplit()
	tt := ui.NewTester(a.View, 1200, 800)
	// The first frame centers the split, the second lays the panes out.
	for range 2 {
		tt.Frame()
	}

	y := float32(400)
	tt.Press(a.splitWidth, y)
	tt.Move(20, y)
	tt.Frame()
	if a.splitWidth < minEditorPaneWidth {
		t.Fatalf("dragged to the left edge, first pane %v wide, want at least %v",
			a.splitWidth, minEditorPaneWidth)
	}
	left := a.splitWidth

	tt.Press(left, y)
	tt.Move(1100, y)
	tt.Frame()
	if a.splitWidth <= left {
		t.Fatalf("dragged to the right edge, first pane %v wide, want more than %v",
			a.splitWidth, left)
	}
	if a.splitWidth > 1200-minEditorPaneWidth {
		t.Fatalf("dragged to the right edge, first pane %v wide, want at most %v",
			a.splitWidth, 1200-minEditorPaneWidth)
	}
}
