package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/go-kid/strip-pulse/internal/pulse"
)

func TestViewRendersSnapshot(t *testing.T) {
	snapshot := pulse.NewSampler().Snapshot()
	state := ui.NewSignal(snapshot)
	tt := ui.NewTester(func() { view(state, newDSHUI()) }, 2194, 629)

	for _, want := range []string{"STRIP PULSE", "系统脉搏", "接下来", "CPU", "GPU", "MEMORY"} {
		if !tt.HasText(want) {
			t.Errorf("view is missing %q", want)
		}
	}
	for _, want := range []string{snapshot.Time, snapshot.Date, snapshot.CPUText} {
		if want != "" && !tt.HasText(want) {
			t.Errorf("view is missing dynamic value %q", want)
		}
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Errorf("signals read outside a binding: %v", untracked)
	}
}
