package main

// 0.17.0 OPX8 (kind 14, engine 38; dsp/inst_opx8.h): after the FM-X engine of the Yamaha MODX
// (Instruments/modx6_modx7_modx8_en_om_a0.pdf), written from scratch. Eight operators, 32 of
// FM-X's 88 algorithms (our own choice of shapes: the manual doesn't draw them), spectral forms
// (SINE, ALL, ODD, RES) with SKIRT and RES, feedback on OP 8, one MOD EG for the modulators with
// SCALING, and a filter after the operators. The MODX's AWM2 sample engine is out of scope.
//
// Pages: 8 operators x (ratio, level) are 16 knobs, more than one layer per operator allows (6
// layers), so the operators go in pairs: OP 1+2 .. OP 7+8, K1 / K2 the two LEVELs (what's played
// with most: the brightness of a modulator, the balance of carriers), K3 the first one's RATIO,
// SHIFT + K3 the second's. The spectral form is one layer for the operators TARGET picks, and the
// envelopes one layer (carriers follow the AMP page). The filter is VOICE SHIFT: one knob, LP < OFF > HP.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
	"fmstep/internal/sound"
)

var (
	// opxMod[alg][op]: the operators (bits) op modulates (kOpxMod in dsp/inst_opx8.h)
	opxMod = [32][8]int{
		{0, 1, 2, 4, 8, 16, 32, 64}, {0, 1, 2, 4, 8, 16, 0, 64}, {0, 1, 2, 4, 8, 0, 32, 64}, {0, 1, 2, 4, 0, 16, 32, 64},
		{0, 1, 2, 4, 0, 16, 0, 64}, {0, 1, 2, 0, 8, 16, 0, 64}, {0, 1, 0, 4, 0, 16, 0, 64}, {0, 1, 2, 0, 8, 16, 0, 0},
		{0, 1, 0, 4, 0, 16, 0, 0}, {0, 1, 1, 1, 0, 16, 16, 16}, {0, 1, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 2, 2, 4, 4, 8},
		{0, 1, 1, 2, 0, 16, 16, 32}, {0, 1, 1, 6, 0, 16, 16, 96}, {0, 1, 1, 6, 8, 8, 48, 64}, {0, 1, 2, 1, 8, 1, 32, 64},
		{0, 1, 2, 4, 8, 16, 1, 64}, {0, 0, 3, 4, 0, 0, 48, 64}, {0, 0, 0, 0, 15, 16, 32, 64}, {0, 0, 0, 0, 0, 31, 32, 64},
		{0, 0, 0, 0, 0, 0, 0, 127}, {0, 0, 0, 7, 0, 0, 0, 112}, {0, 1, 0, 4, 0, 16, 32, 0}, {0, 1, 1, 0, 8, 8, 0, 64},
		{0, 1, 2, 0, 8, 0, 32, 0}, {0, 1, 0, 4, 0, 0, 0, 0}, {0, 1, 0, 0, 0, 0, 0, 0}, {0, 1, 2, 4, 0, 0, 0, 0},
		{0, 1, 1, 1, 1, 0, 32, 0}, {0, 0, 3, 4, 8, 16, 32, 64}, {0, 1, 0, 4, 8, 16, 0, 64}, {0, 0, 0, 0, 0, 0, 0, 0},
	}
	opxCar = [32]int{1, 65, 33, 17, 81, 73, 85, 201, 213, 17, 1, 1, 17, 17, 1, 1,
		1, 51, 15, 31, 127, 119, 149, 73, 169, 245, 253, 241, 161, 3, 69, 255}
	opxAlgNames    = dxAlgNames // 1..32
	opxFormNames   = []string{"SINE", "ALL", "ODD", "RES"}
	opxTargetNames = []string{"CARRIERS", "MODULATORS", "ALL OPS", "OP 1", "OP 2", "OP 3", "OP 4", "OP 5", "OP 6", "OP 7", "OP 8"}
)

