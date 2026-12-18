package main

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTrayMenuHasSettingsAndQuit(t *testing.T) {
	var gotSettings, gotQuit bool
	menu := newTrayMenu(func() { gotSettings = true }, func() { gotQuit = true })
	items := menu.Items()
	if len(items) != 2 {
		t.Fatalf("tray menu has %d items, want 2", len(items))
	}
	if items[0].Label != "设置" || items[1].Label != "退出" {
		t.Fatalf("tray menu labels = %q, %q; want 设置, 退出", items[0].Label, items[1].Label)
	}
	items[0].Click(items[0], nil)
	items[1].Click(items[1], nil)
	if !gotSettings || !gotQuit {
		t.Fatalf("tray callbacks: settings=%v quit=%v", gotSettings, gotQuit)
	}
}

func TestTrayIconIsAValidTemplatePNG(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(trayIconPNG))
	if err != nil {
		t.Fatalf("decode tray icon: %v", err)
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
		t.Fatalf("tray icon is %dx%d, want 64x64", img.Bounds().Dx(), img.Bounds().Dy())
	}
	opaque := 0
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a > 0 {
				opaque++
				if r != 0 || g != 0 || b != 0 {
					t.Fatalf("tray icon pixel at %d,%d is not black", x, y)
				}
			}
		}
	}
	if opaque == 0 || opaque == 64*64 {
		t.Fatalf("tray icon opaque pixels = %d, want a visible glyph on transparency", opaque)
	}
}

func TestSettingsViewAutostartCheckbox(t *testing.T) {
	oldWrite := writeOpenAtLogin
	defer func() { writeOpenAtLogin = oldWrite }()

	calls := []bool{}
	writeOpenAtLogin = func(enabled bool) error {
		calls = append(calls, enabled)
		return nil
	}
	auto := ui.NewSignal(false)
	tt := ui.NewTester(func() { settingsView(auto, func() {}) }, settingsWidth, settingsHeight)
	defer tt.Close()

	for _, want := range []string{"设置", "通用", "开机自启", "登录 Windows 后自动启动 Strip Pulse。"} {
		if !tt.HasText(want) {
			t.Errorf("settings view is missing %q", want)
		}
	}
	if tt.Checked("开机自启") {
		t.Fatal("autostart starts checked, want unchecked")
	}
	if err := tt.Click("开机自启"); err != nil {
		t.Fatal(err)
	}
	if !auto.Peek() || !tt.Checked("开机自启") {
		t.Fatalf("autostart did not switch on: state=%v checked=%v", auto.Peek(), tt.Checked("开机自启"))
	}
	if len(calls) != 1 || !calls[0] {
		t.Fatalf("SetOpenAtLogin calls = %v, want [true]", calls)
	}
	if !tt.HasText(statusText(true)) {
		t.Errorf("missing success status %q", statusText(true))
	}
	if out := os.Getenv("STRIP_PULSE_SETTINGS_SHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	if err := tt.Click("开机自启"); err != nil {
		t.Fatal(err)
	}
	if auto.Peek() || tt.Checked("开机自启") {
		t.Fatalf("autostart did not switch off: state=%v checked=%v", auto.Peek(), tt.Checked("开机自启"))
	}
	if len(calls) != 2 || calls[1] {
		t.Fatalf("SetOpenAtLogin calls = %v, want [true false]", calls)
	}
	if !tt.HasText(statusText(false)) {
		t.Errorf("missing success status %q", statusText(false))
	}
}

func TestSettingsViewRevertsWhenAutostartFails(t *testing.T) {
	oldWrite := writeOpenAtLogin
	defer func() { writeOpenAtLogin = oldWrite }()
	writeOpenAtLogin = func(bool) error { return errors.New("access denied") }

	auto := ui.NewSignal(false)
	tt := ui.NewTester(func() { settingsView(auto, func() {}) }, settingsWidth, settingsHeight)
	defer tt.Close()
	if err := tt.Click("开机自启"); err != nil {
		t.Fatal(err)
	}
	if auto.Peek() || tt.Checked("开机自启") {
		t.Fatalf("failed write did not revert checkbox: state=%v checked=%v", auto.Peek(), tt.Checked("开机自启"))
	}
	if !tt.HasText("修改失败：access denied") {
		t.Fatalf("missing error message, texts=%q", tt.Texts())
	}
}
