package main

// freeze.go (0.9.30): the freeze recorder.
//
// The supervisor kills the app when the UI loop sends no heartbeat for 3 s.
// Before that happens, this watchdog writes FREEZE and every goroutine's
// stack to app.log, so the next log shows exactly where the loop was stuck.
// It never sends heartbeats itself: a real hang must still be caught.

import (
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"time"
)

const freezeAfter = 1500 * time.Millisecond

type freezeWatch struct {
	last    atomic.Int64 // UnixNano of the UI loop's last pass
	off     atomic.Bool  // exit: long saves are expected
	stalled bool
	since   time.Time
}

func (w *freezeWatch) tick() { w.last.Store(time.Now().UnixNano()) }

func (w *freezeWatch) start(logf func(string, ...any)) {
	w.tick()
	go func() {
		for range time.Tick(250 * time.Millisecond) {
			if w.off.Load() {
				continue
			}
			last := time.Unix(0, w.last.Load())
			gap := time.Since(last)
			switch {
			case gap >= freezeAfter && !w.stalled:
				w.stalled, w.since = true, last
				buf := make([]byte, 1<<20)
				n := runtime.Stack(buf, true)
				logf("FREEZE ms=%d (UI loop stuck; stacks follow)", gap.Milliseconds())
				fmt.Fprintf(os.Stdout, "%s\nFREEZE_STACKS_END\n", buf[:n])
			case gap < freezeAfter && w.stalled:
				w.stalled = false
				logf("FREEZE_END ms=%d", time.Since(w.since).Milliseconds())
			}
		}
	}()
}
