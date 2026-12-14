package main

// NYMF (kind 17, engine 41): after the Dreadbox Nymphes (Instruments/NYMPHES MANUAL.pdf), one of its
// six analog voices: one oscillator morphing SAW > SQUARE > TRI with pulse width, a sub, noise, the
// 24 dB low-pass and 6 dB high-pass, a filter EG (the AMP page is its amp EG), LFO 1 per voice to
// pitch and cutoff with delay, fade and the one-shot trick, glide and detune. The play modes are the
// track's VOICES and UNISON; the reverb is the track's send. The engine: dsp/inst_nymf.h.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	nymfLfoWaves  = []string{"TRI", "SAW DOWN", "SAW UP", "SQUARE", "S&H"}
	nymfRanges    = []string{"LOW", "HIGH", "TRACK"}
	nymfOnOff     = []string{"OFF", "ON"}
	nymfWaveNames = []string{"SAW", "SQUARE", "TRI"}
)

func nymfStep(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

func nymfCutHz(v float64) float64 { return 32.7 * math.Pow(2, 9*v) }
func nymfHpfHz(v float64) float64 { return 15 * math.Pow(170, v) }

// nymfK: RES as the filter's feedback (dsp: past ~.85 it sings)
func nymfK(v float64) float64 { return 5.6 * v * (0.6 + 0.4*v) }

func nymfHz(hz float64) string {
	switch {
	case hz < 10:
		return fmt.Sprintf("%.2f HZ", hz)
	case hz < 1000:
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

// nymfWaveName: where WAVE is: SAW, SQUARE, TRI, or the two it's between
func nymfWaveName(v float64) string {
	s := math.Max(0, math.Min(1, v)) * 2
	i := int(s)
	if i >= 2 {
		return "TRI"
	}
	f := s - float64(i)
	switch {
	case f < 0.05:
		return nymfWaveNames[i]
	case f > 0.95:
		return nymfWaveNames[i+1]
	}
	return nymfWaveNames[i] + ">" + nymfWaveNames[i+1]
}

func nymfPW(v float64) float64 { return 0.5 - 0.45*math.Max(0, math.Min(1, v)) }

// nymfWaveAt: the oscillator at phase p, as the engine morphs it (lined up with a sine)
func nymfWaveAt(w, pw, p float64) float64 {
	p -= math.Floor(p)
	saw := 2*math.Mod(p+0.5, 1) - 1
	tri := 1 - 4*math.Abs(math.Mod(p+0.25, 1)-0.5)
	pul := -1 - (2*pw - 1)
	if p < pw {
		pul = 1 - (2*pw - 1)
	}
	w = math.Max(0, math.Min(1, w))
	if w < 0.5 {
		return saw + (pul-saw)*w*2
	}
	return pul + (tri-pul)*(w-0.5)*2
}

// nymfLfoAt: LFO 1's wave at phase p (S&H: a value per cycle, the same each time it's drawn)
func nymfLfoAt(wave int, p float64) float64 {
	q := p - math.Floor(p)
	switch wave {
	case 0:
		switch {
		case q < 0.25:
			return 4 * q
		case q < 0.75:
			return 2 - 4*q
		}
		return 4*q - 4
	case 1:
		return 1 - 2*q
	case 2:
		return 2*q - 1
	case 3:
		if q < 0.5 {
			return 1
		}
		return -1
	}
	h := math.Sin(math.Floor(p)*12.9898+3.7) * 43758.5453
	return (h-math.Floor(h))*2 - 1
}

// nymfLfoRate: LFO 1's rate as the RANGE has it
func nymfLfoRate(x [4]float64) string {
	switch nymfStep(x[2], 3) {
	case 0:
		return nymfHz(0.03 * math.Pow(333, x[0]))
	case 1:
		return nymfHz(0.5 * math.Pow(600, x[0]))
	}
	r := math.Pow(2, 8*(x[0]-1))
	if r >= 0.995 {
		return "1 x NOTE"
	}
	return fmt.Sprintf("1/%.1f NOTE", 1/r)
}

func nymfOct(v, reach float64, plus bool) string {
	o := reach * v * v
	if o < 0.005 {
		return "0"
	}
	if plus {
		return fmt.Sprintf("+%.2f", o)
	}
	return fmt.Sprintf("%.2f", o)
}

var (
	nymfCut = param{key: "v1", label: "CUT", max: 1, show: func(v float64) string { return nymfHz(nymfCutHz(v)) }}
	nymfEg  = param{key: "v3", label: "EG", max: 1, show: func(v float64) string { return nymfOct(v, 8, true) + " OCT" }}
	nymfHpf = param{key: "v4", label: "HPF", max: 1, show: func(v float64) string {
		if v <= 0.01 {
			return "OFF"
		}
		return nymfHz(nymfHpfHz(v))
	}}
	nymfPWp = param{key: "o4", label: "PW", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(nymfPW(v)*100+0.5)) }}
	nymfDtn = param{key: "x11", label: "DTN", max: 1, show: func(v float64) string { return fmt.Sprintf("%d C", int(45*v*v+0.5)) }}
	nymfGld = param{key: "x12", label: "GLD", max: 1, show: func(v float64) string {
		if v <= 0.01 {
			return "OFF"
		}
		return fmt.Sprintf("%d ST/S", int(2000*math.Pow(1.0/2000, v)+0.5))
	}}
	nymfVib   = param{key: "x20", label: "OSC LFO", max: 1, show: func(v float64) string { return nymfOct(v, 12, false) + " ST" }}
	nymfPeg   = param{key: "x21", label: "OSC EG", max: 1, show: func(v float64) string { return nymfOct(v, 24, true) + " ST" }}
	nymfClfo  = param{key: "x22", label: "CUT LFO", max: 1, show: func(v float64) string { return nymfOct(v, 4, false) + " OCT" }}
	nymfTrack = param{key: "x23", label: "TRACK", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(v*100+0.5)) }}
	nymfDelay = param{key: "x50", label: "DELAY", max: 1, show: func(v float64) string {
		if d := 5 * v * v; d >= 0.005 {
			return fmt.Sprintf("%.2f S", d)
		}
		return "OFF"
	}}
	nymfFade = param{key: "x51", label: "FADE", max: 1, show: func(v float64) string {
		switch {
		case v <= 0.005:
			return "OFF"
		case v >= 0.995:
			return "ONE SHOT"
		}
		return pct(v)
	}}
)

