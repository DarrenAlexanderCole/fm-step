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
//
// 0.11.3: the slice points stay with the pad (saved in the kit) until it is
// cut again: LEFT on TRIM shows them, DATA picks one, SHIFT + MIDDLE sends the
// picked slice to the next pad tapped (PAD BANK: another bank), SHIFT + RIGHT
// sends them all, in order, from pad 1 of the bank on screen; ERASE + pad
// empties that pad (its point stays, so the others keep their lengths).
// Tapping a pad starts a new cut, which replaces the points when it ends.
//
// 0.11.4: while it plays, the pad of the slice playing retriggers that slice
// (from its start) until another pad cuts a new one. With the slices kept, a
// pad holding one plays and picks it; K1 moves the picked slice's start and
// K3 its end, which is the next slice's start (they push and pull on each
// other) or, for the last slice, where it ends. K2 is SNAP.
//
// 0.11.5: one session, pad by pad. Pad 1 plays the sound from IN; the next
// pad tapped ends the slice playing and starts the next there; the end of
// the sound only stops it. A slice's pad plays from that slice to the end
// (pad 1 again: from the top, re-cut as you go). K1 / K3 work as it plays;
// DATA zooms; ERASE + LEFT clears; past pad 16 the next bank comes up.
//
// 0.11.7: a start point stays put: a slice's pad always plays from it (jam);
// only an empty pad cuts; ERASE + pad clears that slice; SEND copies the
// slice of the pad hit last.
//
// 0.11.8: K1 / K3 grab START / END; DATA moves the grabbed mark a pixel of
// the view a click, PUSH sets it. The zoom stays put (SHIFT + DATA: FOLLOW).
// The little pads show every sound on the bank, and a strip the banks.
//
// 0.15.7: the pad holding the sound is a pad like the others: tapped first,
// it is slice 1 (it was refused, and pad 2 took slice 1). While RTS is on it
// plays the whole sound; leaving, it takes its slice (prtsFold) and keeps
// the whole sound beside it (SliceSrc), which RTS on it plays again.

import (
	"fmt"
	"math"
	"sort"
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
	return math.Min(length, a.in.prtsBase+time.Since(a.in.prtsStart).Seconds()*rate)
}

// prtsEndT (0.11.4): where the last slice ends (seconds into the played part)
func (a *app) prtsEndT() float64 {
	_, length, _ := a.prtsRegion()
	if e := a.pslot(a.in.prtsSrc).SliceEnd; e > 0 && e < length && !a.in.prtsTake {
		return e
	}
	return length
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
	case a.in.prts && a.sq.eraseHeld: // 0.11.5: ERASE + LEFT: start over (the pads keep their sounds)
		a.in.prtsMarks, a.in.prtsSel, a.in.prtsSend = nil, 0, false
		a.pslot(a.in.prtsSrc).SliceEnd = 0
		a.prtsSave()
		a.say("SLICES CLEARED  ·  TAP A PAD: IT PLAYS FROM IN, SLICE 1 ON THAT PAD")
		a.log("PRTS_CLEAR src=%s", slotName(a.in.prtsSrc))
	case a.in.prts:
		if a.in.prtsMake {
			a.makeKeep()
		}
		a.prtsFold()
		a.in.prts, a.in.prtsMarks, a.in.prtsSend = false, nil, false
		a.say("RTS OFF  ·  ITS SLICES ARE KEPT  ·  LEFT: BACK TO THEM")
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
		a.prtsUnfold(i)
		s = a.pslot(i)
		a.in.prts, a.in.prtsTake, a.in.prtsSrc, a.in.prtsSend, a.in.prtsSel = true, false, i, false, 0
		a.in.prtsZoom, a.in.prtsCur, a.in.prtsGrab, a.in.prtsFollow = 1, -1, 0, false
		a.in.prtsMarks = nil
		for _, c := range s.Slices { // 0.11.3: its points from last time
			a.in.prtsMarks = append(a.in.prtsMarks, rtsMark{c.T, c.Slot})
		}
		if len(a.in.prtsMarks) > 0 {
			a.say(fmt.Sprintf("RTS ON %s  ·  %d SLICES KEPT  ·  A SLICE'S PAD PLAYS FROM IT  ·  AN EMPTY PAD CUTS  ·  ERASE + PAD: CLEAR IT", s.Name, len(a.in.prtsMarks)))
		} else {
			a.say(fmt.Sprintf("RTS ON %s  ·  THE PAD YOU TAP FIRST IS SLICE 1, FROM IN  ·  EMPTY PADS: CUT WHERE YOU TAP  ·  STOP: STOP IT", s.Name))
		}
	}
	a.paintPads()
	a.dirty = true
}

// prtsPad: a pad tapped in RTS on a pad (0.11.5: a session that stays open;
// 0.11.7: a start point stays put). A pad holding a slice always plays the
// sound from that slice on, to the end, playing or not: hit it again to
// retrigger, jump between slices to jam. While it plays, a pad with no slice
// cuts a new one there. A slice's start only moves with K1, or by ERASE +
// its pad (the point goes) and cutting it again.
func (a *app) prtsPad(idx int) {
	slot := a.slotIdx(idx)
	switch {
	case a.sq.eraseHeld: // 0.11.7: ERASE + pad: its slice point goes, and its sound
		a.prtsErase(slot)
		return
	case a.in.prtsSend: // 0.11.7: a copy of the picked slice goes here (the map stays)
		a.in.prtsSend = false
		ms := a.prtsSorted()
		k := a.prtsPickIdx(ms)
		switch {
		case slot == a.in.prtsSrc:
			a.say("THAT PAD HOLDS THE SOUND BEING CUT  ·  PICK ANOTHER")
		case k < 0:
			a.say("NO SLICE PICKED  ·  HIT A SLICE'S PAD FIRST")
		case ms[k].slot == slot:
			a.say(fmt.Sprintf("SLICE %d IS ALREADY ON %s", k+1, slotName(slot)))
		default:
			a.prtsAssign(k, slot)
			a.say(fmt.Sprintf("SLICE %d (%s) COPIED TO %s", k+1, padName(ms[k].slot), slotName(slot)))
			a.log("PRTS_SEND src=%s slice=%d from=%s to=%s at=%.3f", slotName(a.in.prtsSrc), k+1, slotName(ms[k].slot), slotName(slot), ms[k].secs)
			a.in.rtsFlash, a.in.rtsFlashAt = slot, time.Now()
		}
		a.paintPads()
		a.dirty = true
		return
	}
	ms := a.prtsOrder()
	k := -1
	for i, m := range ms {
		if m.slot == slot {
			k = i
		}
	}
	switch {
	case k >= 0: // its slice, from its start (again)
		a.prtsPlayFrom(k)
	case a.in.prtsTake: // a pad with no slice: a new one starts here
		a.prtsCut(slot)
	case len(ms) == 0 || ms[0].secs > 0.01: // the start has no slice: this pad gets it
		a.in.prtsMarks = append(a.in.prtsMarks, rtsMark{0, slot})
		if len(ms) == 0 {
			a.pslot(a.in.prtsSrc).SliceEnd = 0
		}
		a.prtsPlayFrom(0)
	default:
		j := -1 // 0.11.6: a slice left with no pad takes this one
		for i, m := range ms {
			if m.slot < 0 {
				j = i
				break
			}
		}
		if j < 0 {
			a.say(fmt.Sprintf("%s HAS NO SLICE  ·  PLAY A SLICE'S PAD AND TAP THIS ONE WHILE IT PLAYS TO CUT ONE", padName(slot)))
			return
		}
		a.in.prtsMarks[j].slot = slot
		a.prtsPlayFrom(j)
	}
	a.in.rtsFlash, a.in.rtsFlashAt = slot, time.Now()
	a.paintPads()
	a.dirty = true
}

