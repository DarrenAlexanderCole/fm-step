package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"fmstep/internal/controls"
)

type capWC struct{ bytes.Buffer }

func (c *capWC) Close() error { return nil }

func fakePad(a *app, i int, name string) {
	s := a.pslot(i)
	*s = newSlot()
	s.Path, s.Name, s.frames = "/x/"+name+".wav", name, 48000
	s.peaks = make([]float64, 1024)
	for k := range s.peaks {
		t := float64(k) / 1024
		s.peaks[k] = math.Exp(-t*6) * (0.6 + 0.4*math.Abs(math.Sin(t*90)))
	}
}

func chopApp(t *testing.T) (*app, *capWC) {
	a := newTestApp(t)
	w := &capWC{}
	a.dsp.in = w
	a.setMode(modePlay)
	a.padsInit()
	for i, n := range []string{"KICK", "SNARE", "HAT", "CLAP", "BREAK 1", "BREAK 2", "VOX", "BASS HIT"} {
		fakePad(a, i, n)
	}
	a.pslot(1).Group = 1
	a.pslot(2).Env.Mode = 2
	a.samplerOpen(smpShaper)
	return a, w
}

func knobTo(a *app, k, v int) {
	a.onKnob(k, 0)
	a.onKnob(k, 1)
	for x := 2; x <= v; x++ {
		a.onKnob(k, x)
	}
}

// 0.9.46: CHOP's effect pages, PAD and TRACK
func TestChopFxPages(t *testing.T) {
	a, w := chopApp(t)
	if a.pui.page != pageEnv || a.pui.track {
		t.Fatal("CHOP should open on ENV, the pad")
	}
	for _, want := range []int{pageTrim, pageTune, pageKey, pageEQ, pageMod, pageDelay, pageReverb} { // CHOP turns the pages
		a.onButton(controls.BtnChop, true)
		a.onButton(controls.BtnChop, false)
		if a.pui.page != want {
			t.Fatalf("page %d, want %d", a.pui.page, want)
		}
	}
	a.pui.page = pageReverb
	w.Reset()
	knobTo(a, 2, 90) // K3: AMOUNT
	s := a.pslot(a.padSel())
	if s.Fx == nil || s.Fx.RAmt < 0.6 || !strings.Contains(w.String(), "PFX 0 ") {
		t.Fatalf("pad reverb amount not set or sent: %+v %q", s.Fx, w.String())
	}
	b, _ := json.Marshal(s)
	var back padSlot
	json.Unmarshal(b, &back)
	if back.Fx == nil || back.Fx.RAmt != s.Fx.RAmt {
		t.Fatal("pad effects not saved")
	}
	// the middle button: the TRACK
	a.onButton(controls.BtnScreenMiddle, true)
	a.onButton(controls.BtnScreenMiddle, false)
	if !a.pui.track || a.pui.page != pageReverb {
		t.Fatal("middle button should switch to the track's effects")
	}
	w.Reset()
	a.pui.page = pageDelay
	knobTo(a, 2, 64)
	if v := a.proj.Tracks[8].Sound.P["tfx_damt"]; v < 0.4 || !strings.Contains(w.String(), "T 8 tfx_damt") {
		t.Fatalf("track delay amount %v not set or sent: %q", v, w.String())
	}
	if a.pslot(0).Fx.DAmt != 0 {
		t.Fatal("the track's knob changed the pad")
	}
	// left / right go round the track's four pages
	a.onButton(controls.BtnScreenRight, true)
	a.onButton(controls.BtnScreenRight, true)
	if a.pui.page != pageEQ {
		t.Fatalf("track pages should wrap to EQ, got %d", a.pui.page)
	}
	a.pui.page = pageMod
	// 0.9.49: SHIFT + K1 on FILTER: the MOD TYPE
	a.shift = true
	knobTo(a, 0, 127)
	a.shift = false
	if a.proj.Tracks[8].Sound.P["tfx_mtype"] != 4 {
		t.Fatalf("mod type %v", a.proj.Tracks[8].Sound.P["tfx_mtype"])
	}
	// back to the pad, and a new sound on the pad keeps its effects
	a.fxToggle()
	if a.pui.track {
		t.Fatal("toggle back")
	}
	a.padAssign(0, "/x/other.wav", 0, 0)
	if a.pslot(0).Fx == nil || a.pslot(0).Fx.RAmt == 0 {
		t.Fatal("a new sound lost the pad's effects")
	}
	// the middle button no longer plays the pad
	w.Reset()
	a.pui.page = pageEnv
	a.onButton(controls.BtnScreenMiddle, true)
	if strings.Contains(w.String(), "PN ") {
		t.Fatal("middle button still plays the pad")
	}
}

