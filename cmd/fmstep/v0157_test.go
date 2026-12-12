package main

import (
	"fmt"
	"math"
	"testing"
	"time"

	"fmstep/internal/controls"
)

// 0.15.7: in RTS on a pad, the pad holding the sound is slice 1 when it is
// tapped first (it was refused, and the next pad took slice 1). It plays
// the whole sound while RTS is on; leaving, it takes its slice and keeps the
// whole sound, which RTS on it again plays (its slices kept)
func TestPadRtsSourcePadIsSlice1(t *testing.T) {
	a, w := chopApp(t)
	a.char["cut_snap"] = 0
	src := a.slotIdx(0)
	s := a.pslot(src)
	s.Start, s.Len, s.frames, s.In, s.Out = 1, 8, 8*48000, 0, 1
	path := s.Path
	a.smp.sel, a.pui.page = 0, pageTrim
	a.onButton(controls.BtnScreenLeft, true) // RTS on pad 1
	w.Reset()
	a.onPad(0, 100, true) // pad 1: slice 1, from IN
	if !a.in.prtsTake || !sentHas(w, fmt.Sprintf("PN %d 1", src)) {
		t.Fatalf("pad 1 didn't play: take %t %q", a.in.prtsTake, w.String())
	}
	for k, at := range []float64{2, 4, 6} {
		a.in.prtsStart, a.in.prtsBase = time.Now().Add(-time.Duration(at*float64(time.Second))), 0
		a.onPad(1+k, 100, true)
	}
	a.onButton(controls.BtnStop, true)
	ms := a.prtsSorted()
	if len(ms) != 4 || ms[0].slot != src || ms[1].slot != a.slotIdx(1) || math.Abs(ms[1].secs-2) > 0.05 {
		t.Fatalf("slices %v", ms)
	}
	// still in RTS: pad 1 plays slice 1 out of the whole sound
	w.Reset()
	a.onPad(0, 100, true)
	if !sentHas(w, fmt.Sprintf("PN %d 1 0.0000 2.0", src)) {
		t.Fatalf("slice 1 in RTS: %q", w.String())
	}
	a.onButton(controls.BtnStop, true)
	// leaving: pad 1 holds slice 1, the whole sound kept beside it
	a.prtsEnd()
	s = a.pslot(src)
	if math.Abs(s.Start-1) > 0.011 || math.Abs(s.Len-2) > 0.011 || s.SliceSrc == nil || s.SliceSrc.Start != 1 || s.SliceSrc.Len != 8 || len(s.Slices) != 4 {
		t.Fatalf("pad 1 after RTS: start %.3f len %.3f src %+v slices %v", s.Start, s.Len, s.SliceSrc, s.Slices)
	}
	if p2 := a.pslot(a.slotIdx(1)); p2.Path != path || math.Abs(p2.Start-3) > 0.011 {
		t.Fatalf("pad 2: %+v", p2)
	}
	// RTS on pad 1 again: the whole sound, the slices kept
	a.onButton(controls.BtnScreenLeft, true)
	s = a.pslot(src)
	if !a.in.prts || s.Start != 1 || s.Len != 8 || s.SliceSrc != nil || len(a.in.prtsMarks) != 4 {
		t.Fatalf("RTS again: prts %t start %.3f len %.3f src %+v marks %v", a.in.prts, s.Start, s.Len, s.SliceSrc, a.in.prtsMarks)
	}
	// RTS off: back to slice 1
	a.onButton(controls.BtnScreenLeft, true)
	if s = a.pslot(src); math.Abs(s.Len-2) > 0.011 || s.SliceSrc == nil {
		t.Fatalf("RTS off: len %.3f src %+v", s.Len, s.SliceSrc)
	}
}
