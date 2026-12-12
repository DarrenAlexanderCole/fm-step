package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"fmstep/internal/seq"
)

// 0.12.9: STEPS on a sample track: each chop gets its own steps. A lit step
// without the picked pad gets it too; a tap takes only the picked pad off.
func TestStepsStackChops(t *testing.T) {
	t.Setenv("FMSTEP_SD", t.TempDir())
	a := newTestApp(t)
	var buf bytes.Buffer
	a.dsp = &dsp{in: nopWC{&buf}}
	a.proj.Track = 8
	a.setMode(modeStep)
	tap := func(s int) { a.onStepPad(s, 100, true); a.onStepPad(s, 0, false) }
	st := &a.pat().S[8][0]
	a.proj.Tracks[8].Note = seq.PadNote(0) // chop A01
	tap(0)
	a.proj.Tracks[8].Note = seq.PadNote(1) // chop A02: same step
	tap(0)
	if !st.On || st.HasNote(seq.PadNote(0)) < 0 || st.HasNote(seq.PadNote(1)) < 0 {
		t.Fatalf("A02 replaced A01: %+v", st)
	}
	a.proj.Tracks[8].Note = seq.PadNote(2)
	tap(0)
	tap(4)
	if len(st.Ext) != 2 || !a.pat().S[8][4].On {
		t.Fatalf("three chops on step 1: %+v", st)
	}
	a.proj.Tracks[8].Note = seq.PadNote(1)
	tap(0) // A02 off, A01 and A03 stay
	if !st.On || st.HasNote(seq.PadNote(1)) >= 0 || st.HasNote(seq.PadNote(0)) < 0 || st.HasNote(seq.PadNote(2)) < 0 {
		t.Fatalf("tap off: %+v", st)
	}
	shotPNG(t, a, "v0129-steps-chops")
	// a synth track still toggles as before
	a.proj.Track = 0
	was := a.pat().S[0][0].On
	tap(0)
	if a.pat().S[0][0].On == was {
		t.Fatal("synth step didn't toggle")
	}
}

// 0.12.9: zoomed in on TRIM, K2 moves the view (0.15.8: SHIFT + K2); a
// marker brings it back
func TestTrimMoveView(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	a.padsInit()
	p := filepath.Join(sd, "loop.wav")
	writeTestWav(t, p, 48000*4)
	i := a.padSel()
	s := a.pslot(i)
	s.Path, s.Start, s.Len, s.In, s.Out = p, 0, 4, 0.1, 0.9
	a.samplerOpen(smpShaper)
	a.pui.page = pageTrim
	a.pui.zoom = 0.1
	v := a.trimV0()
	a.shift = true
	a.lastCC[17] = 10 // picks the scroll up (at 0.05 of 0.9), then on to 0.6 of it
	a.smpKnob(1, 10)
	a.lastCC[17] = 76
	a.smpKnob(1, 66)
	a.shift = false
	if a.trimV0() <= v+0.01 || !a.pui.panOn {
		t.Fatalf("view didn't move: %.3f -> %.3f", v, a.trimV0())
	}
	shotPNG(t, a, "v0129-trim-move")
	a.smpKnob(0, 1) // IN: off screen, the view comes back to it
	if v0 := a.trimV0(); s.In < v0 || s.In > v0+a.trimZoom() {
		t.Fatalf("marker didn't bring the view back: IN %.3f view %.3f", s.In, v0)
	}
}

// 0.12.9: KEY moves the instruments' notes (all patterns), not the samples;
// CHROMATIC pads start on the key
func TestKeyMovesInstruments(t *testing.T) {
	t.Setenv("FMSTEP_SD", t.TempDir())
	a := newTestApp(t)
	var buf bytes.Buffer
	a.dsp = &dsp{in: nopWC{&buf}}
	a.proj.G["key_root"], a.proj.G["key_scale"] = 0, 0
	a.proj.Pat[0].S[0][0] = seq.Step{On: true, Note: 60, Vel: 1, Gate: 0.5, Ext: []seq.Note{{N: 64, V: 1}}}
	a.proj.Pat[5].S[3][2] = seq.Step{On: true, Note: 48, Vel: 1, Gate: 0.5}
	a.proj.Pat[0].S[8][0] = seq.Step{On: true, Note: seq.PadNote(3), Vel: 1, Gate: 0.5}
	base := a.padNote(0)
	a.setVal("key_root", 5) // C -> F: up 5
	if n := a.proj.Pat[0].S[0][0]; n.Note != 65 || n.Ext[0].N != 69 || a.proj.Pat[5].S[3][2].Note != 53 {
		t.Fatalf("instruments: %+v %+v", n, a.proj.Pat[5].S[3][2])
	}
	if a.proj.Pat[0].S[8][0].Note != seq.PadNote(3) {
		t.Fatal("a sample track moved")
	}
	if a.padNote(0) != base+5 {
		t.Fatalf("chromatic pad 1: %d", a.padNote(0))
	}
	a.setVal("key_root", 11) // F -> B: +6 ... wraps to -6
	a.setVal("key_root", 0)  // B -> C: +1
	if a.proj.Pat[0].S[0][0].Note != 60 {
		t.Fatalf("back to C: %d", a.proj.Pat[0].S[0][0].Note)
	}
}
