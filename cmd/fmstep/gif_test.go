package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fmstep/internal/panel"
	"fmstep/internal/seq"
)

// TestGifFrames renders short frame sequences of the interface in motion for
// the README and the press page (set FMSTEP_GIF=dir; tools/make_gifs.py turns
// them into GIFs). The spectrum is synthetic; the drawing code is the app's.
func TestGifFrames(t *testing.T) {
	dir := os.Getenv("FMSTEP_GIF")
	if dir == "" {
		t.Skip("set FMSTEP_GIF")
	}
	a := &app{scr: panel.NewMemScreen(320, 240), held: map[int]int{}, user: t.TempDir(), dsp: &dsp{in: nopWC{io.Discard}}}
	a.proj = seq.Default()
	a.proj.Track = 4
	a.preset = &a.proj.Tracks[4].Sound
	a.char = map[string]float64{}
	for k, v := range charDefaults {
		a.char[k] = v
	}
	a.tourDone = true
	pressInstruments(a)
	for i, ft := range faderTargets {
		a.fxNow[i], a.fxGoal[i] = ft.neutral, ft.neutral
	}
	p := &a.proj.Pat[0]
	// a moving synthetic spectrum: kick pulses on the beat, mids breathe
	spec := func(k int, lowCut float64) {
		ph := float64(k%8) / 8
		kick := math.Exp(-ph * 5)
		for b := 0; b < 48; b++ {
			f := specFreq(float64(b))
			v := -34 - 9*math.Log2(f/80)*0.55 + 5*math.Sin(float64(b)*1.7+float64(k)*0.4) + 3*math.Cos(float64(b)*0.6-float64(k)*0.25)
			if f < 140 {
				v = -30 + 22*kick + 3*math.Sin(float64(b))
			}
			if f < 300 {
				v -= lowCut * (1 - f/300) * 40
			}
			a.dsp.spec[b] = math.Max(-88, v)
		}
		a.dsp.peakL, a.dsp.peakR, a.dsp.specAt = 0.3+0.4*kick, 0.28+0.4*kick, time.Now()
		ms := 0.01 + 0.02*kick // mix readings for the visualizer (0.9.59)
		a.dsp.mix = append(a.dsp.mix, mixSample{time.Now(), ms * 1.3, ms, ms * 0.9, ms * 0.75, 0.3 + 0.4*kick})
	}
	shot := func(seqName string, i int) {
		a.draw()
		img := image.NewRGBA(image.Rect(0, 0, 320, 240))
		for y := 0; y < 240; y++ {
			for x := 0; x < 320; x++ {
				c := a.scr.RGB(x, y)
				img.Set(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
			}
		}
		os.MkdirAll(filepath.Join(dir, seqName), 0755)
		f, _ := os.Create(filepath.Join(dir, seqName, fmt.Sprintf("%03d.png", i)))
		png.Encode(f, img)
		f.Close()
	}
	step := func(k int) { // one 16th per frame
		s := k % p.Len
		a.sq.playing, a.sq.posPat, a.sq.posStep = true, 0, s
		for tr := 0; tr < seq.Tracks; tr++ {
			if st := p.S[tr][s]; st.On {
				a.sq.flash[tr] = time.Now()
				a.addHit(tr, st.Note, st.Vel, s, p.Len)
			}
		}
	}
	const frameDur = 60 * time.Millisecond

	// 1. the knob flag riding along on the SUB + FILTER page (CUTOFF)
	a.setMode(modePlay)
	a.pageIdx = pageIndex("SUB + FILTER")
	for i := 0; i < 36; i++ {
		v := 0.25 + 0.5*(0.5-0.5*math.Cos(float64(i)/35*2*math.Pi))
		a.setVal("cutoff", v)
		a.lastKey = "cutoff"
		a.touched("cutoff")
		spec(i, 0)
		step(i)
		a.updateSpec()
		shot("flag", i)
		time.Sleep(frameDur)
	}
	// 2. EQ: the low band cut to a kill and back, over the live spectrum
	a.pageIdx = pageIndex("EQ")
	for i := 0; i < 40; i++ {
		u := 0.5 - 0.5*math.Cos(float64(i)/39*2*math.Pi) // 0..1..0
		a.setVal("eq_low", 0.5-0.5*u)
		a.lastKey = "eq_low"
		a.touched("eq_low")
		spec(i, u)
		step(i)
		a.updateSpec()
		shot("eq", i)
		time.Sleep(frameDur)
	}
	// 3. knob pick-up (0.10.0 press): K2 starts below CUTOFF's stored value, the marker, dotted path and
	// arrow show the way, it catches the value and then the value follows; K1 rests away from SUB's value
	// and keeps its standing mark.
	a.ui.hits = nil
	a.ui.touchKey = ""
	a.pageIdx = pageIndex("SUB + FILTER")
	a.setVal("sub_level", 0.62)
	a.setVal("cutoff", 0.70)
	a.setVal("resonance", 0.35)
	a.kp = [3]knobPickState{}
	a.ccKnown = [128]bool{}
	a.lastCC = [128]int{}
	a.onKnob(0, 12) // K1 resting low: SUB stays at 62%
	a.onKnob(2, 44) // K3 sits on its value
	a.onKnob(1, 18) // K2 starts low
	for i := 0; i < 52; i++ {
		cc := 18 + i*2
		if i >= 46 {
			cc = 18 + 45*2 // hold at the top
		}
		if i > 0 {
			a.onKnob(1, cc)
		}
		spec(i, 0)
		step(i)
		a.updateSpec()
		shot("pickup", i)
		time.Sleep(frameDur)
	}
	a.ui.hits = nil
	a.ui.touchKey = ""
	// 4. the visualizer while CUTOFF sweeps
	a.ui.scope = 1
	a.pageIdx = pageIndex("SUB + FILTER")
	for i := 0; i < 36; i++ {
		a.setVal("cutoff", 0.3+0.45*(0.5-0.5*math.Cos(float64(i)/35*2*math.Pi)))
		a.lastKey = "cutoff"
		a.touched("cutoff")
		spec(i, 0)
		step(i)
		a.updateSpec()
		a.ui.ter.at = time.Now().Add(-terStep)
		shot("visualizer", i)
		time.Sleep(frameDur)
	}
	// 5. all tracks' notes with the playhead
	a.ui.scope = 0
	a.ui.touchKey = ""
	a.setMode(modeTracks)
	for i := 0; i < 32; i++ {
		step(i)
		shot("tracks", i)
		time.Sleep(frameDur)
	}
}
