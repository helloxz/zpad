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
	// FileName is the workspaces file in the user data directory.
	FileName = "recent-workspaces.json"
	// FilesFileName is the recent files list in the user data directory.
	FilesFileName = "recent-files.json"
	// Version is the format the store writes.
	Version = 1
	// MaxWorkspaces is the maximum number of recent workspaces kept.
	MaxWorkspaces = 20
	// MaxFiles is the maximum number of recent files kept.
	MaxFiles = 50
)

type workspacesFileFormat struct {
	Version    int      `json:"version"`
	Workspaces []string `json:"workspaces"`
}

type filesFileFormat struct {
	Version int      `json:"version"`
	Files   []string `json:"files"`
}

// Store holds a bounded list of recently opened paths and the file they are
// saved in. Methods are intended for the UI thread, matching settings and
// snippets.
type Store struct {
	dir      string
	fileName string
	max      int
	isFiles  bool
	paths    []string
	onDisk   bool
}

// Load reads dir/recent-workspaces.json. A missing file returns an empty
// store; a corrupt file is backed up as recent-workspaces.json.bak and an
// empty store is returned.
func Load(dir string) (*Store, error) {
	return loadStore(dir, FileName, MaxWorkspaces, false)
}

// LoadFiles reads dir/recent-files.json with a cap of MaxFiles entries.
// A missing file returns an empty store; a corrupt file is backed up as
// recent-files.json.bak and an empty store is returned.
func LoadFiles(dir string) (*Store, error) {
	return loadStore(dir, FilesFileName, MaxFiles, true)
}

func loadStore(dir, fileName string, maxItems int, isFiles bool) (*Store, error) {
	s := &Store{
		dir:      dir,
		fileName: fileName,
		max:      maxItems,
		isFiles:  isFiles,
	}
	if dir == "" {
		return s, nil
	}
	path := filepath.Join(dir, fileName)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	var raw []string
	if isFiles {
		var f filesFileFormat
		if err := json.Unmarshal(data, &f); err != nil {
			_ = os.WriteFile(path+".bak", data, 0o600)
			return s, nil
		}
		raw = f.Files
	} else {
		var f workspacesFileFormat
		if err := json.Unmarshal(data, &f); err != nil {
			_ = os.WriteFile(path+".bak", data, 0o600)
			return s, nil
		}
		raw = f.Workspaces
	}
	s.paths = normalizeList(raw, s.limit())
	s.onDisk = true
	return s, nil
}

func (s *Store) limit() int {
	if s.max > 0 {
		return s.max
	}
	return MaxWorkspaces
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

// Touch records path as the most recently opened entry, deduplicating
// existing entries and enforcing the store's maximum count.
func (s *Store) Touch(path string) error {
	clean := cleanPath(path)
	if clean == "" {
		return nil
	}
	if len(s.paths) > 0 && s.paths[0] == clean && s.onDisk {
		return nil
	}
	limit := s.limit()
	next := make([]string, 0, min(len(s.paths)+1, limit))
	next = append(next, clean)
	for _, existing := range s.paths {
		if len(next) >= limit {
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

// RemoveWithin deletes any recorded entry equal to or nested inside dir.
func (s *Store) RemoveWithin(dir string) error {
	clean := cleanPath(dir)
	if clean == "" || len(s.paths) == 0 {
		return nil
	}
	next := make([]string, 0, len(s.paths))
	removed := false
	for _, existing := range s.paths {
		if _, ok := relWithin(existing, clean); ok {
			removed = true
			continue
		}
		next = append(next, existing)
	}
	if !removed {
		return nil
	}
	s.paths = next
	return s.save()
}

// Clear forgets all recent entries.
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
	s.paths = normalizeList(updated, s.limit())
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

func normalizeList(raw []string, limit int) []string {
	if limit <= 0 {
		limit = MaxWorkspaces
	}
	out := make([]string, 0, min(len(raw), limit))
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
		if len(out) >= limit {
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
	fileName := s.fileName
	if fileName == "" {
		fileName = FileName
	}
	list := s.paths
	if list == nil {
		list = []string{}
	}
	var (
		data []byte
		err  error
	)
	if s.isFiles {
		data, err = json.MarshalIndent(filesFileFormat{
			Version: Version,
			Files:   list,
		}, "", "  ")
	} else {
		data, err = json.MarshalIndent(workspacesFileFormat{
			Version:    Version,
			Workspaces: list,
		}, "", "  ")
	}
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := atomicfile.Write(s.dir, fileName, data); err != nil {
		return err
	}
	s.onDisk = true
	return nil
}
