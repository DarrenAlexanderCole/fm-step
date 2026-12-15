package main

// WAVESHAPER: a triangle (MORPH leans it towards a saw), bent by a waveshaper (HARMONICS picks
// the curve: away from the middle in either direction, a different family), then folded
// (TIMBRE: the folder's gain). The picture is the signal's journey left to right: the triangle,
// the shaper's curve with a bead riding it, then the folded wave, a spark at every fold.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[9] = &plModel{tag: "TRIANGLE > SHAPER > FOLDER", leg: plWSLeg, draw: drawPlWS}
}

var plWSVis struct{ ph float64 }

func plWSSlope(M float64) float64 { return M*0.45 + 0.5 }

func plWSTri(ph, pw float64) float64 {
	if ph < pw {
		return -1 + 2*ph/pw
	}
	return 1 - 2*(ph-pw)/(1-pw)
}

// the shaper: left of the middle rounds the wave towards a sine and past it, right of it
// sharpens it into steps
func plWSShape(x, H float64) float64 {
	a := math.Abs(H-0.5) * 2
	if H < 0.5 {
		return (1-a)*x + a*math.Sin(x*math.Pi/2*(1+2*a))
	}
	s := x * (1 + 2.5*a)
	return (1-a)*x + a*(math.Round(s)+0.5*math.Tanh(6*(s-math.Round(s))))/(1+2.5*a)
}

func plWSGain(T float64) float64 { return 1 + 5*T*T }

func plWSFold(x float64) float64 { return math.Sin(x * math.Pi / 2) }

func plWSLeg(H, T, M float64) [3]string {
	h := "STRAIGHT"
	if a := plPct(math.Abs(H-0.5) * 2); a > 2 {
		h = fmt.Sprintf("ROUND %d", a)
		if H > 0.5 {
			h = fmt.Sprintf("STEPS %d", a)
		}
	}
	return [3]string{h, fmt.Sprintf("FOLD X%.1f", plWSGain(T)), fmt.Sprintf("SLOPE %d / %d", int(plWSSlope(M)*100+0.5), 100-int(plWSSlope(M)*100+0.5))}
}

func drawPlWS(c *gfx.Canvas, p *plV) {
	st := &plWSVis
	if p.live > 0 {
		st.ph += p.dt * 0.25
	}
	pw, gain := plWSSlope(p.M), plWSGain(p.T)
	mid := (p.top + p.bot) / 2
	// 1: the triangle
	ix0, ix1 := gx0+6, gx0+58
	plWave(c, func(ph float64) float64 { return plWSTri(ph, pw) }, ix0, ix1, mid, 15, 1, 0, 40, 1.4, gfx.Mix(p.col, uText, 0.3), 0.9)
	bead := fr(st.ph * 3)
	bx := ix0 + bead*(ix1-ix0)
	in := plWSTri(bead, pw)
	c.Circle(bx, mid-15*in, 2.2, uText, 1)
	plTag(c, p, ix0+4, p.top+3, 2)
	c.Text(ix1+7, mid, ">", gfx.Small, uDim, gfx.Center|gfx.Mid)

	// 2: the shaper's curve, in a square
	s := p.bot - p.top - 2
	sx0, sy0 := ix1+14, p.top+1
	c.RoundRectLine(sx0, sy0, s, s, 3, 1, uFaint, 1)
	c.Line(sx0, sy0+s, sx0+s, sy0, 0.6, uFaint, 1)
	var cxs, cys []float64
	for i := 0; i <= 48; i++ {
		x := -1 + 2*float64(i)/48
		cxs = append(cxs, sx0+(x+1)/2*s)
		cys = append(cys, sy0+s-(clampf(plWSShape(x, p.H), -1, 1)+1)/2*s)
	}
	c.Polyline(cxs, cys, 1.5, p.col, 0.85+0.15*p.hi(0))
	out := plWSShape(in, p.H)
	c.Circle(sx0+(in+1)/2*s, sy0+s-(clampf(out, -1, 1)+1)/2*s, 2.2, uText, 1)
	plTag(c, p, sx0+s-4, sy0+s-4, 0)
	c.Text(sx0+s+7, mid, ">", gfx.Small, uDim, gfx.Center|gfx.Mid)

	// 3: the folded wave, two cycles; a spark where it folds back
	ox0, ox1 := sx0+s+14, gx1-6
	n := 220
	xs, ys := make([]float64, n+1), make([]float64, n+1)
	prev := 0.0
	var sparks [][2]float64
	for i := 0; i <= n; i++ {
		u := float64(i) / float64(n)
		ph := fr(u*2 + st.ph*3)
		pre := plWSShape(plWSTri(ph, pw), p.H) * gain
		y := plWSFold(pre)
		xs[i] = ox0 + u*(ox1-ox0)
		ys[i] = mid - 20*y
		f := math.Floor((pre + 1) / 2)
		if i > 0 && f != prev && len(sparks) < 40 {
			sparks = append(sparks, [2]float64{xs[i], ys[i]})
		}
		prev = f
	}
	c.Line(ox0, mid-20, ox1, mid-20, 0.5, uFaint, 0.7)
	c.Line(ox0, mid+20, ox1, mid+20, 0.5, uFaint, 0.7)
	c.FillUnder(xs, ys, mid, p.col, 0.15+0.2*p.live)
	c.Polyline(xs, ys, 1.5+0.4*p.live, p.col, 1)
	for _, sp := range sparks {
		c.Glow(sp[0], sp[1], 4+3*p.live, knobCols[1], 0.35+0.4*p.hi(1))
		c.Circle(sp[0], sp[1], 1.3, uText, 0.9)
	}
	plTag(c, p, ox1-4, p.top+3, 1)
}
