package main

import "testing"

// 0.18.2: SAMPLE IN's target pad: purple while waiting, red only while recording.
func TestRecInPadColour(t *testing.T) {
	a := testApp()
	purple := func(r, g, b byte) bool { return b > r && b > 40 }
	if r, g, b := a.recInPadColour(); !purple(r, g, b) {
		t.Fatalf("picked: %d %d %d, want purple", r, g, b)
	}
	a.pads.recOn = true
	a.dsp.pads.recWait = true
	if r, g, b := a.recInPadColour(); !purple(r, g, b) || b < 100 {
		t.Fatalf("armed, waiting: %d %d %d, want bright purple", r, g, b)
	}
	a.dsp.pads.recWait = false
	if r, g, b := a.recInPadColour(); r != 127 || g != 0 || b != 0 {
		t.Fatalf("recording: %d %d %d, want red", r, g, b)
	}
}
