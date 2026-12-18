// Package pulse provides one shared, low-overhead snapshot of time and machine
// telemetry for both the native-UI and WebView2 builds of Strip Pulse.
package pulse

import (
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemTimes       = kernel32.NewProc("GetSystemTimes")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

type fileTime struct {
	LowDateTime  uint32
	HighDateTime uint32
}

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// Snapshot is everything the strip UI needs for one frame. Every field is
// JSON-friendly and comparable, so it can be stored directly in one native UI
// signal and one Go-to-JavaScript reply.
type Snapshot struct {
	Time              string      `json:"time"`
	Seconds           string      `json:"seconds"`
	Date              string      `json:"date"`
	Greeting          string      `json:"greeting"`
	DayPercent        float64     `json:"dayPercent"`
	DayPercentText    string      `json:"dayPercentText"`
	DayRemain         string      `json:"dayRemain"`
	DayOfYear         int         `json:"dayOfYear"`
	DaysInYear        int         `json:"daysInYear"`
	Week              int         `json:"week"`
	DaysLeft          int         `json:"daysLeft"`
	NextHour          string      `json:"nextHour"`
	NextHourCountdown string      `json:"nextHourCountdown"`
	HourPercent       float64     `json:"hourPercent"`
	NextWeekendLabel  string      `json:"nextWeekendLabel"`
	NextWeekendWhen   string      `json:"nextWeekendWhen"`
	NextWeekendCount  string      `json:"nextWeekendCount"`
	NewYearLabel      string      `json:"newYearLabel"`
	NewYearWhen       string      `json:"newYearWhen"`
	NewYearCount      string      `json:"newYearCount"`
	World             [4]string   `json:"world"`
	CPU               float64     `json:"cpu"`
	CPUText           string      `json:"cpuText"`
	CPUInfo           string      `json:"cpuInfo"`
	GPU               float64     `json:"gpu"`
	GPUText           string      `json:"gpuText"`
	GPUAvailable      bool        `json:"gpuAvailable"`
	GPUInfo           string      `json:"gpuInfo"`
	Memory            float64     `json:"memory"`
	MemoryText        string      `json:"memoryText"`
	MemoryInfo        string      `json:"memoryInfo"`
	Refreshed         string      `json:"refreshed"`
	CPUHistory        [60]float32 `json:"cpuHistory"`
	GPUHistory        [60]float32 `json:"gpuHistory"`
	HistoryLen        int         `json:"historyLen"`
}

type gpuReading struct {
	Available bool
	Name      string
	Util      float64
	MemUsed   float64
	MemTotal  float64
	Temp      float64
	Power     float64
}

type memoryReading struct {
	Used    uint64
	Total   uint64
	Percent float64
}

type cityZone struct {
	City string
	Zone string
}

var cities = []cityZone{
	{"伦敦", "Europe/London"},
	{"纽约", "America/New_York"},
	{"旧金山", "America/Los_Angeles"},
	{"东京", "Asia/Tokyo"},
}

var cityLocations = func() []*time.Location {
	out := make([]*time.Location, len(cities))
	for i, c := range cities {
		loc, err := time.LoadLocation(c.Zone)
		if err != nil {
			loc = time.UTC
		}
		out[i] = loc
	}
	return out
}()

var weekdayCN = [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}

// Sampler keeps the previous system counters and exposes the latest snapshot.
// Run refreshes it once per second and queries nvidia-smi every second tick.
type Sampler struct {
	mu         sync.RWMutex
	snap       Snapshot
	prevIdle   uint64
	prevKernel uint64
	prevUser   uint64
	prevAt     time.Time
	lastGPUAt  time.Time
	gpu        gpuReading
	cpuName    string
	cpuHistory [60]float32
	gpuHistory [60]float32
	historyLen int
}

// NewSampler takes a baseline immediately and returns a ready sampler. Its
// initial CPU value is zero until the first one-second interval completes.
func NewSampler() *Sampler {
	s := &Sampler{cpuName: friendlyCPUName(readCPUName())}
	idle, kernel, user, _ := readSystemTimes()
	s.prevIdle, s.prevKernel, s.prevUser = idle, kernel, user
	s.prevAt = time.Now()
	s.refresh(s.prevAt)
	return s
}

// Run refreshes the snapshot in the background until ctx is cancelled.
func (s *Sampler) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.refresh(time.Now())
		}
	}
}

// Snapshot returns the latest immutable value.
func (s *Sampler) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

