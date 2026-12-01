//go:build windows

package datadir

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// installedAt reports whether the installer put ZPad in exeDir. The
// installer writes the entry of settings > apps, and its InstallLocation
// names the folder; a portable copy has no entry, and a copy moved away
// or made from an installed one names another folder.
//
// An entry that cannot be read, or that names no folder, counts as an
// installation: the data of an install stays where an uninstall leaves
// it, in the user data folder. Only a missing entry, or one installed
// elsewhere, makes this a portable copy.
func installedAt(exeDir string) (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, uninstallKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer k.Close()

	loc, _, err := k.GetStringValue("InstallLocation")
	if errors.Is(err, registry.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if loc == "" {
		return true, nil
	}
	return sameDir(loc, exeDir), nil
}
