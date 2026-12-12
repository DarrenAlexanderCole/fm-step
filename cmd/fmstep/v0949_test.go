package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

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
	knobSweep(a, 2, 127) // 0.16.3: picked up on the way (LENGTH 1/2), on to the longest
	knobSweep(a, 1, 127)
	knobSweep(a, 0, 57) // NOTE 55 picked up on the way, on to 57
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
	knobSweep(a, 1, 110) // TIMING late (picked up at 0 on the way)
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

// 0.9.48 crashed (index out of range in drawPadFx) when SAMPLE opened ENV
// with TRACK on.
func TestSampleWithTrackFxNoCrash(t *testing.T) {
	a, _ := chopApp(t)
	a.pui.track, a.pui.page = true, pageReverb
	a.smpLeave()
	a.proj.Track = 8
	a.setMode(modeStep)
	a.pui.page = pageEnv // what 0.9.48 left behind
	a.onButton(controls.BtnChop, true)
	a.onButton(controls.BtnChop, false)
	a.draw()
	a.onKnob(0, 5)
	a.onButton(controls.BtnSample, true)
	a.draw()
}

// 0.9.49 SAMPLE IN: the target pad records and stops; another pad picks;
// the middle button is the input EQ; SHIFT + PUSH keeps the monitor on.
func TestSampleInPadEQKeep(t *testing.T) {
	a, w := chopApp(t)
	a.smpEnter(smpRecIn)
	a.smp.sel = 3
	a.onPad(5, 100, true) // another pad: the new target
	if a.pads.recOn || a.smp.sel != 5 {
		t.Fatalf("pick: rec %t sel %d", a.pads.recOn, a.smp.sel)
	}
	w.Reset()
	a.onPad(5, 100, true) // the target: record
	if !a.pads.recOn || !sentHas(w, "PREC 5 0 0") {
		t.Fatalf("record: %q", w.String())
	}
	a.onButton(controls.BtnScreenMiddle, true) // EQ while recording
	if !a.in.eqView {
		t.Fatal("EQ face")
	}
	w.Reset()
	knobTo(a, 2, 110)
	if a.char["in_eq_high"] <= 0.6 || !sentHas(w, "INEQ ") {
		t.Fatalf("EQ high %v %q", a.char["in_eq_high"], w.String())
	}
	feedSampleIn(a, 0.4)
	shotPNG(t, a, "v0949-samplein-eq")
	a.onPad(5, 100, true) // stop
	if !a.pads.recStop {
		t.Fatal("stop")
	}
	a.pads.recOn = false
	a.onButton(controls.BtnScreenMiddle, true)
	feedSampleIn(a, 0.4)
	shotPNG(t, a, "v0949-samplein")
	// keep the monitor on outside SAMPLE IN
	a.shift = true
	a.smpPush()
	a.shift = false
	if !a.in.keep || !a.in.monOn {
		t.Fatal("keep")
	}
	w.Reset()
	a.smpLeave()
	if sentHas(w, "INACT 0") || !a.in.monOn {
		t.Fatalf("left: %q", w.String())
	}
	a.setMode(modePlay)
	shotPNG(t, a, "v0949-monitor-kept")
	// a set length counts the heard BPM on an input
	a.char["in_src"] = inUSB
	a.dsp.parseINA("INA " + strings.Repeat("80", 64) + " 21 77 1070 80 -12.5")
	a.char["in_len"] = 3 // 1 BAR
	if bpm, heard := a.inBpm(); !heard || bpm != 107 {
		t.Fatalf("bpm %v %v", bpm, heard)
	}
}

