package main

// OPSX (kind 21, engine 45; dsp/inst_opsx.h): after the Korg opsix's altered FM
// (Instruments/opsix_OM_E3.pdf), written from scratch. Six operators, all 40 preset algorithms of
// its Algorithm List (1-32 the DX7's, 33-40 its own), ALG FB, and each operator's MODE: FM (SIN,
// SAW3, LOFI), RING, FILTER (LP, BP, HP, NOISE), FILTER FM (LP, BP), WAVE FOLDER.
//
// Pages: one OSCILLATOR layer per operator, as the opsix's OPERATOR MIXER (a RATIO knob and a LEVEL
// slider each): K1 RATIO, K2 LEVEL, K3 AMOUNT (the mode's main parameter: FB, DEPTH, CUTOFF or GAIN),
// SHIFT + K3 the MODE. The second parameter of every mode (RESO, BIAS, SHAPE) is one VOICE knob,
// EDGE; the modulators' envelope is one DECAY (the opsix's HOME page has one ATK and one DECAY for
// all operators too). The effects, the user algorithm, the per-operator EGs, the main filter, the
// mod matrix, the arpeggiator and the sequencer are left out.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
	"fmstep/internal/sound"
)

var (
	// opsxMod[alg][op]: the operators (bits) op feeds (kOpsxMod in dsp/inst_opsx.h)
	opsxMod = [40][6]int{
		{0, 1, 0, 4, 8, 16}, {0, 1, 0, 4, 8, 16}, {0, 1, 2, 0, 8, 16}, {0, 1, 2, 0, 8, 16},
		{0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 4, 16}, {0, 1, 0, 4, 4, 16},
		{0, 1, 0, 4, 4, 16}, {0, 1, 2, 0, 8, 8}, {0, 1, 2, 0, 8, 8}, {0, 1, 0, 4, 4, 4},
		{0, 1, 0, 4, 4, 4}, {0, 1, 0, 4, 8, 8}, {0, 1, 0, 4, 8, 8}, {0, 1, 1, 4, 1, 16},
		{0, 1, 1, 4, 1, 16}, {0, 1, 1, 1, 8, 16}, {0, 1, 2, 0, 0, 24}, {0, 0, 3, 0, 8, 8},
		{0, 0, 3, 0, 0, 24}, {0, 1, 0, 0, 0, 28}, {0, 0, 2, 0, 0, 24}, {0, 0, 0, 0, 0, 28},
		{0, 0, 0, 0, 0, 24}, {0, 0, 2, 0, 8, 8}, {0, 0, 2, 0, 8, 8}, {0, 1, 0, 4, 8, 0},
		{0, 0, 0, 4, 0, 16}, {0, 0, 0, 4, 8, 0}, {0, 0, 0, 0, 0, 16}, {0, 0, 0, 0, 0, 0},
		{0, 1, 2, 4, 2, 2}, {0, 1, 2, 4, 8, 16}, {0, 1, 1, 0, 8, 16}, {0, 0, 3, 3, 3, 3},
		{0, 0, 3, 4, 3, 16}, {0, 0, 3, 3, 0, 16}, {0, 0, 0, 0, 15, 15}, {0, 0, 0, 0, 15, 16}}
	opsxCar = [40]int{5, 5, 9, 9, 21, 21, 5, 5, 5, 9, 9, 5, 5, 5, 5, 1,
		1, 1, 25, 11, 27, 29, 27, 31, 31, 11, 11, 37, 23, 39, 31, 63,
		1, 1, 9, 3, 3, 19, 15, 15}
	// ALG FB: from operator [0] into [1] (kOpsxFb)
	opsxFb = [40][2]int{
		{5, 5}, {1, 1}, {5, 5}, {3, 5}, {5, 5}, {4, 5}, {5, 5}, {3, 3}, {1, 1}, {2, 2}, {5, 5}, {1, 1},
		{5, 5}, {5, 5}, {1, 1}, {5, 5}, {1, 1}, {2, 2}, {5, 5}, {2, 2}, {2, 2}, {5, 5}, {5, 5}, {5, 5},
		{5, 5}, {5, 5}, {2, 2}, {4, 4}, {5, 5}, {4, 4}, {5, 5}, {5, 5},
		{5, 5}, {3, 5}, {5, 5}, {5, 5}, {5, 5}, {5, 5}, {5, 5}, {5, 5}}
	opsxModeNames = []string{"FM", "FM SAW3", "FM LOFI", "RING", "FILTER LP", "FILTER BP", "FILTER HP", "FILTER NOISE", "FLT FM LP", "FLT FM BP", "FOLD"}
	opsxAlgNames  = func() (s []string) {
		for i := 1; i <= 40; i++ {
			s = append(s, fmt.Sprint(i))
		}
		return
	}()
	// opsxLiveMode: each operator's MODE as last drawn (the AMOUNT knob's readout follows it)
	opsxLiveMode [6]int
)

