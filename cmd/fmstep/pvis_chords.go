package main

// CHORDS: a four-note chord organ / string machine (five voices: the inversions move one note up an
// octave at a time). HARMONICS picks the chord, TIMBRE turns it through its inversions (walking it
// up the keyboard), MORPH the sound: to the left a string-machine registration of saws and squares
// at 8', 4' and 2', to the right a scan through 15 Plaits waves. The picture: a keyboard with the
// voices lit and a column of light rising from each, its note named over it; on the right the
// registration's drawbars, or the wave.

import (
	"fmt"
	"math"

	"fmstep/internal/gfx"
)

func init() {
	plModels[14] = &plModel{tag: "A CHORD ORGAN, 5 VOICES", leg: plChordLeg, draw: drawPlChord}
}

var plChordSemis = [11][4]float64{
	{0, 0.01, 11.99, 12}, {0, 7, 7.01, 12}, {0, 5, 7, 12}, {0, 3, 7, 12}, {0, 3, 7, 10}, {0, 3, 10, 14},
	{0, 3, 10, 17}, {0, 2, 9, 16}, {0, 4, 11, 14}, {0, 4, 7, 11}, {0, 4, 7, 12},
}

// plChordVoices: Plaits' ChordBank::ComputeChordInversion, in semitones from the note
func plChordVoices(H, T float64) (semis, amps [5]float64) {
	base := plChordSemis[plChordIdx(H)]
	inv := T * 20
	ii := int(inv)
	if ii > 19 {
		ii = 19
	}
	f := inv - float64(ii)
	rot, rn := ii/4, ii%4
	for i := 0; i < 4; i++ {
		tr := 12 * (math.Log2(0.25) + float64((3+ii-i)/4))
		tv := (i - rot + 5) % 5
		pv := (tv - 1 + 5) % 5
		switch {
		case i == rn:
			semis[tv] = base[i] + tr
			semis[pv] = semis[tv] + 12
			amps[pv] = f
			amps[tv] = 1 - f
		case i < rn:
			semis[pv] = base[i] + tr
			amps[pv] = 1
		default:
			semis[tv] = base[i] + tr
			amps[tv] = 1
		}
	}
	return
}

// the string machine's registrations: saw and square at 8', 4', 2'
var plChordReg = [8][6]float64{
	{0, 1, 0, 0, 0, 0}, {1, 0, 0, 0, 0, 0}, {0.5, 0, 0.5, 0, 0, 0}, {0.33, 0, 0.33, 0, 0.33, 0},
	{0.33, 0, 0, 0.33, 0, 0.33}, {0.5, 0, 0, 0, 0, 0.5}, {0, 0.5, 0, 0, 0, 0.5}, {0, 0.1, 0.1, 0, 0.2, 0.6},
}

// the 15 waves MORPH scans on the right (bank, row, column in Plaits' tables)
var plChordWT = [15][3]int{{2, 6, 1}, {2, 6, 6}, {2, 6, 4}, {0, 6, 0}, {0, 6, 1}, {0, 6, 2}, {0, 6, 7}, {2, 4, 7}, {2, 4, 6}, {2, 4, 5}, {2, 4, 4}, {2, 4, 3}, {2, 4, 2}, {2, 4, 1}, {2, 4, 0}}

func plChordReg6(M float64) (a [6]float64) {
	r := math.Max(1-M*2.15, 0) * 6.999
	i := int(r)
	f := r - float64(i)
	for k := range a {
		a[k] = plChordReg[i][k]*(1-f) + plChordReg[min(i+1, 7)][k]*f
	}
	return
}

func plChordLeg(H, T, M float64) [3]string {
	m := fmt.Sprintf("WAVE %d / 15", 1+int(math.Max((M-0.535)*2.15, 0)*14.999))
	if M < 0.5 {
		m = "STRINGS " + []string{"SQUARE", "SAW", "SAW + SAW", "FULL SAW", "SAW + SQUARE", "SAW + HIGH", "SQUARE + HIGH", "BRIGHT"}[int(math.Max(1-M*2.15, 0)*6.999+0.5)]
	}
	return [3]string{"CHORD " + plChord(H), fmt.Sprintf("INVERSION %d / 20", int(T*20+0.5)), m}
}

