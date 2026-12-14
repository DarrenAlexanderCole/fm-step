package main

// WPST's VOICE picture: the gate. The folded wave is a ribbon bouncing between the folder's two walls,
// twisting over itself at each fold (a bright crease where it turns back, as many as FOLD makes); in
// front of it the lopass gate is an eye whose lids open with the note and close as it decays, the
// opto cell's lamp lit at its corner. While the track plays the ribbon flows (bent by FM), the folds
// breathe with the TOOL, the lids open with the level and their edges ring with RESONANCE; silent, the
// eye rests open as far as SUSTAIN holds it.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() { instVoiceDraw[20] = drawWpstSig }

const wpstRibN = 293 // ribbon points (every pixel)

// drawWpstSig: the VOICE picture
func drawWpstSig(c *gfx.Canvas, col uint32, v [4]float64, X [6][4]float64) {
	top, bot := gy0+16, gy1-4
	mid := (top + bot) / 2
	x0, x1 := gx0+4, gx1-4
	W := x1 - x0
	O, F, T, D := X[0], X[1], X[2], X[3]
	live, t := voiceLive.Level, voiceLive.T
	if live < 0.01 {
		live, t = 0, 0
	}

	// the tool, as the picture imagines it while notes play (the engine's own runs per voice)
	mode := wpstStep(T[0], 4)
	tool := 0.0
	if live > 0 {
		per := 0.05 * math.Pow(400, T[1])
		switch mode {
		case 0: // DECAY: rides the level
			tool = live
		case 1:
			q := t / per
			q -= math.Floor(q)
			tool = 1 - math.Abs(2*q-1)
		case 2:
			tool = float64(wavyHash(uint32(t/per)*2654435761+77)&0xFFFF) / 65535
		default:
			tool = 0.5
		}
	}
	g := wpstGain(v[0] + T[2]*tool)
	folds := wpstFolds(g)

	// the walls the ribbon folds against, brighter as it folds more
	A := (bot - top) / 2 * 0.78
	wallA := 0.18 + 0.3*math.Min(1, folds/6)
	c.Line(x0, mid-A, x1, mid-A, 1, col, wallA)
	c.Line(x0, mid+A, x1, mid+A, 1, col, wallA)

	// the ribbon: the folded wave and the same a moment later, a band that twists where the wave turns
	w := wpstStep(O[0], 8)
	cyc := 2.0
	scroll := t * 0.35
	fmI := 2 * F[0] * F[0]
	fmRate := 1 + 3*F[1]
	var xs, ya, yb, yc [wpstRibN]float64
	var crease [40][2]float64
	nc := 0
	prevS := 0.0
	for i := 0; i < wpstRibN; i++ {
		f := float64(i) / (wpstRibN - 1)
		p := f*cyc + scroll
		if fmI > 0.002 { // FM bends the phase (moving while it plays)
			p += 0.12 * math.Min(1.5, fmI) * math.Sin(2*math.Pi*(f*fmRate-t*0.6))
		}
		xw := wpstWaveAt(w, p)
		u := g * (xw + 0.04)
		y := wpstFold(g, xw)
		y2 := wpstFold(g, wpstWaveAt(w, p-0.035))
		xs[i] = x0 + f*W
		yc[i] = mid - A*y
		ya[i] = mid - A*y - 2.2
		yb[i] = mid - A*y2 + 2.2
		// a crease where the folder turns the wave back (u crosses an odd number)
		s := math.Floor((u + 1) / 2)
		if i > 0 && s != prevS && nc < len(crease) { // on the wall it turned back from
			k := math.Max(s, prevS)
			sg := 1.0
			if int(k)%2 == 0 {
				sg = -1
			}
			crease[nc] = [2]float64{xs[i] - 0.5, mid - A*(0.85*sg+0.15*xw)}
			nc++
		}
		prevS = s
	}
	c.FillBand(xs[:], ya[:], yb[:], col, 0.22+0.25*live)
	c.Polyline(xs[:], yc[:], 1.6, col, 0.95)
	for k := 0; k < nc; k++ {
		c.Circle(crease[k][0], crease[k][1], 1.6, uText, 0.75)
	}

	// the gate: an eye, open as far as the cell is lit (silent: as SUSTAIN holds it)
	open := 0.22 + 0.3*v[2]
	if live > 0 {
		open = math.Max(open, math.Pow(live, 0.6))
	}
	open = math.Min(1, open)
	cx := (x0 + x1) / 2
	hw := W / 2 * (0.5 + 0.5*open)
	hmax := (bot - top) / 2
	res := v[3]
	var lx, lu, ld [wpstRibN]float64
	for i := 0; i < wpstRibN; i++ {
		x := x0 + W*float64(i)/(wpstRibN-1)
		lx[i] = x
		q := (x - cx) / hw
		h := 0.0
		if math.Abs(q) < 1 {
			h = hmax * open * math.Sqrt(1-q*q) * (1 - 0.15*q*q)
			// RESONANCE: the lids' edges ring (moving while it plays)
			h += res * res * 2.6 * math.Sin(math.Abs(q)*(9+10*res)-t*9) * (1 - math.Abs(q)) * (0.4 + 0.6*live)
			h = math.Max(0, h)
		}
		lu[i] = math.Max(top, mid-h)
		ld[i] = math.Min(bot, mid+h)
	}
	c.FillBetween(lx[:], lu[:], top, uBG, 0.86)
	c.FillBetween(lx[:], ld[:], bot, uBG, 0.86)
	edge := 0.35 + 0.6*open
	c.Polyline(lx[:], lu[:], 1.2, col, edge)
	c.Polyline(lx[:], ld[:], 1.2, col, edge)

	// the opto cell: a lamp at the eye's corner, lit with the level
	lampX := cx + hw + 7
	if lampX > x1-3 {
		lampX = x1 - 3
	}
	if live > 0 {
		c.Glow(lampX, mid, 9, col, 0.6*live)
	}
	c.Circle(lampX, mid, 2.2, col, 0.3+0.7*live)
	c.Ring(cx-hw-7, mid, 3, 1, col, 0.5) // the cell it lights

	// the readouts
	mods := []string{"COMBO", "LOWPASS", "VCA"}
	s := "CLEAN"
	if folds >= 0.05 {
		s = fmt.Sprintf("%.1f FOLDS", folds)
	}
	c.Text(gx0+4, gy0+6, s+"  ·  "+wpstWaveNames[w], gfx.Small, uText, gfx.Left|gfx.Mid)
	c.Text(gx1-4, gy0+6, mods[wpstStep(D[0], 3)]+"  ·  REL "+wpstTimeStr(wpstRelT(v[1])), gfx.Small, col, gfx.Right|gfx.Mid)
	c.Text(x0+2, bot-4, "SUS "+pct(v[2]), gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(x1-2, bot-4, "RES "+pct(res), gfx.Small, uDim, gfx.Right|gfx.Mid)
	c.Text(x0+2, top+4, fmt.Sprintf("GATE %d%%", int(open*100+0.5)), gfx.Small, uDim, gfx.Left|gfx.Mid)
	if T[2] > 0.005 {
		c.Text(x1-2, top+4, wpstToolNames[mode]+" > FOLD", gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
}
