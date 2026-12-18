// Package stripui holds the screen picker and window setup for Strip Pulse.
package stripui

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/egoist/mygo"
)

// DescribeDisplays writes one line per connected display in the order used by
// the --display index flag.
func DescribeDisplays(w io.Writer) {
	displays := mygo.Screen.Displays()
	fmt.Fprintln(w, "index\tid\tprimary\tsize (DIP)\tposition (DIP)\tscale\tlabel")
	for i, d := range displays {
		b := d.Bounds
		fmt.Fprintf(w, "%d\t%d\t%v\t%dx%d\t%d,%d\t%.2f\t%s\n",
			i, d.ID, d.Primary, b.Width, b.Height, b.X, b.Y, d.ScaleFactor, d.Label)
	}
}

// PickDisplay returns the explicit --display index when selector is not
// empty/"auto"; otherwise it picks the largest non-primary display with an
// aspect ratio of at least 2.5.
func PickDisplay(selector string) (mygo.Display, error) {
	displays := mygo.Screen.Displays()
	if len(displays) == 0 {
		return mygo.Display{}, fmt.Errorf("no connected displays reported by mygo.Screen")
	}
	if selector != "" && selector != "auto" {
		index, err := strconv.Atoi(selector)
		if err != nil {
			return mygo.Display{}, fmt.Errorf("invalid --display %q: use auto or a zero-based index from --list-displays", selector)
		}
		if index < 0 || index >= len(displays) {
			return mygo.Display{}, fmt.Errorf("--display %d is out of range: --list-displays shows %d display(s)", index, len(displays))
		}
		return displays[index], nil
	}

	var chosen mygo.Display
	found := false
	for _, d := range displays {
		b := d.Bounds
		ratio := 0.0
		if b.Height > 0 {
			ratio = float64(b.Width) / float64(b.Height)
		}
		log.Printf("display candidate id=%d label=%q bounds=%d,%d %dx%d scale=%.3f primary=%v ratio=%.3f",
			d.ID, d.Label, b.X, b.Y, b.Width, b.Height, d.ScaleFactor, d.Primary, ratio)
		if d.Primary || b.Width < 1200 || b.Height < 300 || ratio < 2.5 {
			continue
		}
		if !found || b.Width*b.Height > chosen.Bounds.Width*chosen.Bounds.Height {
			chosen, found = d, true
		}
	}
	if !found {
		return mygo.Display{}, fmt.Errorf("no non-primary display with aspect ratio >= 2.5 found; pass --display with an index from --list-displays")
	}
	return chosen, nil
}

// WindowOptions returns a borderless, fixed kiosk window covering the chosen display.
func WindowOptions(title string, d mygo.Display) mygo.WindowOptions {
	pos := mygo.Point{X: d.Bounds.X, Y: d.Bounds.Y}
	return mygo.WindowOptions{
		Title:             title,
		Width:             d.Bounds.Width,
		Height:            d.Bounds.Height,
		Position:          &pos,
		Frameless:         true,
		DisableResize:     true,
		DisableMove:       true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		DisableShadow:     true,
		SkipTaskbar:       true,
		AlwaysOnTop:       false,
		BackgroundColor:   "#080d12",
	}
}

// OpenLog redirects the standard logger to path when path is non-empty.
// A GUI-subsystem build has no console for diagnostics, so this is its log.
func OpenLog(path string) (io.Closer, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	log.SetOutput(f)
	return f, nil
}

// CaptureAfter uses MyGo's own Window.CapturePage to save a PNG after delay.
// This is an application self-screenshot, not a desktop screen grab.
func CaptureAfter(win *mygo.Window, path string, delay time.Duration) {
	if path == "" {
		return
	}
	if delay < 0 {
		delay = 0
	}
	go func() {
		time.Sleep(delay)
		png, err := win.CapturePage()
		if err != nil {
			log.Printf("CAPTURE_FAILED error=%v", err)
			return
		}
		if err := os.WriteFile(path, png, 0o644); err != nil {
			log.Printf("CAPTURE_WRITE_FAILED path=%q error=%v", path, err)
			return
		}
		log.Printf("CAPTURED path=%q bytes=%d", path, len(png))
	}()
}