// prtsErase (0.11.7): ERASE + pad: the pad empties and its slice point goes
// (the slice before it runs on to the next point); the pad can then be cut
// again. Playing or not.
func (a *app) prtsErase(slot int) {
	var out []rtsMark
	gone := -1
	for i, m := range a.prtsOrder() {
		if m.slot == slot {
			gone = i
			continue
		}
		out = append(out, m)
	}
	a.in.prtsMarks = out
	if a.in.prtsTake && a.in.prtsCur == slot { // the slice playing goes: the one before plays on
		a.in.prtsCur = -1
		now := a.prtsNow()
		for _, m := range out {
			if m.secs <= now {
				a.in.prtsCur = m.slot
			}
		}
	}
	if !a.pslot(slot).empty() && slot != a.in.prtsSrc { // 0.15.7: the source's point goes, not its sound
		a.padClear(slot)
	}
	if !a.in.prtsTake {
		a.prtsSave()
	}
	if gone >= 0 {
		a.say(fmt.Sprintf("%s ERASED  ·  ITS START POINT IS GONE  ·  TAP IT WHILE THE SOUND PLAYS TO CUT IT AGAIN", padName(slot)))
		a.log("PRTS_ERASE src=%s pad=%s slice=%d", slotName(a.in.prtsSrc), slotName(slot), gone+1)
	} else {
		a.say(padName(slot) + " EMPTIED")
	}
	a.paintPads()
	a.dirty = true
}

// prtsPickIdx (0.11.7): the picked slice in ms: the one on the pad hit last
// (it follows the pad, however the points move), else the one SHIFT + DATA
// picked
func (a *app) prtsPickIdx(ms []rtsMark) int {
	if len(ms) == 0 {
		return -1
	}
	if a.in.prtsCur >= 0 {
		for i, m := range ms {
			if m.slot == a.in.prtsCur {
				return i
			}
		}
	}
	return max(0, min(len(ms)-1, a.in.prtsSel))
}

// prtsOrder: the points as they stand, in time order (nothing dropped)
func (a *app) prtsOrder() []rtsMark {
	ms := append([]rtsMark(nil), a.in.prtsMarks...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].secs < ms[j].secs })
	a.in.prtsMarks = ms
	return ms
}

// prtsPlayFrom (0.11.5): the sound plays from slice k's start. 0.15.6: to
// its end only, the next slice's start (it played on to the end of the
// sound); the last slice to the end, or where K3 brought its END in. An
// empty pad tapped as it plays still cuts it in two.
func (a *app) prtsPlayFrom(k int) {
	ms := a.prtsOrder()
	if k < 0 || k >= len(ms) {
		return
	}
	m := ms[k]
	_, end, _ := a.prtsRegion()
	if e := a.pslot(a.in.prtsSrc).SliceEnd; e > m.secs && e < end { // the last slice's END (prtsEndT skips it mid-pass)
		end = e
	}
	if k+1 < len(ms) {
		end = ms[k+1].secs
	}
	was := a.in.prtsTake
	a.in.prtsTake, a.in.prtsStart, a.in.prtsBase, a.in.prtsPlayEnd = true, time.Now(), m.secs, end
	a.in.prtsCur, a.in.prtsSel = m.slot, k
	if a.dsp != nil {
		if _, length, _ := a.prtsRegion(); end < length-0.001 {
			a.dsp.send("PN %d 1 %.4f %.4f", a.in.prtsSrc, m.secs, end)
		} else if m.secs > 0 {
			a.dsp.send("PN %d 1 %.4f", a.in.prtsSrc, m.secs)
		} else {
			a.dsp.send("PN %d 1", a.in.prtsSrc)
		}
	}
	if !was {
		a.log("PRTS_START src=%s from=%s slice=%d snap=%s bpm=%.2f", slotName(a.in.prtsSrc), slotName(m.slot), k+1, rtsSnaps[a.rtsSnapIdx()].name, a.prtsBpm())
	}
	a.say(fmt.Sprintf("SLICE %d  ·  %s  ·  FROM %s  ·  AN EMPTY PAD: CUT THERE  ·  K1 START  ·  K3 END", k+1, padName(m.slot), fmtSecs(m.secs)))
}

// prtsSnapCut (0.11.6): where a tap at now cuts with SNAP step. Never ahead
// of the sound (a cut ahead blocked every tap after it: the 3 Dec freeze,
// 1 BAR snap put slice 2 at 2.25 s with the sound at 1.5 s) and never onto
// the slice playing: the nearest grid point if it is only a little ahead
// (150 ms at most, a quarter of the step for fine snaps), else the one just
// behind, else exactly where you tapped.
func prtsSnapCut(now, curT, step float64) float64 {
	if step <= 0 {
		return now
	}
	if t := rtsSnapTo(now, step); t <= now+math.Min(0.15, step/4) && t > curT+0.01 {
		return t
	}
	if t := math.Floor(now/step) * step; t > curT+0.01 {
		return t
	}
	return now
}