func (s *Sampler) refresh(now time.Time) {
	now = now.Local()
	idle, kernel, user, timesErr := readSystemTimes()
	dt := now.Sub(s.prevAt).Seconds()

	s.mu.Lock()
	defer s.mu.Unlock()

	cpu := 0.0
	if timesErr == nil && dt > 0.2 && kernel >= s.prevKernel && user >= s.prevUser && idle >= s.prevIdle {
		total := float64((kernel - s.prevKernel) + (user - s.prevUser))
		idleDelta := float64(idle - s.prevIdle)
		if total > 0 && idleDelta <= total {
			cpu = 100.0 * (total - idleDelta) / total
		}
	}
	if timesErr == nil {
		s.prevIdle, s.prevKernel, s.prevUser = idle, kernel, user
		s.prevAt = now
	}
	if s.lastGPUAt.IsZero() || now.Sub(s.lastGPUAt) >= 2*time.Second {
		s.gpu = queryGPU()
		s.lastGPUAt = now
	}
	mem := readMemory()
	copy(s.cpuHistory[:], s.cpuHistory[1:])
	copy(s.gpuHistory[:], s.gpuHistory[1:])
	s.cpuHistory[59] = float32(cpu)
	if s.gpu.Available {
		s.gpuHistory[59] = float32(s.gpu.Util)
	}
	if s.historyLen < len(s.cpuHistory) {
		s.historyLen++
	}
	snap := buildSnapshot(now, cpu, s.gpu, mem, s.cpuName)
	snap.CPUHistory = s.cpuHistory
	snap.GPUHistory = s.gpuHistory
	snap.HistoryLen = s.historyLen
	s.snap = snap
}

func readSystemTimes() (idle, kernel, user uint64, err error) {
	var i, k, u fileTime
	r1, _, callErr := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if r1 == 0 {
		return 0, 0, 0, fmt.Errorf("GetSystemTimes: %w", callErr)
	}
	return ftToUint64(i), ftToUint64(k), ftToUint64(u), nil
}

func ftToUint64(ft fileTime) uint64 {
	return uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime)
}

func readMemory() memoryReading {
	m := memoryStatusEx{}
	m.Length = uint32(unsafe.Sizeof(m))
	r1, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m)))
	if r1 == 0 || m.TotalPhys == 0 {
		return memoryReading{}
	}
	used := m.TotalPhys - m.AvailPhys
	return memoryReading{Used: used, Total: m.TotalPhys, Percent: 100 * float64(used) / float64(m.TotalPhys)}
}

func readCPUName() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err == nil {
		defer key.Close()
		if value, _, valueErr := key.GetStringValue("ProcessorNameString"); valueErr == nil {
			return strings.TrimSpace(value)
		}
	}
	return "CPU"
}

var coreSuffix = regexp.MustCompile(`\s+\d+-Core Processor\s*$`)

func friendlyCPUName(raw string) string {
	name := strings.TrimSpace(raw)
	name = strings.ReplaceAll(name, "(R)", "")
	name = strings.ReplaceAll(name, "(TM)", "")
	name = strings.ReplaceAll(name, "AMD ", "")
	name = strings.ReplaceAll(name, "Intel ", "")
	name = coreSuffix.ReplaceAllString(name, "")
	name = strings.TrimSpace(name)
	if name == "" {
		return "CPU"
	}
	return name
}

func queryGPU() gpuReading {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nvidia-smi",
		"--query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw",
		"--format=csv,noheader,nounits")
	// nvidia-smi is a console exe. Without these flags a GUI-subsystem app
	// would create a visible console window (and conhost) every two seconds.
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil {
		return gpuReading{}
	}
	line := ""
	for _, candidate := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(candidate) != "" {
			line = strings.TrimSpace(candidate)
			break
		}
	}
	if line == "" {
		return gpuReading{}
	}
	row, err := csv.NewReader(strings.NewReader(line)).Read()
	if err != nil || len(row) < 6 {
		return gpuReading{}
	}
	number := func(s string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
		return v
	}
	g := gpuReading{
		Available: true,
		Name:      strings.TrimSpace(row[0]),
		Util:      number(row[1]),
		MemUsed:   number(row[2]),
		MemTotal:  number(row[3]),
		Temp:      number(row[4]),
		Power:     number(row[5]),
	}
	return g
}

func friendlyGPUName(name string) string {
	name = strings.TrimPrefix(name, "NVIDIA ")
	name = strings.TrimPrefix(name, "GeForce ")
	if name == "" {
		return "GPU"
	}
	return name
}

func formatHMS(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, (seconds%3600)/60, seconds%60)
}

func shortDuration(d time.Duration) string {
	total := int(math.Ceil(d.Seconds()))
	if total < 0 {
		total = 0
	}
	days := total / 86400
	hours := (total % 86400) / 3600
	minutes := (total % 3600) / 60
	if days > 0 {
		if hours > 0 {
			return fmt.Sprintf("%d 天 %02d 时", days, hours)
		}
		return fmt.Sprintf("%d 天", days)
	}
	return fmt.Sprintf("%02d 时 %02d 分", hours, minutes)
}

func remainingTime(d time.Duration) string {
	total := int(math.Ceil(d.Seconds()))
	if total < 60 {
		return "还剩不到 1 分钟"
	}
	hours := total / 3600
	minutes := (total % 3600) / 60
	if hours > 0 {
		return fmt.Sprintf("还剩 %d 小时 %02d 分", hours, minutes)
	}
	return fmt.Sprintf("还剩 %d 分钟", minutes)
}