func opxStep(v float64, n int) int {
	return max(0, min(n-1, int(math.Round(math.Max(0, math.Min(1, v))*float64(n-1)))))
}
func opxAlg(v float64) int { return opxStep(v, 32) }

// opxRes: RES, the harmonic 1-16, resting on the whole numbers (OpxRes)
func opxRes(x float64) float64 {
	s := math.Max(0, math.Min(1, x)) * 15
	r := math.Round(s)
	f := s - r
	return 1 + r + 4*f*f*f
}

// opxSmask: the operators the FORM applies to
func opxSmask(X [6][4]float64, car int) int {
	if opxStep(X[4][0], 4) == 0 {
		return 0
	}
	switch t := opxStep(X[4][3], 11); t {
	case 0:
		return car
	case 1:
		return ^car & 255
	case 2:
		return 255
	default:
		return 1 << (t - 3)
	}
}

// opxShape: an operator's waveform at phase p, its FORM applied (unmodulated; the engine's skirt cap aside)
func opxShape(form int, a, R, p float64) float64 {
	th := 2 * math.Pi * p
	s, c := math.Sin(th), math.Cos(th)
	switch form {
	case 1:
		return s * (1 - a*a) / (1 + a*a - 2*a*c)
	case 2:
		pk := (1 + a) * (1 + a)
		if q := (1 - a) / (2 * math.Sqrt(math.Max(1e-6, a))); q < 1 {
			pk = 4 * math.Sqrt(a) * (1 - a)
		}
		return s * pk / (1 + a*a - 2*a*(1-2*s*s))
	case 3:
		return math.Sin(R*th) * (1 - a) * (1 - a) / (1 + a*a - 2*a*c)
	}
	return s
}

func opxSkirt(v float64) float64 { return 0.2 + 0.75*math.Max(0, math.Min(1, v)) }

func opxLPHz(v float64) float64 { return 50 * math.Pow(2, v/0.47*8.6) }
func opxHPHz(v float64) float64 { return 20 * math.Pow(2, (v-0.53)/0.47*9) }

func opxHzStr(hz float64) string {
	if hz < 1000 {
		return fmt.Sprintf("%d HZ", int(hz+0.5))
	}
	return fmt.Sprintf("%.1f KHZ", hz/1000)
}

func opxFilterName(v float64) string {
	switch {
	case v < 0.47:
		return "LP " + opxHzStr(opxLPHz(v))
	case v > 0.53:
		return "HP " + opxHzStr(opxHPHz(v))
	}
	return "OFF"
}

func opxLevelP(key, label string) param {
	return param{key: key, label: label, max: 1, show: func(v float64) string { return fmt.Sprint(dxLevel(v)) }}
}
func opxRatioP(key, label string) param { p := dxRatioP(key); p.label = label; return p }

