package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fmstep/internal/controls"
)

// writeDrumWav: secs of 48 kHz stereo, a quiet noise floor, and a kick on
// each of hits (an abrupt attack at exactly that frame). hat: a small click
// 45 ms before each kick, the hit SNAP HIT must not take instead.
func writeDrumWav(t *testing.T, path string, secs float64, hits []float64, hat bool) {
	t.Helper()
	n := int(secs * 48000)
	x := make([]float64, n)
	rng := rand.New(rand.NewSource(7))
	for i := range x {
		x[i] = (rng.Float64()*2 - 1) * 0.0015
	}
	add := func(at, amp, decay, freq float64, noisy bool) {
		i0 := int(math.Round(at * 48000))
		ph := rng.Float64() * 2 * math.Pi
		for i := i0; i < n && i < i0+int(decay*48000*8); i++ {
			tt := float64(i-i0) / 48000
			v := math.Sin(2*math.Pi*freq*tt+ph) * math.Exp(-tt/decay)
			if noisy {
				v = 0.6*v + 0.4*(rng.Float64()*2-1)*math.Exp(-tt/0.004)
			}
			x[i] += amp * v
		}
	}
	for _, h := range hits {
		if hat {
			add(h-0.045, 0.12, 0.010, 7000, true)
		}
		add(h, 0.7, 0.08, 70, true)
	}
	writeWavF(t, path, x)
}

func writeWavF(t *testing.T, path string, x []float64) {
	t.Helper()
	n := len(x)
	b := make([]byte, 44+n*4)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+n*4))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	b[20], b[22] = 1, 2
	binary.LittleEndian.PutUint32(b[24:], 48000)
	binary.LittleEndian.PutUint32(b[28:], 192000)
	b[32], b[34] = 4, 16
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(n*4))
	for i, v := range x {
		s := int16(math.Max(-32768, math.Min(32767, math.Round(v*32767))))
		binary.LittleEndian.PutUint16(b[44+i*4:], uint16(s))
		binary.LittleEndian.PutUint16(b[46+i*4:], uint16(s))
	}
	if err := os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
}

// 0.15.5 SNAP HIT: a tap late, early or very late cuts just ahead of the
// hit it meant (never after the attack), not on a smaller one nearby
func TestWavHit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "loop.wav")
	hits := []float64{0.5, 1.0, 1.5, 2.0}
	writeDrumWav(t, p, 2.5, hits, true)
	for _, h := range hits {
		for _, late := range []float64{0.035, 0.010, 0, -0.012, 0.055} {
			c, ok := wavHit(p, h+late)
			if !ok || c < h-0.0016 || c > h+0.0001 {
				t.Errorf("hit %.3f tap %+.0f ms: cut %.5f ok %t (want %.4f .. %.4f)", h, late*1000, c, ok, h-0.0016, h)
			}
		}
	}
	// a held note or silence: nothing to snap to
	tone := make([]float64, 48000)
	for i := range tone {
		tone[i] = 0.5 * math.Sin(2*math.Pi*220*float64(i)/48000)
	}
	q := filepath.Join(dir, "tone.wav")
	writeWavF(t, q, tone)
	if c, ok := wavHit(q, 0.5); ok || c != 0.5 {
		t.Errorf("tone: %.4f %t", c, ok)
	}
	writeWavF(t, q, make([]float64, 48000))
	if _, ok := wavHit(q, 0.5); ok {
		t.Error("silence snapped")
	}
}

// 0.15.5: with the engine running, an RTS tap on a pad cuts where the engine
// says the heard sound was (PSTAMP), then SNAP HIT puts it ahead of the hit;
// answers are used in the order tapped, and no answer falls back to the clock
func TestPadRtsCutsWhereHeard(t *testing.T) {
	a, w := chopApp(t)
	a.dsp.live = true
	wav := filepath.Join(t.TempDir(), "break.wav")
	hits := []float64{0.5, 1.0, 1.5, 2.0}
	writeDrumWav(t, wav, 3, hits, false)
	src := a.slotIdx(4)
	s := a.pslot(src)
	s.Path, s.Start, s.Len, s.frames, s.In, s.Out, s.Pitch, s.Fine = wav, 0, 3, 3*48000, 0, 1, 0, 0
	a.smp.sel, a.pui.page = 4, pageTrim
	a.onButton(controls.BtnScreenLeft, true) // RTS on the pad
	a.onPad(8, 100, true)                    // slice 1 at the top
	a.in.prtsStart = time.Now().Add(-1050 * time.Millisecond)
	w.Reset()
	a.onPad(9, 100, true) // the clock says ~1.05: the cut waits for the engine
	a.onPad(10, 100, true)
	if len(a.in.prtsMarks) != 1 || len(a.in.stamps) != 2 || !sentHas(w, fmt.Sprintf("PSTAMP 1 %d", src)) {
		t.Fatalf("asked: marks %v stamps %d %q", a.in.prtsMarks, len(a.in.stamps), w.String())
	}
	a.dsp.pads.parse("PSTAMP 2 1.53000") // the second answer first: it waits
	a.stampTick()
	if len(a.in.prtsMarks) != 1 {
		t.Fatalf("cut out of order: %v", a.in.prtsMarks)
	}
	a.dsp.pads.parse("PSTAMP 1 0.52500") // heard 25 ms after the hit at 0.5
	a.stampTick()
	ms := a.prtsSorted()
	if len(ms) != 3 || ms[1].secs < 0.4984 || ms[1].secs > 0.5001 || ms[2].secs < 1.4984 || ms[2].secs > 1.5001 {
		t.Fatalf("cuts not on the hits: %v", ms)
	}
	// SNAP ZERO: where the engine heard it, as it was
	a.char["cut_snap"] = 0
	a.onPad(11, 100, true)
	a.dsp.pads.parse("PSTAMP 3 2.02500")
	a.stampTick()
	if ms := a.prtsSorted(); len(ms) != 4 || math.Abs(ms[3].secs-2.025) > 0.011 {
		t.Fatalf("SNAP ZERO: %v", ms)
	}
	// no answer: the clock, less the output buffer
	a.in.prtsStart, a.in.prtsBase = time.Now().Add(-500*time.Millisecond), 2.1
	a.onPad(12, 100, true)
	a.in.stamps[0].at = time.Now().Add(-time.Second)
	a.stampTick()
	if ms := a.prtsSorted(); len(ms) != 5 || math.Abs(ms[4].secs-(2.6-outLatency)) > 0.03 {
		t.Fatalf("no answer: %v", ms)
	}
}

