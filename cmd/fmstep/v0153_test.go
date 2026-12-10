package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

// 0.15.3: GLOBAL's ROOM row has the selected track's SPEAKER on K2 and where
// it stands on SHIFT + K2 (they were only on the mixer); a sample track has
// no speaker.
func TestRoomRowSpeaker(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modeRack)
	a.ui.rackFace, a.ui.globSlot = 1, rowRoom
	a.selectTrack(2)
	if p := a.rackParams(); p[1].key != "speaker" {
		t.Fatalf("ROOM K2: %q", p[1].key)
	}
	a.ccKnown[17], a.lastCC[17] = true, 0
	for v := 3; v <= 60; v += 3 {
		a.onKnob(1, v)
	}
	if a.val("speaker") < 2 {
		t.Fatalf("K2 on the ROOM row: speaker %v", a.val("speaker"))
	}
	a.shift = true
	if p := a.rackParams(); p[1].key != "room_pos" {
		t.Fatalf("ROOM SHIFT + K2: %q", p[1].key)
	}
	a.shift = false
	shotPNG(t, a, "v0153-global-room-speaker")
	a.selectTrack(9)
	if p := a.rackParams(); p[1].key != "" {
		t.Fatalf("a sample track's ROOM K2: %q", p[1].key)
	}
}

// 0.15.3: a MIXTAPE take on a pad comes back at the level it was recorded
// (MASTER LEVEL and the take's LEVEL undone, the pads' half made up)
func TestTakeTrim(t *testing.T) {
	a := newTestApp(t)
	c := &capture{}
	a.dsp = &dsp{in: c}
	a.char["bus_level"], a.char["mt_lvl"], a.char["mt_pad"] = 1, 24.0/36, 0 // +6 dB, 0 dB
	tk := filepath.Join(t.TempDir(), "MIXTAPE", "take 001.wav")
	writeTestTake(t, tk, 0.5)
	if got := a.takeTrim(tk); math.Abs(got-1/(0.8*0.5*math.Pow(10, 6.0/20))) > 1e-6 {
		t.Fatalf("trim at +6 dB: %v", got)
	}
	a.char["bus_level"] = 0.8 // 0 dB
	if got := a.takeTrim(tk); math.Abs(got-2.5) > 1e-6 {
		t.Fatalf("trim at 0 dB: %v", got)
	}
	if got := a.takeTrim(filepath.Join(t.TempDir(), "kicks", "k.wav")); got != 0 {
		t.Fatalf("a sound that isn't a take: %v", got)
	}
	a.padAssign(3, tk, 0, 0)
	if s := a.pslot(3); s.Trim != 2.5 {
		t.Fatalf("the pad's trim: %v", s.Trim)
	}
	if j := strings.Join(c.lines, ""); !strings.Contains(j, " 2.5000") {
		t.Fatalf("PSET without the trim: %q", c.lines)
	}
}