var opx8Def = instDef{
	name:  "OPX8",
	style: "MODX FM-X · 8 OPERATORS, SPECTRAL FORMS",
	col:   0x5A6BFF,
	v: [4]param{stepParam("v1", "ALGORITHM", 32, opxAlgNames), stepParam("v2", "FEEDBACK", 8, []string{"0", "1", "2", "3", "4", "5", "6", "7"}),
		{key: "v3", label: "BRIGHT", max: 1, show: func(v float64) string { return fmt.Sprintf("%+.1f DB", (v-0.5)*3*6.02) }},
		{key: "v4", label: "FILTER", max: 1, show: opxFilterName}},
	vAlt: 2,
	osc: func() []oscLayer {
		var ls []oscLayer
		for i := 0; i < 4; i++ {
			k := func(j int) string { return sound.LayerKey(i, j) }
			a, b := 2*i+1, 2*i+2
			ls = append(ls, oscLayer{fmt.Sprintf("OP %d+%d", a, b),
				[3]param{opxLevelP(k(0), fmt.Sprintf("LEVEL %d", a)), opxLevelP(k(1), fmt.Sprintf("LEVEL %d", b)), opxRatioP(k(2), fmt.Sprintf("RATIO %d", a))},
				ptr(opxRatioP(k(3), fmt.Sprintf("RATIO %d", b))), 2})
		}
		return append(ls,
			oscLayer{"FORM", [3]param{stepParam("x40", "FORM", 4, opxFormNames), cont("x41", "SKIRT"),
				{key: "x42", label: "RES", max: 1, show: func(v float64) string {
					r := opxRes(v)
					if math.Abs(r-math.Round(r)) < 0.02 {
						return fmt.Sprint(int(math.Round(r)))
					}
					return fmt.Sprintf("%.2f", r)
				}}}, ptr(stepParam("x43", "TARGET", 11, opxTargetNames)), 2},
			oscLayer{"MOD EG", [3]param{msParam("x50", "ATTACK", 0.0005, 4), msParam("x51", "DECAY", 0.005, 8), cont("x52", "SUSTAIN")},
				ptr(cont("x53", "SCALING")), 2})
	}(),
	vHint: "SHIFT + K3  FILTER: LP < OFF > HP  ·  FEEDBACK IS OP 8'S  ·  FILLED BOXES ARE HEARD",
	oHint: "SHIFT + K3  2ND RATIO / TARGET / SCALING  ·  CARRIERS FOLLOW THE AMP PAGE",
}

func init() {
	instVoiceDraw[14] = drawOpxLive
	instOscDraw[14] = drawOpxOsc
	instLayer[14] = "OPERATOR"
}

