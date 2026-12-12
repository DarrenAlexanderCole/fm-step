package main

import (
	"testing"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

// turnWith: knob k turned from where it is to v a click at a time, each
// click handed to f (as the screen's knob handler gets it)
func turnWith(a *app, k, v int, f func(k, delta int)) {
	cc := controls.CCK1 + k
	for x := a.lastCC[cc]; x != v; {
		d := 1
		if v < x {
			d = -1
		}
		x += d
		a.lastCC[cc], a.ccKnown[cc] = x, true
		f(k, d)
	}
}

// 0.16.3 KEY: the knobs pick up (no jump), and reach both ends from the stops
func TestKeyKnobsPickUp(t *testing.T) {
	a := newTestApp(t)
	a.padsInit()
	a.char["pkey_root"] = 6 // F#
	turnWith(a, 2, 30, a.keyKnob)
	if a.char["pkey_root"] != 6 {
		t.Fatalf("ROOT jumped to the knob: %v", a.char["pkey_root"])
	}
	turnWith(a, 2, 127, a.keyKnob) // through F#: picked up, on to B
	if a.char["pkey_root"] != 11 {
		t.Fatalf("ROOT at the stop %v, want 11", a.char["pkey_root"])
	}
	turnWith(a, 2, 0, a.keyKnob)
	if a.char["pkey_root"] != 0 {
		t.Fatalf("ROOT at the low stop %v, want 0", a.char["pkey_root"])
	}
	turnWith(a, 0, 127, a.keyKnob) // OCTAVE 0 picked up on the way
	if a.char["pkey_oct"] != 3 {
		t.Fatalf("OCTAVE %v, want +3", a.char["pkey_oct"])
	}
	turnWith(a, 0, 0, a.keyKnob)
	if a.char["pkey_oct"] != -1 {
		t.Fatalf("OCTAVE %v, want -1", a.char["pkey_oct"])
	}
}

// 0.16.3 GRID: the picked note's knobs pick up; a new note is picked up
// afresh (its values don't jump to where the knob was left)
func TestGridKnobsPickUp(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modeStep)
	a.setFace(faceGrid)
	a.proj.Track = 4
	p := a.pat()
	a.grid.row = 60
	a.onPad(0, 100, true)
	vel := p.S[4][0].NoteVel(60)
	turnWith(a, 1, 127, a.gridKnob) // through its velocity: picked up, to the top
	if v := p.S[4][0].NoteVel(60); v != 1 {
		t.Fatalf("VELOCITY %.2f (was %.2f), want 1", v, vel)
	}
	turnWith(a, 2, 127, a.gridKnob)
	if g := p.S[4][0].Gate; g != gateChoices[len(gateChoices)-1] {
		t.Fatalf("LENGTH %v at the stop", g)
	}
	a.onPad(0, 0, false)
	a.onPad(4, 100, true) // another note: the knob sits at the top, its velocity doesn't
	v4 := p.S[4][4].NoteVel(60)
	turnWith(a, 1, 120, a.gridKnob)
	if p.S[4][4].NoteVel(60) != v4 {
		t.Fatalf("new note's VELOCITY jumped: %.2f -> %.2f", v4, p.S[4][4].NoteVel(60))
	}
	turnWith(a, 0, 100, a.gridKnob) // NOTE 60 picked up on the way
	if a.grid.pickN != 100 {
		t.Fatalf("NOTE %d, want 100", a.grid.pickN)
	}
	turnWith(a, 0, 0, a.gridKnob) // and down to the bottom
	if !p.S[4][4].On || p.S[4][4].HasNote(0) < 0 || a.grid.pickN != 0 {
		t.Fatalf("NOTE at the low stop: %+v pick %d", p.S[4][4], a.grid.pickN)
	}
	a.onPad(4, 0, false)
}

// 0.16.3 SONG: PATTERN, REPEATS and MOVE pick up and reach both ends
func TestSongKnobsPickUp(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modeStep)
	a.setFace(faceSong)
	for i := 0; i < 4; i++ {
		a.onSeqPad(i, 100, true)
	}
	a.sng.sel = 1
	turnWith(a, 1, 127, a.songKnob)
	if r := a.proj.Song[1].Reps; r != 16 {
		t.Fatalf("REPEATS %d at the stop", r)
	}
	turnWith(a, 1, 0, a.songKnob)
	if r := a.proj.Song[1].Reps; r != 1 {
		t.Fatalf("REPEATS %d at the low stop", r)
	}
	turnWith(a, 0, 127, a.songKnob)
	if p := a.proj.Song[1].Pat; p != seq.Patterns-1 {
		t.Fatalf("PATTERN %d at the stop", p)
	}
	pat := a.proj.Song[1].Pat
	turnWith(a, 2, 127, a.songKnob) // MOVE: picked up at 2 of 4, on to the end
	if a.sng.sel != 3 || a.proj.Song[3].Pat != pat {
		t.Fatalf("MOVE: sel %d song %v", a.sng.sel, a.proj.Song)
	}
	turnWith(a, 2, 0, a.songKnob)
	if a.sng.sel != 0 || a.proj.Song[0].Pat != pat {
		t.Fatalf("MOVE to the start: sel %d song %v", a.sng.sel, a.proj.Song)
	}
	shotPNG(t, a, "v0163-song-knobs")
}
