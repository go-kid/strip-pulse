// Command strip-pulse is a low-footprint, always-on dashboard for a wide
// secondary display. The entire interface is drawn by MyGo native UI: no HTML,
// JavaScript, or WebView2 process is involved.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-kid/strip-pulse/internal/dshclient"
	"github.com/go-kid/strip-pulse/internal/pulse"
	"github.com/go-kid/strip-pulse/internal/stripui"
)

var version = "0.5.0-dev"

var (
	colBg     = s.Hex("#080d12")
	colCard   = s.Hex("#111b22")
	colInset  = s.Hex("#0d161c")
	colTrack  = s.Hex("#1a2932")
	colBorder = s.Hex("#22323b")
	colText   = s.Hex("#f1efe6")
	colMuted  = s.Hex("#8d9b9f")
	colFaint  = s.Hex("#5f6c73")
	colLime   = s.Hex("#cdf56e")
	colAqua   = s.Hex("#6ce5d6")
	colAmber  = s.Hex("#ffbf66")
	colPurple = s.Hex("#bfa3ff")
	numFont   = s.Font("Bahnschrift, Segoe UI Variable Display, Segoe UI")
	monoFont  = s.Font("Cascadia Mono, Consolas")
	numLight  = s.Of(numFont, s.FontWeight(s.Light))
)

var worldCities = []struct{ cn, code string }{
	{"伦敦", "LON"}, {"纽约", "NYC"}, {"旧金山", "SFO"}, {"东京", "TYO"},
}

func bind(snap *ui.Signal[pulse.Snapshot], get func(pulse.Snapshot) string) func() string {
	return func() string { return get(snap.Get()) }
}

func bindWidth(snap *ui.Signal[pulse.Snapshot], get func(pulse.Snapshot) float64) func() s.Length {
	return func() s.Length { return s.Percent(float32(get(snap.Get()))) }
}

func eyebrow(text string, dot s.Color) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot))
		ui.Text(text).Style(monoFont, s.FontSize(10), s.FontWeight(s.Medium), s.LetterSpacing(1.8), s.TextColor(colMuted))
	})
}

func pill(label string, accent s.Color) {
	ui.Row().Style(s.Padding(7, 13), s.Radius(99), s.Gap(6), s.Align(s.Center), s.Background(s.Hex("#0e181e")), s.BorderWidth(1), s.BorderColor(colBorder)).Children(func() {
		ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(accent))
		ui.Text(label).Style(s.FontSize(11), s.LetterSpacing(0.7), s.TextColor(accent), s.NoWrap(true))
	})
}

func header(mode string, dsh *dshUI) {
	ui.Row().Style(s.Width(s.Fill), s.Height(30), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(32), s.Height(26), s.Padding(5, 6), s.Gap(2), s.Radius(8), s.Background(s.Hex("#0d171d")), s.BorderWidth(1), s.BorderColor(s.Hex("#31434d")), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Box().Style(s.Width(3), s.Height(9), s.Radius(1), s.Background(colLime))
			ui.Box().Style(s.Width(3), s.Height(15), s.Radius(1), s.Background(colAqua))
			ui.Box().Style(s.Width(3), s.Height(11), s.Radius(1), s.Background(colAmber))
			ui.Box().Style(s.Width(3), s.Height(7), s.Radius(1), s.Background(s.Hex("#e9f0e6")))
		})
		ui.Text("STRIP PULSE").Style(numFont, s.FontSize(16), s.FontWeight(s.Bold), s.LetterSpacing(2.5), s.TextColor(colText), s.NoWrap(true))
		ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Hex("#33424c")))
		ui.Text("长条屏驾驶舱").Style(s.FontSize(13), s.LetterSpacing(1.2), s.TextColor(colMuted), s.NoWrap(true))
		ui.Spacer()
		dshHeader(dsh)
		ui.Spacer()
		wakeBubble(dsh.wake)
		pill("本机数据 · 1 秒刷新", colLime)
		pill("MYGO · "+mode, colPurple)
	})
}

