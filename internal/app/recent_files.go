package app

import (
	"log"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/helloxz/zpad/internal/recent"
	"github.com/helloxz/zpad/locales"
)

// System recent-document hooks, replaceable in tests and called only while a
// real window is attached so headless tests never require App.Run.
var (
	addSystemRecentDocument    = mygo.App.AddRecentDocument
	clearSystemRecentDocuments = mygo.App.ClearRecentDocuments
)

// ensureRecentFiles loads recent-files.json on first use and caches the store.
func (a *App) ensureRecentFiles() *recent.Store {
	if a.recentFiles != nil {
		return a.recentFiles
	}
	store, err := recent.LoadFiles(a.SettingsDir)
	if err != nil {
		log.Printf("load recent files: %v", err)
	}
	a.recentFiles = store
	return store
}

// recordRecentFile stores path at the top of recent-files.json (up to 50) and
// refreshes the native menu when running with a window. Internal logs and
// empty paths are skipped.
func (a *App) recordRecentFile(path string) {
	if path == "" {
		return
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if a.LogPath != "" && recent.SamePath(path, a.LogPath) {
		return
	}
	store := a.ensureRecentFiles()
	before := store.Paths()
	if err := store.Touch(path); err != nil {
		log.Printf("save recent files: %v", err)
		return
	}
	after := store.Paths()
	changed := len(before) != len(after) || (len(after) > 0 && (len(before) == 0 || before[0] != after[0]))
	if changed {
		a.refreshRecentFilesMenu()
	}
	if a.win != nil {
		p := path
		go func() {
			if err := addSystemRecentDocument(p); err != nil {
				log.Printf("system recent document: %v", err)
			}
		}()
	}
}

// renameRecentFile updates recent-files.json when a file or folder is renamed
// from inside ZPad.
func (a *App) renameRecentFile(oldPath, newPath string) {
	if err := a.ensureRecentFiles().Rename(oldPath, newPath); err != nil {
		log.Printf("rename recent files: %v", err)
		return
	}
	a.refreshRecentFilesMenu()
}

// deleteRecentFile removes a deleted file (or any recent files inside a
// deleted folder) from recent-files.json.
func (a *App) deleteRecentFile(path string) {
	if err := a.ensureRecentFiles().RemoveWithin(path); err != nil {
		log.Printf("delete recent files: %v", err)
		return
	}
	a.refreshRecentFilesMenu()
}

// clearRecentFiles forgets all recent files and clears the system list when
// running with a window.
func (a *App) clearRecentFiles() {
	if err := a.ensureRecentFiles().Clear(); err != nil {
		log.Printf("clear recent files: %v", err)
	}
	a.refreshRecentFilesMenu()
	if a.win != nil {
		go func() {
			if err := clearSystemRecentDocuments(); err != nil {
				log.Printf("clear system recent documents: %v", err)
			}
		}()
	}
}

// refreshRecentFilesMenu rebuilds the application menu when a real window is
// attached so macOS's native File > Open Recent File submenu stays current.
func (a *App) refreshRecentFilesMenu() {
	if a.win != nil {
		a.InstallMenu()
	}
}

// openRecentFile activates path if already open, or checks it off the UI
// thread before opening. A missing file shows an error toast and is removed
// from the submenu so dead entries do not linger.
func (a *App) openRecentFile(path string) {
	if path == "" {
		return
	}
	if doc := a.findDocument(path); doc != nil {
		a.addDocument(doc)
		a.update()
		return
	}
	home, _ := os.UserHomeDir()
	a.runFileWork(func() {
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			a.onUI(func() {
				if rerr := a.ensureRecentFiles().Remove(path); rerr != nil {
					log.Printf("remove missing recent file: %v", rerr)
				}
				a.refreshRecentFilesMenu()
				a.SetErrorToast(locales.RecentFileMissing(), recent.ShortPath(path, home))
			})
			return
		}
		a.OpenPaths([]string{path})
	})
}

// recentFilesMenuItems builds the File > Open Recent File submenu.
func (a *App) recentFilesMenuItems() []*mygo.MenuItem {
	paths := a.ensureRecentFiles().Paths()
	if len(paths) == 0 {
		return []*mygo.MenuItem{
			{Label: locales.RecentFilesEmpty(), Disabled: true},
		}
	}
	home, _ := os.UserHomeDir()
	items := make([]*mygo.MenuItem, 0, len(paths)+2)
	for _, p := range paths {
		path := p
		items = append(items, &mygo.MenuItem{
			Label: recentFileMenuLabel(path, home),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.openRecentFile(path) },
		})
	}
	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{
			Label: locales.RecentWorkspacesClear(),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.clearRecentFiles() },
		},
	)
	return items
}

func recentFileMenuLabel(path, home string) string {
	name := filepath.Base(path)
	dir := recent.ShortPath(filepath.Dir(path), home)
	if dir == "" || dir == "." {
		return name
	}
	return name + " — " + truncateMiddleRunes(dir, 48)
}

func truncateMiddleRunes(s string, maxRunes int) string {
	if maxRunes < 5 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	head := (maxRunes - 1) / 2
	tail := maxRunes - 1 - head
	return string(runes[:head]) + "…" + string(runes[len(runes)-tail:])
}
