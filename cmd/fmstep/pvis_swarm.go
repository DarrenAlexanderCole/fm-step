package main

// SWARM: eight sawtooths (and sines) in a swarm, each sounding in grains. HARMONICS spreads their
// pitches apart (from a unison to four octaves), TIMBRE is how often grains fire, MORPH their
// length: long and overlapping (a drone) at the left, short bursts at the right. The picture: the
// eight as birds in flight, each at its pitch (spread by HARMONICS), flickering as their grains
// fire, with trails as long as the grains; on the right the eight pitches on a ladder.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[16] = &plModel{tag: "8 SAWTOOTHS IN A SWARM", leg: plSwLeg, draw: drawPlSw}
}

var plSwVis struct{ t float64 }

func plSwSpread(H float64) float64 { return 48 * H * H * H } // semitones at the swarm's edge

func plSwSize(M float64) float64 { return 0.25 * math.Pow(2, (1-M)*7) }

func plSwLeg(H, T, M float64) [3]string {
	m := "DRONE"
	if s := plSwSize(M); s < 1 {
		m = fmt.Sprintf("GRAINS %d%%", int(s*100+0.5))
	}
	return [3]string{fmt.Sprintf("SPREAD +/-%.1f ST", plSwSpread(H)), fmt.Sprintf("DENSITY %d", plPct(T)), m}
}

func drawPlSw(c *gfx.Canvas, p *plV) {
	st := &plSwVis
	if p.live > 0 {
		st.t += p.dt * (0.5 + p.live)
	}
	spread := plSwSpread(p.H)
	size := plSwSize(p.M)
	rate := 0.5 + 14*p.T*p.T // grains a second, roughly
	x0, x1 := gx0+16, gx1-58
	mid := (p.top + p.bot) / 2
	half := (p.bot-p.top)/2 - 4
	for i := 0; i < 8; i++ {
		rank := -1 + 2*float64(i)/7
		st0 := spread * rank // this one's pitch
		fi := float64(i)
		// flight: a drifting loop
		bx := x0 + (x1-x0)*(0.5+0.42*math.Sin(st.t*(0.31+0.05*fi)+fi*2.1))
		by := mid - half*(st0/48) + 4*math.Sin(st.t*(0.9+0.13*fi)+fi)
		by = clampf(by, p.top+2, p.bot-2)
		// its grains: on for size, at the rate
		g := fr(st.t*rate*(0.8+0.05*fi) + fi*0.37)
		on := 1.0
		if size < 1 {
			on = clampf(1-g/math.Max(size, 0.05), 0, 1)
		}
		on = 0.25 + 0.75*on*math.Max(p.live, 0.35)
		// the trail: as long as a grain
		tl := 6 + 30*math.Min(1, size/4)
		var tx, ty []float64
		for k := 0; k <= 8; k++ {
			u := float64(k) / 8
			tt := st.t - u*tl/40
			tx = append(tx, x0+(x1-x0)*(0.5+0.42*math.Sin(tt*(0.31+0.05*fi)+fi*2.1)))
			ty = append(ty, clampf(mid-half*(st0/48)+4*math.Sin(tt*(0.9+0.13*fi)+fi), p.top+2, p.bot-2))
		}
		c.Polyline(tx, ty, 1, p.col, 0.35*on)
		// the bird: a sawtooth's tooth
		c.Line(bx-4, by+2, bx+3, by-3, 1.5, gfx.Mix(p.col, uText, on*0.5), on)
		c.Line(bx+3, by-3, bx+3, by+2, 1.5, gfx.Mix(p.col, uText, on*0.5), on)
		if on > 0.8 {
			c.Glow(bx, by, 6, p.col, 0.4)
		}
	}
	plTag(c, p, gx0+6, p.top+3, 1)
	plTag(c, p, gx0+6, p.bot-4, 2)
	// the ladder: the eight pitches
	lx := gx1 - 30
	c.Line(lx, p.top+2, lx, p.bot-2, 1, uFaint, 1)
	for i := 0; i < 8; i++ {
		rank := -1 + 2*float64(i)/7
		y := mid - half*(spread*rank/48)
		c.Line(lx-8, y, lx+8, y, 1.4, p.col, 0.9)
	}
	c.Text(lx+11, mid, "ROOT", gfx.Small, uFaint, gfx.Left|gfx.Mid)
	plTag(c, p, lx-14, p.top+3, 0)
}
