package main

import _ "embed"

// trayIconPNG is a 64×64 transparent, monochrome pulse-display icon.
// IconIsTemplate lets Windows and macOS tint it for the current taskbar/menu bar.
//
//go:embed assets/tray.png
var trayIconPNG []byte
