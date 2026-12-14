// Package recent stores the workspaces the user recently opened in ZPad.
//
// The list lives in one JSON file in the user data directory, beside
// settings.json and session.json. It is written whole through atomicfile on
// each change and bounded to MaxWorkspaces entries, most recently used first.
package recent

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/helloxz/zpad/internal/atomicfile"
)

const (
	// FileName is the file in the user data directory.
	FileName = "recent-workspaces.json"
	// Version is the format the store writes.
	Version = 1
	// MaxWorkspaces is the maximum number of recent workspaces kept.
	MaxWorkspaces = 20
)

type fileFormat struct {
	Version    int      `json:"version"`
	Workspaces []string `json:"workspaces"`
}

// Store holds the recently opened workspace paths and the directory they are
// saved in. Methods are intended for the UI thread, matching settings and
// snippets.
type Store struct {
	dir    string
	paths  []string
	onDisk bool
}

// Load reads dir/recent-workspaces.json. A missing file returns an empty
// store; a corrupt file is backed up as recent-workspaces.json.bak and an
// empty store is returned.
func Load(dir string) (*Store, error) {
	s := &Store{dir: dir}
	if dir == "" {
		return s, nil
	}
	path := filepath.Join(dir, FileName)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	var f fileFormat
	if err := json.Unmarshal(data, &f); err != nil {
		_ = os.WriteFile(path+".bak", data, 0o600)
		return s, nil
	}
	s.paths = normalizeList(f.Workspaces)
	s.onDisk = true
	return s, nil
}

// Paths returns the recorded workspaces, most recently used first.
func (s *Store) Paths() []string {
	if s == nil || len(s.paths) == 0 {
		return nil
	}
	return slices.Clone(s.paths)
}

// Count reports how many recent workspaces are stored.
func (s *Store) Count() int {
	if s == nil {
		return 0
	}
	return len(s.paths)
}

// Touch records path as the most recently opened workspace, deduplicating
// existing entries and enforcing MaxWorkspaces.
func (s *Store) Touch(path string) error {
	clean := cleanPath(path)
	if clean == "" {
		return nil
	}
	if len(s.paths) > 0 && s.paths[0] == clean && s.onDisk {
		return nil
	}
	next := make([]string, 0, min(len(s.paths)+1, MaxWorkspaces))
	next = append(next, clean)
	for _, existing := range s.paths {
		if len(next) >= MaxWorkspaces {
			break
		}
		if SamePath(existing, clean) {
			continue
		}
		next = append(next, existing)
	}
	s.paths = next
	return s.save()
}

// Remove deletes path from the recent list if present.
func (s *Store) Remove(path string) error {
	clean := cleanPath(path)
	if clean == "" || len(s.paths) == 0 {
		return nil
	}
	idx := -1
	for i, existing := range s.paths {
		if SamePath(existing, clean) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	s.paths = slices.Delete(s.paths, idx, idx+1)
	return s.save()
}

// Clear forgets all recent workspaces.
func (s *Store) Clear() error {
	if len(s.paths) == 0 {
		return nil
	}
	s.paths = nil
	return s.save()
}

// Rename rebases any recorded workspace that equals oldPath or sits inside it
// to the corresponding path under newPath.
func (s *Store) Rename(oldPath, newPath string) error {
	oldClean := cleanPath(oldPath)
	newClean := cleanPath(newPath)
	if oldClean == "" || newClean == "" || len(s.paths) == 0 {
		return nil
	}
	changed := false
	updated := make([]string, len(s.paths))
	for i, existing := range s.paths {
		if rebased, ok := rebaseWithin(existing, oldClean, newClean); ok {
			updated[i] = rebased
			if rebased != existing {
				changed = true
			}
		} else {
			updated[i] = existing
		}
	}
	if !changed {
		return nil
	}
	s.paths = normalizeList(updated)
	return s.save()
}

// Filter returns the recorded paths matching query (case-insensitive substring
// match against the full path and the home-shortened path).
func (s *Store) Filter(query, home string) []string {
	if s == nil || len(s.paths) == 0 {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return slices.Clone(s.paths)
	}
	out := make([]string, 0, len(s.paths))
	for _, p := range s.paths {
		if strings.Contains(strings.ToLower(p), q) ||
			strings.Contains(strings.ToLower(ShortPath(p, home)), q) {
			out = append(out, p)
		}
	}
	return out
}

// ShortPath replaces a leading home directory prefix with "~" for compact
// display.
func ShortPath(path, home string) string {
	path = cleanPath(path)
	home = cleanPath(home)
	if path == "" || home == "" {
		return path
	}
	if SamePath(path, home) {
		return "~"
	}
	if rel, ok := relWithin(path, home); ok {
		return "~" + string(filepath.Separator) + rel
	}
	return path
}

// SamePath reports whether a and b refer to the same cleaned path, folding
// case on macOS and Windows where default filesystems are case-insensitive.
func SamePath(a, b string) bool {
	return samePathFor(runtime.GOOS, a, b)
}

func samePathFor(goos, a, b string) bool {
	a = cleanPath(a)
	b = cleanPath(b)
	if a == "" || b == "" {
		return a == b
	}
	if goos == "darwin" || goos == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func cleanPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	return filepath.Clean(p)
}

func normalizeList(raw []string) []string {
	out := make([]string, 0, min(len(raw), MaxWorkspaces))
	for _, p := range raw {
		clean := cleanPath(p)
		if clean == "" {
			continue
		}
		dup := false
		for _, existing := range out {
			if SamePath(existing, clean) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		out = append(out, clean)
		if len(out) >= MaxWorkspaces {
			break
		}
	}
	return out
}

func relWithin(path, dir string) (string, bool) {
	if SamePath(path, dir) {
		return "", true
	}
	prefix := dir
	if !strings.HasSuffix(prefix, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}
	if len(path) <= len(prefix) {
		return "", false
	}
	head := path[:len(prefix)]
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		if !strings.EqualFold(head, prefix) {
			return "", false
		}
	} else if head != prefix {
		return "", false
	}
	return path[len(prefix):], true
}

func rebaseWithin(path, oldDir, newDir string) (string, bool) {
	if SamePath(path, oldDir) {
		return newDir, true
	}
	rel, ok := relWithin(path, oldDir)
	if !ok {
		return path, false
	}
	return filepath.Join(newDir, rel), true
}

func (s *Store) save() error {
	if s.dir == "" {
		return nil
	}
	list := s.paths
	if list == nil {
		list = []string{}
	}
	data, err := json.MarshalIndent(fileFormat{
		Version:    Version,
		Workspaces: list,
	}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := atomicfile.Write(s.dir, FileName, data); err != nil {
		return err
	}
	s.onDisk = true
	return nil
}