// prtsCut (0.11.5; 0.11.7 insert only): a new slice on slot from where the
// sound is now. The points already set stay where they are. 0.15.5: where
// you heard it: the engine says (cutstamp.go) and prtsCutAt cuts there.
func (a *app) prtsCut(slot int) {
	a.stampAsk(stampReq{slot: slot, guess: a.prtsNow()})
}

// prtsCutAt: the cut of a tap that heard the sound at now (seconds into the
// played part); SNAP HIT moves it onto the hit it meant
func (a *app) prtsCutAt(slot int, now float64) {
	from, length, _ := a.prtsRegion()
	ms := a.prtsOrder()
	curT := -1.0 // the point the sound has passed last
	for _, m := range ms {
		if m.secs <= now+1e-9 {
			curT = m.secs
		}
	}
	t := prtsSnapCut(now, curT, a.rtsStep(a.prtsBpm()))
	if a.snapHit() {
		if h, ok := wavHit(a.pslot(a.in.prtsSrc).Path, from+now); ok && h-from > curT+0.01 {
			t = h - from
		}
	}
	if t >= length-0.01 {
		a.say("THE SOUND HAS ENDED  ·  HIT A SLICE'S PAD TO PLAY IT AGAIN")
		return
	}
	for _, m := range ms {
		if math.Abs(m.secs-t) < 0.01 {
			a.say(fmt.Sprintf("%s  ·  A SLICE STARTS THERE ALREADY (%s)  ·  TAP A LITTLE LATER", padName(slot), padName(m.slot)))
			return
		}
	}
	out := append(ms, rtsMark{t, slot})
	sort.SliceStable(out, func(i, j int) bool { return out[i].secs < out[j].secs })
	a.in.prtsMarks = out
	a.in.prtsCur = slot
	for i, m := range out {
		if m.slot == slot {
			a.in.prtsSel = i
		}
	}
	if src := a.pslot(a.in.prtsSrc); src.SliceEnd > 0 && t >= src.SliceEnd-0.01 {
		src.SliceEnd = 0
	}
	a.say(fmt.Sprintf("%s  ·  SLICE %d AT %s  ·  ITS PAD PLAYS IT FROM THERE NOW", padName(slot), a.in.prtsSel+1, fmtSecs(t)))
	// past pad 16, on into the next bank (the pads under your fingers follow)
	if slot%16 == 15 && slotBank(slot) == a.pads.bank && a.pads.bank < 7 {
		a.setPadBank(a.pads.bank + 1)
		a.say(fmt.Sprintf("%s  ·  SLICE %d AT %s  ·  ON TO BANK %s", padName(slot), a.in.prtsSel+1, fmtSecs(t), bankName(a.pads.bank)))
	}
}

// prtsTick: the sound has reached OUT: it stops (the slices stay, and so
// does the view: a slice's pad plays it again)
func (a *app) prtsTick() {
	if a.in.prtsEdit && !a.in.prtsTake && time.Since(a.in.prtsEditAt) > 200*time.Millisecond { // 0.11.4: K1 / K3 settled
		a.in.prtsEdit = false
		for k, m := range a.prtsSorted() {
			if m.slot >= 0 {
				a.prtsAssign(k, m.slot)
			}
		}
		a.prtsSave()
	}
	if !a.in.prtsTake || len(a.in.stamps) > 0 { // 0.15.5: the last taps' cuts first
		return
	}
	_, length, rate := a.prtsRegion()
	if end := a.in.prtsPlayEnd; end > 0 && end < length { // 0.15.6: the slice playing has ended
		length = end
	}
	if a.in.prtsBase+time.Since(a.in.prtsStart).Seconds()*rate >= length+0.02 {
		a.prtsDone()
	}
}

// prtsSorted: the points in time order, one per moment and per pad (a pad
// hit twice keeps its last; a point under 10 ms from the next is dropped)
func (a *app) prtsSorted() []rtsMark {
	length := a.prtsEndT()
	ms := append([]rtsMark(nil), a.in.prtsMarks...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].secs < ms[j].secs })
	var out []rtsMark
	for k, m := range ms {
		end := length
		if k+1 < len(ms) {
			end = ms[k+1].secs
		}
		if m.secs >= length || end-m.secs < 0.01 {
			continue
		}
		out = append(out, m)
	}
	last := map[int]int{}
	for k, m := range out {
		if m.slot >= 0 {
			if j, ok := last[m.slot]; ok {
				out[j].slot = -1
			}
			last[m.slot] = k
		}
	}
	return out
}

// prtsSlice: where slice k (of prtsSorted) is in the source's file (seconds)
func (a *app) prtsSlice(k int) (st, length float64, ok bool) {
	from, _, _ := a.prtsRegion()
	ms := a.prtsSorted()
	if k < 0 || k >= len(ms) {
		return 0, 0, false
	}
	end := a.prtsEndT()
	if k+1 < len(ms) {
		end = ms[k+1].secs
	}
	st = from + ms[k].secs
	if ms[k].secs > 0 { // on a zero crossing, so the slice doesn't click
		if z := wavZero(a.pslot(a.in.prtsSrc).Path, st); math.Abs(z-st) < 0.01 {
			st = z
		}
	}
	return st, from + end - st, true
}

// prtsAssign: slice k (of prtsSorted) onto slot (the source's own slice: prtsFold)
func (a *app) prtsAssign(k, slot int) {
	src := *a.pslot(a.in.prtsSrc)
	st, ln, ok := a.prtsSlice(k)
	if !ok || slot < 0 || slot >= padSlots || slot == a.in.prtsSrc {
		return
	}
	if d := a.pslot(slot); d.Path == src.Path && math.Abs(d.Start-st) < 1e-4 && math.Abs(d.Len-ln) < 1e-4 {
		return // 0.11.4: already that slice
	}
	a.padAssign(slot, src.Path, st, ln)
	s := a.pslot(slot)
	s.Pitch, s.Fine = src.Pitch, src.Fine // it sounds as it did while you cut it
	if src.Group > 0 {                    // 0.16.0: and cuts the others as the sound's pad does (CHOP: MUTE GROUP 1)
		s.Group = src.Group
	}
	a.padSend(slot)
}

