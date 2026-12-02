package main

// rtspad.go (0.11.1): RTS on a pad's own sound. On the TRIM page, LEFT arms
// it for the pad picked: the first pad tapped starts the sound playing from
// IN (at the pad's tune) and puts a slice there; every tap after that cuts
// the sound at that moment, the piece up to the next tap going to the pad hit,
// on the selected sample track. PAD BANK moves to the next bank as it plays.
// K3 SNAP puts the taps on the beat grid at FM-STEP's tempo (from the first
// tap). LEFT or STOP ends it, and so does the end of the sound (OUT). As with
// RTS on the input, nothing is resampled: each slice points into the pad's
// file, keeps the pad's tune, and starts on a zero crossing.

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/gfx"
)

// prtsRegion: the part of the source pad that plays: where it starts in its
// file (seconds), how long it is (seconds of the file), and its speed
func (a *app) prtsRegion() (from, length, rate float64) {
	s := a.pslot(a.in.prtsSrc)
	taken := a.padTaken(a.in.prtsSrc)
	from = s.Start + s.In*taken
	length = math.Max(0, (s.Out-s.In)*taken)
	rate = math.Pow(2, (s.Pitch+s.Fine/100)/12)
	return
}

// prtsNow: how far into the played part the sound is (file seconds)
func (a *app) prtsNow() float64 {
	if !a.in.prtsTake {
		return 0
	}
	_, length, rate := a.prtsRegion()
	return math.Min(length, time.Since(a.in.prtsStart).Seconds()*rate)
}

// prtsBpm: the tempo SNAP counts in on a pad: FM-STEP's (the sound plays at
// its own tune, so the grid is in its seconds at that speed)
func (a *app) prtsBpm() float64 {
	bpm := a.proj.G["tempo"]
	if bpm <= 0 {
		bpm = 120
	}
	_, _, rate := a.prtsRegion()
	return bpm / rate
}

// prtsToggle: TRIM's left button: arm / disarm, or end a running one
func (a *app) prtsToggle() {
	switch {
	case a.in.prtsTake:
		a.prtsDone()
		return
	case a.in.prts:
		a.in.prts, a.in.prtsMarks = false, nil
		a.say("RTS OFF  ·  LEFT: RTS ON " + padName(a.in.prtsSrc) + " AGAIN")
	default:
		i := a.padSel()
		s := a.pslot(i)
		switch {
		case s.empty():
			a.say(padName(i) + " IS EMPTY  ·  RTS NEEDS A SOUND ON THE PAD")
			return
		case s.Rev:
			a.say("RTS PLAYS THE SOUND FORWARD  ·  TURN REVERSE OFF ON TUNE FIRST")
			return
		case a.padTaken(i) <= 0.05:
			a.say(padName(i) + " IS STILL LOADING")
			return
		}
		a.in.prts, a.in.prtsTake, a.in.prtsSrc, a.in.prtsMarks = true, false, i, nil
		a.say(fmt.Sprintf("RTS ON %s  ·  TAP A PAD: IT PLAYS FROM IN AND EACH TAP CUTS A SLICE ONTO THAT PAD  ·  LEFT / STOP: DONE", s.Name))
	}
	a.paintPads()
	a.dirty = true
}

// prtsPad: a pad tapped in RTS on a pad. The first one starts the sound.
func (a *app) prtsPad(idx int) {
	slot := a.slotIdx(idx)
	if !a.in.prtsTake {
		a.in.prtsTake, a.in.prtsStart = true, time.Now()
		a.in.prtsMarks = []rtsMark{{0, slot}}
		if a.dsp != nil {
			a.dsp.send("PN %d 1", a.in.prtsSrc)
		}
		a.say(fmt.Sprintf("RTS  ·  %s PLAYING  ·  %s FROM IN  ·  KEEP TAPPING", a.pslot(a.in.prtsSrc).Name, padName(slot)))
		a.log("PRTS_START src=%s first=%s snap=%s bpm=%.1f", slotName(a.in.prtsSrc), slotName(slot), rtsSnaps[a.rtsSnapIdx()].name, a.prtsBpm())
	} else {
		_, length, _ := a.prtsRegion()
		t := rtsSnapTo(a.prtsNow(), a.rtsStep(a.prtsBpm()))
		if t >= length {
			return
		}
		a.in.prtsMarks = append(a.in.prtsMarks, rtsMark{t, slot})
		a.say(fmt.Sprintf("%s  ·  SLICE %d AT %s", padName(slot), len(a.in.prtsMarks), fmtSecs(t)))
	}
	a.in.rtsFlash, a.in.rtsFlashAt = slot, time.Now()
	a.paintPads()
	a.dirty = true
}

// prtsTick: the sound has reached OUT: done
func (a *app) prtsTick() {
	if !a.in.prtsTake {
		return
	}
	_, length, rate := a.prtsRegion()
	if time.Since(a.in.prtsStart).Seconds()*rate >= length+0.02 {
		a.prtsDone()
	}
}

