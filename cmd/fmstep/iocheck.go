package main

// iocheck.go (0.9.30): OUTPUT CHECK, a guided test in the PROJECT menu.
//
// Seven steps of 90 s each (ERASE + PUSH goes on sooner) shown in the tour
// bar. Each step is written to app.log, so the plug / unplug events iomon.go
// records line up with what was being done. The last step records to the
// phone over USB-C so the USB level can be read from the log too.

import (
	"fmt"
	"time"
)

const ioStepTime = 90 * time.Second

type ioCheck struct {
	on       bool
	idx      int
	stepAt   time.Time
	prevTour []tourStep
	prevIdx  int
	prevDone bool
}

func ioStepDone(a *app) bool { return time.Since(a.ioc.stepAt) >= ioStepTime }

var ioTour = []tourStep{
	{"UNPLUG EVERYTHING AND PRESS\nPLAY. SPEAKER ONLY.", ioStepDone},
	{"PLUG IN HEADPHONES. NOTE IF\nTHE SPEAKER STAYS ON.", ioStepDone},
	{"UNPLUG HEADPHONES. PLUG IN\nTHE REAR OUTS.", ioStepDone},
	{"KEEP THE REAR OUTS IN AND\nPLUG IN HEADPHONES TOO.", ioStepDone},
	{"UNPLUG THE REAR OUTS. KEEP\nTHE HEADPHONES IN.", ioStepDone},
	{"UNPLUG EVERYTHING. TURN\nMAIN VOLUME UP AND DOWN.", ioStepDone},
	{"PLUG IN THE IPHONE, RECORD\n60 S. SHIFT+K3 ON GLOBAL: USB.", ioStepDone},
}

func (a *app) ioCheckStart() {
	if a.ioc.on {
		return
	}
	a.ioc = ioCheck{on: true, idx: -1, prevTour: a.tour, prevIdx: a.tourIdx, prevDone: a.tourDone}
	a.tour, a.tourIdx, a.tourDone = ioTour, 0, false
	a.log("IOCHECK_START steps=%d step_s=%d usb_level_db=%.1f", len(ioTour), int(ioStepTime.Seconds()), usbDb(a.char["usb_level"]))
	a.dirty = true
}

// ioTick: step timing and logging (the UI loop, while the check runs).
func (a *app) ioTick() {
	if !a.ioc.on {
		return
	}
	if a.tourIdx != a.ioc.idx && a.tourIdx < len(a.tour) {
		a.ioc.idx, a.ioc.stepAt = a.tourIdx, time.Now()
		a.log("IOCHECK_STEP %d/%d %q usb_level_db=%.1f", a.tourIdx+1, len(a.tour), a.tour[a.tourIdx].text, usbDb(a.char["usb_level"]))
		a.dirty = true
	}
	if a.tourIdx < len(a.tour) && a.tour[a.tourIdx].done(a) {
		a.tourIdx++ // one step at a time: the next pass starts its timer
	}
	if a.tourIdx >= len(a.tour) {
		a.log("IOCHECK_DONE")
		a.tour, a.tourIdx, a.tourDone = a.ioc.prevTour, a.ioc.prevIdx, a.ioc.prevDone
		a.ioc.on = false
		a.say("OUTPUT CHECK DONE  ·  SEND THE LOGS")
		a.dirty = true
	}
}

// ioLeft: seconds left in the step (the tour bar shows it).
func (a *app) ioLeft() string {
	left := ioStepTime - time.Since(a.ioc.stepAt)
	if left < 0 {
		left = 0
	}
	return fmt.Sprintf("NEXT IN %d S", int(left.Seconds()+0.5))
}

func usbDb(v float64) float64 { return -40 * (1 - v) }
