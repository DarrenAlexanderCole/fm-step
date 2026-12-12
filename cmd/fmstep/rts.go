package main

// rts.go (0.10.2): RTS, realtime slicing, on SAMPLE IN's left button.
//
// RTS turns the pads into slice buttons. The first pad tapped starts one take
// of the input (FREE, up to 5 minutes); every tap after that cuts the take
// there, and the piece from that tap to the next one lands on the pad that
// was hit, on the selected sample track. PAD BANK moves to the next sample
// track without stopping, so one take can fill all eight tracks: 128 pads.
// A pad hit twice keeps its last piece. LEFT again ends the take; the slices
// are cut when the file is on the card, and CHOP opens on the track to work
// on them. Nothing is resampled: each pad points into the one recorded file
// (start and length), as a chopped kit does.
//
// 0.11.1: K3 SNAP puts each tap on the beat grid (1 BAR down to 1/32, from
// the first tap, at the tempo heard on the input or FM-STEP's own); STOP
// ends the take as LEFT does. RTS works on a pad's own sound too (rtspad.go).

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
)

// rtsSnaps (0.11.1): K3 SNAP in RTS: where a tap lands on the beat grid.
// 0.15.5: HIT (the default) puts it just ahead of the hit you meant
// (cutstamp.go); ZERO is where you tapped (OFF before), on a zero crossing
// as every cut is. A new setting, cut_snap: rts_snap's numbers meant others.
var rtsSnaps = []struct {
	name  string
	beats float64
}{{"ZERO", 0}, {"HIT", 0}, {"1 BAR", 4}, {"1/2", 2}, {"1/4", 1}, {"1/8", 0.5}, {"1/16", 0.25}, {"1/32", 0.125}}

const snapHit = 1

func init() { charDefaults["cut_snap"] = snapHit }

func (a *app) rtsSnapIdx() int { return max(0, min(len(rtsSnaps)-1, int(a.char["cut_snap"]))) }

func (a *app) snapHit() bool { return a.rtsSnapIdx() == snapHit }

// rtsStep: the snap in seconds at bpm (0: off)
func (a *app) rtsStep(bpm float64) float64 {
	b := rtsSnaps[a.rtsSnapIdx()].beats
	if b <= 0 || bpm <= 0 {
		return 0
	}
	return b * 60 / bpm
}

// rtsSnapTo: t on the grid of step (from 0, the first tap)
func rtsSnapTo(t, step float64) float64 {
	if step <= 0 {
		return t
	}
	return math.Round(t/step) * step
}

// rtsBpmNow: the tempo the taps snap to: the one caught when the take
// started, or (waiting) what it would be now
func (a *app) rtsBpmNow() (float64, bool) {
	if a.in.prts {
		return a.prtsBpm(), false
	}
	if a.in.rtsTake && a.in.rtsBpm > 0 {
		return a.in.rtsBpm, a.in.rtsHeard
	}
	return a.inBpm()
}

// rtsSnapKnob: K3 in RTS (input or pad)
func (a *app) rtsSnapKnob(delta int) {
	a.in.lenAcc += delta
	st := a.in.lenAcc / 6
	a.in.lenAcc -= st * 6
	if st == 0 {
		return
	}
	a.char["cut_snap"] = float64(max(0, min(len(rtsSnaps)-1, a.rtsSnapIdx()+st)))
	a.saveCharacter()
	bpm, heard := a.rtsBpmNow()
	if step := a.rtsStep(bpm); step > 0 {
		a.say(fmt.Sprintf("SNAP %s  ·  %.0f MS AT %.1f BPM%s  ·  FROM THE FIRST TAP", rtsSnaps[a.rtsSnapIdx()].name, step*1000, bpm, map[bool]string{true: " (HEARD)", false: ""}[heard]))
	} else if a.snapHit() {
		a.say("SNAP HIT  ·  EACH SLICE STARTS JUST AHEAD OF THE HIT YOU TAPPED")
	} else {
		a.say("SNAP ZERO  ·  EACH SLICE STARTS WHERE YOU TAP")
	}
	a.dirty = true
}