// prtsSave: the points onto the source pad (kept in the kit)
func (a *app) prtsSave() {
	ms := a.prtsSorted()
	cuts := make([]padCut, len(ms))
	for k, m := range ms {
		cuts[k] = padCut{m.secs, m.slot}
	}
	a.pslot(a.in.prtsSrc).Slices = cuts
	a.in.prtsMarks = ms
	a.in.prtsSel = max(0, a.prtsPickIdx(ms))
	a.padsChanged()
}

// prtsSendAll (0.11.3; 0.11.7 copies): SHIFT + right: a copy of every slice,
// in order, from pad 1 of the bank on screen (on into the next banks past
// 16). The slices' own pads keep them; the pad being cut, and pads that hold
// another slice, are skipped so nothing of the map is written over.
func (a *app) prtsSendAll() {
	ms := a.prtsSorted()
	if len(ms) == 0 {
		a.say("NO SLICES YET  ·  TAP PADS WHILE IT PLAYS TO CUT IT")
		return
	}
	owner := map[int]int{}
	for k, m := range ms {
		if m.slot >= 0 {
			owner[m.slot] = k
		}
	}
	t := a.sampleTrack()
	p := a.pads.bank * 16
	n := 0
	for k := range ms {
		for p < trackPads {
			sl := trackSlot(t, p)
			if o, ok := owner[sl]; (!ok && sl != a.in.prtsSrc) || (ok && o == k) { // the source only with its own slice
				break
			}
			p++
		}
		if p >= trackPads {
			break
		}
		a.prtsAssign(k, trackSlot(t, p))
		p++
		n++
	}
	a.say(fmt.Sprintf("%d SLICES COPIED TO TRACK %d FROM BANK %s PAD 1", n, t+1, bankName(a.pads.bank)))
	a.log("PRTS_SEND_ALL src=%s slices=%d from=%s", slotName(a.in.prtsSrc), n, slotName(bankSlot(t, a.pads.bank, 0)))
	a.paintPads()
	a.dirty = true
}

// prtsShiftButton (0.11.3): SHIFT + middle: send the picked slice (to the
// next pad tapped); SHIFT + right: send them all
func (a *app) prtsShiftButton(b int) {
	a.util.shiftUsed = true
	switch b {
	case 1:
		if len(a.prtsSorted()) == 0 {
			a.say("NO SLICES YET  ·  TAP PADS WHILE IT PLAYS TO CUT IT")
			return
		}
		a.in.prtsSend = !a.in.prtsSend
		if a.in.prtsSend {
			ms := a.prtsSorted()
			k := a.prtsPickIdx(ms)
			a.say(fmt.Sprintf("SEND SLICE %d (%s)  ·  HIT THE PAD IT GOES TO  ·  PAD BANK: ANOTHER BANK", k+1, padName(ms[k].slot)))
		} else {
			a.say("SEND OFF")
		}
	case 2:
		a.prtsSendAll()
	}
	a.dirty = true
}

// prtsData (0.11.5; 0.11.8): with a mark grabbed (K1 / K3), DATA moves it a
// pixel of the view a click and SHIFT + DATA zooms on it; else DATA zooms, the view
// staying on the picked slice, and SHIFT + DATA zooms riding the playhead
// (FOLLOW)
func (a *app) prtsData(d int) {
	if a.in.prtsGrab != 0 && !a.shift {
		v0, v1 := a.prtsView()
		a.prtsMove(a.in.prtsGrab, float64(d)*(v1-v0)/284)
		return
	}
	if a.shift { // 0.15.8: SHIFT + DATA: SNAP (K2 zooms now; FOLLOW is SHIFT + PUSH)
		a.util.shiftUsed = true
		a.rtsSnapKnob(d * 6)
		return
	}
	follow := a.in.prtsFollow
	z := a.in.prtsZoom
	if z < 1 {
		z = 1
	}
	pv0, pv1 := a.prtsView() // 0.12.9: a moved view zooms around its middle
	if d > 0 {
		z = math.Min(a.prtsZoomTop(), z*2)
	} else {
		z = math.Max(1, z/2)
	}
	a.in.prtsZoom, a.in.prtsFollow = z, follow
	if a.in.prtsPanOn {
		_, length, _ := a.prtsRegion()
		a.in.prtsPan = (pv0+pv1)/2 - length/z/2
	}
	a.say(fmt.Sprintf("ZOOM %.0fx%s", z, map[bool]string{true: "  ·  FOLLOW: THE VIEW RIDES THE PLAYHEAD", false: ""}[follow]))
	a.dirty = true
}

// prtsView (0.11.5): the stretch of the sound on screen (seconds into the
// played part), from the zoom
func (a *app) prtsView() (t0, t1 float64) {
	_, length, _ := a.prtsRegion()
	z := math.Max(1, a.in.prtsZoom)
	span := length / z
	if z <= 1 || length <= 0 {
		return 0, length
	}
	if a.in.prtsPanOn { // 0.12.9: where K2 moved it
		t0 = math.Max(0, math.Min(length-span, a.in.prtsPan))
		return t0, t0 + span
	}
	var c float64
	ms := a.prtsOrder()
	gt, grabbed := a.prtsGrabT()
	switch {
	case grabbed: // 0.11.8: on the mark being moved
		c = gt
	case a.in.prtsTake && a.in.prtsFollow:
		c = a.prtsNow()
	case len(ms) > 0:
		k := a.prtsPickIdx(ms)
		e := a.prtsEndT()
		if k+1 < len(ms) {
			e = ms[k+1].secs
		}
		c = (ms[k].secs + e) / 2
		if e-ms[k].secs > span { // a long slice: its start on screen
			c = ms[k].secs + span*0.4
		}
	}
	t0 = math.Max(0, math.Min(length-span, c-span/2))
	return t0, t0 + span
}

// prtsPick (0.11.3; 0.11.5 SHIFT + DATA): pick a slice (it plays)
func (a *app) prtsPick(d int) {
	if a.in.prtsTake {
		return
	}
	ms := a.prtsSorted()
	if len(ms) == 0 {
		return
	}
	a.in.prtsSel = max(0, min(len(ms)-1, a.prtsPickIdx(ms)+d))
	m := ms[a.in.prtsSel]
	a.in.prtsCur = m.slot // 0.11.7: the pick is that slice's pad
	on := "ON NO PAD"
	if m.slot >= 0 {
		on = "ON " + slotName(m.slot)
		switch {
		case a.dsp == nil || a.pslot(m.slot).empty():
		case m.slot == a.in.prtsSrc: // 0.15.7: the source's own slice, out of the whole sound
			end := a.prtsEndT()
			if a.in.prtsSel+1 < len(ms) {
				end = ms[a.in.prtsSel+1].secs
			}
			a.dsp.send("PN %d 0.8 %.4f %.4f", m.slot, m.secs, end)
		default:
			a.dsp.send("PN %d 0.8", m.slot)
		}
	}
	a.say(fmt.Sprintf("SLICE %d OF %d  ·  AT %s  ·  %s  ·  SHIFT + MIDDLE: SEND", a.in.prtsSel+1, len(ms), fmtSecs(m.secs), on))
	a.dirty = true
}

