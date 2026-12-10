package main

// 0.9.28: 16 tracks. 1-8 synths, 9-16 sample tracks (pad banks A-H).
//
//   SEQ          TRACKS (the 16 as the pads sit) → STEP EDIT of the selected track → TRACKS
//   KNOB FX      MIXER (8 strips a page, the selected track's page) → RACK → MIXER
//   SAMPLE       the selected track's sound: synth parameters (1-8) or the SHAPER (9-16)
//   MUTE         TRACK MUTES → TRACK SOLOS → PAD MUTES → PAD SOLOS (a sample
//                track's 16 pads) → TRACK MUTES ... (0.9.29: no off step; any
//                view button leaves). SHIFT + MUTE: all mutes and solos cleared

import (
	"fmt"
	"math"
	"strings"
	"time"

	"fmstep/internal/gfx"
	"fmstep/internal/seq"
	"fmstep/internal/sound"
)

// the pad grid: pad i's box (pads 1-4 the bottom row)
func padBox(i int, y0 float64) (x, y, w, h float64) {
	col, row := i%4, 3-i/4
	return 10 + float64(col)*76, y0 + float64(row)*38, 74, 36
}

func (a *app) trackName(t int) string {
	if seq.IsSample(t) {
		n := 0
		for p := 0; p < trackPads; p++ { // 0.11.0: all 8 banks of the track
			if !a.pads.s[trackSlot(t, p)].empty() {
				n++
			}
		}
		return fmt.Sprintf("SAMPLES · %d", n)
	}
	n := strings.ToUpper(a.proj.Tracks[t].Sound.Name)
	if e := a.proj.Tracks[t].Sound.P["engine"]; sound.IsInst(e) { // 0.14.0: a redone instrument's own name (THUD)
		if k := int(math.Round(e)) - sound.InstBase; sound.InstOwnName[k] {
			n = sound.InstNames[k]
		}
	}
	if len(n) > 11 {
		n = n[:11]
	}
	return n
}

// TRACKS: 16 boxes as the pads sit; a strip of the pattern's first 16 steps in each
func (a *app) drawTrackNotes(c *gfx.Canvas) {
	pi := a.proj.Sel
	if a.sq.playing && a.sq.posPat >= 0 {
		pi = a.sq.posPat
	}
	p := &a.proj.Pat[pi]
	c.Text(10, 33, "TRACKS", gfx.Big, uText, gfx.Left|gfx.Mid)
	c.Text(96, 34, fmt.Sprintf("1-8 SYNTHS  ·  9-16 SAMPLES  ·  P%d", pi+1), gfx.Small, uDim, gfx.Left|gfx.Mid)
	now := time.Now()
	for t := 0; t < seq.Tracks; t++ {
		x, y, w, h := padBox(t, 46)
		tr := &a.proj.Tracks[t]
		col := tcol(t)
		glass(c, x, y, w, h, 6, col)
		if t == a.proj.Track {
			c.RoundRectLine(x-2, y-2, w+4, h+4, 7, 1.2, uText, 0.85)
		}
		if hit := now.Sub(a.sq.flash[t]); hit < 300*time.Millisecond && !tr.Muted {
			c.RoundRect(x, y, w, h, 6, col, 0.25*(1-float64(hit)/float64(300*time.Millisecond)))
		}
		chip := col
		if tr.Muted {
			chip = uFaint
		}
		c.Circle(x+10, y+10, 5.5, chip, 1)
		c.Text(x+10, y+10.5, fmt.Sprint(t+1), gfx.Small, uBG, gfx.Center|gfx.Mid)
		nc := uint32(uText)
		if tr.Muted {
			nc = uDim
		}
		c.Text(x+6, y+27, a.trackName(t), gfx.Small, nc, gfx.Left|gfx.Mid)
		if tr.Muted {
			c.Text(x+w-4, y+27, "M", gfx.Small, uRed, gfx.Right|gfx.Mid)
		} else if a.sq.solo[t] {
			c.Text(x+w-4, y+27, "S", gfx.Small, shLime, gfx.Right|gfx.Mid)
		}
		for s := 0; s < 16 && s < p.Len; s++ {
			on := p.S[t][s].On
			al := 0.15
			if on {
				al = 0.9
			}
			if a.sq.playing && a.sq.posPat == pi && a.sq.posStep%16 == s {
				al = 1
				if !on {
					c.RoundRect(x+20+float64(s)*3.2, y+6, 2.4, 8, 1, uText, 0.6)
					continue
				}
			}
			c.RoundRect(x+20+float64(s)*3.2, y+7, 2.4, 6, 1, col, al)
		}
	}
	if a.sq.playing {
		a.animate(now.Add(120 * time.Millisecond))
	}
	a.uiBottom(c, fmt.Sprintf("PADS: PICK THE TRACK  ·  SEQ AGAIN: STEP EDIT OF TRACK %d", a.proj.Track+1))
}

