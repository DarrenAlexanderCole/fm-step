package main

// WAVE TERRAIN (Plaits 1.2): the sound is a walk round a circle on a landscape, the height under
// your feet the wave. HARMONICS picks the terrain (five drawn from formulas, three made from
// Plaits' wavetables) and glides between them; TIMBRE is the circle's size; MORPH slides it
// across. The picture: the terrain as a heat map (Plaits' own formulas), the walk drawn on it with
// a walker going round while the track sounds, and the wave the walk gives.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[5] = &plModel{tag: "A WALK ACROSS A LANDSCAPE", leg: plTerrLeg, draw: drawPlTerr}
}

var plTerrNames = []string{"DUNES", "SWIRL", "CROSS", "FAULT", "RIDGE", "WAVES C", "WAVES B", "WAVES A"}

var plTerrVis struct {
	ph    float64
	h     float64
	grid  [28][28]float64
	ready bool
}

func plSine(x float64) float64 { return math.Sin(2 * math.Pi * x) }

func plSquash(x, a float64) float64 { x *= a; return x / (1 + math.Abs(x)) }

// plTerrain: Plaits' WaveTerrainEngine::Terrain, x and y in -1..1
func plTerrain(x, y float64, t int) float64 {
	const k = 4.0
	switch t {
	case 0:
		return (plSquash(plSine(k+x*1.273), 2) - plSine(k+y*(x+1.571)*0.637)) * 0.57
	case 1:
		xy := x * y
		return plSine(k + plSine(k+(x+y)*0.637)/(0.2+xy*xy)*0.159)
	case 2:
		xy := x * y
		return plSine(k + plSine(k+2.387*xy)/(0.350+xy*xy)*0.159)
	case 3:
		xy := x * y
		xys := (x - 0.25) * (y + 0.25)
		return plSine(k + xy/(2+math.Abs(5*xys))*6.366)
	case 4:
		return plSine(0.159/(0.170+math.Abs(y-0.25)) + 0.477/(0.350+math.Abs((x+0.5)*(y+1.5))) + k)
	default: // the wavetables read as a landscape: across the waves, down each wave
		bank := 2 - (t - 5)
		wt := (x + 1) / 2 * 63
		i := min(int(wt), 62)
		f := wt - float64(i)
		ph := (y + 1) / 2
		return 0.8 * (plWTRead(&plWaves[bank*64+i], ph)*(1-f) + plWTRead(&plWaves[bank*64+i+1], ph)*f)
	}
}

func plTerrZ(H float64) (int, float64) {
	z := math.Min(H*1.05, 1) * 6.9999
	i := int(z)
	return i, z - float64(i)
}

func plTerrAt(x, y, H float64) float64 {
	i, f := plTerrZ(H)
	return plTerrain(x, y, i)*(1-f) + plTerrain(x, y, min(i+1, 7))*f
}

func plTerrLeg(H, T, M float64) [3]string {
	i, f := plTerrZ(H)
	h := plTerrNames[i]
	if f > 0.08 && f < 0.92 {
		h += " > " + plTerrNames[min(i+1, 7)]
	} else if f >= 0.92 {
		h = plTerrNames[min(i+1, 7)]
	}
	return [3]string{h, fmt.Sprintf("CIRCLE %d", plPct(0.1+0.9*T)), fmt.Sprintf("SLIDE %+d", int(math.Round((1.9*M-1)*99)))}
}

func drawPlTerr(c *gfx.Canvas, p *plV) {
	st := &plTerrVis
	if p.live > 0 {
		st.ph += p.dt * 0.35
	}
	const n = 28
	if !st.ready || st.h != p.H { // the map, worked out again only when the terrain changes
		for j := 0; j < n; j++ {
			for i := 0; i < n; i++ {
				st.grid[j][i] = plTerrAt(-1+2*(float64(i)+0.5)/n, -1+2*(float64(j)+0.5)/n, p.H)
			}
		}
		st.h, st.ready = p.H, true
	}
	s := p.bot - p.top
	mx0, my0 := gx0+40, p.top
	cs := s / n
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			v := st.grid[j][i]
			cl, a := p.col, v
			if v < 0 {
				cl, a = uint32(0x4A7CFF), -v
			}
			c.Rect(mx0+float64(i)*cs, my0+float64(j)*cs, cs+0.3, cs+0.3, cl, 0.08+0.6*clampf(a, 0, 1))
		}
	}
	c.RoundRectLine(mx0-1, my0-1, s+2, s+2, 2, 1, uFaint, 1)
	plTag(c, p, mx0-10, p.top+3, 0)

	// the walk: a circle, radius TIMBRE, slid across by MORPH
	r := 0.1 + 0.9*p.T
	off := 1.9*p.M - 1
	P := func(u float64) (float64, float64) {
		x := r*math.Cos(2*math.Pi*u)*(1-math.Abs(off)) + off
		y := r * math.Sin(2*math.Pi*u)
		return x, y
	}
	toS := func(x, y float64) (float64, float64) { return mx0 + (x+1)/2*s, my0 + (y+1)/2*s }
	var xs, ys []float64
	for i := 0; i <= 64; i++ {
		x, y := P(float64(i) / 64)
		sx, sy := toS(x, y)
		xs = append(xs, sx)
		ys = append(ys, sy)
	}
	c.Polyline(xs, ys, 2.5, uBG, 0.6)
	c.Polyline(xs, ys, 1.2, uText, 0.9)
	wx, wy := toS(P(fr(st.ph)))
	c.Glow(wx, wy, 6+4*p.live, uText, 0.6)
	c.Circle(wx, wy, 2.4, uText, 1)
	ox, oy := toS(off, 0)
	c.Circle(ox, oy, 1.4, knobCols[2], 0.9)
	plTag(c, p, mx0+s+8, p.top+3, 1)
	plTag(c, p, mx0+s+8, p.bot-4, 2)

	// the wave: the height along the walk, two turns
	x0, x1 := mx0+s+20, gx1-6
	mid := (p.top + p.bot) / 2
	vx, vy := plWave(c, func(u float64) float64 { x, y := P(u); return plTerrAt(x, y, p.H) }, x0, x1, mid, s/2-3, 2, st.ph, 160, 1.5+0.4*p.live, p.col, 1)
	c.FillUnder(vx, vy, mid, p.col, 0.12+0.2*p.live)
}