// drawOpxLive: the algorithm, carriers (filled, heard) at the bottom and each modulator above
// what it modulates; a deep stack (5 or more rows) lies on its side, carriers on the right.
// The FORM's operators are ringed; the feedback loop on OP 8.
func drawOpxLive(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	alg := opxAlg(v[0])
	mod, car := opxMod[alg], opxCar[alg]
	lvl := func(op int) float64 { return X[op>>1][op&1] }
	var depth [8]int
	maxd := 0
	for op := 0; op < 8; op++ {
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) != 0 {
				depth[op] = max(depth[op], depth[t]+1)
			}
		}
		maxd = max(maxd, depth[op])
	}
	// the place across (in slots): carriers side by side, a modulator over the middle of its targets
	var cx [8]float64
	n := 0
	for op := 0; op < 8; op++ {
		if car&(1<<op) != 0 {
			cx[op] = float64(n)
			n++
		}
	}
	for d := 1; d <= maxd; d++ { // row by row: each over its targets, spread a slot apart, centred
		var row []int
		var want [8]float64
		for op := 0; op < 8; op++ {
			if depth[op] != d {
				continue
			}
			s, nt := 0.0, 0.0
			for t := 0; t < op; t++ {
				if mod[op]&(1<<t) != 0 {
					s += cx[t]
					nt++
				}
			}
			want[op] = s / nt
			row = append(row, op)
		}
		for i := 1; i < len(row); i++ { // by where they want to be (few: insertion)
			for j := i; j > 0 && want[row[j]] < want[row[j-1]]; j-- {
				row[j], row[j-1] = row[j-1], row[j]
			}
		}
		mw, mx := 0.0, 0.0
		for i, op := range row {
			cx[op] = want[op]
			if i > 0 {
				cx[op] = math.Max(want[op], cx[row[i-1]]+1)
			}
			mw += want[op]
			mx += cx[op]
		}
		sh := (mw - mx) / float64(len(row))
		for _, op := range row {
			cx[op] += sh
		}
	}
	minc, maxc := 1e9, -1e9
	for op := 0; op < 8; op++ {
		minc, maxc = math.Min(minc, cx[op]), math.Max(maxc, cx[op])
	}
	top, bot := gy0+16, gy1-4
	W, H := gx1-gx0-8, bot-top
	midc := (minc + maxc) / 2
	var px, py [8]float64
	var bw, bh float64
	side := maxd >= 4
	if !side {
		rows := float64(maxd + 1)
		bh = math.Min(16, (H-(rows-1)*6)/rows)
		slot := math.Min(30, W/(maxc-minc+1))
		bw = slot - 6
		for op := 0; op < 8; op++ {
			px[op] = (gx0+gx1)/2 + (cx[op]-midc)*slot - bw/2
			py[op] = bot - bh - float64(depth[op])*(bh+6)
		}
	} else {
		cols := float64(maxd + 1)
		slot := math.Min(36, W/cols)
		bw = slot - 12
		sy := math.Min(22, H/(maxc-minc+1))
		bh = math.Min(15, sy-4)
		x0 := (gx0+gx1)/2 + (cols*slot-12)/2 // the carriers' right edge
		for op := 0; op < 8; op++ {
			px[op] = x0 - bw - float64(depth[op])*slot
			py[op] = (top+bot)/2 + (cx[op]-midc)*sy - bh/2
		}
	}
	for op := 0; op < 8; op++ {
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) == 0 {
				continue
			}
			lv := lvl(op)
			if side {
				c.Line(px[op]+bw, py[op]+bh/2, px[t], py[t]+bh/2, 0.6+1.4*lv, uText, 0.2+0.5*lv)
			} else {
				c.Line(px[op]+bw/2, py[op]+bh, px[t]+bw/2, py[t], 0.6+1.4*lv, uText, 0.2+0.5*lv)
			}
		}
	}
	if v[1] > 0.02 { // OP 8 into itself: a loop over its box
		x, y := px[7], py[7]
		al := 0.3 + 0.6*v[1]
		c.Line(x+bw, y+bh/2, x+bw+3, y+bh/2, 1, uText, al)
		c.Line(x+bw+3, y+bh/2, x+bw+3, y-3, 1, uText, al)
		c.Line(x+bw+3, y-3, x+bw/2, y-3, 1, uText, al)
		c.Line(x+bw/2, y-3, x+bw/2, y, 1, uText, al)
	}
	sm := opxSmask(X, car)
	for op := 0; op < 8; op++ {
		carrier := car&(1<<op) != 0
		al := 0.15 + 0.25*lvl(op)
		tc := uint32(uText)
		if carrier {
			al, tc = 0.45+0.5*lvl(op), uBG
		}
		c.RoundRect(px[op], py[op], bw, bh, math.Min(4, bh/2), col, al)
		if sm&(1<<op) != 0 {
			c.RoundRectLine(px[op]-1.5, py[op]-1.5, bw+3, bh+3, math.Min(5, bh/2+1.5), 1, uText, 0.8)
		}
		if bh >= 8 {
			c.Text(px[op]+bw/2, py[op]+bh/2, fmt.Sprint(op+1), gfx.Small, tc, gfx.Center|gfx.Mid)
		}
	}
	c.Text(gx0+4, gy0+6, fmt.Sprintf("ALGORITHM %d", alg+1), gfx.Small, uText, gfx.Left|gfx.Mid)
	var r []string
	if v[1] > 0.02 {
		r = append(r, "FEEDBACK "+fmt.Sprint(opxStep(v[1], 8)))
	}
	if f := opxStep(X[4][0], 4); f > 0 {
		r = append(r, opxFormNames[f])
	}
	if fv := v[3]; fv < 0.47 || fv > 0.53 {
		r = append(r, opxFilterName(fv))
	}
	s := ""
	for i, t := range r {
		if i > 0 {
			s += "  ·  "
		}
		s += t
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}

