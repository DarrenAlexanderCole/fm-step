package main

// STRX (kind 23): after the Erica Synths SYNTRX II (Instruments/998723.pdf), its re-imagination of the EMS
// Synthi AKS: three oscillators, noise, the ring modulator, the HPF + LPF in series, the looping trapezoid
// envelope and its VCA, the S&H, and eight of the patch matrix's routes as pins on two pages. The engine:
// dsp/inst_strx.h (its header lists what's modelled and what's left out).

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var strxOctNames = []string{"-3", "-2", "-1", "0", "+1", "+2", "+3"}

func strxClamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func strxHz(hz float64) string {
	switch {
	case hz < 1:
		return fmt.Sprintf("%.2f HZ", hz)
	case hz < 10:
		return fmt.Sprintf("%.1f HZ", hz)
	case hz < 1000:
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

func strxTime(s float64) string {
	if s >= 1 {
		return fmt.Sprintf("%.2f S", s)
	}
	return fmt.Sprintf("%d MS", int(s*1000+0.5))
}

// the engine's curves (dsp/inst_strx.h)
func strxLPF(v float64) float64  { return 20 * math.Pow(1000, strxClamp(v)) }
func strxHPF(v float64) float64  { return 10 * math.Pow(1000, strxClamp(v)) }
func strxRate(v float64) float64 { return 0.05 * math.Pow(10000, strxClamp(v)) }
func strxAtk(v float64) float64  { return 0.006 * math.Pow(850.0/6, strxClamp(v)) }
func strxOn(v float64) float64   { v = strxClamp(v); return 1.5 * v * v }
func strxDec(v float64) float64  { return 0.016 * math.Pow(125, strxClamp(v)) }
func strxOff(v float64) float64  { return 0.014 * math.Pow(1.3/0.014, strxClamp(v/0.9)) }
func strxOneShot(v float64) bool { return v >= 0.9 }
func strxOct(v float64) int      { return sb37Step(v, 7) - 3 }

// strxTen: a knob as the panel numbers it, 0-10
func strxTen(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprintf("%.1f", v*10) }}
}

// strxPin: a matrix route's depth, shown as what it does (f: the reach at v), OFF at 0
func strxPin(key, label string, f func(v float64) string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string {
		if v < 0.005 {
			return "OFF"
		}
		return f(v)
	}}
}

func strxSt(sign string, st float64) func(v float64) string {
	return func(v float64) string { return fmt.Sprintf("%s%.1f ST", sign, st*v*v) }
}

// strxSineName: OSC 1's SHAPE, the sine side
func strxSineName(v float64) string {
	s := (v - 0.5) * 2
	switch {
	case math.Abs(s) < 0.04:
		return "SINE"
	case s > 0.96:
		return "SHARKFIN"
	case s < -0.96:
		return "INV FIN"
	case s > 0:
		return fmt.Sprintf("FIN %d%%", int(s*100+0.5))
	}
	return fmt.Sprintf("INV FIN %d%%", int(-s*100+0.5))
}

func strxPW1(v float64) float64 { return 0.5 - 0.45*math.Abs((v-0.5)*2) }
func strxPW2(v float64) float64 { return 0.5 - 0.45*strxClamp(v) }

func strxTune(v float64) float64 { return tuneSemis(v, 24) }

func strxColour(v float64) string {
	switch {
	case v < 0.04:
		return "LOW"
	case v > 0.96:
		return "HIGH"
	case math.Abs(v-0.5) < 0.04:
		return "WHITE"
	case v < 0.5:
		return fmt.Sprintf("LOW %d", int((0.5-v)*20+0.5))
	}
	return fmt.Sprintf("HIGH %d", int((v-0.5)*20+0.5))
}

