package app

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/helloxz/zpad/internal/recent"
	"github.com/helloxz/zpad/locales"
)

// ensureRecentWorkspaces loads recent-workspaces.json on first use and caches
// the store on the app. A load error is logged and falls back to an empty
// store so the UI never loops trying to read an unreadable file.
func (a *App) ensureRecentWorkspaces() *recent.Store {
	if a.recentWorkspaces != nil {
		return a.recentWorkspaces
	}
	store, err := recent.Load(a.SettingsDir)
	if err != nil {
		log.Printf("load recent workspaces: %v", err)
	}
	a.recentWorkspaces = store
	return store
}

// hasRecentWorkspaces reports whether at least one recent workspace is stored.
func (a *App) hasRecentWorkspaces() bool {
	return a.ensureRecentWorkspaces().Count() > 0
}

// recordRecentWorkspace stores path at the top of the recent workspaces list.
func (a *App) recordRecentWorkspace(path string) {
	if path == "" {
		return
	}
	if err := a.ensureRecentWorkspaces().Touch(path); err != nil {
		log.Printf("save recent workspaces: %v", err)
	}
}

// renameRecentWorkspace updates any recorded workspace equal to or nested
// under oldPath when a folder is renamed from inside ZPad.
func (a *App) renameRecentWorkspace(oldPath, newPath string) {
	if err := a.ensureRecentWorkspaces().Rename(oldPath, newPath); err != nil {
		log.Printf("rename recent workspaces: %v", err)
	}
	if a.recentWorkspacesOpen {
		a.refreshRecentWorkspaceRows()
	}
}

// openRecentWorkspaces opens the modal picker for switching between recently
// opened workspaces.
func (a *App) openRecentWorkspaces() {
	if a.recentWorkspacesOpen {
		a.recentWorkspacesFocus = true
		a.refreshRecentWorkspaceRows()
		a.update()
		return
	}
	if a.panelOpen() || a.snippetsOpen || a.imageOpen {
		return
	}
	a.ensureRecentWorkspaces()
	a.recentWorkspacesHome, _ = os.UserHomeDir()
	a.recentWorkspacesOpen = true
	a.recentWorkspacesFocus = true
	a.recentWorkspacesQuery = ""
	a.recentWorkspacesSel = -1
	a.recentWorkspacesList = ui.ListState{}
	a.refreshRecentWorkspaceRows()
	a.update()
}

// closeRecentWorkspaces closes the modal picker and releases its transient
// query and filtered row slice.
func (a *App) closeRecentWorkspaces() {
	a.recentWorkspacesOpen = false
	a.resetRecentWorkspacesView()
	a.update()
}

func (a *App) resetRecentWorkspacesView() {
	a.recentWorkspacesQuery = ""
	a.recentWorkspacesRows = nil
	a.recentWorkspacesSel = -1
}

// refreshRecentWorkspaceRows recomputes the visible rows for the current query
// while preserving the selected path when it remains visible.
func (a *App) refreshRecentWorkspaceRows() {
	var selectedPath string
	if a.recentWorkspacesSel >= 0 && a.recentWorkspacesSel < len(a.recentWorkspacesRows) {
		selectedPath = a.recentWorkspacesRows[a.recentWorkspacesSel]
	}
	rows := a.ensureRecentWorkspaces().Filter(a.recentWorkspacesQuery, a.recentWorkspacesHome)
	a.recentWorkspacesRows = rows
	if len(rows) == 0 {
		a.recentWorkspacesSel = -1
		a.recentWorkspacesList.Choose(-1)
		return
	}
	if selectedPath != "" {
		for i, p := range rows {
			if recent.SamePath(p, selectedPath) {
				a.recentWorkspacesSel = i
				a.recentWorkspacesList.Choose(i)
				return
			}
		}
	}
	a.recentWorkspacesSel = 0
	a.recentWorkspacesList.Choose(0)
}

// moveRecentWorkspaceSelection moves the chosen row by dir with wrap-around
// and scrolls it into view.
func (a *App) moveRecentWorkspaceSelection(dir int) {
	n := len(a.recentWorkspacesRows)
	if n == 0 {
		return
	}
	start := a.recentWorkspacesSel
	if start < 0 || start >= n {
		start = 0
	}
	next := (start + dir) % n
	if next < 0 {
		next += n
	}
	a.recentWorkspacesSel = next
	a.recentWorkspacesList.Choose(next)
	a.recentWorkspacesList.ScrollIntoView(next)
	a.update()
}

// openSelectedRecentWorkspace activates the currently highlighted row.
func (a *App) openSelectedRecentWorkspace() {
	if a.recentWorkspacesSel < 0 || a.recentWorkspacesSel >= len(a.recentWorkspacesRows) {
		return
	}
	a.chooseRecentWorkspace(a.recentWorkspacesRows[a.recentWorkspacesSel])
}

// chooseRecentWorkspace closes the picker and verifies path off the UI thread
// before switching the workspace, so unreachable or slow mounts never stall
// the window.
func (a *App) chooseRecentWorkspace(path string) {
	home := a.recentWorkspacesHome
	a.closeRecentWorkspaces()
	a.runFileWork(func() {
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			a.onUI(func() {
				a.SetErrorToast(locales.RecentWorkspacesMissing(), recent.ShortPath(path, home))
			})
			return
		}
		a.onUI(func() { a.setWorkspace(path) })
	})
}

// removeRecentWorkspace removes path from recent history without touching
// files on disk.
func (a *App) removeRecentWorkspace(path string) {
	if err := a.ensureRecentWorkspaces().Remove(path); err != nil {
		log.Printf("save recent workspaces: %v", err)
	}
	a.refreshRecentWorkspaceRows()
	a.update()
}

// clearRecentWorkspaces clears all stored recent workspaces.
func (a *App) clearRecentWorkspaces() {
	if err := a.ensureRecentWorkspaces().Clear(); err != nil {
		log.Printf("save recent workspaces: %v", err)
	}
	a.refreshRecentWorkspaceRows()
	a.update()
}

func workspaceDisplayName(path string) string {
	base := filepath.Base(path)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return path
	}
	return base
}
