package main

// cutstamp.go (0.15.5): an RTS tap cuts where the sound you HEARD was.
//
// Until 0.15.4 a tap took its time from the app's clock (since the sound
// started), which runs ahead of what you hear: the engine's output buffer
// (960 frames, 20 ms) and the wait for the voice to start. Cuts landed
// 20-40 ms after the hit, a different amount each tap, and the slices lost
// their attacks. Now a tap asks the engine (PSTAMP <tag> <slot>), which
// answers with where the sound is less what is still queued to be heard;
// the cut is made when the answer comes (a few ms). SNAP HIT (the default)
// then finds the hit you meant, up to 60 ms before the tap or 25 ms after,
// and cuts just ahead of its attack on a zero crossing.

import (
	"math"
	"os"
	"time"
)

const (
	outLatency = 960.0 / 48000 // the engine's output buffer (the clock's guess when no answer comes)
	stampWait  = 150 * time.Millisecond
	hitBack    = 0.060 // SNAP HIT looks this far before the tap (the buffer is already allowed for) ...
	hitAhead   = 0.025 // ... and this far after
)

type stampReq struct {
	tag   int
	slot  int  // the pad tapped
	input bool // RTS on SAMPLE IN (mark: which rtsMarks entry) or on a pad
	mark  int
	guess float64 // the app's clock, if the engine doesn't answer
	at    time.Time
}

// stampLive: a running engine answers PSTAMP (the tests' stand-in doesn't)
func (a *app) stampLive() bool { return a.dsp != nil && a.dsp.live }

// stampAsk: where the tap on slot heard the sound; done (cut) at the answer
func (a *app) stampAsk(r stampReq) {
	if !a.stampLive() {
		a.stampApply(r, r.guess)
		return
	}
	a.in.stampTag++
	r.tag, r.at = a.in.stampTag, time.Now()
	src := -1
	if r.input {
		r.guess -= outLatency
	} else {
		src = a.in.prtsSrc
		_, _, rate := a.prtsRegion()
		r.guess -= outLatency * rate // the pad's seconds go by at its speed
	}
	a.in.stamps = append(a.in.stamps, r)
	a.dsp.send("PSTAMP %d %d", r.tag, src)
}

// stampTick: answers in, cuts made, in the order tapped (a late answer holds
// the ones after it: each cut depends on the cuts before)
func (a *app) stampTick() {
	if len(a.in.stamps) == 0 || a.dsp == nil {
		return
	}
	d := &a.dsp.pads
	d.mu.Lock()
	got := d.stamps
	d.stamps = nil
	d.mu.Unlock()
	if a.in.stampGot == nil {
		a.in.stampGot = map[int]float64{}
	}
	for k, v := range got {
		a.in.stampGot[k] = v
	}
	for len(a.in.stamps) > 0 {
		r := a.in.stamps[0]
		secs, ok := a.in.stampGot[r.tag]
		switch {
		case ok && secs >= 0:
		case ok || time.Since(r.at) > stampWait: // not sounding, or no answer: the clock
			a.log("PSTAMP_GUESS tag=%d answered=%t", r.tag, ok)
			secs = r.guess
		default:
			return
		}
		delete(a.in.stampGot, r.tag)
		a.in.stamps = a.in.stamps[1:]
		a.stampApply(r, secs)
		a.paintPads()
		a.dirty = true
	}
}

func (a *app) stampApply(r stampReq, secs float64) {
	secs = math.Max(0, secs)
	if r.input {
		if r.mark >= 0 && r.mark < len(a.in.rtsMarks) {
			a.in.rtsMarks[r.mark].secs = rtsSnapTo(secs, a.rtsStep(a.in.rtsBpm))
		}
		return
	}
	a.prtsCutAt(r.slot, secs)
}

// wavHit (SNAP HIT): the hit a tap at t (seconds in the file) meant: the
// strongest attack from hitBack before t to hitAhead after it, and the cut
// just ahead of it, on a zero crossing. ok false: nothing there reads as a
// hit (a held note, silence), and the caller keeps t.
func wavHit(path string, t float64) (float64, bool) {
	f, err := os.Open(path)
	if err != nil {
		return t, false
	}
	defer f.Close()
	h, ok := readWavHdr(f)
	if !ok || h.rate <= 0 {
		return t, false
	}
	const hist = 0.040 // before the first candidate: the envelope settles
	r := h.rate
	a0 := max(0, int64((t-hitBack-hist)*r))
	a1 := int64((t + hitAhead + 0.003) * r)
	fb := int64(h.ch * h.bits / 8)
	if a1 <= a0 || fb <= 0 {
		return t, false
	}
	buf := make([]byte, (a1-a0)*fb)
	got, _ := f.ReadAt(buf, h.dataAt+a0*fb)
	n := got / int(fb)
	x := make([]float64, n)
	for i := range x {
		x[i] = h.sample(buf, i)
	}
	// a peak envelope, up at once and down over 30 ms: a low note's own swing
	// doesn't read as a hit (a short window's level rippled with each cycle)
	rel := math.Exp(-1 / (0.030 * r))
	env := make([]float64, n)
	e := 0.0
	for i, v := range x {
		e = math.Max(math.Abs(v), e*rel)
		env[i] = e
	}
	// a rise of 8 dB or more over the level 4 ms before (0.5 ms steps); of
	// those the loudest for its rise: a kick, not the small hat just before it
	hop := max(1, int(r/2000))
	back := 8 * hop
	best, bestScore := -1, math.Inf(-1)
	for i := back; i < n; i += hop {
		if at := float64(a0+int64(i)) / r; at < t-hitBack || at > t+hitAhead || env[i] < 0.0056 { // -45 dB
			continue
		}
		lv := 20 * math.Log10(env[i])
		rise := lv - 20*math.Log10(math.Max(env[i-back], 1e-6))
		if rise >= 8 && rise+lv > bestScore {
			best, bestScore = i, rise+lv
		}
	}
	if best < 0 {
		return t, false
	}
	// the attack: the first sample from there well over the level before it
	// (the biggest rise is often a few ms in: a low kick swells)
	thr := math.Max(0.004, 2*env[best-back])
	on := -1
	for i := max(1, best-back); i <= best; i++ {
		if math.Abs(x[i]) > thr {
			on = i
			break
		}
	}
	if on < 0 {
		return t, false
	}
	// a soft attack: back to where it rose out of what was there
	w := max(1, int(0.0005*r))
	for lim := max(w, on-int(0.003*r)); on > lim; on-- {
		m := 0.0
		for _, v := range x[on-w : on] {
			m = math.Max(m, math.Abs(v))
		}
		if m <= 1.2*env[best-back] {
			break
		}
	}
	// just ahead of it: the zero crossing before (1.5 ms at most), else 0.3 ms before
	cut := on - int(0.0003*r)
	for i := on; i > max(1, on-int(0.0015*r)); i-- {
		if (x[i-1] <= 0) != (x[i] <= 0) {
			cut = i
			break
		}
	}
	return float64(a0+int64(max(0, cut))) / r, true
}

// stampFlush: every tap still waiting is cut now (with its answer if it came,
// else the clock): an RTS take has ended and cuts it into slices
func (a *app) stampFlush() {
	for _, r := range a.in.stamps {
		secs, ok := a.in.stampGot[r.tag]
		if !ok || secs < 0 {
			secs = r.guess
		}
		delete(a.in.stampGot, r.tag)
		a.stampApply(r, secs)
	}
	a.in.stamps = nil
}
