package main

// BS2 (kind 16): after the Novation Bass Station II (Instruments/bass_station_ii_user_guide_4.14_v3_en.pdf),
// one voice of it: two oscillators (sine, triangle, saw, pulse with its width and PW MOD), a sub locked to
// OSC 1, ring mod, sync, noise, the Classic (LP / BP / HP, 12 / 24 dB) and Acid (diode ladder) filters,
// overdrive before them and distortion after, a Mod Env (the AMP page is the Amp Env), glide.
// The engine: dsp/inst_bs2.h.

import (
	"fmt"
	"math"
	"math/cmplx"

	"fmstep/internal/gfx"
)

var (
	bs2RangeNames = []string{"16'", "8'", "4'", "2'"}
	bs2WaveNames  = []string{"SINE", "TRI", "SAW", "PULSE"}
	bs2SubNames   = []string{"-1 SINE", "-1 PULSE", "-1 SQUARE", "-2 SINE", "-2 PULSE", "-2 SQUARE"}
	bs2TypeNames  = []string{"LP 12", "LP 24", "BP 12", "BP 24", "HP 12", "HP 24", "ACID"}
	bs2OnOff      = []string{"OFF", "ON"}
)

func bs2Step(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

func bs2CutoffHz(v float64) float64 { return 20 * math.Pow(1000, math.Max(0, math.Min(1, v))) }

func bs2HzStr(hz float64) string {
	if hz < 1000 {
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

// bs2Bip: ENV PITCH as octaves (the engine's: +/- 8, finer near the middle); bs2Lin: MOD ENV (straight)
func bs2Bip(v float64) float64 { e := (v - 0.5) * 2; return 8 * e * math.Abs(e) }
func bs2Lin(v float64) float64 { return 16 * (v - 0.5) }

func bs2OctStr(o float64) string {
	if math.Abs(o) < 0.05 {
		return "0"
	}
	return fmt.Sprintf("%+.1f OCT", o)
}

// the Mod Env's times (the engine's curves through the guide's points)
func bs2AtkT(v float64) float64 {
	v = math.Max(0, math.Min(1, v))
	return math.Exp(-6.908 + 13.475*v - 4.862*v*v)
}
func bs2DecT(v float64) float64 {
	v = math.Max(0, math.Min(1, v))
	return math.Exp(-6.215 + 8.754*v - 0.236*v*v)
}

func bs2TimeStr(t float64) string {
	if t >= 1 {
		return fmt.Sprintf("%.1f S", t)
	}
	return fmt.Sprintf("%d MS", int(t*1000+0.5))
}

// bs2Semis: OSC 2 PITCH, +/- 24 semitones resting on each (TuneSemis)
func bs2Semis(v float64) float64 {
	st := (v - 0.5) * 48
	r := math.Round(st)
	f := st - r
	return r + 4*f*f*f
}

// bs2PW: PULSE WIDTH, 5 .. 95 %
func bs2PW(v float64) float64 { return 0.05 + 0.9*math.Max(0, math.Min(1, v)) }

// bs2WaveAt: the oscillator's wave at phase p, as the engine shapes it
func bs2WaveAt(w int, p, pw float64) float64 {
	p -= math.Floor(p)
	switch w {
	case 0:
		return math.Sin(2 * math.Pi * p)
	case 1:
		q := math.Mod(p+0.25, 1)
		return 1 - 4*math.Abs(q-0.5)
	case 2:
		return 2*math.Mod(p+0.5, 1) - 1
	}
	if p < pw {
		return 1 - (2*pw - 1)
	}
	return -1 - (2*pw - 1)
}

func bs2Pct(v float64) string { return fmt.Sprintf("%d", int(v*99+0.5)) }

var (
	bs2Freq = param{key: "v1", label: "FREQUENCY", max: 1, show: func(v float64) string { return bs2HzStr(bs2CutoffHz(v)) }}
	bs2Env  = param{key: "v3", label: "MOD ENV", max: 1, show: func(v float64) string { return bs2OctStr(bs2Lin(v)) }}
	bs2PWP  = param{key: "o3", label: "PULSE WIDTH", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(bs2PW(v)*100+0.5)) }}
	bs2PWM  = param{key: "o4", label: "PW MOD", max: 1, show: func(v float64) string {
		d := (v - 0.5) * 2
		switch {
		case math.Abs(d) < 0.02:
			return "OFF"
		case d < 0:
			return fmt.Sprintf("ENV %d", int(-d*99+0.5))
		}
		return fmt.Sprintf("LFO %d", int(d*99+0.5))
	}}
	bs2Pitch = param{key: "x10", label: "PITCH", max: 1, show: func(v float64) string {
		st := bs2Semis(v)
		if math.Abs(st-math.Round(st)) < 0.04 {
			if math.Round(st) == 0 {
				return "0 ST"
			}
			return fmt.Sprintf("%+d ST", int(math.Round(st)))
		}
		return fmt.Sprintf("%+.2f", st)
	}}
	bs2Fine = param{key: "x11", label: "FINE", max: 1, show: func(v float64) string {
		c := int(math.Round((v - 0.5) * 200))
		if c == 0 {
			return "0 C"
		}
		return fmt.Sprintf("%+d C", c)
	}}
	bs2Glide = param{key: "x32", label: "GLIDE", max: 1, show: func(v float64) string {
		if v <= 0.01 {
			return "OFF"
		}
		return bs2TimeStr(0.002 * math.Pow(2500, v))
	}}
	bs2EnvPitch = param{key: "x33", label: "ENV PITCH", max: 1, show: func(v float64) string { return bs2OctStr(bs2Bip(v)) }}
	bs2Track    = param{key: "x43", label: "TRACKING", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(v*100+0.5)) }}
	bs2Atk      = param{key: "x50", label: "ATTACK", max: 1, show: func(v float64) string { return bs2TimeStr(bs2AtkT(v)) }}
	bs2Dec      = param{key: "x51", label: "DECAY", max: 1, show: func(v float64) string { return bs2TimeStr(bs2DecT(v)) }}
	bs2Rel      = param{key: "x53", label: "RELEASE", max: 1, show: func(v float64) string {
		if v <= 0.005 {
			return "AMP"
		}
		return bs2TimeStr(bs2DecT(v))
	}}
)

