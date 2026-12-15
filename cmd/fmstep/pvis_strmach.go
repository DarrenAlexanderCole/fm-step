package main

// STRING MACHINE (Plaits 1.2): a 70s string ensemble playing a chord. HARMONICS picks the chord,
// MORPH the registration (saws to squares, at 8', 4' and 2'), TIMBRE the filter (dark to the left,
// bright to the right) and the ensemble's chorus, strongest at both ends and gone in the middle.
// The picture: the chord's notes as strings across the screen, each drawn in its registration's
// teeth, as bright as the filter lets it be, split into three shimmering copies by the ensemble;
// on the right the registration's drawbars.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[6] = &plModel{tag: "A 70s STRING ENSEMBLE", leg: plSMLeg, draw: drawPlSM}
}

var plSMVis struct{ ph float64 }

var plSMReg = [11][6]float64{
	{1, 0, 0, 0, 0, 0}, {0.5, 0, 0.5, 0, 0, 0}, {0.4, 0, 0.2, 0, 0.4, 0}, {0.3, 0, 0, 0.3, 0, 0.4},
	{0.3, 0, 0, 0, 0, 0.7}, {0.2, 0, 0, 0.2, 0, 0.6}, {0, 0.2, 0.1, 0, 0.2, 0.5}, {0, 0.3, 0, 0.3, 0, 0.4},
	{0, 0.4, 0, 0.3, 0, 0.3}, {0, 0.5, 0, 0.5, 0, 0}, {0, 1, 0, 0, 0, 0},
}

var plSMRegNames = []string{"SAW", "SAW + SAW", "FULL SAW", "SAW + SQUARE", "SAW + HIGH", "HYBRID", "SAWSQUARE HIGH", "SQUARE HIGH", "FULL SQUARE", "SQUARE + SQUARE", "SQUARE"}

func plSMReg6(M float64) (a [6]float64) {
	r := M * 9.999
	i := int(r)
	f := r - float64(i)
	for k := range a {
		a[k] = plSMReg[i][k]*(1-f) + plSMReg[i+1][k]*f
	}
	return
}

func plSMEns(T float64) float64 { return math.Abs(T-0.5) * 2 }

func plSMLeg(H, T, M float64) [3]string {
	cut := math.Log2(2.2) + 10*T
	return [3]string{"CHORD " + plChord(H), fmt.Sprintf("CUT %+.0f OCT · ENS %d", cut, plPct(plSMEns(T))), plSMRegNames[int(M*10+0.5)]}
}

// plChordNotes: the chord's distinct notes in semitones (the doubled octaves and fifths left out)
func plChordNotes(H float64) []float64 {
	var s []float64
	for _, v := range plChordSemis[plChordIdx(H)] {
		if v != 0.01 && v != 7.01 && v != 11.99 && !(v == 12 && len(s) > 0 && s[0] == 0 && plChordIdx(H) > 1) {
			s = append(s, v)
		}
	}
	return s
}

func drawPlSM(c *gfx.Canvas, p *plV) {
	st := &plSMVis
	if p.live > 0 {
		st.ph += p.dt
	}
	notes := plChordNotes(p.H)
	reg := plSMReg6(p.M)
	ens := plSMEns(p.T)
	bright := clampf(p.T*1.2, 0.1, 1)
	x0, x1 := gx0+22, gx1-78
	n := len(notes)
	sp := (p.bot - p.top - 6) / float64(n)
	for i, s := range notes {
		y := p.bot - 4 - (float64(i)+0.5)*sp
		nm := plNoteNames[int(math.Round(s))%12]
		c.Text(gx0+6, y, nm, gfx.Small, uDim, gfx.Left|gfx.Mid)
		// the string's teeth: saw and square at 8', 4', 2' as the registration mixes them
		tooth := func(ph float64) float64 {
			v := 0.0
			for k := 0; k < 3; k++ {
				q := fr(ph * float64(int(1)<<k))
				v += reg[2*k] * (1 - 2*q)
				if q < 0.5 {
					v += reg[2*k+1]
				} else {
					v -= reg[2*k+1]
				}
			}
			return v
		}
		cyc := 6 * math.Pow(2, s/12)
		amp := 1.5 + 3*p.live
		cl := gfx.Mix(gfx.Mix(p.col, uBG, 0.4), uText, bright*0.6)
		for k := -1; k <= 1; k++ { // the ensemble: three copies, drifting apart
			if k != 0 && ens < 0.03 {
				continue
			}
			dy := float64(k) * ens * 1.6 * math.Sin(st.ph*(1.3+0.4*float64(i))+float64(k))
			al, np := 1.0, 84
			if k != 0 { // the ensemble's copies: faint, so fewer points
				al, np = 0.45*ens, 44
			}
			plWave(c, tooth, x0, x1, y+dy, amp, cyc, st.ph*0.6*float64(k+2), np, 1, cl, al)
		}
	}
	plTag(c, p, x1+8, p.top+3, 1)
	// right: the registration
	bx0 := gx1 - 66
	for k := 0; k < 6; k++ {
		x := bx0 + float64(k)*10
		h := (p.bot - p.top - 12) * reg[k]
		c.Rect(x, p.top+2, 6, p.bot-p.top-12, uFaint, 0.4)
		cl := p.col
		if k%2 == 1 {
			cl = gfx.Mix(p.col, uText, 0.5)
		}
		c.Rect(x, p.top+2, 6, h, cl, 1)
		if k%2 == 0 {
			c.Text(x+8, p.bot-4, []string{"8'", "4'", "2'"}[k/2], gfx.Small, uDim, gfx.Center|gfx.Mid)
		}
	}
	plTag(c, p, gx1-6, p.top+3, 2)
	plTag(c, p, gx0+6, p.top+3, 0)
}
