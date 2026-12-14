package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTreeListsDirsFirstAndSkipsNoise(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "b.txt"))
	mustWrite(t, filepath.Join(root, "a.txt"))
	mustWrite(t, filepath.Join(root, ".hidden"))
	mustWrite(t, filepath.Join(root, ".DS_Store"))
	mustWrite(t, filepath.Join(root, ".git", "config"))
	mustWrite(t, filepath.Join(root, "node_modules", "x.js"))
	if err := os.Mkdir(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(root, "src", "main.go"))

	tr := New(root, false)
	roots := tr.Roots()
	want := []string{filepath.Join(root, "src"), filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")}
	if len(roots) != len(want) {
		t.Fatalf("roots %v, want %v", roots, want)
	}
	for i := range want {
		if roots[i] != want[i] {
			t.Fatalf("roots %v, want %v", roots, want)
		}
	}
	if got := tr.Children(filepath.Join(root, "src")); len(got) != 1 || filepath.Base(got[0]) != "main.go" {
		t.Fatalf("src children %v", got)
	}
	if got := tr.Children(filepath.Join(root, "a.txt")); got != nil {
		t.Fatalf("file children %v, want nil", got)
	}
}

func TestTreeSortsNamesByNumberValue(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"10月", "11月", "3月", "4月", "7月", "8月", "9月", "1月", "2月", "12月"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(t, filepath.Join(root, "file10.txt"))
	mustWrite(t, filepath.Join(root, "file2.txt"))

	tr := New(root, false)
	var got []string
	for _, p := range tr.Roots() {
		got = append(got, filepath.Base(p))
	}
	want := []string{
		"1月", "2月", "3月", "4月", "7月", "8月", "9月", "10月", "11月", "12月",
		"file2.txt", "file10.txt",
	}
	if len(got) != len(want) {
		t.Fatalf("roots %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("roots %q, want %q", got, want)
		}
	}
}

func TestShowHidden(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, ".env"))
	mustWrite(t, filepath.Join(root, "visible.txt"))

	tr := New(root, false)
	if len(tr.Roots()) != 1 {
		t.Fatalf("hidden file shown: %v", tr.Roots())
	}
	tr.SetShowHidden(true)
	roots := tr.Roots()
	if len(roots) != 2 {
		t.Fatalf("roots %v, want 2 entries", roots)
	}
	// .git and node_modules stay hidden even with dotfiles on.
	mustWrite(t, filepath.Join(root, ".git", "config"))
	tr.Refresh()
	for _, p := range tr.Roots() {
		if filepath.Base(p) == ".git" {
			t.Fatal(".git should never be listed")
		}
	}
}

func TestReadDirsAndApply(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	closed := filepath.Join(root, "closed")
	mustWrite(t, filepath.Join(root, "a.txt"))
	mustWrite(t, filepath.Join(sub, "in.txt"))
	mustWrite(t, filepath.Join(closed, "old.txt"))

	tr := New(root, false)
	_ = tr.Roots()
	_ = tr.Children(sub)
	_ = tr.Children(closed)

	// Unchanged root + open dir reports no change, while evicting collapsed
	// cached directories so they read fresh when opened later.
	snaps := ReadDirs([]string{root, sub}, false)
	if tr.Apply(snaps) {
		t.Fatal("Apply reported change when nothing changed on disk")
	}

	// External addition inside the evicted collapsed folder is seen on demand.
	mustWrite(t, filepath.Join(closed, "new.txt"))
	if got := tr.Children(closed); len(got) != 2 {
		t.Fatalf("collapsed folder children %v, want 2 fresh entries", got)
	}

	// External addition at root and inside an open folder triggers change.
	mustWrite(t, filepath.Join(root, "b.txt"))
	mustWrite(t, filepath.Join(sub, "more.txt"))
	snaps = ReadDirs([]string{root, sub}, false)
	if !tr.Apply(snaps) {
		t.Fatal("Apply did not report external additions")
	}
	if len(tr.Roots()) != 4 {
		t.Fatalf("roots %v, want 4 entries", tr.Roots())
	}
	if len(tr.Children(sub)) != 2 {
		t.Fatalf("sub children %v, want 2 entries", tr.Children(sub))
	}

	// Replacing a file with a directory of the same name flips IsDir.
	swap := filepath.Join(root, "b.txt")
	if err := os.Remove(swap); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(swap, 0o755); err != nil {
		t.Fatal(err)
	}
	snaps = ReadDirs([]string{root, sub}, false)
	if !tr.Apply(snaps) {
		t.Fatal("Apply did not report file-to-dir replacement")
	}
	if !tr.IsDir(swap) {
		t.Fatalf("IsDir(%q) = false, want true", swap)
	}

	// Deleting an open subfolder marks its snapshot non-existent.
	if err := os.RemoveAll(sub); err != nil {
		t.Fatal(err)
	}
	snaps = ReadDirs([]string{root, sub}, false)
	if snaps[sub].Exist {
		t.Fatal("deleted subdir snapshot reported Exist=true")
	}
	if !tr.Apply(snaps) {
		t.Fatal("Apply did not report deleted subdir")
	}
}

func mustWrite(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
