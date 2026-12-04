package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// 0.12.6: MONITOR is on by default while the cassette is up (you hear what
// the take gets); the meter shows MONITOR's level, holds peaks and says TOO HOT
// when the limiter works.
func TestMixtapeMonitorMeter(t *testing.T) {
	t.Setenv("FMSTEP_SD", t.TempDir())
	a := newTestApp(t)
	var buf bytes.Buffer
	a.dsp = &dsp{in: nopWC{&buf}}
	a.mtShow(true)
	a.mtTick()
	if !strings.Contains(buf.String(), "MTMON 1") || !strings.Contains(buf.String(), "MTEQ ") {
		t.Fatalf("monitor not on with the cassette:\n%s", buf.String())
	}
	buf.Reset()
	a.mtShow(false)
	a.mtTick()
	if !strings.Contains(buf.String(), "MTMON 0") {
		t.Fatal("monitor not off when the cassette goes")
	}
	a.mtShow(true)
	a.mtTick()
	// a hot mix: the limiter takes 2 dB off
	a.dsp.mt.parse("MTM 0.891 0.880 0.794", noLog)
	a.draw()
	if !a.mtTooHot() || a.mt.hold[0] < 0.89 {
		t.Fatalf("too hot %t hold %v", a.mtTooHot(), a.mt.hold)
	}
	shotPNG(t, a, "v0126-monitor-hot")
	// turning MONITOR off is kept
	buf.Reset()
	a.mtMonitor(false)
	if a.char["mt_mon"] != 0 || !strings.Contains(buf.String(), "MTMON 0") {
		t.Fatal("monitor off")
	}
	a.mt.hotAt = time.Time{}
	a.mtMonitor(true)
	a.dsp.mt.parse("MTM 0.40 0.38 1.000", noLog)
	a.draw()
	if a.mtTooHot() {
		t.Fatal("not hot")
	}
	shotPNG(t, a, "v0126-monitor-ok")
}
