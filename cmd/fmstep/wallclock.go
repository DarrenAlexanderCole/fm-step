package main

// wallclock.go (0.12.3): the real date and time for MIXTAPE takes.
//
// The MPC's own clock keeps going between starts but is not set to the real
// time (on the test unit it runs about 8 hours behind). Each time a page of
// the USB LINK is opened, the computer's browser sends its time and time
// zone; FM-STEP keeps the difference in FMSTEP/user/clock.json, so takes are
// named and labelled in your own time from then on, cable or not.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type wallClock struct {
	mu     sync.Mutex
	path   string
	Offset float64 `json:"offset_secs"` // real time minus the MPC's clock
	TZ     int     `json:"tz_minutes"`  // minutes east of UTC (New York in winter: -300)
	Set    bool    `json:"set"`
	SetAt  string  `json:"set_at,omitempty"`
}

var wall = &wallClock{}

func (w *wallClock) load(path string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.path = path
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, w)
	}
}

// learn: the computer's time (ms since 1970) and its time zone. Returns the
// correction in seconds.
func (w *wallClock) learn(ms int64, tz int) float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	off := float64(ms)/1000 - float64(time.Now().UnixNano())/1e9
	w.Offset, w.TZ, w.Set = off, tz, true
	w.SetAt = time.Now().Add(time.Duration(off * 1e9)).UTC().Format(time.RFC3339)
	if w.path != "" {
		os.MkdirAll(filepath.Dir(w.path), 0755)
		if b, err := json.MarshalIndent(w, "", "  "); err == nil {
			os.WriteFile(w.path, b, 0644)
		}
	}
	return off
}

func (w *wallClock) zone() *time.Location {
	return time.FixedZone("", w.TZ*60)
}

// at: a moment of the MPC's clock as your own time.
func (w *wallClock) at(t time.Time) time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return t.Add(time.Duration(w.Offset * 1e9)).In(w.zone())
}

func (w *wallClock) now() time.Time { return w.at(time.Now()) }

// label: TODAY 1:39 AM, YESTERDAY 11:52 PM, DEC 2 9:05 PM (another year: DEC 2 2025)
func (w *wallClock) label(t time.Time) string {
	now := w.now()
	day := func(x time.Time) string { return x.Format("2006-01-02") }
	clock := t.Format("3:04 PM")
	switch {
	case day(t) == day(now):
		return "TODAY " + clock
	case day(t) == day(now.AddDate(0, 0, -1)):
		return "YESTERDAY " + clock
	case t.Year() == now.Year():
		return strings.ToUpper(t.Format("Jan 2")) + " " + clock
	}
	return strings.ToUpper(t.Format("Jan 2 2006"))
}

var takeNameRe = regexp.MustCompile(`(?i)^take (\d+)(?: (\d{4}-\d{2}-\d{2}) (\d{4}))?`)

// takeFileName: "take 013 2026-12-04 0139.wav" (your time when it started).
func takeFileName(n int, t time.Time) string {
	return fmt.Sprintf("take %03d %s.wav", n, t.Format("2006-01-02 1504"))
}

// takeWhen: a take's number and when it was recorded: from its name, or for
// takes from before 0.12.3, from the file's time.
func takeWhen(path string) (int, time.Time) {
	base := filepath.Base(path)
	n := 0
	if m := takeNameRe.FindStringSubmatch(base); m != nil {
		n, _ = strconv.Atoi(m[1])
		if m[2] != "" {
			if t, err := time.ParseInLocation("2006-01-02 1504", m[2]+" "+m[3], wall.zone()); err == nil {
				return n, t
			}
		}
	}
	if st, err := os.Stat(path); err == nil {
		return n, wall.at(st.ModTime())
	}
	return n, time.Time{}
}

// takeTitle: "TAKE 013", and its date label.
func takeTitle(path string) (string, string) {
	n, t := takeWhen(path)
	name := strings.ToUpper(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	if n > 0 {
		name = fmt.Sprintf("TAKE %03d", n)
	}
	if t.IsZero() {
		return name, ""
	}
	return name, wall.label(t)
}

// short: for a narrow list: 1:39 AM (today), YESTERDAY, DEC 2, DEC 2025
func (w *wallClock) short(t time.Time) string {
	now := w.now()
	day := func(x time.Time) string { return x.Format("2006-01-02") }
	switch {
	case day(t) == day(now):
		return t.Format("3:04 PM")
	case day(t) == day(now.AddDate(0, 0, -1)):
		return "YESTERDAY"
	case t.Year() == now.Year():
		return strings.ToUpper(t.Format("Jan 2"))
	}
	return strings.ToUpper(t.Format("Jan 2006"))
}