type rtsMark struct {
	secs float64 // into the take
	slot int     // the pad's slot (0.11.0: track * 128 + bank * 16 + pad)
}

// rtsNow: how far the take has got, from the engine's frame count (PRECLEN,
// every few blocks) and the time since that report; the wall clock until the
// first report
func (a *app) rtsNow() float64 {
	if a.dsp == nil {
		return time.Since(a.pads.recStart).Seconds()
	}
	a.dsp.pads.mu.Lock()
	n, at := a.dsp.pads.recLen, a.dsp.pads.recLenAt
	a.dsp.pads.mu.Unlock()
	if n > 0 && at.After(a.pads.recStart) {
		return float64(n)/48000 + time.Since(at).Seconds()
	}
	return time.Since(a.pads.recStart).Seconds()
}

// rtsToggle: the left button. Off -> RTS waits for the first pad; waiting ->
// off; a take running -> stop it and cut the slices.
func (a *app) rtsToggle() {
	switch {
	case a.in.rtsTake:
		if a.pads.recStop {
			return
		}
		a.pads.recStop, a.pads.stopAt = true, time.Now()
		a.dsp.send("PRECSTOP %s", a.pui.recPath)
		a.say(fmt.Sprintf("RTS DONE  ·  %d SLICES  ·  CUTTING THEM ONTO THE PADS", len(a.in.rtsMarks)))
		a.log("RTS_STOP marks=%d secs=%.2f snap=%s bpm=%.1f", len(a.in.rtsMarks), a.rtsNow(), rtsSnaps[a.rtsSnapIdx()].name, a.in.rtsBpm)
	case a.pads.recOn:
		a.say("RECORDING ONTO " + slotName(a.padSel()) + "  ·  HIT IT TO STOP FIRST")
		return
	case a.in.rts:
		a.in.rts = false
		a.say("RTS OFF  ·  HIT " + slotName(a.padSel()) + " TO RECORD")
	default:
		if !seq.IsSample(a.proj.Track) {
			a.selectTrack(a.sampleTrack())
		}
		a.in.rts, a.in.eqView = true, false
		a.in.rtsMarks = nil
		a.say(fmt.Sprintf("RTS  ·  TRACK %d  ·  PLAY IT, THEN TAP PADS: EACH TAP CUTS A SLICE ONTO THAT PAD", a.proj.Track+1))
	}
	a.paintPads()
	a.dirty = true
}

// rtsPad: a pad in RTS. The first one starts the take at that moment.
func (a *app) rtsPad(idx int) {
	if a.in.rtsTake && a.pads.recStop { // this take is being saved
		return
	}
	slot := a.slotIdx(idx)
	if !a.in.rtsTake {
		dir := filepath.Join(os.Getenv("FMSTEP_SD"), "FMSTEP", "samples", "recorded")
		if os.Getenv("FMSTEP_SD") == "" {
			dir = filepath.Join(a.user, "recorded")
		}
		os.MkdirAll(dir, 0755)
		for n := 1; ; n++ {
			p := filepath.Join(dir, fmt.Sprintf("RTS %03d.wav", n))
			if _, err := os.Stat(p); err != nil {
				a.pui.recPath = p
				break
			}
		}
		a.pads.recSlot, a.pads.recOn, a.pads.recStart, a.pads.recStop, a.pads.recFrames = slot, true, time.Now(), false, 0
		a.dsp.pads.mu.Lock()
		a.dsp.pads.recLen, a.dsp.pads.recWait = 0, false
		a.dsp.pads.mu.Unlock()
		a.dsp.send("PREC %d 0 0", slot)
		a.in.rtsTake = true
		a.in.rtsBpm, a.in.rtsHeard = a.inBpm() // 0.11.1: SNAP counts in this tempo for the whole take
		a.in.rtsMarks = []rtsMark{{0, slot}}
		a.say(fmt.Sprintf("RTS RECORDING  ·  %s FROM HERE  ·  KEEP TAPPING  ·  LEFT: DONE", slotName(slot)))
		a.log("RTS_START %s input=%s gain_db=%.1f path=%s", slotName(slot), inNames[a.inSrc()], a.char["in_gain"], a.pui.recPath)
	} else {
		t := rtsSnapTo(a.rtsNow(), a.rtsStep(a.in.rtsBpm)) // 0.11.1: SNAP
		if t >= inFreeMax {
			return
		}
		a.in.rtsMarks = append(a.in.rtsMarks, rtsMark{t, slot})
		// 0.15.5: where you heard it, from the engine (the mark moves there when it answers)
		a.stampAsk(stampReq{slot: slot, input: true, mark: len(a.in.rtsMarks) - 1, guess: a.rtsNow()})
		a.say(fmt.Sprintf("%s  ·  SLICE %d AT %s", slotName(slot), len(a.in.rtsMarks), fmtSecs(t)))
	}
	a.in.rtsFlash, a.in.rtsFlashAt = slot, time.Now()
	a.paintPads()
	a.dirty = true
}

