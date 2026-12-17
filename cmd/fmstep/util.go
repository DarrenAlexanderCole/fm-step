package main

// SHIFT + PAD (0.9.26): the functions printed under the MPC Sample's pads.
// Hold SHIFT for a moment and the sheet shows what each pad does; SHIFT + pad
// does it. Pad 16 PROJECT opens a short menu (DATA: pick, DATA push: do).
// Anything that throws work away asks twice, and UNDO brings back the last
// thing the utilities changed.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
)

type utilPad struct {
	label string
	soon  bool // printed on the MPC, not in FM-STEP yet
}

// in pad order (pad 1 = index 0), as printed on the MPC Sample
var utilPads = [16]utilPad{
	{"FULL LEVEL", false}, {"HALF SEQ", false}, {"DOUBLE SEQ", false}, {"COUNT-IN", true},
	{"COMPRESSOR", false}, {"HALF SPEED", false}, {"DOUBLE SPEED", false}, {"MIDI CONFIG", true},
	{"FADER", false}, {"REC QUANTIZE", false}, {"RESAMPLE", false}, {"SONG", false},
	{"TRIM SAMPLE", false}, {"TIME CORRECT", false}, {"WARP", true}, {"PROJECT", false},
}

const utilShowAfter = 450 * time.Millisecond

type utilState struct {
	shiftAt   time.Time
	shiftUsed bool     // a knob, pad or button went with SHIFT: no sheet
	swallow   [16]bool // the release of a SHIFT + pad press
	fullLevel bool
	menu      bool
	menuIdx   int
	ask       string // a menu item / pad waiting for its second press
	askAt     time.Time
	undoName  string
	undo      func()
	name      nameEdit // 0.12.5: NAME PROJECT
	menuTop   int      // 0.12.5: the menu scrolls
}

// utilShift: SHIFT went down / up.
func (a *app) utilShift(down bool) {
	if down {
		a.util.shiftAt, a.util.shiftUsed = time.Now(), false
		a.animate(time.Now().Add(utilShowAfter + 50*time.Millisecond))
	}
	a.dirty = true
}

// 0.9.41: the sheet no longer comes up by holding SHIFT (it got in the way
// while making sounds); SHIFT + pad still does each pad's job.
const utilSheetOnHold = false

func (a *app) utilShown() bool {
	return utilSheetOnHold && a.shift && !a.util.shiftUsed && !a.util.shiftAt.IsZero() && time.Since(a.util.shiftAt) >= utilShowAfter &&
		a.mode != modeConfirmExit && !a.mt.view
}

// utilPadPress: SHIFT + pad. true = handled (the pad does nothing else).
func (a *app) utilPadPress(idx int, on bool) bool {
	if !on {
		if a.util.swallow[idx] {
			a.util.swallow[idx] = false
			return true
		}
		return false
	}
	if !a.shift || a.mode == modePatterns || (a.mode == modeTracks && idx >= seq.Tracks) {
		return false // PATTERNS: SHIFT + pad chains · TRACKS: SHIFT + mute pad solos
	}
	a.util.swallow[idx] = true
	a.util.shiftUsed = true
	a.utilDo(idx)
	a.dirty = true
	return true
}

// ask: true on the second press within 3 s
func (a *app) utilAsk(name, what string) bool {
	if a.util.ask == name && time.Since(a.util.askAt) < 3*time.Second {
		a.util.ask = ""
		return true
	}
	a.util.ask, a.util.askAt = name, time.Now()
	a.say(what + "?  AGAIN TO DO IT")
	return false
}

// snapshot: what UNDO brings back (the whole project, as it is now)
func (a *app) utilSnapshot(name string) {
	b, err := a.proj.MarshalJSON()
	if err != nil {
		return
	}
	playing := a.sq.playing
	a.util.undoName = name
	a.util.undo = func() {
		var p seq.Project
		if p.UnmarshalJSON(b) != nil {
			return
		}
		if playing && a.sq.playing { // keep playing: rewrite the patterns only
			a.proj.Pat, a.proj.Chain = p.Pat, p.Chain
			for i := range a.proj.Pat {
				a.dsp.lines(a.proj.PatternCmds(i))
			}
			a.dsp.send(seq.ChainCmd(a.proj.Chain))
			a.sq.projDirty = true
			return
		}
		a.setProject(&p)
		a.sq.projDirty = true
	}
}

