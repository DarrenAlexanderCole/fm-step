package main

// 0.12.5: a project keeps its samples. Saving a project to a slot also
// writes the pads (which file on which pad, chops, trims, envelopes) next to
// it as projectNN.kit.json; loading the project brings them back. NAME
// PROJECT gives it a name from the encoder; NEW PROJECT · CLEAR SAMPLES
// starts empty, pads too (a copy of what was there goes to before_new).

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"fmstep/internal/controls"
	"fmstep/internal/gfx"
	"fmstep/internal/seq"
)

const nameChars = " ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.&'#"
const nameMax = 24

type nameEdit struct {
	on  bool
	buf []byte
	cur int
}

// kitSide: the pads file that goes with a project file
func kitSide(projPath string) string { return strings.TrimSuffix(projPath, ".json") + ".kit.json" }

// kitReplace: the pads become kit b (JSON), sent to the engine and saved.
func (a *app) kitReplace(b []byte) bool {
	a.padsInit()
	var was [padSlots]bool
	for i := range a.pads.s {
		was[i] = !a.pads.s[i].empty()
	}
	if !a.kitApply(b) {
		return false
	}
	for i := range a.pads.s {
		if was[i] || !a.pads.s[i].empty() {
			a.padLoad(i)
		}
	}
	for t := 0; t < 8; t++ {
		a.keySend(t, a.pads.keys[t]-1)
	}
	a.pads.dirty = true
	a.pads.savedAt = time.Time{}
	a.padsSave(false) // 0.12.7: in the background (it used to wait up to 2 s for the card)
	a.smp.scanned = time.Time{}
	return true
}

// padsUsed: how many pads hold a sound
func (a *app) padsUsed() int {
	n := 0
	for i := range a.pads.s {
		if !a.pads.s[i].empty() {
			n++
		}
	}
	return n
}

// projDefaultName: a project nobody named gets the date and time it was saved
func projDefaultName(n string) bool {
	return n == "" || n == "NEW PROJECT" || n == "STARTER GROOVES" || strings.HasPrefix(n, "PROJECT ")
}

// utilNewEmpty: NEW PROJECT · CLEAR SAMPLES
func (a *app) utilNewEmpty() {
	a.utilSnapshot("NEW PROJECT")
	before := filepath.Join(a.projectsDir(), "before_new.json")
	a.proj.Save(before)
	cio.Write(kitSide(before), a.kitJSON(), false, nil) // 0.13.1: in the background
	np := seq.New()
	np.Tracks, np.G = a.proj.Tracks, a.proj.G
	a.setProject(np)
	a.sq.projSlot, a.sq.projDir = 0, ""
	n := a.padsUsed()
	a.kitReplace([]byte(`{"pads":{}}`))
	a.sq.projDirty = true
	// 0.12.7: land somewhere clean: out of the sampler (its empty pads open
	// "IS EMPTY" on every press), on the sequencer
	if a.smp.view != smpOff {
		a.smpLeave()
	}
	a.smp.ask = -1
	a.setMode(modeStep)
	a.log("PROJECT_NEW_EMPTY pads_cleared=%d", n)
	a.say(fmt.Sprintf("NEW PROJECT  ·  %d PADS CLEARED  ·  OLD ONE: PROJECTS/BEFORE_NEW", n))
	a.paintPads()
}

// ---------------------------------------------------------------- NAME PROJECT

func (a *app) nameStart() {
	n := strings.ToUpper(a.proj.Name)
	if projDefaultName(a.proj.Name) {
		n = ""
	}
	var b []byte
	for _, r := range n {
		if r < utf8.RuneSelf && strings.IndexByte(nameChars, byte(r)) >= 0 {
			b = append(b, byte(r))
		}
	}
	if len(b) > nameMax {
		b = b[:nameMax]
	}
	if len(b) == 0 {
		b = []byte{'A'}
	}
	a.util.name = nameEdit{on: true, buf: b, cur: len(b) - 1}
	a.util.menu = true
	a.dirty = true
}

