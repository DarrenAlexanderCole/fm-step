package main

// cutknobs.go (0.15.8): one knob layout wherever a sound is cut (TRIM and
// RTS on a pad), for the MPC's knobs, which stop at each end.
//
//	K1 START (IN)   the knob's travel is the view on screen: the marker goes
//	                where the knob points, picked up as the other knobs are
//	                (no jump). Zoom in and the same turn moves it finer.
//	K2 ZOOM         around the marker touched last, which stays put on
//	                screen (so its knob still holds it). SHIFT: SCROLL.
//	K3 END (OUT)    as K1.
//	SHIFT + K1 / K3 fine: a small step a click.
//	DATA            nudges the marker a pixel.
//
// Until 0.15.7 the markers moved a step a click: a knob at its end stop
// could take a marker no further (the sampler's TRIM ran out of knob).

import (
	"fmt"
	"math"
	"time"

	"fmstep/internal/controls"
)

// cutPick: knobPick for a value that can move under the knob (a marker as
// the view zooms or DATA nudges it): picked up as knobPick does, and let go
// again when the value has moved away from where the knob left it
func (a *app) cutPick(k, delta int, key string, n float64) (float64, bool) {
	p := &a.kp[k]
	prev := float64(a.lastCC[controls.CCK1+k]-delta) / 127
	if p.key == key && p.picked && math.Abs(prev-n) > 0.03 {
		p.picked = false
	}
	return a.knobPick(k, delta, key, n)
}

// cutShow: the pick-up on screen: knob k's value n, and the line (a marker's
// path across the wave) it moves along; no line: on the knob bar
func cutShow(k int, key string, n float64, line *markLine) {
	knobShow[k] = knobTarget{key, n, true}
	if line != nil {
		markAt[k] = *line
	}
}

// ---------------------------------------------------------------- TRIM

// trimZoomMin: the closest TRIM zooms: some 300 samples across the screen
func (a *app) trimZoomMin(i int) float64 {
	n := a.padTaken(i) * 48000
	if n <= 0 {
		return 0.002
	}
	return math.Max(1e-6, math.Min(0.5, 300/n))
}

func (a *app) trimKey(i int, what string) string { return fmt.Sprintf("trim%d:%s", i, what) }

// trimZoomN: the zoom as K2's 0..1 (0: the whole sound)
func (a *app) trimZoomN(i int) float64 {
	return math.Max(0, math.Min(1, math.Log(a.trimZoom())/math.Log(a.trimZoomMin(i))))
}

func (a *app) trimKnob(k, delta int) {
	i := a.padSel()
	s := a.pslot(i)
	z, v0 := a.trimZoom(), a.trimV0()
	mark := func(out bool) float64 {
		if out {
			return s.Out
		}
		return s.In
	}
	switch {
	case k == 1 && a.shift: // SCROLL
		a.util.shiftUsed = true
		if z >= 0.999 {
			return
		}
		if n, ok := a.cutPick(k, delta, a.trimKey(i, "scroll"), v0/(1-z)); ok {
			a.pui.pan, a.pui.panOn = n*(1-z), true
		}
	case k == 1: // ZOOM on the marker touched last, where it is on screen
		if n, ok := a.cutPick(k, delta, a.trimKey(i, "zoom"), a.trimZoomN(i)); ok {
			m := mark(a.pui.trimOut)
			f := (m - v0) / z
			if f < 0 || f > 1 {
				f = 0.5
			}
			nz := math.Min(1, math.Pow(a.trimZoomMin(i), n))
			a.pui.zoom, a.pui.pan, a.pui.panOn, a.pui.follow = nz, m-f*nz, true, false
		}
	case a.shift: // fine: a tenth of a pixel a click
		a.util.shiftUsed = true
		a.trimNudge(k == 2, float64(delta)*z/2880)
	default: // the marker where the knob points in the view
		out := k == 2
		m := mark(out)
		if m < v0 || m > v0+z { // off screen: the view comes to it first
			a.pui.pan, a.pui.panOn = m-z/2, true
			v0 = a.trimV0()
		}
		if n, ok := a.cutPick(k, delta, a.trimKey(i, map[bool]string{false: "in", true: "out"}[out]), (m-v0)/z); ok {
			a.pui.pan, a.pui.panOn = v0, z < 1 // the view holds still under the knob
			a.trimSet(out, v0+n*z)
		}
	}
}

// trimNudge: DATA / SHIFT + K1 K3: move IN or OUT by mv (0..1 of the pad);
// the view follows it
func (a *app) trimNudge(out bool, mv float64) {
	a.pui.panOn = false
	a.trimSet(out, map[bool]float64{false: a.pslot(a.padSel()).In, true: a.pslot(a.padSel()).Out}[out]+mv)
}