var bs2Def = instDef{name: "BS2", style: "BASS STATION II · 2 OSC + SUB, RING, ACID / CLASSIC", col: 0xFF7050, // after the Novation Bass Station II (Instruments/)
	v:    [4]param{bs2Freq, cont("v2", "RESONANCE"), bs2Env, cont("v4", "DISTORTION")},
	vAlt: 2,
	osc: []oscLayer{
		{"OSC 1", [3]param{stepParam("o1", "RANGE", 4, bs2RangeNames), stepParam("o2", "WAVE", 4, bs2WaveNames), bs2PWP}, ptr(bs2PWM), 2},
		{"OSC 2", [3]param{bs2Pitch, bs2Fine, stepParam("x12", "WAVE", 4, bs2WaveNames)}, ptr(stepParam("x13", "SYNC 1-2", 2, bs2OnOff)), 2},
		{"MIXER", [3]param{cont("x20", "OSC 1"), cont("x21", "OSC 2"), cont("x22", "SUB")}, ptr(stepParam("x23", "SUB WAVE", 6, bs2SubNames)), 2},
		{"RING", [3]param{cont("x30", "RING 1*2"), cont("x31", "NOISE"), bs2Glide}, ptr(bs2EnvPitch), 2},
		{"FILTER", [3]param{stepParam("x40", "TYPE", 7, bs2TypeNames), cont("x41", "OVERDRIVE"), cont("x42", "OSC FILT MOD")}, ptr(bs2Track), 2},
		{"MOD ENV", [3]param{bs2Atk, bs2Dec, cont("x52", "SUSTAIN")}, ptr(bs2Rel), 2},
	},
	vHint: "SHIFT + K3  DISTORTION  ·  TYPE ON FILTER",
	oHint: "SHIFT + K3  PW MOD / SYNC / SUB / ENV PITCH ..",
}

