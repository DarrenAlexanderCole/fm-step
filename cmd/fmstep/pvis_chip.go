package main

// CHIPTUNE (Plaits 1.2): a games-console arpeggio. Each note you play steps an arpeggiator through
// the chord HARMONICS picks; TIMBRE picks the pattern (UP, DOWN, UP + DOWN, RANDOM, over 1, 2 or 4
// octaves); MORPH the voice, a synced square: to the left a pulse narrowing to the right width, to
// the right a hard-sync buzz. A bass note plays an octave under it all. Drawn in pixels: the
// pattern as a piano roll, the step that's playing lit (it moves on with each note); the square's
// wave as stairs; the bass along the bottom.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[7] = &plModel{tag: "8-BIT ARPEGGIOS", leg: plChipLeg, draw: drawPlChip}
}

var plChipVis struct {
	prev float64
	step int
}

func plChipPattern(T float64) (mode, octs int) {
	pt := min(11, int(T*12))
	return pt / 3, 1 << (pt % 3)
}

// plChipSeq: the arpeggio as notes (semitones), one pass
func plChipSeq(H, T float64) []float64 {
	notes := plChordNotes(H)
	mode, octs := plChipPattern(T)
	var up []float64
	for o := 0; o < octs; o++ {
		for _, s := range notes {
			up = append(up, s+12*float64(o))
		}
	}
	switch mode {
	case 1:
		for i, j := 0, len(up)-1; i < j; i, j = i+1, j-1 {
			up[i], up[j] = up[j], up[i]
		}
	case 2:
		for i := len(up) - 2; i > 0; i-- {
			up = append(up, up[i])
		}
	case 3:
		r := make([]float64, 16)
		for i := range r {
			r[i] = up[int((plHash(i*31+len(up))*0.5+0.5)*float64(len(up)))%len(up)]
		}
		up = r
	}
	return up
}

func plChipPW(M float64) (pw, sync float64) {
	s := M * 0.995
	if s < 0.5 {
		return math.Min(1, 0.5/(0.51+0.98*s)), 1
	}
	return 0.5, 1 + 16*(s-0.5)*(s-0.5)
}

func plChipLeg(H, T, M float64) [3]string {
	mode, octs := plChipPattern(T)
	o := "OCT"
	if octs > 1 {
		o = "OCTS"
	}
	pw, sync := plChipPW(M)
	m := fmt.Sprintf("PULSE %d%%", int(pw*100+0.5))
	if sync > 1.01 {
		m = fmt.Sprintf("SYNC X%.1f", sync)
	}
	return [3]string{"CHORD " + plChord(H), fmt.Sprintf("ARP %s · %d %s", []string{"UP", "DOWN", "UP + DOWN", "RANDOM"}[mode], octs, o), m}
}

func drawPlChip(c *gfx.Canvas, p *plV) {
	st := &plChipVis
	if p.live > 0.01 && (p.live > st.prev+0.05 || st.prev <= 0.01) { // each note steps the arp
		st.step++
	}
	st.prev = p.live
	seq := plChipSeq(p.H, p.T)
	n := len(seq)
	// scanlines
	for y := p.top; y < p.bot; y += 3 {
		c.Line(gx0+2, y, gx1-2, y, 1, uBG, 0.25)
	}
	// the piano roll: 16 steps, the pattern repeating; pixels of 4
	const px = 4.0
	rx0 := gx0 + 30
	steps := 16
	lo, hi := 0.0, 0.0
	for _, s := range seq {
		hi = math.Max(hi, s)
	}
	rows := (p.bot - p.top - 12) / px
	scale := math.Min(1, rows/(hi-lo+1))
	cur := st.step % n
	for i := 0; i < steps; i++ {
		s := seq[i%n]
		x := rx0 + float64(i)*(px*2+1)
		y := p.bot - 10 - math.Floor((s-lo)*scale)*px - px
		on := i%n == cur && i < n
		cl := gfx.Mix(p.col, uBG, 0.35)
		if i >= n {
			cl = gfx.Mix(p.col, uBG, 0.6)
		}
		if on {
			cl = uText
			c.Glow(x+px, y+px/2, 8, p.col, 0.4+0.5*p.live)
		}
		c.Rect(x, y, px*2, px, cl, 1)
	}
	// the bass, an octave under: a row of blocks along the bottom
	for i := 0; i < steps; i++ {
		c.Rect(rx0+float64(i)*(px*2+1), p.bot-5, px*2, 3, gfx.Mix(p.col, uBG, 0.5), 1)
	}
	c.Text(gx0+4, p.bot-4, "BASS", gfx.Small, uFaint, gfx.Left|gfx.Mid)
	plTag(c, p, gx0+9, p.top+3, 0)
	plTag(c, p, rx0+float64(steps)*(px*2+1)+2, p.top+3, 1)

	// the voice: the synced square as stairs
	wx0, wx1 := gx1-72, gx1-6
	mid := (p.top + p.bot) / 2
	pw, sync := plChipPW(p.M)
	var xs, ys []float64
	for i := 0; i <= 38; i++ {
		u := float64(i) / 38
		ph := fr(u * 2)
		v := -1.0
		if fr(ph*sync) < pw/sync*sync && fr(ph*sync) < pw {
			v = 1
		}
		x := wx0 + math.Floor(u*(wx1-wx0)/2)*2
		y := mid - math.Floor(v*14/2)*2
		if len(xs) > 0 {
			xs = append(xs, x)
			ys = append(ys, ys[len(ys)-1])
		}
		xs = append(xs, x)
		ys = append(ys, y)
	}
	c.Polyline(xs, ys, 2, p.col, 1)
	c.Text(wx1, p.top+2, fmt.Sprintf("STEP %d/%d", cur+1, n), gfx.Small, uDim, gfx.Right|gfx.Mid)
	plTag(c, p, wx0-6, p.bot-4, 2)
}