// prtsDone: cut the slices onto the pads, and keep the points on the source
func (a *app) prtsDone() {
	if !a.in.prtsTake {
		return
	}
	a.in.prtsTake = false
	if a.dsp != nil {
		a.dsp.send("PO %d", a.in.prtsSrc)
		a.dsp.send("PX") // the sound stops here (a one shot or a latched loop would play on)
	}
	ms := a.prtsSorted()
	a.in.prtsMarks = ms
	n := 0
	banks := map[int]bool{}
	for k, m := range ms {
		if m.slot >= 0 {
			a.prtsAssign(k, m.slot)
			banks[slotBank(m.slot)] = true
			n++
		}
	}
	a.prtsSave()
	src := a.pslot(a.in.prtsSrc)
	_, length, _ := a.prtsRegion()
	a.log("PRTS_DONE src=%s slices=%d banks=%d track=%d secs=%.2f", slotName(a.in.prtsSrc), n, len(banks), a.sampleTrack()+1, length)
	a.say(fmt.Sprintf("STOPPED  ·  %s IN %d SLICES ON TRACK %d%s  ·  A SLICE'S PAD PLAYS FROM IT AGAIN", src.Name, n, a.sampleTrack()+1,
		map[bool]string{true: fmt.Sprintf(", %d BANKS", len(banks)), false: ""}[len(banks) > 1]))
	a.paintPads()
	a.dirty = true
}

// prtsFold (0.15.7): RTS ends: the pad that holds the sound takes its own
// slice (pad 1 is slice 1 when it was tapped first), and keeps the whole
// sound beside it for RTS on it again
func (a *app) prtsFold() {
	src := a.in.prtsSrc
	k := -1
	for i, m := range a.prtsSorted() {
		if m.slot == src {
			k = i
		}
	}
	st, ln, ok := a.prtsSlice(k)
	s := a.pslot(src)
	if !ok || s.empty() {
		return
	}
	whole := padSource{s.Start, s.Len, s.In, s.Out}
	if s.SliceSrc != nil {
		whole = *s.SliceSrc
	}
	cuts, end := s.Slices, s.SliceEnd
	a.padAssign(src, s.Path, st, ln)
	s = a.pslot(src)
	s.Slices, s.SliceEnd, s.SliceSrc = cuts, end, &whole
	a.padSend(src)
	a.log("PRTS_FOLD src=%s slice=%d start=%.3f len=%.3f", slotName(src), k+1, st, ln)
}

// prtsUnfold (0.15.7): RTS on a pad holding its own slice: the whole sound
// it was cut from goes back on it (its slices are kept)
func (a *app) prtsUnfold(i int) {
	s := a.pslot(i)
	if s.SliceSrc == nil {
		return
	}
	w, cuts, end := *s.SliceSrc, s.Slices, s.SliceEnd
	a.padAssign(i, s.Path, w.Start, w.Len)
	s = a.pslot(i)
	s.In, s.Out, s.Slices, s.SliceEnd = w.In, w.Out, cuts, end
	a.padSend(i)
	a.log("PRTS_UNFOLD src=%s start=%.3f len=%.3f", slotName(i), w.Start, w.Len)
}

// prtsEnd: leaving (the sampler, the page): a running one is cut, an armed one disarmed
func (a *app) prtsEnd() {
	if a.in.prtsTake {
		a.prtsDone()
	}
	if a.in.prts {
		if a.in.prtsMake || a.in.prtsEdit { // 0.16.0: slices not yet on their pads
			a.in.prtsEditAt = time.Now().Add(-time.Second)
			a.in.prtsTake = false
			a.prtsTick()
			a.in.prtsMake = false
		}
		a.prtsFold()
	}
	a.in.prts, a.in.prtsMarks, a.in.prtsSend, a.in.prtsGrab = false, nil, false, 0
}

