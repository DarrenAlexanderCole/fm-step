package main

// DX7 BANK A / B / C: Plaits plays 96 real DX7 patches, 32 to a bank. HARMONICS picks the patch,
// TIMBRE raises or lowers every modulator's level at once (brighter or duller), MORPH stretches
// the patch's envelopes in time (shorter to the left, longer to the right). The picture reads the
// patch itself: the cartridge's 32 slots; its algorithm as a constellation, the carriers on the
// horizon and the modulators above, each star as bright as its operator's level (the modulators
// moving with TIMBRE), each labelled with its frequency ratio; and the first carrier's envelope
// at the stretch MORPH gives it, a dot riding it while the track sounds.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	for b := 0; b < 3; b++ {
		e := 2 + b
		plModels[e] = &plModel{tag: "32 REAL DX7 PATCHES", leg: func(H, T, M float64) [3]string { return plDXLeg(e, H, T, M) }, draw: drawPlDX}
	}
}

var plDXVis struct{ prev, hitT float64 }

func plDXIdx(H float64) int { return min(31, int(H*1.02*32)) }

// plDXStretch: how much MORPH stretches the envelopes (Plaits: 2^((MORPH-0.5)·8))
func plDXStretch(M float64) float64 { return math.Pow(2, (M-0.5)*8) }

func plDXLeg(e int, H, T, M float64) [3]string {
	b := (T - 0.5) * 32
	t := "MODULATORS AS SAVED"
	if math.Abs(b) >= 0.5 {
		t = fmt.Sprintf("MODULATORS %+d", int(math.Round(b)))
	}
	s := plDXStretch(M)
	m := fmt.Sprintf("ENVELOPES X%.1f", s)
	if s < 1 {
		m = fmt.Sprintf("ENVELOPES /%.1f", 1/s)
	}
	return [3]string{fmt.Sprintf("%d %s", plDXIdx(H)+1, harmonicsName(e, H)), t, m}
}

func plDXRatio(pt *plDXPatch, op int) string {
	if pt.fixed[op] {
		return "FIX"
	}
	r := float64(pt.coarse[op])
	if r == 0 {
		r = 0.5
	}
	r *= 1 + float64(pt.fine[op])/100
	if r == math.Floor(r) {
		return fmt.Sprintf("%d", int(r))
	}
	return fmt.Sprintf("%.2f", r)
}

// plDXSegs: an envelope's four stages as (seconds, level 0..1), from the patch's rates and levels
func plDXSegs(pt *plDXPatch, op int, stretch float64) (d [4]float64, l [4]float64) {
	for j := 0; j < 4; j++ {
		d[j] = 0.003 * math.Pow(2, float64(99-pt.rate[op][j])/7) * stretch
		l[j] = math.Pow(float64(pt.lvl[op][j])/99, 2.2)
	}
	return
}