func footer(snap *ui.Signal[pulse.Snapshot], mode string) {
	ui.Row().Style(s.Width(s.Fill), s.Height(14), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text("STRIP PULSE / "+mode).Style(monoFont, s.FontSize(9), s.LetterSpacing(1.4), s.TextColor(colFaint), s.NoWrap(true))
		ui.Text("一块屏，抬头就知道此刻。").Style(s.FontSize(11), s.LetterSpacing(1.1), s.TextColor(colMuted), s.NoWrap(true))
		ui.Text(bind(snap, func(v pulse.Snapshot) string { return "LOCAL ONLY · " + v.Refreshed })).Style(monoFont, s.FontSize(9), s.LetterSpacing(1.2), s.TextColor(colFaint), s.NoWrap(true))
	})
}

func timePanel(snap *ui.Signal[pulse.Snapshot]) {
	card := s.Of(
		s.Height(s.Fill), s.Padding(30, 30, 26, 30), s.Radius(28),
		s.Background(colCard), s.BorderWidth(1), s.BorderColor(colBorder),
		s.Basis(0), s.Grow(10),
		s.Shadow(s.BoxShadow{Y: 18, Blur: 46, Color: s.RGBA(0, 0, 0, 0.32)}),
	)
	ui.Column().Style(card).Children(func() {
		eyebrow("LOCAL TIME · SHANGHAI · UTC+08:00", colAmber)

		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.End), s.Margin(10, 0, 0, 0)).Children(func() {
			ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.Time })).Style(numLight, s.FontSize(178), s.LineHeight(0.9), s.LetterSpacing(-4.5), s.NoWrap(true), s.TextColor(colText))
			ui.Column().Style(s.Gap(2), s.Margin(0, 0, 0, 13), s.Align(s.Start)).Children(func() {
				ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.Seconds })).Style(numLight, s.FontSize(38), s.LineHeight(0.9), s.TextColor(colAmber), s.NoWrap(true))
				ui.Text("SEC").Style(monoFont, s.FontSize(8), s.LetterSpacing(2.0), s.TextColor(colFaint), s.NoWrap(true))
			})
			ui.Spacer()
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Margin(12, 0, 0, 0)).Children(func() {
			ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.Date })).Style(s.FontSize(20), s.FontWeight(s.Medium), s.LetterSpacing(0.4), s.TextColor(colText), s.NoWrap(true))
			ui.Box().Style(s.Width(4), s.Height(4), s.Radius(2), s.Background(colAmber))
			ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.Greeting })).Style(s.FontSize(17), s.TextColor(colMuted), s.NoWrap(true))
		})

		ui.Spacer()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("今天，已走过").Style(s.FontSize(14), s.LetterSpacing(0.8), s.TextColor(colMuted), s.NoWrap(true))
			ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.DayPercentText })).Style(numLight, s.FontSize(34), s.LineHeight(1), s.TextColor(colText), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(6), s.Radius(3), s.Background(colTrack), s.Margin(10, 0, 0, 0)).Children(func() {
			ui.Box().Style(s.Height(s.Fill), s.Radius(3), s.Background(colLime), s.Width(bindWidth(snap, func(v pulse.Snapshot) float64 { return v.DayPercent })))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Margin(9, 0, 0, 0)).Children(func() {
			ui.Text("00:00 → 24:00").Style(monoFont, s.FontSize(9), s.LetterSpacing(1.0), s.TextColor(colFaint), s.NoWrap(true))
			ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.DayRemain })).Style(s.FontSize(12), s.TextColor(colMuted), s.NoWrap(true))
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(26), s.Margin(20, 0, 0, 0), s.Padding(17, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colBorder)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(6)).Children(func() {
				ui.Text("DAY OF YEAR").Style(monoFont, s.FontSize(9), s.LetterSpacing(1.6), s.TextColor(colFaint), s.NoWrap(true))
				ui.Row().Style(s.Align(s.Baseline), s.Gap(5)).Children(func() {
					ui.Text(bind(snap, func(v pulse.Snapshot) string { return fmt.Sprintf("%d", v.DayOfYear) })).Style(numLight, s.FontSize(31), s.LineHeight(0.9), s.TextColor(colText), s.NoWrap(true))
					ui.Text(bind(snap, func(v pulse.Snapshot) string { return fmt.Sprintf("/ %d", v.DaysInYear) })).Style(monoFont, s.FontSize(10), s.TextColor(colMuted), s.NoWrap(true))
				})
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(6)).Children(func() {
				ui.Text("WEEK").Style(monoFont, s.FontSize(9), s.LetterSpacing(1.6), s.TextColor(colFaint), s.NoWrap(true))
				ui.Row().Style(s.Align(s.Baseline), s.Gap(5)).Children(func() {
					ui.Text(bind(snap, func(v pulse.Snapshot) string { return fmt.Sprintf("%d", v.Week) })).Style(numLight, s.FontSize(31), s.LineHeight(0.9), s.TextColor(colText), s.NoWrap(true))
					ui.Text("周").Style(s.FontSize(10), s.TextColor(colMuted), s.NoWrap(true))
				})
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(6)).Children(func() {
				ui.Text(bind(snap, func(v pulse.Snapshot) string { return fmt.Sprintf("TO %d", time.Now().Year()+1) })).Style(monoFont, s.FontSize(9), s.LetterSpacing(1.6), s.TextColor(colFaint), s.NoWrap(true))
				ui.Row().Style(s.Align(s.Baseline), s.Gap(5)).Children(func() {
					ui.Text(bind(snap, func(v pulse.Snapshot) string { return fmt.Sprintf("%d", v.DaysLeft) })).Style(numLight, s.FontSize(31), s.LineHeight(0.9), s.TextColor(colText), s.NoWrap(true))
					ui.Text("天").Style(s.FontSize(10), s.TextColor(colMuted), s.NoWrap(true))
				})
			})
		})
	})
}