// the modes (kOx* in the engine)
const (
	opsxMFM = iota
	opsxMSaw3
	opsxMLofi
	opsxMRing
	opsxMFltLP
	opsxMFltBP
	opsxMFltHP
	opsxMNoise
	opsxMFfmLP
	opsxMFfmBP
	opsxMFold
)

func opsxStep(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}
func opsxAlg(v float64) int   { return opsxStep(v, 40) }
func opsxMode(v float64) int  { return opsxStep(v, 11) }
func opsxIsFM(m int) bool     { return m <= opsxMLofi }
func opsxIsFilter(m int) bool { return m >= opsxMFltLP && m <= opsxMFfmBP }
func opsxLevel(v float64) float64 { // 0..1 as the engine hears it (99 .. 0: 0 .. -48 dB)
	if v < 0.005 {
		return 0
	}
	return math.Pow(2, -(1-v)*8)
}

// opsxAmount: the AMOUNT knob's value as the mode reads it
func opsxAmount(m int, v float64) string {
	switch {
	case opsxIsFM(m):
		return fmt.Sprintf("FB %d", int(v*100+0.5))
	case m == opsxMRing:
		return fmt.Sprintf("DEPTH %d", int(v*100+0.5))
	case opsxIsFilter(m):
		return fmt.Sprintf("%+.0f ST", (v-0.5)*100)
	}
	return fmt.Sprintf("GAIN %.1f", opsxGain(v))
}
func opsxGain(v float64) float64 { return 1 + 11*v*v }

// opsxEdge: what EDGE is for the modes the operators use
func opsxEdgeName(X [6][4]float64) string {
	var f, b, r bool
	for k := 0; k < 6; k++ {
		if X[k][1] < 0.005 {
			continue
		}
		m := opsxMode(X[k][3])
		f = f || opsxIsFilter(m)
		b = b || m == opsxMFold
		r = r || m == opsxMRing
	}
	s := ""
	add := func(on bool, t string) {
		if on {
			if s != "" {
				s += "/"
			}
			s += t
		}
	}
	add(f, "RESO")
	add(b, "BIAS")
	add(r, "SHAPE")
	if s == "" {
		return "EDGE"
	}
	return s
}

func opsxDecayStr(v float64) string {
	if v > 0.97 {
		return "HOLD"
	}
	return msParam("", "", 0.02, 6).show(v)
}

var opsxDef = instDef{
	name:  "OPSX",
	style: "OPSIX · ALTERED FM, 6 OPS, OPERATOR MODES",
	col:   0x00E0B0,
	v: [4]param{stepParam("v1", "ALGORITHM", 40, opsxAlgNames),
		{key: "v2", label: "DECAY", max: 1, show: opsxDecayStr},
		cont("v3", "EDGE"),
		cont("v4", "ALG FB")},
	vAlt: 2,
	osc: func() []oscLayer {
		var ls []oscLayer
		for i := 0; i < 6; i++ {
			i := i
			k := func(j int) string { return sound.LayerKey(i, j) }
			ls = append(ls, oscLayer{fmt.Sprintf("OP %d", i+1),
				[3]param{dxRatioP(k(0)), {key: k(1), label: "LEVEL", max: 1, show: func(v float64) string { return fmt.Sprint(dxLevel(v)) }},
					{key: k(2), label: "AMOUNT", max: 1, show: func(v float64) string { return opsxAmount(opsxLiveMode[i], v) }}},
				ptr(stepParam(k(3), "MODE", 11, opsxModeNames)), 2})
		}
		return ls
	}(),
	vHint: "SHIFT + K3  ALG FB  ·  EDGE: RESO / BIAS / SHAPE",
	oHint: "SHIFT + K3  MODE  ·  AMOUNT: FB / DEPTH / CUTOFF / GAIN",
}