// 0.15.5: RTS on SAMPLE IN: the engine's take length at the tap (less the
// buffer) moves the mark; the take's end cuts with SNAP HIT on the file
func TestInputRtsCutsWhereHeard(t *testing.T) {
	a, w := chopApp(t)
	a.dsp.live = true
	a.selectTrack(a.sampleTrack())
	a.in.rts = true
	a.rtsPad(0) // the take starts
	w.Reset()
	a.rtsPad(1)
	if len(a.in.rtsMarks) != 2 || !sentHas(w, "PSTAMP 1 -1") {
		t.Fatalf("asked: %v %q", a.in.rtsMarks, w.String())
	}
	a.dsp.pads.parse("PSTAMP 1 1.03000")
	a.stampTick()
	if math.Abs(a.in.rtsMarks[1].secs-1.03) > 1e-6 {
		t.Fatalf("mark %v", a.in.rtsMarks)
	}
	wav := filepath.Join(t.TempDir(), "take.wav")
	writeDrumWav(t, wav, 2, []float64{0.25, 1.0}, false)
	a.pads.recStop = true
	a.rtsDone(2*48000, wav)
	p := a.pslot(a.slotIdx(1))
	if p.Start < 0.9984 || p.Start > 1.0001 {
		t.Fatalf("slice 2 starts %.5f, not just ahead of the hit at 1.0", p.Start)
	}
}

// 0.15.5 SNAP HIT on varied hits: kicks, snares, hats and soft attacks (a
// 2 ms swell) at different levels over a louder floor, each tapped from
// 15 ms early to 55 ms late: nearly all cut just ahead of the hit, none
// on something else
func TestWavHitVaried(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	const secs = 64.0
	n := int(secs * 48000)
	x := make([]float64, n)
	for i := range x {
		x[i] = (rng.Float64()*2 - 1) * 0.004
	}
	var hits []float64
	var kinds []int
	var amps []float64
	for h := 0.3; h < secs-0.3; h += 0.3 {
		hits = append(hits, h)
		i0 := int(math.Round(h * 48000))
		amp := 0.15 + rng.Float64()*0.8
		kind := rng.Intn(4)
		kinds, amps = append(kinds, kind), append(amps, amp)
		ph := rng.Float64() * 2 * math.Pi
		for i := i0; i < n && i < i0+24000; i++ {
			tt := float64(i-i0) / 48000
			var v float64
			switch kind {
			case 0: // kick
				v = math.Sin(2*math.Pi*(55+90*math.Exp(-tt/0.01))*tt+ph) * math.Exp(-tt/0.12)
			case 1: // snare
				v = 0.5*math.Sin(2*math.Pi*190*tt+ph)*math.Exp(-tt/0.05) + 0.6*(rng.Float64()*2-1)*math.Exp(-tt/0.08)
			case 2: // hat
				v = (rng.Float64()*2 - 1) * math.Exp(-tt/0.02) * 0.5
			default: // a soft attack
				v = math.Sin(2*math.Pi*140*tt+ph) * math.Min(1, tt/0.002) * math.Exp(-tt/0.1)
			}
			x[i] += amp * v
		}
	}
	p := filepath.Join(t.TempDir(), "varied.wav")
	writeWavF(t, p, x)
	// on the hit: a hard attack within 2 ms before it to 0.2 ms after; a soft
	// one (a swell) up to 1.5 ms in, which the engine's fade-in of a cut start
	// (1.5 ms) covers. Never a confident cut on something else (over 5 ms off);
	// a hit too quiet to find keeps the tap.
	good := 0
	for k, h := range hits {
		tap := h - 0.015 + rng.Float64()*0.070
		c, ok := wavHit(p, tap)
		late := 0.0002
		if kinds[k] == 3 {
			late = 0.0015
		}
		switch {
		case ok && c >= h-0.002 && c <= h+late:
			good++
		case ok && math.Abs(c-h) > 0.005:
			t.Errorf("hit %.3f (kind %d, amp %.2f) tapped %+.1f ms: cut on something else, %+.2f ms", h, kinds[k], amps[k], (tap-h)*1000, (c-h)*1000)
		default:
			t.Logf("miss: hit %.3f kind %d amp %.2f tap %+.1f ms -> %+.2f ms ok %t", h, kinds[k], amps[k], (tap-h)*1000, (c-h)*1000, ok)
		}
	}
	t.Logf("%d of %d on the hit", good, len(hits))
	if good < len(hits)*95/100 {
		t.Fatalf("only %d of %d cut just ahead of the hit", good, len(hits))
	}
}
