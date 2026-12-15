package main

// JP08 (kind 24): after the Roland JP-08, the Boutique Jupiter-8 (Instruments/JP-08_e02_w.pdf), one voice of
// it: VCO-1 and VCO-2 (RANGE 64'-2', VCO-2's LOW, six waves), CROSS MOD, SYNC, the SOURCE MIX, the HPF, the
// VCF in -12 / -24 dB with RES, KEY FOLLOW and ENV-1 or ENV-2, VCO MOD (LFO / ENV-1 to VCO-1, 2 or both,
// PWM: MAN, LFO, ENV-1), ENV-1, the LFO with its six waves and DELAY. The AMP page is ENV-2. The engine:
// dsp/inst_jp08.h.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	jp08Waves     = []string{"SINE", "TRI", "SAW", "PULSE", "SQUARE", "NOISE"}
	jp08Range1    = []string{"64'", "32'", "16'", "8'", "4'", "2'"}
	jp08Range2    = []string{"LOW", "64'", "32'", "16'", "8'", "4'", "2'"}
	jp08Slopes    = []string{"-12 DB", "-24 DB"}
	jp08OnOff     = []string{"OFF", "ON"}
	jp08FreqMod   = []string{"VCO-1", "VCO-2", "1+2"}
	jp08PwmSrc    = []string{"MAN", "LFO", "ENV-1"}
	jp08EnvSel    = []string{"ENV-1", "ENV-2"}
	jp08LfoWaves  = []string{"SINE", "TRI", "SAW", "SQUARE", "RANDOM", "NOISE"}
	jp08RangeSemi = []float64{-36, -24, -12, 0, 12, 24}
)

func jp08C(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func jp08Step(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(jp08C(v)*float64(n-1)))))
}

// the engine's curves (dsp/inst_jp08.h)
func jp08CutHz(v float64) float64 { return 16 * math.Pow(2, 10.3*jp08C(v)) }
func jp08EnvOct(v float64) float64 {
	e := (v - 0.5) * 2
	return math.Copysign(8*e*e, e)
}
func jp08Tune(v float64) float64  { u := (jp08C(v) - 0.5) * 2; return 7 * u * math.Abs(u) }
func jp08LfoHz(v float64) float64 { return 0.1 * math.Pow(300, jp08C(v)) }
func jp08LowHz(v float64) float64 { return 0.1 * math.Pow(300, jp08C(v)) }
func jp08HpHz(v float64) float64  { return 20 * math.Pow(100, jp08C(v)) }
func jp08Pw(v float64) float64    { return 0.5 - 0.46*jp08C(v) }
func jp08Xm(v float64) float64    { return 6 * v * v }

