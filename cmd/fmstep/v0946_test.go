package main

import (
	"bytes"
	"encoding/json"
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
	for _, want := range []int{pageTrim, pageTune, pageMod, pageDelay, pageReverb} { // CHOP turns the pages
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
	// left / right go round the track's three pages
	a.onButton(controls.BtnScreenRight, true)
	a.onButton(controls.BtnScreenRight, true)
	if a.pui.page != pageMod {
		t.Fatalf("track pages should wrap to MOD, got %d", a.pui.page)
	}
	// SHIFT + K3 on MOD: TYPE
	a.shift = true
	knobTo(a, 2, 127)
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
	a.histTick(now) // starting point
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
	// a pad edit undoes too
	a.pslot(5).Level = 0.3
	a.histPoke()
	a.histTick(time.Now().Add(3 * time.Second))
	a.histUndo()
	if a.pslot(5).Level == 0.3 {
		t.Fatal("pad edit not undone")
	}
}

// 0.9.46: SHIFT + LOOP in CHOP: the PAD MAP
func TestPadMap(t *testing.T) {
	a, _ := chopApp(t)
	a.shift = true
	a.onButton(controls.BtnLoop, true)
	a.shift = false
	if a.smp.view != smpMap {
		t.Fatal("SHIFT + LOOP should open the pad map")
	}
	a.draw()
	a.onButton(controls.BtnScreenRight, true)
	if a.pads.bank != 1 {
		t.Fatal("right: next bank")
	}
	a.onButton(controls.BtnScreenLeft, true)
	a.smpData(1)
	if a.smp.sel != 1 {
		t.Fatal("DATA picks the pad")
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
