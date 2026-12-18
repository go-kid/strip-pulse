package main

import (
	"log"

	"github.com/egoist/mygo"
)

var tray *mygo.Tray

// newTrayMenu is separated from the tray itself so its labels and callbacks can
// be tested headlessly.
func newTrayMenu(onSettings, onQuit func()) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{ID: "settings", Label: "设置", Click: func(*mygo.MenuItem, *mygo.Window) { onSettings() }},
		{ID: "quit", Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { onQuit() }},
	})
}

// setupTray adds the notification-area icon and its two-item menu.
func setupTray() {
	if tray != nil {
		return
	}
	menu := newTrayMenu(openSettings, mygo.App.Quit)
	t, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "strip-pulse",
		Icon:           trayIconPNG,
		IconIsTemplate: true,
		ToolTip:        "Strip Pulse",
		Menu:           menu,
	})
	if err != nil {
		log.Printf("tray unavailable: %v", err)
		return
	}
	tray = t
	b := t.Bounds()
	log.Printf("tray ready visible=%v bounds=%d,%d %dx%d menu=%d items", t.Visible(), b.X, b.Y, b.Width, b.Height, len(menu.Items()))
	for _, item := range menu.Items() {
		log.Printf("tray menu item: %q", item.Label)
	}
}