func metricCard(snap *ui.Signal[pulse.Snapshot], label string, accent s.Color, text, info func(pulse.Snapshot) string, percent func(pulse.Snapshot) float64) {
	ui.Column().Style(
		s.Height(188), s.Grow(1), s.Basis(0), s.Padding(20, 22, 18, 22), s.Radius(20),
		s.Background(colInset), s.BorderWidth(1), s.BorderColor(s.Hex("#20313a")), s.Gap(0),
	).Children(func() {
		ui.Text(label).Style(monoFont, s.FontSize(11), s.FontWeight(s.Bold), s.LetterSpacing(2.0), s.TextColor(accent), s.NoWrap(true))
		ui.Text(bind(snap, text)).Style(numLight, s.FontSize(68), s.LineHeight(1.0), s.TextColor(colText), s.Margin(8, 0, 0, 0), s.NoWrap(true))
		ui.Text(bind(snap, info)).Style(s.FontSize(11), s.TextColor(colMuted), s.Margin(5, 0, 0, 0), s.NoWrap(true))
		ui.Spacer()
		ui.Box().Style(s.Width(s.Fill), s.Height(5), s.Radius(3), s.Background(colTrack), s.Margin(14, 0, 0, 0)).Children(func() {
			ui.Box().Style(s.Height(s.Fill), s.Radius(3), s.Background(accent), s.Width(bindWidth(snap, percent)))
		})
	})
}

