package main

// LYRA (kind 25, engine 49): after the SOMA Lyra-8 (Instruments/LYRA-8_manual_Eng_V2_1.pdf), the
// "organismic" drone synthesizer. A note is one of its four voice pairs: two voices (A, and B tuned
// by ear against it) whose SHARP bends them from a sine-ish triangle to a square, the pair's sensor
// envelope (TOUCH, HOLD, BEND, FAST), its MOD from the next pair (OPEN or a closed LOOP), the HYPER
// LFO or the whole output (TOTAL FB), each voice's vibrato and drift, the noise, and the DISTORTION.
// The track's VOICES are the eight voices (four notes, four pairs); the MOD DELAY is the track's
// DELAY send. The engine: dsp/inst_lyra.h.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	lyraSources = []string{"OFF", "PAIR", "LFO", "TOTAL FB"}
	lyraStructs = []string{"OPEN", "LOOP"}
	lyraRanges  = []string{"BASS", "MID", "HIGH"}
	lyraLogic   = []string{"OR", "AND"}
	lyraOnOff   = []string{"OFF", "ON"}
)

func lyraStep(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}
func lyraClamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// the knobs as the engine reads them
func lyraTuneB(v float64) float64  { return (lyraClamp(v)*2 - 1) * 12 } // semitones
func lyraBeat(v float64) float64   { return 8 * v * v }                 // Hz
func lyraNext(v float64) float64   { return math.Pow(2, 4*lyraClamp(v)-2) }
func lyraTouch(v float64) float64  { return 0.003 * math.Pow(1000, lyraClamp(v)) } // seconds
func lyraLfoHz(v float64) float64  { return 0.05 * math.Pow(800, lyraClamp(v)) }
func lyraDrive(v float64) float64  { return 1 + 60*v*v }
func lyraModOct(v float64) float64 { return 3 * v * v } // octaves of swing at 110 Hz

// lyraSat: the engine's cubic soft clip; lyraWaveAt: a voice at phase p with SHARP g (as LyraWave)
func lyraSat(x float64) float64 {
	x = math.Max(-1.5, math.Min(1.5, x))
	return x - 0.14814815*x*x*x
}
func lyraGain(sharp float64) float64 { return 1 + 30*sharp*sharp*sharp }
func lyraWaveAt(p, g float64) float64 {
	q := p + 0.25
	q -= math.Floor(q)
	t := 1 - 4*math.Abs(q-0.5)
	s := t * (1.5 - 0.5*t*t)
	return lyraSat(g*s) / lyraSat(math.Min(g, 1.5))
}

func lyraHz(hz float64) string {
	switch {
	case hz < 1:
		return fmt.Sprintf("%.2f HZ", hz)
	case hz < 10:
		return fmt.Sprintf("%.1f HZ", hz)
	}
	return fmt.Sprintf("%d HZ", int(hz+0.5))
}

func lyraSharpName(v float64) string {
	switch {
	case v < 0.03:
		return "SINE"
	case v > 0.97:
		return "SQUARE"
	}
	return pct(v)
}

