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
	if sc.iv == nil {
		return a.baseNote() + idx
	}
	root := int(math.Round(a.proj.G["key_root"]))
	n := len(sc.iv)
	return a.baseNote() + root + sc.iv[idx%n] + 12*(idx/n)
}

// keyName: "C MINOR" (or "CHROMATIC")
func (a *app) keyName() string {
	sc := a.scale()
	if sc.iv == nil {
		return sc.name
	}
	return fmt.Sprintf("%s %s", noteNames[max(0, min(11, int(math.Round(a.proj.G["key_root"]))))], sc.name)
}

// padIsRoot: in a scale, the pads that play the root light up brighter.
func (a *app) padIsRoot(idx int) bool {
	sc := a.scale()
	return sc.iv != nil && idx%len(sc.iv) == 0
}
