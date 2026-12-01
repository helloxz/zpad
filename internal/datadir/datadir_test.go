package datadir

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	exeDir := t.TempDir()
	chosen := filepath.Join(t.TempDir(), "chosen")
	canWrite := func(string) bool { return true }
	cannotWrite := func(string) bool { return false }
	isInstalled := func(v bool) func(string) (bool, error) {
		return func(string) (bool, error) { return v, nil }
	}

	tests := []struct {
		name string
		r    resolver
		want string
		note string // a substring, "" when the note must be empty
	}{
		{
			name: "installed",
			r:    resolver{exeDir: exeDir, installed: isInstalled(true), probe: canWrite},
			want: "",
		},
		{
			name: "portable",
			r:    resolver{exeDir: exeDir, installed: isInstalled(false), probe: canWrite},
			want: filepath.Join(exeDir, dirName),
			note: "portable: keeping data in",
		},
		{
			name: "portable folder is not writable",
			r:    resolver{exeDir: exeDir, installed: isInstalled(false), probe: cannotWrite},
			want: "",
			note: "not writable",
		},
		{
			name: "unreadable install entry",
			r: resolver{
				exeDir:    exeDir,
				installed: func(string) (bool, error) { return false, errors.New("access denied") },
				probe:     canWrite,
			},
			want: "",
			note: "access denied",
		},
		{
			name: "development",
			r: resolver{
				exeDir:    exeDir,
				dev:       true,
				installed: func(string) (bool, error) { t.Fatal("development asked about an install"); return false, nil },
				probe:     canWrite,
			},
			want: "",
		},
		{
			name: "no executable",
			r: resolver{
				installed: func(string) (bool, error) { t.Fatal("no executable asked about an install"); return false, nil },
				probe:     canWrite,
			},
			want: "",
		},
		{
			name: "chosen folder",
			r:    resolver{exeDir: exeDir, dev: true, env: chosen, installed: isInstalled(true), probe: canWrite},
			want: filepath.Clean(chosen),
			note: envDir + ": keeping data in",
		},
		{
			name: "chosen folder is not writable",
			r:    resolver{exeDir: exeDir, env: chosen, installed: isInstalled(true), probe: cannotWrite},
			want: "",
			note: "not writable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, note := tt.r.resolve()
			if got != tt.want {
				t.Errorf("dir = %q, want %q", got, tt.want)
			}
			if tt.note == "" && note != "" {
				t.Errorf("note = %q, want none", note)
			}
			if tt.note != "" && !strings.Contains(note, tt.note) {
				t.Errorf("note = %q, want it to name %q", note, tt.note)
			}
		})
	}
}

func TestWritable(t *testing.T) {
	dir := filepath.Join(t.TempDir(), dirName)
	if !writable(dir) {
		t.Fatal("a folder the test may write in was refused")
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("writable did not make %s: %v", dir, err)
	}

	// Windows access is checked through ACLs, which chmod does not touch:
	// the read-only folder is a Unix test.
	if runtime.GOOS == "windows" {
		return
	}
	ro := filepath.Join(t.TempDir(), "read-only")
	if err := os.Mkdir(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(ro, 0o700) })
	// A user who overrides the mode, as root does, would make the folder
	// writable whatever its mode says; there is nothing to test then.
	if f, err := os.CreateTemp(ro, "probe-*"); err == nil {
		name := f.Name()
		f.Close()
		os.Remove(name)
		t.Skip("the test may write in a read-only folder")
	}
	if writable(ro) {
		t.Error("a read-only folder was accepted")
	}
}

func TestSameDir(t *testing.T) {
	dir := t.TempDir()
	if !sameDir(dir, dir+string(filepath.Separator)) {
		t.Error("a trailing separator made the folder another")
	}
	if !sameDir(dir, filepath.Join(dir, ".")) {
		t.Error("a dot made the folder another")
	}
	if sameDir(dir, t.TempDir()) {
		t.Error("two folders are one")
	}
	if sameDir(dir, filepath.Join(dir, "missing")) {
		t.Error("a missing folder is the one beside it")
	}
}
