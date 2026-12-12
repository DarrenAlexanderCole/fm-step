package main

// grid.go (0.9.49): GRID, the second face of SEQ (STEPS | GRID | SONG on the
// three screen buttons).
//
// A synth track shows as a piano roll: pitch up the side, two bars across,
// each note a bar as long as it plays and as bright as its velocity, the KEY's
// notes shaded. A sample track shows as a drum grid: one row per pad (its
// name), a hit's height its velocity, late / early hits off the line.
// Both edit the same pattern as STEPS. A step can hold up to 7 notes now
// (seq.Step.Ext): chords, or several pads at once on a sample track.
//
// Pads are the 16 steps of the bar (PAD BANK: next bar, as in STEPS).
// DATA moves the row (pitch or pad), SHIFT + DATA an octave / a bank of 16 pads
// (0.11.0: a sample track's rows are its 128 pads, banks A-H).
// A pad puts the row's note on its step; a tap on one that is there takes it
// off; held, or after, K1 K2 K3 change the picked note: NOTE (pad on a
// sample track) / VELOCITY / LENGTH on a synth; VELOCITY / TIMING / LENGTH
// on a sample track (timing and length are the step's: its notes share them).

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
)

const (
	faceSteps = iota
	faceGrid
	faceSong
)

type gridState struct {
	row      int // synth: the pitch; sample track: the pad (0-15)
	rowSet   bool
	lo       int  // synth: lowest pitch on screen
	pickS    int  // picked note: step (-1 none) ...
	pickN    int  // ... and note
	held     int  // step+1 held on a pad
	wasThere bool // the held pad's note was there before the press (a tap takes it off)
	edited   bool
	lastK    int // the knob last turned (lit)
}

const gridRows = 18

func (a *app) gridDrum() bool { return seq.IsSample(a.proj.Track) }

// gridRowNote: the note of the cursor row
func (a *app) gridRowNote() int {
	if a.gridDrum() {
		return seq.PadNote(a.grid.row) // 0.11.0: any of the track's 128 pads
	}
	return max(0, min(127, a.grid.row))
}

func (a *app) gridInit() {
	if a.grid.rowSet {
		return
	}
	a.grid.rowSet, a.grid.pickS = true, -1
	if a.gridDrum() {
		a.grid.row = a.trackBank(a.proj.Track) * 16 // 0.11.0: the bank on the pads
	} else {
		a.grid.row = a.proj.Tracks[a.proj.Track].Note
	}
	a.gridFit()
}

// gridFit keeps the cursor row on screen
func (a *app) gridFit() {
	if a.gridDrum() {
		a.grid.row = max(0, min(trackPads-1, a.grid.row))
		return
	}
	a.grid.row = max(0, min(127, a.grid.row))
	if a.grid.row < a.grid.lo+1 {
		a.grid.lo = a.grid.row - 1
	}
	if a.grid.row > a.grid.lo+gridRows-2 {
		a.grid.lo = a.grid.row - gridRows + 2
	}
	a.grid.lo = max(0, min(127-gridRows+1, a.grid.lo))
}

// setFace: the three screen buttons in SEQ
func (a *app) setFace(f int) {
	if a.sq.held > 0 || a.grid.held > 0 {
		return
	}
	a.sq.face = f
	switch f {
	case faceSteps:
		a.say("STEPS  ·  MIDDLE: GRID")
	case faceGrid:
		a.grid.rowSet = false
		a.gridInit()
		if a.gridDrum() {
			a.say("GRID  ·  PADS: STEPS OF THE BAR  ·  DATA: PAD ROW  ·  PAD BANK: BAR")
		} else {
			a.say("GRID  ·  PADS: STEPS OF THE BAR  ·  DATA: PITCH  ·  PAD BANK: BAR")
		}
	case faceSong:
		a.songClampSel()
		if len(a.proj.Song) == 0 {
			a.say("SONG  ·  PADS: DROP PATTERNS IN, IN THE ORDER THEY PLAY")
		} else {
			a.say(fmt.Sprintf("SONG  ·  %d SECTIONS  ·  PLAY: FROM THE PICKED ONE", len(a.proj.Song)))
		}
	}
	a.paintPads()
	a.dirty = true
}