// rtsCuts: the marks as pieces, in time order, each to the next mark (the
// last to the end of the take); a pad hit again keeps its last piece
func rtsCuts(marks []rtsMark, total float64) map[int][2]float64 {
	ms := append([]rtsMark(nil), marks...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].secs < ms[j].secs })
	out := map[int][2]float64{}
	for k, m := range ms {
		end := total
		if k+1 < len(ms) {
			end = ms[k+1].secs
		}
		if m.secs >= total || end-m.secs < 0.01 {
			continue
		}
		out[m.slot] = [2]float64{m.secs, end - m.secs}
	}
	return out
}

// rtsDone: the take is on the card (PRECDONE): cut it onto the pads
func (a *app) rtsDone(n int, path string) {
	a.stampFlush() // 0.15.5: taps still waiting for the engine take what they have
	marks := a.in.rtsMarks
	a.in.rtsTake, a.in.rts, a.in.rtsMarks = false, false, nil
	a.pads.recOn, a.pads.recStop = false, false // 0.10.3: recStop stayed set, so the next RTS take never started
	if n <= 0 || path == "" || path == "-" {
		a.say("RTS: NOTHING RECORDED")
		a.padLoad(a.pads.recSlot) // the engine put the take on the first pad: back to what the pad had
		return
	}
	total := float64(n) / 48000
	if a.snapHit() { // 0.15.5: each cut just ahead of the hit it meant
		for k := range marks {
			if marks[k].secs > 0 {
				if h, ok := wavHit(path, marks[k].secs); ok {
					marks[k].secs = h
				}
			}
		}
	}
	cuts := rtsCuts(marks, total)
	for slot, c := range cuts {
		st := c[0]
		if st > 0 { // on a zero crossing, so the slice doesn't click
			z := wavZero(path, st)
			if math.Abs(z-st) < 0.01 {
				st = z
			}
		}
		a.padAssign(slot, path, st, c[0]+c[1]-st)
	}
	if _, ok := cuts[a.pads.recSlot]; !ok {
		a.padLoad(a.pads.recSlot)
	}
	banks := map[int]bool{}
	for slot := range cuts {
		banks[slotBank(slot)] = true
	}
	a.log("RTS_DONE frames=%d slices=%d banks=%d track=%d %s", n, len(cuts), len(banks), a.sampleTrack()+1, path)
	if len(banks) > 1 {
		a.say(fmt.Sprintf("RTS: %d SLICES ON TRACK %d, %d BANKS  ·  %.1f S  ·  CHOP: WORK ON THEM", len(cuts), a.sampleTrack()+1, len(banks), total))
	} else {
		a.say(fmt.Sprintf("RTS: %d SLICES ON TRACK %d  ·  %.1f S  ·  CHOP: WORK ON THEM", len(cuts), a.sampleTrack()+1, total))
	}
}

// rtsPaintPads: this take's slices in the track's colour, the pad just hit white
func (a *app) rtsPaintPads() {
	have := map[int]bool{}
	marks, take := a.in.rtsMarks, a.in.rtsTake
	if a.in.prts { // 0.11.1: RTS on a pad
		marks, take = a.in.prtsMarks, a.in.prtsTake
	}
	for _, m := range marks {
		have[m.slot] = true
	}
	tc := trackColours[a.sampleTrack()]
	r, g, b := tc[0], tc[1], tc[2]
	for i := 0; i < 16; i++ {
		slot := a.slotIdx(i)
		switch {
		case slot == a.in.rtsFlash && time.Since(a.in.rtsFlashAt) < 150*time.Millisecond:
			a.padColour(i, 127, 127, 127)
		case have[slot]:
			a.padColour(i, r, g, b)
		case take:
			a.padColour(i, r/6, g/6, b/6)
		default:
			a.padColour(i, r/3, g/3, b/3)
		}
	}
}