func drawSparkline(p *ui.Painter, r ui.Rect, v pulse.Snapshot, cpuColor, gpuColor s.Color) {
	top, bottom := r.Y+3, r.Y+r.H-3
	for i := 1; i < 4; i++ {
		y := top + (bottom-top)*float32(i)/4
		p.Line(r.X, y, r.X+r.W, y, 1, s.RGBA(255, 255, 255, 0.065))
	}
	n := v.HistoryLen
	if n > len(v.CPUHistory) {
		n = len(v.CPUHistory)
	}
	if n < 2 {
		return
	}
	cpuPts := make([][2]float32, n)
	gpuPts := make([][2]float32, n)
	for i := 0; i < n; i++ {
		x := r.X + r.W*float32(i)/float32(n-1)
		idx := len(v.CPUHistory) - n + i
		cpu := float32(v.CPUHistory[idx])
		if cpu < 0 {
			cpu = 0
		} else if cpu > 100 {
			cpu = 100
		}
		gpu := float32(v.GPUHistory[idx])
		if gpu < 0 {
			gpu = 0
		} else if gpu > 100 {
			gpu = 100
		}
		cpuPts[i] = [2]float32{x, bottom - (bottom-top)*cpu/100}
		gpuPts[i] = [2]float32{x, bottom - (bottom-top)*gpu/100}
	}
	p.StrokePolyline(gpuPts, 2, gpuColor)
	p.StrokePolyline(cpuPts, 2, cpuColor)
}

func vitalsPanel(snap *ui.Signal[pulse.Snapshot], dsh *dshUI) {
	card := s.Of(
		s.Height(s.Fill), s.Padding(30, 30, 26, 30), s.Radius(28),
		s.Background(colCard), s.BorderWidth(1), s.BorderColor(colBorder),
		s.Basis(0), s.Grow(16),
		s.Shadow(s.BoxShadow{Y: 18, Blur: 46, Color: s.RGBA(0, 0, 0, 0.32)}),
	)
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Column().Style(s.Gap(5)).Children(func() {
				eyebrow("LIVE TELEMETRY", colLime)
				ui.Text("系统脉搏").Style(s.FontSize(26), s.FontWeight(s.Medium), s.LetterSpacing(0.9), s.TextColor(colText), s.NoWrap(true))
			})
			pill("实时", colLime)
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Margin(16, 0, 0, 0)).Children(func() {
			metricCard(snap, "CPU", colLime,
				func(v pulse.Snapshot) string { return v.CPUText },
				func(v pulse.Snapshot) string { return v.CPUInfo },
				func(v pulse.Snapshot) float64 { return v.CPU })
			metricCard(snap, "GPU", colAqua,
				func(v pulse.Snapshot) string { return v.GPUText },
				func(v pulse.Snapshot) string { return v.GPUInfo },
				func(v pulse.Snapshot) float64 { return v.GPU })
			metricCard(snap, "MEMORY", colAmber,
				func(v pulse.Snapshot) string { return v.MemoryText },
				func(v pulse.Snapshot) string { return v.MemoryInfo },
				func(v pulse.Snapshot) float64 { return v.Memory })
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Margin(18, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					if dsh.wake.Get().State == "awake" {
						return "声纹脉冲"
					}
					return "负载曲线"
				}).Style(s.FontSize(13), s.LetterSpacing(0.6), s.TextColor(s.Hex("#b4bdc1")), s.NoWrap(true))
				ui.Text(func() string {
					if dsh.wake.Get().State == "awake" {
						return "AI VOICE WAKE · LIVE"
					}
					return "最近 60 秒"
				}).Style(s.FontSize(11), s.LetterSpacing(0.4), s.TextColor(colFaint), s.NoWrap(true))
			})
			ui.Show(func() bool { return dsh.wake.Get().State != "awake" }, func() {
				ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(colLime))
						ui.Text("CPU").Style(monoFont, s.FontSize(9), s.LetterSpacing(1), s.TextColor(colMuted))
					})
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(colAqua))
						ui.Text("GPU").Style(monoFont, s.FontSize(9), s.LetterSpacing(1), s.TextColor(colMuted))
					})
				})
			})
			ui.Show(func() bool { return dsh.wake.Get().State == "awake" }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(colWakePink))
					ui.Text("大肥鱼 · 已唤醒").Style(monoFont, s.FontSize(9), s.LetterSpacing(1), s.TextColor(colWakePink), s.NoWrap(true))
				})
			})
		})

		var chart ui.Element
		var wakeAnim wakeAnimation
		ui.Box().Ref(&chart).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(60), s.Margin(8, 0, 0, 0)).Draw(func(p *ui.Painter, r ui.Rect) {
			wakeAnim.draw(p, r, snap.Peek(), dsh.wake.Peek())
		})
		ui.Effect(func() {
			snap.Get()
			dsh.wake.Get()
			chart.Repaint()
		})
	})
}