func greeting(hour int) string {
	switch {
	case hour < 5:
		return "夜深了"
	case hour < 9:
		return "早上好"
	case hour < 12:
		return "上午好"
	case hour < 14:
		return "中午好"
	case hour < 18:
		return "下午好"
	case hour < 23:
		return "晚上好"
	default:
		return "夜深了"
	}
}

func buildSnapshot(now time.Time, cpu float64, gpu gpuReading, mem memoryReading, cpuName string) Snapshot {
	loc := now.Location()
	y, mo, d := now.Date()
	hour, minute, second := now.Clock()
	today := time.Date(y, mo, d, 0, 0, 0, 0, loc)
	tomorrow := today.AddDate(0, 0, 1)
	nextYear := time.Date(y+1, 1, 1, 0, 0, 0, 0, loc)
	dayLength := tomorrow.Sub(today).Seconds()
	dayPercent := 100 * now.Sub(today).Seconds() / dayLength
	if dayPercent < 0 {
		dayPercent = 0
	}
	if dayPercent > 100 {
		dayPercent = 100
	}
	_, week := now.ISOWeek()

	nextHour := time.Date(y, mo, d, hour+1, 0, 0, 0, loc)
	hourSeconds := float64(minute*60+second) + float64(now.Nanosecond())/1e9
	hourPercent := hourSeconds / 3600 * 100

	weekday := int(now.Weekday())
	var weekendLabel, weekendWhen string
	var weekend time.Time
	if weekday == 6 || weekday == 0 {
		weekendLabel = "周末结束"
		daysToMonday := (8 - weekday) % 7
		if daysToMonday == 0 {
			daysToMonday = 7
		}
		weekend = today.AddDate(0, 0, daysToMonday)
	} else {
		weekendLabel = "周末开始"
		daysToSaturday := (6 - weekday + 7) % 7
		weekend = today.AddDate(0, 0, daysToSaturday)
	}
	weekendWhen = fmt.Sprintf("%s 00:00", weekdayCN[int(weekend.Weekday())])

	world := [4]string{}
	for i, loc := range cityLocations {
		world[i] = now.In(loc).Format("15:04")
	}

	gpuText := "—"
	gpuInfo := "未检测到 NVIDIA GPU"
	if gpu.Available {
		gpuText = fmt.Sprintf("%.0f%%", gpu.Util)
		gpuInfo = friendlyGPUName(gpu.Name)
		if gpu.Temp > 0 {
			gpuInfo += fmt.Sprintf(" · %.0f°C", gpu.Temp)
		}
		if gpu.Power > 0 {
			gpuInfo += fmt.Sprintf(" · %.0f W", gpu.Power)
		}
	} else {
		gpu.Util = 0
	}

	daysInYear := time.Date(y, 12, 31, 0, 0, 0, 0, loc).YearDay()
	daysLeft := int(math.Round(nextYear.Sub(today).Hours() / 24))
	memText := "—"
	if mem.Total > 0 {
		memText = fmt.Sprintf("%.0f%%", mem.Percent)
	}
	return Snapshot{
		Time:              fmt.Sprintf("%02d:%02d", hour, minute),
		Seconds:           fmt.Sprintf("%02d", second),
		Date:              fmt.Sprintf("%d年%d月%d日 %s", y, int(mo), d, weekdayCN[weekday]),
		Greeting:          greeting(hour),
		DayPercent:        dayPercent,
		DayPercentText:    fmt.Sprintf("%.1f%%", dayPercent),
		DayRemain:         remainingTime(tomorrow.Sub(now)),
		DayOfYear:         now.YearDay(),
		DaysInYear:        daysInYear,
		Week:              week,
		DaysLeft:          daysLeft,
		NextHour:          nextHour.Format("15:04"),
		NextHourCountdown: formatHMS(int(math.Ceil(nextHour.Sub(now).Seconds()))),
		HourPercent:       hourPercent,
		NextWeekendLabel:  weekendLabel,
		NextWeekendWhen:   weekendWhen,
		NextWeekendCount:  shortDuration(weekend.Sub(now)),
		NewYearLabel:      fmt.Sprintf("%d 新年", nextYear.Year()),
		NewYearWhen:       "1 月 1 日 00:00",
		NewYearCount:      shortDuration(nextYear.Sub(now)),
		World:             world,
		CPU:               cpu,
		CPUText:           fmt.Sprintf("%.0f%%", cpu),
		CPUInfo:           fmt.Sprintf("%s · %d 线程", cpuName, runtime.NumCPU()),
		GPU:               gpu.Util,
		GPUText:           gpuText,
		GPUAvailable:      gpu.Available,
		GPUInfo:           gpuInfo,
		Memory:            mem.Percent,
		MemoryText:        memText,
		MemoryInfo:        fmt.Sprintf("%.1f / %.1f GB", float64(mem.Used)/(1024*1024*1024), float64(mem.Total)/(1024*1024*1024)),
		Refreshed:         now.Format("15:04:05"),
	}
}