// drawRTS: in the spectrum's place, the take as a line with a tick for each
// slice, and the track's 16 pads with the ones that have a slice lit
func (a *app) drawRTS(c *gfx.Canvas) {
	const gx, gy, cell = 18.0, 98.0, 9.0
	col := tcol(a.sampleTrack())
	have := map[int]bool{}
	for _, m := range a.in.rtsMarks {
		have[m.slot] = true
	}
	for p := 0; p < 16; p++ {
		x := gx + float64(p%4)*(cell+1)
		y := gy + float64(3-p/4)*(cell+1) // pad 1 bottom left, as on the MPC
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

	const lx0, lx1, ly = 70.0, 304.0, 114.0
	now := 0.0
	if a.in.rtsTake {
		now = a.rtsNow()
	}
	span := math.Max(8, now*1.15)
	c.Line(lx0, ly, lx1, ly, 3, uPanel2, 1)
	bpm, _ := a.rtsBpmNow()
	rtsGrid(c, lx0, lx1, ly, 0, span, bpm, a.rtsStep(bpm)) // 0.11.1: the beats, and the SNAP between them
	if now > 0 {
		c.Line(lx0, ly, lx0+(lx1-lx0)*now/span, ly, 3, uRed, 0.9)
	}
	ms := append([]rtsMark(nil), a.in.rtsMarks...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].secs < ms[j].secs })
	for k, m := range ms {
		x := lx0 + (lx1-lx0)*m.secs/span
		mc := tcol(slotBank(m.slot)) // 0.11.0: a colour per bank of the track
		c.Line(x, ly-9, x, ly+9, 1.4, mc, 1)
		if len(ms) <= 24 || k%2 == 0 {
			c.Text(x+2, ly-13, fmt.Sprintf("%s%d", bankName(slotBank(m.slot)), m.slot%16+1), gfx.Small, mc, gfx.Left|gfx.Mid)
		}
	}
	switch {
	case a.pads.recStop:
		c.Text((lx0+lx1)/2, ly+18, "CUTTING THE SLICES", gfx.Small, uDim, gfx.Center|gfx.Mid)
	case a.in.rtsTake:
		c.Text((lx0+lx1)/2, ly+18, fmt.Sprintf("%d SLICES  ·  TAP A PAD TO CUT THERE", len(ms)), gfx.Small, uDim, gfx.Center|gfx.Mid)
	default:
		c.Text((lx0+lx1)/2, ly+18, "THE FIRST PAD YOU TAP STARTS THE TAKE", gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
}

// rtsGrid (0.11.1): beat ticks along an RTS line from t0 to t1 seconds (the
// first tap at 0): bars tallest, beats, then the SNAP steps between them,
// each drawn only where they sit at least 3 px apart
func rtsGrid(c *gfx.Canvas, x0, x1, y, t0, t1, bpm, step float64) {
	if bpm <= 0 || t1 <= t0 {
		return
	}
	beat := 60 / bpm
	px := (x1 - x0) / (t1 - t0)
	draw := func(d, h, al float64, skip func(k int) bool) {
		if d*px < 3 {
			return
		}
		for k := int(math.Ceil(t0 / d)); float64(k)*d <= t1; k++ {
			if skip != nil && skip(k) {
				continue
			}
			x := x0 + (float64(k)*d-t0)*px
			c.Line(x, y-h, x, y+h, 1, uText, al)
		}
	}
	if step > 0 && step < beat {
		n := int(math.Round(beat / step))
		draw(step, 2.5, 0.22, func(k int) bool { return n > 0 && k%n == 0 })
	}
	draw(beat, 4, 0.4, func(k int) bool { return k%4 == 0 })
	draw(beat*4, 6, 0.7, nil)
}