func (a *app) utilDo(idx int) {
	u := utilPads[idx]
	if u.soon {
		a.say(u.label + ": NOT IN FM-STEP YET")
		return
	}
	p := a.pat()
	pi := a.sq.viewPat
	switch idx {
	case 0: // FULL LEVEL
		a.util.fullLevel = !a.util.fullLevel
		a.say(map[bool]string{true: "FULL LEVEL ON  ·  EVERY HIT AT 127", false: "FULL LEVEL OFF"}[a.util.fullLevel])
	case 1: // HALF SEQ
		if p.Len <= 1 {
			a.say("PATTERN IS 1 STEP ALREADY")
			return
		}
		a.utilSnapshot("HALF SEQ")
		p.Len = max(1, p.Len/2)
		a.dsp.lines(a.proj.PatternCmds(pi))
		a.sq.projDirty = true
		a.say(fmt.Sprintf("PATTERN %s: %d STEPS", patName(pi), p.Len))
	case 2: // DOUBLE SEQ: the pattern twice over (locks too)
		if p.Len*2 > seq.Steps {
			a.say(fmt.Sprintf("LONGEST IS %d STEPS", seq.Steps))
			return
		}
		a.utilSnapshot("DOUBLE SEQ")
		for t := range p.S {
			for s := 0; s < p.Len; s++ {
				st := p.S[t][s]
				st.Locks = append([]seq.Lock(nil), st.Locks...)
				p.S[t][s+p.Len] = st
			}
		}
		p.Len *= 2
		a.dsp.lines(a.proj.PatternCmds(pi))
		a.sq.projDirty = true
		a.say(fmt.Sprintf("PATTERN %s: %d STEPS", patName(pi), p.Len))
	case 4: // COMPRESSOR: the recorder's COMP + FX page
		a.mtShow(true)
		a.mt.compPage = true
		a.say("COMP + FX  ·  RIGHT BUTTON: BACK TO THE TAPE")
	case 5, 6: // HALF / DOUBLE SPEED (tempo)
		bpm := a.proj.G["tempo"]
		if idx == 5 {
			bpm /= 2
		} else {
			bpm *= 2
		}
		bpm = math.Max(40, math.Min(200, math.Round(bpm*100)/100)) // 0.11.2: to the hundredth
		a.setVal("tempo", bpm)
		a.say("TEMPO " + bpmText(bpm) + " BPM")
	case 8: // FADER: the fader effects
		a.mt.view = false
		if a.smp.view != smpOff {
			a.smpLeave()
		}
		a.setMode(modeFX)
		a.paintPads()
		a.say("FADER EFFECTS")
	case 9: // REC QUANTIZE
		v := 1.0
		if a.proj.G["rec_quant"] > 0.5 {
			v = 0
		}
		a.setVal("rec_quant", v)
		a.say(map[bool]string{true: "REC QUANTIZE ON  ·  RECORDED NOTES LAND ON THE STEPS", false: "REC QUANTIZE OFF  ·  RECORDED NOTES KEEP THEIR FEEL"}[v > 0.5])
	case 10: // RESAMPLE: MIXTAPE records what you hear
		a.mtShow(true)
		a.say("RESAMPLE: SAMPLE RECORD TAKES WHAT YOU HEAR")
	case 11: // SONG: the patterns and the chain
		a.mt.view = false
		if a.smp.view != smpOff {
			a.smpLeave()
		}
		a.setMode(modePatterns)
		a.paintPads()
		a.say("SONG  ·  SHIFT + PAD: CHAIN PATTERNS")
	case 12: // TRIM SAMPLE: the selected pad's TRIM page
		a.pui.page, a.pui.trimSet = pageTrim, false
		a.shaperOpen()
	case 13: // TIME CORRECT: the track's notes onto the steps
		a.utilSnapshot("TIME CORRECT")
		n := 0
		for s := 0; s < p.Len; s++ {
			if st := &p.S[a.proj.Track][s]; st.On && st.Micro != 0 {
				st.Micro = 0
				n++
			}
		}
		a.dsp.lines(a.proj.PatternCmds(pi))
		a.sq.projDirty = true
		a.say(fmt.Sprintf("TIME CORRECT: %d NOTES OF TRACK %d ON THE STEPS", n, a.proj.Track+1))
	case 15: // PROJECT
		a.util.menu, a.util.menuIdx, a.util.ask, a.util.name.on = true, 0, "", false
		a.say("PROJECT  ·  DATA: PICK  ·  PUSH: DO")
	}
}

// ---------------------------------------------------------------- PROJECT menu

type menuItem struct {
	label string
	ask   bool // asks twice
	do    func(a *app)
}

