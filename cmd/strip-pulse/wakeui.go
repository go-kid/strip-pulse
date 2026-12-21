package main

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-kid/strip-pulse/internal/dshclient"
	"github.com/go-kid/strip-pulse/internal/pulse"
)

var (
	colWakeCyan   = s.Hex("#79f8ff")
	colWakePink   = s.Hex("#ff79ec")
	colWakeViolet = s.Hex("#9a8cff")
	colWakeCore   = s.Hex("#ecfdff")
)

// wakeBubble is the small top-right status bubble. It appears once the DSH
// voice-wake listener is armed and disappears when the listener is idle or
// unreachable. Normal listening leaves the load chart untouched.
func wakeBubble(sig *ui.Signal[dshclient.VoiceWake]) {
	ui.Show(func() bool { return sig.Get().State == "listening" }, func() {
		pill("语音唤醒 · 监听中", colWakeCyan)
	})
	ui.Show(func() bool { return sig.Get().State == "awake" }, func() {
		pill("语音唤醒 · 已唤醒", colWakePink)
	})
}

type wakeAnimation struct {
	mix           float32
	level         float32
	lastFrame     time.Time
	previousState string
}

// draw keeps the normal CPU/GPU sparklines when no wake is active. Only the
// explicit awake state cross-fades to the neon voiceprint; listening alone does
// not light the chart.
func (a *wakeAnimation) draw(p *ui.Painter, r ui.Rect, v pulse.Snapshot, wake dshclient.VoiceWake) {
	now := p.Now()
	target := float32(0)
	if wake.State == "awake" {
		target = 1
	}
	if a.previousState != wake.State {
		a.previousState = wake.State
		a.lastFrame = now
	}
	var dt float32
	if !a.lastFrame.IsZero() {
		if d := now.Sub(a.lastFrame); d > 0 {
			dt = float32(d.Seconds())
			if dt > 0.1 {
				dt = 0.1
			}
		}
	}
	a.lastFrame = now

	targetLevel := float32(math.Max(0, math.Min(1, wake.Level)))
	reduce := p.ReduceMotion()
	if reduce {
		a.mix = target
		a.level = targetLevel
	} else {
		if target > a.mix {
			a.mix = minFloat32(1, a.mix+dt/0.18)
		} else {
			a.mix = maxFloat32(0, a.mix-dt/0.45)
		}
		rate := float32(12)
		if targetLevel < a.level {
			rate = 4
		}
		a.level += (targetLevel - a.level) * minFloat32(1, dt*rate)
	}

	if a.mix <= 0.001 {
		drawSparkline(p, r, v, colLime, colAqua)
		if !reduce && target > 0 {
			p.RepaintNext() // the first state-change frame has dt=0; keep the loop alive
		}
		return
	}

	drawSparkline(p, r, v, colLime.Alpha(1-a.mix), colAqua.Alpha(1-a.mix))
	drawWakeWave(p, r, now, a.level, a.mix, reduce)

	if !reduce && (target > 0 || a.mix > 0) {
		p.RepaintNext()
	}
}

func drawWakeWave(p *ui.Painter, r ui.Rect, now time.Time, level, mix float32, reduce bool) {
	if r.W <= 0 || r.H <= 0 || mix <= 0 {
		return
	}
	mid := r.Y + r.H/2
	const points = 121
	top := make([][2]float32, points)
	bottom := make([][2]float32, points)

	phase := float32(0)
	if !reduce {
		phase = float32(now.UnixNano()%int64(time.Hour)) / float32(time.Second)
	}
	amp := (0.10 + 0.90*level) * r.H * 0.36 * mix
	for i := 0; i < points; i++ {
		u := float32(i) / float32(points-1)
		env := float32(math.Pow(math.Sin(math.Pi*float64(u)), 0.85))
		carrier := 0.52*float32(math.Sin(2*math.Pi*(4.2*float64(u))+float64(phase)*2.8)) +
			0.27*float32(math.Sin(2*math.Pi*(9.7*float64(u))-float64(phase)*4.3)) +
			0.16*float32(math.Sin(2*math.Pi*(17.3*float64(u))+float64(phase)*6.1)) +
			0.05*float32(math.Sin(2*math.Pi*(31.0*float64(u))-float64(phase)*7.7))
		y := env * carrier * amp
		x := r.X + r.W*u
		top[i] = [2]float32{x, mid - y}
		bottom[i] = [2]float32{x, mid + y}
	}

	// Wide translucent strokes are the neon halo; the thin pale core reads as a
	// glowing filament. No bitmap, shader or extra runtime service is involved.
	for _, pts := range [][][2]float32{top, bottom} {
		p.StrokePolyline(pts, 20, colWakeViolet.Alpha(0.055*mix))
		p.StrokePolyline(pts, 12, colWakeCyan.Alpha(0.13*mix))
		p.StrokePolyline(pts, 7, colWakePink.Alpha(0.18*mix))
		p.StrokePolyline(pts, 3.2, colWakeCyan.Alpha(0.76*mix))
		p.StrokePolyline(pts, 1.4, colWakeCore.Alpha(0.96*mix))
	}
	p.Line(r.X, mid, r.X+r.W, mid, 1, colWakeCyan.Alpha(0.16*mix))
}

func minFloat32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxFloat32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
