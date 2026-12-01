// Package datadir chooses where ZPad keeps the data it writes: settings,
// the session, drafts, snippets, statistics and the log.
//
// On Windows, a copy that the installer did not put there keeps its data
// beside the executable, in zpad-data, so that the folder travels with
// it: on a USB stick the settings go too, and deleting the folder leaves
// nothing behind. An installed copy, the other platforms and development
// builds keep mygo's user data folder.
package datadir

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// dirName is the folder a portable ZPad keeps its data in. It names
	// the app because a text editor often runs from a folder that already
	// has a data folder of its own, and that one is not ours.
	dirName = "zpad-data"

	// envDir names the variable that chooses the folder, for a user who
	// wants it somewhere else. It wins over the choice below on every
	// platform.
	envDir = "ZPAD_DATA_DIR"

	// uninstallKey is the entry the Windows installer writes for ZPad, and
	// the one settings > apps lists. Its InstallLocation names the folder
	// the app was installed into.
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\com.xiaoz.zpad`
)

// Resolve returns the folder to keep ZPad's data in, or "" for mygo's
// user data folder (mygo.App.Path(mygo.PathUserData)).
//
// The note says why a folder was chosen or why one was refused, for the
// log once it is open; it is empty when the user data folder is used as
// it always was.
//
// dev keeps the user data folder: its executable is a temporary file, not
// a folder the user keeps.
func Resolve(dev bool) (dir, note string) {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	return resolver{
		exeDir:    exeDir,
		dev:       dev,
		env:       strings.TrimSpace(os.Getenv(envDir)),
		installed: installedAt,
		probe:     writable,
	}.resolve()
}

// resolver is the decision Resolve makes, with what it reads and the two
// filesystem questions passed in, so that it can be tested anywhere.
type resolver struct {
	exeDir string
	dev    bool
	env    string
	// installed reports whether exeDir is the folder the installer wrote.
	installed func(exeDir string) (bool, error)
	probe     func(dir string) bool
}

func (r resolver) resolve() (dir, note string) {
	// An explicit folder is the user's answer, even in development and on
	// a platform that keeps data elsewhere; if it cannot be written, the
	// user data folder is the safe place, not the portable one.
	if r.env != "" {
		p, err := filepath.Abs(r.env)
		if err != nil {
			return "", fmt.Sprintf("%s: %v; using the user data folder", envDir, err)
		}
		if !r.probe(p) {
			return "", fmt.Sprintf("%s: %s is not writable; using the user data folder", envDir, p)
		}
		return p, fmt.Sprintf("%s: keeping data in %s", envDir, p)
	}

	if r.dev || r.exeDir == "" {
		return "", ""
	}

	installed, err := r.installed(r.exeDir)
	if err != nil {
		// Not knowing is no reason to move an installation's data.
		return "", fmt.Sprintf("portable check: %v; using the user data folder", err)
	}
	if installed {
		return "", ""
	}

	dir = filepath.Join(r.exeDir, dirName)
	if !r.probe(dir) {
		return "", fmt.Sprintf("portable: %s is not writable; using the user data folder", dir)
	}
	return dir, fmt.Sprintf("portable: keeping data in %s", dir)
}

// writable reports whether ZPad can create its data in dir, making the
// folder when needed. The probe shows a folder that refuses a create, as
// a USB stick with its switch on, an install under Program Files, or a
// folder Windows protects; a folder that lists as writable may still
// refuse one.
func writable(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".zpad-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

// sameDir reports whether a and b name the same directory. Stat and
// SameFile see through a trailing separator, a different case and, on
// Windows, a short (8.3) name; comparing the cleaned paths is only the
// fallback for a folder that is gone, where nothing is the same anyway.
func sameDir(a, b string) bool {
	if ai, err := os.Stat(a); err == nil {
		if bi, err := os.Stat(b); err == nil {
			return os.SameFile(ai, bi)
		}
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