// 0.9.46: SHIFT + MINUS undo, SHIFT + PLUS redo
func TestUndoRedo(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modePlay)
	a.padsInit()
	now := time.Now()
	a.histTick(now)            // starting point
	a.proj.Tracks[3].Note = 50 // picking a pad is not history
	a.histPoke()
	a.histTick(now.Add(time.Second))
	if len(a.hist.undo) != 0 {
		t.Fatal("a pad's last note became history")
	}
	before := a.proj.Pat[0].S[2][5]
	a.proj.Pat[0].S[2][5].On = !before.On
	a.histPoke()
	a.histTick(time.Now().Add(time.Second))
	a.preset.P["cutoff"] = 0.11
	a.histPoke()
	a.histTick(time.Now().Add(2 * time.Second))
	if len(a.hist.undo) != 2 {
		t.Fatalf("want 2 edits in the history, got %d", len(a.hist.undo))
	}
	a.shift = true
	a.onButton(controls.BtnMinus, true) // undo the cutoff
	if a.preset.P["cutoff"] == 0.11 {
		t.Fatal("undo did not bring the cutoff back")
	}
	a.onButton(controls.BtnMinus, true) // undo the step
	if a.proj.Pat[0].S[2][5].On != before.On {
		t.Fatal("undo did not bring the step back")
	}
	a.onButton(controls.BtnPlus, true) // redo the step
	if a.proj.Pat[0].S[2][5].On == before.On {
		t.Fatal("redo did not put the step back")
	}
	a.shift = false
	if a.octave != 0 {
		t.Fatal("SHIFT + MINUS / PLUS moved the octave")
	}
	// a pad edit undoes too (0.11.0: the undo list keeps the pads with a sound)
	a.pslot(5).Path, a.pslot(5).Level = "/x/kick.wav", 0.3
	a.histPoke()
	a.histTick(time.Now().Add(3 * time.Second))
	a.histUndo()
	if a.pslot(5).Level == 0.3 {
		t.Fatal("pad edit not undone")
	}
}

// 0.9.46: SHIFT + LOOP in CHOP: the PAD MAP. 0.9.48: SHIFT + LOOP is
// PATTERNS first, then the PAD MAP of that bank.
func TestPadMap(t *testing.T) {
	a, _ := chopApp(t)
	a.shift = true
	a.onButton(controls.BtnLoop, true)
	if a.mode != modePatterns || a.sampOn() {
		t.Fatalf("SHIFT + LOOP should open PATTERNS (mode %d)", a.mode)
	}
	a.onButton(controls.BtnLoop, true)
	a.shift = false
	if a.smp.view != smpMap {
		t.Fatal("SHIFT + LOOP again should open the pad map")
	}
	a.draw()
	a.onButton(controls.BtnScreenRight, true)
	if a.pads.bank != 1 {
		t.Fatal("right: next bank")
	}
	a.onButton(controls.BtnScreenLeft, true)
	sel := a.smp.sel
	a.smpData(1)
	if a.smp.sel != sel {
		t.Fatal("0.13.4: DATA no longer steps through the pads")
	}
	a.onButton(controls.BtnDataPush, true)
	if a.smp.view != smpShaper {
		t.Fatal("PUSH opens the pad in CHOP")
	}
}

func TestShots0946(t *testing.T) {
	a, _ := chopApp(t)
	a.proj.G["tempo"] = 96
	shotPNG(t, a, "v0946-env")
	a.pui.page = pageTune
	shotPNG(t, a, "v0946-tune")
	f := defaultPadFx()
	f.MAmt, f.MType, f.MDepth, f.MRate = 0.6, 1, 0.7, 0.45
	f.DAmt, f.DFb, f.DDiv = 0.5, 0.55, 4
	f.RAmt, f.RSize = 0.4, 0.7
	a.pslot(0).Fx = &f
	a.pslot(4).Fx = &f
	for _, p := range []int{pageMod, pageDelay, pageReverb} {
		a.pui.page = p
		shotPNG(t, a, "v0946-pad-"+pageNames[p])
	}
	a.pslot(0).Fx = nil
	a.pui.page = pageDelay
	shotPNG(t, a, "v0946-pad-off")
	a.pui.track = true
	a.proj.Tracks[8].Sound.P["tfx_ramt"] = 0.5
	a.pui.page = pageReverb
	shotPNG(t, a, "v0946-track-reverb")
	a.shift = true
	a.pui.page = pageMod
	shotPNG(t, a, "v0946-track-mod-shift")
	a.shift = false
	a.pui.track = false
	a.smp.hitAt[1] = time.Now()
	a.padMapToggle()
	shotPNG(t, a, "v0946-padmap")
}

