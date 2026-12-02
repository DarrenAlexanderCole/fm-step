package main

// UNDO / REDO (0.9.46): SHIFT + MINUS undoes, SHIFT + PLUS redoes. The
// history is the project (steps, sounds, mixer, the track effects) and the
// pads (sounds, trims, envelopes, effects), kept as snapshots. An edit is a
// burst of turns and presses: a snapshot is taken once the hands have been
// still for a moment, so one UNDO takes back one gesture, not one knob click.
// The playing pattern, the selected track and the pads' "last note" are not
// history (picking is not an edit), and UNDO does not stop the music.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"fmstep/internal/seq"
)

const (
	histQuiet = 700 * time.Millisecond // still this long: the edit is done
	histMax   = 40
)

type histSnap struct {
	proj []byte
	pads []byte
}

type histState struct {
	cur        *histSnap
	undo, redo []*histSnap
	inputAt    time.Time
	poked      bool
}

// histPoke: something was pressed or turned (onButton, onKnob, onPad, onFader)
func (a *app) histPoke() { a.hist.inputAt, a.hist.poked = time.Now(), true }

func (a *app) histTake() *histSnap {
	if a.proj == nil {
		return nil
	}
	sel, trk := a.proj.Sel, a.proj.Track
	var notes [seq.Tracks]int
	for t := range a.proj.Tracks {
		notes[t] = a.proj.Tracks[t].Note
		a.proj.Tracks[t].Note = 0
	}
	a.proj.Sel, a.proj.Track = 0, 0
	pj, err := a.proj.MarshalJSON()
	a.proj.Sel, a.proj.Track = sel, trk
	for t := range a.proj.Tracks {
		a.proj.Tracks[t].Note = notes[t]
	}
	if err != nil {
		return nil
	}
	pm := map[int]*padSlot{} // 0.11.0: only the pads with a sound (1024 slots now)
	for i := range a.pads.s {
		if !a.pads.s[i].empty() {
			pm[i] = &a.pads.s[i]
		}
	}
	pd, err := json.Marshal(pm)
	if err != nil {
		return nil
	}
	return &histSnap{pj, pd}
}

func (h *histSnap) same(o *histSnap) bool {
	return h != nil && o != nil && bytes.Equal(h.proj, o.proj) && bytes.Equal(h.pads, o.pads)
}

// histCommit: if the project or the pads changed since the last snapshot,
// the last one goes onto the undo list.
func (a *app) histCommit() {
	s := a.histTake()
	if s == nil {
		return
	}
	if a.hist.cur == nil {
		a.hist.cur = s
		return
	}
	if s.same(a.hist.cur) {
		return
	}
	a.hist.undo = append(a.hist.undo, a.hist.cur)
	if len(a.hist.undo) > histMax {
		a.hist.undo = a.hist.undo[len(a.hist.undo)-histMax:]
	}
	a.hist.cur, a.hist.redo = s, nil
}

// histTick: from the UI loop
func (a *app) histTick(now time.Time) {
	if a.hist.cur == nil { // the starting point (after the session has loaded)
		a.hist.cur = a.histTake()
		a.hist.poked = false
		return
	}
	if !a.hist.poked || now.Sub(a.hist.inputAt) < histQuiet {
		return
	}
	a.hist.poked = false
	a.histCommit()
}

func (a *app) histUndo() {
	a.histCommit() // an edit still under the hands counts as done
	n := len(a.hist.undo)
	if n == 0 {
		a.say("NOTHING TO UNDO")
		return
	}
	to := a.hist.undo[n-1]
	a.hist.undo = a.hist.undo[:n-1]
	from := a.hist.cur
	a.hist.redo = append(a.hist.redo, from)
	a.hist.cur = to
	what := a.histApply(to)
	a.say(fmt.Sprintf("UNDO: %s  ·  %d MORE  ·  SHIFT + PLUS: REDO", what, len(a.hist.undo)))
	a.log("UNDO %s left=%d", what, len(a.hist.undo))
}

func (a *app) histRedo() {
	a.histCommit()
	n := len(a.hist.redo)
	if n == 0 {
		a.say("NOTHING TO REDO")
		return
	}
	to := a.hist.redo[n-1]
	a.hist.redo = a.hist.redo[:n-1]
	a.hist.undo = append(a.hist.undo, a.hist.cur)
	a.hist.cur = to
	what := a.histApply(to)
	a.say(fmt.Sprintf("REDO: %s  ·  %d MORE", what, len(a.hist.redo)))
	a.log("REDO %s left=%d", what, len(a.hist.redo))
}

// histApply puts a snapshot back and says what it changed. The music keeps
// playing: the engine gets the sounds, mixer and patterns again, not STOP.
func (a *app) histApply(s *histSnap) string {
	var what []string
	var p seq.Project
	if p.UnmarshalJSON(s.proj) == nil {
		p.Sel, p.Track = a.proj.Sel, a.proj.Track
		for t := range p.Tracks {
			p.Tracks[t].Note = a.proj.Tracks[t].Note
		}
		if !reflect.DeepEqual(p.Pat, a.proj.Pat) || !reflect.DeepEqual(p.Chain, a.proj.Chain) {
			what = append(what, "STEPS")
		}
		for t := range p.Tracks {
			if !reflect.DeepEqual(p.Tracks[t], a.proj.Tracks[t]) {
				what = append(what, fmt.Sprintf("T%d", t+1))
			}
		}
		if !reflect.DeepEqual(p.G, a.proj.G) {
			what = append(what, "GLOBAL")
		}
		a.proj = &p
		a.preset = &a.proj.Tracks[a.proj.Track].Sound
		for _, l := range p.Commands() {
			if l == "STOP" || strings.HasPrefix(l, "PAT ") || strings.HasPrefix(l, "U ") {
				continue
			}
			a.dsp.send("%s", l)
		}
		a.dsp.send("U %d", a.proj.Track)
		a.sendMutes()
		a.sendPadSolos()
		a.sq.projDirty = true
	}
	var pm map[int]padSlot
	if json.Unmarshal(s.pads, &pm) == nil {
		pads := make([]padSlot, len(a.pads.s))
		for i := range pads {
			if p, ok := pm[i]; ok {
				pads[i] = p
			} else {
				pads[i] = newSlot()
			}
		}
		changed := false
		for i := range pads {
			old := &a.pads.s[i]
			nw := pads[i]
			if old.empty() && nw.empty() {
				continue
			}
			oj, _ := json.Marshal(old)
			nj, _ := json.Marshal(&nw)
			if bytes.Equal(oj, nj) {
				continue
			}
			changed = true
			reload := old.Path != nw.Path || old.Start != nw.Start || old.Len != nw.Len
			if !reload { // the sound stays: keep what the engine already told us
				nw.frames, nw.loading, nw.err, nw.peaks = old.frames, old.loading, old.err, old.peaks
			}
			*old = nw
			if reload {
				a.padLoad(i)
			} else {
				a.padSend(i)
			}
		}
		if changed {
			what = append(what, "PADS")
			a.padsChanged()
		}
	}
	a.paintPads()
	a.dirty = true
	if len(what) == 0 {
		return "NOTHING CHANGED"
	}
	if len(what) > 4 {
		what = append(what[:4], "AND MORE")
	}
	return strings.Join(what, " ")
}
