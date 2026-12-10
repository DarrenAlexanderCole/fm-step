package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"fmstep/internal/sound"
)

// 0.9.40: tracks 1-8 become the 8 instruments once (the session kept first),
// each with its own pages; the project settings sit under TAP TEMPO.
func TestInstrumentsMigrationAndPages(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.saveSessionNow()
	a.char["inst_0940"] = 0
	a.migrateInstruments()
	for i := 0; i < 8; i++ {
		s := a.proj.Tracks[i].Sound
		if s.P["engine"] != float64(sound.InstBase+i) {
			t.Fatalf("track %d engine %v", i+1, s.P["engine"])
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(a.projectPath()), "before_0.9.40", filepath.Base(a.projectPath()))); err != nil {
		t.Fatalf("session not kept: %v", err)
	}
	if a.trackName(1) != "99OB" { // 0.14.4: 99OB shows its own name
		t.Fatalf("track 2 name %q", a.trackName(1))
	}
	before := a.proj.Tracks[0].Sound.Name
	a.migrateInstruments() // only once
	if a.proj.Tracks[0].Sound.Name != before {
		t.Fatal("migrated twice")
	}
	for i := 0; i < 8; i++ {
		a.selectTrack(i)
		for _, pg := range []string{"INSTRUMENT", "VOICE", "OSCILLATOR", "LFO"} {
			a.pageIdx = pageIndex(pg)
			shotPNG(t, a, fmt.Sprintf("v0940-%d-%s", i+1, pg))
		}
	}
	// a CLASSIC sound: VOICE = the old SOUND knobs, OSCILLATOR = MODEL
	a.selectTrack(0)
	a.load(sound.Factory()[0])
	a.pageIdx = pageIndex("VOICE")
	if a.cur(0).key != "harmonics" {
		t.Fatalf("classic VOICE K1 %q", a.cur(0).key)
	}
	shotPNG(t, a, "v0940-classic-VOICE")
	a.pageIdx = pageIndex("OSCILLATOR")
	shotPNG(t, a, "v0940-classic-OSC")
	// TAP TEMPO held: K1 SWING, K2 REC QUANT, K3 USB LEVEL
	a.tapHeld = true
	sw := a.proj.G["swing"]
	a.onKnob(0, 0) // 0.9.43: swing starts off (0): pick it up from the bottom
	a.onKnob(0, 1)
	a.onKnob(0, 100)
	if a.proj.G["swing"] == sw {
		t.Fatal("K1 did not set SWING while TAP TEMPO was held")
	}
	shotPNG(t, a, "v0940-tap")
	a.tapHeld = false
}
