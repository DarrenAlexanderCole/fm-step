package main

// 0.18.3: CHOP › TRIM: DATA moves a playhead (never IN / OUT), PUSH switches it to zooming
// around the playhead, SHIFT + PUSH shows it all, and the pad plays from the playhead.

import (
	"strings"
	"testing"
)

func TestTrimDataPlayhead(t *testing.T) {
	a := testApp()
	w := &padLvlWC{}
	a.dsp = &dsp{in: w}
	a.smp.view, a.pui.page, a.smp.ask = smpShaper, pageTrim, -1
	i := a.padSel()
	s := a.pslot(i)
	s.Path, s.In, s.Out, s.Len = "x.wav", 0.2, 0.8, 2.0
	a.pui.zoom = 1
	in, out := s.In, s.Out
	for k := 0; k < 3; k++ { // (fast clicks accelerate, as the real encoder does)
		a.trimData(1)
	}
	if s.In != in || s.Out != out {
		t.Fatalf("DATA moved IN/OUT: %v %v", s.In, s.Out)
	}
	if ph := a.trimPH(); ph <= in || ph >= out {
		t.Fatalf("playhead %v: want it moved from IN into the sound", ph)
	}
	ph := a.trimPH()
	// the pad plays from the playhead
	a.smpPad(a.smp.sel, 100, true)
	want := (ph - s.In) * a.padTaken(i)
	if !strings.Contains(w.String(), "PN ") || want <= 0 {
		t.Fatalf("no PN sent: %q", w.String())
	}
	if off := a.trimPlayFrom(i); off <= 0 || off != want {
		t.Fatalf("play from %v, want %v", off, want)
	}
	// PUSH: DATA zooms around the playhead, the playhead stays put
	a.smpPush()
	if !a.pui.dataZoom {
		t.Fatal("PUSH should switch DATA to ZOOM")
	}
	for k := 0; k < 10; k++ {
		a.trimData(1)
	}
	if a.trimZoom() >= 1 || a.trimPH() != ph {
		t.Fatalf("zoom %v playhead %v (was %v)", a.trimZoom(), a.trimPH(), ph)
	}
	if v0 := a.trimV0(); ph < v0 || ph > v0+a.trimZoom() {
		t.Fatalf("the playhead left the view while zooming: %v not in %v+%v", ph, v0, a.trimZoom())
	}
	// SHIFT + PUSH: the whole sound
	a.shift = true
	a.smpPush()
	a.shift = false
	if a.trimZoom() != 1 {
		t.Fatalf("SHIFT + PUSH: zoom %v, want all", a.trimZoom())
	}
}