func (a *app) gridData(dir int) {
	a.gridInit()
	n := dir
	if a.shift {
		n *= map[bool]int{true: 16, false: 12}[a.gridDrum()]
	}
	a.grid.row += n
	a.gridFit()
	if a.gridDrum() {
		a.say(fmt.Sprintf("ROW: PAD %s  ·  %s", padName(a.grid.row), a.gridPadName(a.grid.row)))
	} else {
		a.say("ROW: " + noteName(a.grid.row))
		if !a.sq.playing {
			a.previewNote(a.proj.Track, a.grid.row, 0.7)
		}
	}
	a.paintPads()
	a.dirty = true
}

func (a *app) gridPadName(pad int) string {
	t := a.proj.Track
	if !seq.IsSample(t) {
		return ""
	}
	s := a.pslot(trackSlot(t, pad))
	if s.empty() {
		return "EMPTY"
	}
	return s.Name
}

func (a *app) gridPad(idx int, vel byte, on bool) {
	a.gridInit()
	p := a.pat()
	t := a.proj.Track
	s := a.sq.stepPage*16 + idx
	if s >= p.Len {
		if on {
			a.say(fmt.Sprintf("STEP %d IS PAST THE LENGTH (%d): TURN DATA IN STEPS", s+1, p.Len))
		}
		return
	}
	st := &p.S[t][s]
	n := a.gridRowNote()
	if on {
		if a.sq.eraseHeld { // ERASE + pad: the whole step
			*st = seq.NewStep(a.proj.Tracks[t].Note)
			a.sendStep(s)
			a.grid.pickS = -1
			a.say(fmt.Sprintf("STEP %d CLEARED", s+1))
			a.paintPads()
			return
		}
		if a.grid.held != 0 {
			return
		}
		a.grid.held, a.grid.edited = s+1, false
		a.grid.wasThere = st.HasNote(n) >= 0
		if !a.grid.wasThere {
			if len(st.Locks) > 0 && !st.On {
				st.Gate = math.Max(st.Gate, 0.5)
			}
			if !st.AddNote(n, math.Max(0.3, float64(vel)/127)) {
				a.say("THIS STEP IS FULL (7 NOTES)")
				a.grid.held = 0
				return
			}
			a.sendStep(s)
			a.sq.tStepToggled = true
		}
		a.grid.pickS, a.grid.pickN = s, n
		a.previewNote(t, n, st.NoteVel(n))
	} else if a.grid.held == s+1 {
		if a.grid.wasThere && !a.grid.edited {
			st.RemoveNote(n)
			a.sendStep(s)
			a.grid.pickS = -1
			a.sq.tStepToggled = true
		}
		a.grid.held = 0
	}
	a.dirty = true
	a.paintPads()
}

// gridKnob: K1-K3 on the picked note
func (a *app) gridKnob(k, delta int) {
	a.gridInit()
	p := a.pat()
	t := a.proj.Track
	if a.grid.pickS < 0 || a.grid.pickS >= p.Len {
		a.say("PICK A NOTE: HIT A PAD (THE ROW'S NOTE GOES ON THAT STEP)")
		return
	}
	s := a.grid.pickS
	st := &p.S[t][s]
	n := a.grid.pickN
	if st.HasNote(n) < 0 {
		a.grid.pickS = -1
		return
	}
	a.grid.edited, a.grid.lastK = true, k
	a.ui.touchAt = time.Now()
	drum := a.gridDrum()
	kind := k // 0 note/pad, 1 vel, 2 length; drums: 0 vel, 1 timing, 2 length
	if drum {
		kind = []int{1, 3, 2}[k]
	}
	// 0.16.3: pick-up, as everywhere else (a step a click stalled at the
	// knob's stops); NOTE is keyed on the step, so it stays picked up as
	// the note moves
	key, n0 := a.gridKnobAt(k)
	v, ok := a.knobPick(k, delta, key, n0)
	if !ok {
		return
	}
	switch kind {
	case 0: // NOTE: move it (the row follows)
		if m := int(math.Round(v * 127)); m != n && st.MoveNote(n, m) {
			a.grid.pickN, a.grid.row = m, m
			a.gridFit()
			a.previewNote(t, m, st.NoteVel(m))
		}
		a.say(fmt.Sprintf("STEP %d  ·  NOTE %s", s+1, noteName(a.grid.pickN)))
	case 1:
		v = math.Max(0.05, v)
		st.SetNoteVel(n, v)
		a.say(fmt.Sprintf("STEP %d  ·  VELOCITY %d", s+1, int(v*127+0.5)))
	case 2:
		st.Gate = gateChoices[int(math.Round(v*float64(len(gateChoices)-1)))]
		a.say(fmt.Sprintf("STEP %d  ·  LENGTH %s", s+1, gateName(st.Gate)))
	case 3:
		st.Micro = math.Round((v*0.9-0.45)*100) / 100
		a.say(fmt.Sprintf("STEP %d  ·  TIMING %+d%%", s+1, int(math.Round(st.Micro*100))))
	}
	a.sq.tStepEdit = true
	a.sendStep(s)
}

