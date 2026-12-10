package main

import "testing"

// 0.14.6: ERASE + pad on the MIXER resets that track's effects; level, sends
// and the selected track stay.
func TestMixerResetTrackFx(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modeTracks)
	a.ui.mixer = true
	p := a.proj.Tracks[9].Sound.P
	p["tfx_damt"], p["tfx_ramt"], p["tfx_flp"], p["eq_low"], p["level"], p["reverb_send"] = 0.8, 0.6, 0.2, 0.9, 0.42, 0.7
	a.proj.Tracks[2].Sound.P["eq_high"] = 0
	a.sq.eraseHeld = true
	shotPNG(t, a, "v0146-mixer-erase")
	a.onSeqPad(9, 100, true)
	a.onSeqPad(2, 100, true)
	a.sq.eraseHeld = false
	if p["tfx_damt"] != 0 || p["tfx_ramt"] != 0 || p["tfx_flp"] != 1 || p["eq_low"] != 0.5 {
		t.Fatalf("T10 effects not reset: %v %v %v %v", p["tfx_damt"], p["tfx_ramt"], p["tfx_flp"], p["eq_low"])
	}
	if p["level"] != 0.42 || p["reverb_send"] != 0.7 {
		t.Fatalf("T10 level / send changed: %v %v", p["level"], p["reverb_send"])
	}
	if a.proj.Tracks[2].Sound.P["eq_high"] != 0.5 {
		t.Fatalf("T3 EQ not flat")
	}
	if a.proj.Track != 4 {
		t.Fatalf("selected track moved to %d", a.proj.Track+1)
	}
}