var (
	strxLPFP = param{key: "v1", label: "LPF", max: 1, show: func(v float64) string { return strxHz(strxLPF(v)) }}
	strxHPFP = param{key: "v3", label: "HPF", max: 1, show: func(v float64) string {
		if v < 0.002 {
			return "OPEN"
		}
		return strxHz(strxHPF(v))
	}}
	strxShape1 = param{key: "o1", label: "SHAPE", max: 1, show: func(v float64) string {
		return fmt.Sprintf("%s · %d%%", strxSineName(v), int(strxPW1(v)*100+0.5))
	}}
	strxShape2 = param{key: "x10", label: "SHAPE", max: 1, show: func(v float64) string {
		if v < 0.01 {
			return "SAW · 50%"
		}
		return fmt.Sprintf("SUPER %d · %d%%", int(v*100+0.5), int(strxPW2(v)*100+0.5))
	}}
	strxTuneP = param{key: "x13", label: "TUNE", max: 1, show: func(v float64) string {
		st := strxTune(v)
		if math.Abs(st-math.Round(st)) < 0.02 {
			if math.Round(st) == 0 {
				return "0 ST"
			}
			return fmt.Sprintf("%+d ST", int(math.Round(st)))
		}
		return fmt.Sprintf("%+.2f ST", st)
	}}
	strxRateP  = param{key: "x20", label: "RATE", max: 1, show: func(v float64) string { return strxHz(strxRate(v)) }}
	strxShape3 = param{key: "x21", label: "SHAPE", max: 1, show: func(v float64) string {
		switch {
		case v < 0.04:
			return "TRIANGLE"
		case v > 0.96:
			return "RAMP"
		}
		return fmt.Sprintf("TRI>RAMP %d", int(v*100+0.5))
	}}
	strxColourP = param{key: "x23", label: "COLOUR", max: 1, show: strxColour}
	strxOffP    = param{key: "x33", label: "OFF", max: 1, show: func(v float64) string {
		if strxOneShot(v) {
			return "ONE SHOT"
		}
		return strxTime(strxOff(v))
	}}
)

var strxDef = instDef{name: "STRX", style: "SYNTRX II · SYNTHI: 3 OSC, RING, TRAPEZOID, PINS", col: 0xE0C890, // after the Erica Synths SYNTRX II (Instruments/)
	v:    [4]param{strxLPFP, strxTen("v2", "RESONANCE"), strxHPFP, cont("v4", "DRIFT")},
	vAlt: 2,
	osc: []oscLayer{
		{"OSC 1", [3]param{strxShape1, strxTen("o2", "SINE"), strxTen("o3", "PULSE")}, ptr(stepParam("o4", "OCTAVE", 7, strxOctNames)), 2},
		{"OSC 2", [3]param{strxShape2, strxTen("x11", "SAW"), strxTen("x12", "PULSE")}, ptr(strxTuneP), 2},
		{"OSC 3", [3]param{strxRateP, strxShape3, strxTen("x22", "NOISE")}, ptr(strxColourP), 2},
		{"TRAP", [3]param{
			{key: "x30", label: "ATTACK", max: 1, show: func(v float64) string { return strxTime(strxAtk(v)) }},
			{key: "x31", label: "ON", max: 1, show: func(v float64) string { return strxTime(strxOn(v)) }},
			{key: "x32", label: "DECAY", max: 1, show: func(v float64) string { return strxTime(strxDec(v)) }}}, ptr(strxOffP), 2},
		{"> PITCH", [3]param{
			strxPin("x40", "OSC 3 > PITCH", strxSt("+/-", 24)),
			strxPin("x41", "OSC 2 > OSC 1", strxSt("", 36)),
			strxPin("x42", "S&H > PITCH", strxSt("+/-", 12))}, ptr(strxPin("x43", "TRAP > PITCH", strxSt("+", 24))), 2},
		{"> TONE", [3]param{
			strxPin("x50", "TRAP > FILTER", func(v float64) string { return fmt.Sprintf("+%.1f OCT", 8*v) }),
			strxPin("x51", "OSC 3 > FILTER", func(v float64) string { return fmt.Sprintf("+/-%.1f OCT", 4*v*v) }),
			strxPin("x52", "RING > OUT", func(v float64) string { return fmt.Sprintf("%.1f", v*10) })},
			ptr(strxPin("x53", "TRAP > VCA", pct)), 2},
	},
	vHint: "SHIFT + K3  DRIFT  ·  RES PAST 7 SINGS",
	oHint: "SHIFT + K3  OCTAVE / TUNE / COLOUR / OFF / TRAP PINS",
}

// strxTrap: the trapezoid's level at time t (s) from the key, and the length of one cycle
func strxTrap(X [4]float64, t float64) (float64, float64) {
	a, on, d := strxAtk(X[0]), strxOn(X[1]), strxDec(X[2])
	one := strxOneShot(X[3])
	off := strxOff(X[3])
	cyc := a + on + d + off
	if !one {
		t = math.Mod(t, cyc)
	}
	switch {
	case t < a:
		return t / a, cyc
	case t < a+on:
		return 1, cyc
	case t < a+on+d:
		return 1 - (t-a-on)/d, cyc
	}
	return 0, cyc
}

// strxO3: OSC 3's triangle .. ramp at phase p
func strxO3(shape, p float64) float64 {
	p -= math.Floor(p)
	pk := 0.5 + 0.49*strxClamp(shape)
	if p < pk {
		return -1 + 2*p/pk
	}
	return 1 - 2*(p-pk)/(1-pk)
}

