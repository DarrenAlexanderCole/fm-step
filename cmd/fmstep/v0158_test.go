package main

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"

	"fmstep/internal/controls"
)

// knobSweep: knob k turned from where it is to v, a click at a time (the
// MPC's knobs send where they are, 0..127, and stop at each end)
func knobSweep(a *app, k, v int) {
	cc := controls.CCK1 + k
	if !a.ccKnown[cc] {
		a.onKnob(k, 0)
	}
	for x := a.lastCC[cc]; x != v; {
		if v > x {
			x++
		} else {
			x--
		}
		a.onKnob(k, x)
	}
}

// 0.15.8 TRIM: K1 / K3 point into the view on screen (picked up, no jump),
// K2 zooms on the marker touched last and it stays under its knob; a knob
// at its end stop takes the marker to the edge of the view
func TestTrimKnobsPointIntoTheView(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	a.padsInit()
	p := filepath.Join(sd, "loop.wav")
	writeTestWav(t, p, 48000*4)
	s := a.pslot(a.padSel())
	s.Path, s.Start, s.Len, s.In, s.Out = p, 0, 4, 0.25, 0.9
	a.samplerOpen(smpShaper)
	a.pui.page = pageTrim
	a.onKnob(0, 0)
	knobSweep(a, 0, 20) // below IN (0.25 = 32): not picked up, IN stays
	if s.In != 0.25 {
		t.Fatalf("IN jumped to the knob: %.3f", s.In)
	}
	knobSweep(a, 0, 64) // through it: picked up, IN goes where the knob points
	if math.Abs(s.In-64.0/127) > 0.005 {
		t.Fatalf("IN %.3f, want %.3f", s.In, 64.0/127)
	}
	// K2 zooms on IN; IN stays where it is on screen, so K1 still holds it
	frac := (s.In - a.trimV0()) / a.trimZoom()
	a.onKnob(1, 0)
	knobSweep(a, 1, 60)
	if z := a.trimZoom(); z > 0.2 {
		t.Fatalf("K2 didn't zoom: %.3f", z)
	}
	if f := (s.In - a.trimV0()) / a.trimZoom(); math.Abs(f-frac) > 0.01 {
		t.Fatalf("IN moved on screen as it zoomed: %.3f -> %.3f", frac, f)
	}
	in0, v0, z := s.In, a.trimV0(), a.trimZoom()
	knobSweep(a, 0, 70) // a few clicks: a small move now, no jump
	if want := v0 + 70.0/127*z; math.Abs(s.In-want) > 0.002 || s.In-in0 > z {
		t.Fatalf("zoomed K1: IN %.4f, want %.4f", s.In, want)
	}
	knobSweep(a, 0, 127) // the end stop: the right edge of the view
	if math.Abs(s.In-(v0+z)) > 0.002 {
		t.Fatalf("K1 at its end: IN %.4f, view ends %.4f", s.In, v0+z)
	}
	shotPNG(t, a, "v0158-trim-knobs")
	// K3 OUT is off screen: the view comes to it, then the knob takes it
	a.onKnob(2, 0)
	knobSweep(a, 2, 127)
	if v := a.trimV0(); s.Out < v || s.Out > v+a.trimZoom() {
		t.Fatalf("OUT %.3f off the view %.3f+%.3f", s.Out, v, a.trimZoom())
	}
	// SHIFT + PUSH: the whole sound (0.18.3; PUSH alone switches DATA to ZOOM)
	a.shift = true
	a.onButton(controls.BtnDataPush, true)
	a.shift = false
	if a.trimZoom() != 1 {
		t.Fatal("SHIFT + PUSH: whole view")
	}
}

// 0.15.8 RTS on a pad: K1 points the picked slice's START into the view,
// K2 zooms on it (it stays put on screen), SHIFT + DATA steps SNAP
func TestPadRtsCutKnobs(t *testing.T) {
	a, _ := chopApp(t)
	a.char["cut_snap"] = 0
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Start, s.Len, s.frames = 0, 8, 8*48000
	s.Slices = []padCut{{0, a.slotIdx(8)}, {2, a.slotIdx(9)}, {4, a.slotIdx(10)}}
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true)
	a.onPad(9, 100, true) // slice 2 picked (and playing)
	a.onButton(controls.BtnStop, true)
	a.onKnob(0, 0)
	knobSweep(a, 0, 48) // START 2 s of 8 = 32: picked up on the way, on to 48/127 of 8 s
	ms := a.prtsSorted()
	if math.Abs(ms[1].secs-48.0/127*8) > 0.01 {
		t.Fatalf("slice 2 START %.3f, want %.3f", ms[1].secs, 48.0/127*8)
	}
	v0, v1 := a.prtsView()
	frac := (ms[1].secs - v0) / (v1 - v0)
	a.onKnob(1, 0)
	knobSweep(a, 1, 50)
	v0, v1 = a.prtsView()
	if a.in.prtsZoom < 4 || math.Abs((a.prtsSorted()[1].secs-v0)/(v1-v0)-frac) > 0.01 {
		t.Fatalf("zoom %.1f: START moved on screen", a.in.prtsZoom)
	}
	shotPNG(t, a, "v0158-rts-knobs")
	sn := a.rtsSnapIdx()
	a.shift = true
	a.smpData(1)
	a.shift = false
	if a.rtsSnapIdx() != sn+1 {
		t.Fatalf("SHIFT + DATA: SNAP %d -> %d", sn, a.rtsSnapIdx())
	}
}