// trimSet: IN or OUT to v (0..1 of what the pad took), on a zero crossing
// with SNAP on
func (a *app) trimSet(out bool, v float64) {
	i := a.padSel()
	s := a.pslot(i)
	a.pui.trimOut, a.pui.trimSet = out, true
	a.pui.markAt = time.Now()
	taken := a.padTaken(i)
	if out {
		s.Out = math.Max(s.In+0.002, math.Min(1, v))
		if a.pui.snap && taken > 0 {
			s.Out = math.Max(s.In+0.002, math.Min(1, (wavZero(s.Path, s.Start+s.Out*taken)-s.Start)/taken))
		}
	} else {
		s.In = math.Max(0, math.Min(s.Out-0.002, v))
		if a.pui.snap && taken > 0 {
			s.In = math.Max(0, math.Min(s.Out-0.002, (wavZero(s.Path, s.Start+s.In*taken)-s.Start)/taken))
		}
	}
	a.padSend(i)
	a.padsChanged()
}

// ---------------------------------------------------------------- RTS on a pad

// prtsZoomTop: the closest RTS zoom: some 300 samples across the screen
func (a *app) prtsZoomTop() float64 {
	_, length, _ := a.prtsRegion()
	return math.Max(32, length*48000/300)
}

func (a *app) prtsZoomN() float64 {
	return math.Max(0, math.Min(1, math.Log(math.Max(1, a.in.prtsZoom))/math.Log(a.prtsZoomTop())))
}

// prtsAnchor: the marker K2 zooms on: the one grabbed, else the picked
// slice's start; ok false: no slices
func (a *app) prtsAnchor() (float64, bool) {
	if t, ok := a.prtsGrabT(); ok {
		return t, true
	}
	ms := a.prtsSorted()
	if k := a.prtsPickIdx(ms); k >= 0 {
		return ms[k].secs, true
	}
	return 0, false
}

func (a *app) prtsCutKnob(k, delta int) {
	_, length, _ := a.prtsRegion()
	src := a.in.prtsSrc
	switch {
	case k == 1 && a.shift: // SCROLL
		a.util.shiftUsed = true
		v0, v1 := a.prtsView()
		room := length - (v1 - v0)
		if room <= 1e-9 {
			return
		}
		if n, ok := a.cutPick(k, delta, fmt.Sprintf("prts%d:scroll", src), v0/room); ok {
			a.in.prtsPan, a.in.prtsPanOn, a.in.prtsFollow = n*room, true, false
		}
	case k == 1: // ZOOM on the marker touched last, where it is on screen
		if n, ok := a.cutPick(k, delta, fmt.Sprintf("prts%d:zoom", src), a.prtsZoomN()); ok {
			v0, v1 := a.prtsView()
			m, ok := a.prtsAnchor()
			f := (m - v0) / (v1 - v0)
			if !ok || f < 0 || f > 1 {
				m, f = (v0+v1)/2, 0.5
			}
			nz := math.Max(1, math.Pow(a.prtsZoomTop(), n))
			a.in.prtsZoom, a.in.prtsPan, a.in.prtsPanOn, a.in.prtsFollow = nz, m-f*length/nz, true, false
			a.dirty = true
		}
	case a.shift: // fine (0.11.4's knobs)
		a.prtsKnob(k, delta)
	default: // the grabbed marker where the knob points in the view
		grab := map[int]int{0: 1, 2: 2}[k]
		a.in.prtsGrab = grab
		t, ok := a.prtsGrabT()
		if !ok {
			a.say("NO SLICES YET  ·  TAP PADS WHILE IT PLAYS TO CUT IT")
			return
		}
		v0, v1 := a.prtsView()
		if t < v0 || t > v1 { // off screen: the view comes to it first
			a.in.prtsPanOn = false
			v0, v1 = a.prtsView()
		}
		a.in.prtsPan, a.in.prtsPanOn, a.in.prtsFollow = v0, a.in.prtsZoom > 1, false // the view holds still under the knob
		ms := a.prtsSorted()
		key := fmt.Sprintf("prts%d:%d:%d", src, grab, a.prtsPickIdx(ms))
		if n, ok := a.cutPick(k, delta, key, (t-v0)/(v1-v0)); ok {
			a.prtsMove(grab, v0+n*(v1-v0)-t)
		}
	}
}

// prtsFollowToggle: SHIFT + PUSH (was SHIFT + DATA, now SNAP): the view
// rides the playhead
func (a *app) prtsFollowToggle() {
	a.util.shiftUsed = true
	a.in.prtsFollow = !a.in.prtsFollow
	if a.in.prtsFollow {
		a.in.prtsPanOn, a.in.prtsGrab = false, 0
		a.in.prtsZoom = math.Max(4, a.in.prtsZoom)
		a.say("FOLLOW: THE VIEW RIDES THE PLAYHEAD  ·  SHIFT + PUSH: OFF")
	} else {
		a.say("FOLLOW OFF")
	}
	a.dirty = true
}
