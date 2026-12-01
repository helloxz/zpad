//go:build !windows

package datadir

// installedAt reports an installed app on the platforms without the
// Windows installer's entry: an app bundle, a deb or rpm, and the copy
// install.sh makes are all installations, and none keeps its data beside
// the executable. Only Windows reads the entry that tells a portable copy
// apart.
func installedAt(string) (bool, error) { return true, nil }
