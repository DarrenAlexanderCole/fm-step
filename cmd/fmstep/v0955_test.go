package main

import (
	"strings"
	"testing"
)

func fxPick(a *app, key string) {
	for i, ft := range faderTargets {
		if ft.key == key {
			a.selectFader(i)
		}
	}
}

// 0.9.55: DATA in the EFFECTS view sets the picked effect's second setting
func TestFxData(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	w := &capWC{}
	a.dsp.in = w
	a.setMode(modeFX)
	fxPick(a, "fx_lp")
	for i := 0; i < 20; i++ {
		a.fxData(1)
	}
	if v := a.fxAltVal(fxAlts["fx_lp"]); v < 0.39 || v > 0.41 {
		t.Fatalf("LP resonance %.2f", v)
	}
	if !strings.Contains(w.String(), "fx_lp_res") {
		t.Fatal("resonance not sent")
	}
	a.fxPush()
	if a.fxAltVal(fxAlts["fx_lp"]) != 0 {
		t.Fatal("PUSH should reset the resonance")
	}
	fxPick(a, "fx_space")
	a.shift = true
	a.fxData(1)
	a.shift = false
	if a.fxAltVal(dlyTime) != 3 {
		t.Fatalf("SHIFT + DATA: delay time %v, want 1/4 (3)", a.fxAltVal(dlyTime))
	}
	a.fxData(-5)
	if v := a.fxAltVal(fxAlts["fx_space"]); v < 0.39 || v > 0.41 {
		t.Fatalf("repeats %.2f", v)
	}
	fxPick(a, "fx_slicer")
	a.fxData(3)
	if fxAltShow(fxAlts["fx_slicer"], a.fxAltVal(fxAlts["fx_slicer"])) != "1/16" {
		t.Fatal("slicer rate should be 1/16")
	}
	fxPick(a, "fx_wash")
	for i := 0; i < 40; i++ {
		a.fxData(1)
	}
	a.fxGoal[5], a.fxNow[5] = 0.7, 0.7
	a.fxGoal[6], a.fxNow[6] = 0.5, 0.5
	fxPick(a, "fx_pan")
	a.fxData(-10)
	if g := a.fxGoal[6]; g < 0.29 || g > 0.31 {
		t.Fatalf("pan goal %.2f", g)
	}
	shotPNG(t, a, "v0955-effects")
	a.fxPush()
	if a.fxGoal[6] != 0.5 {
		t.Fatal("PUSH: pan centre")
	}
}
