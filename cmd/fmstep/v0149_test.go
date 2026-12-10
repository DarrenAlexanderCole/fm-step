package main

import "testing"

// 0.14.9: VOICES goes to 12 (a pool of 32), SHIFT + K3 on INSTRUMENT is
// UNISON (1-4 voices per note) and SHIFT + K2 its SPREAD.
func TestInstrumentUnison(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modePlay)
	a.selectTrack(0)
	a.instLoad(7, 0)
	a.pageIdx = pageIndex("INSTRUMENT")
	if v := a.cur(2); v.key != "voices" || v.max != 12 {
		t.Fatalf("K3 %q max %v, want voices 12", v.key, v.max)
	}
	a.shift = true
	if a.cur(2).key != "unison" || a.cur(1).key != "uni_spread" {
		t.Fatalf("SHIFT: K2 %q K3 %q", a.cur(1).key, a.cur(2).key)
	}
	a.shift = false
	if a.val("unison") != 1 {
		t.Fatalf("a factory sound starts at UNISON %v, want 1", a.val("unison"))
	}
	a.preset.P["voices"], a.preset.P["unison"] = 8, 3
	shotPNG(t, a, "v0149-instrument-unison")
}