var nymfDef = instDef{name: "NYMF", style: "NYMPHES · 1 OSC + SUB, 24 DB LP + HP, LFO", col: 0xA0F080, // after the Dreadbox Nymphes (Instruments/)
	v:    [4]param{nymfCut, cont("v2", "RES"), nymfEg, nymfHpf},
	vAlt: 2,
	osc: []oscLayer{
		{"OSC", [3]param{{key: "o1", label: "WAVE", max: 1, show: nymfWaveName}, cont("o2", "LVL"), cont("o3", "SUB")}, ptr(nymfPWp), 2},
		{"MIX", [3]param{cont("x10", "NOISE"), nymfDtn, nymfGld}, nil, 2},
		{"MOD", [3]param{nymfVib, nymfPeg, nymfClfo}, ptr(nymfTrack), 2},
		{"FILT EG", [3]param{msParam("x30", "A", 0.001, 10), msParam("x31", "D", 0.001, 10), cont("x32", "S")}, ptr(msParam("x33", "R", 0.001, 10)), 2},
		{"LFO 1", [3]param{cont("x40", "RATE"), stepParam("x41", "WAVE", 5, nymfLfoWaves), stepParam("x42", "RANGE", 3, nymfRanges)}, nil, 2},
		{"LFO AMP", [3]param{nymfDelay, nymfFade, stepParam("x52", "KEY SYNC", 2, nymfOnOff)}, nil, 2},
	},
	vHint: "SHIFT + K3  HPF  ·  POLY / UNISON: VOICES, UNISON",
	oHint: "SHIFT + K3  PW / TRACK / R  ·  REVERB: THE SEND",
}