// ---------------------------------------------------------------- MUTE

const (
	muteOff = iota
	muteTracks
	muteSolo
	mutePads
	mutePadSolo
)

var muteTabs = []string{"TRACK MUTES", "TRACK SOLOS", "PAD MUTES", "PAD SOLOS"}

// the sample track whose pads PAD MUTES / PAD SOLOS show
func (a *app) muteSampleTrack() int {
	if seq.IsSample(a.proj.Track) {
		return a.proj.Track
	}
	return a.sampleTrack()
}

// trackBank (0.11.0): the bank sample track t shows on the pads
func (a *app) trackBank(t int) int {
	if t-8 == a.pads.trk {
		return a.pads.bank
	}
	return a.pads.bankOf[max(0, min(7, t-8))]
}

// muteSlot: the slot MUTE's pad i stands for (PAD MUTES / PAD SOLOS)
func (a *app) muteSlot(i int) int {
	st := a.muteSampleTrack()
	return bankSlot(st, a.trackBank(st), i)
}

func (a *app) muteButton() {
	if a.shift {
		for t := range a.proj.Tracks {
			a.proj.Tracks[t].Muted = false
			a.proj.Tracks[t].PadMute = seq.PadBits{}
			a.sq.solo[t] = false
			a.sq.padSolo[t] = seq.PadBits{}
		}
		a.sendMutes()
		a.sendPadMutes()
		a.sendPadSolos()
		a.sq.projDirty = true
		a.say("ALL MUTES AND SOLOS CLEARED")
	} else {
		a.sq.muteMode++ // 0.9.29: wraps round, never off (any view button leaves)
		if a.sq.muteMode > mutePadSolo {
			a.sq.muteMode = muteTracks
		}
		st := a.muteSampleTrack()
		bank := fmt.Sprintf("TRACK %d BANK %s  ·  PAD BANK: A-H", st+1, bankName(a.trackBank(st)))
		a.say([]string{"", "TRACK MUTES  ·  PADS 1-16", "TRACK SOLOS  ·  PADS 1-16", "PAD MUTES  ·  " + bank, "PAD SOLOS  ·  " + bank}[a.sq.muteMode])
	}
	a.paintPads()
	a.dirty = true
}

func (a *app) sendPadMutes() {
	for t := 8; t < seq.Tracks; t++ { // 0.11.0: all 128 pads of each track: clear, then the muted ones
		a.dsp.send("PMUTECLR %d", t-8)
		for p := 0; p < trackPads; p++ {
			if a.proj.Tracks[t].PadMute.Get(p) {
				a.dsp.send("PMUTE %d 1", trackSlot(t, p))
			}
		}
	}
}

// sendPadSolos (0.9.29): pad solos, like track solos, are not saved
func (a *app) sendPadSolos() {
	a.dsp.send("PSOLOCLR")
	for t := 8; t < seq.Tracks; t++ {
		for p := 0; p < trackPads; p++ {
			if a.sq.padSolo[t].Get(p) {
				a.dsp.send("PSOLO %d 1", trackSlot(t, p))
			}
		}
	}
}

