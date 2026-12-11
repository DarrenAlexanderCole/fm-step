package main

import (
	"fmt"
	"testing"
	"time"

	"fmstep/internal/controls"
)

// 0.15.6: in RTS on a pad, a slice's pad plays that slice only, to the next
// slice's start (it played on to the end of the sound); the last slice plays
// to the end, or to where K3 brought its END in; the pass ends with the slice
func TestPadRtsSlicePlaysOnlyItself(t *testing.T) {
	a, w := chopApp(t)
	a.char["cut_snap"] = 0
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 0, 8, 8*48000
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	a.onPad(8, 100, true) // slice 1 at 0
	for k, at := range []float64{2, 4, 6} {
		a.in.prtsStart, a.in.prtsBase = time.Now().Add(-time.Duration(at*float64(time.Second))), 0
		a.onPad(9+k, 100, true)
	}
	a.onButton(controls.BtnStop, true)
	if ms := a.prtsSorted(); len(ms) != 4 {
		t.Fatalf("slices %v", ms)
	}
	w.Reset()
	a.onPad(8, 100, true) // slice 1: 0 to 2
	if !sentHas(w, fmt.Sprintf("PN %d 1 0.0000 2.0", src)) {
		t.Fatalf("slice 1 plays to the end of the sound: %q", w.String())
	}
	a.in.prtsStart = time.Now().Add(-2100 * time.Millisecond)
	a.prtsTick()
	if a.in.prtsTake {
		t.Fatal("the pass goes on past slice 1's end")
	}
	w.Reset()
	a.onPad(10, 100, true) // slice 3: 4 to 6
	if !sentHas(w, fmt.Sprintf("PN %d 1 4.0", src)) || !sentHas(w, " 6.0") {
		t.Fatalf("slice 3: %q", w.String())
	}
	w.Reset()
	a.onPad(11, 100, true) // the last: on to the end
	if !sentHas(w, fmt.Sprintf("PN %d 1 6.0000\n", src)) {
		t.Fatalf("last slice: %q", w.String())
	}
	s.SliceEnd = 7 // K3 brought its END in
	w.Reset()
	a.onPad(11, 100, true)
	if !sentHas(w, fmt.Sprintf("PN %d 1 6.0000 7.0000", src)) {
		t.Fatalf("last slice, END moved in: %q", w.String())
	}
}