// prtsDone: cut the slices onto the pads
func (a *app) prtsDone() {
	if !a.in.prtsTake {
		return
	}
	src := *a.pslot(a.in.prtsSrc) // before any slice lands on it
	from, length, _ := a.prtsRegion()
	marks := a.in.prtsMarks
	a.in.prts, a.in.prtsTake, a.in.prtsMarks = false, false, nil
	if a.dsp != nil {
		a.dsp.send("PO %d", a.in.prtsSrc)
		a.dsp.send("PX") // the sound stops here (a one shot or a latched loop would play on)
	}
	cuts := rtsCuts(marks, length)
	for slot, c := range cuts {
		st := from + c[0]
		if c[0] > 0 { // on a zero crossing, so the slice doesn't click
			if z := wavZero(src.Path, st); math.Abs(z-st) < 0.01 {
				st = z
			}
		}
		a.padAssign(slot, src.Path, st, from+c[0]+c[1]-st)
		s := a.pslot(slot)
		s.Pitch, s.Fine = src.Pitch, src.Fine // it sounds as it did while you cut it
		a.padSend(slot)
	}
	a.padsChanged()
	banks := map[int]bool{}
	for slot := range cuts {
		banks[slotBank(slot)] = true
	}
	a.log("PRTS_DONE src=%s slices=%d banks=%d track=%d secs=%.2f", slotName(a.in.prtsSrc), len(cuts), len(banks), a.sampleTrack()+1, length)
	a.say(fmt.Sprintf("RTS: %s IN %d SLICES ON TRACK %d%s  ·  HIT THEM", src.Name, len(cuts), a.sampleTrack()+1,
		map[bool]string{true: fmt.Sprintf(", %d BANKS", len(banks)), false: ""}[len(banks) > 1]))
	a.paintPads()
	a.dirty = true
}

// prtsEnd: leaving (the sampler, the page): a running one is cut, an armed one disarmed
func (a *app) prtsEnd() {
	if a.in.prtsTake {
		a.prtsDone()
	}
	a.in.prts, a.in.prtsMarks = false, nil
}

// drawPadRTS: the source pad's sound with the cuts on it, the beats under it
// and the bank's 16 pads (lit where a slice has landed)
func (a *app) drawPadRTS(c *gfx.Canvas) {
	a.prtsTick()
	src := a.in.prtsSrc
	s := a.pslot(src)
	col := tcol(a.sampleTrack())
	btnLegend(c, [3]string{"RTS", "", ""}, 0)
	w := c.Text(10, 46, "RTS", gfx.Big, uRed, gfx.Left|gfx.Mid)
	c.Text(10+w+8, 47, fmt.Sprintf("%s (%s)  ·  ONTO TRACK %d BANK %s", s.Name, padName(src), a.sampleTrack()+1, bankName(a.pads.bank)), gfx.Small, uDim, gfx.Left|gfx.Mid)
	_, length, _ := a.prtsRegion()
	const x0, y0, ww, hh = 8.0, 58.0, 304.0, 74.0
	glass(c, x0, y0, ww, hh, 10, 0x9AA0A6)
	gx0, gx1 := x0+10, x0+ww-10
	ym := y0 + hh/2 - 4
	if wv := a.padWave(src, int(gx1-gx0)); len(wv) > 0 {
		for k, v := range wv {
			x := gx0 + float64(k)
			c.Line(x, ym-v*24, x, ym+v*24, 1, col, 0.55)
		}
	}
	X := func(t float64) float64 {
		if length <= 0 {
			return gx0
		}
		return gx0 + (gx1-gx0)*math.Max(0, math.Min(1, t/length))
	}
	bpm := a.prtsBpm()
	rtsGrid(c, gx0, gx1, y0+hh-9, 0, length, bpm, a.rtsStep(bpm))
	for k, m := range a.in.prtsMarks {
		x := X(m.secs)
		mc := tcol(slotBank(m.slot))
		c.Line(x, y0+6, x, y0+hh-14, 1.4, mc, 1)
		if len(a.in.prtsMarks) <= 24 || k%2 == 0 {
			c.Text(x+2, y0+10, fmt.Sprintf("%s%d", bankName(slotBank(m.slot)), m.slot%16+1), gfx.Small, mc, gfx.Left|gfx.Mid)
		}
	}
	now := a.prtsNow()
	if a.in.prtsTake {
		x := X(now)
		c.Rect(gx0, y0+6, x-gx0, hh-20, uRed, 0.08)
		c.Line(x, y0+6, x, y0+hh-14, 1.6, uRed, 1)
		a.animate(time.Now().Add(30 * time.Millisecond))
	}
	// the bank's pads
	have := map[int]bool{}
	for _, m := range a.in.prtsMarks {
		have[m.slot] = true
	}
	const px0, py0, cell = 18.0, 140.0, 8.0
	for p := 0; p < 16; p++ {
		x := px0 + float64(p%4)*(cell+1)
		y := py0 + float64(3-p/4)*(cell+1)
		slot := a.slotIdx(p)
		switch {
		case slot == a.in.rtsFlash && time.Since(a.in.rtsFlashAt) < 150*time.Millisecond:
			c.RoundRect(x, y, cell, cell, 2, uText, 1)
		case have[slot]:
			c.RoundRect(x, y, cell, cell, 2, col, 1)
		default:
			c.RoundRectLine(x, y, cell, cell, 2, 0.8, col, 0.4)
		}
	}
	msg := "THE FIRST PAD YOU TAP STARTS IT"
	if a.in.prtsTake {
		msg = fmt.Sprintf("%d SLICES  ·  %s OF %s  ·  TAP A PAD TO CUT THERE", len(a.in.prtsMarks), fmtSecs(now), fmtSecs(length))
	}
	c.Text(190, 154, msg, gfx.Small, uDim, gfx.Center|gfx.Mid)
	sn := rtsSnaps[a.rtsSnapIdx()].name
	mockKnobs(c, [3]string{"", "", "SNAP"}, [3]string{"", "", fmt.Sprintf("%s  %.0f", sn, bpm)},
		[3]float64{0, 0, float64(a.rtsSnapIdx()) / float64(len(rtsSnaps)-1)}, a.smpHot())
	a.uiBottom(c, "PADS: CUT  ·  PAD BANK: NEXT BANK  ·  K3: SNAP  ·  LEFT / STOP: DONE")
}
