package main

import (
	"fmt"
	"strings"
	"testing"

	"fmstep/internal/sound"
)

// 0.14.0: THUD (the BASS redone after the Minitaur) shows its own name on the
// track, its four sounds load, and its pages draw (FMSTEP_PREVIEW=dir for PNGs).
func TestThud(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.selectTrack(2)
	a.instLoad(2, 0)
	if got := a.trackName(2); got != "THUD" {
		t.Fatalf("track 3 name %q, want THUD", got)
	}
	if a.preset.Name != "TAURUS" {
		t.Fatalf("first THUD sound %q", a.preset.Name)
	}
	if n := len(sound.InstSounds[2]); n != 4 {
		t.Fatalf("THUD has %d sounds", n)
	}
	for _, pg := range []string{"INSTRUMENT", "VOICE"} {
		a.pageIdx = pageIndex(pg)
		shotPNG(t, a, "v0140-thud-"+pg)
	}
	a.pageIdx = pageIndex("OSCILLATOR")
	for l := 0; l < 3; l++ {
		a.syncPages()
		name := instDefs[2].osc[a.oscSel()].name
		shotPNG(t, a, fmt.Sprintf("v0140-thud-osc%d-%s", l+1, strings.ReplaceAll(name, " ", "")))
		if l < 2 && !a.oscNext() {
			t.Fatal("THUD has more than one layer")
		}
	}
	a.instLoad(2, 3) // GROWL: both VCOs flat out
	a.oscLayerSel[2] = 1
	a.syncPages()
	shotPNG(t, a, "v0140-thud-growl-mix")
}

// 0.14.0: MOD26 (the ARP 2600's prewired voice) takes MONO SYNTH's place, track 6.
func TestMod26(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.selectTrack(5)
	a.instLoad(5, 0)
	if got := a.trackName(5); got != "MOD26" {
		t.Fatalf("track 6 name %q, want MOD26", got)
	}
	if n := len(sound.InstSounds[5]); n != 5 {
		t.Fatalf("MOD26 has %d sounds", n)
	}
	a.instLoad(5, 1) // BLEEPS: S&H up
	for _, pg := range []string{"INSTRUMENT", "VOICE"} {
		a.pageIdx = pageIndex(pg)
		shotPNG(t, a, "v0140-mod26-"+pg)
	}
	a.pageIdx = pageIndex("OSCILLATOR")
	a.oscLayerSel[5] = 0
	for l := 0; l < 4; l++ {
		a.syncPages()
		name := instDefs[5].osc[a.oscSel()].name
		shotPNG(t, a, fmt.Sprintf("v0140-mod26-osc%d-%s", l+1, strings.ReplaceAll(name, " ", "")))
		a.oscNext()
	}
	a.instLoad(5, 2) // RING BELL
	a.oscLayerSel[5] = 3
	a.syncPages()
	shotPNG(t, a, "v0140-mod26-ring-mod")
}

// 0.14.0: DRUM (after the Pulsar-23) takes GRANULAR's place, track 5. The sound
// (INSTRUMENT K2) is the piece; each piece names its own knobs.
func TestDrum(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.selectTrack(4)
	want := []string{"KICK", "SNARE", "HAT", "TOM", "SHAKER", "CYMBAL"}
	if n := len(sound.InstSounds[4]); n != len(want) {
		t.Fatalf("DRUM has %d sounds", n)
	}
	k2 := map[string]string{"KICK": "PITCH", "SNARE": "BODY", "HAT": "WARP", "TOM": "PITCH", "SHAKER": "WARP", "CYMBAL": "WARP"}
	for i, w := range want {
		a.instLoad(4, i)
		if a.preset.Name != w || drumPiece(a.val("x33")) != i {
			t.Fatalf("sound %d: %q piece %d", i+1, a.preset.Name, drumPiece(a.val("x33")))
		}
		if got := a.trackName(4); got != "SM23" { // 0.17.1: DRUM is now SM23
			t.Fatalf("track 5 name %q, want DRUM", got)
		}
		a.pageIdx = pageIndex("VOICE")
		a.syncPages()
		if a.cur(1).label != k2[w] {
			t.Fatalf("%s: VOICE K2 %q", w, a.cur(1).label)
		}
		shotPNG(t, a, "v0140-drum-"+w+"-VOICE")
		a.pageIdx = pageIndex("OSCILLATOR")
		a.syncPages()
		shotPNG(t, a, "v0140-drum-"+w+"-OSC")
	}
}

// 0.14.2: FBOX (after the Fusebox) takes NOISE's place, track 4.
func TestFbox(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.selectTrack(3)
	a.instLoad(3, 0)
	if got := a.trackName(3); got != "FBOX" {
		t.Fatalf("track 4 name %q, want FBOX", got)
	}
	if n := len(sound.InstSounds[3]); n != 5 {
		t.Fatalf("FBOX has %d sounds", n)
	}
	a.pageIdx = pageIndex("VOICE")
	a.syncPages()
	if a.cur(2).label != "MODE" || a.cur(2).show(a.val("v3")) != "LP" {
		t.Fatalf("VOICE K3 %q %q", a.cur(2).label, a.cur(2).show(a.val("v3")))
	}
	for i, w := range []string{"FUSE BASS", "SYNC LEAD", "XMOD ZAP", "NOTCH WAH", "TRILL"} {
		a.instLoad(3, i)
		if a.preset.Name != w {
			t.Fatalf("sound %d is %q", i+1, a.preset.Name)
		}
		a.pageIdx = pageIndex("VOICE")
		shotPNG(t, a, "v0142-fbox-"+strings.ReplaceAll(w, " ", "")+"-VOICE")
	}
	a.instLoad(3, 1) // SYNC LEAD
	a.pageIdx = pageIndex("OSCILLATOR")
	a.oscLayerSel[3] = 0
	for l := 0; l < 4; l++ {
		a.syncPages()
		name := instDefs[3].osc[a.oscSel()].name
		shotPNG(t, a, fmt.Sprintf("v0142-fbox-osc%d-%s", l+1, strings.ReplaceAll(name, " ", "")))
		a.oscNext()
	}
	a.instLoad(3, 2) // XMOD ZAP
	a.oscLayerSel[3] = 0
	a.syncPages()
	shotPNG(t, a, "v0142-fbox-xmod")
}
