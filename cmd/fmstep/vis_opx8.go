package main

// 0.18.1 OPX8's VOICE picture: the algorithm small on the left, and on the right the eight
// operators as spectra: each a column as tall as its LEVEL, drawn as the harmonic comb its
// spectral FORM makes (SINE one line, ALL a falling comb, ODD every other, RES a band around its
// harmonic). Carriers (heard) solid in the colour over a filled foot, modulators pale over an open
// one. The partials sit at the operator's RATIO and its multiples, ten harmonics across. While
// notes play the modulators' combs shimmer.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[14] = drawOpx8Sig }

// opx8SigAlg: the algorithm in the box x0..x1, top..bot (carriers at the bottom, or on the right
// when the stack is deep), as drawOpxLive lays it out
func opx8SigAlg(c *gfx.Canvas, col uint32, alg int, fb float64, lvl func(int) float64, sm int, x0, x1, top, bot float64) {
	mod, car := opxMod[alg], opxCar[alg]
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
	var cx [8]float64
	n := 0
	for op := 0; op < 8; op++ {
		if car&(1<<op) != 0 {
			cx[op] = float64(n)
			n++
		}
	}
	for d := 1; d <= maxd; d++ {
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
		for i := 1; i < len(row); i++ {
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
	W, H := x1-x0, bot-top
	midc := (minc + maxc) / 2
	var px, py [8]float64
	var bw, bh float64
	side := maxd >= 4
	if !side {
		rows := float64(maxd + 1)
		bh = math.Min(11, (H-(rows-1)*5)/rows)
		slot := math.Min(18, W/(maxc-minc+1))
		bw = slot - 4
		for op := 0; op < 8; op++ {
			px[op] = (x0+x1)/2 + (cx[op]-midc)*slot - bw/2
			py[op] = bot - bh - float64(depth[op])*(bh+5)
		}
	} else {
		cols := float64(maxd + 1)
		slot := math.Min(20, W/cols)
		bw = slot - 5
		sy := math.Min(14, H/(maxc-minc+1))
		bh = math.Min(10, sy-3)
		xr := (x0+x1)/2 + (cols*slot-5)/2
		for op := 0; op < 8; op++ {
			px[op] = xr - bw - float64(depth[op])*slot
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
				c.Line(px[op]+bw, py[op]+bh/2, px[t], py[t]+bh/2, 0.6+0.8*lv, uText, 0.2+0.45*lv)
			} else {
				c.Line(px[op]+bw/2, py[op]+bh, px[t]+bw/2, py[t], 0.6+0.8*lv, uText, 0.2+0.45*lv)
			}
		}
	}
	if fb > 0.02 { // OP 8 into itself
		x, y := px[7], py[7]
		al := 0.3 + 0.6*fb
		c.Line(x+bw, y+bh/2, x+bw+2.5, y+bh/2, 1, uText, al)
		c.Line(x+bw+2.5, y+bh/2, x+bw+2.5, y-2.5, 1, uText, al)
		c.Line(x+bw+2.5, y-2.5, x+bw/2, y-2.5, 1, uText, al)
		c.Line(x+bw/2, y-2.5, x+bw/2, y, 1, uText, al)
	}
	for op := 0; op < 8; op++ {
		carrier := car&(1<<op) != 0
		al, tc := 0.15+0.25*lvl(op), uint32(uText)
		if carrier {
			al, tc = 0.45+0.5*lvl(op), uBG
		}
		c.RoundRect(px[op], py[op], bw, bh, math.Min(3, bh/2), col, al)
		if sm&(1<<op) != 0 {
			c.RoundRectLine(px[op]-1.5, py[op]-1.5, bw+3, bh+3, math.Min(4, bh/2+1.5), 1, uText, 0.7)
		}
		if bh >= 8 && bw >= 6 {
			c.Text(px[op]+bw/2, py[op]+bh/2, fmt.Sprint(op+1), gfx.Small, tc, gfx.Center|gfx.Mid)
		}
	}
}

// opx8SigComb: the harmonic h's level (0..1) in an operator of spectral form form
func opx8SigComb(form int, a, R float64, h int) float64 {
	switch form {
	case 1:
		return math.Pow(a, float64(h-1))
	case 2:
		if h%2 == 1 {
			return math.Pow(a, float64(h-1)/2)
		}
		return 0
	case 3:
		return math.Pow(a, math.Abs(float64(h)-R))
	}
	if h == 1 {
		return 1
	}
	return 0
}

func drawOpx8Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	alg := opxAlg(v[0])
	car := opxCar[alg]
	lvl := func(op int) float64 { return math.Max(0, math.Min(1, X[op>>1][op&1])) }
	sm := opxSmask(X, car)
	opx8SigAlg(c, col, alg, v[1], lvl, sm, gx0+4, gx0+100, top+2, bot)
	sepX := gx0 + 110
	c.Line(sepX, top+2, sepX, bot, 1, uFaint, 0.8)
	// the spectra
	form := opxStep(X[4][0], 4)
	a, R := opxSkirt(X[4][1]), opxRes(X[4][2])
	const nh = 10
	x0, x1 := sepX+8, gx1-4
	cw := (x1 - x0) / 8
	cTop, cBot := top+2, bot-10
	L, T := voiceLive.Level, voiceLive.T
	for op := 0; op < 8; op++ {
		carrier := car&(1<<op) != 0
		fm := 0
		if sm&(1<<op) != 0 {
			fm = form
		}
		lv := lvl(op)
		bx := x0 + float64(op)*cw + 2
		iw := cw - 6
		cc, al := uint32(uText), 0.55
		if carrier {
			cc, al = col, 1
		}
		c.RoundRect(bx-1, cTop, iw+2, cBot-cTop, 2, uText, 0.08) // the slot
		r := dxRatio(X[op>>1][2+op&1])
		for h := 1; r*float64(h) <= nh+0.5 && h <= 40; h++ { // its partials, at h times its RATIO
			e := opx8SigComb(fm, a, R, h)
			if e < 0.003 || lv < 0.005 {
				continue
			}
			hh := (cBot - cTop) * lv * math.Max(0.06, 1+math.Log10(e)/2.5) // 50 dB tall
			if !carrier && L > 0.01 {
				hh *= 1 + 0.12*L*math.Sin(T*7+float64(op)*1.3+float64(h)*0.9)
			}
			hh = math.Min(cBot-cTop, hh)
			x := bx + iw*r*float64(h)/(nh+0.5)
			w := 1.0
			if h == 1 {
				w = 1.8
			}
			c.Line(x, cBot-hh, x, cBot, w, cc, al*(0.45+0.55*e))
		}
		// the foot: filled for a carrier, open for a modulator; the number under it
		if carrier {
			c.RoundRect(bx-1, cBot+1, iw+2, 3, 1, col, 0.9)
			c.Text(bx+iw/2, bot-3, fmt.Sprint(op+1), gfx.Small, col, gfx.Center|gfx.Mid)
		} else {
			c.RoundRectLine(bx-1, cBot+1, iw+2, 3, 1, 1, uFaint, 1)
			c.Text(bx+iw/2, bot-3, fmt.Sprint(op+1), gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
		if sm&(1<<op) != 0 && fm > 0 {
			c.Circle(bx+iw, cTop+1, 1.3, uText, 0.7) // its FORM is on
		}
	}
	c.Text(gx0+4, gy0+6, fmt.Sprintf("ALGORITHM %d", alg+1), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := opxFormNames[form]
	if form > 0 {
		s += " " + opxTargetNames[opxStep(X[4][3], 11)]
	}
	if v[1] > 0.02 {
		s += "  ·  FB " + fmt.Sprint(opxStep(v[1], 8))
	}
	if fv := v[3]; fv < 0.47 || fv > 0.53 {
		s += "  ·  " + opxFilterName(fv)
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}