// bs2Resp: the filter's response in dB at f for cutoff fc (the engine's filters, linear: the Classic
// state-variable pair, the Acid diode ladder solved at jw), with the engine's output gains.
func bs2Resp(typ int, fc, res, f float64) float64 {
	if typ == 6 { // ACID: y' = w (M y + e1 u), u = x - k y4
		fs := fc * (1.45 + 1.4*(1-res)*(1-res))
		s := complex(0, f/fs)
		k := 18 * res * math.Sqrt(res)
		// (s I - M) y = e1: tridiagonal, Thomas
		d := [4]complex128{s + 1, s + 1, s + 1, s + 1}
		lo := [4]complex128{0, -0.5, -0.5, -0.5} // below the diagonal
		up := [4]complex128{-1, -0.5, -0.5, 0}   // above it
		b := [4]complex128{1, 0, 0, 0}
		for i := 1; i < 4; i++ {
			m := lo[i] / d[i-1]
			d[i] -= m * up[i-1]
			b[i] -= m * b[i-1]
		}
		g := b[3] / d[3]
		h := g / (1 + complex(k, 0)*g) * complex(1.6*(1+0.35*k), 0)
		return 20 * math.Log10(cmplx.Abs(h)+1e-12)
	}
	c24 := typ&1 == 1
	shape := typ >> 1
	base := 0.8
	if c24 {
		base = 0.383
	}
	ra := math.Max(0.003, base*math.Pow(1-res, 1.6)+0.003-0.3*math.Max(0, res-0.9))
	s := complex(0, f/fc)
	sec := func(R float64) (lp, bp, hp complex128) {
		den := s*s + complex(2*R, 0)*s + 1
		return 1 / den, s / den, s * s / den
	}
	lp, bp, hp := sec(ra)
	lpc := 1 / (1 + 0.5*res*res)
	h := lp * complex(lpc, 0)
	switch shape {
	case 1:
		h = bp * complex(2*base*(1+1.5*res), 0)
	case 2:
		h = hp * complex(lpc, 0)
	}
	if c24 {
		lp2, bp2, hp2 := sec(0.924)
		switch shape {
		case 0:
			h *= lp2
		case 1:
			h *= bp2 * complex(2*0.924, 0)
		default:
			h *= hp2
		}
	}
	return 20 * math.Log10(cmplx.Abs(h)*1.15+1e-12)
}

