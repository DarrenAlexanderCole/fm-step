package main

// padcopy.go (0.9.48): SHIFT + ERASE in CHOP / SAMPLE copies a pad.
//
// SHIFT + ERASE starts it; the first pad hit is the one to copy (its sound,
// trim, envelope, tune, level, pan, mute group and effects), the next is where
// it goes - in this bank or another (PAD BANK, or the bank buttons on the PAD
// MAP, in between). ERASE or SHIFT + ERASE again calls it off.

import (
	"fmt"
	"time"
)

type padCopy struct {
	on  bool
	src int // slot, -1 until picked
	at  time.Time
}

func (a *app) padCopyStart() {
	if a.pcopy.on {
		a.padCopyCancel()
		return
	}
	a.pcopy = padCopy{on: true, src: -1, at: time.Now()}
	a.say("COPY A PAD  ·  HIT THE PAD TO COPY  ·  ERASE: CANCEL")
	a.paintPads()
	a.dirty = true
}

func (a *app) padCopyCancel() {
	a.pcopy = padCopy{src: -1}
	a.say("COPY CANCELLED")
	a.paintPads()
	a.dirty = true
}

// padCopyPad: a pad hit while copying. true: it was taken.
func (a *app) padCopyPad(idx int, on bool) bool {
	if !a.pcopy.on {
		return false
	}
	if !on {
		return true
	}
	i := a.slotIdx(idx)
	if a.pcopy.src < 0 {
		if a.pslot(i).empty() {
			a.say(slotName(i) + " IS EMPTY  ·  HIT A PAD WITH A SOUND")
			return true
		}
		a.pcopy.src = i
		a.smp.sel = idx
		a.say("COPY " + slotName(i) + "  ·  NOW HIT WHERE IT GOES  ·  PAD BANK: ANOTHER BANK")
		a.paintPads()
		a.dirty = true
		return true
	}
	src := a.pcopy.src
	if i == src {
		a.say("THAT'S THE SAME PAD  ·  HIT ANOTHER ONE")
		return true
	}
	a.padCopy(src, i)
	a.pcopy = padCopy{src: -1}
	a.smp.sel = idx
	a.say(fmt.Sprintf("%s COPIED TO %s", slotName(src), slotName(i)))
	a.log("PAD_COPY %s -> %s", slotName(src), slotName(i))
	a.paintPads()
	a.dirty = true
	return true
}

// padCopy: slot src onto dst, everything that makes the pad sound as it does
func (a *app) padCopy(src, dst int) {
	s := *a.pslot(src)
	if s.Fx != nil {
		f := *s.Fx
		s.Fx = &f
	}
	d := a.pslot(dst)
	*d = s
	a.padLoad(dst)
	d.peaks = a.pslot(src).peaks // same sound, same picture
	a.padsChanged()
}
