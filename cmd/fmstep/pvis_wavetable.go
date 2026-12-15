package main

// WAVETABLE: four banks of 8 X 8 waves (Plaits' own). TIMBRE runs along a row (the waves sorted
// by brightness), MORPH picks the row, HARMONICS the bank: the first half glides between banks
// A to D, the second half steps back through them without gliding (a harder, lo-fi sound). The
// picture: the bank's 64 waves as a grid with the cursor between the four it blends, and on
// the right the wave that plays, its neighbours stacked behind it.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[13] = &plModel{tag: "4 BANKS OF 8 X 8 WAVES", leg: plWTLeg, draw: drawPlWT}
}

var plWTVis struct{ ph float64 }

// plWTWave: wave (bank 0..3, x, y) as Plaits maps it; bank D is the shuffled one
func plWTWave(bank, x, y int) *[32]int8 {
	i := bank*64 + y*8 + x
	if bank == 3 {
		i = i * 101 % 192
	}
	return &plWaves[i]
}

func plWTRead(w *[32]int8, ph float64) float64 {
	p := ph * 32
	i := int(p) & 31
	f := p - math.Floor(p)
	return (float64(w[i])*(1-f) + float64(w[(i+1)&31])*f) / 127
}

// plWTBank: the banks HARMONICS blends (z0, z1, how far) and whether it steps
func plWTBank(H float64) (z0, z1 int, zf float64, step bool) {
	z := H * 6.9999
	step = z > 3
	zi := int(z)
	zf = z - float64(zi)
	if step {
		zf = clampf((zf-0.5)*16+0.5, 0, 1)
	}
	z0, z1 = zi, zi+1
	if z0 >= 4 {
		z0 = 7 - z0
	}
	if z1 >= 4 {
		z1 = 7 - z1
	}
	return
}

// plWTAt: the wave that plays at x, y (0..7, blended) in bank blend H
func plWTAt(ph, x, y, H float64) float64 {
	z0, z1, zf, step := plWTBank(H)
	xi, yi := min(int(x), 6), min(int(y), 6)
	xf, yf := x-float64(xi), y-float64(yi)
	if step {
		xf, yf = clampf((xf-0.5)*16+0.5, 0, 1), clampf((yf-0.5)*16+0.5, 0, 1)
	}
	one := func(b int) float64 {
		a := plWTRead(plWTWave(b, xi, yi), ph)*(1-xf) + plWTRead(plWTWave(b, xi+1, yi), ph)*xf
		d := plWTRead(plWTWave(b, xi, yi+1), ph)*(1-xf) + plWTRead(plWTWave(b, xi+1, yi+1), ph)*xf
		return a*(1-yf) + d*yf
	}
	return one(z0)*(1-zf) + one(z1)*zf
}

func plWTLeg(H, T, M float64) [3]string {
	z0, z1, zf, step := plWTBank(H)
	b := "ABCD"
	h := fmt.Sprintf("BANK %c > %c", b[z0], b[z1])
	if zf < 0.03 {
		h = fmt.Sprintf("BANK %c", b[z0])
	} else if zf > 0.97 {
		h = fmt.Sprintf("BANK %c", b[z1])
	}
	if step {
		h += " · STEPPED"
	}
	return [3]string{h, fmt.Sprintf("WAVE %.1f / 8", 1+T*7), fmt.Sprintf("ROW %.1f / 8", 1+M*7)}
}

func drawPlWT(c *gfx.Canvas, p *plV) {
	st := &plWTVis
	if p.live > 0 {
		st.ph += p.dt * 0.4
	}
	z0, z1, zf, step := plWTBank(p.H)
	bank := z0
	if zf > 0.5 {
		bank = z1
	}
	// the banks, A..D, down the left
	for i := 0; i < 4; i++ {
		y := p.top + 4 + float64(i)*10.5
		on := 0.0
		if i == z0 {
			on = 1 - zf
		}
		if i == z1 {
			on = math.Max(on, zf)
		}
		c.RoundRect(gx0+3, y-5, 12, 10, 3, gfx.Mix(uPanel, p.col, on), 1)
		c.Text(gx0+9, y, string("ABCD"[i]), gfx.Small, gfx.Mix(uDim, uBG, on), gfx.Center|gfx.Mid)
	}
	plTag(c, p, gx0+9, p.bot-1, 0)
	if step {
		c.Text(gx0+20, p.bot-1, "STEP", gfx.Small, knobCols[0], gfx.Left|gfx.Mid)
	}

	// the grid: 8 X 8 waves; the cursor; the four it blends lit
	gx, gy := gx0+20, p.top
	cw, ch := 14.0, (p.bot-p.top-9)/8
	x, y := p.T*7, p.M*7
	for j := 0; j < 8; j++ {
		for i := 0; i < 8; i++ {
			d := math.Max(math.Abs(float64(i)-x), math.Abs(float64(j)-y))
			lit := clampf(1-d, 0, 1)
			if step {
				lit = 0
				if i == int(math.Round(x)) && j == int(math.Round(y)) {
					lit = 1
				}
			}
			w := plWTWave(bank, i, j)
			var xs, ys [9]float64
			for k := 0; k < 9; k++ {
				xs[k] = gx + float64(i)*cw + 1 + float64(k)*(cw-2)/8
				ys[k] = gy + float64(j)*ch + ch/2 - (ch/2-0.5)*float64(w[(k*4)&31])/127
			}
			c.Polyline(xs[:], ys[:], 1, gfx.Mix(uFaint, p.col, lit), 0.5+0.5*lit)
		}
	}
	px, py := gx+(x+0.5)*cw, gy+(y+0.5)*ch
	c.Glow(px, py, 8, p.col, 0.5+0.3*p.live)
	c.Ring(px, py, 3, 1.2, uText, 1)
	plTag(c, p, gx+8*cw-4, p.bot+1-3, 1)
	plTag(c, p, gx+8*cw+6, p.top+3, 2)

	// the wave that plays, the row's neighbours behind it
	x0, x1 := gx+8*cw+16, gx1-4
	mid, amp := (p.top+p.bot)/2+3, (p.bot-p.top)/2-6
	for b := 2; b >= 1; b-- {
		yy := clampf(p.M*7-float64(b)*0.8, 0, 7)
		off := float64(b) * 5
		plWave(c, func(ph float64) float64 { return plWTAt(ph, x, yy, p.H) }, x0+off, x1, mid-off, amp*0.7, 2, st.ph, 90, 1, p.col, 0.25/float64(b))
	}
	xs, ys := plWave(c, func(ph float64) float64 { return plWTAt(ph, x, y, p.H) }, x0, x1, mid, amp, 2, st.ph, 160, 1.5+0.4*p.live, uText, 0.9)
	c.FillUnder(xs, ys, mid, p.col, 0.15+0.2*p.live)
}
