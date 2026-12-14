package main

// 0.19.1: the PLAITS pictures. Every model draws, quiet and sounding, across its knobs; each has a
// tagline and three legends, and the legends (one over each knob) never run into each other.
// FMSTEP_SHOTS=dir go test ./cmd/fmstep -run TestPlaitsPictures saves each model's page.

import (
	"fmt"
	"math"
	"testing"
	"time"

	"fmstep/internal/gfx"
)

func TestPlaitsPictures(t *testing.T) {
	a := famApp(t)
	a.instLoad(0, 0)
	a.shift = true
	sweep(a, 0, false) // to PLAITS
	a.shift = false
	a.pageIdx = pageIndex("VOICE")
	knobs := [][3]float64{{0, 0, 0}, {1, 1, 1}, {0.5, 0.5, 0.5}, {0.13, 0.77, 0.52}, {0.9, 0.05, 0.31}}
	for e := 0; e < 24; e++ {
		m := plModels[e]
		if m == nil || m.tag == "" || m.leg == nil {
			t.Fatalf("%s: no tagline or legends", engineNames[e])
		}
		a.preset.P["engine"] = float64(e)
		a.syncPages()
		for _, live := range []bool{false, true} {
			for _, k := range knobs {
				a.preset.P["harmonics"], a.preset.P["timbre"], a.preset.P["morph"] = k[0], k[1], k[2]
				if live {
					a.dsp.mt.lv[a.proj.Track], a.dsp.mt.lvAt = 220, time.Now()
				} else {
					a.dsp.mt.lv[a.proj.Track] = 0
				}
				for f := 0; f < 3; f++ {
					a.dirty = true
					a.draw()
				}
				leg := m.leg(k[0], k[1], k[2])
				end := gx0
				for i, s := range leg {
					if s == "" {
						t.Fatalf("%s %v: legend %d empty", engineNames[e], k, i)
					}
					w := gfx.Small.Width(s)
					lx := math.Max(gx0+10, math.Min(gx1-4-w, plKnobX[i]-w/2+4))
					if lx-8 < end {
						t.Errorf("%s %v: legend %q runs into the one before", engineNames[e], k, s)
					}
					end = lx + w
				}
			}
		}
		famShot(t, a, fmt.Sprintf("plaits-%02d", e))
	}
	for e := 0; e < 24; e++ {
		if gx0+4+gfx.Small.Width(engineNames[e])+6+gfx.Small.Width(plModels[e].tag) > gx1-4-7*5-8 {
			t.Errorf("%s: name and tagline run into the model map", engineNames[e])
		}
	}
}

// SPEECH's word, drawn big, fits between the mouth and the formants, every word of every bank.
func TestSpeechWordsFit(t *testing.T) {
	for _, bank := range plSpBanks {
		for _, w := range bank {
			if gx0+80+plSpFont(w).Width(w) > gx1-106 {
				t.Errorf("%q is too wide for SPEECH's picture", w)
			}
		}
	}
}
