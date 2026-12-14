package main

// REV2's VOICE picture (0.18.1): the shape-morph strip. OSC 1's SHAPE continuum as four tiles left to right
// (SAW, SAW+TRI, TRI, PULSE) with where SHAPE sits marked, and under them its wave as it is now (SHAPE MOD,
// moved by LFO > SHAPE while the track plays), OSC 2 a fainter line behind; the 2 / 4 pole as a corner tag.

import (
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[18] = drawREV2Sig }

// drawREV2Sig: the VOICE picture
func drawREV2Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	live, t := voiceLive.Level, voiceLive.T
	if live < 0.01 {
		live, t = 0, 0
	}
	shape, smod := rev2C(X[0][1]), rev2C(X[0][2])
	if lfo := X[5][2]; live > 0 && lfo > 0.005 { // LFO > SHAPE
		smod = rev2C(smod + 0.5*lfo*math.Sin(2*math.Pi*math.Min(rev2LfoHz(X[5][3]), 6)*t))
	}
	pos := shape * 3
	// the strip
	tagW := 40.0
	sx0, sx1 := gx0+4.0, gx1-8-tagW
	tw, th := 46.0, 16.0
	sp := (sx1 - sx0 - tw) / 3
	ty := top + 1
	var xs, ys []float64
	for i := 0; i < 4; i++ {
		x := sx0 + float64(i)*sp
		near := math.Max(0, 1-math.Abs(pos-float64(i)))
		c.RoundRect(x, ty, tw, th, 3, col, 0.1*near)
		fc, fa := uint32(uFaint), 0.7
		if near > 0.05 {
			fc, fa = col, 0.3+0.7*near
		}
		c.RoundRectLine(x, ty, tw, th, 3, 1, fc, fa)
		xs, ys = xs[:0], ys[:0]
		for j := 0; j <= 28; j++ {
			f := float64(j) / 28
			xs = append(xs, x+5+f*(tw-10))
			ys = append(ys, ty+th/2-5.5*rev2One(i, 0.5, f*2))
		}
		wc, wa := uint32(uDim), 0.55
		if near > 0.05 {
			wc, wa = col, 0.45+0.55*near
		}
		c.Polyline(xs, ys, 1, wc, wa)
	}
	// where SHAPE is: a rail under the tiles and a marker on it
	ry := ty + th + 4
	c.Line(sx0+tw/2, ry, sx0+tw/2+3*sp, ry, 1, uFaint, 0.8)
	for i := 0; i < 4; i++ {
		c.Circle(sx0+tw/2+float64(i)*sp, ry, 1.5, uFaint, 1)
	}
	mx := sx0 + tw/2 + pos*sp
	c.Circle(mx, ry, 3, col, 1)
	// the 2 / 4 pole tag
	four := v[3] >= 0.5
	tag := "2 POLE"
	if four {
		tag = "4 POLE"
	}
	if four {
		c.RoundRect(gx1-4-tagW, ty+2, tagW, 12, 3, col, 0.9)
		c.Text(gx1-4-tagW/2, ty+8, tag, gfx.Small, uBG, gfx.Center|gfx.Mid)
	} else {
		c.RoundRectLine(gx1-4-tagW, ty+2, tagW, 12, 3, 1, col, 0.9)
		c.Text(gx1-4-tagW/2, ty+8, tag, gfx.Small, col, gfx.Center|gfx.Mid)
	}
	// the wave, large; OSC 2 behind it
	wt, wb := ry+6, bot
	mid, amp := (wt+wb)/2, (wb-wt)/2-1
	W := gx1 - gx0 - 8
	const n = 160
	const cyc = 2.5
	r2 := math.Pow(2, float64(rev2Semis(X[1][0])-rev2Semis(X[0][0]))/12)
	mix := rev2C(X[2][0])
	pts := func(f func(p float64) float64, a float64) ([]float64, []float64) {
		px, py := make([]float64, n+1), make([]float64, n+1)
		for j := 0; j <= n; j++ {
			q := float64(j) / n
			px[j] = gx0 + 4 + q*W
			py[j] = math.Max(wt, math.Min(wb, mid-amp*a*f(q*cyc)))
		}
		return px, py
	}
	c.Line(gx0+4, mid, gx1-4, mid, 1, uFaint, 0.4)
	ox, oy := pts(func(p float64) float64 {
		return rev2WaveAt(X[1][1], X[1][2], p*r2)
	}, 0.75)
	c.Polyline(ox, oy, 1, uDim, 0.2+0.45*mix)
	wx, wy := pts(func(p float64) float64 { return rev2WaveAt(shape, smod, p) }, 0.9)
	c.Polyline(wx, wy, 2, col, 0.55+0.45*(1-mix*0.6))
	// the readout
	c.Text(gx0+4, gy0+6, rev2ShapeName(X[0][1])+"  ·  MOD "+rev2ModStr(smod), gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, rev2HzStr(rev2CutoffHz(v[0]))+"  ·  RES "+rev2N("", "").show(v[1])+"  ·  OSC 2 "+rev2ShapeName(X[1][1]), gfx.Small, col, gfx.Right|gfx.Mid)
}
