package main

import (
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/go-kid/strip-pulse/internal/dshclient"
	"github.com/go-kid/strip-pulse/internal/pulse"
)

func TestDSHHeaderBubbles(t *testing.T) {
	dsh := newDSHUI()
	dsh.data.Set(dshData{Sessions: []dshclient.Session{
		{SessionID: "session-a", Title: "探索新功能", State: "running"},
		{SessionID: "session-b", Title: "刚完成的会话", State: "recent"},
		{SessionID: "session-c", Title: "正在生成的回答", State: "running"},
	}, Overflow: 1})

	opened := []string{}
	dsh.openSession = func(id string) { opened = append(opened, id) }
	appOpened := 0
	dsh.openApp = func() { appOpened++ }

	snapshot := pulse.NewSampler().Snapshot()
	state := ui.NewSignal(snapshot)
	tt := ui.NewTester(func() { view(state, dsh) }, 2194, 629)
	defer tt.Close()

	for _, want := range []string{"DSH", "探索新功能", "刚完成的会话", "正在生成的回答", "+1"} {
		if !tt.HasText(want) {
			t.Errorf("header is missing %q; texts=%q", want, tt.Texts())
		}
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Errorf("untracked reads in DSH header: %v", untracked)
	}
	if err := tt.Click("探索新功能"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 || opened[0] != "session-a" {
		t.Fatalf("bubble click opened %v, want [session-a]", opened)
	}
	if err := tt.Click("刚完成的会话"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 2 || opened[1] != "session-b" {
		t.Fatalf("recent bubble click opened %v, want second session-b", opened)
	}
	if err := tt.Click("+1"); err != nil {
		t.Fatal(err)
	}
	if appOpened != 1 {
		t.Fatalf("overflow click opened DSH %d times, want 1", appOpened)
	}
	if out := os.Getenv("STRIP_PULSE_DSH_SHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
	}
}

func TestDSHHeaderHiddenWhenEmpty(t *testing.T) {
	dsh := newDSHUI()
	state := ui.NewSignal(pulse.NewSampler().Snapshot())
	tt := ui.NewTester(func() { view(state, dsh) }, 2194, 629)
	defer tt.Close()
	if tt.HasText("DSH") {
		t.Fatalf("DSH bubble group shown without sessions; texts=%q", tt.Texts())
	}
}

func TestShortDSHTitle(t *testing.T) {
	if got := shortDSHTitle("短标题"); got != "短标题" {
		t.Fatalf("short title = %q", got)
	}
	long := strings.Repeat("a", 30)
	if got := shortDSHTitle(long); got != strings.Repeat("a", 23)+"…" {
		t.Fatalf("long title = %q", got)
	}
}
