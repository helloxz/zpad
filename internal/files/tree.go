// Package files reads the directories a workspace sidebar shows.
package files

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// DirSnapshot holds the sorted entries and directory flags read for one
// directory off the UI thread.
type DirSnapshot struct {
	Items []string
	Dirs  map[string]bool
	Exist bool
}

// Tree caches the children of the directories opened in the sidebar.
// Children are read on demand and cached until Refresh.
type Tree struct {
	root       string
	showHidden bool
	cache      map[string][]string
	dirs       map[string]bool
}

// New returns a tree rooted at root.
func New(root string, showHidden bool) *Tree {
	return &Tree{
		root:       root,
		showHidden: showHidden,
		cache:      map[string][]string{},
		dirs:       map[string]bool{},
	}
}

// Root is the workspace directory.
func (t *Tree) Root() string { return t.root }

// Name is the name of the workspace directory.
func (t *Tree) Name() string { return filepath.Base(t.root) }

// ShowHidden reports whether dotfiles are listed.
func (t *Tree) ShowHidden() bool { return t.showHidden }

// SetShowHidden changes whether dotfiles are listed and makes the next
// frame read the directories again.
func (t *Tree) SetShowHidden(v bool) {
	if t.showHidden == v {
		return
	}
	t.showHidden = v
	t.Refresh()
}

// Refresh forgets every directory read so far.
func (t *Tree) Refresh() {
	t.cache = map[string][]string{}
	t.dirs = map[string]bool{}
}

// Roots returns the entries at the top of the workspace.
func (t *Tree) Roots() []string {
	if items, ok := t.cache[t.root]; ok {
		return items
	}
	return t.load(t.root)
}

// Children returns the entries of dir, or nil for a file.
func (t *Tree) Children(dir string) []string {
	if !t.IsDir(dir) {
		return nil
	}
	if items, ok := t.cache[dir]; ok {
		return items
	}
	return t.load(dir)
}

// IsDir reports whether path is a directory.
func (t *Tree) IsDir(path string) bool {
	if v, ok := t.dirs[path]; ok {
		return v
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	t.dirs[path] = info.IsDir()
	return info.IsDir()
}

// ReadDirs reads each directory in dirs using the same filtering and natural
// sorting as Tree. It does not touch any Tree, so callers can run it in a
// background goroutine and merge the result on the UI thread with Tree.Apply.
func ReadDirs(dirs []string, showHidden bool) map[string]DirSnapshot {
	snaps := make(map[string]DirSnapshot, len(dirs))
	for _, dir := range dirs {
		if _, seen := snaps[dir]; seen {
			continue
		}
		snaps[dir] = readDir(dir, showHidden)
	}
	return snaps
}

// Apply merges snapshots read by ReadDirs into t on the UI thread. Directories
// not in snaps (such as collapsed folders) are evicted from the cache so they
// will be read fresh when opened next. It reports whether any previously cached
// directory in snaps changed its entries or directory flags.
func (t *Tree) Apply(snaps map[string]DirSnapshot) bool {
	changed := false
	for dir, snap := range snaps {
		oldItems, hadCache := t.cache[dir]
		if !hadCache {
			continue
		}
		if !slices.Equal(oldItems, snap.Items) {
			changed = true
			continue
		}
		for _, p := range snap.Items {
			oldDir, ok := t.dirs[p]
			if !ok || oldDir != snap.Dirs[p] {
				changed = true
				break
			}
		}
	}

	nextCache := make(map[string][]string, len(snaps))
	nextDirs := make(map[string]bool)
	if rootSnap, ok := snaps[t.root]; ok && rootSnap.Exist {
		nextDirs[t.root] = true
	}
	for dir, snap := range snaps {
		if snap.Exist || dir == t.root {
			nextCache[dir] = snap.Items
		}
		for p, isDir := range snap.Dirs {
			nextDirs[p] = isDir
		}
	}
	t.cache = nextCache
	t.dirs = nextDirs
	return changed
}

func (t *Tree) load(dir string) []string {
	snap := readDir(dir, t.showHidden)
	if !snap.Exist {
		t.cache[dir] = nil
		return nil
	}
	for p, isDir := range snap.Dirs {
		t.dirs[p] = isDir
	}
	t.cache[dir] = snap.Items
	return snap.Items
}

func readDir(dir string, showHidden bool) DirSnapshot {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return DirSnapshot{}
	}
	items := make([]string, 0, len(entries))
	dirs := make(map[string]bool, len(entries))
	for _, e := range entries {
		name := e.Name()
		if shouldSkip(name, showHidden) {
			continue
		}
		path := filepath.Join(dir, name)
		dirs[path] = e.IsDir()
		items = append(items, path)
	}
	sort.Slice(items, func(i, j int) bool {
		di, dj := dirs[items[i]], dirs[items[j]]
		if di != dj {
			return di
		}
		return compareNames(filepath.Base(items[i]), filepath.Base(items[j])) < 0
	})
	return DirSnapshot{
		Items: items,
		Dirs:  dirs,
		Exist: true,
	}
}

func shouldSkip(name string, showHidden bool) bool {
	switch name {
	case ".DS_Store", ".git", ".mygo", "node_modules":
		return true
	}
	if !showHidden && strings.HasPrefix(name, ".") {
		return true
	}
	return false
}