// bs2Curve: the response, 20 Hz .. 20 kHz across the graph, +18 .. -42 dB from top to bot
func bs2Curve(typ int, fc, res, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		db := bs2Resp(typ, fc, res, 20*math.Pow(1000, x/W))
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawBS2Live: the filter in its TYPE, where FREQUENCY sits (solid), where the Mod Env takes it (faint);
// the mixer's five levels bottom left.
func drawBS2Live(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	typ := bs2Step(X[4][0], 7)
	fc, res := bs2CutoffHz(v[0]), math.Max(0, math.Min(1, v[1]))
	if eg := bs2Lin(v[2]); math.Abs(eg) > 0.05 {
		xs, ys := bs2Curve(typ, fc*math.Pow(2, eg), res, top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := bs2Curve(typ, fc, res, top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	lv := []float64{X[2][0], X[2][1], X[2][2], X[3][0], X[3][1]}
	nm := []string{"1", "2", "S", "R", "N"}
	h := 22.0
	for i, l := range lv {
		x := gx0 + 6 + float64(i)*9
		c.Rect(x, bot-h*l, 5, h*l, col, 0.35+0.5*l)
		c.Text(x+2.5, bot-h-6, nm[i], gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	c.Text(gx0+4, gy0+6, bs2HzStr(fc)+"  ·  RES "+bs2Pct(res), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := bs2TypeNames[typ]
	if typ < 6 {
		s = "CLASSIC " + s
	}
	if v[3] > 0.005 {
		s += "  ·  DIST " + bs2Pct(v[3])
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawBS2Osc: each layer's picture under the tabs
func drawBS2Osc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	wave := func(f func(p float64) float64, cycles, a, w float64, cc uint32, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*a*f(x/W*cycles))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	pw := bs2PW(X[0][2])
	w1, w2 := bs2Step(X[0][1], 4), bs2Step(X[1][2], 4)
	r2 := math.Pow(2, (bs2Semis(X[1][0])+(X[1][1]-0.5)*2)/12) // OSC 2 against OSC 1
	sync := X[1][3] >= 0.5
	o1 := func(p float64) float64 { return bs2WaveAt(w1, p, pw) }
	o2 := func(p float64) float64 { return bs2WaveAt(w2, p*r2, pw) }
	if sync {
		o2 = func(p float64) float64 { return bs2WaveAt(w2, (p-math.Floor(p))*r2, pw) }
	}
	sw := bs2Step(X[2][3], 6)
	sub := func(p float64) float64 {
		div := 2.0
		if sw >= 3 {
			div = 4
		}
		q := p / div
		switch sw % 3 {
		case 0:
			return math.Sin(2 * math.Pi * q)
		case 1:
			return bs2WaveAt(3, q, 0.25)
		}
		return bs2WaveAt(3, q, 0.5)
	}
	lv := func(l float64) float64 { return 0.85 * math.Max(0.08, math.Min(1, l)) }
	switch sel {
	case 0: // OSC 1, and the sub under it (faint)
		if X[2][2] > 0.005 {
			wave(sub, 4, 0.6*lv(X[2][2]), 1, col, 0.3)
		}
		wave(o1, 2, 0.85, 2, col, 1)
		s := bs2RangeNames[bs2Step(X[0][0], 4)] + "  ·  " + bs2WaveNames[w1]
		if w1 == 3 {
			s += fmt.Sprintf(" %d%%", int(pw*100+0.5))
		}
		if m := bs2PWM.show(X[0][3]); m != "OFF" {
			s += "  ·  PWM " + m
		}
		info(s)
	case 1: // OSC 2; with SYNC it starts again each time OSC 1 comes round (faint)
		if sync {
			wave(o1, 2, 0.6, 1, col, 0.25)
		}
		wave(o2, 2, 0.85, 2, col, 1)
		s := bs2Pitch.show(X[1][0]) + "  ·  " + bs2Fine.show(X[1][1]) + "  ·  " + bs2WaveNames[w2]
		if sync {
			s = "SYNC  ·  " + s
		}
		info(s)
	case 2: // MIXER: OSC 1, OSC 2 and the sub summed, as the filter gets them
		mix := func(p float64) float64 {
			return math.Tanh((o1(p)*X[2][0] + o2(p)*X[2][1] + sub(p)*X[2][2]) * 0.9)
		}
		wave(mix, 2, 0.85, 2, col, 1)
		info("1 " + bs2Pct(X[2][0]) + "  ·  2 " + bs2Pct(X[2][1]) + "  ·  SUB " + bs2Pct(X[2][2]) + " " + bs2SubNames[sw])
	case 3: // RING: OSC 1 times OSC 2, the noise as dots
		if X[3][0] > 0.005 {
			wave(func(p float64) float64 { return o1(p) * o2(p) }, 2, lv(X[3][0]), 2, col, 1)
		} else {
			wave(func(p float64) float64 { return o1(p) * o2(p) }, 2, 0.6, 1, col, 0.25)
		}
		n := int(60 * X[3][1])
		for i := 0; i < n; i++ {
			fx := math.Mod(float64(i)*0.6180339887, 1)
			fy := math.Mod(float64(i)*0.7548776662, 1)
			c.Circle(gx0+4+fx*W, mid+(fy*2-1)*amp*0.8, 1, uText, 0.5)
		}
		s := "RING " + bs2Pct(X[3][0]) + "  ·  NOISE " + bs2Pct(X[3][1])
		if X[3][2] > 0.01 {
			s += "  ·  GLIDE " + bs2Glide.show(X[3][2])
		}
		if e := bs2Bip(X[3][3]); math.Abs(e) > 0.05 {
			s += "  ·  PITCH " + bs2OctStr(e)
		}
		info(s)
	case 4: // FILTER: the TYPE at FREQUENCY, and an octave up the keys (TRACKING, faint)
		typ := bs2Step(X[4][0], 7)
		fc, res := bs2CutoffHz(v[0]), math.Max(0, math.Min(1, v[1]))
		if X[4][3] > 0.01 {
			xs, ys := bs2Curve(typ, fc*math.Pow(2, X[4][3]), res, top, bot)
			c.Polyline(xs, ys, 1, col, 0.3)
		}
		xs, ys := bs2Curve(typ, fc, res, top, bot)
		c.Polyline(xs, ys, 2, col, 1)
		s := bs2TypeNames[typ]
		if X[4][1] > 0.005 {
			s += "  ·  OD " + bs2Pct(X[4][1])
		}
		if X[4][2] > 0.005 {
			s += "  ·  OSC MOD " + bs2Pct(X[4][2])
		}
		info(s + "  ·  TRACK " + bs2Track.show(X[4][3]))
	default: // MOD ENV (RELEASE 0: the AMP page's, drawn at 300 ms)
		E := X[5]
		rel := 0.3
		if E[3] > 0.005 {
			rel = bs2DecT(E[3])
		}
		T := drawADSR(c, col, bs2AtkT(E[0]), bs2DecT(E[1]), E[2], rel, top, bot)
		info(fmt.Sprintf("%.2f S  ·  FILTER %s", T, bs2OctStr(bs2Lin(v[2]))))
	}
}

func init() {
	instVoiceDraw[16] = drawBS2Live
	instOscDraw[16] = drawBS2Osc
}
