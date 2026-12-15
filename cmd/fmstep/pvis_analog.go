package main

// ANALOG (Plaits' virtual analog): two oscillators summed. TIMBRE shapes the first, a square that
// narrows to a pulse below the middle and hard-syncs above it; MORPH shapes the second, a triangle
// that becomes a saw, then a saw with a widening notch; HARMONICS detunes the second (through
// unison, fifth, octave, octave + fifth, two octaves). The picture: the two oscillators as lanes
// and their sum below; on the right two clock hands, one per oscillator, turning at their own
// rates, so the detune reads as one hand outrunning the other.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[8] = &plModel{tag: "TWO CLASSIC WAVES, DETUNED", leg: plAnalogLeg, draw: drawPlAnalog}
}

var plAnalogVis struct{ ph, ph2 float64 }

// Plaits' VA detune: unison, fifth, octave, octave + fifth, two octaves, either way
func plDetune(h float64) float64 {
	d := clampf(2.05*h-1.025, -1, 1)
	s := 1.0
	if d < 0 {
		s, d = -1, -d
	}
	d *= 3.9999
	i := int(d)
	f := d - float64(i)
	iv := []float64{0, 7.01, 12.01, 19.01, 24.01}
	sq := func(x float64) float64 { return x * x * (3 - 2*x) }
	return (iv[i] + (iv[i+1]-iv[i])*sq(sq(f))) * s
}

func plAnalogSquare(T float64) (pw, sync, gain float64) {
	pw = clampf(1.3*T-0.15, 0.005, 0.5)
	if T >= 0.5 {
		sync = (T - 0.5) * (T - 0.5) * 4 * 48
	}
	return pw, sync, math.Min(T*8, 1)
}

func plAnalogSaw(M float64) (pw, shape, gain float64) {
	pw = M + 0.5
	if M >= 0.5 {
		pw = 1 - (M-0.5)*2
	}
	return clampf(pw*1.1, 0.005, 1), clampf(10-21*M, 0, 1), clampf(8*(1-M), 0.02, 1)
}

func plAnalogLeg(H, T, M float64) [3]string {
	pw, sync, _ := plAnalogSquare(T)
	t := "SQUARE"
	switch {
	case sync > 0.05:
		t = fmt.Sprintf("SQUARE · SYNC +%.1f ST", sync)
	case pw < 0.49:
		t = fmt.Sprintf("PULSE %d%%", plPct(pw))
	}
	spw, shape, _ := plAnalogSaw(M)
	m := "SAW"
	switch {
	case shape > 0.98:
		m = "TRIANGLE > SAW"
		if M < 0.05 {
			m = "TRIANGLE"
		}
	case M > 0.52:
		m = fmt.Sprintf("SAW · NOTCH %d%%", plPct(1-spw))
	}
	return [3]string{fmt.Sprintf("DETUNE %+.1f ST", plDetune(H)), t, m}
}

func drawPlAnalog(c *gfx.Canvas, p *plV) {
	st := &plAnalogVis
	det := plDetune(p.H)
	ratio := math.Pow(2, det/12)
	if p.live > 0 { // the waves scroll; the second slides on the first by its detune
		st.ph += p.dt * 0.35
		st.ph2 += p.dt * (0.35*ratio + 0.6*math.Abs(det-math.Round(det)) + 0.04)
	}
	pw, sync, sg := plAnalogSquare(p.T)
	sr := math.Pow(2, sync/12)
	sq := func(ph float64) float64 { // hard sync: a faster square restarted each cycle
		if fr(ph*sr) < pw {
			return 0.9
		}
		return -0.9
	}
	spw, shape, wg := plAnalogSaw(p.M)
	saw := func(ph float64) float64 {
		tri := 1 - 2*ph/spw
		if ph < spw {
			tri = -1 + 2*ph/spw
		} else if spw < 1 {
			tri = 1 - 2*(ph-spw)/(1-spw)
		}
		notch := 0.0
		if ph < spw {
			notch = -1 + 2*ph/spw
		}
		return shape*tri + (1-shape)*notch
	}
	x0, x1 := gx0+22, gx1-82
	l1, l2, l3 := p.top+7, p.top+22, p.top+41
	glow := func(k int) float64 { return 0.75 + 0.25*p.hi(k) }
	c.Line(x0, l1, x1, l1, 0.5, uFaint, 0.6)
	c.Line(x0, l2, x1, l2, 0.5, uFaint, 0.6)
	plWave(c, sq, x0, x1, l1, 5.5, 3, st.ph, 180, 1.3, gfx.Mix(p.col, uText, 0.35), glow(1)*math.Max(0.25, sg))
	plWave(c, saw, x0, x1, l2, 5.5, 3*ratio, st.ph2, 200, 1.3, p.col, glow(2)*math.Max(0.25, wg))
	plTag(c, p, gx0+9, l1, 1)
	plTag(c, p, gx0+9, l2, 2)
	// the sum: what you hear
	n := norm2(sg, wg)
	sum := func(u float64) float64 {
		return (sq(fr(u*3+st.ph))*sg*0.3 + saw(fr(u*3*ratio+st.ph2))*wg*0.5) * n * 1.6
	}
	xs, ys := make([]float64, 221), make([]float64, 221)
	for i := range xs {
		u := float64(i) / 220
		xs[i] = x0 + u*(x1-x0)
		ys[i] = l3 - 8*clampf(sum(u), -1.2, 1.2)
	}
	c.FillUnder(xs, ys, l3, p.col, 0.18+0.25*p.live)
	c.Polyline(xs, ys, 1.6, uText, 0.8+0.2*p.live)
	c.Text(gx0+9, l3, "=", gfx.Small, uDim, gfx.Center|gfx.Mid)

	// the two hands: oscillator 1 and 2, turning at their rates
	cx, cy, R := gx1-38, (p.top+p.bot)/2-4, 19.0
	c.Ring(cx, cy, R, 1, uFaint, 1)
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		c.Line(cx+R*0.86*math.Cos(a), cy+R*0.86*math.Sin(a), cx+R*math.Cos(a), cy+R*math.Sin(a), 1, uFaint, 1)
	}
	a1 := 2*math.Pi*st.ph - math.Pi/2
	a2 := 2*math.Pi*(st.ph2+det/12) - math.Pi/2 // at rest, the hands stand apart by the interval
	c.Line(cx, cy, cx+R*0.8*math.Cos(a1), cy+R*0.8*math.Sin(a1), 2, gfx.Mix(p.col, uText, 0.35), 1)
	c.Line(cx, cy, cx+R*0.95*math.Cos(a2), cy+R*0.95*math.Sin(a2), 1.4, p.col, 1)
	c.Circle(cx, cy, 2, uText, 1)
	iv := map[int]string{0: "UNISON", 7: "FIFTH", 12: "OCTAVE", 19: "OCT + 5TH", 24: "2 OCT"}[int(math.Abs(math.Round(det)))]
	if math.Abs(det-math.Round(det)) > 0.15 {
		iv = "BETWEEN"
	}
	c.Text(cx, cy+R+6, iv, gfx.Small, uDim, gfx.Center|gfx.Mid)
	plTag(c, p, cx+R+2, p.top+3, 0)
}

func norm2(a, b float64) float64 { return 1 / math.Max(0.3, math.Max(a*0.6, b)) }
