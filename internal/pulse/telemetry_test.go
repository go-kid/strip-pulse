package pulse

import (
	"testing"
	"time"
)

func TestFormattingAndDerivedFields(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 18, 21, 43, 30, 0, loc)
	got := buildSnapshot(now, 12.34, gpuReading{Available: true, Name: "NVIDIA GeForce RTX 3080", Util: 25, Temp: 43, Power: 39}, memoryReading{Used: 8 << 30, Total: 16 << 30, Percent: 50}, "Ryzen 9 5900X")
	if got.Time != "21:43" || got.Seconds != "30" || got.Date != "2026年12月18日 星期五" || got.Greeting != "晚上好" {
		t.Fatalf("clock/date: %+v", got)
	}
	if got.DayOfYear != 352 || got.DaysInYear != 365 || got.Week != 51 || got.DaysLeft != 14 {
		t.Fatalf("calendar fields: %+v", got)
	}
	if got.NextHour != "22:00" || got.NextHourCountdown != "00:16:30" {
		t.Fatalf("next hour: %q %q", got.NextHour, got.NextHourCountdown)
	}
	if got.NextWeekendLabel != "周末开始" || got.NextWeekendWhen != "星期六 00:00" || got.NextWeekendCount != "02 时 16 分" {
		t.Fatalf("weekend: %q %q %q", got.NextWeekendLabel, got.NextWeekendWhen, got.NextWeekendCount)
	}
	if got.NewYearLabel != "2027 新年" || got.NewYearCount != "13 天 02 时" {
		t.Fatalf("new year: %q %q", got.NewYearLabel, got.NewYearCount)
	}
	if got.World[0] != "13:43" || got.World[1] != "08:43" || got.World[2] != "05:43" || got.World[3] != "22:43" {
		t.Fatalf("world clocks: %v", got.World)
	}
	if got.CPUText != "12%" || got.GPUText != "25%" || got.GPUInfo != "RTX 3080 · 43°C · 39 W" || got.MemoryText != "50%" {
		t.Fatalf("telemetry formatting: %+v", got)
	}
}

func TestLiveSampler(t *testing.T) {
	s := NewSampler()
	first := s.Snapshot()
	if first.Time == "" || first.Date == "" || first.CPUInfo == "" {
		t.Fatalf("empty initial snapshot: %+v", first)
	}
	time.Sleep(1100 * time.Millisecond)
	s.refresh(time.Now())
	second := s.Snapshot()
	if second.CPU < 0 || second.CPU > 100 || second.Memory <= 0 || second.Memory > 100 {
		t.Fatalf("out-of-range live metrics: cpu=%v memory=%v", second.CPU, second.Memory)
	}
	t.Logf("live: cpu=%.1f%% gpu=%.1f%% memory=%.1f%% cpuInfo=%q gpuInfo=%q memoryInfo=%q", second.CPU, second.GPU, second.Memory, second.CPUInfo, second.GPUInfo, second.MemoryInfo)
}
