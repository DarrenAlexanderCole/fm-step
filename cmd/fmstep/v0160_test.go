package main

import (
	"math"
	"math/rand"
	"path/filepath"
	"testing"

	"fmstep/internal/controls"
)

// 0.16.0 HITS: the kicks at low sensitivity; the small hats before them too
// at full; each cut just ahead of its attack
func TestHitsOnsets(t *testing.T) {
	p := filepath.Join(t.TempDir(), "loop.wav")
	hits := []float64{0.5, 1.0, 1.5, 2.0}
	writeDrumWav(t, p, 2.5, hits, true)
	s := scanHits(p, 0, 0)
	got := s.onsets(p, 0, 0)
	if len(got) != 4 {
		t.Fatalf("sensitivity 0: %v", got)
	}
	for k, h := range hits {
		if got[k] < h-0.0016 || got[k] > h+0.0001 {
			t.Errorf("kick %.1f cut at %.5f", h, got[k])
		}
	}
	if got := s.onsets(p, 0, 1); len(got) != 8 {
		t.Fatalf("sensitivity 1: kicks and hats, got %v", got)
	}
	// a part of the file: times into it
	s2 := scanHits(p, 0.8, 1.0)
	if got := s2.onsets(p, 0.8, 0); len(got) != 2 || math.Abs(got[0]-0.2) > 0.002 || math.Abs(got[1]-0.7) > 0.002 {
		t.Fatalf("part: %v", got)
	}
}

// 0.16.0 HITS on a varied break (kicks, snares, hats, soft attacks at
// different levels over a floor): at 70% nearly every hit, just ahead of
// its attack, and few cuts on nothing
func TestHitsVariedBreak(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	const secs = 12.0
	n := int(secs * 48000)
	x := make([]float64, n)
	for i := range x {
		x[i] = (rng.Float64()*2 - 1) * 0.003
	}
	var hits []float64
	for h := 0.25; h < secs-0.3; h += 0.125 + 0.125*float64(rng.Intn(2)) {
		hits = append(hits, h)
		i0 := int(math.Round(h * 48000))
		amp := 0.2 + rng.Float64()*0.75
		kind := rng.Intn(4)
		ph := rng.Float64() * 2 * math.Pi
		for i := i0; i < n && i < i0+12000; i++ {
			tt := float64(i-i0) / 48000
			var v float64
			switch kind {
			case 0:
				v = math.Sin(2*math.Pi*(55+90*math.Exp(-tt/0.01))*tt+ph) * math.Exp(-tt/0.06)
			case 1:
				v = 0.5*math.Sin(2*math.Pi*190*tt+ph)*math.Exp(-tt/0.04) + 0.6*(rng.Float64()*2-1)*math.Exp(-tt/0.05)
			case 2:
				v = (rng.Float64()*2 - 1) * math.Exp(-tt/0.015) * 0.5
			default:
				v = math.Sin(2*math.Pi*140*tt+ph) * math.Min(1, tt/0.002) * math.Exp(-tt/0.05)
			}
			x[i] += amp * v
		}
	}
	p := filepath.Join(t.TempDir(), "break.wav")
	writeWavF(t, p, x)
	got := scanHits(p, 0, 0).onsets(p, 0, 0.7)
	on, extra := 0, 0
	for _, g := range got {
		near := false
		for _, h := range hits {
			if g >= h-0.002 && g <= h+0.0016 {
				near = true
			}
		}
		if near {
			on++
		} else {
			extra++
		}
	}
	t.Logf("%d hits: %d cut on them, %d elsewhere", len(hits), on, extra)
	if on < len(hits)*90/100 || extra > len(hits)/20 {
		t.Fatalf("%d of %d on the hits, %d elsewhere", on, len(hits), extra)
	}
}

// 0.16.0: CHOP opens in MAKE on the hits; K2 changes how many, K1 the way
// (EVEN); PUSH keeps them: onto the pads from pad 1, MUTE GROUP 1
func TestChopMakesSlicesOnHits(t *testing.T) {
	a, _ := chopApp(t)
	wav := filepath.Join(t.TempDir(), "break.wav")
	hits := []float64{0.5, 1.0, 1.5, 2.0}
	writeDrumWav(t, wav, 2.5, hits, true)
	a.pui.bstart, a.pui.bwin = 0, 2.5
	a.char["cut_sens"] = 0
	a.browseChop(wav)
	ms := a.prtsSorted()
	if !a.in.prtsMake || len(ms) != 4 || math.Abs(ms[1].secs-1.0) > 0.002 || ms[0].slot != a.slotIdx(0) || ms[3].slot != a.slotIdx(3) {
		t.Fatalf("make %t slices %v", a.in.prtsMake, ms)
	}
	shotPNG(t, a, "v0160-make-hits")
	a.onKnob(1, 0)
	knobSweep(a, 1, 127) // SENSITIVITY up: the hats too
	if n := len(a.prtsSorted()); n != 8 {
		t.Fatalf("sensitivity 100%%: %d slices", n)
	}
	knobSweep(a, 1, 0)
	a.onKnob(0, 0)
	knobSweep(a, 0, 64) // K1: EVEN (16)
	if a.makeMode() != makeEven || len(a.prtsSorted()) != 16 {
		t.Fatalf("EVEN: mode %d slices %d", a.makeMode(), len(a.prtsSorted()))
	}
	knobSweep(a, 0, 0) // back to HITS
	a.onButton(controls.BtnDataPush, true)
	if a.in.prtsMake {
		t.Fatal("PUSH keeps")
	}
	p2 := a.pslot(a.slotIdx(1))
	if p2.Path != wav || math.Abs(p2.Start-1.0) > 0.002 || p2.Group != 1 || !a.pslot(a.slotIdx(5)).empty() {
		t.Fatalf("pad 2: %+v, pad 6 %+v", p2, a.pslot(a.slotIdx(5)))
	}
}
