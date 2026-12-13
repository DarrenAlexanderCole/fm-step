package main

// X999 (kind 11, engine 35): after the Jomox XBASE 999 (Instruments/XBASE999_E.pdf), the DSP in
// dsp/inst_x999.h. A drum machine like DRUM: the sound (INSTRUMENT K2) is the piece, x33 holds it
// (0 KICK .. 9 RIDE, in ninths), and each piece names its own knobs.

import (
	"fmt"
	"math"
	"math/rand"

	"fmstep/internal/gfx"
)

var x999PieceNames = []string{"KICK", "SNARE", "LOW TOM", "HIGH TOM", "CL HAT", "OP HAT", "CLAP", "RIM", "CRASH", "RIDE"}

// the samples each sample voice picks from (p36, p41): the XBASE's four fixed ones, synthesised
var x999SampleNames = [][]string{
	{"909", "808", "CR7", "JMX"},               // hats
	{"909", "808", "CR7 METAL", "JMX HAND"},    // CLAP
	{"909", "808", "CR7 COWBELL", "JMX"},       // RIM
	{"909", "808 CYM", "CR7 TAMB", "JMX"},      // CRASH
	{"909", "808 COWBELL", "CR7 GUIRO", "JMX"}, // RIDE
}

const x999Col = 0xFFA890

func x999Piece(x33 float64) int { return max(0, min(9, int(math.Round(x33*9)))) }

func x999Group(piece int) int {
	if piece <= 5 {
		return 0
	}
	return piece - 5
}

func x999HzText(hz float64) string {
	if hz >= 1000 {
		return fmt.Sprintf("%.1f KHZ", hz/1000)
	}
	return fmt.Sprintf("%d HZ", int(hz+0.5))
}

func x999HzP(key, label string, f func(v float64) float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return x999HzText(f(v)) }}
}

func x999SecP(key, label string, f func(v float64) float64) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		s := f(v)
		if s >= 1 {
			return fmt.Sprintf("%.1f S", s)
		}
		return fmt.Sprintf("%d MS", int(s*1000+0.5))
	}}
}

// the engine's ranges (dsp/inst_x999.h)
func x999KickHz(v float64) float64  { return 20 * math.Pow(32, v) }
func x999GateMs(v float64) float64  { return 0.5 + 4*math.Round(math.Max(0, math.Min(1, v))*15)/15 }
func x999SnareHz(v float64) float64 { return 130 * math.Pow(3, v) }
func x999TomHz(v float64, hi bool) float64 {
	if hi {
		return 95 * math.Pow(5.66, v)
	}
	return 55 * math.Pow(5.66, v)
}

