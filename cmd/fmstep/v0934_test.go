package main

import (
	"strings"
	"testing"
	"time"
)

// 0.9.34: STOP stops the sampler's playhead too, not only the sound.
func TestStopStopsPlayhead(t *testing.T) {
	a := newTestApp(t)
	a.smp.hitAt[3] = time.Now()
	a.smp.held[3] = true
	a.hardStop()
	if !a.smp.hitAt[3].IsZero() || a.slicePlaying(3) >= 0 || a.padPlaying(3) >= 0 {
		t.Fatal("playhead still running after STOP")
	}
}

// 0.9.34: at the 20 s limit SAMPLE IN asks the engine to stop once, not on every redraw.
func TestRecStopAskedOnce(t *testing.T) {
	a := newTestApp(t)
	b := &bufWC{}
	a.dsp.in = b
	a.samplerOpen(smpShaper)
	a.smpEnter(smpRecIn)
	a.recInToggle()
	if !a.pads.recOn {
		t.Fatal("not recording")
	}
	a.pads.recStart = time.Now().Add(-21 * time.Second)
	for i := 0; i < 8; i++ {
		a.draw()
	}
	a.recInToggle()
	if n := strings.Count(b.String(), "PRECSTOP"); n != 1 {
		t.Fatalf("PRECSTOP sent %d times", n)
	}
	a.dsp.pads.parse("PRECDONE 0 0 -")
	a.padsTick()
	a.recInToggle() // a new take starts cleanly
	if !a.pads.recOn || a.pads.recStop {
		t.Fatal("next take did not start")
	}
}