// drawPadRTS: the source pad's sound with the cuts on it, the beats under it
// and the bank's 16 pads (lit where a slice has landed)
func (a *app) drawPadRTS(c *gfx.Canvas) {
	a.prtsTick()
	src := a.in.prtsSrc
	s := a.pslot(src)
	col := tcol(a.sampleTrack())
	lg, on := [3]string{"RTS", "MAKE", ""}, 0
	if a.in.prtsMake {
		on = 1
	}
	if a.shift { // 0.11.3 (0.11.7: while it plays too)
		lg = [3]string{"RTS", "SEND", "SEND ALL"}
	}
	if a.in.prtsSend {
		lg[1], on = "SEND", 1
	}
	btnLegend(c, lg, on)
	w := c.Text(10, 46, "RTS", gfx.Big, uRed, gfx.Left|gfx.Mid)
	c.Text(10+w+8, 47, fmt.Sprintf("%s (%s)  ·  ONTO TRACK %d BANK %s", s.Name, padName(src), a.sampleTrack()+1, bankName(a.pads.bank)), gfx.Small, uDim, gfx.Left|gfx.Mid)
	_, length, _ := a.prtsRegion()
	const x0, y0, ww, hh = 8.0, 58.0, 304.0, 74.0
	glass(c, x0, y0, ww, hh, 10, 0x9AA0A6)
	gx0, gx1 := x0+10, x0+ww-10
	ym := y0 + hh/2 - 4
	v0, v1 := a.prtsView() // 0.11.5: DATA zooms
	cols := int(gx1 - gx0)
	if length > 0 && v1 > v0 {
		a.prtsDrawWave(c, gx0, gx1, ym, 27, v0, v1, cols, col)
	}
	X := func(t float64) float64 {
		if v1 <= v0 {
			return gx0
		}
		return gx0 + (gx1-gx0)*math.Max(0, math.Min(1, (t-v0)/(v1-v0)))
	}
	in := func(t float64) bool { return t >= v0-1e-9 && t <= v1+1e-9 }
	bpm := a.prtsBpm()
	rtsGrid(c, gx0, gx1, y0+hh-9, v0, v1, bpm, a.rtsStep(bpm))
	if z := a.in.prtsZoom; z > 1 {
		c.Text(gx1, y0+10, fmt.Sprintf("%.0fx", z), gfx.Small, uDim, gfx.Right|gfx.Mid)
		// where the view sits in the whole sound
		c.Rect(gx0, y0+hh-4, gx1-gx0, 1.5, uFaint, 0.5)
		c.Rect(gx0+(gx1-gx0)*v0/length, y0+hh-4.5, math.Max(2, (gx1-gx0)*(v1-v0)/length), 2.5, uText, 0.8)
	}
	marks := a.prtsSorted()
	if a.in.prtsTake {
		marks = a.prtsOrder()
	}
	selK := a.prtsPickIdx(marks) // 0.11.7: the slice of the pad hit last
	for k, m := range marks {
		sel := k == selK
		if sel { // the slice picked (or playing)
			end := a.prtsEndT()
			if k+1 < len(marks) {
				end = marks[k+1].secs
			}
			if a.in.prtsTake {
				end = math.Max(m.secs, math.Min(end, a.prtsNow()))
				if k+1 < len(marks) && a.prtsNow() > marks[k+1].secs {
					end = a.prtsNow() // it has played on past the next point
				}
			}
			c.Rect(X(m.secs), y0+6, X(end)-X(m.secs), hh-20, shLime, 0.12)
		}
		if !in(m.secs) {
			continue
		}
		x := X(m.secs)
		mc, lab := uint32(uFaint), "-"
		if m.slot >= 0 {
			mc, lab = tcol(slotBank(m.slot)), fmt.Sprintf("%s%d", bankName(slotBank(m.slot)), m.slot%16+1)
		}
		c.Line(x, y0+6, x, y0+hh-14, map[bool]float64{true: 2.2, false: 1.4}[sel], mc, 1)
		if len(marks) <= 24 || k%2 == 0 || sel {
			c.Text(x+2, y0+10, lab, gfx.Small, mc, gfx.Left|gfx.Mid)
		}
	}
	if gt, ok := a.prtsGrabT(); ok && in(gt) { // 0.11.8: the mark DATA moves
		gc := knobCols[map[int]int{1: 0, 2: 2}[a.in.prtsGrab]]
		x := X(gt)
		c.Line(x, y0+4, x, y0+hh-12, 2.6, gc, 1)
		c.Rect(x-3, y0+3, 6, 4, gc, 1)
		lab := map[int]string{1: "START", 2: "END"}[a.in.prtsGrab]
		if x > gx1-40 {
			c.Text(x-4, y0+hh-20, lab, gfx.Small, gc, gfx.Right|gfx.Mid)
		} else {
			c.Text(x+4, y0+hh-20, lab, gfx.Small, gc, gfx.Left|gfx.Mid)
		}
	}
	if a.in.prtsFollow && a.in.prtsZoom > 1 {
		c.Text(gx0, y0+hh-4, "FOLLOW", gfx.Small, uRed, gfx.Left|gfx.Mid)
	}
	if e := a.prtsEndT(); !a.in.prtsTake && e < length-1e-6 { // 0.11.4: where the last slice ends
		c.Line(X(e), y0+6, X(e), y0+hh-14, 1.4, knobCols[2], 0.9)
		c.Rect(X(e), y0+6, X(length)-X(e), hh-20, uBG, 0.45)
	}
	now := a.prtsNow()
	if a.in.prtsTake {
		if in(now) {
			x := X(now)
			c.Line(x, y0+6, x, y0+hh-14, 1.6, uRed, 1)
		}
		a.animate(time.Now().Add(30 * time.Millisecond))
	}
	// the bank's pads (0.11.8: every sound shows, so you see what a cut
	// would replace; this sound's slices bright, others dim)
	have := map[int]bool{}
	for _, m := range a.in.prtsMarks {
		have[m.slot] = true
	}
	t := a.sampleTrack()
	const px0, py0, cell = 18.0, 140.0, 8.0
	for p := 0; p < 16; p++ {
		x := px0 + float64(p%4)*(cell+1)
		y := py0 + float64(3-p/4)*(cell+1)
		slot := a.slotIdx(p)
		switch {
		case slot == a.in.rtsFlash && time.Since(a.in.rtsFlashAt) < 150*time.Millisecond:
			c.RoundRect(x, y, cell, cell, 2, uText, 1)
		case a.in.prtsTake && slot == a.in.prtsCur: // 0.11.5: the slice playing
			c.RoundRect(x, y, cell, cell, 2, shLime, 1)
		case slot == a.in.prtsSrc && !have[slot]:
			c.RoundRect(x, y, cell, cell, 2, uRed, 0.7)
		case have[slot]:
			c.RoundRect(x, y, cell, cell, 2, col, 1)
		case !a.pslot(slot).empty():
			c.RoundRect(x, y, cell, cell, 2, col, 0.3)
			c.RoundRectLine(x, y, cell, cell, 2, 0.8, col, 0.7)
		default:
			c.RoundRectLine(x, y, cell, cell, 2, 0.8, col, 0.3)
		}
	}
	// the track's banks: lit where they hold sounds, the one on the pads framed
	for b := 0; b < 8; b++ {
		bx := px0 + 4*(cell+1) + 5 + float64(b%2)*10
		by := py0 + float64(b/2)*9
		n := 0
		for p := 0; p < 16; p++ {
			if !a.pads.s[bankSlot(t, b, p)].empty() {
				n++
			}
		}
		if n > 0 {
			c.RoundRect(bx, by, 8, 8, 2, tcol(b), 0.25+0.75*float64(n)/16)
		} else {
			c.RoundRectLine(bx, by, 8, 8, 2, 0.6, uDim, 0.4)
		}
		if b == a.pads.bank {
			c.RoundRectLine(bx-1, by-1, 10, 10, 2, 1.2, uText, 1)
		}
	}
	c.Text(px0+4*(cell+1)+15, py0+40, bankName(a.pads.bank), gfx.Small, uText, gfx.Center|gfx.Mid)
	msg := "PAD 1 STARTS IT"
	if n := len(marks); n > 0 && !a.in.prtsTake {
		msg = fmt.Sprintf("%d SLICES  ·  SLICE %d PICKED  ·  ITS PAD PLAYS FROM IT", n, selK+1)
		if a.in.prtsSend {
			msg = fmt.Sprintf("SLICE %d: HIT THE PAD IT GOES TO", selK+1)
		}
	}
	if a.in.prtsTake {
		msg = fmt.Sprintf("SLICE %d OF %d  ·  %s OF %s  ·  EMPTY PAD: CUT", selK+1, len(marks), fmtSecs(now), fmtSecs(length))
	}
	c.Text(198, 154, msg, gfx.Small, uDim, gfx.Center|gfx.Mid)
	sn := rtsSnaps[a.rtsSnapIdx()].name
	st, en := "-", "-"
	var sv, ev float64
	if len(marks) > 0 && length > 0 {
		k := max(0, min(len(marks)-1, selK))
		e := a.prtsEndT()
		if k+1 < len(marks) {
			e = marks[k+1].secs
		}
		st, en, sv, ev = fmtSecs(marks[k].secs), fmtSecs(e), marks[k].secs/length, e/length
	}
	// 0.15.8: K1 / K3 point into the view; K2 ZOOM (SHIFT: SCROLL); SNAP on SHIFT + DATA
	kl := [3]string{"START", "ZOOM", "END"}
	k2v, k2key, k2n := fmt.Sprintf("%.0fx  ·  SNAP %s", math.Max(1, a.in.prtsZoom), sn), fmt.Sprintf("prts%d:zoom", src), a.prtsZoomN()
	if a.shift {
		room := length - (v1 - v0)
		kl[1], k2v, k2key, k2n = "SCROLL", fmtSecs(v0), fmt.Sprintf("prts%d:scroll", src), v0/math.Max(1e-6, room)
	}
	if span := v1 - v0; span > 0 && len(marks) > 0 {
		sv, ev = (sv*length-v0)/span, (ev*length-v0)/span
		k := max(0, a.prtsPickIdx(a.prtsSorted()))
		cutShow(0, fmt.Sprintf("prts%d:1:%d", src, k), sv, &markLine{gx0, y0 + hh - 16, gx1, y0 + hh - 16, true})
		cutShow(2, fmt.Sprintf("prts%d:2:%d", src, k), ev, &markLine{gx0, y0 + 12, gx1, y0 + 12, true})
	}
	cutShow(1, k2key, k2n, nil)
	if a.in.prtsGrab == 1 {
		kl[0] = "START  [DATA]"
	} else if a.in.prtsGrab == 2 {
		kl[2] = "END  [DATA]"
	}
	vals, ns := [3]string{st, k2v, en}, [3]float64{sv, k2n, ev}
	if a.in.prtsMake { // 0.16.0: K1 how, K2 how much
		kl, vals = [3]string{"MAKE", a.makeAmountName(), ""}, [3]string{makeNames[a.makeMode()], a.makeAmountText(), ""}
		mh := float64(a.makeMode()) / float64(len(makeNames)-1)
		ns = [3]float64{mh, a.makeAmountN(), 0}
		knobShow[2], markAt[0], markAt[2] = knobTarget{}, markLine{}, markLine{}
		cutShow(0, fmt.Sprintf("make%d:how", src), mh, nil)
		cutShow(1, fmt.Sprintf("make%d:%d", src, a.makeMode()), a.makeAmountN(), nil)
	}
	mockKnobs(c, kl, vals, ns, a.smpHot())
	hint := "SLICE PAD: PLAY  ·  EMPTY PAD: CUT  ·  ERASE + PAD: CLEAR  ·  K2 ZOOM  ·  SHIFT + DATA: SNAP"
	if !a.in.prtsTake && len(marks) > 0 {
		hint = "PAD: PLAY IT  ·  K1 START  ·  K2 ZOOM  ·  K3 END  ·  SHIFT + DATA: SNAP  ·  SHIFT + PUSH: FOLLOW"
	}
	if a.in.prtsGrab != 0 { // 0.11.8
		hint = "DATA: NUDGE IT  ·  SHIFT + K1 / K3: FINE  ·  PUSH: SET + PLAY  ·  PADS: PLAY"
	}
	if a.in.prtsMake {
		hint = "MAKE  ·  K1 HITS / EVEN / GRID  ·  K2 " + a.makeAmountName() + "  ·  PADS: PLAY  ·  MIDDLE: KEEP"
	}
	a.uiBottom(c, hint)
}

