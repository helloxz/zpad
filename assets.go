package main

import _ "embed"

// appIconPNG is the icon the About dialog shows. mygo build reads the same
// PNG to make the app's own icon, and resourcesExclude in mygo.json keeps it
// out of the app's resources, so the binary carries it instead of a file
// beside the app.
//
//go:embed resources/icon.png
var appIconPNG []byte

// appIconWindowPNG is the smaller copy Linux gives the window itself
// (Window.SetIcon), which the taskbar and the title bar of a window manager
// that draws one take it from. 256 pixels fill every size those ask for;
// the 1024 pixel appIconPNG would be written to _NET_WM_ICON whole, which
// costs 4 MB. resourcesExclude in mygo.json keeps it out of the app's
// resources, as with appIconPNG.
//
//go:embed resources/icon-window.png
var appIconWindowPNG []byte