func x999PieceDef(piece int) instDef {
	d := instDef{name: "X999", style: "XBASE 999 · " + x999PieceNames[piece], col: x999Col, vAlt: 2}
	switch piece {
	case 0: // the analogue bass drum (pp 25-28)
		d.v = [4]param{cont("v1", "TUNE"), x999HzP("v2", "PITCH", x999KickHz), msParam("v3", "DECAY", 0.06, 6), cont("v4", "ATTACK")}
		d.osc = []oscLayer{
			{"ATTACK", [3]param{cont("o1", "PULSE"), cont("o2", "NOISE"), {key: "o3", label: "GATE", max: 1, steps: 16, show: func(v float64) string {
				return fmt.Sprintf("%.2f MS", x999GateMs(v))
			}}}, nil, 0},
			{"TONE", [3]param{cont("x10", "HARMONICS"), stepParam("x11", "EQ", 8, []string{"OFF", "1", "2", "3", "4", "5", "6", "7"}), cont("x12", "COMPRESS")},
				ptr(stepParam("x13", "SCALE", 2, []string{"LIN", "SEM"})), 2},
		}
		d.vHint = "TUNE: THE PITCH ENVELOPE (909), PITCH: THE NOTE  ·  SHIFT + K3  ATTACK (THE CLICK)"
		d.oHint = "GATE: 0.5-4.5 MS, LONGER IS CLAPPIER  ·  HARMONICS: SINE > PARABOLIC  ·  SHIFT + K3  SCALE"
	case 1: // the snare (pp 29-30)
		d.v = [4]param{x999HzP("v1", "TUNE", x999SnareHz), cont("v2", "SNAPPY"), msParam("v3", "DECAY", 0.05, 1.5), cont("v4", "DETUNE")}
		d.osc = []oscLayer{{"NOISE", [3]param{{key: "o1", label: "NOISE TUNE", max: 1, show: func(v float64) string {
			if v < 0.005 {
				return "OFF"
			}
			return x999HzText(1200 * math.Pow(13, v))
		}}, x999SecP("o2", "TONE DECAY", func(v float64) float64 { return 0.06 + 0.6*v*v }), cont("o3", "BALANCE")}, nil, 0}}
		d.vHint = "SNAPPY: THE NOISE, DECAY: ITS LENGTH  ·  SHIFT + K3  DETUNE (THE TWO OSCILLATORS)"
		d.oHint = "NOISE TUNE AT 0: THE OSCILLATORS ALONE (RIM, COWBELL, TOM)  ·  BALANCE: LOW > HIGH OSC"
	case 2, 3: // the toms (pp 31-32)
		hi := piece == 3
		d.v = [4]param{x999HzP("v1", "TUNE", func(v float64) float64 { return x999TomHz(v, hi) }), cont("v2", "BEND"), msParam("v3", "DECAY", 0.08, 2), cont("v4", "SKIN")}
		d.osc = []oscLayer{{"SHELL", [3]param{cont("o1", "HARMONICS"), x999HzP("o2", "SKIN TONE", func(v float64) float64 { return 600 * math.Pow(16, v) }),
			x999SecP("o3", "SKIN DECAY", func(v float64) float64 { return 0.01 + 0.25*v*v })}, nil, 0}}
		d.vHint = "BEND: THE PITCH FALLS INTO THE NOTE  ·  SHIFT + K3  SKIN (THE NOISE OF THE HEAD)"
		d.oHint = "HARMONICS: SINE > PARABOLIC  ·  SKIN TONE AND DECAY: THE NOISE"
	default: // the sample voices (pp 33-42) through the XBASE's VCA envelope
		names := x999SampleNames[x999Group(piece)]
		d.v = [4]param{{key: "v1", label: "TUNE", max: 1, show: func(v float64) string { return fmt.Sprintf("%d", int(v*127+0.5)) }},
			msParam("v2", "DECAY", 0.01, 4), x999SecP("v3", "PEAK TIME", func(v float64) float64 { return 2 * v * v }), cont("v4", "ATTACK")}
		d.vHint = "TUNE 50 = AS RECORDED  ·  PEAK TIME: OPEN BEFORE THE DECAY  ·  SHIFT + K3  ATTACK (NEEDS PEAK TIME)"
		if piece <= 5 {
			d.osc = []oscLayer{
				{"SAMPLE", [3]param{stepParam("o1", "SAMPLE", 4, names), stepParam("o2", "SOURCE", 3, []string{"NOR", "FIL", "NOI"}), stepParam("o3", "REVERSE", 2, []string{"OFF", "ON"})},
					ptr(cont("o4", "8-BIT")), 2},
				{"FILTER", [3]param{x999HzP("x10", "LP CUTOFF", func(v float64) float64 { return 2000 * math.Pow(8, v) }),
					x999HzP("x11", "HP CUTOFF", func(v float64) float64 { return 1000 * math.Pow(11, v) }), cont("x12", "RESONANCE")}, nil, 0},
			}
			d.oHint = "SOURCE: NOR (NO FILTER), FIL (THE SAMPLE FILTERED), NOI (WHITE NOISE)  ·  SHIFT + K3  8-BIT"
		} else {
			d.osc = []oscLayer{{"SAMPLE", [3]param{stepParam("o1", "SAMPLE", 4, names), stepParam("o2", "REVERSE", 2, []string{"OFF", "ON"}), cont("o3", "8-BIT")}, nil, 0}}
			d.oHint = "SAMPLE: THE XBASE'S FOUR FIXED ONES (909, 808, CR-78, JOMOX), SYNTHESISED"
		}
	}
	return d
}