func jp08Hz(hz float64) string {
	switch {
	case hz < 10:
		return fmt.Sprintf("%.1f HZ", hz)
	case hz < 1000:
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

func jp08Off(v float64) string {
	if v < 0.005 {
		return "OFF"
	}
	return pct(v)
}

// jp08WaveAt: a VCO wave at phase p (naive), pw the PULSE's width; NOISE as a fixed scribble
func jp08WaveAt(w int, p, pw float64) float64 {
	p -= math.Floor(p)
	switch w {
	case 0:
		return math.Sin(2 * math.Pi * p)
	case 1:
		return 1 - 4*math.Abs(p-0.5)
	case 2:
		return 2*p - 1
	case 3, 4:
		q := pw
		if w == 4 {
			q = 0.5
		}
		if p < q {
			return 0.9 * (1 - (2*q - 1))
		}
		return 0.9 * (-1 - (2*q - 1))
	}
	h := math.Sin(p*1731.7) * 43758.5453
	return 0.8 * (2*(h-math.Floor(h)) - 1)
}

// jp08LfoAt: the LFO's wave at phase p (RANDOM / NOISE: fixed steps / scribbles for the picture)
func jp08LfoAt(w int, p float64) float64 {
	switch w {
	case 0:
		return math.Sin(2 * math.Pi * p)
	case 1:
		q := p - math.Floor(p)
		return 1 - 4*math.Abs(q-0.5)
	case 2:
		q := p - math.Floor(p)
		return 1 - 2*q
	case 3:
		if p-math.Floor(p) < 0.5 {
			return 1
		}
		return -1
	case 4:
		h := math.Sin(math.Floor(p)*12.9898) * 43758.5453
		return 2*(h-math.Floor(h)) - 1
	}
	h := math.Sin(math.Floor(p*24)*78.233) * 43758.5453
	return 2*(h-math.Floor(h)) - 1
}

func jp08StStr(st float64) string {
	if math.Abs(st) < 0.005 {
		return "0 ST"
	}
	if math.Abs(st) < 1 {
		return fmt.Sprintf("%+d C", int(math.Round(st*100)))
	}
	return fmt.Sprintf("%+.2f ST", st)
}

var (
	jp08Cutoff = param{key: "v1", label: "CUTOFF", max: 1, show: func(v float64) string { return jp08Hz(jp08CutHz(v)) }}
	jp08EnvMod = param{key: "v3", label: "ENV MOD", max: 1, show: func(v float64) string {
		o := jp08EnvOct(v)
		if math.Abs(o) < 0.05 {
			return "0"
		}
		return fmt.Sprintf("%+.1f OCT", o)
	}}
	jp08XMod  = param{key: "o3", label: "CROSS MOD", max: 1, show: jp08Off}
	jp08PwP   = param{key: "o4", label: "PULSE WIDTH", max: 1, show: pct}
	jp08TuneP = param{key: "x12", label: "TUNE", max: 1, show: func(v float64) string { return jp08StStr(jp08Tune(v)) }}
	jp08Mix   = param{key: "x30", label: "SOURCE MIX", max: 1, show: func(v float64) string {
		g1, g2 := math.Min(1, 1.4*(1-v)), math.Min(1, 1.4*v)
		return fmt.Sprintf("%d / %d", int(g1*100+0.5), int(g2*100+0.5))
	}}
	jp08Hpf = param{key: "x31", label: "HPF", max: 1, show: func(v float64) string {
		if v <= 0.004 {
			return "OFF"
		}
		return jp08Hz(jp08HpHz(v))
	}}
	jp08Key = param{key: "x32", label: "KEY FOLLOW", max: 1, show: func(v float64) string {
		k := int(math.Round((v - 0.5) * 200))
		if k == 0 {
			return "0"
		}
		return fmt.Sprintf("%+d%%", k)
	}}
	jp08Rate = param{key: "x50", label: "RATE", max: 1, show: func(v float64) string {
		hz := jp08LfoHz(v)
		if hz < 1 {
			return fmt.Sprintf("%.2f HZ", hz)
		}
		return fmt.Sprintf("%.1f HZ", hz)
	}}
	jp08Delay = param{key: "x51", label: "DELAY TIME", max: 1, show: func(v float64) string {
		s := 3 * v * v
		if s < 0.005 {
			return "0"
		}
		return fmt.Sprintf("%.2f S", s)
	}}
	jp08R2 = func() param {
		return param{key: "x10", label: "RANGE", max: 1, steps: 7, show: func(v float64) string { return jp08Range2[jp08Step(v, 7)] }}
	}()
)

var jp08Def = instDef{name: "JP08", style: "JP-08 · 2 VCO, CROSS MOD, SYNC, 12/24 DB VCF", col: 0xFF6060, // after the Roland JP-08 / Jupiter-8 (Instruments/)
	v:    [4]param{jp08Cutoff, cont("v2", "RES"), jp08EnvMod, stepParam("v4", "SLOPE", 2, jp08Slopes)},
	vAlt: 2,
	osc: []oscLayer{
		{"VCO-1", [3]param{stepParam("o1", "RANGE", 6, jp08Range1), stepParam("o2", "WAVE", 6, jp08Waves), jp08XMod}, ptr(jp08PwP), 2},
		{"VCO-2", [3]param{jp08R2, stepParam("x11", "WAVE", 6, jp08Waves), jp08TuneP}, ptr(stepParam("x13", "SYNC", 2, jp08OnOff)), 2},
		{"VCO MOD", [3]param{cont("x20", "LFO MOD"), cont("x21", "ENV MOD"), stepParam("x22", "FREQ MOD", 3, jp08FreqMod)}, ptr(stepParam("x23", "PWM", 3, jp08PwmSrc)), 2},
		{"MIX + VCF", [3]param{jp08Mix, jp08Hpf, jp08Key}, ptr(stepParam("x33", "VCF ENV", 2, jp08EnvSel)), 2},
		{"ENV-1", [3]param{msParam("x40", "A", 0.001, 5), msParam("x41", "D", 0.002, 10), cont("x42", "S")}, ptr(msParam("x43", "R", 0.002, 10)), 2},
		{"LFO", [3]param{jp08Rate, jp08Delay, cont("x52", "VCF LFO")}, ptr(stepParam("x53", "WAVE", 6, jp08LfoWaves)), 2},
	},
	vHint: "SHIFT + K3  SLOPE  ·  ENV MOD: LEFT INVERTS ENV-1",
	oHint: "SHIFT + K3  PW / SYNC / PWM / VCF ENV / R / WAVE",
}

// jp08Curve: the VCF (and the HPF) across 20 Hz .. 20 kHz, +18 .. -42 dB top to bottom
func jp08Curve(fc, res float64, four bool, hp float64, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	k4 := 4.4 * math.Pow(jp08C(res), 1.2)
	kq := math.Max(0.02, 2-2*math.Pow(jp08C(res), 0.7))
	for x := 0.0; x <= W; x += 2 {
		f := 20 * math.Pow(1000, x/W)
		w := f / fc
		var db float64
		if four {
			re, im := 1.0, 0.0
			for i := 0; i < 4; i++ {
				re, im = re-im*w, im+re*w
			}
			re += k4
			db = 20 * math.Log10((1+0.4*k4)*(1+0.32*k4)/math.Hypot(re, im))
		} else {
			db = 20 * math.Log10(1/math.Hypot(1-w*w, kq*w))
		}
		if hp > 0 {
			r := f / hp
			db += 20 * math.Log10(r/math.Sqrt(1+r*r))
		}
		db = math.Max(-42, math.Min(18, db))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

// drawJP08Osc: each layer's picture under the tabs
func drawJP08Osc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	wave := func(f func(p float64) float64, a, w float64, cc uint32, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, math.Max(top, math.Min(bot, mid-amp*a*f(x/W))))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	w1, w2 := jp08Step(X[0][1], 6), jp08Step(X[1][1], 6)
	pw := jp08Pw(X[0][3])
	if jp08Step(X[2][3], 3) != 0 {
		pw = 0.5
	}
	r2i := jp08Step(X[1][0], 7)
	low := r2i == 0
	st1 := jp08RangeSemi[jp08Step(X[0][0], 6)]
	ratio := 1.0 // VCO-2 against VCO-1
	if !low {
		ratio = math.Pow(2, (jp08RangeSemi[r2i-1]+jp08Tune(X[1][2])-st1)/12)
	}
	xm := jp08Xm(X[0][2])
	const cyc = 3.0
	// VCO-1 with CROSS MOD: its phase moved on by VCO-2 (integrated across the picture)
	v1 := func() func(p float64) float64 {
		n := int(W)
		tab := make([]float64, n+1)
		ph := 0.0
		for i := 0; i <= n; i++ {
			p := float64(i) / W * cyc
			tab[i] = jp08WaveAt(w1, ph, pw)
			m := 0.0
			if !low {
				m = jp08WaveAt(w2, p*ratio, pw)
			} else {
				m = math.Sin(2 * math.Pi * p / cyc * 0.5)
			}
			ph += cyc / W * (1 + xm*m)
		}
		return func(p float64) float64 { return tab[max(0, min(n, int(p*W)))] }
	}()
	sync := X[1][3] >= 0.5 && !low
	v2 := func(p float64) float64 {
		q := p * cyc
		if sync {
			q -= math.Floor(q)
		}
		return jp08WaveAt(w2, q*ratio, pw)
	}
	switch sel {
	case 0: // VCO-1: plain (faint) and as CROSS MOD bends it
		if xm > 0.0005 {
			wave(func(p float64) float64 { return jp08WaveAt(w1, p*cyc, pw) }, 0.62, 1, col, 0.25)
		}
		wave(v1, 0.72, 2, col, 1)
		s := jp08Range1[jp08Step(X[0][0], 6)] + "  ·  " + jp08Waves[w1]
		if w1 == 3 {
			s += fmt.Sprintf(" %d%%", int(pw*100+0.5))
		}
		if xm > 0.0005 {
			s += "  ·  CROSS MOD " + pct(X[0][2])
		}
		info(s)
	case 1: // VCO-2; with SYNC it starts again with each VCO-1 cycle (VCO-1 faint)
		if low {
			wave(func(p float64) float64 { return jp08WaveAt(w2, p*0.8, pw) }, 0.72, 2, col, 1)
			info(fmt.Sprintf("LOW  ·  %s  ·  %s  ·  CROSS MOD ONLY", jp08Waves[w2], jp08Hz(jp08LowHz(X[1][2]))))
			return
		}
		if sync {
			wave(func(p float64) float64 { return jp08WaveAt(w1, p*cyc, pw) }, 0.5, 1, col, 0.25)
		}
		wave(v2, 0.72, 2, col, 1)
		s := jp08Range2[r2i] + " " + jp08StStr(jp08Tune(X[1][2])) + "  ·  " + jp08Waves[w2]
		if sync {
			s = "SYNC  ·  " + s
		}
		info(s)
	case 2: // VCO MOD: the pitch over 2 s: ENV-1 (its polarity) and the LFO; PWM as a band
		E := X[4]
		atk, dec := 0.001*math.Pow(5000, E[0]), 0.002*math.Pow(5000, E[1])
		inv := v[2] < 0.5
		T := 2.0
		hz := jp08LfoHz(X[5][0])
		lw := jp08Step(X[5][3], 6)
		dly := 3 * X[5][1] * X[5][1]
		ea, la := X[2][1]*X[2][1]*36, X[2][0]*X[2][0]*12
		full := math.Max(1, ea+la)
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			t := x / W * T
			e := E[2] + (1-E[2])*math.Exp(-6.9*(t-atk)/dec)
			if t < atk {
				e = t / atk
			}
			if inv {
				e = 1 - e
			}
			d := 1.0
			if dly > 0.005 {
				d = math.Min(1, t/dly)
			}
			st := ea*e + la*d*jp08LfoAt(lw, t*hz)
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*0.72*st/full)
		}
		c.Line(gx0+4, mid, gx1-4, mid, 1, uFaint, 0.5)
		c.Polyline(xs, ys, 2, col, 1)
		info(fmt.Sprintf("%s  ·  ENV %.1f ST  ·  LFO %.1f ST  ·  PWM %s", jp08FreqMod[jp08Step(X[2][2], 3)], ea, la, jp08PwmSrc[jp08Step(X[2][3], 3)]))
	case 3: // MIX + VCF: the response, the HPF in it; two octaves up the keys (KEY FOLLOW, faint)
		four := v[3] >= 0.5
		fc := jp08CutHz(v[0])
		hp := 0.0
		if X[3][1] > 0.004 {
			hp = jp08HpHz(X[3][1])
		}
		if kf := (X[3][2] - 0.5) * 2; math.Abs(kf) > 0.01 {
			xs, ys := jp08Curve(fc*math.Pow(2, 2*kf), v[1], four, hp, top, bot)
			c.Polyline(xs, ys, 1, col, 0.3)
		}
		xs, ys := jp08Curve(fc, v[1], four, hp, top, bot)
		c.Polyline(xs, ys, 2, col, 1)
		info("MIX " + jp08Mix.show(X[3][0]) + "  ·  HPF " + jp08Hpf.show(X[3][1]) + "  ·  KEY " + jp08Key.show(X[3][2]) + "  ·  " + jp08EnvSel[jp08Step(X[3][3], 2)])
	case 4: // ENV-1
		E := X[4]
		T := drawADSR(c, col, 0.001*math.Pow(5000, E[0]), 0.002*math.Pow(5000, E[1]), E[2], 0.002*math.Pow(5000, E[3]), top, bot)
		s := fmt.Sprintf("%.2f S  ·  VCF %s", T, jp08EnvMod.show(v[2]))
		if v[2] < 0.5 {
			s += "  ·  INVERTED"
		}
		info(s)
	default: // LFO: 2 s of it, DELAY TIME fading it in
		hz := jp08LfoHz(X[5][0])
		lw := jp08Step(X[5][3], 6)
		dly := 3 * X[5][1] * X[5][1]
		T := 2.0
		wave(func(p float64) float64 {
			d := 1.0
			if dly > 0.005 {
				d = math.Min(1, p*T/dly)
			}
			return d * jp08LfoAt(lw, p*T*hz)
		}, 0.72, 2, col, 1)
		if dly > 0.005 && dly < T {
			x := gx0 + 4 + W*dly/T
			c.Line(x, top+2, x, bot-2, 1, uFaint, 0.8)
		}
		info(jp08LfoWaves[lw] + "  ·  " + jp08Rate.show(X[5][0]) + "  ·  DELAY " + jp08Delay.show(X[5][1]) + "  ·  VCF " + pct(X[5][2]))
	}
}

func init() {
	instOscDraw[24] = drawJP08Osc
}
