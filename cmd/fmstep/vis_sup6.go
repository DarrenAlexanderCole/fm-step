package main

// SUP6's VOICE picture (0.18.1): the SUPER fan. DDS 1's wave seven times, the centre and its six sisters
// fanning out as PW/DETUNE spreads them (drifting against each other while the track plays), bent by the
// CROSS MOD; the sub (DDS 2 at SUB) a thick low line, DDS 2 otherwise a thin one. SUPER off: one wave.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[19] = drawSUP6Sig }

var sup6Sis = [6]float64{-1, -0.62, -0.27, 0.25, 0.6, 1} // the sisters' offsets (kSis in the engine)

// drawSUP6Sig: the VOICE picture
func drawSUP6Sig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	live, t := voiceLive.Level, voiceLive.T
	if live < 0.01 {
		live, t = 0, 0
	}
	D1, D2 := X[0], X[1]
	w1, alt, super := sup6Step(D1[0], 6), sup6Step(D1[3], 8), sup6Step(D1[2], 3)
	w2, rg2 := sup6Step(D2[0], 6), sup6Step(D2[1], 6)
	sub := rg2 == 0
	pwk := math.Max(0, math.Min(1, X[3][0]))
	if pwm := X[3][1]; live > 0 && pwm > 0.005 && sup6Step(X[3][3], 6) < 4 { // LFO 1 on the spread
		pwk = math.Max(0, math.Min(1, pwk+pwm*0.5*math.Sin(2*math.Pi*0.05*math.Pow(400, X[3][2])*t)))
	}
	spread := 0.0
	if super > 0 {
		spread = []float64{0, 0.5, 1}[super] * math.Max(0.12, pwk*pwk)
	}
	pw := sup6PW(pwk)
	// DDS 2 against DDS 1 (ranges an octave a step; SUB a square an octave under)
	r2 := math.Pow(2, float64(rg2-sup6Step(D1[1], 6))+tuneSemis(D2[2], 10)/12)
	dds2 := func(p float64) float64 { return sup6Wave2(w2, p*r2, pw) }
	if sub {
		dds2 = func(p float64) float64 { return sup6Wave2(5, p*0.5, 0.5) }
	}
	dep := 4 * X[2][1] * X[2][1] * 0.6 // the cross mod (octaves; drawn gentler)
	const n = 150
	const cyc = 3.0
	W := gx1 - gx0 - 8
	// DDS 1's phase across the picture, bent by the cross mod (divided by its mean, as the engine)
	var ph [n + 1]float64
	if dep > 0.001 {
		acc, sum := 0.0, 0.0
		for j := 0; j <= n; j++ {
			p := float64(j) / n * cyc
			ph[j] = acc
			d := math.Pow(2, dep*dds2(p))
			acc += d
			sum += d
		}
		m := sum / float64(n+1)
		for j := range ph {
			ph[j] = ph[j] / m * cyc / n
		}
	} else {
		for j := range ph {
			ph[j] = float64(j) / n * cyc
		}
	}
	wave := func(p float64) float64 { return sup6Wave1(w1, alt, p) }
	mid, amp := top+23, 14.0
	xs, ys := make([]float64, n+1), make([]float64, n+1)
	fill := func(ratio, off, fan float64) {
		for j := 0; j <= n; j++ {
			f := float64(j) / n
			xs[j] = gx0 + 4 + f*W
			y := mid - amp*wave(ph[j]*ratio+off) - fan*f
			ys[j] = math.Max(top+1, math.Min(bot-13, y))
		}
	}
	if super > 0 && w1 != 4 {
		for i := 5; i >= 0; i-- {
			k := sup6Sis[i]
			ratio := math.Pow(2, k*spread*4/12) // the spread, shown wider than it sounds
			off, fan := 0.0, 20*math.Pow(spread, 0.6)
			if live > 0 { // free-running: they beat against the centre, the fan breathes
				off = k * 0.05 * math.Sin(t*1.7+k*3)
				fan *= 1 + 0.25*live*math.Sin(t*1.2)
			}
			fill(ratio, off, -k*fan)
			nymfWisp(c, xs, ys, col, 0.75-0.3*math.Abs(k))
		}
	}
	fill(1, 0, 0)
	c.Polyline(xs, ys, 2, col, 1)
	// the sub (thick) or DDS 2 (thin), along the bottom
	m2 := math.Max(0, math.Min(1, 2*X[2][0]))
	if X[2][0] > 0.5 {
		m2 = 1
	}
	by := bot - 6
	for j := 0; j <= n; j++ {
		f := float64(j) / n
		xs[j] = gx0 + 4 + f*W
		ys[j] = by - 4*dds2(f*cyc)
	}
	if sub {
		c.Polyline(xs, ys, 3, col, 0.2+0.55*m2)
	} else {
		c.Polyline(xs, ys, 1, uDim, 0.2+0.5*m2)
	}
	// the readout
	wn := sup6Wave1Names[w1]
	if w1 == 5 {
		wn = sup6AltNames[alt]
	}
	s := wn
	if super > 0 {
		s += "  ·  SUPER " + sup6SuperNames[super] + "  ·  DETUNE " + fmt.Sprintf("%d%%", int(pwk*100+0.5))
	}
	c.Text(gx0+4, gy0+6, s, gfx.Small, uText, gfx.Left|gfx.Mid)
	r := sup6HzStr(sup6CutoffHz(v[0])) + "  ·  RES " + fmt.Sprintf("%d", int(v[1]*100+0.5))
	if X[2][1] > 0.005 {
		r = "X-MOD " + sup6Xmod.show(X[2][1]) + "  ·  " + r
	}
	if sub {
		r = "SUB  ·  " + r
	}
	c.Text(gx1-4, gy0+6, r, gfx.Small, col, gfx.Right|gfx.Mid)
}