// gridKnobAt: what knob k sets on the picked note (its pick-up key) and
// where that is, 0..1: NOTE 0..127, VELOCITY, LENGTH (gateChoices), TIMING
// -45..+45%; an empty key with no note picked
func (a *app) gridKnobAt(k int) (string, float64) {
	p := a.pat()
	t, s, n := a.proj.Track, a.grid.pickS, a.grid.pickN
	if s < 0 || s >= p.Len || p.S[t][s].HasNote(n) < 0 {
		return "", 0
	}
	st := &p.S[t][s]
	kind := k
	if a.gridDrum() {
		kind = []int{1, 3, 2}[k]
	}
	at := fmt.Sprintf("grid%d:%d:%d:", a.sq.viewPat, t, s)
	switch kind {
	case 0:
		return at + "note", float64(n) / 127
	case 1:
		return fmt.Sprintf("%svel%d", at, n), st.NoteVel(n)
	case 2:
		gi := 0
		for i, g := range gateChoices {
			if math.Abs(g-st.Gate) < math.Abs(gateChoices[gi]-st.Gate) {
				gi = i
			}
		}
		return at + "len", float64(gi) / float64(len(gateChoices)-1)
	}
	return at + "time", (st.Micro + 0.45) / 0.9
}

func (a *app) paintGridPads() {
	p := a.pat()
	t := a.proj.Track
	c := trackColours[t]
	n := a.gridRowNote()
	for i := 0; i < 16; i++ {
		s := a.sq.stepPage*16 + i
		switch {
		case s >= p.Len:
			a.padColour(i, 0, 0, 0)
		case a.grid.held == s+1:
			a.padColour(i, 127, 60, 0)
		case a.sq.playing && a.sq.posPat == a.sq.viewPat && a.sq.posStep == s:
			a.padColour(i, 127, 127, 127)
		case p.S[t][s].HasNote(n) >= 0:
			r, g, b := scale7(c, 0.35+0.65*p.S[t][s].NoteVel(n))
			a.padColour(i, r, g, b)
		case p.S[t][s].On: // other notes there
			r, g, b := scale7(c, 0.1)
			a.padColour(i, r, g, b)
		case i%4 == 0:
			a.padColour(i, 3, 3, 3)
		default:
			a.padColour(i, 1, 1, 1)
		}
	}
}

// ---------------------------------------------------------------- drawing

func (a *app) drawSeqFaces(c *gfx.Canvas) {
	btnLegend(c, [3]string{"STEPS", "GRID", "SONG"}, a.sq.face)
	switch a.sq.face {
	case faceGrid:
		a.drawGrid(c)
	case faceSong:
		a.drawSong(c)
	default:
		a.drawStepsV2(c)
	}
}

// gridWindow: the two bars on screen (the pair holding the pads' bar)
func (a *app) gridWindow() (from, n int) {
	p := a.pat()
	from = (a.sq.stepPage / 2) * 32
	n = min(32, p.Len-from)
	if n <= 0 {
		from, n = 0, min(32, p.Len)
	}
	return
}

