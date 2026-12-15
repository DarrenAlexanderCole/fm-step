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
	if ph := a.trimPH(); ph <= in || ph > out {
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

// 0.18.5: the pad plays from what was touched last: IN (K1), the last second up to OUT (K3), or
// the playhead (DATA); the playhead never leaves IN..OUT.
func TestTrimTriggerFollowsLastTouched(t *testing.T) {
	a := testApp()
	a.dsp = &dsp{in: &padLvlWC{}}
	a.smp.view, a.pui.page, a.smp.ask = smpShaper, pageTrim, -1
	i := a.padSel()
	s := a.pslot(i)
	s.Path, s.In, s.Out, s.Len = "x.wav", 0.2, 0.8, 10.0
	a.pui.zoom = 1
	if off := a.trimPlayFrom(i); off != 0 {
		t.Fatalf("nothing touched: plays from %v, want IN", off)
	}
	for k := 0; k < 50; k++ { // fast: accelerates, would run off the end
		a.trimData(1)
	}
	if ph := a.trimPH(); ph > s.Out+1e-9 {
		t.Fatalf("playhead %v past OUT %v", ph, s.Out)
	}
	a.pui.ph = 0.5
	if off := a.trimPlayFrom(i); off < 2.99 || off > 3.01 {
		t.Fatalf("encoder last: plays from %v s, want 3 (the playhead)", off)
	}
	a.trimSet(false, 0.25) // K1 moved IN
	if off := a.trimPlayFrom(i); off != 0 {
		t.Fatalf("K1 last: plays from %v, want IN", off)
	}
	a.trimSet(true, 0.75) // K3 moved OUT: the last second of IN..OUT (5 s long)
	if off := a.trimPlayFrom(i); off < 3.99 || off > 4.01 {
		t.Fatalf("K3 last: plays from %v s, want 4 (1 s before OUT)", off)
	}
	a.trimSet(false, 0.6) // IN moved past the playhead: it comes along
	if ph := a.trimPH(); ph < s.In {
		t.Fatalf("playhead %v left behind IN %v", ph, s.In)
	}
}