func upcomingRow(snap *ui.Signal[pulse.Snapshot], tag string, fillTag bool, label, when, count func(pulse.Snapshot) string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(9, 12), s.Radius(14), s.Background(colInset), s.BorderWidth(1), s.BorderColor(s.Hex("#1d2d36"))).Children(func() {
		box := s.Of(s.Width(42), s.Height(34), s.Radius(9), s.Align(s.Center), s.Justify(s.Center))
		if fillTag {
			box = s.Of(box, s.Background(colAmber))
		} else {
			box = s.Of(box, s.Background(s.Hex("#3a2c18")), s.BorderWidth(1), s.BorderColor(s.Hex("#704f20")))
		}
		tagColor := colAmber
		if fillTag {
			tagColor = s.Hex("#21190c")
		}
		ui.Row().Style(box).Children(func() {
			ui.Text(tag).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(tagColor), s.NoWrap(true))
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
			ui.Text(bind(snap, label)).Style(s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.3), s.TextColor(colText), s.NoWrap(true))
			ui.Text(bind(snap, when)).Style(s.FontSize(10), s.TextColor(colMuted), s.NoWrap(true))
		})
		ui.Text(bind(snap, count)).Style(numFont, s.FontSize(15), s.FontWeight(s.Regular), s.TextColor(colText), s.NoWrap(true))
	})
}