var projectMenu = []menuItem{
	{"SAVE  ·  THE PROJECT AND ITS SAMPLES", false, (*app).utilSave},
	{"NAME PROJECT", false, (*app).nameStart},
	{"PROJECT SLOTS  ·  LOAD", false, func(a *app) { a.setMode(modeProject); a.paintPads() }},
	{"OPEN PROJECT  ·  FMSTEP > PROJECTS", false, func(a *app) { // 0.20.0: any project folder
		a.samplerOpen(smpTape)
		os.MkdirAll(a.projRoot(), 0755)
		a.pui.bdir, a.pui.bidx, a.pui.bjump = a.projRoot(), 0, false
		a.browseScan()
	}},
	{"NEW PROJECT  ·  CLEAR SAMPLES", true, (*app).utilNewEmpty},
	{"NEW PROJECT  ·  KEEP SAMPLES", true, (*app).utilNew},
	{"CLEAR PATTERN", true, (*app).utilClearPattern},
	{"CLEAR AUTOMATION  ·  TRACK", true, func(a *app) { a.utilClearAuto(true) }},
	{"CLEAR AUTOMATION  ·  PATTERN", true, func(a *app) { a.utilClearAuto(false) }},
	{"SAVE KIT", false, (*app).utilSaveKit},
	{"LOAD KIT  ·  SAMPLE SELECT > FMSTEP > KITS", false, func(a *app) {
		a.samplerOpen(smpTape)
		a.pui.bdir, a.pui.bidx, a.pui.bjump = a.kitsDir(), 0, false
		os.MkdirAll(a.kitsDir(), 0755)
		a.browseScan()
	}},
	{"UNDO", false, (*app).utilUndo},
	{"OUTPUT CHECK  ·  7 STEPS OF 90 S", false, (*app).ioCheckStart},
	{"EXPORT  ·  PROJECT FOLDER", false, (*app).utilExport},       // 0.16.4 (export.go)
	{"EXPORT  ·  STOCK MPC PROJECT", false, (*app).utilExportMPC}, // 0.20.1 (xpj.go)
}

// utilMenuData: DATA turn in the menu
func (a *app) utilMenuData(d int) {
	a.util.menuIdx = max(0, min(len(projectMenu)-1, a.util.menuIdx+d))
	a.util.ask = ""
	a.dirty = true
}

func (a *app) utilMenuPush() {
	it := projectMenu[a.util.menuIdx]
	if it.ask && !a.utilAsk(it.label, it.label) {
		a.dirty = true
		return
	}
	a.util.menu = false
	it.do(a)
	a.dirty = true
}

func (a *app) utilSave() {
	n := a.sq.projSlot
	if n < 1 { // 0.12.5: never saved: the first empty slot
		a.sq.projNames = a.slotNames() // 0.20.0: as they are on the card (not only once PROJECT SLOTS was seen)
		for i, nm := range a.sq.projNames {
			if nm == "" {
				n = i + 1
				break
			}
		}
	}
	if n < 1 {
		a.setMode(modeProject)
		a.paintPads()
		a.say("ALL 16 SLOTS USED  ·  HOLD SAMPLE RECORD + PAD: SAVE OVER THAT SLOT")
		return
	}
	held := a.recHeld
	a.recHeld = true
	a.onProjectPad(n - 1)
	a.recHeld = held
}

func (a *app) utilNew() {
	a.utilSnapshot("NEW PROJECT")
	held := a.sq.eraseHeld
	a.sq.eraseHeld = true
	a.onProjectPad(0) // ERASE + slot = new project (same sounds)
	a.sq.eraseHeld = held
	a.sq.projSlot = 0
}

func (a *app) utilClearPattern() {
	a.utilSnapshot("CLEAR PATTERN")
	pi := a.sq.viewPat
	l := a.proj.Pat[pi].Len
	a.proj.Pat[pi].Clear()
	a.proj.Pat[pi].Len = l
	a.dsp.lines(a.proj.PatternCmds(pi))
	a.sq.projDirty = true
	a.say(fmt.Sprintf("PATTERN %s CLEARED", patName(pi)))
}

// utilClearAuto: drop the recorded knob moves (step locks)
func (a *app) utilClearAuto(track bool) {
	a.utilSnapshot("CLEAR AUTOMATION")
	pi := a.sq.viewPat
	p := &a.proj.Pat[pi]
	n := 0
	for t := range p.S {
		if track && t != a.proj.Track {
			continue
		}
		for s := range p.S[t] {
			n += len(p.S[t][s].Locks)
			p.S[t][s].Locks = nil
		}
	}
	a.dsp.lines(a.proj.PatternCmds(pi))
	a.sq.auto = nil
	a.sq.projDirty = true
	if track {
		a.say(fmt.Sprintf("AUTOMATION CLEARED: TRACK %d, PATTERN %s (%d MOVES)", a.proj.Track+1, patName(pi), n))
	} else {
		a.say(fmt.Sprintf("AUTOMATION CLEARED: PATTERN %s (%d MOVES)", patName(pi), n))
	}
}

func (a *app) utilUndo() {
	if a.util.undo == nil {
		a.say("NOTHING TO UNDO")
		return
	}
	f, name := a.util.undo, a.util.undoName
	a.util.undo = nil
	f()
	a.paintPads()
	a.say("UNDONE: " + name)
}