// mutePad: a pad pressed while MUTE is on
func (a *app) mutePad(idx int) {
	switch a.sq.muteMode {
	case muteTracks:
		a.toggleMute(idx)
	case muteSolo:
		a.toggleSolo(idx)
	case mutePads:
		t, sl := a.muteSampleTrack(), a.muteSlot(idx)
		on := a.proj.Tracks[t].PadMute.Toggle(sl % trackPads)
		a.dsp.send("PMUTE %d %d", sl, b2i(on))
		a.sq.projDirty = true
		a.say(fmt.Sprintf("%s %s", slotName(sl), map[bool]string{true: "MUTED IN THE SEQUENCE", false: "ON"}[on]))
	case mutePadSolo:
		t, sl := a.muteSampleTrack(), a.muteSlot(idx)
		on := a.sq.padSolo[t].Toggle(sl % trackPads)
		a.dsp.send("PSOLO %d %d", sl, b2i(on))
		a.say(fmt.Sprintf("%s %s", slotName(sl), map[bool]string{true: "SOLO", false: "SOLO OFF"}[on]))
	}
	a.paintPads()
	a.dirty = true
}

// muteActivity (0.9.32): how much MUTE box i is sounding right now, 0..1.
// Tracks: the engine's level for the track, or a step it just played (so a
// muted track still blinks when its notes go by). Pads: a step on that pad.
func (a *app) muteActivity(i int) float64 {
	now := time.Now()
	decay := func(t time.Time) float64 {
		if t.IsZero() {
			return 0
		}
		return math.Max(0, 1-now.Sub(t).Seconds()/0.25)
	}
	switch a.sq.muteMode {
	case mutePads, mutePadSolo:
		return decay(a.sq.padHit[a.muteSlot(i)])
	}
	v := 0.0
	if a.dsp != nil {
		d := &a.dsp.mt
		d.mu.Lock()
		b, at := d.lv[i], d.lvAt
		d.mu.Unlock()
		if now.Sub(at) < 300*time.Millisecond && b > 0 {
			v = math.Max(0, math.Min(1, (float64(b)/255*60-12)/36)) // -48..-12 dBFS: off..full
		}
	}
	return math.Max(v, 0.6*decay(a.sq.flash[i]))
}

func (a *app) paintMutePads() {
	for i := 0; i < 16; i++ {
		var on bool
		c := trackColours[i]
		switch a.sq.muteMode {
		case muteTracks:
			on = !a.proj.Tracks[i].Muted
		case muteSolo:
			on = a.sq.solo[i]
		case mutePads:
			t, sl := a.muteSampleTrack(), a.muteSlot(i)
			c = trackColours[t]
			on = !a.proj.Tracks[t].PadMute.Get(sl%trackPads) && !a.pads.s[sl].empty()
		case mutePadSolo:
			t, sl := a.muteSampleTrack(), a.muteSlot(i)
			c = trackColours[t]
			on = a.sq.padSolo[t].Get(sl % trackPads)
		}
		act := a.muteActivity(i) // 0.9.32: bright while it sounds
		// 0.9.49: muted (or not soloed) is dark: off is off, for quick calls
		switch {
		case on && act > 0.05:
			a.padColour(i, min(127, c[0]+40), min(127, c[1]+40), min(127, c[2]+40))
		case on:
			r, g, b := scale7(c, 0.75)
			a.padColour(i, r, g, b)
		default:
			a.padColour(i, 0, 0, 0)
		}
	}
}