// 0.9.47: EQ (pad and track), filters on MOD, old kits come in flat, INA, CHOP from PATTERNS
func TestChopEQFilters(t *testing.T) {
	a, w := chopApp(t)
	a.pui.page = pageEQ
	for v := 127; v >= 20; v-- { // K1: LOW, picked up at the middle, then down: a cut
		a.onKnob(0, v)
	}
	s := a.pslot(a.padSel())
	if s.Fx == nil || s.Fx.EqLow > 0.3 || !s.Fx.on() {
		t.Fatalf("pad low EQ %+v", s.Fx)
	}
	if f := strings.Fields(lastLine(w.String(), "PFX ")); len(f) != 22 { // 0.9.49: + FILTER
		t.Fatalf("PFX should carry the EQ: %v", f)
	}
	a.fxToggle() // the track's EQ is its own eq_*
	w.Reset()
	knobTo(a, 2, 110)
	if a.proj.Tracks[8].Sound.P["eq_high"] < 0.8 || !strings.Contains(w.String(), "T 8 eq_high") {
		t.Fatal("track high EQ not set")
	}
	a.fxToggle()
	a.pui.page = pageMod // 0.9.49: FILTER: K1 HIGH PASS, K2 LOW PASS, K3 DEPTH; SHIFT: MOD
	if a.fxParam(0).label != "HIGH PASS" || a.fxParam(1).label != "LOW PASS" || a.fxParam(2).label != "DEPTH" {
		t.Fatal("FILTER knobs")
	}
	knobTo(a, 0, 50)
	if v := a.fxGet("fhp"); v < 0.3 || !a.pslot(a.padSel()).Fx.on() {
		t.Fatalf("high pass %v", v)
	}
	a.shift = true
	if a.fxParam(0).label != "MOD" {
		t.Fatal("SHIFT: MOD")
	}
	a.shift = false
	shotPNG(t, a, "v0949-filter")
	var old padSlot // a 0.9.46 kit: fx without EQ
	json.Unmarshal([]byte(`{"path":"/x.wav","in":0,"out":1,"level":0.8,"pan":0.5,"env":{},"fx":{"ramt":0.4}}`), &old)
	if old.Fx == nil || old.Fx.EqLow != 0.5 || old.Fx.EqHighF < 0.5 || old.Fx.RAmt != 0.4 {
		t.Fatalf("old kit EQ not flat: %+v", old.Fx)
	}
}

func lastLine(s, prefix string) string {
	out := ""
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, prefix) {
			out = l
		}
	}
	return out
}

func TestINAParse(t *testing.T) {
	var d dsp
	d.parseINA("INA " + strings.Repeat("80", 32) + " 21 77 1003 90 -12.5")
	if d.ina.key != 21 || keyText(d.ina.key) != "A MIN" || d.ina.bpm != 100.3 || d.ina.bpmConf != 90 {
		t.Fatalf("%+v", d.ina)
	}
}

func TestChopFromPatterns(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modePatterns)
	a.onButton(controls.BtnChop, true)
	a.onButton(controls.BtnChop, false)
	if a.smp.view != smpShaper {
		t.Fatal("a tap on CHOP in PATTERNS should open CHOP")
	}
	a.smpLeave()
	a.setMode(modePatterns)
	a.onButton(controls.BtnChop, true)
	a.onPad(3, 100, true)
	a.onButton(controls.BtnChop, false)
	if a.smp.view == smpShaper {
		t.Fatal("CHOP + pad copies; it should not open CHOP")
	}
}

func TestShots0947(t *testing.T) {
	a, _ := chopApp(t)
	f := defaultPadFx()
	f.EqLow, f.EqHigh, f.EqMid, f.EqMidF = 0.25, 0.7, 0.62, 0.4
	f.MAmt, f.MType, f.MRate, f.MDepth = 0.8, 5, 0.45, 0.6
	a.pslot(0).Fx = &f
	a.pui.page = pageEQ
	shotPNG(t, a, "v0947-pad-eq")
	a.pui.page = pageMod
	shotPNG(t, a, "v0947-pad-lowpass")
	a.pui.track = true
	a.pui.page = pageEQ
	shotPNG(t, a, "v0947-track-eq")
	a.pui.track = false
	a.smpEnter(smpRecIn)
	a.dsp.inMu.Lock()
	a.dsp.inPk, a.dsp.inAt, a.dsp.inSrcSeen, a.dsp.inState = [2]float64{0.4, 0.35}, time.Now(), a.inSrc(), 1
	a.dsp.inMu.Unlock()
	hex := ""
	for b := 0; b < 32; b++ {
		v := 200 - b*4 + (b%3)*12
		hex += fmt.Sprintf("%02x", v)
	}
	a.dsp.parseINA("INA " + hex + " 21 82 1240 74 -14.0")
	shotPNG(t, a, "v0947-samplein")
}