var (
	lyraSharpP = param{key: "v1", label: "SHARP", max: 1, show: lyraSharpName}
	lyraDriveP = param{key: "v3", label: "DRIVE", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return fmt.Sprintf("x%.1f", lyraDrive(v))
	}}
	lyraTuneP = param{key: "o1", label: "TUNE B", max: 1, show: func(v float64) string { return fmt.Sprintf("%+.2f ST", lyraTuneB(v)) }}
	lyraBeatP = param{key: "o2", label: "BEAT", max: 1, show: func(v float64) string { return lyraHz(lyraBeat(v)) }}
	lyraBlend = param{key: "o4", label: "BLEND", max: 1, show: func(v float64) string {
		switch {
		case v < 0.02:
			return "A"
		case v > 0.98:
			return "B"
		case math.Abs(v-0.5) < 0.02:
			return "A = B"
		}
		return fmt.Sprintf("A %d B %d", int((1-v)*99+0.5), int(v*99+0.5))
	}}
	lyraNextP = param{key: "x11", label: "NEXT", max: 1, show: func(v float64) string { return fmt.Sprintf("x%.2f", lyraNext(v)) }}
	lyraHoldP = param{key: "x21", label: "HOLD", max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return pct(v)
	}}
	lyraBendP = param{key: "x22", label: "BEND", max: 1, show: func(v float64) string { return fmt.Sprintf("-%.1f ST", 5*v*v) }}
	lyraFreqA = param{key: "x30", label: "FREQ A", max: 1, show: func(v float64) string { return lyraHz(lyraLfoHz(v)) }}
	lyraFreqB = param{key: "x31", label: "FREQ B", max: 1, show: func(v float64) string { return lyraHz(lyraLfoHz(v)) }}
	lyraVibP  = param{key: "x40", label: "VIBRATO", max: 1, show: func(v float64) string {
		if c := int(35*v*v + 0.5); c > 0 {
			return fmt.Sprintf("%d C", c)
		}
		return "OFF"
	}}
	lyraDriftP = param{key: "x41", label: "DRIFT", max: 1, show: func(v float64) string { return fmt.Sprintf("%d C", int(25*v*v+0.5)) }}
)

var lyraDef = instDef{name: "LYRA", style: "LYRA-8 · PAIRS, SHARP, FM LOOPS, HYPER LFO", col: 0xD070FF, // after the SOMA Lyra-8 (Instruments/)
	v:    [4]param{lyraSharpP, cont("v2", "MOD"), lyraDriveP, cont("v4", "MIX")},
	vAlt: 2,
	osc: []oscLayer{
		{"PAIR", [3]param{lyraTuneP, lyraBeatP, stepParam("o3", "RANGE", 3, lyraRanges)}, ptr(lyraBlend), 2},
		{"MOD", [3]param{stepParam("x10", "SOURCE", 4, lyraSources), lyraNextP, stepParam("x12", "STRUCT", 2, lyraStructs)}, nil, 2},
		{"SENSOR", [3]param{msParam("x20", "TOUCH", 0.003, 3), lyraHoldP, lyraBendP}, ptr(stepParam("x23", "FAST", 2, lyraOnOff)), 2},
		{"HYPER LFO", [3]param{lyraFreqA, lyraFreqB, stepParam("x32", "AND/OR", 2, lyraLogic)}, ptr(stepParam("x33", "LINK", 2, lyraOnOff)), 2},
		{"ORGANISM", [3]param{lyraVibP, lyraDriftP, cont("x42", "NOISE")}, nil, 2},
	},
	vHint: "SHIFT + K3  MIX  ·  MOD NEEDS A SOURCE (MOD LAYER)",
	oHint: "SHIFT + K3  BLEND / FAST / LINK  ·  DELAY: THE SEND",
}

// lyraSensor: the pair's envelope at time t (s): the key held for hold s, pressure T, as the engine runs it
func lyraSensor(X [4]float64, t, hold float64) float64 {
	fast := X[3] >= 0.5
	pr := 0.8
	T := 0.35 + 0.65*pr
	H := lyraClamp(X[1])
	fall := 2.5
	if fast {
		T, H, fall = 0.2+0.8*pr*math.Sqrt(pr), lyraClamp(1.4*X[1]-0.4), 0.12
	}
	tc := lyraTouch(X[0]) / 2.3
	if t <= hold {
		return math.Max(H, T*(1-math.Exp(-t/tc)))
	}
	e := T * (1 - math.Exp(-hold/tc)) * math.Exp(-2.3*(t-hold)/fall)
	return math.Max(H, e)
}

