package main

// 2-OP FM: one sine operator modulating another. HARMONICS is the ratio (it lands on the musical
// ones), TIMBRE the index, MORPH the feedback: to the right, the modulator feeds itself (rough),
// to the left the carrier does (chaotic). The picture: a flower, the carrier's circle with the
// modulator's swing on it, so its petals are the ratio and their depth the index (feedback
// twists them); on the right the wave that comes out.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[10] = &plModel{tag: "TWO SINE OPERATORS", leg: plFMLeg, draw: drawPlFM}
}

var plFMVis struct{ rot float64 }

// Plaits' FM ratio table: the semitones HARMONICS picks (resources.cc lut_fm_frequency_quantizer)
var plFMQ = [130]float64{-12, -12, -12, -11.84, -11.84, -11.84, -11.11, -10.38, -9.65, -8.92, -8.19, -7.46, -6.73, -6, -6, -6, -5.545511612, -5.091023223, -4.636534835, -4.182046446, -4.182046446, -4.182046446, -3.659290641, -3.136534835, -2.613779029, -2.091023223, -1.568267417, -1.045511612, -0.5227558058, 0, 0, 0, 0.16, 0.16, 0.16, 0.89, 1.62, 2.35, 3.08, 3.81, 4.54, 5.27, 6, 6, 6, 6.454488388, 6.908976777, 7.363465165, 7.817953554, 7.817953554, 7.817953554, 8.285529931, 8.753106309, 9.220682687, 9.688259065, 9.688259065, 9.688259065, 10.2661943, 10.84412953, 11.42206477, 12, 12, 12, 12.16, 12.16, 12.16, 12.629775, 13.09955001, 13.56932501, 14.03910002, 14.03910002, 14.03910002, 14.90761987, 15.77613972, 16.64465957, 17.51317942, 17.51317942, 17.51317942, 18, 18, 18, 18.509775, 19.01955001, 19.01955001, 19.01955001, 19.81795355, 19.81795355, 19.81795355, 20.66386428, 21.509775, 21.509775, 21.509775, 22.13233125, 22.7548875, 23.37744375, 24, 24, 24, 24.509775, 25.01955001, 25.01955001, 25.01955001, 25.4740384, 25.92852679, 26.38301517, 26.83750356, 26.83750356, 26.83750356, 27.35032035, 27.86313714, 27.86313714, 27.86313714, 28.39735285, 28.93156857, 29.46578428, 30, 30, 30, 30.75, 31.5, 32.25, 33, 33.75, 34.5, 35.25, 36, 36, 36, 36, 36}

func plFMRatio(H float64) float64 {
	x := clampf(H, 0, 1) * 128
	i := min(int(x), 128)
	st := plFMQ[i] + (plFMQ[i+1]-plFMQ[i])*(x-float64(i))
	return math.Pow(2, st/12)
}

func plFMIndex(T float64) float64 { return 2 * T * T }

func plFMLeg(H, T, M float64) [3]string {
	fb := "NO FEEDBACK"
	switch {
	case M > 0.52:
		fb = fmt.Sprintf("MOD FEEDS ITSELF %d", plPct((M-0.5)*2))
	case M < 0.48:
		fb = fmt.Sprintf("CARRIER FEEDBACK %d", plPct((0.5-M)*2))
	}
	return [3]string{fmt.Sprintf("RATIO 1 : %.2f", plFMRatio(H)), fmt.Sprintf("INDEX %.2f", plFMIndex(p0(T))), fb}
}

func p0(x float64) float64 { return x }

// plFMOut: the carrier's phase-modulated sine over phase t (in cycles), with feedback
func plFMOut(t, r, I, fb float64) float64 {
	mfb, cfb := math.Max(fb, 0), math.Max(-fb, 0)
	m := math.Sin(2*math.Pi*r*t + 1.6*mfb*math.Sin(2*math.Pi*r*t))
	ph := 2*math.Pi*t + 2.5*I*m
	return math.Sin(ph + 2*cfb*math.Sin(ph+cfb*3*math.Sin(3*ph)))
}

func drawPlFM(c *gfx.Canvas, p *plV) {
	st := &plFMVis
	if p.live > 0 {
		st.rot += p.dt * (0.15 + 0.3*p.live)
	}
	r, I, fb := plFMRatio(p.H), plFMIndex(p.T), 2*p.M-1
	mfb := math.Max(fb, 0)
	cx, cy := gx0+44, (p.top+p.bot)/2
	R := (p.bot - p.top) / 2
	c.Ring(cx, cy, R*0.62, 0.8, uFaint, 1)
	// the flower: radius = carrier + the modulator's swing; petals by the ratio
	var xs, ys []float64
	const N = 240
	for i := 0; i <= N; i++ {
		a := 2 * math.Pi * float64(i) / N
		m := math.Sin(r*a + 2*math.Pi*st.rot*r + 1.6*mfb*math.Sin(r*a))
		rr := R * (0.6 + 0.38*math.Min(1, math.Sqrt(I/1.2))*m)
		aa := a + 2*math.Pi*st.rot + math.Max(-fb, 0)*0.35*math.Sin(3*a)
		xs = append(xs, cx+rr*math.Cos(aa))
		ys = append(ys, cy+rr*math.Sin(aa))
	}
	c.Glow(cx, cy, R*0.9, p.col, 0.1+0.3*p.live)
	c.Polyline(xs, ys, 1.4+0.4*p.live, p.col, 0.9+0.1*p.hi(1))
	c.Text(cx, cy-4, "2 > 1", gfx.Small, uDim, gfx.Center|gfx.Mid)
	c.Text(cx, cy+5, fmt.Sprintf("X%.2f", r), gfx.Small, uText, gfx.Center|gfx.Mid)
	plTag(c, p, cx-R+3, p.top+3, 0)
	plTag(c, p, cx+R-3, p.top+3, 1)

	// the wave that comes out: two cycles
	x0, x1, mid := gx0+104, gx1-6, cy
	plWave(c, func(ph float64) float64 { return 0.9 * plFMOut(ph, r, I, fb) }, x0, x1, mid, (p.bot-p.top)/2-4, 2, st.rot, 260, 1.4, uText, 0.85)
	// the modulator, faint, under it
	plWave(c, func(ph float64) float64 { return 0.25 * math.Sin(2*math.Pi*r*ph) }, x0, x1, mid, (p.bot-p.top)/2-4, 2, st.rot, 160, 1, p.col, 0.45)
	plTag(c, p, x1-4, p.bot-4, 2)
}
