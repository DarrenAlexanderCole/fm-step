package main

import (
	"strings"
	"testing"

	"fmstep/internal/controls"
)

// 0.9.54: the fader's DELAY and REVERB (were SPACE ECHO and REVERB WASH)
func TestFaderNames(t *testing.T) {
	if faderTargets[4].label != "DELAY" || faderTargets[5].label != "REVERB" {
		t.Fatalf("names: %s, %s", faderTargets[4].label, faderTargets[5].label)
	}
}

// 0.9.54: VOLUME: DATA picks MASTER / a track, the fader picks the level up, PUSH: MASTER
func TestVolumeTarget(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	w := &capWC{}
	a.dsp.in = w
	vi := len(faderTargets) - 1
	a.selectFader(vi)
	a.setMode(modeFX)
	if !a.volOwnsData() {
		t.Fatal("VOLUME in the EFFECTS view should own DATA")
	}
	a.volStep(1)
	a.volStep(1) // T2
	if a.volTarget() != 1 {
		t.Fatalf("target %d, want T2 (1)", a.volTarget())
	}
	a.setTrackLevel(1, 0.6)
	shotPNG(t, a, "v0954-volume-t2")
	// fader far below: nothing until it passes 0.6
	a.ccKnown[controls.CCFader], a.lastCC[controls.CCFader] = true, 10
	a.onFader(11, 10)
	if lv := a.trackLevel(1); lv != 0.6 {
		t.Fatalf("level jumped to %.2f before the fader got there", lv)
	}
	for v := 12; v <= 90; v++ {
		a.onFader(v, v-1)
	}
	if lv := a.trackLevel(1); lv < 0.69 || lv > 0.72 {
		t.Fatalf("level %.2f, want the fader's 90/127", lv)
	}
	if !strings.Contains(w.String(), "T 1 level") {
		t.Fatal("track level not sent to the engine")
	}
	before := a.fxGoal[vi]
	a.onButton(controls.BtnDataPush, true)
	a.onButton(controls.BtnDataPush, false)
	if a.volTarget() != -1 {
		t.Fatal("PUSH should bring VOLUME back to MASTER")
	}
	if a.fxGoal[vi] != before {
		t.Fatal("going to MASTER moved the master volume")
	}
	a.volStep(-1) // wraps to T16
	if a.volTarget() != 15 {
		t.Fatalf("MASTER - 1 = %d, want T16", a.volTarget())
	}
}