func (a *app) drawMutes(c *gfx.Canvas) {
	page := a.sq.muteMode - 1
	c.Text(10, 33, "MUTE", gfx.Big, uText, gfx.Left|gfx.Mid)
	segTabs(c, 312, 33, muteTabs, page, uText)
	st := a.muteSampleTrack()
	padPage := a.sq.muteMode == mutePads || a.sq.muteMode == mutePadSolo
	for i := 0; i < 16; i++ {
		x, y, w, h := padBox(i, 46)
		col := tcol(i)
		name := a.trackName(i)
		on := true
		switch a.sq.muteMode {
		case muteTracks:
			on = !a.proj.Tracks[i].Muted
		case muteSolo:
			on = a.sq.solo[i]
		case mutePads:
			on = !a.proj.Tracks[st].PadMute.Get(a.muteSlot(i) % trackPads)
		case mutePadSolo:
			on = a.sq.padSolo[st].Get(a.muteSlot(i) % trackPads)
		}
		if padPage {
			col = tcol(st)
			slot := a.muteSlot(i)
			name = padName(slot)
			if s := a.pads.s[slot]; !s.empty() && s.Name != "" {
				name += " " + s.Name
			}
			if len(name) > 13 {
				name = name[:13]
			}
		}
		al := 0.9
		if !on {
			al = 0.18
		}
		glass(c, x, y, w, h, 6, col)
		if act := a.muteActivity(i); act > 0.02 { // 0.9.32: what is sounding
			c.RoundRect(x+2, y+3, 14, 14, 4, col, 0.45*act)
			if on {
				c.RoundRect(x+6, y+h-5, (w-12)*act, 2.5, 1.2, col, 0.9)
			}
		}
		c.RoundRect(x+5, y+6, 8, 8, 2, col, al)
		c.Text(x+70, y+10, fmt.Sprint(i+1), gfx.Small, uDim, gfx.Right|gfx.Mid)
		tc := uint32(uText)
		if !on {
			tc = uDim
		}
		c.Text(x+6, y+26, name, gfx.Small, tc, gfx.Left|gfx.Mid)
		switch {
		case (a.sq.muteMode == muteTracks || a.sq.muteMode == mutePads) && !on:
			c.Text(x+70, y+26, "MUTE", gfx.Small, uRed, gfx.Right|gfx.Mid)
		case (a.sq.muteMode == muteSolo || a.sq.muteMode == mutePadSolo) && on:
			c.Text(x+70, y+26, "SOLO", gfx.Small, shLime, gfx.Right|gfx.Mid)
		}
	}
	bank := fmt.Sprintf("T%d BANK %s", st+1, bankName(a.trackBank(st)))
	hint := []string{"PADS: MUTE A TRACK  ·  MUTE: TRACK SOLOS",
		"PADS: SOLO A TRACK  ·  MUTE: PAD MUTES",
		"PADS: MUTE A PAD OF " + bank + "  ·  PAD BANK: A-H",
		"PADS: SOLO A PAD OF " + bank + "  ·  SHIFT + MUTE: ALL CLEAR"}[page]
	a.uiBottom(c, hint)
	a.animate(time.Now().Add(120 * time.Millisecond)) // the activity moves
}

// a sample track on the play view: its mixer knobs (SAMPLE opens the SHAPER)
func (a *app) drawSampleTrack(c *gfx.Canvas) {
	t := a.proj.Track
	c.Text(10, 33, fmt.Sprintf("TRACK %d", t+1), gfx.Big, uText, gfx.Left|gfx.Mid)
	tb := a.trackBank(t)
	c.Text(110, 34, "SAMPLES · BANK "+bankName(tb)+" (PAD BANK: A-H)", gfx.Small, uDim, gfx.Left|gfx.Mid)
	for p := 0; p < 16; p++ {
		x, y, w, h := padBox(p, 46)
		h = 30
		y = 46 + float64(3-p/4)*33
		s := &a.pads.s[bankSlot(t, tb, p)]
		glass(c, x, y, w, h, 5, tcol(t))
		c.Text(x+5, y+8, fmt.Sprintf("%02d", p+1), gfx.Small, uDim, gfx.Left|gfx.Mid)
		if s.empty() {
			continue
		}
		if pk := a.padPeaks(bankSlot(t, tb, p)); len(pk) > 0 {
			for k := 0; k < 60; k++ {
				v := pk[k*len(pk)/60]
				c.Line(x+8+float64(k), y+19-v*7, x+8+float64(k), y+19+v*7, 1, tcol(t), 0.8)
			}
		}
	}
	ps := [3]*param{&mixParams[0], &pSendALvl, &pSendBLvl}
	var labels, vals [3]string
	var norms [3]float64
	for k, p := range ps {
		v := a.val(p.key)
		labels[k], vals[k], norms[k] = p.label, p.show(v), p.norm(v)
	}
	kk, _ := a.turning()
	mockKnobs(c, labels, vals, norms, kk)
	a.uiBottom(c, "SAMPLE: THE SHAPER  ·  PADS PLAY THE BANK  ·  SHIFT + K1: PAN")
}
