package main

import (
	"context"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-kid/strip-pulse/internal/dshclient"
)

const maxDSHBubbles = 3

// dshData is the small comparable snapshot rendered in the dashboard header.
// Timestamps stay in the bridge response: they change while a Session runs
// and are not useful to the view.
type dshData struct {
	Sessions []dshclient.Session
	Overflow int
}

func equalDSHData(a, b dshData) bool {
	return a.Overflow == b.Overflow && slices.Equal(a.Sessions, b.Sessions)
}

// dshUI owns the signal feeding the header bubbles and the click actions.
type dshUI struct {
	data        *ui.Signal[dshData]
	wake        *ui.Signal[dshclient.VoiceWake]
	openSession func(sessionID string)
	openApp     func()
}

func newDSHUI() *dshUI {
	return &dshUI{
		data:        ui.NewSignalFunc(dshData{}, equalDSHData),
		wake:        ui.NewSignal(dshclient.VoiceWake{}),
		openSession: func(string) {},
		openApp:     func() {},
	}
}

// attachBridge reads the local token, starts the once-per-second poller, and
// makes bubble clicks enqueue a DSH session-open request before focusing DSH.
func (d *dshUI) attachBridge(baseURL, tokenFile string, win *mygo.Window, ctx context.Context) {
	if strings.TrimSpace(baseURL) == "" {
		log.Printf("DSH bridge disabled (empty --dsh-bridge-url)")
		return
	}
	client, err := dshclient.New(baseURL, tokenFile)
	if err != nil {
		log.Printf("DSH bubbles disabled: %v", err)
		return
	}

	d.openSession = func(sessionID string) {
		go func() {
			requestCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if err := client.RequestOpen(requestCtx, sessionID); err != nil {
				log.Printf("DSH open-session request failed: %v", err)
			}
			if err := focusDSHWindow(); err != nil {
				log.Printf("DSH focus failed: %v", err)
			}
		}()
	}
	d.openApp = func() {
		go func() {
			if err := focusDSHWindow(); err != nil {
				log.Printf("DSH focus failed: %v", err)
			}
		}()
	}

	go d.poll(ctx, client, win)
	go d.pollWake(ctx, client, win)
}

// pollWake reads a tiny in-memory endpoint faster than the one-second Session
// poll. It drives the optional top-right wake bubble and voiceprint level.
func (d *dshUI) pollWake(ctx context.Context, client *dshclient.Client, win *mygo.Window) {
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	var last dshclient.VoiceWake
	failures := 0
	lastErr := ""
	refresh := func() {
		state, err := client.VoiceWake(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			failures++
			if msg := err.Error(); msg != lastErr {
				log.Printf("voice-wake state unavailable: %v", err)
				lastErr = msg
			}
			if failures == 3 && last != (dshclient.VoiceWake{}) {
				last = dshclient.VoiceWake{}
				win.Update(func() { d.wake.Set(last) })
			}
			return
		}
		if lastErr != "" {
			log.Printf("voice-wake state connected")
			lastErr = ""
		}
		failures = 0
		var next dshclient.VoiceWake
		if state != nil {
			next = *state
		}
		if next != last {
			last = next
			win.Update(func() { d.wake.Set(next) })
		}
	}
	refresh()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
		}
	}
}

func (d *dshUI) poll(ctx context.Context, client *dshclient.Client, win *mygo.Window) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	failures := 0
	lastErr := ""
	firstSuccess := true
	refresh := func() {
		sessions, err := client.Active(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			failures++
			if msg := err.Error(); msg != lastErr {
				log.Printf("DSH bridge unavailable: %v", err)
				lastErr = msg
			}
			if failures == 3 {
				win.Update(func() { d.data.Set(dshData{}) })
			}
			return
		}
		if lastErr != "" || firstSuccess {
			log.Printf("DSH bridge connected; %d session(s) shown", len(sessions))
			lastErr = ""
		}
		firstSuccess = false
		failures = 0
		next := dshData{Sessions: sessions}
		if len(next.Sessions) > maxDSHBubbles {
			next.Overflow = len(next.Sessions) - maxDSHBubbles
			next.Sessions = append([]dshclient.Session(nil), next.Sessions[:maxDSHBubbles]...)
		}
		win.Update(func() { d.data.Set(next) })
	}

	refresh()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
		}
	}
}

// dshHeader adds the DSH label and task bubbles between the brand and the
// status pills. ui.Show removes the whole group when there is no task.
func dshHeader(d *dshUI) {
	ui.Show(func() bool { return len(d.data.Get().Sessions) > 0 }, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("DSH").Style(monoFont, s.FontSize(10), s.FontWeight(s.Medium), s.LetterSpacing(1.6), s.TextColor(colAqua), s.NoWrap(true))
			ui.For(func() []dshclient.Session { return d.data.Get().Sessions }, func(session dshclient.Session) string {
				return session.SessionID
			}, func(session dshclient.Session) {
				dshBubble(session, d.openSession)
			})
			ui.Show(func() bool { return d.data.Get().Overflow > 0 }, func() {
				ui.Button(func() string { return "+" + strconv.Itoa(d.data.Get().Overflow) }).
					Tooltip("还有更多活跃 DSH 会话，点击打开 DSH").
					Style(s.Height(28), s.Padding(4, 10), s.Radius(99), s.Background(s.Hex("#0f1a20")), s.BorderWidth(1), s.BorderColor(colBorder), s.FontSize(11), s.TextColor(colMuted)).
					OnClick(func() { d.openApp() })
			})
		})
	})
}

func dshBubble(session dshclient.Session, openSession func(string)) {
	title := strings.TrimSpace(session.Title)
	if title == "" {
		title = "未命名会话"
	}
	running := session.State == "running"
	dot := colAqua
	border := s.Hex("#263942")
	background := s.Hex("#0f1a20")
	hover := s.Hex("#14242d")
	text := colMuted
	tip := "DSH 刚运行完 · 点击在 DSH 中打开"
	if running {
		dot = colLime
		border = s.Hex("#3e5b35")
		background = s.Hex("#162319")
		hover = s.Hex("#1d3020")
		text = colText
		tip = "DSH 正在运行 · 点击在 DSH 中打开"
	}
	ui.Button("").Label(title).Tooltip(tip+"\n"+title).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot))
		ui.Text(shortDSHTitle(title)).Style(s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.35), s.TextColor(text), s.NoWrap(true))
	}).Style(
		s.Height(28), s.Padding(4, 11), s.Radius(99), s.Gap(7), s.Align(s.Center),
		s.Background(background), s.BorderWidth(1), s.BorderColor(border),
		s.Hover(s.Background(hover), s.BorderColor(border)),
	).OnClick(func() { openSession(session.SessionID) })
}

func shortDSHTitle(title string) string {
	runes := []rune(title)
	if len(runes) <= 24 {
		return title
	}
	return string(runes[:23]) + "…"
}