var x999Parts = func() (ps [10]instDef) {
	for i := range ps {
		ps[i] = x999PieceDef(i)
	}
	return
}()

var x999Def = x999Parts[0]

// the samples' own length and decay (s, at the recorded speed), as dsp/inst_x999.h: [group][sample]
var x999SmpShape = [5][4][2]float64{
	{{1.1, 0.28}, {0.9, 0.25}, {0.6, 0.15}, {1.3, 0.35}},
	{{0.45, 0.065}, {0.55, 0.1}, {1.4, 0.35}, {0.5, 0.08}},
	{{0.08, 0.006}, {0.07, 0.004}, {0.4, 0.09}, {0.12, 0.01}},
	{{1.8, 0.55}, {2.0, 0.6}, {0.4, 0.07}, {2.4, 0.8}},
	{{2.2, 0.7}, {0.5, 0.09}, {0.35, 0.1}, {2.6, 1.0}},
}

func x999Step(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

// x999Hit: one hit of the piece as the engine shapes it, roughly: (envelope, signal) at t, and its length
func x999Hit(piece int, v [4]float64, X [6][4]float64) (func(t float64) (float64, float64), float64) {
	r := rand.New(rand.NewSource(int64(piece) + 11))
	nz := func() float64 { return r.Float64()*2 - 1 }
	ph := 0.0
	last := 0.0
	step := func(t, f float64) float64 { // a phase that follows a moving pitch (t only goes forward)
		ph += f * (t - last)
		last = t
		return math.Sin(2 * math.Pi * ph)
	}
	switch piece {
	case 0:
		f0 := x999KickHz(v[1])
		if X[1][3] >= 0.5 {
			f0 = 20 * math.Pow(2, math.Round(v[1]*60)/12)
		}
		t60 := 0.06 * math.Pow(100, v[2])
		c := X[1][2]
		q := 1 / (1 + 9*c)
		G := x999GateMs(X[0][2]) / 1000
		ch := 1 - math.Exp(-G/0.0012)
		tune := math.Pow(v[0], 1.3)
		T := math.Min(3, math.Max(0.15, t60*0.7))
		return func(t float64) (float64, float64) {
			e0 := math.Exp(-6.9 * (1 + 3*c) * t / t60)
			e := e0 / (e0 + q*(1-e0))
			pe := 0.0
			if t > G {
				pe = ch * (5*math.Exp(-(t-G)/0.0025) + 2*math.Exp(-(t-G)/0.03))
			}
			s := step(t, f0*(1+tune*pe))
			if t < G+0.0005 {
				s += v[3] * (X[0][0] + X[0][1]*nz()) * 0.8
			}
			return e, s
		}, T
	case 1:
		f1 := x999SnareHz(v[0])
		tn := 0.05 * math.Pow(30, v[2])
		tt := 0.06 + 0.6*X[0][1]*X[0][1]
		T := math.Min(3, math.Max(0.15, math.Max(tn, tt)*0.8))
		return func(t float64) (float64, float64) {
			et, en := math.Exp(-6.9*t/tt), math.Exp(-6.9*t/tn)
			sn := 0.0
			if X[0][0] > 0.005 {
				sn = v[1]
			}
			e := math.Max(et, en*sn)
			s := (step(t, f1)*et + nz()*en*sn) / math.Max(e, 1e-6)
			return e, s * 0.8
		}, T
	case 2, 3:
		f0 := x999TomHz(v[0], piece == 3)
		t60 := 0.08 * math.Pow(25, v[2])
		T := math.Min(3, math.Max(0.15, t60*0.8))
		return func(t float64) (float64, float64) {
			e := math.Exp(-6.9 * t / t60)
			return e, step(t, f0*(1+v[1]*math.Exp(-t/0.05)))
		}, T
	}
	g := x999Group(piece)
	smp := x999Step(X[0][0], 4)
	ln, tau := x999SmpShape[g][smp][0], x999SmpShape[g][smp][1]
	if piece == 4 {
		ln, tau = ln*0.15, tau*0.12
	}
	speed := math.Pow(2, 3.5*(v[0]-50.0/127))
	rev := X[0][2] >= 0.5
	if piece > 5 {
		rev = X[0][1] >= 0.5
	}
	noi := piece <= 5 && x999Step(X[0][1], 3) == 2
	t60 := 0.01 * math.Pow(400, v[1])
	pk := 2 * v[2] * v[2]
	ta := 0.001 + 0.5*v[3]*v[3]
	T := pk + t60*0.8
	if !noi {
		T = math.Min(T, ln/speed)
	}
	T = math.Min(3, math.Max(0.1, T))
	return func(t float64) (float64, float64) {
		var e float64
		if t < pk || pk == 0 {
			e = 1 - math.Exp(-t/ta)
			if v[3] < 0.004 {
				e = 1
			}
		}
		if t >= pk {
			ep := 1.0
			if v[3] >= 0.004 && pk > 0 {
				ep = 1 - math.Exp(-pk/ta)
			} else if v[3] >= 0.004 {
				ep = 0
			}
			e = ep * math.Exp(-6.9*(t-pk)/t60)
		}
		if !noi {
			ts := t * speed
			if ts >= ln {
				return 0, 0
			}
			u := ts
			if rev {
				u = ln - ts
			}
			e *= math.Exp(-u / tau)
		}
		return e, nz()
	}, T
}

// drawX999Live: one hit of the piece: its envelope, filled with its wave
func drawX999Live(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	piece := x999Piece(X[3][3])
	top, bot := gy0+16, gy1-4
	mid, amp := (top+bot)/2, (bot-top)/2*0.9
	hit, T := x999Hit(piece, v, X)
	W := gx1 - gx0 - 8
	var xs, ys, ex, ey []float64
	for x := 0.0; x <= W*2; x++ { // two points a pixel: the kick's cycles stay smooth
		t := x / (W * 2) * T
		e, s := hit(t)
		s = math.Max(-1.2, math.Min(1.2, s))
		xs = append(xs, gx0+4+x/2)
		ys = append(ys, mid-amp*e*s)
		ex = append(ex, gx0+4+x/2)
		ey = append(ey, mid-amp*e)
	}
	c.Polyline(xs, ys, 1, col, 0.8)
	c.Polyline(ex, ey, 1.5, uText, 0.5)
	c.Text(gx0+4, gy0+6, x999PieceNames[piece], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, fmt.Sprintf("%.2f S", T), gfx.Small, uDim, gfx.Right|gfx.Mid)
}

// drawX999Osc: the layer's source: the kick's attack and its VCO, the snare's and toms' oscillators,
// a sample's contour, the hat filter's band
func drawX999Osc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	piece := x999Piece(X[3][3])
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	plot := func(f func(u float64) float64, w float64, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*0.85*math.Max(-1.1, math.Min(1.1, f(x/W))))
		}
		c.Polyline(xs, ys, w, col, al)
	}
	shape := func(h float64) func(p float64) float64 { // sine > parabolic (HARMONICS)
		return func(p float64) float64 {
			s := math.Sin(2 * math.Pi * p)
			q := p + 0.25
			q -= math.Floor(q)
			tri := 1 - 4*math.Abs(q-0.5)
			return s + h*(tri*math.Abs(tri)*1.25-s)
		}
	}
	r := rand.New(rand.NewSource(int64(piece) + 3))
	switch {
	case piece == 0 && sel == 0: // ATTACK: the pulse and the noise, as long as the gate (5 ms shown)
		G := x999GateMs(X[0][2]) / 5
		plot(func(u float64) float64 {
			if u > G {
				return 0
			}
			return v[3] * (X[0][0]*0.8 + X[0][1]*(r.Float64()*2-1)*0.7)
		}, 1.5, 1)
		c.Line(gx0+4+W*G, top, gx0+4+W*G, bot, 1, uFaint, 0.6)
		info(fmt.Sprintf("GATE %.2f MS", x999GateMs(X[0][2])))
	case piece == 0:
		plot(func(u float64) float64 { return shape(X[1][0])(u * 2) }, 2, 1)
		eq := x999Step(X[1][1], 8)
		sc := "LIN"
		if X[1][3] >= 0.5 {
			sc = "SEM"
		}
		info(fmt.Sprintf("EQ %d  ·  %s  ·  %s", eq, sc, x999HzText(x999KickHz(v[1]))))
	case piece == 1:
		d := v[3]
		fa, fb := 1-0.12*d, 1.65*(1+0.2*d)
		bal := X[0][2]
		plot(func(u float64) float64 {
			p := u * 3
			return 0.6 * (math.Sin(2*math.Pi*p*fa)*(1.2-bal) + math.Sin(2*math.Pi*p*fb)*(0.2+bal))
		}, 2, 1)
		if X[0][0] > 0.005 {
			for i := 0; i < int(70*v[1]); i++ {
				c.Circle(gx0+4+r.Float64()*W, mid+(r.Float64()*2-1)*amp*0.8, 1, uText, 0.25+0.5*X[0][0])
			}
		}
		info(fmt.Sprintf("%s + %s", x999HzText(x999SnareHz(v[0])*fa), x999HzText(x999SnareHz(v[0])*fb)))
	case piece <= 3:
		plot(func(u float64) float64 { return shape(X[0][0])(u * 2) }, 2, 1)
		for i := 0; i < int(60*v[3]); i++ {
			c.Circle(gx0+4+r.Float64()*W*0.4, mid+(r.Float64()*2-1)*amp*0.7, 1, uText, 0.3+0.4*X[0][1])
		}
		info(x999HzText(x999TomHz(v[0], piece == 3)))
	case piece <= 5 && sel == 1: // the HH filter: LP and HP make a band (500 Hz .. 20 kHz shown)
		lp, hp := 2000*math.Pow(8, X[1][0]), 1000*math.Pow(11, X[1][1])
		Q := 0.6 + 6*X[1][2]*X[1][2]
		resp := func(f, fc float64, high bool) float64 {
			x := f / fc
			if high {
				x = fc / f
			}
			return 1 / math.Sqrt((1-x*x)*(1-x*x)+x*x/(Q*Q))
		}
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			f := 500 * math.Pow(40, x/W)
			db := 20 * math.Log10(resp(f, lp, false)*resp(f, hp, true)+1e-6)
			xs = append(xs, gx0+4+x)
			ys = append(ys, math.Max(top, math.Min(bot, top+(bot-top)*(12-db)/48)))
		}
		al := 1.0
		if x999Step(X[0][1], 3) == 0 {
			al = 0.35 // NOR: the filter is out of the path
		}
		c.Polyline(xs, ys, 2, col, al)
		info(fmt.Sprintf("%s - %s", x999HzText(hp), x999HzText(lp)))
	default: // a sample: its contour, as it plays (reversed: from its end)
		hit, _ := x999Hit(piece, [4]float64{50.0 / 127, 1, 0, 0}, X)
		g := x999Group(piece)
		smp := x999Step(X[0][0], 4)
		ln := x999SmpShape[g][smp][0]
		if piece == 4 {
			ln *= 0.15
		}
		plot(func(u float64) float64 {
			e, s := hit(u * ln)
			return e * s
		}, 1, 0.9)
		name := x999SampleNames[g][smp]
		if piece <= 5 {
			name += "  ·  " + []string{"NOR", "FIL", "NOI"}[x999Step(X[0][1], 3)]
		}
		info(name)
	}
}

func init() {
	instPiece[11] = func(x33 float64) *instDef { return &x999Parts[x999Piece(x33)] }
	instVoiceDraw[11] = drawX999Live
	instOscDraw[11] = drawX999Osc
	instLayer[11] = "LAYER"
}
