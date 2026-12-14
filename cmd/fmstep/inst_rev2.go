package main

// REV2 (kind 18): after the Sequential Prophet Rev2 (Instruments/Prophet-Rev2-Users-Guide-1.2.2.pdf), one voice
// of it: two DCOs with SHAPE (saw, saw+tri, tri, pulse, crossfaded) and SHAPE MOD, OSC 1 synced to OSC 2, the
// sub octave, noise, OSC SLOP, the Curtis low-pass (2 / 4 pole), a filter env (the AMP page is the amp env),
// AUDIO MOD, glide, an aux env on OSC 1's pitch and an LFO on SHAPE MOD. The engine: dsp/inst_rev2.h.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	rev2PoleNames  = []string{"2 POLE", "4 POLE"}
	rev2OnOff      = []string{"OFF", "ON"}
	rev2ShapeNames = []string{"SAW", "SAW+TRI", "TRI", "PULSE"}
)

func rev2Step(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

func rev2C(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// rev2N: a knob as the panel numbers it, 0-127
func rev2N(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%d", int(v*127+0.5)) }}
}

func rev2CutoffHz(v float64) float64 { return 20 * math.Pow(1000, rev2C(v)) }

func rev2HzStr(hz float64) string {
	if hz < 1000 {
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

// the engine's curves (dsp/inst_rev2.h)
func rev2EnvOct(v float64) float64 { e := (v - 0.5) * 2; return 7 * e * math.Sqrt(math.Abs(e)) }
func rev2AuxSt(v float64) float64  { e := (v - 0.5) * 2; return 36 * e * math.Abs(e) }
func rev2K4(v float64) float64     { return 4.3 * math.Pow(rev2C(v), 1.3) }
func rev2Kq(v float64) float64     { return 2 - 1.92*math.Pow(rev2C(v), 0.75) }
func rev2Semis(v float64) int      { return int(math.Round((rev2C(v) - 0.5) * 48)) }
func rev2LfoHz(v float64) float64  { return 0.05 * math.Pow(600, rev2C(v)) }

func rev2StStr(st int) string {
	if st == 0 {
		return "0 ST"
	}
	return fmt.Sprintf("%+d ST", st)
}

// rev2ShapeName: where SHAPE is: one of the panel's four, or the two it's between
func rev2ShapeName(v float64) string {
	x := rev2C(v) * 3
	i := min(2, int(x))
	f := x - float64(i)
	switch {
	case f < 0.05:
		return rev2ShapeNames[i]
	case f > 0.95:
		return rev2ShapeNames[i+1]
	}
	return rev2ShapeNames[i] + ">" + rev2ShapeNames[i+1]
}

// rev2One / rev2WaveAt: the wave at phase p, as the engine shapes it (naive)
func rev2One(i int, w, p float64) float64 {
	p -= math.Floor(p)
	saw := func(q float64) float64 { q -= math.Floor(q); return 2*q - 1 }
	tri := func() float64 {
		pk := 0.1 + 0.8*w
		if p < pk {
			return -1 + 2*p/pk
		}
		return 1 - 2*(p-pk)/(1-pk)
	}
	switch i {
	case 0, 1:
		o := math.Abs(w-0.5) * 0.96
		s := saw(p)
		if o > 0.002 {
			s = (saw(p) + saw(p+o)) * 0.5 * (1 + o)
		}
		if i == 0 {
			return s
		}
		return 0.62 * (s + tri())
	case 2:
		return tri()
	}
	pw := 0.01 + 0.98*w
	if p < pw {
		return 0.78 * (1 - (2*pw - 1))
	}
	return 0.78 * (-1 - (2*pw - 1))
}

func rev2WaveAt(s, w, p float64) float64 {
	x := rev2C(s) * 3
	i := min(2, int(x))
	f := x - float64(i)
	if f < 0.05 {
		return rev2One(i, w, p)
	}
	if f > 0.95 {
		return rev2One(i+1, w, p)
	}
	f = (f - 0.05) / 0.9
	return rev2One(i, w, p)*(1-f) + rev2One(i+1, w, p)*f
}

func rev2ModStr(v float64) string {
	if math.Abs(v-0.5) < 0.01 {
		return "50"
	}
	return fmt.Sprintf("%d", int(v*99+0.5))
}

var (
	rev2Cutoff = param{key: "v1", label: "CUTOFF", max: 1, show: func(v float64) string { return rev2HzStr(rev2CutoffHz(v)) }}
	rev2Env    = param{key: "v3", label: "ENV AMOUNT", max: 1, show: func(v float64) string {
		o := rev2EnvOct(v)
		if math.Abs(o) < 0.05 {
			return "0"
		}
		return fmt.Sprintf("%+.1f OCT", o)
	}}
	rev2FreqP = func(key string) param {
		return param{key: key, label: "FREQ", max: 1, steps: 49, show: func(v float64) string { return rev2StStr(rev2Semis(v)) }}
	}
	rev2ShapeP = func(key string) param { return param{key: key, label: "SHAPE", max: 1, show: rev2ShapeName} }
	rev2SModP  = func(key string) param { return param{key: key, label: "SHAPE MOD", max: 1, show: rev2ModStr} }
	rev2Fine   = param{key: "x13", label: "FINE TUNE", max: 1, show: func(v float64) string { return fmt.Sprintf("%+d C", int(math.Round((v-0.5)*100))) }}
	rev2Mix    = param{key: "x20", label: "OSC MIX", max: 1, show: func(v float64) string {
		return fmt.Sprintf("%d / %d", int((1-v)*100+0.5), int(v*100+0.5))
	}}
	rev2Key   = param{key: "x30", label: "KEY AMOUNT", max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f:1", v*2) }}
	rev2Glide = param{key: "x33", label: "GLIDE", max: 1, show: func(v float64) string {
		if v <= 0.01 {
			return "OFF"
		}
		return msParam("", "", 0.003, 3).show(v) + "/OCT"
	}}
	rev2Aux = param{key: "x50", label: "AUX > OSC 1", max: 1, show: func(v float64) string {
		st := rev2AuxSt(v)
		if math.Abs(st) < 0.05 {
			return "0"
		}
		return fmt.Sprintf("%+.1f ST", st)
	}}
	rev2LfoRate = param{key: "x53", label: "LFO RATE", max: 1, show: func(v float64) string {
		hz := rev2LfoHz(v)
		if hz < 1 {
			return fmt.Sprintf("%.2f HZ", hz)
		}
		return fmt.Sprintf("%.1f HZ", hz)
	}}
)

var rev2Def = instDef{name: "REV2", style: "PROPHET REV2 · 2 DCO, SHAPE MOD, CURTIS 2/4 POLE", col: 0xE06090, // after the Sequential Prophet Rev2 (Instruments/)
	v:    [4]param{rev2Cutoff, rev2N("v2", "RESONANCE"), rev2Env, stepParam("v4", "4 POLE", 2, rev2PoleNames)},
	vAlt: 2,
	osc: []oscLayer{
		{"OSC 1", [3]param{rev2FreqP("o1"), rev2ShapeP("o2"), rev2SModP("o3")}, ptr(stepParam("o4", "SYNC", 2, rev2OnOff)), 2},
		{"OSC 2", [3]param{rev2FreqP("x10"), rev2ShapeP("x11"), rev2SModP("x12")}, ptr(rev2Fine), 2},
		{"MIXER", [3]param{rev2Mix, rev2N("x21", "SUB OCTAVE"), rev2N("x22", "NOISE")}, ptr(rev2N("x23", "OSC SLOP")), 2},
		{"FILTER", [3]param{rev2Key, rev2N("x31", "VELOCITY"), rev2N("x32", "AUDIO MOD")}, ptr(rev2Glide), 2},
		{"FILT ENV", [3]param{msParam("x40", "ATTACK", 0.001, 10), msParam("x41", "DECAY", 0.001, 10), rev2N("x42", "SUSTAIN")}, ptr(msParam("x43", "RELEASE", 0.001, 10)), 2},
		{"MOD", [3]param{rev2Aux, msParam("x51", "AUX DECAY", 0.005, 5), rev2N("x52", "LFO > SHAPE")}, ptr(rev2LfoRate), 2},
	},
	vHint: "SHIFT + K3  4 POLE  ·  ENV AMOUNT: LEFT INVERTS",
	oHint: "SHIFT + K3  SYNC / FINE / SLOP / GLIDE / REL / RATE",
}

// rev2Curve: the Curtis low-pass, 20 Hz .. 20 kHz across the graph, +18 .. -42 dB from top to bot.
// 4 pole: the ladder of four (a little of the input around the loop, as the engine); 2 pole: the SVF.
func rev2Curve(fc, res float64, four bool, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	k4, kq := rev2K4(res), rev2Kq(res)
	for x := 0.0; x <= W; x++ {
		w := 20 * math.Pow(1000, x/W) / fc
		var db float64
		if four {
			re, im := 1.0, 0.0
			for i := 0; i < 4; i++ {
				re, im = re-im*w, im+re*w
			}
			re += k4
			g := (1 + 0.45*k4) * 1.5 / (1 + 0.18*k4) * (1 + 0.25*k4) / 1.5
			db = 20 * math.Log10(g/math.Hypot(re, im))
		} else {
			db = 20 * math.Log10(1/math.Hypot(1-w*w, kq*w))
		}
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawREV2Live: the filter at CUTOFF (solid) and where the env takes it (faint), its slope, the levels
func drawREV2Live(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	four := v[3] >= 0.5
	fc := rev2CutoffHz(v[0])
	if eg := rev2EnvOct(v[2]); math.Abs(eg) > 0.05 {
		xs, ys := rev2Curve(fc*math.Pow(2, eg), v[1], four, top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := rev2Curve(fc, v[1], four, top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, rev2HzStr(fc)+"  ·  RES "+rev2N("", "").show(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := rev2PoleNames[rev2Step(v[3], 2)]
	if four && rev2K4(v[1]) >= 4 {
		s += "  ·  SINGS"
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
	_ = X
}

// drawREV2Osc: each layer's picture under the tabs
func drawREV2Osc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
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
	st1, st2 := rev2Semis(X[0][0]), rev2Semis(X[1][0])
	r1 := math.Pow(2, (float64(st1-st2)-(X[1][3]-0.5))/12) // OSC 1 against OSC 2 (the master)
	sync := X[0][3] >= 0.5
	w2 := func(p float64) float64 { return rev2WaveAt(X[1][1], X[1][2], p) }
	w1 := func(p float64) float64 { return rev2WaveAt(X[0][1], X[0][2], p*r1) }
	if sync {
		w1 = func(p float64) float64 { return rev2WaveAt(X[0][1], X[0][2], (p-math.Floor(p))*r1) }
	}
	switch sel {
	case 0: // OSC 1; with SYNC it starts again each time OSC 2 comes round (faint)
		if sync {
			wave(w2, 3, 0.55, 1, col, 0.25)
			wave(w1, 3, 0.8, 2, col, 1)
		} else {
			wave(func(p float64) float64 { return rev2WaveAt(X[0][1], X[0][2], p) }, 3, 0.8, 2, col, 1)
		}
		s := rev2StStr(st1) + "  ·  " + rev2ShapeName(X[0][1]) + "  ·  MOD " + rev2ModStr(X[0][2])
		if sync {
			s = "SYNC  ·  " + s
		}
		info(s)
	case 1: // OSC 2
		wave(w2, 3, 0.8, 2, col, 1)
		info(rev2StStr(st2) + " " + rev2Fine.show(X[1][3]) + "  ·  " + rev2ShapeName(X[1][1]) + "  ·  MOD " + rev2ModStr(X[1][2]))
	case 2: // MIXER: the mix into the filter, the noise as dots, SLOP as faint copies a little off
		mx, sub, nz, sl := X[2][0], X[2][1], X[2][2], X[2][3]
		mixAt := func(det float64) func(p float64) float64 {
			return func(p float64) float64 {
				x := w1(p*(1+det))*(1-mx) + w2(p*(1-det))*mx + 0.8*sub*rev2One(3, 0.5, p*r1/2)
				return math.Tanh(x * 0.9)
			}
		}
		if sl > 0.01 {
			wave(mixAt(0.12*sl), 2, 0.8, 1, col, 0.4)
			wave(mixAt(-0.12*sl), 2, 0.8, 1, col, 0.4)
		}
		wave(mixAt(0), 2, 0.8, 2, col, 1)
		n := int(60 * nz)
		for i := 0; i < n; i++ {
			fx := math.Mod(float64(i)*0.6180339887, 1)
			fy := math.Mod(float64(i)*0.7548776662, 1)
			c.Circle(gx0+4+fx*W, mid+(fy*2-1)*amp*0.8, 1, uText, 0.5)
		}
		s := rev2Mix.show(mx) + "  ·  SUB " + rev2N("", "").show(sub) + "  ·  NOISE " + rev2N("", "").show(nz)
		if sl > 0.005 {
			s += "  ·  SLOP " + rev2N("", "").show(sl)
		}
		info(s)
	case 3: // FILTER: the response at C4, and two octaves up the keys (KEY AMOUNT, faint)
		four := v[3] >= 0.5
		fc := rev2CutoffHz(v[0])
		if X[3][0] > 0.01 {
			xs, ys := rev2Curve(fc*math.Pow(2, 4*X[3][0]), v[1], four, top, bot)
			c.Polyline(xs, ys, 1, col, 0.3)
		}
		xs, ys := rev2Curve(fc, v[1], four, top, bot)
		c.Polyline(xs, ys, 2, col, 1)
		s := "KEY " + rev2Key.show(X[3][0]) + "  ·  VEL " + rev2N("", "").show(X[3][1])
		if X[3][2] > 0.005 {
			s += "  ·  AM " + rev2N("", "").show(X[3][2])
		}
		if X[3][3] > 0.01 {
			s += "  ·  GL " + rev2Glide.show(X[3][3])
		}
		info(s)
	case 4: // FILT ENV
		E := X[4]
		t := func(x float64) float64 { return 0.001 * math.Pow(10000, x) }
		T := drawADSR(c, col, t(E[0]), t(E[1]), E[2], t(E[3]), top, bot)
		info(fmt.Sprintf("%.2f S  ·  ENV %s", T, rev2Env.show(v[2])))
	default: // MOD: the aux env's fall in OSC 1's pitch (up or down), the LFO (faint) over 2 s
		M := X[5]
		dec := 0.005 * math.Pow(1000, rev2C(M[1]))
		st := rev2AuxSt(M[0])
		T := 2.0
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			e := math.Exp(-6.9 * x / W * T / dec)
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*0.85*e*math.Copysign(math.Sqrt(math.Abs(st)/36), st))
		}
		if M[2] > 0.005 {
			hz := rev2LfoHz(M[3])
			wave(func(p float64) float64 { q := p - math.Floor(p); return 1 - 4*math.Abs(q-0.5) }, hz*T, 0.85*M[2], 1, col, 0.35)
		}
		c.Line(gx0+4, mid, gx1-4, mid, 1, uFaint, 0.5)
		c.Polyline(xs, ys, 2, col, 1)
		s := "AUX " + rev2Aux.show(M[0])
		if M[2] > 0.005 {
			s += "  ·  LFO " + rev2N("", "").show(M[2]) + " @ " + rev2LfoRate.show(M[3])
		}
		info(s)
	}
}

func init() {
	instVoiceDraw[18] = drawREV2Live
	instOscDraw[18] = drawREV2Osc
}
