package main

// WPST (kind 20): after the Cre8audio West Pest (Instruments/West+Pest+Manual+v1_2.pdf), its normalled
// voice: one oscillator (sine, triangle, saw, their pairs, pitched noise) with linear FM from the LFO,
// the Waveform Contour wavefolder (up to six folds) and the Dynamics Controller, a lopass gate whose
// release starts at the key. The engine: dsp/inst_wpst.h.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	wpstWaveNames  = []string{"SINE", "TRI", "SAW", "SIN+TRI", "SIN+SAW", "TRI+SAW", "NOISE", "RANDOM"}
	wpstOctNames   = []string{"-2 OCT", "-1 OCT", "0", "+1 OCT", "+2 OCT"}
	wpstRangeNames = []string{"LOW", "HIGH", "KEY"}
	wpstLfoNames   = []string{"TRI", "SQUARE"}
	wpstToolNames  = []string{"DECAY", "LFO", "RANDOM", "KEY"}
	wpstModeNames  = []string{"COMBO", "LOWPASS", "VCA"}
)

func wpstStep(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

// wpstGain: the fold gain (the engine's WpstFoldGain): 0.15 clean .. 13, six folds each way
func wpstGain(f float64) float64 { return 0.15 + 12.85*math.Pow(math.Max(0, math.Min(1, f)), 1.3) }

// wpstFolds: how many times the wave folds back at gain g
func wpstFolds(g float64) float64 { return math.Max(0, (g-1)/2) }

// wpstFold: the folder as the engine has it (a sine folder, a little asymmetric, 15% dry under it)
func wpstFold(g, x float64) float64 {
	y := math.Sin(math.Pi / 2 * g * (x + 0.04))
	if g < 1 {
		y /= math.Sin(math.Pi / 2 * g)
	}
	return 0.85*y + 0.15*x
}

// wpstWaveAt: wave w (0 SINE .. 5 TRI+SAW; 6 noise and 7 random shown as their own) at phase p
func wpstWaveAt(w int, p float64) float64 {
	switch w {
	case 0:
		return shapeAt(0, p)
	case 1:
		return shapeAt(0.25, p)
	case 2:
		return shapeAt(0.5, p)
	case 3:
		return 0.7 * (shapeAt(0, p) + shapeAt(0.25, p))
	case 4:
		return 0.7 * (shapeAt(0, p) + shapeAt(0.5, p))
	case 5:
		return 0.7 * (shapeAt(0.25, p) + shapeAt(0.5, p))
	case 6: // a new wave each quarter cycle, at random (fixed here, so the picture stands still)
		q := math.Floor(p * 4)
		return wpstWaveAt(int(wavyHash(uint32(int64(q)+1000)*2654435761)%3), p)
	}
	return shapeAt(0, p) // RANDOM: drawn as the sine
}

func wpstRelT(v float64) float64 { return 0.015 * math.Pow(600, v) }

func wpstTimeStr(t float64) string {
	if t < 1 {
		return fmt.Sprintf("%d MS", int(t*1000+0.5))
	}
	return fmt.Sprintf("%.1f S", t)
}

// wpstLfoStr: the LFO's rate as RANGE has it
func wpstLfoStr(rate float64, rng int) string {
	switch rng {
	case 0:
		hz := 0.0244 * math.Pow(5/0.0244, rate)
		if hz < 0.5 {
			return fmt.Sprintf("%.0f S", 1/hz)
		}
		return fmt.Sprintf("%.1f HZ", hz)
	case 1:
		return fmt.Sprintf("%.0f HZ", 2*math.Pow(250, rate))
	}
	return fmt.Sprintf("x%.2f", 0.25*math.Pow(16, rate))
}

// wpstToolStr: the tool's TIME as its MODE has it
func wpstToolStr(mode int, t float64) string {
	switch mode {
	case 0:
		return wpstTimeStr(0.06 * math.Pow(4/0.06, t))
	case 3:
		return "PITCH"
	}
	return wpstTimeStr(0.05 * math.Pow(400, t))
}

func wpstBip(v float64) string {
	b := int(math.Round((v - 0.5) * 200))
	if b == 0 {
		return "0"
	}
	return fmt.Sprintf("%+d", b)
}

var (
	wpstFoldP = param{key: "v1", label: "FOLD", max: 1, show: func(v float64) string {
		f := wpstFolds(wpstGain(v))
		if f < 0.05 {
			return "CLEAN"
		}
		return fmt.Sprintf("%.1f FOLDS", f)
	}}
	wpstFine = param{key: "o2", label: "FINE", max: 1, show: func(v float64) string {
		st := (v - 0.5) * 3
		if math.Abs(st) < 0.02 {
			return "0 ST"
		}
		return fmt.Sprintf("%+.2f ST", st)
	}}
	wpstGlide = param{key: "o3", label: "GLIDE", max: 1, show: func(v float64) string {
		if v <= 0.01 {
			return "OFF"
		}
		return wpstTimeStr(0.003 * math.Pow(600, v))
	}}
	wpstRelMod = param{key: "x23", label: "> RELEASE", max: 1, show: wpstBip}
)

var wpstDef = instDef{name: "WPST", style: "WEST PEST · OSC, WAVEFOLDER, LOPASS GATE", col: 0xFFB347, // after the Cre8audio West Pest (Instruments/)
	v:    [4]param{wpstFoldP, msParam("v2", "RELEASE", 0.015, 9), cont("v3", "SUSTAIN"), cont("v4", "RESONANCE")},
	vAlt: 2,
	osc: []oscLayer{
		{"OSC", [3]param{stepParam("o1", "WAVE", 8, wpstWaveNames), wpstFine, wpstGlide}, ptr(stepParam("o4", "OCTAVE", 5, wpstOctNames)), 2},
		{"FM", [3]param{cont("x10", "FM"), cont("x11", "RATE"), stepParam("x12", "RANGE", 3, wpstRangeNames)}, ptr(stepParam("x13", "LFO WAVE", 2, wpstLfoNames)), 2},
		{"TOOL", [3]param{stepParam("x20", "MODE", 4, wpstToolNames), cont("x21", "TIME"), cont("x22", "> FOLD")}, ptr(wpstRelMod), 2},
		{"DYNAMICS", [3]param{stepParam("x30", "MODE", 3, wpstModeNames), cont("x31", "STRIKE"), cont("x32", "VACTROL")}, nil, 2},
	},
	vHint: "SHIFT + K3  RESONANCE  ·  RELEASE STARTS AT THE KEY",
	oHint: "SHIFT + K3  OCTAVE / LFO WAVE / > RELEASE",
}

// wpstGate: the Dynamics Controller for a struck note, as the engine runs it: its envelope (down to
// SUSTAIN while held for hold s, then to 0) through the opto cell. Returns the cell's light at n
// points over T seconds.
func wpstGate(v [4]float64, D [4]float64, hold, T float64, n int) []float64 {
	relT := math.Max(0.005, wpstRelT(v[1]))
	vac := math.Max(0, math.Min(1, D[2]))
	tA, tD := 0.0015+0.0085*vac, 0.012+0.13*vac
	const dt = 0.0005
	e, lt := 1.0, 0.0
	kr := math.Exp(-6.9 * dt / relT)
	out := make([]float64, n)
	steps := int(T / dt)
	j := 0
	for s := 0; s <= steps && j < n; s++ {
		t := float64(s) * dt
		tg := 0.0
		if t < hold {
			tg = v[2]
		}
		e = tg + (e-tg)*kr
		if e > lt {
			lt += (e - lt) * dt / tA
		} else {
			dk := 1 - lt
			lt += (e - lt) * dt / tD / (1 + 6*dk*dk)
		}
		for j < n && float64(j)/float64(n-1)*T <= t {
			out[j] = lt
			j++
		}
	}
	return out
}

// drawWpstOsc: each module's picture under the tabs
func drawWpstOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+28, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2*0.9
	W := gx1 - gx0 - 8
	line := func(f func(p float64) float64, w float64, cc uint32, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x += 1 {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*math.Max(-1.1, math.Min(1.1, f(x/W))))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	O, F, T, D := X[0], X[1], X[2], X[3]
	switch sel {
	case 0: // OSC: the wave, two cycles; RANDOM: the six it picks from, faint
		w := wpstStep(O[0], 8)
		if w == 7 {
			for k := 0; k < 6; k++ {
				line(func(p float64) float64 { return 0.7 * wpstWaveAt(k, 2*p) }, 1, col, 0.25)
			}
		} else {
			line(func(p float64) float64 { return 0.7 * wpstWaveAt(w, 2*p) }, 2, col, 1)
		}
		s := wpstWaveNames[w] + "  ·  " + wpstOctNames[wpstStep(O[3], 5)]
		if f := wpstFine.show(O[1]); f != "0 ST" {
			s += "  ·  " + f
		}
		if O[2] > 0.01 {
			s += "  ·  GLIDE " + wpstGlide.show(O[2])
		}
		info(s)
	case 1: // FM: the LFO (faint, below) and the oscillator it bends (linear FM, through zero past 1)
		rng := wpstStep(F[2], 3)
		sq := F[3] >= 0.5
		lfo := func(p float64) float64 {
			q := p - math.Floor(p)
			if sq {
				if q < 0.5 {
					return 1
				}
				return -1
			}
			return 1 - 4*math.Abs(q-0.5)
		}
		cyc := 6.0                        // oscillator cycles across
		lc := []float64{0.5, 1.5, 0}[rng] // LFO cycles across (KEY: from the ratio)
		if rng == 2 {
			lc = cyc * 0.25 * math.Pow(16, F[1])
		} else if rng == 1 {
			lc = 0.5 + 3*F[1]
		}
		I := 2 * F[0] * F[0]
		line(func(p float64) float64 { return 0.3*lfo(p*lc) - 0.7 }, 1, col, 0.35)
		// the phase: the integral of 1 + I * lfo, a step at a time
		ph, last := 0.0, 0.0
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			p := x / W
			ph += (p - last) * cyc * (1 + I*lfo(p*lc))
			last = p
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*0.55*math.Sin(2*math.Pi*ph)+amp*0.05)
		}
		c.Polyline(xs, ys, 2, col, 1)
		s := fmt.Sprintf("FM %s  ·  %s %s %s", pct(F[0]), wpstRangeNames[rng], wpstLfoStr(F[1], rng), wpstLfoNames[wpstB2i(sq)])
		if I > 1 {
			s += "  ·  THRU ZERO"
		}
		info(s)
	case 2: // TOOL: its output over a few of its times (KEY: across the keys), the FOLD it moves as a band
		mode := wpstStep(T[0], 4)
		dec := 0.06 * math.Pow(4/0.06, T[1])
		per := 0.05 * math.Pow(400, T[1])
		span := 2.0 // seconds across
		switch mode {
		case 0:
			span = math.Max(0.3, dec*1.3)
		case 1, 2:
			span = math.Max(1, math.Min(40, per*2.5))
		}
		f := func(p float64) float64 {
			t := p * span
			switch mode {
			case 0:
				return math.Exp(-4.6 * t / dec)
			case 1:
				q := t / per
				q -= math.Floor(q)
				return 1 - math.Abs(2*q-1)
			case 2:
				k := uint32(math.Floor(t / per))
				return float64(wavyHash(k*2654435761+77)&0xFFFF) / 65535
			}
			return p
		}
		if T[2] > 0.005 { // the band FOLD sweeps through
			var xs, ya, yb []float64
			for x := 0.0; x <= W; x += 2 {
				xs = append(xs, gx0+4+x)
				ya = append(ya, bot-2)
				yb = append(yb, bot-2-(bot-top-6)*math.Min(1, (v[0]+T[2]*f(x/W))))
			}
			c.FillBand(xs, ya, yb, col, 0.12)
		}
		line(func(p float64) float64 { return 1.6*f(p) - 0.8 }, 2, col, 1)
		if mode == 3 {
			c.Text(gx0+6, bot-8, "C1 .. C7", gfx.Small, uFaint, gfx.Left|gfx.Mid)
		} else {
			c.Text(gx0+6, bot-8, wpstTimeStr(span), gfx.Small, uFaint, gfx.Left|gfx.Mid)
		}
		s := wpstToolNames[mode] + " " + wpstToolStr(mode, T[1]) + "  ·  > FOLD " + pct(T[2])
		if b := wpstBip(T[3]); b != "0" {
			s += "  ·  > REL " + b
		}
		info(s)
	default: // DYNAMICS: a struck note's light (the level, solid) and its cutoff (faint), 0.15 s held
		mode := wpstStep(D[0], 3)
		T := math.Min(8, math.Max(0.4, wpstRelT(v[1])*1.6+0.3))
		const n = 140
		lt := wpstGate(v, D, 0.15, T, n)
		var xs, ya, yc []float64
		for i, l := range lt {
			xs = append(xs, gx0+4+W*float64(i)/(n-1))
			a := l * math.Sqrt(l) * (0.75 + 0.25*l)
			if mode == 1 {
				a = 1
			}
			ya = append(ya, bot-2-(bot-top-4)*a)
			yc = append(yc, bot-2-(bot-top-4)*math.Sqrt(l*math.Sqrt(l)))
		}
		if mode != 2 {
			c.Polyline(xs, yc, 1, col, 0.4)
		}
		c.FillBetween(xs, ya, bot-2, col, 0.15)
		c.Polyline(xs, ya, 2, col, 1)
		c.Text(gx0+6, bot-8, wpstTimeStr(T), gfx.Small, uFaint, gfx.Left|gfx.Mid)
		info(fmt.Sprintf("%s  ·  STRIKE %s  ·  VACTROL %s", wpstModeNames[mode], pct(D[1]), pct(D[2])))
	}
}

func wpstB2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func init() {
	instOscDraw[20] = drawWpstOsc
	instLayer[20] = "MODULE"
}