// nymfCurve: the 24 dB low-pass (feedback k, its low end part-held) into the 6 dB high-pass,
// 20 Hz .. 20 kHz across the graph, +18 .. -42 dB from top to bot.
func nymfCurve(fc, k, hp float64, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		f := 20 * math.Pow(1000, x/W)
		w := f / fc
		re, im := 1.0, 0.0 // (1 + jw)^4 + k
		for i := 0; i < 4; i++ {
			re, im = re-im*w, im+re*w
		}
		re += k
		g := (1 + 0.35*k) / math.Hypot(re, im)
		if hp > 0 {
			r := f / hp
			g *= r / math.Hypot(1, r)
		}
		db := math.Max(-42, math.Min(18, 20*math.Log10(g+1e-9)))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawNymfLive: the filters where CUT sits (solid), where the EG takes them (faint)
func drawNymfLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	k, fc := nymfK(v[1]), nymfCutHz(v[0])
	hp := 0.0
	if v[3] > 0.01 {
		hp = nymfHpfHz(v[3])
	}
	if eg := 8 * v[2] * v[2]; eg > 0.05 {
		xs, ys := nymfCurve(fc*math.Pow(2, eg*math.Max(0.3, X[3][2])), k, hp, top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := nymfCurve(fc, k, hp, top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, nymfHz(fc)+"  ·  RES "+pct(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := "EG " + nymfEg.show(v[2])
	if hp > 0 {
		s += "  ·  HPF " + nymfHz(hp)
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawNymfOsc: each layer's picture under the tabs
func drawNymfOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	curve := func(f func(t float64) float64, a, w float64, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*f(x/W))
		}
		c.Polyline(xs, ys, w, col, al)
	}
	O, M := X[0], X[1]
	pw := nymfPW(O[3])
	osc := func(t float64) float64 { return nymfWaveAt(O[0], pw, t*3) }
	sub := func(t float64) float64 { return nymfWaveAt(0.5, 0.5, t*1.5) }
	lfoW := nymfStep(X[4][1], 5)
	switch sel {
	case 0: // the wave at its level, the sub under it (faint)
		if O[2] > 0.005 {
			curve(sub, 0.85*math.Max(0.08, O[2]), 1, 0.3)
		}
		curve(osc, 0.85*math.Max(0.08, O[1]), 2, 1)
		s := nymfWaveName(O[0])
		if O[0] > 0.02 && O[0] < 0.98 {
			s += "  ·  PW " + nymfPWp.show(O[3])
		}
		info(s + "  ·  SUB " + pct(O[2]))
	case 1: // the mix into the filter, the noise in it
		mix := func(t float64) float64 {
			return math.Tanh(1.2 * (nymfWaveAt(O[0], pw, t*3)*O[1] + nymfWaveAt(0.5, 0.5, t*1.5)*O[2]*0.85))
		}
		curve(mix, 0.85, 2, 1)
		n := int(60 * M[0])
		for i := 0; i < n; i++ {
			fx := math.Mod(float64(i)*0.6180339887, 1)
			fy := math.Mod(float64(i)*0.7548776662, 1)
			c.Circle(gx0+4+fx*W, mid+(fy*2-1)*amp*0.8, 1, uText, 0.5)
		}
		s := "NOISE " + pct(M[0]) + "  ·  DTN " + nymfDtn.show(M[1])
		if M[2] > 0.01 {
			s += "  ·  GLD " + nymfGld.show(M[2])
		}
		info(s)
	case 2: // LFO 1 as it moves the pitch (solid) and the cutoff (faint)
		D := X[2]
		lf := func(t float64) float64 { return nymfLfoAt(lfoW, t*2) }
		curve(lf, 0.85*math.Min(1, 2*D[2]), 1, 0.35)
		curve(lf, 0.85*math.Min(1, 3*D[0]), 2, 1)
		s := "VIB " + nymfVib.show(D[0]) + "  ·  EG " + nymfPeg.show(D[1])
		info(s + "  ·  CUT " + nymfClfo.show(D[2]) + "  ·  TRK " + nymfTrack.show(D[3]))
	case 3: // FILT EG
		E := X[3]
		t := func(x float64) float64 { return 0.001 * math.Pow(10000, x) }
		T := drawADSR(c, col, t(E[0]), t(E[1]), E[2], t(E[3]), top, bot)
		info(fmt.Sprintf("%.2f S  ·  CUT %s", T, nymfEg.show(v[2])))
	case 4: // LFO 1: three cycles
		curve(func(t float64) float64 { return nymfLfoAt(lfoW, t*3) }, 0.85, 2, 1)
		info(nymfLfoWaves[lfoW] + "  ·  " + nymfRanges[nymfStep(X[4][2], 3)] + "  ·  " + nymfLfoRate(X[4]))
	default: // LFO AMP: the LFO's amplitude by DELAY and FADE, as dsp's lamp has it (FADE drawn to scale)
		A := X[5]
		d := 5 * A[0] * A[0]
		fd := A[1]
		T := math.Max(1.5, d*1.6) // seconds across
		per := T / 6              // six cycles shown
		if fd >= 0.995 && d < 0.005 {
			per = T / 3 // the one shot: a cycle, then quiet
		}
		env := func(t float64) float64 {
			a := 1.0
			if d > 0.005 {
				a = math.Max(0, math.Min(1, (t-0.5*d)/(0.5*d)))
			}
			if fd > 0.005 {
				L := per + (T-d)*(1-fd)
				D := 0.02*per + 0.5*(L-per)
				u := t
				if d > 0.005 {
					u -= d
				}
				a *= math.Max(0, math.Min(1, (L-u)/D))
			}
			return a
		}
		curve(func(t float64) float64 { return env(t * T) }, 0.85, 1, 0.3)
		curve(func(t float64) float64 { return env(t*T) * nymfLfoAt(lfoW, t*T/per) }, 0.85, 2, 1)
		s := "DELAY " + nymfDelay.show(A[0]) + "  ·  FADE " + nymfFade.show(A[1])
		if A[2] >= 0.5 {
			s += "  ·  KEY SYNC"
		}
		info(s)
	}
}

func init() {
	instVoiceDraw[17] = drawNymfLive
	instOscDraw[17] = drawNymfOsc
}
