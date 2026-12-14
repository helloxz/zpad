package recent

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestStoreTouchDedupAndLimit(t *testing.T) {
	dir := t.TempDir()
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Count() != 0 {
		t.Fatalf("empty store count = %d, want 0", s.Count())
	}

	for i := 1; i <= MaxWorkspaces+5; i++ {
		p := filepath.Join(dir, fmt.Sprintf("proj-%02d", i))
		if err := s.Touch(p); err != nil {
			t.Fatal(err)
		}
	}
	if s.Count() != MaxWorkspaces {
		t.Fatalf("count = %d, want %d", s.Count(), MaxWorkspaces)
	}
	newest := filepath.Join(dir, fmt.Sprintf("proj-%02d", MaxWorkspaces+5))
	oldestKept := filepath.Join(dir, "proj-06")
	paths := s.Paths()
	if paths[0] != newest || paths[len(paths)-1] != oldestKept {
		t.Fatalf("got first=%q last=%q, want first=%q last=%q", paths[0], paths[len(paths)-1], newest, oldestKept)
	}

	// Touching an existing path moves it to the top without increasing count.
	revisit := filepath.Join(dir, "proj-10")
	if err := s.Touch(revisit + string(filepath.Separator)); err != nil {
		t.Fatal(err)
	}
	if s.Count() != MaxWorkspaces {
		t.Fatalf("count after revisit = %d, want %d", s.Count(), MaxWorkspaces)
	}
	if got := s.Paths()[0]; got != revisit {
		t.Fatalf("top path = %q, want %q", got, revisit)
	}

	// Reload from disk and verify persistence.
	reloaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(reloaded.Paths(), s.Paths()) {
		t.Fatalf("reloaded %q != saved %q", reloaded.Paths(), s.Paths())
	}
}

func TestStoreRemoveClearAndRename(t *testing.T) {
	dir := t.TempDir()
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(dir, "alpha")
	b := filepath.Join(dir, "alpha", "sub")
	c := filepath.Join(dir, "beta")
	for _, p := range []string{a, b, c} {
		if err := s.Touch(p); err != nil {
			t.Fatal(err)
		}
	}

	// Rename parent folder updates both exact match and nested child.
	renamed := filepath.Join(dir, "alpha-new")
	if err := s.Rename(a, renamed); err != nil {
		t.Fatal(err)
	}
	want := []string{c, filepath.Join(renamed, "sub"), renamed}
	if !slices.Equal(s.Paths(), want) {
		t.Fatalf("after rename got %q, want %q", s.Paths(), want)
	}

	// Remove one item.
	if err := s.Remove(filepath.Join(renamed, "sub")); err != nil {
		t.Fatal(err)
	}
	want = []string{c, renamed}
	if !slices.Equal(s.Paths(), want) {
		t.Fatalf("after remove got %q, want %q", s.Paths(), want)
	}

	// Clear all items and verify reload is empty.
	if err := s.Clear(); err != nil {
		t.Fatal(err)
	}
	if s.Count() != 0 {
		t.Fatalf("after clear count = %d, want 0", s.Count())
	}
	reloaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Count() != 0 {
		t.Fatalf("reloaded after clear count = %d, want 0", reloaded.Count())
	}
}

func TestStoreCorruptFileBackedUp(t *testing.T) {
	dir := t.TempDir()
	raw := []byte("{not valid json")
	if err := os.WriteFile(filepath.Join(dir, FileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatalf("corrupt file should not error: %v", err)
	}
	if s.Count() != 0 {
		t.Fatalf("count = %d, want 0", s.Count())
	}
	bak, err := os.ReadFile(filepath.Join(dir, FileName+".bak"))
	if err != nil {
		t.Fatalf("expected backup file: %v", err)
	}
	if string(bak) != string(raw) {
		t.Fatalf("backup = %q, want %q", string(bak), string(raw))
	}
}

func TestFilterAndShortPath(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "Users", "alice")
	p1 := filepath.Join(home, "Projects", "zpad")
	p2 := filepath.Join(string(filepath.Separator), "opt", "data")

	if got := ShortPath(p1, home); got != filepath.Join("~", "Projects", "zpad") {
		t.Fatalf("ShortPath(%q) = %q", p1, got)
	}
	if got := ShortPath(home, home); got != "~" {
		t.Fatalf("ShortPath(home) = %q, want ~", got)
	}
	if got := ShortPath(p2, home); got != p2 {
		t.Fatalf("ShortPath(%q) = %q, want unchanged", p2, got)
	}
	// Sibling prefix "/Users/alice2" must not match "/Users/alice".
	sibling := filepath.Join(string(filepath.Separator), "Users", "alice2", "work")
	if got := ShortPath(sibling, home); got != sibling {
		t.Fatalf("ShortPath(sibling) = %q, want unchanged", got)
	}

	s := &Store{paths: []string{p1, p2}}
	if got := s.Filter("ZPAD", home); !slices.Equal(got, []string{p1}) {
		t.Fatalf("Filter(ZPAD) = %q, want [%q]", got, p1)
	}
	if got := s.Filter(filepath.Join("~", "projects"), home); !slices.Equal(got, []string{p1}) {
		t.Fatalf("Filter(~/projects) = %q, want [%q]", got, p1)
	}
	if got := s.Filter("", home); !slices.Equal(got, []string{p1, p2}) {
		t.Fatalf("Filter(empty) = %q, want all", got)
	}
}

func TestSamePathCaseSensitivity(t *testing.T) {
	if !samePathFor("darwin", "/Users/Alice/ZPad", "/users/alice/zpad") {
		t.Fatal("darwin should compare paths case-insensitively")
	}
	if !samePathFor("windows", `C:\Users\Alice\ZPad`, `c:\users\alice\zpad`) {
		t.Fatal("windows should compare paths case-insensitively")
	}
	if samePathFor("linux", "/home/Alice/ZPad", "/home/alice/zpad") {
		t.Fatal("linux should compare paths case-sensitively")
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		s := &Store{}
		_ = s.Touch("/tmp/MyProj")
		_ = s.Touch("/tmp/myproj")
		if s.Count() != 1 || s.Paths()[0] != filepath.Clean("/tmp/myproj") {
			t.Fatalf("case-insensitive dedup failed: %q", s.Paths())
		}
	}
}

func TestFilesStoreLimitAndRemoveWithin(t *testing.T) {
	dir := t.TempDir()
	s, err := LoadFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= MaxFiles+10; i++ {
		p := filepath.Join(dir, fmt.Sprintf("file-%02d.txt", i))
		if err := s.Touch(p); err != nil {
			t.Fatal(err)
		}
	}
	if s.Count() != MaxFiles {
		t.Fatalf("files count = %d, want %d", s.Count(), MaxFiles)
	}
	reloaded, err := LoadFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(reloaded.Paths(), s.Paths()) {
		t.Fatalf("reloaded files mismatch: got %d entries", reloaded.Count())
	}

	// RemoveWithin removes both exact file and files under a deleted folder.
	sub := filepath.Join(dir, "folder")
	f1 := filepath.Join(sub, "a.txt")
	f2 := filepath.Join(sub, "nested", "b.txt")
	keep := filepath.Join(dir, "keep.txt")
	for _, p := range []string{keep, f1, f2} {
		if err := s.Touch(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RemoveWithin(sub); err != nil {
		t.Fatal(err)
	}
	for _, p := range s.Paths() {
		if p == f1 || p == f2 {
			t.Fatalf("RemoveWithin left %q behind", p)
		}
	}
	if s.Paths()[0] != keep {
		t.Fatalf("top entry = %q, want %q", s.Paths()[0], keep)
	}
}