// strxSine: OSC 1's shaped sine at phase p (the engine's STRXFin, crossfaded)
func strxSine(shape, p float64) float64 {
	s := (shape - 0.5) * 2
	p -= math.Floor(p)
	sn := math.Sin(2 * math.Pi * p)
	if math.Abs(s) < 0.002 {
		return sn
	}
	u := p + 0.25
	u -= math.Floor(u)
	if s < 0 {
		u = 1 - u
	}
	var fin float64
	if u < 0.5 {
		x := 1 - 2*u
		fin = -1 + 2*(1-x*x*x)
	} else {
		x := 1 - 2*(u-0.5)
		fin = 1 - 2*(1-x*x*x)
	}
	return sn + (fin-sn)*math.Abs(s)
}

func strxPulse(pw, p float64) float64 {
	p -= math.Floor(p)
	if p < pw {
		return 1 - (2*pw - 1)
	}
	return -1 - (2*pw - 1)
}

func strxSaw(spread, p float64) float64 {
	saw := func(q float64) float64 { q -= math.Floor(q); return 2*q - 1 }
	s := strxClamp(spread)
	if s < 0.01 {
		return saw(p)
	}
	r := math.Pow(2, 0.25*s/12)
	return (saw(p) + 0.8*s*(saw(p*r+0.13)+saw(p/r+0.61))) / (1 + 1.2*s)
}

// strxRnd: a repeatable random -1..1 for step i
func strxRnd(i int) float64 {
	x := uint32(i)*2654435761 ^ 0x57A7
	x ^= x >> 15
	x *= 0x85EBCA6B
	x ^= x >> 13
	return float64(x&0xFFFF)/32767.5 - 1
}

