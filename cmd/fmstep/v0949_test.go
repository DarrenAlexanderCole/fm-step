package main

import (
	"encoding/json"
	"testing"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

// 0.9.49: GRID on a synth track: chords on one step, picked note's knobs,
// a tap takes a note off; the engine gets S + SX.
func TestGridNotes(t *testing.T) {
	a, w := chopApp(t)
	a.smpLeave()
	a.proj.Track = 4
	a.preset = &a.proj.Tracks[4].Sound
	a.proj.Sel = 2
	a.setMode(modeStep)
	a.sq.viewPat = 2
	p := a.pat()
	*p = seq.Pattern{Len: 32}
	a.onButton(controls.BtnScreenMiddle, true)
	if a.sq.face != faceGrid {
		t.Fatal("middle: GRID")
	}
	a.grid.row = 50
	a.gridFit()
	for _, n := range []struct{ step, note int }{{0, 50}, {0, 53}, {0, 57}, {4, 53}, {8, 55}, {12, 60}} {
		a.grid.row = n.note
		a.gridFit()
		a.onPad(n.step, 100, true)
		a.onPad(n.step, 0, false)
	}
	st := p.S[4][0]
	if !st.On || st.Note != 50 || len(st.Ext) != 2 || st.HasNote(57) != 2 {
		t.Fatalf("chord %+v", st)
	}
	if !sentHas(w, "SX 2 4 0 53") {
		t.Fatalf("no SX: %q", w.String())
	}
	// pick 55 on step 8, lengthen, louder, up a tone
	a.grid.row = 55
	a.onPad(8, 100, true)
	for i := 0; i < 12; i++ {
		a.gridKnob(2, 1)
	}
	a.gridKnob(1, 10)
	a.gridKnob(0, 4)
	a.onPad(8, 0, false)
	st = p.S[4][8]
	if !st.On || st.Note != 57 || st.Gate <= 0.5 {
		t.Fatalf("edit %+v", st)
	}
	// a tap on a note that's there takes it off (the chord keeps the rest)
	a.grid.row = 53
	a.onPad(0, 100, true)
	a.onPad(0, 0, false)
	if p.S[4][0].HasNote(53) >= 0 || len(p.S[4][0].Notes()) != 2 {
		t.Fatalf("remove %+v", p.S[4][0])
	}
	a.grid.row, a.grid.pickS, a.grid.pickN = 57, 8, 57
	a.sq.playing, a.sq.posPat, a.sq.posStep = true, 2, 6
	shotPNG(t, a, "v0949-grid-notes")
	// the project keeps the chord
	b, _ := json.Marshal(a.proj)
	var q seq.Project
	if err := json.Unmarshal(b, &q); err != nil || len(q.Pat[2].S[4][0].Notes()) != 2 {
		t.Fatalf("round trip %v", err)
	}
	a.onButton(controls.BtnScreenLeft, true)
	shotPNG(t, a, "v0949-steps-chord")
	a.onButton(controls.BtnScreenRight, true)
	if a.sq.face != faceSong {
		t.Fatal("right: SONG")
	}
}

// 0.9.49: GRID on a sample track: pad rows, several pads on one step.
func TestGridDrums(t *testing.T) {
	a, w := chopApp(t)
	a.smpLeave()
	a.proj.Track = 8
	a.preset = &a.proj.Tracks[8].Sound
	a.proj.Sel = 3
	a.setMode(modeStep)
	a.sq.viewPat = 3
	p := a.pat()
	*p = seq.Pattern{Len: 32}
	a.setFace(faceGrid)
	hits := map[int][]int{0: {0, 7, 10}, 1: {4, 12}, 2: {0, 2, 4, 6, 8, 10, 12, 14}, 4: {12}, 7: {14}}
	for pad, steps := range hits {
		a.grid.row = pad
		for _, s := range steps {
			a.onPad(s, 110-byte(s*3), true)
			a.onPad(s, 0, false)
		}
	}
	if len(p.S[8][0].Notes()) != 2 || len(p.S[8][12].Notes()) != 3 {
		t.Fatalf("layers: %v %v", p.S[8][0].Notes(), p.S[8][12].Notes())
	}
	a.grid.row = 0
	a.onPad(7, 100, true)
	a.gridKnob(1, 25) // TIMING late
	a.onPad(7, 0, false)
	if p.S[8][7].Micro <= 0.2 {
		t.Fatalf("timing %.2f", p.S[8][7].Micro)
	}
	a.gridData(1)
	a.gridData(-1)
	a.sq.playing, a.sq.posPat, a.sq.posStep = true, 3, 9
	_ = w
	shotPNG(t, a, "v0949-grid-drums")
}

// 0.9.49: overdubbing a second note onto a step adds it (RECX).
func TestRecxAddsNote(t *testing.T) {
	p := seq.New()
	p.ApplyReply("REC 0 9 4 36 0.800 0.000")
	p.ApplyReply("RECX 0 9 4 38 0.700")
	p.ApplyReply("REC 0 9 4 36 0.900 0.000")
	st := p.Pat[0].S[9][4]
	if len(st.Notes()) != 2 || st.Vel != 0.9 || st.HasNote(38) != 1 {
		t.Fatalf("%+v", st)
	}
}