func aheadPanel(snap *ui.Signal[pulse.Snapshot]) {
	card := s.Of(
		s.Height(s.Fill), s.Padding(30, 30, 26, 30), s.Radius(28),
		s.Background(colCard), s.BorderWidth(1), s.BorderColor(colBorder),
		s.Basis(0), s.Grow(10),
		s.Shadow(s.BoxShadow{Y: 18, Blur: 46, Color: s.RGBA(0, 0, 0, 0.32)}),
	)
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Column().Style(s.Gap(5)).Children(func() {
				eyebrow("AHEAD", colAmber)
				ui.Text("接下来").Style(s.FontSize(26), s.FontWeight(s.Medium), s.LetterSpacing(0.9), s.TextColor(colText), s.NoWrap(true))
			})
			ui.Row().Style(s.Gap(4), s.Align(s.End), s.Margin(0, 3, 0, 0)).Children(func() {
				ui.Box().Style(s.Width(3), s.Height(8), s.Radius(2), s.Background(colAmber))
				ui.Box().Style(s.Width(3), s.Height(18), s.Radius(2), s.Background(colAmber))
				ui.Box().Style(s.Width(3), s.Height(12), s.Radius(2), s.Background(colAmber))
			})
		})

		ui.Column().Style(s.Width(s.Fill), s.Margin(14, 0, 0, 0), s.Padding(12, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colBorder), s.Gap(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("下一个整点").Style(s.FontSize(13), s.LetterSpacing(0.7), s.TextColor(colMuted), s.NoWrap(true))
				ui.Text("ON THE HOUR").Style(monoFont, s.FontSize(9), s.LetterSpacing(1.6), s.TextColor(colFaint), s.NoWrap(true))
			})
			ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.NextHour })).Style(numLight, s.FontSize(68), s.LineHeight(1.0), s.TextColor(colAmber), s.Margin(3, 0, 0, 0), s.NoWrap(true))
			ui.Row().Style(s.Align(s.Baseline), s.Gap(8), s.Margin(1, 0, 0, 0)).Children(func() {
				ui.Text("还有").Style(s.FontSize(12), s.LetterSpacing(0.7), s.TextColor(colMuted), s.NoWrap(true))
				ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.NextHourCountdown })).Style(numFont, s.FontWeight(s.Regular), s.FontSize(24), s.LineHeight(1), s.TextColor(colText), s.NoWrap(true))
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(4), s.Radius(2), s.Background(colTrack), s.Margin(11, 0, 0, 0)).Children(func() {
				ui.Box().Style(s.Height(s.Fill), s.Radius(2), s.Background(colAmber), s.Width(bindWidth(snap, func(v pulse.Snapshot) float64 { return v.HourPercent })))
			})
		})

		ui.Column().Style(s.Width(s.Fill), s.Margin(14, 0, 0, 0), s.Gap(7)).Children(func() {
			upcomingRow(snap, "周末", true,
				func(v pulse.Snapshot) string { return v.NextWeekendLabel },
				func(v pulse.Snapshot) string { return v.NextWeekendWhen },
				func(v pulse.Snapshot) string { return v.NextWeekendCount })
			upcomingRow(snap, "新年", false,
				func(v pulse.Snapshot) string { return v.NewYearLabel },
				func(v pulse.Snapshot) string { return v.NewYearWhen },
				func(v pulse.Snapshot) string { return v.NewYearCount })
		})

		ui.Spacer()

		ui.Column().Style(s.Width(s.Fill), s.Padding(12, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colBorder), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("WORLD CLOCKS").Style(monoFont, s.FontSize(9), s.LetterSpacing(1.5), s.TextColor(colMuted), s.NoWrap(true))
				ui.Text("此刻，别处").Style(s.FontSize(11), s.LetterSpacing(0.7), s.TextColor(colFaint), s.NoWrap(true))
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
				for i, city := range worldCities {
					i, city := i, city
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
						ui.Row().Style(s.Gap(4), s.Align(s.Baseline)).Children(func() {
							ui.Text(city.cn).Style(s.FontSize(12), s.TextColor(s.Hex("#c7cfce")), s.NoWrap(true))
							ui.Text(city.code).Style(monoFont, s.FontSize(8), s.LetterSpacing(0.8), s.TextColor(colFaint), s.NoWrap(true))
						})
						ui.Text(bind(snap, func(v pulse.Snapshot) string { return v.World[i] })).Style(numFont, s.FontWeight(s.Regular), s.FontSize(24), s.LineHeight(1), s.TextColor(colText), s.NoWrap(true))
					})
				}
			})
		})
	})
}

func view(snap *ui.Signal[pulse.Snapshot], dsh *dshUI) {
	ui.Shortcut(0, ui.KeyEscape, func() { mygo.App.Quit() })
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(colBg),
		s.Padding(32, 44, 24, 44), s.Gap(14), s.Font("Microsoft YaHei UI, Segoe UI"),
	).Children(func() {
		header("NATIVE UI", dsh)
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Gap(22), s.Align(s.Stretch)).Children(func() {
			timePanel(snap)
			vitalsPanel(snap, dsh)
			aheadPanel(snap)
		})
		footer(snap, "NATIVE UI")
	})
}

