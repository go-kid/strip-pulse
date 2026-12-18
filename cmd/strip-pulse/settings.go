package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	settingsWidth  = 820
	settingsHeight = 520
	settingsMinW   = 680
	settingsMinH   = 420
)

var (
	// autostart is shared by all settings-window instances. It is initialised
	// from the OS only after the application is ready.
	autostart = ui.NewSignal(false)

	// Function variables make the checkbox reaction testable without starting
	// the real MyGo app. Production uses MyGo's native login-item API.
	readOpenAtLogin  = func() bool { return mygo.App.OpenAtLogin() }
	writeOpenAtLogin = func(enabled bool) error { return mygo.App.SetOpenAtLogin(enabled) }

	settingsWindow *mygo.Window
)

// openSettings shows the single independent settings window, or focuses the
// existing one. The window is centred on the primary display, not on the strip.
func openSettings() {
	if settingsWindow != nil {
		settingsWindow.Show()
		settingsWindow.Focus()
		return
	}
	autostart.Set(readOpenAtLogin())

	display := mygo.Screen.PrimaryDisplay()
	area := display.WorkArea
	x := area.X + (area.Width-settingsWidth)/2
	y := area.Y + (area.Height-settingsHeight)/2
	if x < area.X {
		x = area.X
	}
	if y < area.Y {
		y = area.Y
	}
	pos := mygo.Point{X: x, Y: y}
	opts := mygo.WindowOptions{
		Title:           "Strip Pulse — 设置",
		Width:           settingsWidth,
		Height:          settingsHeight,
		MinWidth:        settingsMinW,
		MinHeight:       settingsMinH,
		Position:        &pos,
		BackgroundColor: "#080d12",
	}
	var win *mygo.Window
	opts.Content = ui.View(func() {
		settingsView(autostart, func() {
			if win != nil {
				win.Close()
			}
		})
	})
	win = mygo.NewWindow(opts)
	settingsWindow = win
	win.OnClosed(func() {
		if settingsWindow == win {
			settingsWindow = nil
		}
		log.Printf("settings window closed")
	})
	log.Printf("settings window opened at %d,%d %dx%d (open-at-login=%v)", x, y, settingsWidth, settingsHeight, autostart.Peek())
}

func statusText(enabled bool) string {
	if enabled {
		return "已保存。下次登录 Windows 后会自动启动 Strip Pulse。"
	}
	return "已保存。开机自启已关闭。"
}

// settingsView is the settings window's entire native UI. The left side is
// the section menu; only "通用" exists in this version. The right side holds
// that section's settings.
func settingsView(auto *ui.Signal[bool], closeWindow func()) {
	feedback := ui.NewSignal("")
	lastApplied := auto.Peek()

	ui.Watch(auto.Get, func(enabled, _ bool) {
		if enabled == lastApplied {
			return
		}
		if err := writeOpenAtLogin(enabled); err != nil {
			log.Printf("settings: SetOpenAtLogin(%v): %v", enabled, err)
			feedback.Set("修改失败：" + err.Error())
			auto.Set(lastApplied)
			return
		}
		lastApplied = enabled
		feedback.Set(statusText(enabled))
		log.Printf("settings: open at login set to %v", enabled)
	})

	ui.Shortcut(0, ui.KeyEscape, closeWindow)

	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colBg), s.Font("Microsoft YaHei UI, Segoe UI")).Children(func() {
		// Left navigation
		ui.Column().Style(s.Width(216), s.Height(s.Fill), s.Padding(24, 16, 22, 18), s.Background(colCard), s.BorderWidth(0, 1, 0, 0), s.BorderColor(colBorder), s.Gap(0)).Children(func() {
			ui.Text("STRIP PULSE").Style(numFont, s.FontSize(14), s.FontWeight(s.Bold), s.LetterSpacing(2.2), s.TextColor(colText), s.NoWrap(true))
			ui.Text("设置").Style(s.FontSize(29), s.FontWeight(s.Medium), s.Margin(26, 0, 0, 0), s.TextColor(colText), s.NoWrap(true))

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(11, 12), s.Margin(20, 0, 0, 0), s.Radius(10), s.Background(s.Hex("#132019")), s.BorderWidth(1), s.BorderColor(s.Hex("#304b2c"))).Children(func() {
				ui.Box().Style(s.Width(3), s.Height(18), s.Radius(2), s.Background(colLime))
				ui.Text("通用").Style(s.FontSize(15), s.FontWeight(s.Medium), s.TextColor(colText), s.NoWrap(true))
			})

			ui.Spacer()
			ui.Text("Strip Pulse "+version).Style(monoFont, s.FontSize(9), s.LetterSpacing(1.1), s.TextColor(colFaint), s.NoWrap(true))
		})

		// Right content: General
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Padding(38, 44, 28, 44), s.Background(colBg), s.Gap(0)).Children(func() {
			ui.Text("通用").Style(s.FontSize(30), s.FontWeight(s.Medium), s.LetterSpacing(0.8), s.TextColor(colText), s.NoWrap(true))
			ui.Text("管理 Strip Pulse 的启动与基础行为。").Style(s.FontSize(13), s.TextColor(colMuted), s.Margin(7, 0, 0, 0), s.NoWrap(true))

			ui.Column().Style(s.Width(s.Fill), s.Margin(28, 0, 0, 0), s.Padding(24, 26), s.Radius(18), s.Background(colCard), s.BorderWidth(1), s.BorderColor(colBorder), s.Gap(12)).Children(func() {
				ui.Checkbox(auto, "开机自启").Style(s.FontSize(18), s.FontWeight(s.Medium), s.TextColor(colText))
				ui.Text("登录 Windows 后自动启动 Strip Pulse。").Style(s.FontSize(13), s.TextColor(colMuted), s.Padding(0, 0, 0, 30), s.NoWrap(true))
			})

			ui.Text(feedback).Style(s.FontSize(13), s.TextColor(colAmber), s.Margin(16, 0, 0, 0))
			ui.Spacer()
			ui.Text("更改会立即保存并生效，无需重启。").Style(s.FontSize(12), s.TextColor(colFaint), s.LetterSpacing(0.4), s.NoWrap(true))
		})
	})
}