var plNoteNames = []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

func drawPlChord(c *gfx.Canvas, p *plV) {
	semis, amps := plChordVoices(p.H, p.T)
	// the keyboard: -24 .. +48 semitones of the note (C)
	kx0, kx1 := gx0+6, gx1-80
	ky := p.bot - 7
	n := 72
	kw := (kx1 - kx0) / float64(n)
	X := func(s float64) float64 { return kx0 + (s+24)*kw }
	for s := 0; s < n; s++ {
		blk := map[int]bool{1: true, 3: true, 6: true, 8: true, 10: true}[s%12]
		cl, h := uint32(uDim), 7.0
		if blk {
			cl, h = uFaint, 4.5
		}
		c.Rect(X(float64(s-24))+0.3, ky, kw-0.6, h, cl, 0.55)
	}
	// the voices: a column of light from each key, its height the voice's level, shimmering;
	// the names staggered by pitch so neighbours don't collide
	rank := [5]int{}
	for v := range rank {
		for w := range rank {
			if semis[w] < semis[v] || (semis[w] == semis[v] && w < v) {
				rank[v]++
			}
		}
	}
	for v := 0; v < 5; v++ {
		if amps[v] < 0.02 {
			continue
		}
		x := X(semis[v]) + kw/2
		h := (ky - p.top - 10) * amps[v] * (0.85 + 0.15*math.Sin(p.t*7+float64(v)*1.7)*p.live)
		c.Rect(x-kw/2-1, ky-h, kw+2, h, p.col, 0.25+0.35*p.live)
		c.Glow(x, ky-h, 5+4*p.live, p.col, 0.5*amps[v])
		c.Rect(X(math.Round(semis[v]))+0.3, ky, kw-0.6, 7, p.col, amps[v])
		nm := plNoteNames[((int(math.Round(semis[v]))%12)+12)%12]
		c.Text(x, ky-h-6-7*float64(rank[v]%2), nm, gfx.Small, gfx.Mix(uDim, uText, amps[v]), gfx.Center|gfx.Mid)
	}
	plTag(c, p, kx0+4, p.top+3, 0)
	plTag(c, p, kx0+14, p.top+3, 1)

	// right: MORPH's sound
	bx0, bx1 := gx1-72, gx1-4
	mid := (p.top + p.bot) / 2
	wt := math.Max((p.M-0.535)*2.15, 0)
	org := clampf((0.55-p.M)/0.08, 0, 1) // the registration, fading to the waves
	if org > 0 {
		reg := plChordReg6(p.M)
		for k := 0; k < 6; k++ {
			x := bx0 + 4 + float64(k)*10.5
			c.Rect(x, p.top+2, 6, p.bot-p.top-12, uFaint, 0.4*org)
			h := (p.bot - p.top - 12) * reg[k]
			cl := p.col
			if k%2 == 1 {
				cl = gfx.Mix(p.col, uText, 0.5)
			}
			c.Rect(x, p.top+2, 6, h, cl, org)
			if k%2 == 0 {
				c.Text(x+10, p.bot-4, []string{"8'", "4'", "2'"}[k/2], gfx.Small, gfx.Mix(uBG, uDim, org), gfx.Center|gfx.Mid)
			}
		}
	}
	if org < 1 {
		w := wt * 14.999
		i := min(int(w), 13)
		f := w - float64(i)
		a, b := plChordWT[i], plChordWT[i+1]
		wa, wb := &plWaves[a[0]*64+a[1]*8+a[2]], &plWaves[b[0]*64+b[1]*8+b[2]]
		plWave(c, func(ph float64) float64 { return plWTRead(wa, ph)*(1-f) + plWTRead(wb, ph)*f }, bx0, bx1, mid, 18, 2, p.t*0.3*math.Min(1, p.live*4), 80, 1.4, p.col, 1-org)
	}
	plTag(c, p, bx1-4, p.top+3, 2)
}