// lyraLfo: the HYPER LFO at time t (OR: the mean of two squares, AND: high while both are; LINK: A bends B)
func lyraLfo(L [4]float64, t float64) (out, a, b float64) {
	fa, fb := lyraLfoHz(L[0]), lyraLfoHz(L[1])
	pa := fa * t
	pb := fb * t
	if L[3] >= 0.5 { // LINK: B's phase pushed along by A's triangle (integrated)
		q := pa - math.Floor(pa)
		F := 2*q*q - q // the triangle's integral over its cycle (it comes back to 0)
		if q > 0.5 {
			F = 3*q - 2*q*q - 1
		}
		pb += 0.7 * fb / fa * F
	}
	sq := func(p float64) float64 {
		if p-math.Floor(p) < 0.5 {
			return 1
		}
		return -1
	}
	a, b = sq(pa), sq(pb)
	if L[2] >= 0.5 {
		out = -1
		if a > 0 && b > 0 {
			out = 1
		}
		return
	}
	return 0.5 * (a + b), a, b
}

// drawLyraOsc: each layer's picture under the tabs
func drawLyraOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2+5, (bot-top)/2*0.75 // under the info line
	W := gx1 - gx0 - 8
	const N = 240
	xs, ys := make([]float64, N+1), make([]float64, N+1)
	plot := func(f func(u float64) float64, w float64, cl uint32, al float64) {
		for i := 0; i <= N; i++ {
			u := float64(i) / N
			xs[i], ys[i] = gx0+4+u*W, mid-amp*math.Max(-1.1, math.Min(1.1, f(u)))
		}
		c.Polyline(xs, ys, w, cl, al)
	}
	g := lyraGain(lyraClamp(v[0]))
	P, M := X[0], X[1]
	src := lyraStep(M[0], 4)
	switch sel {
	case 0: // the pair: A solid, B faint at its interval, their sum's beat as a shadow
		r := math.Pow(2, lyraTuneB(P[0])/12)
		ga, gb := math.Sqrt(1-lyraClamp(P[3])), math.Sqrt(lyraClamp(P[3]))
		bt := lyraBeat(P[1])
		plot(func(u float64) float64 {
			return 0.5 * (ga*lyraWaveAt(u*3, g) + gb*lyraWaveAt(u*3*r+u*bt*0.4, g))
		}, 1, uDim, 0.45)
		plot(func(u float64) float64 { return gb * lyraWaveAt(u*3*r+u*bt*0.4, g) }, 1, col, 0.45)
		plot(func(u float64) float64 { return ga * lyraWaveAt(u*3, g) }, 2, col, 1)
		info(fmt.Sprintf("B %+.2f ST  ·  BEAT %s  ·  %s", lyraTuneB(P[0]), lyraHz(bt), lyraRanges[lyraStep(P[2], 3)]))
	case 1: // A as the MOD source bends it (at a middling note), the modulator faint
		nr := lyraNext(M[1])
		oct := lyraModOct(lyraClamp(v[1])) * math.Sqrt(110.0/220)
		mod := make([]float64, N+1)
		ph, pn, fb := 0.0, 0.0, 0.0
		L := X[3]
		for i := 0; i <= N; i++ {
			u := float64(i) / N
			wn := lyraWaveAt(pn, g)
			e := 0.0 // octaves, as the engine has them
			switch src {
			case 1:
				e = oct * wn
			case 2:
				l, _, _ := lyraLfo(L, u*0.5)
				e = 2 * v[1] * v[1] * l
			case 3:
				e = 3 * oct * math.Max(-0.5, math.Min(0.5, fb))
			}
			ph += math.Min(4.0/N*math.Pow(2, e), 0.45)
			nd := 4.0 / N * nr
			if src == 1 && M[2] >= 0.5 {
				nd *= math.Pow(2, 0.7*oct*0.7*lyraWaveAt(ph, g))
			}
			pn += nd
			y := lyraWaveAt(ph, g)
			fb = 0.3 * y
			mod[i] = y
		}
		if src == 1 {
			plot(func(u float64) float64 { return 0.6 * lyraWaveAt(u*4*nr, g) }, 1, uDim, 0.4)
		}
		plot(func(u float64) float64 { return mod[int(math.Round(u*N))] }, 2, col, 1)
		s := lyraSources[src]
		switch src {
		case 0:
			s = "OFF: THE ORGAN"
		case 1:
			s = "PAIR " + lyraStructs[lyraStep(M[2], 2)] + "  ·  NEXT " + lyraNextP.show(M[1])
		}
		if src != 0 {
			s += fmt.Sprintf("  ·  %.1f OCT", lyraModOct(lyraClamp(v[1])))
		}
		info(s)
	case 2: // the sensor envelope: the key held a while, then let go; HOLD its floor
		S := X[2]
		T := math.Max(1.5, lyraTouch(S[0])*1.6+1.2)
		hold := T * 0.45
		plot(func(u float64) float64 { return 2*lyraSensor(S, u*T, hold) - 1 }, 2, col, 1)
		if h := lyraClamp(S[1]); h > 0.005 {
			y := mid - amp*(2*h-1)
			for x := gx0 + 4; x < gx1-4; x += 6 {
				c.Line(x, y, x+3, y, 1, uDim, 0.6)
			}
		}
		xk := gx0 + 4 + W*0.45
		c.Line(xk, top+2, xk, bot-2, 1, uFaint, 0.8)
		fast := "FAST OFF"
		if S[3] >= 0.5 {
			fast = "FAST"
		}
		info(fmt.Sprintf("TOUCH %s  ·  HOLD %s  ·  %s", msParam("", "", 0.003, 3).show(S[0]), lyraHoldP.show(S[1]), fast))
	case 3: // the HYPER LFO over two seconds: its two squares faint, what it makes solid
		L := X[3]
		const T = 2.0
		plot(func(u float64) float64 { _, a, _ := lyraLfo(L, u*T); return 0.9*a*0.5 + 0.45 }, 1, uDim, 0.4)
		plot(func(u float64) float64 { _, _, b := lyraLfo(L, u*T); return 0.9*b*0.5 - 0.45 }, 1, uDim, 0.4)
		plot(func(u float64) float64 { o, _, _ := lyraLfo(L, u*T); return 0.9 * o }, 2, col, 1)
		s := fmt.Sprintf("A %s  ·  B %s  ·  %s", lyraHz(lyraLfoHz(L[0])), lyraHz(lyraLfoHz(L[1])), lyraLogic[lyraStep(L[2], 2)])
		if L[3] >= 0.5 {
			s += " · LINK"
		}
		info(s)
	default: // ORGANISM: three voices' pitch over four seconds (vibrato + drift), the noise as dots
		O := X[4]
		for k := 2; k >= 0; k-- {
			rate := 4.4 + 2.2*float64(k)/2
			seed := float64(k) * 2.7
			w, al := 1.0, 0.45
			if k == 0 {
				w, al = 2, 1
			}
			plot(func(u float64) float64 {
				t := u * 4
				d := math.Sin(t*0.9+seed)*0.6 + math.Sin(t*2.3+seed*1.7)*0.4
				return 0.45*float64(1-k) + 0.5*(O[0]*O[0]*math.Sin(2*math.Pi*rate*t)+O[1]*O[1]*d)
			}, w, col, al)
		}
		n := int(80 * O[2])
		for i := 0; i < n; i++ {
			fx := math.Mod(float64(i)*0.6180339887, 1)
			fy := math.Mod(float64(i)*0.7548776662, 1)
			c.Circle(gx0+4+fx*W, top+4+fy*(bot-top-8), 1, uText, 0.45)
		}
		info(fmt.Sprintf("VIB %s  ·  DRIFT %s  ·  NOISE %s", lyraVibP.show(O[0]), lyraDriftP.show(O[1]), pct(O[2])))
	}
}

func init() {
	instOscDraw[25] = drawLyraOsc
	instLayer[25] = "SECTION"
}