// drawStrxOsc: each layer's picture under the tabs
func drawStrxOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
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
	lv := func(l float64) float64 { return 0.85 * math.Max(0.1, math.Min(1, l*1.3)) }
	c.Line(gx0+4, mid, gx1-4, mid, 1, uFaint, 0.4)
	switch sel {
	case 0: // OSC 1: the shaped sine (solid), the pulse (lighter)
		O := X[0]
		wave(func(p float64) float64 { return strxPulse(strxPW1(O[0]), p) }, 3, lv(O[2]), 1, col, 0.25+0.5*O[2])
		wave(func(p float64) float64 { return strxSine(O[0], p) }, 3, lv(O[1]), 2, col, 0.4+0.6*O[1])
		info(fmt.Sprintf("%s  ·  PULSE %d%%  ·  OCT %s", strxSineName(O[0]), int(strxPW1(O[0])*100+0.5), strxOctNames[strxOct(O[3])+3]))
	case 1: // OSC 2: the saw spreading (solid), the pulse narrowing (lighter), against OSC 1 (faint)
		O := X[1]
		r := math.Pow(2, (strxTune(O[3])-12*float64(strxOct(X[0][3])))/12)
		wave(func(p float64) float64 { return strxSine(X[0][0], p) }, 3, 0.5, 1, uDim, 0.3)
		wave(func(p float64) float64 { return strxPulse(strxPW2(O[0]), p*r) }, 3, lv(O[2]), 1, col, 0.25+0.5*O[2])
		wave(func(p float64) float64 { return strxSaw(O[0], p*r) }, 3, lv(O[1]), 2, col, 0.4+0.6*O[1])
		info(strxShape2.show(O[0]) + "  ·  " + strxTuneP.show(O[3]))
	case 2: // OSC 3 over two seconds, the S&H's steps at each of its cycles, the noise as dust
		O := X[2]
		hz := strxRate(O[0])
		span := 2.0
		cyc := math.Max(1.5, hz*span)
		if cyc > 24 {
			cyc = 24
		}
		nd := int(90 * O[2])
		for i := 0; i < nd; i++ {
			fx := math.Mod(float64(i)*0.6180339887, 1)
			fy := strxRnd(i*7 + 3)
			if O[3] < 0.5 {
				fy *= 0.4 + 1.2*O[3]
			}
			c.Circle(gx0+4+fx*W, mid+fy*amp*0.8, 1, uText, 0.25+0.3*O[2])
		}
		if cyc <= 24 {
			var sx, sy []float64
			for k := 0; k < int(math.Ceil(cyc)); k++ {
				x0 := gx0 + 4 + float64(k)/cyc*W
				x1 := math.Min(gx1-4, gx0+4+float64(k+1)/cyc*W)
				y := mid - amp*0.7*strxRnd(k+101)
				sx = append(sx, x0, x1)
				sy = append(sy, y, y)
			}
			c.Polyline(sx, sy, 1, gfx.Mix(col, uText, 0.5), 0.45)
		}
		wave(func(p float64) float64 { return strxO3(O[1], p) }, cyc, 0.75, 2, col, 1)
		info(fmt.Sprintf("%s  ·  %s  ·  NOISE %.1f %s", strxHz(hz), strxShape3.show(O[1]), O[2]*10, strxColour(O[3])))
	case 3: // TRAPEZOID: its shape, looping, or once and down
		T := X[3]
		_, cyc := strxTrap(T, 0)
		span := cyc * 2.2
		if strxOneShot(T[3]) {
			span = (cyc - strxOff(T[3])) * 1.4
		}
		span = math.Max(span, 0.05)
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			e, _ := strxTrap(T, x/W*span)
			xs = append(xs, gx0+4+x)
			ys = append(ys, bot-4-(bot-top-14)*e)
		}
		c.FillBetween(xs, ys, bot-4, col, 0.14)
		c.Polyline(xs, ys, 2, col, 1)
		s := fmt.Sprintf("A %s  ON %s  D %s", strxTime(strxAtk(T[0])), strxTime(strxOn(T[1])), strxTime(strxDec(T[2])))
		if strxOneShot(T[3]) {
			s += "  ·  ONE SHOT"
		} else {
			s += "  OFF " + strxTime(strxOff(T[3])) + "  ·  LOOP"
		}
		info(s)
	case 4: // > PITCH: what the four pins make of the pitch over two seconds (the trapezoid from the key)
		P := X[4]
		hz := strxRate(X[2][0])
		var xs, ys []float64
		maxst := 0.0
		f := func(t float64) float64 {
			ph := t * hz
			tr, _ := strxTrap(X[3], t)
			return strxO3(X[2][1], ph)*24*P[0]*P[0] + strxRnd(int(math.Floor(ph))+101)*12*P[2]*P[2] + tr*24*P[3]*P[3]
		}
		for x := 0.0; x <= W; x += 0.5 {
			st := f(x / W * 2)
			maxst = math.Max(maxst, math.Abs(st))
			xs = append(xs, gx0+4+x)
			ys = append(ys, st)
		}
		fmSt := 36 * P[1] * P[1]
		sc := (amp - 4) / math.Max(4, maxst+fmSt)
		for i := range ys {
			ys[i] = mid - ys[i]*sc
		}
		for _, o := range []float64{-12, 12} { // octave lines
			if math.Abs(o*sc) > amp {
				continue
			}
			c.Line(gx0+4, mid-o*sc, gx1-4, mid-o*sc, 1, uFaint, 0.3)
		}
		if P[1] > 0.005 { // the cross-mod: OSC 2's saw on OSC 1, a fuzz around the line
			fz := fmSt * sc
			c.FillBand(xs, func() []float64 {
				a := make([]float64, len(ys))
				for i := range ys {
					a[i] = ys[i] - fz
				}
				return a
			}(), func() []float64 {
				a := make([]float64, len(ys))
				for i := range ys {
					a[i] = ys[i] + fz
				}
				return a
			}(), col, 0.15)
		}
		c.Polyline(xs, ys, 2, col, 1)
		s := ""
		for i, nm := range []string{"OSC 3", "FM", "S&H", "TRAP"} {
			if P[i] > 0.005 {
				if s != "" {
					s += "  ·  "
				}
				s += fmt.Sprintf("%s %d", nm, int(P[i]*99+0.5))
			}
		}
		if s == "" {
			s = "NO PINS: THE KEY'S PITCH"
		}
		info(s)
	default: // > TONE: the LPF's cutoff the pins make (line) and the trapezoid's VCA (shaded), two seconds
		P := X[5]
		hz := strxRate(X[2][0])
		var xs, ys, va []float64
		lo, hi := math.Log2(20), math.Log2(20000)
		for x := 0.0; x <= W; x += 0.5 {
			t := x / W * 2
			tr, _ := strxTrap(X[3], t)
			oct := math.Log2(strxLPF(v[0])) + tr*8*P[0] + strxO3(X[2][1], t*hz)*4*P[1]*P[1]
			oct = math.Max(lo, math.Min(hi, oct))
			xs = append(xs, gx0+4+x)
			ys = append(ys, bot-2-(bot-top-6)*(oct-lo)/(hi-lo))
			va = append(va, bot-2-(bot-top-6)*(1-P[3]+P[3]*tr))
		}
		c.FillBetween(xs, va, bot-2, col, 0.15)
		c.Polyline(xs, ys, 2, col, 1)
		info(fmt.Sprintf("FROM %s  ·  RING %.1f  ·  VCA %d", strxHz(strxLPF(v[0])), P[2]*10, int(P[3]*99+0.5)))
	}
}

func init() {
	instOscDraw[23] = drawStrxOsc
	instLayer[23] = "PAGE"
}