// 0.9.49 KEY: the picked pad's sound across the pads. 0.9.52: through the
// bank's track (notes 64 + semitones), kept with PUSH, recorded, SHIFT tunes.
func TestChopKey(t *testing.T) {
	a, w := chopApp(t)
	a.pui.page = pageTune
	a.smpScreen(2)
	if a.pui.page != pageKey {
		t.Fatal("TUNE -> KEY")
	}
	w.Reset()
	a.onPad(4, 100, true)
	a.onPad(7, 90, true)
	if !sentHas(w, "PKEYS 8 0") || !sentHas(w, "N 68 0.787 8") || !sentHas(w, "N 71 0.709 8") || a.smp.sel != 0 {
		t.Fatalf("keys: %q", w.String())
	}
	a.char["pkey_root"] = 2
	shotPNG(t, a, "v0949-key")
	a.onPad(4, 0, false)
	if !sentHas(w, "O 68") {
		t.Fatal("key off")
	}
	// PUSH: the bank keeps the keys; the play view's pads are keys
	a.smpPush()
	if a.pads.keys[0] != 1 {
		t.Fatal("keep")
	}
	if !strings.Contains(string(a.kitJSON()), `"keys"`) {
		t.Fatal("kit keeps it")
	}
	// SHIFT + pad: tune the pad
	a.shift = true
	a.onPad(7, 100, true)
	a.shift = false
	if a.pslot(0).Pitch != 7 {
		t.Fatalf("tune %v", a.pslot(0).Pitch)
	}
	a.smpLeave()
	a.proj.Track = 8
	a.setMode(modePlay)
	w.Reset()
	a.onPad(2, 100, true)
	if !sentHas(w, "N 66 ") {
		t.Fatalf("play view keys: %q", w.String())
	}
	a.proj.G["key_root"], a.proj.G["key_scale"] = 9, 2
	a.char["pkey_scale"] = 1
	if a.keySemis(1) == 1 {
		t.Fatal("scale mode")
	}
}

// 0.9.49 MUTE: a muted pad is dark.
func TestMutePadsDark(t *testing.T) {
	a, _ := chopApp(t)
	a.smpLeave()
	a.proj.Tracks[3].Muted = true
	a.sq.muteMode = muteTracks
	a.paintMutePads()
	_ = a
}

// 0.9.51: 16 LEVELS: the SPECTRUM only (again: the pages); it asks the engine
// for the mix's KEY / BPM and shows them with the level.
func TestOneVisualizer(t *testing.T) {
	a, w := chopApp(t)
	a.smpLeave()
	a.setMode(modePlay)
	w.Reset()
	a.onButton(controls.Btn16Levels, true)
	if a.ui.scope != 1 {
		t.Fatal("spectrum")
	}
	a.draw()
	if !sentHas(w, "ANAMIX 1") {
		t.Fatalf("anamix: %q", w.String())
	}
	a.dsp.parseINA("INA " + strings.Repeat("80", 64) + " 14 72 940 66 -9.5")
	a.ui.spec.lvlPk = [2]float64{0.4, 0.35}
	shotPNG(t, a, "v0951-spectrum")
	a.onButton(controls.Btn16Levels, true)
	if a.ui.scope != 0 {
		t.Fatal("again: the pages")
	}
	a.draw()
	if !sentHas(w, "ANAMIX 0") {
		t.Fatal("anamix off")
	}
}

// 0.9.52: a knob that hasn't picked its value up shows on its dial where it
// is and the way to turn.
func TestPickupOnDial(t *testing.T) {
	a, _ := chopApp(t)
	a.smpLeave()
	a.proj.Track = 2
	a.preset = &a.proj.Tracks[2].Sound
	a.setMode(modePlay)
	a.ui.scope = 0
	a.kp[1] = knobPickState{key: "x", picked: false, pos: 0.15, n: 0.7, at: time.Now()}
	a.draw()
	if !dialAt[1].ok {
		t.Fatal("dial not registered")
	}
	shotPNG(t, a, "v0952-pickup")
	// TAP TEMPO: the panel waits for a hold
	a.onButton(controls.BtnTapTempo, true)
	if a.tapHeld && time.Since(a.tapDownAt) >= tapPanelAfter {
		t.Fatal("panel too soon")
	}
	a.onButton(controls.BtnTapTempo, false)
}
