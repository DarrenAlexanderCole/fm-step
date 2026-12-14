package main

// 0.18.1 WAVY's VOICE picture: OSC 1's wavetable as a waterfall, its waves receding in perspective
// (wave 0 in front, the last at the back), the wave it plays lit at its place in the stack. While
// notes play the wave envelope carries the lit wave through the stack.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

const wavySigN = 14 // waves in the stack

func init() { instVoiceDraw[7] = drawWavySig }

// wavySigPlace: where depth d (0 front .. 1 back) sits: left edge, baseline, width, height
func wavySigPlace(d float64) (x0, base, w, h float64) {
	top, bot := gy0+16, gy1-4
	s := 1 - 0.45*d
	return gx0 + 8 + 64*d, (bot - 13) - d*(bot-13-(top+9)), 225 * s, 12 * s
}

// wavySigCrest: a wave of the stack column by column (cheaper than a line: some tables are all
// spikes): its crest, and under it down to the floor a flat fill that hides the waves behind
func wavySigCrest(c *gfx.Canvas, wv []float64, d float64, fill, col uint32, al float64) {
	x0, base, w, h := wavySigPlace(d)
	floor := int(base + h)
	at := func(px int) float64 {
		q := (float64(px) + 0.5 - x0) / w * 128
		i := max(0, min(127, int(q)))
		f := q - float64(i)
		return base - h*(wv[i]+(wv[(i+1)&127]-wv[i])*math.Max(0, math.Min(1, f)))
	}
	px0, px1 := int(x0+0.5), int(x0+w)
	prev := at(px0)
	for px := px0; px <= px1; px++ {
		y := at(px)
		lo, hi := math.Min(y, prev), math.Max(y, prev)
		prev = y
		for py := int(hi) + 1; py <= floor; py++ {
			c.Blend(px, py, fill, 1)
		}
		if hi-lo < 1 { // a flat stretch: one pixel shared between two rows
			yi := int(lo)
			f := lo - float64(yi)
			c.Blend(px, yi, col, al*(1-f))
			c.Blend(px, yi+1, col, al*f)
			continue
		}
		for py := int(lo); py <= int(hi); py++ {
			c.Blend(px, py, col, al)
		}
	}
}

func drawWavySig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	tb := wavyTable(X[0][0])
	pos := math.Max(0, math.Min(1, X[0][1]))
	Wv := [4]float64{X[3][0], X[3][1], X[3][2], X[3][3]}
	depth := (Wv[0] - 0.5) * 2
	lit := pos
	live := voiceLive.Level > 0.01
	if live && math.Abs(depth) > 0.02 {
		t := voiceLive.T
		if max(0, min(3, int(math.Round(Wv[2]*3)))) == 0 { // a sweep runs once: loop it while it plays
			T := 0.05 * math.Pow(200, Wv[1])
			t = math.Mod(t, T*1.6)
		}
		lit = math.Max(0, math.Min(1, pos+depth*wavyEnv(Wv, 0, t)))
	}
	bg := c.Pix[int(gy1-6)*c.W+int(gx0+2)] // the card behind: each wave hides the ones behind it
	const np = 96
	xs, ys := make([]float64, np+1), make([]float64, np+1)
	wave := func(d float64, f func(p float64) float64) {
		x0, base, w, h := wavySigPlace(d)
		for i := 0; i <= np; i++ {
			p := float64(i) / np
			xs[i], ys[i] = x0+w*p, base-h*f(p)
		}
	}
	litDone := false
	drawLit := func() {
		wave(lit, func(p float64) float64 { return wavyAt(tb, lit, p) })
		_, base, _, h := wavySigPlace(lit)
		c.FillBetween(xs, ys, base+h, bg, 1)
		c.FillBetween(xs, ys, base, col, 0.22+0.13*voiceLive.Level)
		c.Polyline(xs, ys, 2, col, 1)
		litDone = true
	}
	for j := wavySigN - 1; j >= 0; j-- {
		d := float64(j) / (wavySigN - 1)
		if !litDone && lit > d+0.5/(wavySigN-1) {
			drawLit()
		}
		wavySigCrest(c, wavyWave(tb, int(math.Round(d*31))), d, gfx.Mix(bg, col, 0.05+0.05*(1-d)), col, 0.2+0.3*(1-d))
	}
	if !litDone {
		drawLit()
	}
	// the rail along the right ends: the table front to back, where the knob sets it (ring), where it plays (dot)
	fx, fb, fw, _ := wavySigPlace(0)
	bx, bb, bw, _ := wavySigPlace(1)
	rx := func(d float64) (float64, float64) {
		return fx + fw + 6 + (bx+bw-fx-fw)*d, fb + (bb-fb)*d
	}
	x0r, y0r := rx(0)
	x1r, y1r := rx(1)
	c.Line(x0r, y0r, x1r, y1r, 1, uFaint, 1)
	for i := 0; i <= 4; i++ {
		x, y := rx(float64(i) / 4)
		c.Line(x-2, y, x+2, y, 1, uFaint, 1)
	}
	if math.Abs(lit-pos) > 0.01 {
		x, y := rx(pos)
		c.Ring(x, y, 3, 1, uDim, 0.9)
	}
	x, y := rx(lit)
	c.Circle(x, y, 2.5, col, 1)
	c.Text(math.Min(gx1-4, x+6), y, fmt.Sprint(int(math.Round(lit*63))), gfx.Small, col, gfx.Left|gfx.Mid)
	c.Text(gx0+4, gy0+6, fmt.Sprintf("%s  ·  WAVE %d", wavyTableNames[tb], int(math.Round(pos*63))), gfx.Small, uText, gfx.Left|gfx.Mid)
	s := ""
	if math.Abs(depth) > 0.02 {
		s = fmt.Sprintf("ENV %s %+d", wavyModeNames[max(0, min(3, int(math.Round(Wv[2]*3))))], int(math.Round(depth*63)))
	} else {
		for o := 1; o < 3; o++ {
			if X[o][2] > 0.01 {
				s += " + " + wavyTableNames[wavyTable(X[o][0])]
			}
		}
		if s == "" {
			s = "WAVETABLE"
		} else {
			s = "OSC 1" + s
		}
	}
	c.Text(gx1-4, gy0+6, s, gfx.Small, col, gfx.Right|gfx.Mid)
}
