package main

// MFRK (kind 15): after the Arturia MiniFreak (Instruments/minifreak_Manual_2_0_0_EN.pdf), one voice of it: two
// digital oscillators, each one of a set of Types with three knobs (Wave, Timbre, Shape), the analog filter
// (12 dB, LP / BP / HP), the Envelope (the AMP page) on the VCA and the filter, the Cycling Envelope to fixed
// destinations. The engine: dsp/inst_mfrk.h.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

var (
	mfrkTypes1     = []string{"BASICWAVES", "SUPERWAVE", "HARMO", "KARPLUSSTR", "WAVESHAPER", "TWO OP FM", "FORMANT", "CHORDS", "NOISE", "WAVETABLE"}
	mfrkTypes2     = append(append([]string{}, mfrkTypes1...), "FM/RM", "MULTI FILTER", "DESTROY")
	mfrkKnobs      = [13][3]string{{"MORPH", "SYM", "SUB"}, {"WAVE", "DETUNE", "VOLUME"}, {"CONTENT", "SCULPT", "CHORUS"}, {"BOW", "POSITION", "DECAY"}, {"WAVE", "AMOUNT", "ASYM"}, {"RATIO", "AMOUNT", "FEEDBACK"}, {"INTERVAL", "FORMANT", "SHAPE"}, {"INTERVAL", "INV", "WAVE"}, {"TYPE", "RATE", "BALANCE"}, {"WAVE", "TIMBRE", "SHAPE"}, {"WAVE", "FM", "RM"}, {"CUTOFF", "RES", "MODE"}, {"FOLD", "DECIMATE", "BITCRUSH"}}
	mfrkFiltNames  = []string{"LP", "BP", "HP"}
	mfrkModeNames  = []string{"ENV", "RUN", "LOOP"}
	mfrkSuperNames = []string{"SAW", "SQUARE", "TRI", "SINE"}
	mfrkChordNames = []string{"OCT", "5TH", "SUS4", "M", "M7", "M9", "M11", "69", "MAJ9", "MAJ7", "MAJ"}
	mfrkMFiltNames = []string{"LP6", "LP12", "LP24", "LP36", "BP12", "BP24", "BP36", "HP6", "HP12", "HP24", "HP36", "N12", "N24", "N36"}
	mfrkRatios     = []float64{0.25, 0.5, 0.75, 1, 1.5, 2, 2.5, 3, 3.5, 4, 5, 6, 7, 8, 10, 12, 16}
	mfrkHarmo      = [12][8]float64{{1}, {1, 0.5}, {1, 0, 0.33}, {1, 0.6, 0.3}, {1, 0, 0.5, 0, 0.3}, {1, 0.7, 0.5, 0.35},
		{0.6, 1, 0.4, 0.6, 0.2, 0, 0.3}, {1, 0, 0.6, 0, 0.5, 0, 0.4}, {1, 0.5, 0.33, 0.25, 0.2, 0.17, 0.14, 0.125},
		{0.5, 0.3, 1, 0.2, 0.6, 0.1, 0.4, 0.3}, {1, 0.8, 0.8, 0.7, 0.7, 0.6, 0.6, 0.5}, {0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1}}
	mfrkChords = [11][]int{{0, 12}, {0, 7}, {0, 5, 7}, {0, 3, 7}, {0, 3, 7, 10}, {0, 3, 7, 10, 14}, {0, 3, 10, 14, 17}, {0, 4, 7, 9, 14}, {0, 4, 7, 11, 14}, {0, 4, 7, 11}, {0, 4, 7}}
)

func mfrkStep(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}

// mfrkBip: a bipolar knob (detented at .5), finer near the middle, as the engine's
func mfrkBip(v float64) float64 { e := (v - 0.5) * 2; return e * math.Abs(e) }

