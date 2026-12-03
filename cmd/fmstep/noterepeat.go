package main

// noterepeat.go (0.9.48): NOTE REPEAT.
//
// Hold NOTE REPEAT and hold pads: each repeats at the rate, on the
// sequencer's grid when it plays (SEQ RECORD records the hits), on its own
// clock when it doesn't. A tap on NOTE REPEAT steps the rate (1/4 .. 1/32,
// triplets too). SHIFT + NOTE REPEAT is the DUB THROW (it was NOTE REPEAT's
// job until now). The engine side is NrOn / NrBlock in dsp/fmstep_dsp.cc.

import (
	"fmt"
	"time"

	"fmstep/internal/seq"
)

var nrRates = []struct {
	name  string
	steps float64 // in 1/16 steps
}{{"1/4", 4}, {"1/8", 2}, {"1/8T", 4.0 / 3}, {"1/16", 1}, {"1/16T", 2.0 / 3}, {"1/32", 0.5}}

const nrRateDflt = 3 // 1/16

func init() { charDefaults["nr_rate"] = nrRateDflt }

type nrState struct {
	held  bool
	used  bool // a pad repeated while held (the release doesn't step the rate)
	throw bool // SHIFT + NOTE REPEAT: the DUB THROW is on
	at    time.Time
	rate  int
	set   bool           // the rate has been sent this run
	pads  map[int][2]int // pad -> track, note (sounding)
}

func (a *app) nrRate() int {
	if !a.nr.set {
		a.nr.rate, a.nr.set = nrRateDflt, true
		if v, ok := a.char["nr_rate"]; ok {
			a.nr.rate = max(0, min(len(nrRates)-1, int(v)))
		}
		a.nrSendRate()
	}
	return a.nr.rate
}

func (a *app) nrSendRate() {
	if a.dsp != nil {
		a.dsp.send("NRR %.4f", nrRates[a.nr.rate].steps)
	}
}

func (a *app) noteRepeatButton(down bool) {
	switch {
	case down && a.shift:
		a.dsp.set("throw", 1)
		a.threw, a.nr.throw = true, true
		a.say("DUB THROW!")
	case down:
		a.nrRate()
		a.nr.held, a.nr.used, a.nr.at = true, false, time.Now()
		if a.nr.pads == nil {
			a.nr.pads = map[int][2]int{}
		}
	case a.nr.throw:
		a.dsp.set("throw", 0)
		a.nr.throw = false
	case a.nr.held:
		a.nr.held = false
		if len(a.nr.pads) > 0 {
			a.dsp.send("NRSTOP")
			for idx := range a.nr.pads {
				delete(a.nr.pads, idx)
			}
			a.paintPads()
		}
		if !a.nr.used && time.Since(a.nr.at) < 400*time.Millisecond { // a tap: the next rate
			a.nr.rate = (a.nrRate() + 1) % len(nrRates)
			a.char["nr_rate"] = float64(a.nr.rate)
			a.saveCharacter()
			a.nrSendRate()
			a.say("NOTE REPEAT " + nrRates[a.nr.rate].name + "  ·  HOLD IT + PADS  ·  TAP: NEXT RATE")
		}
	}
	a.dirty = true
}

// nrTarget: the track and note a pad plays in this view (false: not a pad that plays)
func (a *app) nrTarget(idx int) (int, int, bool) {
	if a.smp.view != smpOff {
		if a.smp.view == smpTape || a.smp.view == smpRecIn {
			return 0, 0, false
		}
		if a.pslot(a.slotIdx(idx)).empty() {
			return 0, 0, false
		}
		return a.sampleTrack(), padNote(a.slotIdx(idx)), true
	}
	switch a.mode {
	case modePlay, modeStep:
	default:
		return 0, 0, false
	}
	if a.mode == modeStep {
		return 0, 0, false // the pads are steps there
	}
	t := a.proj.Track
	note := a.padNote(idx)
	if seq.IsSample(t) {
		note = padNote(bankSlot(t, a.trackBank(t), idx)) // 0.11.0: the bank on the pads
	}
	return t, note, true
}

// nrPad: a pad while NOTE REPEAT is held. true: it was taken.
func (a *app) nrPad(idx int, vel byte, on bool) bool {
	if !on {
		tn, ok := a.nr.pads[idx]
		if !ok {
			return false
		}
		a.dsp.send("NROFF %d %d", tn[0], tn[1])
		delete(a.nr.pads, idx)
		a.paintPads()
		return true
	}
	t, note, ok := a.nrTarget(idx)
	if !ok || vel == 0 {
		return false
	}
	rec := a.sq.recArm && a.sq.playing
	v := float64(vel) / 127
	a.dsp.send("NRON %d %d %.3f %d", t, note, v, b2i(rec))
	a.nr.pads[idx] = [2]int{t, note}
	a.nr.used = true
	a.sq.flash[t] = time.Now()
	a.addHit(t, note, v, max(0, a.sq.posStep), 16)
	a.padColour(idx, 127, 40, 90)
	a.say(fmt.Sprintf("REPEAT %s  ·  %s", nrRates[a.nrRate()].name, map[bool]string{true: "RECORDING", false: "LET GO TO STOP"}[rec]))
	return true
}