func (a *app) drawGrid(c *gfx.Canvas) {
	a.gridInit()
	p := a.pat()
	t := a.proj.Track
	col := tcol(t)
	drum := a.gridDrum()
	from, nst := a.gridWindow()
	const gx1, gy0, gy1 = 312.0, 46.0, 170.0
	gx0 := 36.0
	if drum {
		gx0 = 70
	}
	sw := (gx1 - gx0) / 32
	// rows
	var rows []int // top to bottom
	if drum {
		half := a.grid.row / 8
		for r := 0; r < 8; r++ {
			rows = append(rows, half*8+r)
		}
	} else {
		for n := a.grid.lo + gridRows - 1; n >= a.grid.lo; n-- {
			rows = append(rows, n)
		}
	}
	rh := (gy1 - gy0) / float64(len(rows))
	rowY := map[int]float64{}
	root := int(math.Round(a.proj.G["key_root"]))
	inKey := a.scaleSet()
	for i, r := range rows {
		y := gy0 + float64(i)*rh
		rowY[r] = y
		cur := r == a.grid.row
		if drum {
			if i%2 == 0 {
				c.Rect(gx0, y, gx1-gx0, rh, 0xFFFFFF, 0.025)
			}
			bc := uint32(uPanel2)
			if cur {
				bc = col
			}
			c.RoundRect(8, y+1, gx0-12, rh-2, 3, bc, map[bool]float64{true: 0.35, false: 1}[cur])
			c.Text(12, y+rh/2, padName(r), gfx.Small, uFaint, gfx.Left|gfx.Mid) // 0.11.0: bank and pad
			name := a.gridPadName(r)
			if len(name) > 5 {
				name = name[:5]
			}
			nc := uint32(uDim)
			if cur {
				nc = uText
			}
			c.Text(33, y+rh/2, name, gfx.Small, nc, gfx.Left|gfx.Mid)
		} else {
			pc := ((r-root)%12 + 12) % 12
			if inKey[pc] {
				c.Rect(gx0, y, gx1-gx0, rh, 0xFFFFFF, 0.035)
			}
			black := map[int]bool{1: true, 3: true, 6: true, 8: true, 10: true}[r%12]
			if black {
				c.RoundRect(8, y+1, 15, rh-2, 1.5, uFaint, 0.9)
			} else {
				c.RoundRect(8, y+0.5, 24, rh-1, 1.5, uText, 0.22)
			}
			if r%12 == root%12 || cur {
				lc := uint32(uText)
				if cur {
					lc = uLime
				}
				c.Text(31, y+rh/2, noteName(r), gfx.Small, lc, gfx.Right|gfx.Mid)
			}
			c.Line(gx0, y, gx1, y, 0.5, 0xFFFFFF, 0.05)
		}
		if cur {
			c.Rect(gx0, y, gx1-gx0, rh, col, 0.10)
		}
	}
	// beat lines, the pads' bar marked
	for s := 0; s <= 32; s++ {
		x := gx0 + float64(s)*sw
		al := 0.06
		if s%4 == 0 {
			al = 0.14
		}
		if s%16 == 0 {
			al = 0.3
		}
		c.Line(x, gy0, x, gy1, 0.6, 0xFFFFFF, al)
	}
	if nst < 32 { // past the end
		c.Rect(gx0+float64(nst)*sw, gy0, (32-float64(nst))*sw, gy1-gy0, uBG, 0.7)
	}
	pb := a.sq.stepPage*16 - from
	if pb >= 0 && pb < 32 {
		c.Line(gx0+float64(pb)*sw, gy0-3, gx0+float64(pb+16)*sw, gy0-3, 2, uOrange, 0.9)
	}
	for b := 0; b < 2; b++ {
		if from+b*16 < p.Len {
			c.Text(gx0+float64(b*16)*sw+2, gy0-7, fmt.Sprint(from/16+b+1), gfx.Small, uFaint, gfx.Left|gfx.Mid)
		}
	}
	// notes
	for s := from; s < from+nst; s++ {
		st := &p.S[t][s]
		if !st.On {
			continue
		}
		for _, nt := range st.Notes() {
			r := nt.N
			if drum {
				r = seq.NotePad(nt.N)
			}
			y, ok := rowY[r]
			if !ok {
				continue
			}
			x := gx0 + (float64(s-from)+st.Micro)*sw
			pick := s == a.grid.pickS && nt.N == a.grid.pickN
			if drum {
				hh := (rh - 4) * (0.25 + 0.75*nt.V)
				c.RoundRect(x+0.8, y+rh-2-hh, sw-1.6, hh, 1.5, col, 0.45+0.55*nt.V)
				if pick {
					c.RoundRectLine(x, y+1, sw, rh-2, 2, 1.4, uLime, 1)
				}
			} else {
				w := math.Max(sw*0.85, math.Min(st.Gate, float64(from+nst-s)-st.Micro)*sw-1)
				c.RoundRect(x+0.5, y+0.5, w, rh-1, 2, col, 0.35+0.6*nt.V)
				if pick {
					c.RoundRectLine(x-0.5, y-0.5, w+2, rh+1, 2.5, 1.4, uLime, 1)
				}
			}
		}
	}
	// notes above / below the window (synth): arrows
	if !drum {
		above, below := false, false
		for s := from; s < from+nst; s++ {
			for _, nt := range p.S[t][s].Notes() {
				above = above || nt.N >= a.grid.lo+gridRows
				below = below || nt.N < a.grid.lo
			}
		}
		if above {
			c.Poly([]float64{gx1 - 8, gx1, gx1 - 4}, []float64{gy0 + 6, gy0 + 6, gy0 + 1}, uDim, 1)
		}
		if below {
			c.Poly([]float64{gx1 - 8, gx1, gx1 - 4}, []float64{gy1 - 6, gy1 - 6, gy1 - 1}, uDim, 1)
		}
	}
	if a.sq.playing && a.sq.posPat == a.sq.viewPat && a.sq.posStep >= from && a.sq.posStep < from+nst {
		px := gx0 + float64(a.sq.posStep-from)*sw
		c.Line(px, gy0, px, gy1, 1, uLime, 0.9)
	}
	// overview: the whole pattern, the window boxed
	oy := 176.0
	c.RoundRect(gx0, oy, gx1-gx0, 8, 2, uPanel2, 1)
	L := float64(max(p.Len, 1))
	for s := 0; s < p.Len; s++ {
		for _, nt := range p.S[t][s].Notes() {
			v := float64(nt.N%24) / 24
			if drum {
				v = float64(max(0, seq.NotePad(nt.N))) / trackPads
			}
			c.Rect(gx0+float64(s)/L*(gx1-gx0), oy+7-v*6, math.Max(1, (gx1-gx0)/L*0.8), 1, col, 0.8)
		}
	}
	c.RoundRectLine(gx0+float64(from)/L*(gx1-gx0), oy, float64(nst)/L*(gx1-gx0), 8, 2, 1, uText, 0.7)
	c.Text(8, oy+4, fmt.Sprintf("%s · %d", patName(a.sq.viewPat), p.Len), gfx.Small, uDim, gfx.Left|gfx.Mid)
	// knobs: the picked note
	st := (*seq.Step)(nil)
	if a.grid.pickS >= 0 && a.grid.pickS < p.Len {
		st = &p.S[t][a.grid.pickS]
		if st.HasNote(a.grid.pickN) < 0 {
			st = nil
		}
	}
	active := -1
	if time.Since(a.ui.touchAt) < 2*time.Second {
		active = a.grid.lastK
	}
	if drum {
		v, tm, ln := "-", "-", "-"
		nv, nt, nl := 0.0, 0.5, 0.0
		if st != nil {
			vv := st.NoteVel(a.grid.pickN)
			v, tm, ln = fmt.Sprint(int(vv*127+0.5)), fmt.Sprintf("%+d%%", int(math.Round(st.Micro*100))), gateName(st.Gate)
			_, nv = a.gridKnobAt(0)
			_, nt = a.gridKnobAt(1)
			_, nl = a.gridKnobAt(2)
		}
		mockKnobs(c, [3]string{"VELOCITY", "TIMING", "LENGTH"}, [3]string{v, tm, ln}, [3]float64{nv, nt, nl}, active)
	} else {
		nn, v, ln := "-", "-", "-"
		x0, x1, x2 := 0.0, 0.0, 0.0
		if st != nil {
			vv := st.NoteVel(a.grid.pickN)
			nn, v, ln = noteName(a.grid.pickN), fmt.Sprint(int(vv*127+0.5)), gateName(st.Gate)
			_, x0 = a.gridKnobAt(0)
			_, x1 = a.gridKnobAt(1)
			_, x2 = a.gridKnobAt(2)
		}
		mockKnobs(c, [3]string{"NOTE", "VELOCITY", "LENGTH"}, [3]string{nn, v, ln}, [3]float64{x0, x1, x2}, active)
	}
	for k := 0; k < 3; k++ { // 0.16.3: the pick-up shows on the knob bars
		if key, n := a.gridKnobAt(k); key != "" {
			cutShow(k, key, n, nil)
		}
	}
	if a.sq.playing {
		a.animate(time.Now().Add(120 * time.Millisecond))
	}
	hint := "PAD: NOTE ON / TAP AGAIN: OFF  ·  ERASE + PAD: CLEAR STEP  ·  DATA: PITCH"
	if drum {
		hint = "PAD: HIT ON / TAP AGAIN: OFF  ·  ERASE + PAD: CLEAR STEP  ·  DATA: ROW"
	}
	a.uiBottom(c, hint)
}

// scaleSet: the pitch classes of the KEY's scale (from the root)
func (a *app) scaleSet() map[int]bool {
	out := map[int]bool{}
	sc := a.scale()
	if sc.iv == nil { // chromatic: nothing shaded
		return out
	}
	for _, iv := range sc.iv {
		out[iv%12] = true
	}
	return out
}
