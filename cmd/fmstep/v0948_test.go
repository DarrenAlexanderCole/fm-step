package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

func feedSampleIn(a *app, pk float64) {
	a.dsp.inMu.Lock()
	a.dsp.inPk, a.dsp.inAt, a.dsp.inSrcSeen, a.dsp.inState = [2]float64{pk, pk * 0.85}, time.Now(), a.inSrc(), 1
	a.dsp.inMu.Unlock()
	hex := ""
	for b := 0; b < 32; b++ {
		v := 210 - b*4 + (b%4)*9
		hex += fmt.Sprintf("%02x", v)
	}
	a.dsp.parseINA("INA " + hex + " 21 82 1240 74 -14.0")
}

// 0.9.48: SAMPLE IN never starts heard: MONITOR is off on every visit, PUSH
// turns it on, and the engine gets 0 until then.
func TestSampleInMonitorOffOnOpen(t *testing.T) {
	a, w := chopApp(t)
	a.tourDone = true
	a.char["in_mon"] = 1
	w.Reset()
	a.smpEnter(smpRecIn)
	if a.in.monOn {
		t.Fatal("monitor on when SAMPLE IN opened")
	}
	if !sentHas(w, "INMON 0.000") || !sentHas(w, "INACT 1") {
		t.Fatalf("sent %q", w.String())
	}
	a.smpPush()
	if !a.in.monOn || !sentHas(w, "INMON 1.000") {
		t.Fatalf("PUSH: mon %t sent %q", a.in.monOn, w.String())
	}
	a.samplerOpen(smpShaper)
	a.smpEnter(smpRecIn)
	if a.in.monOn {
		t.Fatal("monitor stayed on across visits")
	}
	feedSampleIn(a, 0.4)
	shotPNG(t, a, "v0948-samplein")
	a.smpPush()
	a.char["in_gain"] = 12
	feedSampleIn(a, 0.95)
	shotPNG(t, a, "v0948-samplein-hot-monitor")
}

// 0.9.48: K3 LENGTH: FREE (5 min) or beats / bars at the tempo; the engine is
// told the exact frames.
func TestSampleInLength(t *testing.T) {
	a, w := chopApp(t)
	a.tourDone = true
	a.proj.G["tempo"] = 120
	a.smpEnter(smpRecIn)
	if a.inLenSecs() != 300 {
		t.Fatalf("free %.1f", a.inLenSecs())
	}
	for i := 0; i < 18; i++ { // three steps: 1 BEAT, 2 BEATS, 1 BAR
		a.inKnob(2, 1)
	}
	if inLens[a.inLen()].name != "1 BAR" || a.inLenSecs() != 2 {
		t.Fatalf("len %s %.2f", inLens[a.inLen()].name, a.inLenSecs())
	}
	w.Reset()
	a.recInToggle()
	if !sentHas(w, fmt.Sprintf("PREC %d 96000", a.padSel())) {
		t.Fatalf("sent %q", w.String())
	}
	a.dsp.pads.mu.Lock()
	a.dsp.pads.recLen = 96000
	a.dsp.pads.mu.Unlock()
	feedSampleIn(a, 0.3)
	a.draw() // reaching the length stops it
	if !a.pads.recStop {
		t.Fatal("did not stop at the length")
	}
	shotPNG(t, a, "v0948-samplein-saving")
}

// 0.9.48: ONESHOT LOOP is the fourth play mode.
func TestOneShotLoopMode(t *testing.T) {
	a, w := chopApp(t)
	i := a.padSel()
	s := a.pslot(i)
	s.Env.Mode = 2
	a.pui.page = pageEnv
	w.Reset()
	a.smpScreen(0)
	if s.Env.Mode != 3 || smpMotions[3] != "1SHOT LOOP" {
		t.Fatalf("mode %d", s.Env.Mode)
	}
	if !sentHas(w, fmt.Sprintf("PSET %d ", i)) {
		t.Fatal("not sent")
	}
	shotPNG(t, a, "v0948-oneshot-loop")
	a.smpScreen(0)
	if s.Env.Mode != 0 {
		t.Fatalf("wrap %d", s.Env.Mode)
	}
}

func sentHas(w *capWC, sub string) bool { return strings.Contains(w.String(), sub) }