func drawPlDX(c *gfx.Canvas, p *plV) {
	st := &plDXVis
	if p.live > 0.01 && (p.live > st.prev+0.05 || st.prev <= 0.01) {
		st.hitT = p.t
	}
	st.prev = p.live
	bank := p.eng - 2
	idx := plDXIdx(p.H)
	pt := &plDX[bank][idx]

	// the cartridge: 32 slots, 8 × 4
	cx0, cy0 := gx0+4, p.top+1
	c.RoundRectLine(cx0, cy0, 50, p.bot-p.top-2, 3, 1, uFaint, 1)
	c.Text(cx0+25, cy0+6, "BANK "+string("ABC"[bank]), gfx.Small, uDim, gfx.Center|gfx.Mid)
	for i := 0; i < 32; i++ {
		x, y := cx0+5+float64(i%8)*5.3, cy0+14+float64(i/8)*6
		if i == idx {
			c.Glow(x+1.5, y+1.5, 5, p.col, 0.6)
			c.Rect(x, y, 4, 4, p.col, 1)
		} else {
			c.Rect(x, y, 4, 4, uFaint, 0.9)
		}
	}
	c.Text(cx0+28, p.bot-6, fmt.Sprintf("%02d", idx+1), gfx.Small, uText, gfx.Center|gfx.Mid)
	plTag(c, p, cx0+6, p.bot-6, 0)

	// the constellation: carriers on the horizon, modulators above what they modulate
	alg := pt.alg
	mod, car := dxMod[alg], dxCar[alg]
	var depth [6]int
	md := 0
	for op := 0; op < 6; op++ {
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) != 0 {
				depth[op] = max(depth[op], depth[t]+1)
			}
		}
		md = max(md, depth[op])
	}
	ax0, ax1 := gx0+66, gx1-90
	hz := p.bot - 7
	rowH := math.Min(14, (hz-p.top-10)/math.Max(1, float64(md)))
	// each row (depth) spread out: carriers evenly, a modulator over what it modulates, then
	// pushed apart so no two crowd
	var px, py [6]float64
	ncar := 0
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 {
			ncar++
		}
	}
	k := 0
	for op := 0; op < 6; op++ {
		if car&(1<<op) != 0 {
			px[op] = ax0 + (float64(k)+0.5)*(ax1-ax0)/float64(ncar)
			k++
		}
	}
	const gapX = 26.0
	for d := 1; d <= md; d++ {
		var row []int
		for op := 0; op < 6; op++ {
			if depth[op] != d {
				continue
			}
			sx, nt := 0.0, 0.0
			for t := 0; t < op; t++ {
				if mod[op]&(1<<t) != 0 {
					sx += px[t]
					nt++
				}
			}
			px[op] = sx / math.Max(nt, 1)
			row = append(row, op)
		}
		for i := 1; i < len(row); i++ { // in order across
			for j := i; j > 0 && px[row[j]] < px[row[j-1]]; j-- {
				row[j], row[j-1] = row[j-1], row[j]
			}
		}
		mean := 0.0
		for _, op := range row {
			mean += px[op]
		}
		mean /= float64(len(row))
		for i := 1; i < len(row); i++ {
			px[row[i]] = math.Max(px[row[i]], px[row[i-1]]+gapX)
		}
		shift := 0.0
		for _, op := range row {
			shift += px[op]
		}
		shift = mean - shift/float64(len(row))
		for _, op := range row {
			px[op] = clampf(px[op]+shift, ax0, ax1)
		}
	}
	for op := 0; op < 6; op++ {
		py[op] = hz - float64(depth[op])*rowH
	}
	c.Line(ax0-4, hz+5, ax1+4, hz+5, 0.8, uFaint, 1)
	bright := (p.T - 0.5) * 32
	lvOf := func(op int) float64 {
		l := float64(pt.level[op])
		if car&(1<<op) == 0 {
			l += bright
		}
		return clampf(l/99, 0, 1)
	}
	age := p.t - st.hitT
	for op := 0; op < 6; op++ {
		for t := 0; t < op; t++ {
			if mod[op]&(1<<t) != 0 {
				l := lvOf(op)
				c.Line(px[op], py[op], px[t], py[t], 0.6+1.4*l, gfx.Mix(uFaint, p.col, l), 0.4+0.6*l)
			}
		}
	}
	if pt.fb > 0 { // the feedback loop
		o := dxFb[alg][0]
		c.Ring(px[o]-7, py[o]-1, 3.5, 1, uDim, 0.3+0.1*float64(pt.fb))
	}
	for op := 0; op < 6; op++ {
		l := lvOf(op)
		r := 1.8 + 2.6*l
		pulse := 0.0
		if p.live > 0 {
			pulse = p.live * math.Exp(-age*(1+float64(depth[op]))) // the modulators fade first
		}
		cc := p.col
		if car&(1<<op) == 0 {
			cc = gfx.Mix(p.col, uText, 0.45)
		}
		c.Glow(px[op], py[op], r+4+6*pulse, cc, 0.25+0.5*pulse)
		c.Circle(px[op], py[op], r, cc, 0.4+0.6*l)
		c.Text(px[op]+6, py[op]-1, plDXRatio(pt, op), gfx.Small, uDim, gfx.Left|gfx.Mid)
	}
	c.Text(ax0-6, p.top+2, fmt.Sprintf("ALG %d · FB %d", alg+1, pt.fb), gfx.Small, uDim, gfx.Left|gfx.Mid)
	for op := 0; op < 6; op++ { // T's tag on the highest modulator
		if depth[op] == md && md > 0 {
			plTag(c, p, px[op]-10, py[op]-5, 1)
			break
		}
	}

	// the first carrier's envelope, stretched by MORPH
	eo := 0
	for car&(1<<eo) == 0 {
		eo++
	}
	ex0, ex1, ey0, ey1 := gx1-80, gx1-4, p.top+4, p.bot-2
	c.RoundRectLine(ex0, ey0-3, ex1-ex0, ey1-ey0+3, 3, 1, uFaint, 1)
	d, l := plDXSegs(pt, eo, plDXStretch(p.M))
	hold := 0.4
	tt := []float64{0, d[0], d[0] + d[1], d[0] + d[1] + d[2], d[0] + d[1] + d[2] + hold, d[0] + d[1] + d[2] + hold + d[3]}
	lv := []float64{l[3], l[0], l[1], l[2], l[2], l[3]}
	X := func(t float64) float64 { return ex0 + 3 + math.Min(1, math.Sqrt(t/8))*(ex1-ex0-6) } // √time: 8 s across
	Y := func(v float64) float64 { return ey1 - 3 - v*(ey1-ey0-6) }
	var xs, ys []float64
	for i := range tt {
		xs = append(xs, X(tt[i]))
		ys = append(ys, Y(lv[i]))
	}
	c.FillUnder(xs, ys, ey1-3, p.col, 0.15)
	c.Polyline(xs, ys, 1.4, p.col, 1)
	if p.live > 0 && age < tt[4] {
		// where the note is now, on its way to the sustain
		at := age
		i := 0
		for i < 3 && at > tt[i+1] {
			i++
		}
		f := clampf((at-tt[i])/math.Max(tt[i+1]-tt[i], 1e-3), 0, 1)
		x, y := X(at), Y(lv[i]+(lv[i+1]-lv[i])*f)
		c.Glow(x, y, 5, uText, 0.6)
		c.Circle(x, y, 2, uText, 1)
	}
	c.Text(ex1-3, ey0+3, fmt.Sprintf("OP%d", eo+1), gfx.Small, uDim, gfx.Right|gfx.Mid)
	plTag(c, p, ex0+8, ey0+3, 2)
}