// drawOpxOsc: OP pairs: the two operators' waves at their ratios and levels (the first bright, the
// second faint), their FORM if it's theirs. FORM: the harmonics it makes. MOD EG: its shape.
func drawOpxOsc(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64, sel int, info func(string)) {
	top, bot := gy0+18, gy1-2
	mid, amp := (top+bot)/2, (bot-top)/2
	W := gx1 - gx0 - 8
	alg := opxAlg(v[0])
	car := opxCar[alg]
	form := opxStep(X[4][0], 4)
	a, R := opxSkirt(X[4][1]), opxRes(X[4][2])
	sm := opxSmask(X, car)
	wave := func(f func(p float64) float64, cycles, h, w float64, cc uint32, al float64) {
		var xs, ys []float64
		for x := 0.0; x <= W; x++ {
			xs = append(xs, gx0+4+x)
			ys = append(ys, mid-amp*h*f(x/W*cycles))
		}
		c.Polyline(xs, ys, w, cc, al)
	}
	switch {
	case sel < 4:
		role := func(op int) string {
			if car&(1<<op) != 0 {
				return "C"
			}
			return "M"
		}
		var s string
		for j := 1; j >= 0; j-- { // the second under the first
			op := 2*sel + j
			fm := 0
			if sm&(1<<op) != 0 {
				fm = form
			}
			r := dxRatio(X[sel][2+j])
			w, cc, al := 2.0, col, 1.0
			if j == 1 {
				w, cc, al = 1.2, uText, 0.5
			}
			wave(func(p float64) float64 { return opxShape(fm, a, R, p) }, 2*math.Min(10, r), 0.9*math.Max(0.05, X[sel][j]), w, cc, al)
			t := fmt.Sprintf("OP%d %.2f %s", op+1, r, role(op))
			if s == "" {
				s = t
			} else {
				s = t + "  ·  " + s
			}
		}
		info(s)
	case sel == 4: // the harmonics 1..24 the form makes (the skirt; RES's band around its harmonic)
		const nh = 24
		bwid := W / nh
		for h := 1; h <= nh; h++ {
			e := 0.0
			switch form {
			case 0:
				if h == 1 {
					e = 1
				}
			case 1:
				e = math.Pow(a, float64(h-1))
			case 2:
				if h%2 == 1 {
					e = math.Pow(a, float64(h-1)/2)
				}
			case 3:
				e = math.Pow(a, math.Abs(float64(h)-R))
			}
			if e < 0.003 {
				continue
			}
			hh := (bot - top - 4) * math.Max(0.04, 1+math.Log10(e)/2.5) // 50 dB tall
			c.RoundRect(gx0+4+float64(h-1)*bwid+1, bot-hh, bwid-2, hh, 1.5, col, 0.35+0.6*e)
		}
		s := opxFormNames[form]
		if form > 0 {
			s += "  ·  " + opxTargetNames[opxStep(X[4][3], 11)]
		}
		info(s)
	default: // the MOD EG: attack, decay to sustain, held, let go; SCALING's pull on a high operator faint
		atk, dec, sus := 0.0005*math.Pow(8000, X[5][0]), 0.005*math.Pow(1600, X[5][1]), X[5][2]
		T := math.Max(0.4, math.Min(8, (atk+dec)*1.6))
		var xs, ys, ys2 []float64
		sc := X[5][3] * X[5][3] * 5
		for x := 0.0; x <= W; x += 2 {
			t := x / W * T * 1.25
			var e float64
			switch {
			case t < atk:
				e = t / atk
			case t < T:
				e = sus + (1-sus)*math.Exp(-6.9*(t-atk)/dec)
			default:
				e = (sus + (1-sus)*math.Exp(-6.9*(T-atk)/dec)) * math.Exp(-6.9*(t-T)/(0.15*T))
			}
			xs = append(xs, gx0+4+x)
			ys = append(ys, bot-(bot-top-4)*e)
			ys2 = append(ys2, bot-(bot-top-4)*e*math.Exp(-sc*math.Sqrt(8)*t)) // an operator at ratio 8, C4
		}
		if sc > 0.001 {
			c.Polyline(xs, ys2, 1, uText, 0.35)
		}
		c.Polyline(xs, ys, 2, col, 1)
		info(fmt.Sprintf("A %s  ·  D %s  ·  S %d", msParam("", "", 0.0005, 4).show(X[5][0]), msParam("", "", 0.005, 8).show(X[5][1]), int(sus*99+0.5)))
	}
}