// 0.15.8: CHOP from SAMPLE SELECT opens the CUT editor: pad 1 holds the part
// with 16 slices, pads 2-16 their slices, and a pad plays its slice; leaving,
// pad 1 takes slice 1
func TestChopOpensCutEditor(t *testing.T) {
	a, w := chopApp(t)
	wav := filepath.Join(t.TempDir(), "break.wav")
	writeDrumWav(t, wav, 4, []float64{0.5, 1, 1.5, 2}, false)
	a.pui.bstart, a.pui.bwin = 0, 3.2
	a.char["cut_make"], a.char["cut_even"] = makeEven, 2 // 16 even (0.16.0: it opens in MAKE)
	a.browseChop(wav)
	a.smpPush() // keep
	src := a.slotIdx(0)
	if !a.in.prts || a.in.prtsSrc != src || len(a.in.prtsMarks) != 16 || a.pui.page != pageTrim {
		t.Fatalf("editor: prts %t src %d marks %d page %d", a.in.prts, a.in.prtsSrc, len(a.in.prtsMarks), a.pui.page)
	}
	if p := a.pslot(a.slotIdx(3)); p.Path != wav || math.Abs(p.Start-0.6) > 0.011 || math.Abs(p.Len-0.2) > 0.011 || p.Group != 1 {
		t.Fatalf("pad 4: %+v", p)
	}
	w.Reset()
	a.onPad(3, 100, true)
	if !sentHas(w, fmt.Sprintf("PN %d 1 0.6000 0.8000", src)) {
		t.Fatalf("pad 4 plays slice 4: %q", w.String())
	}
	a.onButton(controls.BtnStop, true)
	a.prtsEnd()
	if s := a.pslot(src); math.Abs(s.Len-0.2) > 0.011 || s.SliceSrc == nil || s.SliceSrc.Len != 3.2 {
		t.Fatalf("pad 1 after: len %.3f src %+v", s.Len, s.SliceSrc)
	}
}

// 0.15.8 SAMPLE SELECT: K1 START / K3 END point into the view, K2 zooms on
// the marker touched last (a 20 minute take: a knob click was 10 s across
// the whole of it), and the part taken follows
func TestBrowseCutKnobs(t *testing.T) {
	a := newTestApp(t)
	const total = 1200.0
	a.pui.bfor, a.pui.bstart, a.pui.bwin = "take.wav", 400, 10
	turn := func(k, to int) {
		cc := controls.CCK1 + k
		for x := a.lastCC[cc]; x != to; {
			d := 1
			if to < x {
				d = -1
			}
			x += d
			a.lastCC[cc] = x
			a.browseCutKnob("take.wav", total, k, d)
		}
	}
	turn(2, 64) // END (410 s) picked up on the way, on to the middle
	if end := a.pui.bstart + a.pui.bwin; math.Abs(end-64.0/127*total) > 1 {
		t.Fatalf("END %.1f", end)
	}
	turn(0, 60) // START, under END
	if math.Abs(a.pui.bstart-60.0/127*total) > 1 {
		t.Fatalf("START %.1f", a.pui.bstart)
	}
	end := a.pui.bstart + a.pui.bwin
	frac := (a.pui.bstart - 0) / total
	turn(1, 127) // all the way in, on START
	v0, span := a.browseView(total)
	if span > 0.26 || math.Abs((a.pui.bstart-v0)/span-frac) > 0.02 {
		t.Fatalf("zoom: view %.3f+%.3f START %.3f", v0, span, a.pui.bstart)
	}
	s0 := a.pui.bstart
	turn(0, 70) // close in: tens of ms, END stays
	if d := a.pui.bstart - s0; d <= 0 || d > span || math.Abs(a.pui.bstart+a.pui.bwin-end) > 1e-6 {
		t.Fatalf("zoomed START moved %.4f s, END %.3f -> %.3f", d, end, a.pui.bstart+a.pui.bwin)
	}
	turn(0, 127) // the knob's stop: the view's edge
	if math.Abs(a.pui.bstart-(v0+span)) > 1e-6 {
		t.Fatalf("START at the stop %.4f, view ends %.4f", a.pui.bstart, v0+span)
	}
	turn(1, 0) // all out again
	if _, span := a.browseView(total); span != total {
		t.Fatalf("zoom out: %.1f", span)
	}
}