// prtsKnob (0.11.4; 0.11.8): turning K1 grabs the picked slice's START, K3
// its END (the next slice's start, or the last one's end; linked: moving one
// moves the other). The knobs make fine moves; DATA then moves the grabbed
// mark a pixel of the view at a time and PUSH sets it.
func (a *app) prtsKnob(k, delta int) {
	if k != 0 && k != 2 {
		return
	}
	a.in.prtsGrab = map[int]int{0: 1, 2: 2}[k]
	a.in.prtsPanOn = false // 0.12.9: back on the mark
	v0, v1 := a.prtsView()
	step := math.Max(0.00005, (v1-v0)/2000) // fine: a tenth of a pixel
	if a.shift {
		a.util.shiftUsed = true
		step /= 10
	}
	a.prtsMove(a.in.prtsGrab, float64(delta)*step)
}

// prtsMove (0.11.8): move the grabbed mark of the picked slice by mv seconds
func (a *app) prtsMove(grab int, mv float64) {
	ms := a.prtsSorted() // 0.11.7: the slice of the pad hit last, playing or not
	a.in.prtsMarks = ms
	if len(ms) == 0 {
		a.say("NO SLICES YET  ·  TAP PADS WHILE IT PLAYS TO CUT IT")
		return
	}
	_, length, _ := a.prtsRegion()
	sel := max(0, a.prtsPickIdx(ms))
	src := a.pslot(a.in.prtsSrc)
	const gap = 0.01
	tail := "  ·  DATA: MOVE  ·  PUSH: SET"
	switch {
	case grab == 1: // START of the picked slice (the end of the one before)
		lo, hi := 0.0, a.prtsEndT()-gap
		if sel > 0 {
			lo = ms[sel-1].secs + gap
		}
		if sel+1 < len(ms) {
			hi = ms[sel+1].secs - gap
		}
		ms[sel].secs = math.Max(lo, math.Min(hi, ms[sel].secs+mv))
		a.say(fmt.Sprintf("SLICE %d START %s%s", sel+1, fmtSecs(ms[sel].secs), tail))
	case grab == 2 && sel+1 < len(ms): // END = the next slice's start
		lo, hi := ms[sel].secs+gap, a.prtsEndT()-gap
		if sel+2 < len(ms) {
			hi = ms[sel+2].secs - gap
		}
		ms[sel+1].secs = math.Max(lo, math.Min(hi, ms[sel+1].secs+mv))
		a.say(fmt.Sprintf("SLICE %d END %s  ·  SLICE %d STARTS THERE%s", sel+1, fmtSecs(ms[sel+1].secs), sel+2, tail))
	case grab == 2: // the last slice: where it ends
		e := math.Max(ms[sel].secs+gap, math.Min(length, a.prtsEndT()+mv))
		src.SliceEnd = e
		if e >= length-1e-6 {
			src.SliceEnd = 0
		}
		a.say(fmt.Sprintf("SLICE %d END %s%s", sel+1, fmtSecs(e), tail))
	default:
		return
	}
	a.in.prtsMarks = ms
	a.in.prtsEdit, a.in.prtsEditAt = true, time.Now()
	a.dirty = true
}