// 0.9.48: 128 patterns in banks A-H; LEFT / RIGHT / DATA / PAD BANK move the
// bank; a pad picks bank*16+pad; the project keeps them (and skips empty banks).
func TestPatternBanks(t *testing.T) {
	a, w := chopApp(t)
	a.shift = true
	a.onButton(controls.BtnLoop, true)
	a.shift = false
	if a.mode != modePatterns {
		t.Fatal("not PATTERNS")
	}
	a.onButton(controls.BtnScreenRight, true)
	a.onButton(controls.BtnScreenRight, true)
	if a.sq.patBank != 2 {
		t.Fatalf("bank %d", a.sq.patBank)
	}
	w.Reset()
	a.onPad(4, 100, true)
	a.onPad(4, 0, false)
	if a.proj.Sel != 36 || !sentHas(w, "PAT 36") || patName(36) != "C5" {
		t.Fatalf("sel %d %q", a.proj.Sel, w.String())
	}
	a.proj.Pat[36].S[0][0] = seq.Step{On: true, Note: 60, Vel: 0.8, Gate: 0.5}
	a.proj.Pat[36].Len = 32
	shotPNG(t, a, "v0948-patterns-bank-c")
	b, err := json.Marshal(a.proj)
	if err != nil {
		t.Fatal(err)
	}
	var j struct {
		Patterns []json.RawMessage `json:"patterns"`
	}
	json.Unmarshal(b, &j)
	if len(j.Patterns) != 37 {
		t.Fatalf("patterns written %d", len(j.Patterns))
	}
	var p seq.Project
	if err := json.Unmarshal(b, &p); err != nil || !p.Pat[36].S[0][0].On || p.Pat[36].Len != 32 || p.Sel != 36 {
		t.Fatalf("round trip: %v", err)
	}
	a.onButton(controls.BtnPadBank, true)
	if a.sq.patBank != 3 {
		t.Fatalf("PAD BANK: bank %d", a.sq.patBank)
	}
	// SHIFT + LOOP again: that bank's PAD MAP
	a.shift = true
	a.onButton(controls.BtnLoop, true)
	a.shift = false
	if a.smp.view != smpMap || a.pads.bank != 3 {
		t.Fatalf("pad map view %d bank %d", a.smp.view, a.pads.bank)
	}
	a.shift = true
	a.onButton(controls.BtnLoop, true) // and back to PATTERNS, on the playing pattern's bank
	a.shift = false
	if a.mode != modePatterns || a.sampOn() || a.sq.patBank != 2 {
		t.Fatalf("back: mode %d bank %d", a.mode, a.sq.patBank)
	}
}

// 0.9.48: a tap on LOOP keeps PATTERN LENGTH up (in CHOP too); pads set it;
// another tap closes it.
func TestLoopTapShowsLength(t *testing.T) {
	a, _ := chopApp(t)
	a.onButton(controls.BtnLoop, true)
	a.onButton(controls.BtnLoop, false)
	if !a.sq.loopOpen || !a.loopShown() || !a.sampOn() {
		t.Fatalf("open %t shown %t samp %t", a.sq.loopOpen, a.loopShown(), a.sampOn())
	}
	shotPNG(t, a, "v0948-loop-length-over-chop")
	p := a.livePattern()
	l0 := a.proj.Pat[p].Len
	a.onPad(15, 100, true) // +1
	a.onPad(15, 0, false)
	if a.proj.Pat[p].Len != l0+1 {
		t.Fatalf("len %d", a.proj.Pat[p].Len)
	}
	if !a.sq.loopOpen {
		t.Fatal("closed by a pad")
	}
	a.onButton(controls.BtnLoop, true)
	a.onButton(controls.BtnLoop, false)
	if a.sq.loopOpen || a.loopShown() {
		t.Fatal("second tap did not close it")
	}
}

// 0.9.48: NOTE REPEAT: a tap steps the rate; held + pad repeats in the engine;
// SHIFT + NOTE REPEAT is the DUB THROW.
func TestNoteRepeat(t *testing.T) {
	a, w := chopApp(t)
	w.Reset()
	a.onButton(controls.BtnNoteRepeat, true)
	a.onButton(controls.BtnNoteRepeat, false)
	if nrRates[a.nr.rate].name != "1/16T" || !sentHas(w, "NRR 0.6667") {
		t.Fatalf("rate %s %q", nrRates[a.nr.rate].name, w.String())
	}
	w.Reset()
	a.onButton(controls.BtnNoteRepeat, true)
	a.onPad(2, 100, true)
	if !sentHas(w, fmt.Sprintf("NRON %d 38 ", 8+a.pads.bank)) {
		t.Fatalf("no NRON: %q", w.String())
	}
	a.onPad(2, 0, false)
	if !sentHas(w, "NROFF") {
		t.Fatal("no NROFF")
	}
	a.onPad(3, 100, true)
	a.onButton(controls.BtnNoteRepeat, false)
	if !sentHas(w, "NRSTOP") || nrRates[a.nr.rate].name != "1/16T" {
		t.Fatalf("release: %q rate %s", w.String(), nrRates[a.nr.rate].name)
	}
	w.Reset()
	a.shift = true
	a.onButton(controls.BtnNoteRepeat, true)
	a.shift = false
	a.onButton(controls.BtnNoteRepeat, false)
	if !strings.Contains(w.String(), "throw 1") || !strings.Contains(w.String(), "throw 0") {
		t.Fatalf("throw: %q", w.String())
	}
}

// 0.9.48: SHIFT + ERASE in CHOP: copy a pad (to another bank too).
func TestPadCopy(t *testing.T) {
	a, _ := chopApp(t)
	a.pslot(1).Level, a.pslot(1).Env.Mode = 0.33, 3
	f := defaultPadFx()
	f.DAmt = 0.6
	a.pslot(1).Fx = &f
	a.shift = true
	a.onButton(controls.BtnErase, true)
	a.onButton(controls.BtnErase, false)
	if !a.pcopy.on {
		t.Fatal("copy did not start")
	}
	a.onPad(1, 100, true) // 0.9.49: SHIFT still held: the pad still picks
	a.onPad(1, 0, false)
	a.shift = false
	if a.pcopy.src != 1 {
		t.Fatalf("src %d (SHIFT + pad went elsewhere)", a.pcopy.src)
	}
	a.pads.bank = 2
	a.onPad(5, 100, true)
	a.onPad(5, 0, false)
	d := a.pslot(2*16 + 5)
	if a.pcopy.on || d.Name != "SNARE" || d.Level != 0.33 || d.Env.Mode != 3 || d.Fx == nil || d.Fx.DAmt != 0.6 || d.Fx == a.pslot(1).Fx {
		t.Fatalf("copy: on %t %+v", a.pcopy.on, d)
	}
}