func main() {
	displayChoice := flag.String("display", "auto", "display to use: auto, or a zero-based index from --list-displays")
	listDisplays := flag.Bool("list-displays", false, "print connected displays with their --display indexes, then exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	logPath := flag.String("log", "", "append diagnostics to this file (useful with the GUI-subsystem build)")
	screenshot := flag.String("screenshot", "", "save a PNG self-screenshot of the window to this path")
	screenshotDelay := flag.Duration("screenshot-delay", 3*time.Second, "wait this long before --screenshot")
	exitAfter := flag.Duration("exit-after", 0, "quit after this duration; 0 runs until Esc")
	openSettingsOnStart := flag.Bool("open-settings", false, "open the settings window after startup (useful for tests)")
	dshBridgeURL := flag.String("dsh-bridge-url", dshclient.DefaultBaseURL, "DSH Strip Pulse bridge URL; empty disables DSH bubbles")
	dshTokenFile := flag.String("dsh-token-file", "", "DSH bridge bearer token file (default: $DSH_HOME/strip-pulse-bridge.token or ~/.dsh/strip-pulse-bridge.token)")
	bottomMost := flag.Bool("bottom", true, "keep the dashboard below other windows and non-activating (use tray menu to quit); false restores normal focus and Esc")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Strip Pulse %s — MyGo native dashboard for a wide secondary display.\n\n", version)
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: strip-pulse [flags]")
		fmt.Fprintln(flag.CommandLine.Output(), "\nDefault: the dashboard sits below other windows and does not take focus — use the tray menu to quit.")
		fmt.Fprintln(flag.CommandLine.Output(), "With --bottom=false: Esc quits the dashboard. Esc always closes Settings.")
		fmt.Fprintln(flag.CommandLine.Output(), "\nFlags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Printf("strip-pulse %s\n", version)
		return
	}
	if closer, err := stripui.OpenLog(*logPath); err != nil {
		fmt.Fprintf(os.Stderr, "strip-pulse: open log: %v\n", err)
		os.Exit(2)
	} else if closer != nil {
		defer closer.Close()
	}

	if *listDisplays {
		mygo.App.WhenReady(func() {
			stripui.DescribeDisplays(os.Stdout)
			mygo.App.Quit()
		})
		if err := mygo.App.Run(); err != nil {
			log.Fatal(err)
		}
		return
	}

	mygo.Theme.SetSource(mygo.ThemeDark)

	sampler := pulse.NewSampler()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go sampler.Run(ctx)
	snap := ui.NewSignal(sampler.Snapshot())
	dsh := newDSHUI()

	mygo.App.WhenReady(func() {
		d, err := stripui.PickDisplay(*displayChoice)
		if err != nil {
			log.Printf("display selection failed: %v", err)
			mygo.App.Quit()
			return
		}
		b := d.Bounds
		log.Printf("display selected id=%d label=%q position=%d,%d size=%dx%d scale=%.3f", d.ID, d.Label, b.X, b.Y, b.Width, b.Height, d.ScaleFactor)

		opts := stripui.WindowOptions("Strip Pulse", d)
		if *bottomMost {
			opts.DisableFocus = true
		}
		opts.Content = ui.View(func() { view(snap, dsh) })
		win := mygo.NewWindow(opts)
		win.OnShow(func() {
			wb := win.Bounds()
			log.Printf("window shown bounds=%d,%d %dx%d", wb.X, wb.Y, wb.Width, wb.Height)
			if *bottomMost {
				if err := sendWindowToBottom(win); err != nil {
					log.Printf("bottom z-order failed: %v", err)
				} else {
					log.Printf("window z-order bottom, focusable=false")
				}
			}
		})
		win.OnClosed(cancel)
		stripui.CaptureAfter(win, *screenshot, *screenshotDelay)

		autostart.Set(readOpenAtLogin())
		log.Printf("open at login initial=%v", autostart.Peek())
		setupTray()
		dsh.attachBridge(*dshBridgeURL, *dshTokenFile, win, ctx)
		if *openSettingsOnStart {
			openSettings()
		}
		if *exitAfter > 0 {
			time.AfterFunc(*exitAfter, mygo.App.Quit)
		}

		// The sampler is the only writer of time-based data. It runs once a
		// second and posts one immutable snapshot to the UI thread.
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					win.Update(func() { snap.Set(sampler.Snapshot()) })
				}
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
