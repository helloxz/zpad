package app

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/files"
	"github.com/helloxz/zpad/locales"
)

// checkExternalChanges compares the files of the open documents with the
// disk when the window gains focus.
func (a *App) checkExternalChanges() {
	if a.externalChecking || a.busy {
		return
	}
	a.externalChecking = true
	go func() {
		defer a.onUI(func() { a.externalChecking = false })
		for _, doc := range a.allDocs() {
			if doc.Path == "" || doc.ModTime.IsZero() {
				continue
			}
			info, err := os.Stat(doc.Path)
			if err != nil {
				// A deleted file asks on save; keep the open document.
				continue
			}
			if info.Size() == doc.Size && info.ModTime().Equal(doc.ModTime) {
				continue
			}
			if !doc.Buffer.Modified() {
				a.reloadExternal(doc)
				continue
			}
			res, err := mygo.Dialog.Message(mygo.MessageOptions{
				Parent:             a.win,
				Type:               mygo.MessageWarning,
				Message:            locales.ExternalChangeQuestion(),
				Detail:             doc.DisplayPath(a.root),
				Buttons:            []string{locales.Reload(), locales.KeepMine(), locales.SaveAs()},
				DefaultButton:      0,
				CancelButton:       -1,
				DestructiveButtons: []int{0},
			})
			if err != nil {
				continue
			}
			switch res.Button {
			case 0:
				a.reloadExternal(doc)
			case 1:
				a.onUI(func() {
					doc.Size = info.Size()
					doc.ModTime = info.ModTime()
				})
			case 2:
				a.onUI(func() {
					if tab := a.findTab(doc); tab != nil {
						a.saveTab(tab, true, nil)
					}
				})
			}
		}
	}()
}

func (a *App) allDocs() []*Document {
	seen := map[*Document]bool{}
	var out []*Document
	for _, p := range []*Pane{&a.left, &a.right} {
		for _, tab := range p.tabs {
			if !seen[tab.doc] {
				seen[tab.doc] = true
				out = append(out, tab.doc)
			}
		}
	}
	return out
}

func (a *App) findTab(doc *Document) *Tab {
	for _, p := range []*Pane{&a.left, &a.right} {
		for _, tab := range p.tabs {
			if tab.doc == doc {
				return tab
			}
		}
	}
	return nil
}

func (a *App) reloadExternal(doc *Document) {
	started := time.Now()
	loaded, err := readDocumentWith(doc.Path, doc.Encoding, a.Settings.LargeFileMB)
	if err != nil {
		a.fail(locales.ReopenFailed(), err)
		return
	}
	if doc.Path != a.LogPath {
		// Reloading the log itself, which grows as it is read, is not
		// worth a line of it each focus.
		log.Printf("reload %s %s", filepath.Base(doc.Path), time.Since(started).Round(time.Millisecond))
	}
	a.onUI(func() {
		doc.Buffer.Reset(loaded.text)
		doc.Encoding = loaded.encoding
		doc.Size = loaded.size
		doc.ModTime = loaded.modTime
		readOnly := loaded.size > loaded.maxBytes || doc.Buffer.LineCount() > maxLines
		a.setDocReadOnly(doc, readOnly)
		doc.setLanguage(doc.Path)
		doc.Buffer.MarkSaved()
		a.forgetDraft(doc)
		a.updateTitle()
		if doc.Path != a.LogPath {
			a.SetToast(locales.Reloaded())
		}
	})
}

// refreshSidebarOnFocus re-reads the workspace tree (and the Home tree while
// it is on screen) off the UI thread so entries added or removed outside ZPad
// appear when the user returns to the window without a manual refresh.
func (a *App) refreshSidebarOnFocus() {
	if a.tree != nil {
		a.refreshTreeAsync(true)
	}
	if a.dirTree != nil && a.Settings.SidebarOpen && a.sidebarTab == sidebarHome {
		a.refreshTreeAsync(false)
	}
}

// refreshTreeAsync reads the root and visibly open folders of either the
// workspace tree or the Home tree off the UI thread and merges the result back
// on the main thread, redrawing only when visible entries actually changed.
func (a *App) refreshTreeAsync(workspace bool) {
	treePtr := &a.tree
	state := &a.treeState
	gen := &a.treeGeneration
	refreshing := &a.treeRefreshing
	if !workspace {
		treePtr = &a.dirTree
		state = &a.dirState
		gen = &a.dirGeneration
		refreshing = &a.dirRefreshing
	}
	tree := *treePtr
	if *refreshing || tree == nil || tree.Root() == "" {
		return
	}
	root := tree.Root()
	showHidden := tree.ShowHidden()
	dirs := visibleOpenDirs(root, state)
	*refreshing = true

	a.runFileWork(func() {
		snaps := files.ReadDirs(dirs, showHidden)
		apply := func() {
			*refreshing = false
			if *treePtr != tree || tree.ShowHidden() != showHidden {
				return
			}
			for dir, snap := range snaps {
				if !snap.Exist && dir != root {
					state.Open.Remove(dir)
				}
			}
			if tree.Apply(snaps) {
				*gen++
				a.update()
			}
		}
		if a.win == nil {
			apply()
			return
		}
		mygo.RunOnMain(apply)
	})
}

// visibleOpenDirs returns root followed by every directory in state.Open that
// is currently visible under root (every ancestor up to root is also open).
func visibleOpenDirs(root string, state *ui.OutlineState[string]) []string {
	dirs := []string{root}
	if state == nil {
		return dirs
	}
	for p := range state.Open.All() {
		if p == root || !pathWithin(p, root) {
			continue
		}
		visible := true
		for prev, parent := p, filepath.Dir(p); parent != root && parent != prev; prev, parent = parent, filepath.Dir(parent) {
			if !state.Open.Has(parent) {
				visible = false
				break
			}
		}
		if visible {
			dirs = append(dirs, p)
		}
	}
	return dirs
}