// prtsGrabT (0.11.8): where the grabbed mark is (seconds), ok false if none
func (a *app) prtsGrabT() (float64, bool) {
	ms := a.prtsSorted()
	k := a.prtsPickIdx(ms)
	switch {
	case k < 0 || a.in.prtsGrab == 0:
		return 0, false
	case a.in.prtsGrab == 1:
		return ms[k].secs, true
	case k+1 < len(ms):
		return ms[k+1].secs, true
	}
	return a.prtsEndT(), true
}

// prtsPush (0.11.8): PUSH: set the grabbed mark (the pads follow) and play
// the slice from its start; with nothing grabbed, play the picked slice
func (a *app) prtsPush() {
	ms := a.prtsSorted()
	k := a.prtsPickIdx(ms)
	if k < 0 {
		a.say("NO SLICES YET  ·  TAP PADS WHILE IT PLAYS TO CUT IT")
		return
	}
	if a.in.prtsGrab != 0 {
		what := map[int]string{1: "START", 2: "END"}[a.in.prtsGrab]
		t, _ := a.prtsGrabT()
		a.in.prtsGrab = 0
		if !a.in.prtsTake { // the pads take it now
			a.in.prtsEdit, a.in.prtsEditAt = true, time.Now().Add(-time.Second)
			a.prtsTick()
		}
		a.log("PRTS_MARK src=%s slice=%d %s=%.4f", slotName(a.in.prtsSrc), k+1, what, t)
		a.prtsPlayFrom(k)
		a.say(fmt.Sprintf("SLICE %d %s SET AT %s  ·  PLAYING IT", k+1, what, fmtSecs(t)))
	} else {
		a.prtsPlayFrom(k)
	}
	a.paintPads()
	a.dirty = true
}

// prtsDrawWave (0.11.9): the sound's real wave for the view [v0, v1] (seconds
// into the played part), from the pad's audio in memory like TRIM: each
// pixel's lowest and highest value at the whole sound's scale, and close in
// a line through the samples (dots once they are far apart), so transients
// show for slicing. Until the audio is in memory, the old overview.
func (a *app) prtsDrawWave(c *gfx.Canvas, gx0, gx1, ym, amp, v0, v1 float64, cols int, col uint32) {
	src := a.in.prtsSrc
	s := a.pslot(src)
	taken := a.padTaken(src)
	if taken <= 0 {
		return
	}
	c.Line(gx0, ym, gx1, ym, 0.6, uLine, 0.6) // the zero line
	sv0 := (s.In*taken + v0) / taken          // the view as 0..1 of what was taken
	z := (v1 - v0) / taken
	ex := func(v float64) float64 { return gx0 + (v-sv0)/z*(gx1-gx0) }
	yv := func(v float64) float64 { return ym - math.Max(-1, math.Min(1, v))*amp }
	if pa := cio.Audio(s.Path, s.Start, taken); pa != nil && len(pa.sig) > 0 {
		lo, hi, line, pos, vals := pa.span(sv0, z, cols)
		if line {
			dots := len(pos) > 1 && ex(pos[1])-ex(pos[0]) >= 4
			for k := 1; k < len(pos); k++ {
				xa, xb := ex(pos[k-1]), ex(pos[k])
				if xb < gx0 || xa > gx1 {
					continue
				}
				c.Line(math.Max(gx0, xa), yv(vals[k-1]), math.Min(gx1, xb), yv(vals[k]), 1.3, col, 0.95)
			}
			if dots {
				for k := range pos {
					if x := ex(pos[k]); x >= gx0 && x <= gx1 {
						c.Circle(x, yv(vals[k]), 1.6, col, 1)
					}
				}
			}
			return
		}
		for k := range hi {
			x := gx0 + float64(k)
			ya, yb := yv(hi[k]), yv(lo[k])
			if yb-ya < 1 {
				yb = ya + 1
			}
			c.Line(x, ya, x, yb, 1, col, 0.75)
		}
		return
	}
	length := v1 - v0
	_, full, _ := a.prtsRegion()
	tot := int(float64(cols) * full / length)
	if wv := a.padWave(src, max(2, tot)); len(wv) > 0 {
		o := int(float64(tot) * v0 / full)
		for k := 0; k < cols && o+k < len(wv); k++ {
			v := wv[o+k]
			x := gx0 + float64(k)
			c.Line(x, ym-v*amp, x, ym+v*amp, 1, col, 0.4)
		}
	}
	a.animate(time.Now().Add(100 * time.Millisecond)) // drawn again once the audio is in
}

// prtsPanKnob (0.12.9): zoomed in, K2 moves the view along the sound
func (a *app) prtsPanKnob(delta int) {
	v0, v1 := a.prtsView()
	_, length, _ := a.prtsRegion()
	span := v1 - v0
	if !a.in.prtsPanOn {
		a.in.prtsPan, a.in.prtsPanOn = v0, true
	}
	step := span / 60
	if abs(delta) >= 3 {
		step *= 3
	}
	a.in.prtsPan = math.Max(0, math.Min(length-span, a.in.prtsPan+float64(delta)*step))
	a.in.prtsGrab = 0
	a.dirty = true
}
