package main

// KEY + SCALE (0.9.41): the key the pads play in, for the whole project (the
// RACK's GLOBAL side, KEY). CHROMATIC is the old layout: pad 1 = C, one
// semitone per pad. A scale lays its notes out from the root upward, so every
// pad is in key; the octave buttons still move it.

import (
	"fmt"
	"math"
)

type scaleDef struct {
	name string
	iv   []int
}

var scales = []scaleDef{
	{"CHROMATIC", nil},
	{"MAJOR", []int{0, 2, 4, 5, 7, 9, 11}},
	{"MINOR", []int{0, 2, 3, 5, 7, 8, 10}},
	{"DORIAN", []int{0, 2, 3, 5, 7, 9, 10}},
	{"PHRYGIAN", []int{0, 1, 3, 5, 7, 8, 10}},
	{"LYDIAN", []int{0, 2, 4, 6, 7, 9, 11}},
	{"MIXOLYDIAN", []int{0, 2, 4, 5, 7, 9, 10}},
	{"HARM MINOR", []int{0, 2, 3, 5, 7, 8, 11}},
	{"PENT MAJOR", []int{0, 2, 4, 7, 9}},
	{"PENT MINOR", []int{0, 3, 5, 7, 10}},
	{"BLUES", []int{0, 3, 5, 6, 7, 10}},
}

var (
	pKeyRoot  = param{key: "key_root", label: "KEY", max: 11, steps: 12, show: func(v float64) string { return noteNames[max(0, min(11, int(math.Round(v))))] }}
	pKeyScale = param{key: "key_scale", label: "SCALE", max: float64(len(scales) - 1), steps: len(scales), show: func(v float64) string {
		return scales[max(0, min(len(scales)-1, int(math.Round(v))))].name
	}}
)

func (a *app) scale() scaleDef {
	return scales[max(0, min(len(scales)-1, int(math.Round(a.proj.G["key_scale"]))))]
}

// padNote: the note pad idx (0..15) plays on an instrument track.
func (a *app) padNote(idx int) int {
	sc := a.scale()
	root := int(math.Round(a.proj.G["key_root"]))
	if sc.iv == nil {
		return a.baseNote() + root + idx // 0.12.9: CHROMATIC starts on the key too (pad 1 = the root)
	}
	n := len(sc.iv)
	return a.baseNote() + root + sc.iv[idx%n] + 12*(idx/n)
}

// transposeInstruments (0.12.9): KEY moved d semitones: every note on the
// instrument tracks (1-8), in every pattern, moves with it, so the song is in
// the new key. Sample tracks stay (their notes are pads). Turning KEY back
// moves them back.
func (a *app) transposeInstruments(d int) {
	a.utilSnapshot("KEY")
	clip := 0
	mv := func(n int) int {
		m := n + d
		if m < 0 || m > 127 {
			clip++
			return max(0, min(127, m))
		}
		return m
	}
	for t := 0; t < 8; t++ {
		a.proj.Tracks[t].Note = mv(a.proj.Tracks[t].Note)
	}
	moved := 0
	for i := range a.proj.Pat {
		p := &a.proj.Pat[i]
		touched := false
		for t := 0; t < 8; t++ {
			for s := range p.S[t] {
				st := &p.S[t][s]
				if !st.On {
					continue
				}
				st.Note = mv(st.Note)
				for k := range st.Ext {
					st.Ext[k].N = mv(st.Ext[k].N)
				}
				touched = true
				moved++
			}
		}
		if touched && a.dsp != nil {
			a.dsp.lines(a.proj.PatternCmds(i))
		}
	}
	a.sq.projDirty = true
	a.log("KEY_TRANSPOSE semis=%d steps=%d clipped=%d", d, moved, clip)
	if moved > 0 {
		a.say(fmt.Sprintf("KEY  ·  THE INSTRUMENTS MOVED %+d  ·  %d STEPS  ·  SAMPLES STAY", d, moved))
	}
}

// keyName: "C MINOR" (or "CHROMATIC")
func (a *app) keyName() string {
	sc := a.scale()
	if sc.iv == nil {
		if r := int(math.Round(a.proj.G["key_root"])); r != 0 {
			return noteNames[max(0, min(11, r))] + " CHROMATIC"
		}
		return sc.name
	}
	return fmt.Sprintf("%s %s", noteNames[max(0, min(11, int(math.Round(a.proj.G["key_root"]))))], sc.name)
}

// padIsRoot: in a scale, the pads that play the root light up brighter.
func (a *app) padIsRoot(idx int) bool {
	sc := a.scale()
	return sc.iv != nil && idx%len(sc.iv) == 0
}