func mfrkHz(hz float64) string {
	if hz < 1000 {
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

func mfrkCutoffHz(v float64) float64 { return 20 * math.Pow(1000, v) }

// mfrkHundred: a knob as the MiniFreak's display numbers it, 0-100
func mfrkHundred(v float64) string { return fmt.Sprintf("%d", int(v*100+0.5)) }

func mfrkOct(v, rng float64) string {
	o := rng * mfrkBip(v)
	if math.Abs(o) < 0.05 {
		return "0"
	}
	return fmt.Sprintf("%+.1f OCT", o)
}

func mfrkSigned(v float64) string {
	x := int(math.Round(100 * mfrkBip(v)))
	if x == 0 {
		return "0"
	}
	return fmt.Sprintf("%+d", x)
}

func mfrkTuneSt(v float64) float64 { return tuneSemis(v, 24) }

func mfrkTuneStr(v float64) string {
	st := mfrkTuneSt(v)
	if math.Abs(st-math.Round(st)) < 0.02 {
		if math.Round(st) == 0 {
			return "0 ST"
		}
		return fmt.Sprintf("%+d ST", int(math.Round(st)))
	}
	return fmt.Sprintf("%+.2f ST", st)
}

func mfrkRatio(w float64) float64 {
	st := math.Max(0, math.Min(1, w)) * 16
	r := math.Round(st)
	f := st - r
	st = r + 4*f*f*f
	i := max(0, min(15, int(math.Floor(st))))
	return mfrkRatios[i] + (mfrkRatios[i+1]-mfrkRatios[i])*math.Max(0, math.Min(1, st-float64(i)))
}

// mfrkVal: a Type's knob as the display shows it
func mfrkVal(ty, knob int, v float64) string {
	switch {
	case ty == 1 && knob == 0:
		return mfrkSuperNames[mfrkStep(v, 4)]
	case ty == 5 && knob == 0:
		return fmt.Sprintf("%.2f", mfrkRatio(v))
	case ty == 6 && knob == 1:
		return mfrkHz(120 * math.Pow(2, v*5.3))
	case ty == 6 && knob == 0:
		return fmt.Sprintf("%.2f", 1+3*v)
	case ty == 7 && knob == 0:
		return mfrkChordNames[mfrkStep(v, 11)]
	case ty == 11 && knob == 0:
		return mfrkHz(mfrkCutoffHz(v))
	case ty == 11 && knob == 2:
		return mfrkMFiltNames[mfrkStep(v, 14)]
	}
	return mfrkHundred(v)
}

var (
	mfrkTune  = param{key: "x22", label: "TUNE 2", max: 1, show: mfrkTuneStr}
	mfrkGlide = param{key: "x23", label: "GLIDE", max: 1, show: func(v float64) string {
		if v <= 0.01 {
			return "OFF"
		}
		return msParam("", "", 0.002, 2).show(v)
	}}
	mfrkHold = param{key: "x42", label: "HOLD/SUS", max: 1, show: mfrkHundred}
	mfrkW    = func(key string) param { return param{key: key, label: "WAVE", max: 1, show: mfrkHundred} }
	mfrkT    = func(key string) param { return param{key: key, label: "TIMBRE", max: 1, show: mfrkHundred} }
	mfrkS    = func(key string) param { return param{key: key, label: "SHAPE", max: 1, show: mfrkHundred} }
	mfrkH    = func(key, label string) param { return param{key: key, label: label, max: 1, show: mfrkHundred} }
)

var mfrkDef = instDef{name: "MFRK", style: "MINIFREAK · 2 DIGITAL OSC, ANALOG FILTER, CYC ENV", col: 0xF0E060, // after the Arturia MiniFreak (Instruments/)
	v: [4]param{
		{key: "v1", label: "CUTOFF", max: 1, show: func(v float64) string { return mfrkHz(mfrkCutoffHz(v)) }},
		mfrkH("v2", "RESONANCE"),
		{key: "v3", label: "ENV AMT", max: 1, show: func(v float64) string { return mfrkOct(v, 8) }},
		mfrkH("v4", "VELO"),
	},
	vAlt: 2,
	osc: []oscLayer{
		{"OSC 1", [3]param{mfrkW("o1"), mfrkT("o2"), mfrkS("o3")}, ptr(stepParam("o4", "TYPE", len(mfrkTypes1), mfrkTypes1)), 2},
		{"OSC 2", [3]param{mfrkW("x10"), mfrkT("x11"), mfrkS("x12")}, ptr(stepParam("x13", "TYPE", len(mfrkTypes2), mfrkTypes2)), 2},
		{"MIX", [3]param{mfrkH("x20", "VOL 1"), mfrkH("x21", "VOL 2"), mfrkTune}, ptr(mfrkGlide), 2},
		{"FILTER", [3]param{stepParam("x30", "TYPE", 3, mfrkFiltNames), {key: "x31", label: "KBD TRACK", max: 1, show: func(v float64) string { return fmt.Sprintf("%d%%", int(v*100+0.5)) }},
			{key: "x32", label: "CYC ENV", max: 1, show: func(v float64) string { return mfrkOct(v, 7) }}}, nil, 2},
		{"CYC ENV", [3]param{msParam("x40", "RISE", 0.001, 10), msParam("x41", "FALL", 0.001, 10), mfrkHold}, ptr(stepParam("x43", "MODE", 3, mfrkModeNames)), 2},
		{"CYC MOD", [3]param{{key: "x50", label: "PITCH", max: 1, show: func(v float64) string {
			st := 24 * mfrkBip(v)
			if math.Abs(st) < 0.05 {
				return "0 ST"
			}
			return fmt.Sprintf("%+.1f ST", st)
		}}, {key: "x51", label: "TIMBRE", max: 1, show: mfrkSigned}, {key: "x52", label: "WAVE", max: 1, show: mfrkSigned}}, ptr(mfrkH("x53", "VCA")), 2},
	},
	vHint: "SHIFT + K3  VELO  ·  RES AT THE TOP SINGS",
	oHint: "SHIFT + K3  TYPE / GLIDE / MODE / VCA",
}

// mfrkResp: the 12 dB state-variable filter's response in dB at hz (R: its damping, 1/2Q)
func mfrkResp(hz, fc, R float64, typ int) float64 {
	w := hz / fc
	re, im := 1-w*w, 2*math.Max(R, 0.02)*w
	d := math.Hypot(re, im)
	var m float64
	switch typ {
	case 0:
		m = 1 / d
	case 1:
		m = 1.4 * w / d
	default:
		m = w * w / d
	}
	return 20 * math.Log10(m+1e-9)
}

func mfrkCurve(fc, R float64, typ int, top, bot float64) (xs, ys []float64) {
	W := gx1 - gx0 - 8
	for x := 0.0; x <= W; x++ {
		db := math.Max(-42, math.Min(18, mfrkResp(20*math.Pow(1000, x/W), fc, R, typ)))
		xs = append(xs, gx0+4+x)
		ys = append(ys, top+(bot-top)*(18-db)/60)
	}
	return
}

func mfrkR(res float64) float64 { return 1 - 1.035*math.Max(0, math.Min(1, res)) }

// drawMfrkLive: the analog filter at CUTOFF (solid), and where the Envelope takes it (faint)
func drawMfrkLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	typ := mfrkStep(X[3][0], 3)
	R := mfrkR(v[1])
	fc := mfrkCutoffHz(v[0])
	if eg := 8 * mfrkBip(v[2]); math.Abs(eg) > 0.05 {
		xs, ys := mfrkCurve(fc*math.Pow(2, eg), R, typ, top, bot)
		c.Polyline(xs, ys, 1, col, 0.3)
	}
	xs, ys := mfrkCurve(fc, R, typ, top, bot)
	c.Polyline(xs, ys, 2, col, 1)
	c.Line(gx0+4, top+(bot-top)*18/60, gx1-4, top+(bot-top)*18/60, 1, uFaint, 0.5) // 0 dB
	c.Text(gx0+4, gy0+6, mfrkHz(fc)+"  ·  RES "+mfrkHundred(v[1]), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, mfrkFiltNames[typ]+" 12 DB  ·  ENV "+mfrkOct(v[2], 8), gfx.Small, col, gfx.Right|gfx.Mid)
}

// mfrkWave: a Type's wave at p (in cycles, from 0 to cyc), roughly as the engine makes it; m: Osc 1 (FM/RM, processors)
func mfrkWave(ty int, w, t, s, p, cyc float64, m func(float64) float64) float64 {
	q := p - math.Floor(p)
	tp := 2 * math.Pi
	saw := func(q float64) float64 { return 2*q - 1 }
	pulse := func(q, pw float64) float64 {
		if q < pw {
			return 1
		}
		return -1
	}
	tri := func(q float64) float64 { return shapeAt(0.25, q) }
	switch ty {
	case 0: // BASICWAVES
		var x float64
		if w < 0.5 {
			x = pulse(q, 0.5+(t-0.5)*0.9) + (saw(q)-pulse(q, 0.5+(t-0.5)*0.9))*w*2
		} else {
			mm := (w - 0.5) * 2
			q2 := q + 0.5 + (t-0.5)*0.9
			x = (saw(q) + mm*saw(q2-math.Floor(q2))) / (1 + 0.35*mm)
		}
		return x*(1-0.25*s) + s*0.85*math.Sin(math.Pi*p)
	case 1: // SUPERWAVE: the centre (the copies are drawn on their own)
		switch mfrkStep(w, 4) {
		case 0:
			return saw(q)
		case 1:
			return pulse(q, 0.5)
		case 2:
			return tri(q)
		}
		return math.Sin(tp * q)
	case 2: // HARMO
		cp := w * 11
		i := min(10, int(cp))
		f := cp - float64(i)
		y := 0.0
		for h := 0; h < 8; h++ {
			a := mfrkHarmo[i][h] + (mfrkHarmo[i+1][h]-mfrkHarmo[i][h])*f
			kq := float64(h+1) * q
			y += a * (math.Sin(tp*kq)*(1-t) + tri(kq-math.Floor(kq))*t)
		}
		return y
	case 3: // KARPLUSSTR: struck, dying away across the picture (the bow keeps it going)
		pos := 0.03 + 0.47*t
		y := 0.0
		for h := 1; h <= 12; h++ {
			kh := float64(h)
			A := math.Abs(math.Sin(math.Pi*kh*pos)) / math.Pow(kh, 0.8)
			dec := math.Exp(-p / cyc * 4 * (1 + 0.35*(kh-1)) / (0.3 + 4*s))
			y += (A*dec*(1-0.6*w) + w*w*0.7/kh) * math.Sin(tp*kh*q)
		}
		return y
	case 4: // WAVESHAPER
		r := 0.5 - 0.45*math.Min(1, 2*w)
		var y float64
		if q < r {
			y = -1 + 2*q/r
		} else {
			y = 1 - 2*(q-r)/(1-r)
		}
		k := math.Max(0, w-0.5) * 10
		y = y * (1 + k) / (1 + k*math.Abs(y))
		return math.Sin(math.Pi / 2 * (y*(1+7*t) + s*1.2))
	case 5: // TWO OP FM
		return math.Sin(tp*q + 5*t*t*math.Sin(tp*mfrkRatio(w)*p))
	case 6: // FORMANT (as at 130 Hz)
		F1 := 120 * math.Pow(2, t*5.3)
		F2 := F1 * (1 + 3*w)
		bw := 40 * math.Pow(2, s*5)
		x := 2*q - 1
		x2 := x * x
		return math.Exp(-math.Pi*bw*q/130) * (1 - x2*x2*x2*x2) * (math.Sin(tp*q*F1/130) + 0.7*math.Sin(tp*q*F2/130))
	case 7: // CHORDS
		ch := mfrkChords[mfrkStep(w, 11)]
		y := 0.0
		for _, st := range ch {
			qq := p * math.Pow(2, float64(st)/12)
			qq -= math.Floor(qq)
			if s < 0.5 {
				y += shapeAt(0.5-s, qq)
			} else {
				y += math.Sin(tp*qq) + 0.4*(s-0.5)*math.Sin(3*tp*qq)
			}
		}
		return y
	case 8: // NOISE
		n := float64(wavyHash(uint32(p*40*(1+7*t))+12345)&0xFFFF)/32768 - 1
		var tone float64
		if b := s * 3; b > 0.001 {
			switch {
			case b < 1:
				tone = math.Sin(tp*q) * b
			case b < 2:
				tone = math.Sin(tp*q) + (tri(q)-math.Sin(tp*q))*(b-1)
			default:
				tone = tri(q) + (pulse(q, 0.5)-tri(q))*(b-2)
			}
		}
		if w > 0.5 {
			mt := 0.0
			for _, r := range []float64{1, 1.4471, 1.6170, 1.9265, 2.5028, 2.6637} {
				qq := p * r * (2 + 6*t)
				mt += pulse(qq-math.Floor(qq), 0.5)
			}
			n += (mt*0.3 - n) * (w*2 - 1)
		}
		return n*0.6 + tone*0.75
	case 9: // WAVETABLE: 32 harmonics of the wave, squeezed to the middle
		sq := 1 - 0.9*t
		qq := math.Max(-0.5, math.Min(0.5, (q-0.5)/sq)) + 0.5
		idx := int(math.Max(0, math.Min(1, w)) * 255)
		y := 0.0
		for k := 1; k <= 32; k++ {
			a, b := wavyHarm(idx>>5, float64(idx&31)/31, k)
			y += a*math.Cos(tp*float64(k)*qq) + b*math.Sin(tp*float64(k)*qq)
		}
		return y
	case 10: // FM/RM
		mv := m(p)
		qq := q + 2*t*t*mv
		return shapeAt(w, qq-math.Floor(qq)) * (1 - s + s*1.5*mv)
	case 12: // DESTROY: Osc 1 folded, held, crushed
		x := m(p)
		x += (math.Sin(math.Pi/2*x*(1+10*w)) - x) * math.Min(1, w*8)
		if t > 0.005 {
			steps := math.Pow(2, 7*(1-t)) * 2
			x = m(math.Floor(p*steps) / steps)
			x += (math.Sin(math.Pi/2*x*(1+10*w)) - x) * math.Min(1, w*8)
		}
		if s > 0.005 {
			L := math.Pow(2, 12-11*s)
			x = math.Round(x*L) / L
		}
		return x
	}
	return 0
}

// mfrkPlot: a wave across the graph, scaled to fit
func mfrkPlot(c *gfx.Canvas, f func(p float64) float64, cyc, top, bot, w float64, col uint32, al float64) {
	W := gx1 - gx0 - 8
	mid, amp := (top+bot)/2, (bot-top)/2
	ys := make([]float64, 0, int(W)+1)
	xs := make([]float64, 0, int(W)+1)
	pk := 1e-6
	for x := 0.0; x <= W; x++ {
		y := f(x / W * cyc)
		pk = math.Max(pk, math.Abs(y))
		xs = append(xs, gx0+4+x)
		ys = append(ys, y)
	}
	for i := range ys {
		ys[i] = mid - amp*0.85*ys[i]/pk
	}
	c.Polyline(xs, ys, w, col, al)
}

func mfrkOscInfo(ty int, O [4]float64) string {
	k := mfrkKnobs[ty]
	return fmt.Sprintf("%s  %s %s · %s %s · %s %s", mfrkTypes2[ty], k[0], mfrkVal(ty, 0, O[0]), k[1], mfrkVal(ty, 1, O[1]), k[2], mfrkVal(ty, 2, O[2]))
}

// drawMfrkOsc: each layer's picture under the tabs
func drawMfrkOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	t1, t2 := mfrkStep(X[0][3], len(mfrkTypes1)), mfrkStep(X[1][3], len(mfrkTypes2))
	osc1 := func(p float64) float64 { return mfrkWave(t1, X[0][0], X[0][1], X[0][2], p, 3, nil) }
	r2 := math.Pow(2, mfrkTuneSt(X[2][2])/12)
	osc2 := func(p float64) float64 {
		return mfrkWave(t2, X[1][0], X[1][1], X[1][2], p*r2, 3*r2, func(q float64) float64 { return osc1(q / r2) })
	}
	switch sel {
	case 0, 1:
		ty, O, f := t1, X[0], osc1
		if sel == 1 {
			ty, O, f = t2, X[1], osc2
		}
		switch {
		case ty == 11: // MULTI FILTER: its response
			m := mfrkStep(O[2], 14)
			typ := []int{0, 0, 0, 0, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3}[m]
			n := []int{1, 1, 2, 3, 1, 2, 3, 1, 1, 2, 3, 1, 2, 3}[m]
			fc := mfrkCutoffHz(O[0])
			W := gx1 - gx0 - 8
			var xs, ys []float64
			for x := 0.0; x <= W; x++ {
				hz := 20 * math.Pow(1000, x/W)
				db := 0.0
				for j := 0; j < n; j++ {
					R := 0.7071
					if j == n-1 {
						R = 1 - 0.97*O[1]
					}
					if typ == 3 {
						w := hz / fc
						db += 20 * math.Log10(math.Abs(1-w*w)/math.Hypot(1-w*w, 2*math.Max(R, 0.02)*w)+1e-9)
					} else {
						db += mfrkResp(hz, fc, R, typ)
						if typ == 1 {
							db += 20 * math.Log10(2*math.Max(R, 0.02)/1.4)
						}
					}
				}
				db = math.Max(-42, math.Min(18, db))
				xs = append(xs, gx0+4+x)
				ys = append(ys, top+(bot-top)*(18-db)/60)
			}
			c.Polyline(xs, ys, 2, col, 1)
		case ty == 1: // SUPERWAVE: the centre and two of its copies drifting off it
			d := 0.03 + 0.97*O[1]*O[1]
			for _, k := range []float64{-0.11, 0.1075} {
				r := 1 + k*d*0.55
				mfrkPlot(c, func(p float64) float64 { return mfrkWave(1, O[0], 0, 0, p*r, 3, nil) }, 3, top, bot, 1, col, 0.15+0.4*O[2])
			}
			mfrkPlot(c, f, 3, top, bot, 2, col, 1)
		default:
			if sel == 1 && t2 >= 10 {
				mfrkPlot(c, osc1, 3, top, bot, 1, col, 0.25)
			}
			mfrkPlot(c, f, 3, top, bot, 2, col, 1)
		}
		s := mfrkOscInfo(ty, O)
		if sel == 1 && t2 >= 11 {
			s += "  ·  OSC 1 IN"
		}
		info(s)
	case 2: // MIX: the two (faint) and what goes to the filter
		vol1, vol2 := X[2][0], X[2][1]
		if t2 < 11 {
			mfrkPlot(c, osc1, 3, top, bot, 1, col, 0.25)
			mfrkPlot(c, osc2, 3, top, bot, 1, col, 0.25)
			mfrkPlot(c, func(p float64) float64 { return osc1(p)*vol1 + osc2(p)*vol2 }, 3, top, bot, 2, col, 1)
		} else {
			mfrkPlot(c, osc1, 3, top, bot, 1, col, 0.25)
			mfrkPlot(c, func(p float64) float64 { return osc1(p)*vol1*(1-vol2) + osc2(p)*vol1*vol2 }, 3, top, bot, 2, col, 1)
		}
		s := "VOL " + mfrkHundred(vol1) + " / " + mfrkHundred(vol2) + "  ·  TUNE " + mfrkTuneStr(X[2][2]) + "  ·  GLIDE " + mfrkGlide.show(X[2][3])
		if t2 >= 11 {
			s = "INTO OSC 2 " + mfrkHundred(vol1) + "  ·  DRY/WET " + mfrkHundred(vol2) + "  ·  GLIDE " + mfrkGlide.show(X[2][3])
		}
		info(s)
	case 3: // FILTER: at CUTOFF, and two octaves up the keys (KBD TRACK, faint)
		typ := mfrkStep(X[3][0], 3)
		R, fc := mfrkR(v[1]), mfrkCutoffHz(v[0])
		if X[3][1] > 0.01 {
			xs, ys := mfrkCurve(fc*math.Pow(2, 4*X[3][1]), R, typ, top, bot)
			c.Polyline(xs, ys, 1, col, 0.3)
		}
		if cy := 7 * mfrkBip(X[3][2]); math.Abs(cy) > 0.05 {
			xs, ys := mfrkCurve(fc*math.Pow(2, cy), R, typ, top, bot)
			c.Polyline(xs, ys, 1, col, 0.55)
		}
		xs, ys := mfrkCurve(fc, R, typ, top, bot)
		c.Polyline(xs, ys, 2, col, 1)
		info(mfrkFiltNames[typ] + " 12 DB  ·  KBD " + fmt.Sprintf("%d%%", int(X[3][1]*100+0.5)) + "  ·  CYC " + mfrkOct(X[3][2], 7))
	case 4: // CYC ENV
		info(mfrkCycDraw(c, col, X[4], top, bot, 2, 1))
	default: // CYC MOD: the envelope (faint), and where it goes
		mfrkCycDraw(c, col, X[4], top, bot, 1, 0.3)
		nm := []string{"PITCH", "TIMBRE", "WAVE", "VCA"}
		mid := (top + bot) / 2
		for i := 0; i < 4; i++ {
			x := gx0 + 30 + float64(i)*66
			a := mfrkBip(X[5][i])
			if i == 3 {
				a = X[5][3]
			}
			h := (bot - top - 16) / 2 * a
			if h >= 0 {
				c.Rect(x, mid-h, 18, h, col, 0.85)
			} else {
				c.Rect(x, mid, 18, -h, col, 0.85)
			}
			c.Line(x-3, mid, x+21, mid, 1, uFaint, 1)
			c.Text(x+9, bot-4, nm[i], gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
		info("PITCH " + mfrkDef.osc[5].p[0].show(X[5][0]) + "  ·  TIMBRE " + mfrkSigned(X[5][1]) + "  ·  WAVE " + mfrkSigned(X[5][2]) + "  ·  VCA " + mfrkHundred(X[5][3]))
	}
}

// mfrkCycDraw: the Cycling Envelope's shape: ENV an ADSD, RUN / LOOP its cycles (rise, hold at the top, fall)
func mfrkCycDraw(c *gfx.Canvas, col uint32, E [4]float64, top, bot, lw, al float64) string {
	tm := func(x float64) float64 { return 0.001 * math.Pow(10000, x) }
	rise, fall := tm(E[0]), tm(E[1])
	mode := mfrkStep(E[3], 3)
	ms := msParam("", "", 0.001, 10).show
	if mode == 0 {
		hold := math.Max(0.1, (rise+fall)*0.5)
		T := rise + fall + hold + fall
		eg := func(t float64) float64 {
			switch {
			case t < rise:
				return t / rise
			case t < rise+fall:
				return 1 - (1-E[2])*(t-rise)/fall
			case t < rise+fall+hold:
				return E[2]
			}
			return math.Max(0, E[2]*(1-(t-rise-fall-hold)/fall))
		}
		mfrkPlotT(c, eg, T, top, bot, lw, col, al)
		return "ENV  ·  RISE " + ms(E[0]) + "  ·  FALL " + ms(E[1]) + "  ·  SUS " + mfrkHundred(E[2])
	}
	hold := 0.0
	if E[2] > 0.005 {
		hold = tm(E[2])
	}
	per := rise + hold + fall
	eg := func(t float64) float64 {
		t = math.Mod(t, per)
		switch {
		case t < rise:
			return t / rise
		case t < rise+hold:
			return 1
		}
		return 1 - (t-rise-hold)/fall
	}
	mfrkPlotT(c, eg, per*3, top, bot, lw, col, al)
	hs := "0"
	if hold > 0 {
		hs = ms(E[2])
	}
	return mfrkModeNames[mode] + "  ·  RISE " + ms(E[0]) + "  ·  HOLD " + hs + "  ·  FALL " + ms(E[1])
}

// mfrkPlotT: an envelope (0..1) over T seconds across the graph
func mfrkPlotT(c *gfx.Canvas, eg func(float64) float64, T, top, bot, lw float64, col uint32, al float64) {
	W := gx1 - gx0 - 8
	var xs, ys []float64
	for x := 0.0; x <= W; x++ {
		xs = append(xs, gx0+4+x)
		ys = append(ys, bot-(bot-top-6)*eg(x/W*T))
	}
	c.Polyline(xs, ys, lw, col, al)
}

func init() {
	instVoiceDraw[15] = drawMfrkLive
	instOscDraw[15] = drawMfrkOsc
	instLayer[15] = "LAYER"
}