func (a *app) nameData(d int) {
	e := &a.util.name
	i := strings.IndexByte(nameChars, e.buf[e.cur])
	i = ((i+d)%len(nameChars) + len(nameChars)) % len(nameChars)
	e.buf[e.cur] = nameChars[i]
	a.dirty = true
}

// nameButton: DATA push NEXT LETTER · ERASE / MINUS DELETE · right DONE ·
// any other button: cancel
func (a *app) nameButton(note byte) {
	e := &a.util.name
	switch note {
	case controls.BtnDataPush, controls.BtnPlus:
		if e.cur == len(e.buf)-1 {
			if len(e.buf) >= nameMax {
				a.say("THAT'S THE LONGEST A NAME CAN BE")
				return
			}
			e.buf = append(e.buf, 'A')
		}
		e.cur++
	case controls.BtnErase, controls.BtnMinus:
		if len(e.buf) > 1 {
			e.buf = append(e.buf[:e.cur], e.buf[e.cur+1:]...)
			if e.cur > 0 {
				e.cur--
			}
		} else {
			e.buf[0] = ' '
		}
	case controls.BtnScreenRight, controls.BtnScreenMiddle:
		a.nameDone()
	case controls.BtnShift:
	default:
		e.on = false
		a.util.menu = false
		a.say("NAME NOT CHANGED")
	}
	a.dirty = true
}

func (a *app) nameDone() {
	e := &a.util.name
	n := strings.Join(strings.Fields(string(e.buf)), " ")
	e.on = false
	a.util.menu = false
	if n == "" {
		a.say("NO NAME: NOT CHANGED")
		return
	}
	a.proj.Name = n
	a.sq.projDirty = true
	a.log("PROJECT_NAMED %q", n)
	if a.sq.projSlot > 0 {
		a.utilSave()
		a.say(fmt.Sprintf("NAMED %s  ·  SAVED TO SLOT %d", n, a.sq.projSlot))
		return
	}
	a.say("NAMED " + n + "  ·  SAVE PICKS A SLOT")
}

func (a *app) drawNameEdit(c *gfx.Canvas) {
	e := &a.util.name
	c.RoundRect(0, 22, 320, 218, 0, uBG, 1)
	c.Text(10, 34, "NAME PROJECT", gfx.Big, uText, gfx.Left|gfx.Mid)
	glass(c, 8, 56, 304, 92, 8, 0xD8FF4A)
	// the name, one box per letter
	cw := 11.5
	x0 := 160 - cw*float64(len(e.buf))/2
	for i, ch := range e.buf {
		x := x0 + float64(i)*cw
		if i == e.cur {
			c.RoundRect(x, 82, cw-1.5, 22, 3, 0xD8FF4A, 0.95)
		} else {
			c.RoundRect(x, 82, cw-1.5, 22, 3, uPanel2, 1)
		}
		col := uint32(uText)
		if i == e.cur {
			col = uBG
		}
		s := string(ch)
		if ch == ' ' {
			s = "_"
			if i != e.cur {
				col = uFaint
			}
		}
		c.Text(x+(cw-1.5)/2, 93, s, gfx.Label, col, gfx.Center|gfx.Mid)
	}
	// the letters either side of the one being picked
	i := strings.IndexByte(nameChars, e.buf[e.cur])
	var strip []string
	for d := -4; d <= 4; d++ {
		ch := nameChars[((i+d)%len(nameChars)+len(nameChars))%len(nameChars)]
		s := string(ch)
		if ch == ' ' {
			s = "_"
		}
		strip = append(strip, s)
	}
	for k, s := range strip {
		col := uint32(uDim)
		if k == 4 {
			col = uLime
		}
		c.Text(160+float64(k-4)*16, 128, s, gfx.Label, col, gfx.Center|gfx.Mid)
	}
	c.Text(160, 168, fmt.Sprintf("%d / %d", len(strings.TrimRight(string(e.buf), " ")), nameMax), gfx.Small, uDim, gfx.Center|gfx.Mid)
	btnLegend(c, [3]string{"", "", "DONE"}, -1)
	a.uiBottom(c, "DATA: LETTER  ·  PUSH: NEXT  ·  ERASE: DELETE  ·  RIGHT: DONE")
}