func init() {
	instOscDraw[21] = drawOpsxOsc
	instLayer[21] = "OPERATOR"
}

func opsxNoteModes(X [6][4]float64) {
	for k := 0; k < 6; k++ {
		opsxLiveMode[k] = opsxMode(X[k][3])
	}
}

// drawOpsxOsc: one operator as its mode makes it. FM: its wave, bent by its inputs and its FB.
// RING: its sine (faint) and the ring product. FILTER / FLT FM: the filter's curve over the keyboard's
// octaves, its saw's harmonics under it (FLT FM: the curve swinging). FOLD: the fold's curve (left)
// and its sine folded (right).
func drawOpsxOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	opsxNoteModes(X)
	if sel < 0 || sel > 5 {
		return
	}
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2-1
	x0, W := gx0+4, gx1-gx0-8
	alg := opsxAlg(v[0])
	mod, car := opsxMod[alg], opsxCar[alg]
	L := X[sel]
	m := opsxMode(L[3])
	r := dxRatio(L[0])
	lv := opsxLevel(L[1])
	edge := math.Max(0, math.Min(1, v[2]))
	// the input: the operators that feed this one, their level, their ratio
	in, inR := 0.0, 0.0
	for j := sel + 1; j < 6; j++ {
		if mod[j]&(1<<sel) != 0 {
			lj := opsxLevel(X[j][1])
			in += lj
			inR = math.Max(inR, dxRatio(X[j][0]))
		}
	}
	if inR == 0 {
		inR = 1
	}
	role := "MODULATOR"
	if car&(1<<sel) != 0 {
		role = "CARRIER"
	}
	h := math.Max(0.08, lv)
	const N = 240
	var xs, ys []float64
	wave := func(f func(p float64) float64, cycles float64) {
		xs, ys = xs[:0], ys[:0]
		for j := 0; j <= N; j++ {
			p := float64(j) / N * cycles
			xs = append(xs, x0+float64(j)/N*W)
			ys = append(ys, mid-amp*f(p))
		}
	}
	sin := func(p float64) float64 { return math.Sin(2 * math.Pi * p) }
	c.Line(x0, mid, x0+W, mid, 1, uFaint, 0.4)
	switch {
	case opsxIsFM(m):
		fb := 0.0
		if L[2] >= 0.01 {
			fb = 0.42 * (L[2] / 0.75) * (L[2] / 0.75)
		}
		idx := in * 1.3
		y1 := 0.0
		w := func(q float64) float64 {
			switch m {
			case opsxMSaw3:
				return 0.62 * (sin(q) + 0.5*sin(2*q) + 0.3333*sin(3*q))
			case opsxMLofi:
				return math.Round(sin(q)*7.5) / 7.5
			}
			return sin(q)
		}
		cyc := 2 * math.Min(6, r)
		for j := 0; j < N/2; j++ { // settle the feedback
			y1 = w(float64(j)/N*cyc + fb*y1)
		}
		wave(func(p float64) float64 {
			y := w(p + idx*sin(p*inR/r) + fb*y1)
			y1 = y
			return y * h
		}, cyc)
		if idx > 0.01 { // the plain wave under it
			px, py := append([]float64(nil), xs...), append([]float64(nil), ys...)
			wave(func(p float64) float64 { return w(p) * h }, cyc)
			c.Polyline(xs, ys, 1, uText, 0.25)
			xs, ys = px, py
		}
		c.Polyline(xs, ys, 2, col, 1)
	case m == opsxMRing:
		d := L[2]
		cyc := 2 * math.Min(6, r)
		wave(func(p float64) float64 { return sin(p) * h }, cyc)
		c.Polyline(xs, ys, 1, uText, 0.3)
		wave(func(p float64) float64 {
			mv := math.Min(1, in) * sin(p*inR/r)
			mv += edge * (math.Abs(mv) - mv)
			return sin(p) * ((1 - d) + d*mv) * h
		}, cyc)
		c.Polyline(xs, ys, 2, col, 1)
	case opsxIsFilter(m):
		// the response over 30 Hz .. 16 kHz at C3; the cutoff follows the operator's pitch
		f0 := 130.81 * r
		fc := math.Max(20, math.Min(20000, f0*math.Pow(2, (L[2]-0.5)*100/12)))
		kd := 2 * math.Pow(2, -4.84*edge)
		resp := func(f, fc float64) float64 {
			w := f / fc
			den := math.Hypot(1-w*w, kd*w)
			var g float64
			switch m {
			case opsxMFltLP, opsxMFfmLP:
				g = 1 / den
			case opsxMFltHP:
				g = w * w / den
			default:
				g = kd * w / den
			}
			return 20 * math.Log10(g+1e-9)
		}
		fx := func(f float64) float64 { return x0 + W*math.Log(f/30)/math.Log(16000.0/30) }
		dbY := func(db float64) float64 { return math.Max(top, math.Min(bot, top+(bot-top)*(18-db)/60)) }
		if m != opsxMNoise { // its saw's harmonics, under the curve
			for k := 1; k <= 64; k++ {
				f := f0 * float64(k)
				if f > 16000 {
					break
				}
				db := 20*math.Log10(1/float64(k)) + resp(f, fc)
				c.Line(fx(f), bot, fx(f), dbY(db-6), 1.4, uText, 0.35)
			}
		}
		curve := func(fc float64, w float64, al float64) {
			xs, ys = xs[:0], ys[:0]
			for j := 0; j <= N; j++ {
				f := 30 * math.Pow(16000.0/30, float64(j)/N)
				xs = append(xs, fx(f))
				ys = append(ys, dbY(resp(f, fc)))
			}
			c.Polyline(xs, ys, w, col, al)
		}
		if m >= opsxMFfmLP { // FILTER FM: the input swings it (4 octaves a unit)
			sw := math.Min(1, in) * 4
			for _, o := range []float64{-1, -0.5, 0.5, 1} {
				curve(fc*math.Pow(2, o*sw), 1, 0.3)
			}
		}
		curve(fc, 2, 1)
		c.Line(fx(math.Max(30, math.Min(16000, fc))), top, fx(math.Max(30, math.Min(16000, fc))), bot, 1, col, 0.35)
	default: // FOLD
		g := opsxGain(L[2])
		bias := edge * 0.5
		omix := 1.0
		if in > 0 {
			omix = 0.4
		}
		half := W * 0.32
		// the fold's curve: in -1.5..1.5 across, out up and down
		xs, ys = xs[:0], ys[:0]
		for j := 0; j <= 80; j++ {
			u := -1.5 + 3*float64(j)/80
			xs = append(xs, x0+half*float64(j)/80)
			ys = append(ys, mid-amp*0.9*math.Sin(math.Pi/2*(g*u+bias)))
		}
		c.Line(x0+half/2, top, x0+half/2, bot, 1, uFaint, 0.4)
		c.Polyline(xs, ys, 1.5, col, 0.8)
		cyc := 2.0
		xs, ys = xs[:0], ys[:0]
		for j := 0; j <= N; j++ {
			p := float64(j) / N * cyc
			x := sin(p)*omix + math.Min(1.5, in)*sin(p*inR/r)
			xs = append(xs, x0+half+8+float64(j)/N*(W-half-8))
			ys = append(ys, mid-amp*h*math.Sin(math.Pi/2*(g*x+bias)))
		}
		c.Polyline(xs, ys, 2, col, 1)
	}
	info(fmt.Sprintf("OP%d %.2f  ·  %s  ·  %s  ·  %s", sel+1, r, opsxModeNames[m], opsxAmount(m, L[2]), role))
}
