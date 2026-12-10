package main

import (
	"fmt"
	"strings"
	"testing"

	"fmstep/internal/sound"
)

// 0.14.4: NERD (the Nord Electro's organs) takes ADDITIVE's place, track 1; its
// drawbars rest on 0..8 and the picture shows the registration.
func TestNerd(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.selectTrack(0)
	a.instLoad(0, 0)
	if got := a.trackName(0); got != "NERD" {
		t.Fatalf("track 1 name %q, want NERD", got)
	}
	want := []string{"GOSPEL B3", "JAZZ PERC", "ROCK FAST", "VOX CONTI", "FARF BUZZ", "CHAPEL PIPE"}
	if n := len(sound.InstSounds[0]); n != len(want) {
		t.Fatalf("NERD has %d sounds", n)
	}
	for i, w := range want {
		a.instLoad(0, i)
		if a.preset.Name != w {
			t.Fatalf("sound %d is %q", i+1, a.preset.Name)
		}
		a.pageIdx = pageIndex("VOICE")
		shotPNG(t, a, "v0144-nerd-"+strings.ReplaceAll(w, " ", "")+"-VOICE")
	}
	a.instLoad(0, 0)
	if r := nerdReg(nerdBars(a.layerVals())); r != "888 000 000" {
		t.Fatalf("GOSPEL B3 registration %q", r)
	}
	a.pageIdx = pageIndex("VOICE")
	a.syncPages()
	if a.cur(0).label != "MODEL" || a.cur(0).show(a.val("v1")) != "B3" || a.cur(2).show(a.val("v3")) != "SLOW" {
		t.Fatalf("VOICE %q %q %q", a.cur(0).label, a.cur(0).show(a.val("v1")), a.cur(2).show(a.val("v3")))
	}
	a.instLoad(0, 1) // JAZZ PERC
	a.pageIdx = pageIndex("OSCILLATOR")
	a.oscLayerSel[0] = 0
	for l := 0; l < 4; l++ {
		a.syncPages()
		name := instDefs[0].osc[a.oscSel()].name
		if l < 3 && a.cur(0).show(a.val(a.cur(0).key)) != map[bool]string{true: "8", false: "0"}[l == 0] {
			t.Fatalf("layer %s K1 %q", name, a.cur(0).show(a.val(a.cur(0).key)))
		}
		shotPNG(t, a, fmt.Sprintf("v0144-nerd-osc%d-%s", l+1, strings.ReplaceAll(name, " ", "")))
		a.oscNext()
	}
}

// 0.14.4: 99OB (an OB-X8 voice) takes SUBTRACTIVE's place, track 2.
func TestOb(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.selectTrack(1)
	a.instLoad(1, 0)
	if got := a.trackName(1); got != "99OB" {
		t.Fatalf("track 2 name %q, want 99OB", got)
	}
	want := []string{"JUMP BRASS", "OB PAD", "SYNC SWEEP", "OB BASS", "XMOD KEYS"}
	if n := len(sound.InstSounds[1]); n != len(want) {
		t.Fatalf("99OB has %d sounds", n)
	}
	for i, w := range want {
		a.instLoad(1, i)
		if a.preset.Name != w {
			t.Fatalf("sound %d is %q", i+1, a.preset.Name)
		}
		a.pageIdx = pageIndex("VOICE")
		shotPNG(t, a, "v0144-99ob-"+strings.ReplaceAll(w, " ", "")+"-VOICE")
	}
	a.instLoad(1, 0)
	a.pageIdx = pageIndex("VOICE")
	a.shift = true
	a.syncPages()
	if a.cur(2).label != "TYPE" || a.cur(2).show(a.val("v4")) != "XA 4-POLE" {
		t.Fatalf("VOICE SHIFT + K3 %q %q", a.cur(2).label, a.cur(2).show(a.val("v4")))
	}
	a.shift = false
	a.instLoad(1, 2) // SYNC SWEEP
	a.pageIdx = pageIndex("OSCILLATOR")
	a.oscLayerSel[1] = 0
	for l := 0; l < 4; l++ {
		a.syncPages()
		name := instDefs[1].osc[a.oscSel()].name
		shotPNG(t, a, fmt.Sprintf("v0144-99ob-osc%d-%s", l+1, strings.ReplaceAll(name, " ", "")))
		a.oscNext()
	}
}

// 0.14.5: FM (the DX7: six operators, 32 algorithms) and WAVY (after the 3rd Wave: three
// wavetables layered) take FM SYNTH's and WAVETABLE's places, tracks 7 and 8.
func TestFmWavy(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	for _, c := range []struct {
		k     int
		name  string
		snds  []string
		hasAt int
	}{
		{6, "FM", []string{"E.PIANO 1", "TUB BELLS", "FM BASS", "DX BRASS", "MARIMBA"}, 6},
		{7, "WAVY", []string{"LUSH LAYERS", "PPG SWEEP", "VOX STEPS", "DIGI BELLS", "SYNC BASS", "PWM STRINGS"}, 6},
	} {
		a.selectTrack(c.k)
		if n := len(sound.InstSounds[c.k]); n != len(c.snds) {
			t.Fatalf("%s has %d sounds", c.name, n)
		}
		for i, w := range c.snds {
			a.instLoad(c.k, i)
			if a.preset.Name != w || a.trackName(c.k) != c.name {
				t.Fatalf("%s sound %d: %q, track %q", c.name, i+1, a.preset.Name, a.trackName(c.k))
			}
			a.pageIdx = pageIndex("VOICE")
			shotPNG(t, a, "v0145-"+strings.ToLower(c.name)+"-"+strings.ReplaceAll(w, " ", "")+"-VOICE")
		}
		if n := len(instDefs[c.k].osc); n != c.hasAt {
			t.Fatalf("%s has %d layers", c.name, n)
		}
		a.instLoad(c.k, 0)
		a.pageIdx = pageIndex("OSCILLATOR")
		a.oscLayerSel[c.k] = 0
		for l := 0; l < c.hasAt; l++ {
			a.syncPages()
			name := instDefs[c.k].osc[a.oscSel()].name
			shotPNG(t, a, fmt.Sprintf("v0145-%s-osc%d-%s", strings.ToLower(c.name), l+1, strings.ReplaceAll(name, " ", "")))
			a.oscNext()
		}
	}
	// the DX7's algorithm 32: six carriers, none modulating; 1: two stacks
	if dxCar[31] != 63 || dxCar[0] != 5 || dxRatio(1.0/31) != 1 || dxRatio(0) != 0.5 || dxRatio(14.0/31) != 14 {
		t.Fatal("DX tables / ratios")
	}
	// every algorithm: each modulator modulates a lower operator, each operator ends at a carrier
	for alg := 0; alg < 32; alg++ {
		for op := 0; op < 6; op++ {
			if dxCar[alg]&(1<<op) == 0 && dxMod[alg][op] == 0 {
				t.Errorf("algorithm %d: op %d is neither heard nor modulating", alg+1, op+1)
			}
			if dxMod[alg][op]>>op != 0 {
				t.Errorf("algorithm %d: op %d modulates upward", alg+1, op+1)
			}
		}
	}
}