// ---------------------------------------------------------------- drawing

// drawUtil: the SHIFT sheet (the pads as they sit on the MPC: 1-4 bottom row)
func (a *app) drawUtil(c *gfx.Canvas) {
	c.RoundRect(0, 22, 320, 218, 0, uBG, 1)
	c.Text(10, 34, "SHIFT + PAD", gfx.Big, uText, gfx.Left|gfx.Mid)
	w, h := 74.0, 40.0
	for i := 0; i < 16; i++ {
		col, row := i%4, 3-i/4 // pads 1-4 are the bottom row
		x, y := 10+float64(col)*76, 50+float64(row)*42
		u := utilPads[i]
		tint := uint32(0x5FE8FF)
		switch {
		case u.soon:
			tint = uDim
		case i == 15:
			tint = 0xD8FF4A
		case i == 0 && a.util.fullLevel, i == 9 && a.proj.G["rec_quant"] > 0.5:
			tint = 0xFF9A2E
		}
		glass(c, x, y, w, h, 6, tint)
		c.Text(x+w-5, y+8, fmt.Sprint(i+1), gfx.Small, uDim, gfx.Right|gfx.Mid)
		alpha := uint32(uText)
		if u.soon {
			alpha = uDim
		}
		c.Text(x+6, y+h-11, u.label, gfx.Small, alpha, gfx.Left|gfx.Mid)
		if (i == 0 && a.util.fullLevel) || (i == 9 && a.proj.G["rec_quant"] > 0.5) {
			c.Circle(x+8, y+9, 2.5, 0xFF9A2E, 1)
		}
	}
	und := "UNDO: NOTHING YET"
	if a.util.undo != nil {
		und = "PROJECT > UNDO: " + a.util.undoName
	}
	c.Text(160, 230, und, gfx.Small, uDim, gfx.Center|gfx.Mid)
}

// drawProjectMenu: pad 16's list
func (a *app) drawProjectMenu(c *gfx.Canvas) {
	if a.util.name.on {
		a.drawNameEdit(c)
		return
	}
	c.RoundRect(0, 22, 320, 218, 0, uBG, 1)
	c.Text(10, 34, "PROJECT", gfx.Big, uText, gfx.Left|gfx.Mid)
	name := a.proj.Name
	if a.sq.projSlot > 0 {
		name = fmt.Sprintf("SLOT %d  ·  %s", a.sq.projSlot, name)
	}
	c.Text(100, 35, name, gfx.Small, uDim, gfx.Left|gfx.Mid)
	glass(c, 8, 48, 304, 166, 8, 0xD8FF4A)
	const rows = 10
	a.util.menuTop = max(0, min(len(projectMenu)-rows, max(a.util.menuIdx-rows+1, min(a.util.menuTop, a.util.menuIdx))))
	if a.util.menuTop > 0 {
		c.Text(304, 52, "^", gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
	if a.util.menuTop+rows < len(projectMenu) {
		c.Text(304, 210, "v", gfx.Small, uDim, gfx.Right|gfx.Mid)
	}
	for i, it := range projectMenu {
		if i < a.util.menuTop || i >= a.util.menuTop+rows {
			continue
		}
		y := 58 + float64(i-a.util.menuTop)*15.5
		if i == a.util.menuIdx {
			c.RoundRect(14, y-7, 292, 14, 5, 0xD8FF4A, 0.9)
			lab := it.label
			if a.util.ask == it.label && time.Since(a.util.askAt) < 3*time.Second {
				lab += "  ·  PUSH AGAIN"
			}
			c.Text(22, y, lab, gfx.Label, uBG, gfx.Left|gfx.Mid)
			continue
		}
		col := uint32(uText)
		if it.label == "UNDO" && a.util.undo == nil {
			col = uDim
		}
		c.Text(22, y, it.label, gfx.Label, col, gfx.Left|gfx.Mid)
	}
	a.uiBottom(c, "DATA: PICK  ·  PUSH: DO  ·  ANY BUTTON: CLOSE")
}

// utilSaveKit: the 128 pads to FMSTEP/kits/kit NNN.json
func (a *app) utilSaveKit() {
	dir := a.kitsDir()
	os.MkdirAll(dir, 0755)
	for n := 1; n < 1000; n++ {
		p := filepath.Join(dir, fmt.Sprintf("kit %03d.json", n))
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.WriteFile(p, a.kitJSON(), 0644); err != nil {
			a.say("COULDN'T SAVE THE KIT")
			return
		}
		a.say(fmt.Sprintf("KIT SAVED: FMSTEP/KITS/KIT %03d", n))
		a.log("KIT_SAVED %s", p)
		return
	}
}
