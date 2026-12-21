package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/go-kid/strip-pulse/internal/dshclient"
	"github.com/go-kid/strip-pulse/internal/pulse"
)

func saveWakeShot(t *testing.T, tt *ui.Tester, dir, name string) {
	if dir == "" {
		return
	}
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestWakeBubbleAndNeonChartOnlyWhenAwake(t *testing.T) {
	dsh := newDSHUI()
	snapshot := pulse.NewSampler().Snapshot()
	snapshot.HistoryLen = len(snapshot.CPUHistory)
	for i := range snapshot.CPUHistory {
		snapshot.CPUHistory[i] = float32(22 + (i*7)%38)
		snapshot.GPUHistory[i] = float32(14 + (i*5)%30)
	}
	state := ui.NewSignal(snapshot)
	tt := ui.NewTester(func() { view(state, dsh) }, 2194, 629)
	defer tt.Close()
	dir := os.Getenv("STRIP_PULSE_WAKE_SHOT_DIR")
	saveWakeShot(t, tt, dir, "normal.png")
	if tt.HasText("语音唤醒") {
		t.Fatalf("wake bubble visible before listening; texts=%q", tt.Texts())
	}

	dsh.wake.Set(dshclient.VoiceWake{State: "listening", Level: 0.25})
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("语音唤醒 · 监听中") {
		t.Fatalf("listening bubble missing; texts=%q", tt.Texts())
	}
	if !tt.HasText("负载曲线") || tt.HasText("声纹脉冲") {
		t.Fatalf("listening must not replace the load chart; texts=%q", tt.Texts())
	}
	saveWakeShot(t, tt, dir, "listening.png")

	dsh.wake.Set(dshclient.VoiceWake{State: "awake", Level: 0.78})
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("声纹脉冲") || !tt.HasText("AI VOICE WAKE · LIVE") {
		t.Fatalf("awake chart title missing; texts=%q", tt.Texts())
	}
	if !tt.HasText("大肥鱼 · 已唤醒") || !tt.HasText("语音唤醒 · 已唤醒") {
		t.Fatalf("awake labels missing; texts=%q", tt.Texts())
	}
	if tt.HasText("负载曲线") {
		t.Fatalf("normal load chart label still visible while awake; texts=%q", tt.Texts())
	}
	tt.Advance(600 * time.Millisecond)
	saveWakeShot(t, tt, dir, "awake.png")
	if !tt.FrameRequested() {
		t.Fatal("awake voiceprint should keep requesting animation frames")
	}

	dsh.wake.Set(dshclient.VoiceWake{State: "listening", Level: 0.25})
	tt.Advance(16 * time.Millisecond)
	if !tt.HasText("负载曲线") || tt.HasText("声纹脉冲") {
		t.Fatalf("listening state after wake should return to the load chart; texts=%q", tt.Texts())
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("voiceprint fade-out should stop requesting frames after settling")
	}
	saveWakeShot(t, tt, dir, "settled.png")

	dsh.wake.Set(dshclient.VoiceWake{State: "idle"})
	tt.Advance(16 * time.Millisecond)
	if tt.HasText("语音唤醒") {
		t.Fatalf("wake bubble should be hidden when idle; texts=%q", tt.Texts())
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Errorf("untracked reads in wake UI: %v", untracked)
	}
}
