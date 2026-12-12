package main

import (
	"fmt"
	"testing"
)

// 0.16.2 SAMPLE IN START (SHIFT + K3): AUTO as before (FREE at once, a set
// LENGTH on the first hit), NOW, HIT, and BAR (the engine starts the take on
// the next bar line, or when PLAY starts)
func TestSampleInStart(t *testing.T) {
	a, w := chopApp(t)
	a.tourDone = true
	a.proj.G["tempo"] = 120
	a.smpEnter(smpRecIn)
	i := a.padSel()
	rec := func() string {
		w.Reset()
		a.recInToggle()
		s := w.String()
		a.pads.recOn, a.pads.recStop = false, false
		return s
	}
	if s := rec(); !sentHas(w, fmt.Sprintf("PREC %d 0 0", i)) {
		t.Fatalf("AUTO, FREE: at once: %q", s)
	}
	a.char["in_len"] = 3 // 1 BAR
	if s := rec(); !sentHas(w, fmt.Sprintf("PREC %d 96000 1", i)) {
		t.Fatalf("AUTO, 1 BAR: on the first hit: %q", s)
	}
	a.shift = true
	a.onKnob(2, 0)
	knobSweep(a, 2, 127) // START: BAR
	a.shift = false
	if a.inStart() != inStartBar {
		t.Fatalf("start %s", inStarts[a.inStart()])
	}
	if s := rec(); !sentHas(w, fmt.Sprintf("PREC %d 96000 2", i)) || a.pads.recTrig != 2 {
		t.Fatalf("BAR, 1 BAR: %q", s)
	}
	a.char["in_len"] = 0
	if s := rec(); !sentHas(w, fmt.Sprintf("PREC %d 0 2", i)) {
		t.Fatalf("BAR, FREE: %q", s)
	}
	a.recInToggle()
	shotPNG(t, a, "v0162-samplein-bar-wait")
	a.pads.recOn = false
	a.char["in_start"] = inStartHit
	if s := rec(); !sentHas(w, fmt.Sprintf("PREC %d 0 1", i)) {
		t.Fatalf("HIT, FREE: %q", s)
	}
	a.char["in_start"], a.char["in_len"] = inStartNow, 3
	if s := rec(); !sentHas(w, fmt.Sprintf("PREC %d 96000 0", i)) {
		t.Fatalf("NOW, 1 BAR: %q", s)
	}
}
