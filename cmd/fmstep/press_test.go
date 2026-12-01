package main

import (
	"testing"
	"time"
)

// TestPressMixer renders the MIXER face of the tracks view for the press page (FMSTEP_PREVIEW=dir).
func TestPressMixer(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modeTracks)
	a.ui.mixer = true
	lv := []float64{0.8, 0.7, 0.55, 0.75, 0.85, 0.6, 0.5, 0.65, 0.9, 0.7, 0.6, 0.5, 0.45, 0.7, 0.55, 0.6}
	pan := []float64{0.5, 0.35, 0.65, 0.5, 0.5, 0.25, 0.75, 0.5, 0.5, 0.4, 0.6, 0.5, 0.3, 0.7, 0.5, 0.5}
	for i := range a.proj.Tracks {
		if i < len(lv) {
			if a.proj.Tracks[i].Sound.P == nil {
				a.proj.Tracks[i].Sound.P = map[string]float64{}
			}
			a.proj.Tracks[i].Sound.P["level"], a.proj.Tracks[i].Sound.P["pan"] = lv[i], pan[i]
		}
		a.sq.flash[i] = time.Now().Add(-time.Duration(i*40) * time.Millisecond)
	}
	a.proj.Tracks[3].Muted = true
	a.sq.playing = true
	shotPNG(t, a, "press-mixer")
}
