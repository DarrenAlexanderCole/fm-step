package main

// The sampler screens (0.9.27), following the sampler infographic:
//
//   1 FILL A PAD   SAMPLE SELECT (the card: folders, the wave, K1 START + K3
//                  ZOOM pick the part; push = onto the pad; SHIFT + push =
//                  CHOP it over the bank's 16 pads) · SAMPLE IN (record the
//                  mix onto an empty pad) · a MIXTAPE take (same browser)
//   2 THE PAD      its own sound, trim, envelope, mode, tune, level, pan
//   3 SHAPE IT     CHOP: SHAPER. Pages ENV → TRIM → TUNE (CHOP moves on; after
//                  TUNE it leaves). ENV: right button = TRIM.
//   4 PLAY + KEEP  pads play the bank; SEQ REC records onto the sampler track
//                  (T8, note = slot); the kit is kept on the card
//
//   PAD BANK       the 8-bank overview; again: next bank
//   ERASE + pad    empty that pad (twice)

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/gfx"
	"fmstep/internal/seq"
)

const (
	pageEnv = iota
	pageTrim
	pageTune
	pageKey    // 0.9.49: the sound across the pads as keys (chopkey.go)
	pageEQ     // 0.9.47: 3-band EQ (padfx.go)
	pageMod    // 0.9.46 PAD DESIGN: the effects (padfx.go)
	pageDelay  //
	pageReverb //
)

var pageNames = []string{"ENV", "TRIM", "TUNE", "KEY", "EQ", "FILTER", "DELAY", "REVERB"} // 0.9.49: FILTER (was MOD; MOD is SHIFT there)
var pageTabs = []string{"ENV", "TRIM", "TUNE", "KEY", "EQ", "FILT", "DLY", "VERB"}        // the title row's tabs

// sampler UI state (in smpState via these fields)
type padUI struct {
	recLvlSlot int     // 0.17.2: the pad whose LEVEL is being ridden with SEQ RECORD (-1 none; 0: see recLvlOn)
	recLvl     float64 // its level as ridden (the pad's own LEVEL stays)
	recLvlOn   bool
	keyDown    [16]bool // 0.9.49 KEY: pads held
	keyHits    []keyHit
	page       int
	track      bool   // 0.9.46: the effect pages are the TRACK's (middle button), not the pad's
	fxKey      string // 0.9.47: the effect knob turned last (the EQ lights its band)
	trimOut    bool
	trimSet    bool
	inLock     bool
	outLock    bool
	fine       bool
	zoom       float64 // TRIM: part of the pad shown (1 = all)
	envV0      float64 // 0.13.1: ENV: the view shown (0..1), easing to what the knob shapes
	envV1      float64
	envDetKey  string    // the detailed wave asked for
	envZ       float64   // 0.13.4: ENV: how much of the sound DATA shows (1 = all; 0 = all too)
	envP       float64   // where that view starts (0..1)
	envNode    float64   // the point of the knob touched last, 0..1 (DATA zooms on it)
	envDetMix  float64   // how far the read-from-file detail has faded in (0..1)
	pan        float64   // 0.12.9: TRIM: where the view starts once K2 has moved it ...
	panOn      bool      // ... (a marker moved: the view follows it again)
	follow     bool      // 0.9.53 TRIM: the view follows the playhead (SHIFT + PUSH; off since 0.18.3)
	ph         float64   // 0.18.3 TRIM: the playhead DATA moves (0..1 of the whole sound); the pad plays from it
	phSlot     int       // the pad it belongs to (+1; 0: none yet: it starts at IN)
	dataZoom   bool      // 0.18.3 TRIM: PUSH turns DATA from moving the playhead to zooming around it
	trigPH     bool      // 0.18.5 TRIM: the playhead was moved last, so the pad plays from it (K1 / K3: from IN / the end)
	followV    float64   // where the playhead was last (the view stays there between hits)
	markAt     time.Time // a marker moved: the view holds on it a moment, even when following
	height     float64
	snap       bool
	dataAt     time.Time
	clearArm   time.Time
	clearPad   int
	// SAMPLE SELECT
	bdir            string
	bents           []browseEnt
	bidx            int
	bscan           time.Time
	bstart          float64 // seconds into the file
	bwin            float64 // seconds taken
	bv0, bvz        float64 // 0.15.8: the view on the file (seconds; bvz 0: all of it)
	bend            bool    // K3 (END) touched last: K2 zooms on it
	bpk             []float64
	bfor            string
	bwait           bool      // 0.9.30: the folder is still being read
	lastLo, lastHi  []float64 // 0.9.33: TRIM's last waveform (shown while a new pad loads)
	bwant           string    // 0.9.30: select this name once the folder is read
	broot, brootFor string    // 0.12.4: the real card top (FMSTEP_SD it was found for)
	bjump           bool      // 0.12.4: a take was just kept: open on MIXTAPE, newest first
	bpend           string    // 0.9.30: "listen" / "load" / "chop" waiting for the file's length
	bpath           string    // the file bpend is for
	recPath         string
}

type browseEnt struct {
	name string
	dir  bool
	kit  bool // a .json kit
	proj bool // 0.20.0: a .fmstep project (kit is set too, so it is never put on a pad)
	path string
	pin  bool // 0.12.4: the MIXTAPE TAKES shortcut
	// 0.12.3: a MIXTAPE take: its number and when it was recorded
	take bool
	num  int
	when time.Time
}

func (a *app) sampOn() bool { return a.smp.view != smpOff }

// ---------------------------------------------------------------- opening

func (a *app) samplerOpen(view int) {
	a.smpInit()
	a.padsInit()
	// 0.10.2: the sampler works on a sample track, so the selected track
	// moves there (CHOP from a synth track left the track on the synth: its
	// knobs, recording and step edit then went to the wrong track)
	if a.dsp != nil && !seq.IsSample(a.proj.Track) {
		a.selectTrack(a.sampleTrack())
	}
	a.mt.view = false
	if a.mode == modeRack || a.mode == modeConfirmExit || a.mode == modeFX {
		a.setMode(modePlay)
	}
	if view == smpShaper {
		a.smp.ask = -1
		if a.pslot(a.padSel()).empty() {
			a.smp.ask = a.smp.sel
		}
	}
	a.smpEnter(view)
}

func (a *app) shaperOpen() { a.samplerOpen(smpShaper) }

// smpButton: buttons for the sampler (PAD FX handling moved to fxButtons).
func (a *app) smpButton(note byte, down bool) bool {
	if a.mode == modeConfirmExit {
		return false
	}
	switch note {
	case controls.BtnSampleSelect:
		if a.shift {
			return false // SHIFT + SAMPLE SELECT: sound slots
		}
		if down {
			if a.smp.view == smpTape {
				a.samplerOpen(smpShaper)
			} else {
				a.samplerOpen(smpTape)
				a.say("SAMPLE SELECT  ·  " + slotName(a.padSel()) + " GETS IT  ·  PADS: PICK THE PAD")
			}
		}
		return true
	case controls.BtnChop:
		if a.mode == modePatterns && !a.sampOn() {
			return false // CHOP held in PATTERNS: copy
		}
		if !down {
			return true
		}
		switch {
		case a.shift && a.sampOn():
			a.smpLeave()
		case a.smp.view == smpShaper && (a.smp.ask < 0 || a.pui.track):
			a.prtsEnd() // 0.11.1: RTS on a pad ends with its page
			a.pui.page++
			if a.pui.page > pageReverb { // 0.9.46: after the effects, CHOP leaves
				a.pui.page = pageEnv
				if a.pui.track {
					a.pui.page = pageEQ
				}
				a.smpLeave()
				return true
			}
			a.pui.trimSet = false
			a.say(pageNames[a.pui.page] + "  ·  CHOP: NEXT PAGE")
		default:
			a.pui.page = pageEnv
			a.samplerOpen(smpShaper)
		}
		a.dirty = true
		return true
	}
	if !a.sampOn() {
		return false
	}
	switch note {
	case controls.BtnShift:
		return false
	case controls.BtnPlay, controls.BtnStop, controls.BtnTapTempo, controls.BtnPlus, controls.BtnMinus, controls.BtnSeqRecord, controls.BtnSampleRecord:
		if down && note == controls.BtnStop { // 0.11.1: STOP ends an RTS take too (input or pad), then stops as ever
			switch {
			case a.in.rtsTake && !a.pads.recStop:
				a.rtsToggle()
			case a.in.prtsTake:
				a.prtsDone()
			}
		}
		return false // transport and recording keep working
	case controls.BtnErase:
		a.sq.eraseHeld = down
		if down && a.smp.view == smpRecIn && a.in.eqView { // 0.9.52: the input EQ back to flat
			a.inEqFlat()
			return true
		}
		if down && a.shift && a.smp.view != smpRecIn && a.smp.view != smpTape { // 0.9.48: copy a pad
			a.padCopyStart()
		} else if down && a.pcopy.on {
			a.padCopyCancel()
		}
		return true
	case controls.BtnPadBank:
		if down && a.in.prts && a.smp.view == smpShaper { // 0.11.1: RTS on a pad: the next bank, it keeps playing
			a.setPadBank(a.pads.bank + map[bool]int{true: -1, false: 1}[a.shift])
			a.say(fmt.Sprintf("RTS  ·  TRACK %d BANK %s  ·  TAPS CUT %s ONTO ITS PADS", a.sampleTrack()+1, bankName(a.pads.bank), a.pslot(a.in.prtsSrc).Name))
			a.paintPads()
			a.dirty = true
			return true
		}
		if down && a.smp.view == smpRecIn && a.in.rts { // RTS: the next bank of the track (0.11.0), the take keeps going
			a.setPadBank(a.pads.bank + 1)
			a.say(fmt.Sprintf("RTS  ·  TRACK %d BANK %s  ·  TAPS CUT ONTO ITS PADS", a.sampleTrack()+1, bankName(a.pads.bank)))
			a.paintPads()
			a.dirty = true
			return true
		}
		if down {
			if a.smp.view == smpBanks {
				a.setPadBank(a.pads.bank + 1) // 0.11.0: the track's next bank (the track stays)
			} else {
				a.smp.view = smpBanks
				a.smpEnter(smpBanks)
			}
			a.say(fmt.Sprintf("TRACK %d  ·  BANK %s  ·  PAD BANK: NEXT BANK", a.sampleTrack()+1, bankName(a.pads.bank)))
			a.paintPads()
		}
		return true
	case controls.BtnDataPush:
		if down {
			a.smpPush()
		}
		return true
	case controls.BtnScreenLeft, controls.BtnScreenMiddle, controls.BtnScreenRight:
		b := map[byte]int{controls.BtnScreenLeft: 0, controls.BtnScreenMiddle: 1, controls.BtnScreenRight: 2}[note]
		if down {
			a.smpScreen(b)
		} else if b == 1 && a.smp.btnHeld {
			a.smp.btnHeld = false
			a.smpPad(a.smp.sel, 0, false)
		}
		a.dirty = true
		return true
	case controls.BtnNoteRepeat: // 0.9.48: hold + pads: repeat (noterepeat.go)
		a.noteRepeatButton(down)
		return true
	case controls.BtnLoop: // 0.9.48: LOOP: PATTERN LENGTH over CHOP / SAMPLE; SHIFT + LOOP: PATTERNS (sequi.go)
		a.loopButton(down)
		return true
	}
	if down { // any other button: leave the sampler, then it does its own thing
		a.smpLeave()
	}
	return false
}

// smpScreen: the three buttons above the screen
func (a *app) smpScreen(b int) {
	a.puiSane()
	i := a.padSel()
	switch a.smp.view {
	case smpTape:
		switch b {
		case 0:
			a.browseUp()
		case 1:
			a.browseListen()
		case 2:
			a.browseLoad(false)
		}
	case smpRecIn:
		switch b {
		case 0: // 0.10.2: RTS, realtime slicing (rts.go); SAMPLE goes back
			a.rtsToggle()
		case 1: // 0.9.49: the input EQ (the pad being sampled onto records)
			a.in.eqView = !a.in.eqView
			if a.in.eqView {
				a.say("INPUT EQ  ·  K1 LOW  ·  K2 MID  ·  K3 HIGH  ·  SHIFT: FREQUENCIES")
			} else {
				a.say("SAMPLE IN  ·  HIT " + slotName(i) + " TO RECORD")
			}
		case 2: // 0.9.31: INPUT (sampin.go)
			a.inNext(1)
		}
	case smpBanks:
		if b == 1 {
			a.samplerOpen(smpShaper)
		}
	case smpMap: // 0.9.46: left / right: the bank · middle: CHOP the pad
		a.padMapButton(b)
	case smpShaper:
		if a.in.prts && b != 0 { // 0.11.1: in RTS on a pad only LEFT does (done / off); 0.11.3: SHIFT + middle / right send
			if a.shift {
				a.prtsShiftButton(b)
			} else if b == 1 { // 0.16.0: MAKE
				a.makeToggle()
			}
			return
		}
		if b == 1 { // 0.9.46: the middle button: PAD <-> TRACK (hit the pad to hear it)
			a.fxToggle()
			return
		}
		if a.smp.ask >= 0 && !a.pui.track { // 0.9.52: an empty pad asks first (on an effect page the buttons turned the page instead)
			switch b {
			case 0:
				a.smp.ask = -1
				a.smpEnter(smpRecIn)
				a.say("SAMPLE IN  ·  HIT " + slotName(i) + " TO RECORD WHAT YOU HEAR")
			case 2:
				a.smp.ask = -1
				a.samplerOpen(smpTape)
			}
			return
		}
		if a.pui.track || isFxPage(a.pui.page) { // the effect pages: left / right turn the page
			if b == 0 {
				a.fxStep(-1)
			} else {
				a.fxStep(1)
			}
			return
		}
		s := a.pslot(i)
		switch a.pui.page {
		case pageEnv:
			switch b {
			case 0:
				if a.shift { // 0.16.1: its role in the MUTE GROUP
					a.util.shiftUsed = true
					if s.Group == 0 {
						a.say("NO MUTE GROUP  ·  SHIFT + K3 PUTS THE PAD IN ONE FIRST")
						break
					}
					s.Role = (s.Role + 1) % len(roleNames)
					a.padSend(i)
					a.padsChanged()
					a.say(fmt.Sprintf("%s IN MUTE GROUP %s: %s  ·  %s", slotName(i), groupName(s.Group), roleNames[s.Role], roleHint[s.Role]))
					break
				}
				s.Env.Mode = (s.Env.Mode + 1) % len(smpMotions)
				a.padSend(i)
				a.padsChanged()
				a.say(fmt.Sprintf("%s: %s", slotName(i), smpMotions[s.Env.Mode]))
			case 2:
				a.pui.page = pageTrim
				a.say("TRIM  ·  K1: IN  ·  K2: ZOOM  ·  K3: OUT  ·  DATA: NUDGE")
			}
		case pageTrim: // 0.9.32: the buttons only change pages; K1 / K3 move IN / OUT
			switch b {
			case 0: // 0.11.1: RTS on this pad's sound (SHIFT: back to ENV)
				if a.shift && !a.in.prts {
					a.util.shiftUsed = true
					a.pui.page = pageEnv
					a.say("ENV")
					break
				}
				a.prtsToggle()
			case 2:
				if a.shift && !a.in.prts { // 0.15.8: SNAP (was SHIFT + K2, now SCROLL)
					a.util.shiftUsed = true
					a.pui.snap = !a.pui.snap
					a.say(map[bool]string{true: "SNAP: ZERO CROSSINGS (NO CLICKS)", false: "SNAP OFF"}[a.pui.snap])
					break
				}
				a.pui.page = pageTune
				a.say("TUNE")
			}
		case pageTune:
			switch b {
			case 0:
				s.Rev = !s.Rev
				a.padSend(i)
				a.padsChanged()
				a.say(map[bool]string{true: "REVERSE", false: "FORWARD"}[s.Rev])
			case 2: // 0.9.49: on to KEY (then the effects)
				a.pui.page = pageKey
				a.say("KEY  ·  THE PADS PLAY " + s.Name + " UP THE KEYS  ·  K1 OCTAVE  ·  K2 SCALE  ·  K3 ROOT")
			}
		case pageKey:
			switch b {
			case 0:
				a.pui.page = pageTune
				a.say("TUNE")
			case 2:
				a.pui.page = pageEQ
				a.say("EQ  ·  K1 LOW  ·  K2 MID  ·  K3 HIGH  ·  SHIFT: FREQUENCIES")
			}
			a.paintPads()
		}
	}
}

func (a *app) smpPush() {
	if a.in.prts && a.smp.view == smpShaper { // 0.11.8: RTS on a pad: PUSH sets the grabbed mark
		if a.shift { // 0.15.8: SHIFT + PUSH: FOLLOW, as on TRIM
			a.prtsFollowToggle()
			return
		}
		if a.in.prtsMake { // 0.16.0: keep what MAKE cut
			a.makeKeep()
			return
		}
		a.prtsPush()
		return
	}
	if a.smp.view == smpShaper && a.pui.page == pageKey && !a.pui.track && a.smp.ask < 0 { // 0.9.52 KEY: keep as keys
		if !a.pslot(a.padSel()).empty() {
			a.keyKeep()
		}
		return
	}
	switch a.smp.view {
	case smpTape:
		a.browseLoad(a.shift)
	case smpBanks, smpMap:
		a.samplerOpen(smpShaper)
	case smpShaper:
		if a.pui.page == pageTrim && a.shift { // 0.18.3: SHIFT + PUSH shows the whole sound (was FOLLOW)
			a.util.shiftUsed = true
			a.pui.zoom, a.pui.panOn, a.pui.follow = 1, false, false
			a.say("ZOOM: ALL")
		} else if a.pui.page == pageTrim { // 0.18.3: PUSH: DATA moves the playhead / zooms around it
			a.pui.dataZoom = !a.pui.dataZoom
			a.pui.follow = false
			a.say(map[bool]string{true: "DATA: ZOOM AROUND THE PLAYHEAD  ·  PUSH: BACK TO THE PLAYHEAD", false: "DATA: MOVE THE PLAYHEAD  ·  THE PAD PLAYS FROM IT  ·  PUSH: ZOOM"}[a.pui.dataZoom])
		} else if a.pui.page == pageEnv { // 0.13.4
			a.pui.envZ = 1
			a.say("ZOOM: ALL")
		}
	case smpRecIn:
		if time.Since(a.in.menuAt) < 2500*time.Millisecond { // 0.9.32: PUSH picks the input, it doesn't record
			a.in.menuAt = time.Time{}
			a.say("INPUT  ·  " + inNames[a.inSrc()])
			a.dirty = true
			return
		}
		if a.shift { // 0.9.49: MONITOR stays on outside SAMPLE IN
			a.inKeepToggle()
			return
		}
		a.inMonToggle() // 0.9.48: PUSH: MONITOR on / off
	}
}

// smpData: DATA turns in the sampler (d2: 1 = +1, 127 = -1)
func (a *app) smpData(d2 byte) {
	d := 1
	if d2 > 64 {
		d = -1
	}
	if a.in.prts && a.smp.view == smpShaper { // 0.11.3: RTS on a pad (0.11.8: DATA zooms / moves the grabbed mark)
		a.prtsData(d)
		return
	}
	switch a.smp.view {
	case smpRecIn: // DATA opens the INPUT list (0.9.32), then moves it
		a.inNext(d)
	case smpTape:
		if n := len(a.pui.bents); n > 0 {
			a.pui.bidx = max(0, min(n-1, a.pui.bidx+d*a.padAccel()))
		}
	case smpBanks:
		a.setPadBank(a.pads.bank + d)
		a.paintPads()
	case smpMap: // 0.13.4: pads pick the pad; DATA no longer scrolls through them
	case smpShaper:
		if a.pui.page == pageEnv && a.smp.ask < 0 { // 0.13.4: DATA zooms the wave; SHIFT + DATA moves it
			if a.shift {
				a.util.shiftUsed = true
				t0, t1 := a.envTarget()
				a.envSetView(t0+(t1-t0)*0.08*float64(d*a.padAccel()), t1-t0)
			} else {
				a.envZoom(d * a.padAccel())
			}
			break
		}
		if a.pui.page == pageTrim && a.smp.ask < 0 { // 0.18.3: DATA never moves IN / OUT (K1 / K3 do)
			a.trimData(d)
			break
		}
		// 0.13.4: the other pages: DATA no longer steps from pad to pad
		// (press a pad to pick it)
	}
	a.dirty = true
}

// envTarget: the ENV view DATA has chosen (0.13.4)
func (a *app) envTarget() (float64, float64) {
	z := a.pui.envZ
	if z <= 0 || z >= 1 {
		return 0, 1
	}
	p := math.Max(0, math.Min(1-z, a.pui.envP))
	return p, p + z
}

func (a *app) envSetView(p, z float64) {
	z = math.Max(0.0015, math.Min(1, z))
	a.pui.envZ, a.pui.envP = z, math.Max(0, math.Min(1-z, p))
}

// envZoom: in (d > 0) or out, on the point of the knob touched last, which
// keeps its place on the screen
func (a *app) envZoom(d int) {
	t0, t1 := a.envTarget()
	z := t1 - t0
	nz := math.Max(0.0015, math.Min(1, z*math.Pow(1.18, -float64(d))))
	at := math.Max(t0, math.Min(t1, a.pui.envNode))
	f := (at - t0) / z
	np := at - f*nz
	// 0.13.6: close to an end of the sound, hold on that end: zooming on
	// ATTACK keeps the very start of the sound on the left edge instead of
	// creeping a few ms in and cutting the onset off
	if np < nz*0.25 {
		np = 0
	} else if np+nz > 1-nz*0.25 {
		np = 1 - nz
	}
	a.envSetView(np, nz)
	if nz >= 1 {
		a.pui.envZ = 1
	}
	a.say("ENV ZOOM " + zoomTimes(1/nz) + "  ·  SHIFT + DATA: MOVE  ·  PUSH: ALL")
}

func zoomTimes(x float64) string {
	if x < 9.95 {
		return fmt.Sprintf("%.1fX", x)
	}
	return fmt.Sprintf("%.0fX", x)
}

func (a *app) padAccel() int {
	dt := time.Since(a.pui.dataAt)
	a.pui.dataAt = time.Now()
	switch {
	case dt < 25*time.Millisecond:
		return 8
	case dt < 45*time.Millisecond:
		return 4
	case dt < 80*time.Millisecond:
		return 2
	}
	return 1
}

// ---------------------------------------------------------------- pads

func (a *app) smpPad(idx int, vel byte, on bool) {
	if a.smp.view == smpTape { // SAMPLE SELECT: a pad picks where the sound goes
		if on {
			a.smp.sel = idx
			a.say("IT GOES ONTO " + slotName(a.padSel()))
			a.paintPads()
		}
		return
	}
	if a.keyPad(idx, vel, on) { // 0.9.49 KEY
		return
	}
	if a.in.prts && a.smp.view == smpShaper { // 0.11.1: RTS on a pad: taps cut its sound
		if on {
			a.prtsPad(idx)
		}
		return
	}
	if a.smp.view == smpRecIn { // 0.9.49: the pad sampled onto records / stops; another pad is the new target
		if !on {
			return
		}
		if a.in.rts { // 0.10.2: RTS: the pad gets the slice from here
			a.rtsPad(idx)
			return
		}
		switch {
		case idx == a.smp.sel:
			a.recInToggle()
		case a.pads.recOn:
			a.say("RECORDING ONTO " + slotName(a.padSel()) + "  ·  HIT IT TO STOP")
		default:
			a.smp.sel = idx
			a.say("SAMPLE IN ONTO " + slotName(a.padSel()) + "  ·  HIT IT AGAIN TO RECORD")
		}
		a.paintPads()
		a.dirty = true
		return
	}
	i := a.slotIdx(idx)
	rec := a.sq.recArm && a.sq.playing
	t := a.sampleTrack() // 0.9.28: the sample track; 0.11.0: the note of the pad on its bank
	note := padNote(i)
	if !on {
		if a.smp.held[idx] {
			if rec {
				a.dsp.lines([]string{fmt.Sprintf("U %d", t), fmt.Sprintf("r %d", note), fmt.Sprintf("U %d", a.proj.Track)})
			} else {
				a.dsp.send("PO %d", i)
			}
		}
		a.smp.held[idx] = false
		a.smpPaintPad(idx)
		a.dirty = true
		return
	}
	if on && a.sq.eraseHeld && a.smp.view != smpRecIn { // ERASE + pad: empty it (twice)
		if a.pui.clearPad == i && time.Since(a.pui.clearArm) < 3*time.Second {
			a.padClear(i)
			a.pui.clearArm = time.Time{}
			a.say(slotName(i) + " EMPTIED")
		} else if !a.pslot(i).empty() {
			a.pui.clearPad, a.pui.clearArm = i, time.Now()
			a.say("ERASE + " + slotName(i) + " AGAIN: EMPTY IT")
		}
		a.paintPads()
		return
	}
	a.smp.sel = idx
	s := a.pslot(i)
	if s.empty() {
		if a.smp.view == smpShaper || a.smp.view == smpBanks {
			a.smp.ask = idx
			if a.smp.view == smpBanks {
				a.smpEnter(smpShaper)
			}
		}
		a.paintPads()
		a.dirty = true
		return
	}
	if a.smp.view == smpShaper {
		a.smp.ask = -1
	}
	v := float64(vel) / 127
	if rec {
		a.dsp.lines([]string{fmt.Sprintf("U %d", t), fmt.Sprintf("R %d %.3f", note, v), fmt.Sprintf("U %d", a.proj.Track)})
	} else if off := a.trimPlayFrom(i); off > 0 { // 0.18.3: on TRIM the pad plays from the playhead
		a.dsp.send("PN %d %.3f %.4f", i, v, off)
	} else {
		a.dsp.send("PN %d %.3f", i, v)
	}
	a.smp.hitAt[idx], a.smp.held[idx] = time.Now(), true
	if s.Env.Mode == 3 { // ONESHOT LOOP: the engine starts or stops it; the screen follows
		a.smp.latched[idx] = !a.smp.latched[idx]
		if !a.smp.latched[idx] {
			a.smp.hitAt[idx] = time.Time{}
			a.say(slotName(i) + "  ·  LOOP STOPPED")
		} else {
			a.say(slotName(i) + "  ·  LOOPING  ·  HIT AGAIN TO STOP")
		}
	} else {
		a.smp.latched[idx] = false
	}
	a.proj.Tracks[t].Note = note // new steps on the sample track use the last pad hit
	a.sq.flash[t] = time.Now()
	a.addHit(t, i, v, max(0, a.sq.posStep), 16)
	a.paintPads()
	a.animate(time.Now().Add(400 * time.Millisecond))
	a.dirty = true
}

func (a *app) smpPaintPad(i int) {
	s := a.pslot(a.slotIdx(i))
	c := tcol(a.pads.bank % 8)
	r, g, b := byte(c>>16)>>1, byte(c>>8)>>1, byte(c)>>1
	switch {
	case a.smp.held[i]:
		a.padColour(i, 127, 127, 127)
	case s.empty():
		if i == a.smp.sel {
			a.padColour(i, 14, 14, 14)
		} else {
			a.padColour(i, 2, 2, 2)
		}
	case i == a.smp.sel:
		a.padColour(i, min(127, r+40), min(127, g+40), min(127, b+40))
	default:
		a.padColour(i, r/3, g/3, b/3)
	}
}

func (a *app) smpPaintPads() {
	if a.smp.view == smpRecIn && a.in.rts || a.smp.view == smpShaper && a.in.prts { // 0.10.2 (0.11.1: and on a pad)
		a.rtsPaintPads()
		return
	}
	if a.smp.view == smpShaper && a.pui.page == pageKey && !a.pui.track && a.smp.ask < 0 { // 0.9.49
		a.paintKeyPads()
		return
	}
	for i := 0; i < 16; i++ {
		a.smpPaintPad(i)
		if a.pcopy.on && a.pcopy.src >= 0 && a.slotIdx(i) == a.pcopy.src { // 0.9.48: the pad being copied
			a.padColour(i, 127, 127, 127)
		}
		if a.smp.view == smpRecIn && i == a.smp.sel { // 0.9.49: the pad that records
			r, g, b := a.recInPadColour()
			a.padColour(i, r, g, b)
		}
	}
}

// ---------------------------------------------------------------- knobs

// puiSane (0.9.49): TRACK has only the effect pages. 0.9.48 crashed
// (index out of range in drawPadFx) when SAMPLE opened ENV with TRACK on.
func (a *app) puiSane() {
	if a.pui.track && !isFxPage(a.pui.page) {
		a.pui.page = pageEQ
	}
}

func (a *app) smpKnob(k, delta int) {
	a.puiSane()
	a.ui.touchKey, a.ui.touchAt = fmt.Sprintf("smp%d", k), time.Now()
	a.smp.acc2 = k
	i := a.padSel()
	s := a.pslot(i)
	switch a.smp.view {
	case smpTape:
		a.browseKnob(k, delta)
		return
	case smpRecIn: // 0.9.31: K1 GAIN, K2 MONITOR
		a.inKnob(k, delta)
		return
	case smpShaper:
		if a.pui.track || (isFxPage(a.pui.page) && a.smp.ask < 0) { // 0.9.46: the effect pages
			a.fxKnob(k, delta)
			return
		}
		if a.smp.ask >= 0 {
			a.say("THIS PAD IS EMPTY  ·  LEFT: SAMPLE IN  ·  RIGHT: SAMPLE SELECT")
			return
		}
	default:
		return
	}
	switch a.pui.page {
	case pageEnv:
		e := &s.Env
		pick := func(name string, v *float64) { // 0.9.28: pick-up
			if n, ok := a.knobPick(k, delta, fmt.Sprintf("pad%d:%s", i, name), *v); ok {
				*v = n
			}
		}
		switch {
		case k == 0 && a.shift: // 0.16.1 VOICES: MONO, POLY 2 / 4 / 8
			vi := 0
			for j, n := range padVoices {
				if max(1, s.Poly) >= n {
					vi = j
				}
			}
			v := float64(vi) / float64(len(padVoices)-1)
			pick("V", &v)
			if n := padVoices[int(math.Round(v*float64(len(padVoices)-1)))]; n != max(1, s.Poly) {
				s.Poly = n
				a.say(slotName(i) + " " + voicesName(n) + map[bool]string{true: "  ·  A HIT CUTS ITS LAST", false: "  ·  ITS HITS RING ON"}[n == 1])
			}
		case k == 0:
			pick("A", &e.A)
		case k == 1 && a.shift:
			pick("S", &e.S)
		case k == 1:
			pick("D", &e.D)
		case k == 2 && a.shift: // 0.9.43 MUTE GROUP: OFF, 1-8
			g := float64(s.Group) / 8
			pick("G", &g)
			if ng := int(math.Round(g * 8)); ng != s.Group {
				s.Group = ng
				a.say("MUTE GROUP " + groupName(ng))
			}
		case k == 2:
			pick("R", &e.R)
		}
		a.smp.envKnob, a.smp.envSus = k, k == 1 && a.shift
	case pageTrim: // 0.15.8: K1 IN, K2 ZOOM (SHIFT: SCROLL), K3 OUT (cutknobs.go)
		if a.in.prts { // 0.11.1 RTS on the pad: the same knobs on START / END
			if a.in.prtsMake { // 0.16.0: MAKE: K1 how, K2 how much
				a.makeKnob(k, delta)
				return
			}
			a.prtsCutKnob(k, delta)
			return
		}
		a.trimKnob(k, delta)
	case pageKey:
		a.keyKnob(k, delta)
		return
	case pageTune:
		key := func(name string) string { return fmt.Sprintf("pad%d:%s", i, name) }
		switch { // 0.9.28: pick-up, then the knob's whole range
		case k == 0 && a.shift:
			if n, ok := a.knobPick(k, delta, key("pan"), s.Pan); ok {
				s.Pan = n
			}
		case k == 0:
			if n, ok := a.knobPick(k, delta, key("pitch"), (s.Pitch+24)/48); ok {
				s.Pitch = math.Round(n*48 - 24)
			}
		case k == 1:
			if n, ok := a.knobPick(k, delta, key("fine"), (s.Fine+100)/200); ok {
				s.Fine = math.Round(n*200 - 100)
			}
		case k == 2 && a.sq.recArm && a.sq.playing: // 0.17.2: SEQ RECORD rides the LEVEL as automation
			if !a.pui.recLvlOn || a.pui.recLvlSlot != i {
				a.pui.recLvlOn, a.pui.recLvlSlot, a.pui.recLvl = true, i, s.Level
			}
			if n, ok := a.knobPick(k, delta, key("level"), a.pui.recLvl/1.5); ok {
				a.pui.recLvl = n * 1.5
				a.dsp.send("TLT %d pad_level %g", slotTrack(i), padLevelLock(i, a.pui.recLvl))
				a.say(fmt.Sprintf("%s LEVEL %d  ·  RECORDING", slotName(i), int(a.pui.recLvl*99/1.5+0.5)))
			}
			a.dirty = true
			return
		case k == 2:
			if n, ok := a.knobPick(k, delta, key("level"), s.Level/1.5); ok {
				s.Level = n * 1.5
			}
		}
	}
	a.padSend(i)
	a.padsChanged()
	a.dirty = true
}

func (a *app) trimZoom() float64 {
	if a.pui.zoom <= 0 {
		return 1
	}
	return a.pui.zoom
}

func (a *app) trimHeight() float64 { return math.Max(1, a.pui.height) }

// trimMove: DATA moves IN or OUT (big moves = a 60th of the view; fine = a 1200th)
// trimMarker moves IN (out false) or OUT: a knob step is 1/60 of the view,
// fine (SHIFT + DATA) 1/1200 of it. The view zooms around the marker moved last.
func (a *app) trimMarker(out bool, clicks int, fine bool) {
	i := a.padSel()
	s := a.pslot(i)
	a.pui.trimOut, a.pui.trimSet = out, true
	a.pui.markAt = time.Now()
	a.pui.trigPH = false // 0.18.5
	a.pui.panOn = false  // 0.12.9: the view follows the marker again
	step := a.trimZoom() / 60
	if fine {
		step = a.trimZoom() / 1200
	}
	mv := float64(clicks) * step
	taken := a.padTaken(i)
	if a.pui.trimOut {
		s.Out = math.Max(s.In+0.002, math.Min(1, s.Out+mv))
		if a.pui.snap && taken > 0 {
			s.Out = math.Max(s.In+0.002, math.Min(1, (wavZero(s.Path, s.Start+s.Out*taken)-s.Start)/taken))
		}
	} else {
		s.In = math.Max(0, math.Min(s.Out-0.002, s.In+mv))
		if a.pui.snap && taken > 0 {
			s.In = math.Max(0, math.Min(s.Out-0.002, (wavZero(s.Path, s.Start+s.In*taken)-s.Start)/taken))
		}
	}
	a.pui.trimSet = true
	a.padSend(i)
	a.padsChanged()
}

// ---------------------------------------------------------------- SAMPLE IN

func (a *app) recInToggle() {
	i := a.padSel()
	if a.pads.recOn {
		if a.pads.recStop { // 0.9.34: asked already (the 20 s limit asked on every redraw)
			return
		}
		a.pads.recStop, a.pads.stopAt = true, time.Now()
		a.dsp.send("PRECSTOP %s", a.pui.recPath)
		a.say("STOPPED  ·  SAVING " + slotName(i) + " TO THE CARD")
		a.paintPads()
		return
	}
	dir := filepath.Join(os.Getenv("FMSTEP_SD"), "FMSTEP", "samples", "recorded")
	if os.Getenv("FMSTEP_SD") == "" {
		dir = filepath.Join(a.user, "recorded")
	}
	os.MkdirAll(dir, 0755)
	n := 1
	for {
		p := filepath.Join(dir, fmt.Sprintf("%s %03d.wav", slotName(i), n))
		if _, err := os.Stat(p); err != nil {
			a.pui.recPath = p
			break
		}
		n++
	}
	a.pads.recSlot, a.pads.recOn, a.pads.recStart, a.pads.recStop = i, true, time.Now(), false
	a.dsp.pads.mu.Lock()
	a.dsp.pads.recLen = 0
	a.dsp.pads.mu.Unlock()
	// 0.9.48: K3 LENGTH: the engine stops writing at exactly that many frames
	frames := 0
	if inLens[a.inLen()].beats > 0 {
		frames = int(math.Round(a.inLenSecs() * 48000))
	}
	a.pads.recFrames = frames
	trig := a.inTrig(frames) // 0.16.2: SHIFT + K3 START (AUTO: a set length on the first hit)
	a.pads.recTrig = trig
	a.dsp.pads.mu.Lock()
	a.dsp.pads.recWait = trig > 0
	a.dsp.pads.mu.Unlock()
	a.dsp.send("PREC %d %d %d", i, frames, trig)
	switch {
	case frames > 0:
		a.say(fmt.Sprintf("%s ONTO %s  ·  STARTS %s, STOPS BY ITSELF", inLens[a.inLen()].name, slotName(i), a.inTrigText(trig)))
	case trig > 0:
		a.say("RECORDING ONTO " + slotName(i) + "  ·  STARTS " + a.inTrigText(trig) + "  ·  HIT IT AGAIN TO STOP")
	default:
		a.say("RECORDING ONTO " + slotName(i) + "  ·  HIT IT AGAIN TO STOP (UP TO 5 MIN)")
	}
	bpm, heard := a.inBpm()
	a.log("PAD_REC_START %s input=%s gain_db=%.1f length=%s frames=%d start=%s bpm=%.1f heard=%t eq=%t", slotName(i), inNames[a.inSrc()], a.char["in_gain"], inLens[a.inLen()].name, frames, inTrigSay[trig], bpm, heard, a.inEqOn())
	a.paintPads()
}

// ---------------------------------------------------------------- SAMPLE SELECT

func (a *app) cardRoot() string {
	if r := os.Getenv("FMSTEP_SD"); r != "" {
		// 0.12.4: on HS Boot FMSTEP_SD is a RAM folder holding only a link to
		// the card's FMSTEP; the browser's top is the card itself.
		if a.pui.broot == "" || a.pui.brootFor != r {
			a.pui.broot, a.pui.brootFor = cardRootOf(r), r
		}
		return a.pui.broot
	}
	return a.user
}

// takesDir: the MIXTAPE folder as the browser sees it (under the real card).
func (a *app) takesDir() string { return filepath.Join(a.cardRoot(), "FMSTEP", "MIXTAPE") }

// inCard: dir is the card's top or under it.
func (a *app) inCard(dir string) bool {
	rel, err := filepath.Rel(a.cardRoot(), dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// browseScan lists the browser's folder. 0.9.30: the folder is read in the
// background (cardio.go); until it arrives the list says so (bwait) and
// puiTick builds it.
func (a *app) browseScan() {
	if a.pui.bdir == "" {
		a.pui.bdir = filepath.Join(a.cardRoot(), "FMSTEP", "samples")
	}
	if !a.inCard(a.pui.bdir) { // 0.12.4: a path through the HS Boot link: the same folder on the card
		if r, err := filepath.EvalSymlinks(a.pui.bdir); err == nil && a.inCard(r) {
			a.pui.bdir = r
		} else {
			a.pui.bdir, a.pui.bidx = filepath.Join(a.cardRoot(), "FMSTEP", "samples"), 0
		}
	}
	ents, err, ok := cio.Dir(a.pui.bdir)
	if !ok {
		a.pui.bwait = true
		return
	}
	if err != nil { // gone or unreadable: back to the top of the card
		if filepath.Clean(a.pui.bdir) != filepath.Clean(a.cardRoot()) {
			a.pui.bdir, a.pui.bidx, a.pui.bents = a.cardRoot(), 0, nil
			a.browseScan()
			return
		}
	}
	a.pui.bwait = false
	var dirs, files []browseEnt
	for _, e := range ents {
		n := e.Name()
		if strings.HasPrefix(n, ".") || n == "System Volume Information" {
			continue
		}
		p := filepath.Join(a.pui.bdir, n)
		isDir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 { // 0.12.4: a linked folder is a folder
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				isDir = true
			}
		}
		switch {
		case isDir:
			dirs = append(dirs, browseEnt{name: n, dir: true, path: p})
		case strings.EqualFold(filepath.Ext(n), ".wav"):
			files = append(files, browseEnt{name: n, path: p})
		case strings.EqualFold(filepath.Ext(n), projExt): // 0.20.0
			files = append(files, browseEnt{name: n, kit: true, proj: true, path: p})
		case strings.EqualFold(filepath.Ext(n), ".json") && (filepath.Base(a.pui.bdir) == "kits" || strings.EqualFold(n, "kit.json")): // 0.16.4: an export's kit
			files = append(files, browseEnt{name: n, kit: true, path: p})
		}
	}
	less := func(l []browseEnt) {
		sort.Slice(l, func(i, j int) bool { return strings.ToLower(l[i].name) < strings.ToLower(l[j].name) })
	}
	less(dirs)
	less(files)
	if strings.EqualFold(filepath.Base(a.pui.bdir), "MIXTAPE") { // 0.12.3: takes, newest first, by when they were recorded
		for i := range files {
			files[i].num, files[i].when = takeWhen(files[i].path)
			files[i].take = true
		}
		sort.SliceStable(files, func(i, j int) bool {
			if !files[i].when.Equal(files[j].when) {
				return files[i].when.After(files[j].when)
			}
			return files[i].num > files[j].num
		})
	}
	all := []browseEnt{}
	if filepath.Clean(a.pui.bdir) != filepath.Clean(a.cardRoot()) {
		all = append(all, browseEnt{name: "..", dir: true, path: filepath.Dir(a.pui.bdir)})
	}
	// 0.12.4: MIXTAPE TAKES is pinned at the top of every other folder
	if !strings.EqualFold(filepath.Base(a.pui.bdir), "MIXTAPE") {
		all = append(all, browseEnt{name: "MIXTAPE TAKES", dir: true, pin: true, path: a.takesDir()})
	}
	a.pui.bents = append(append(all, dirs...), files...)
	if a.pui.bwant != "" {
		for k, e := range a.pui.bents {
			if e.name == a.pui.bwant {
				a.pui.bidx = k
			}
		}
		a.pui.bwant = ""
	}
	a.pui.bidx = max(0, min(len(a.pui.bents)-1, a.pui.bidx))
	a.pui.bscan = time.Now()
}

// puiTick (0.9.30): finish what waited for the card — a folder being read,
// or LISTEN / ONTO THE PAD waiting for the file's length.
func (a *app) puiTick() {
	a.ppWatchSync() // 0.13.1
	if a.smp.view != smpTape {
		a.pui.bpend = ""
		return
	}
	if a.pui.bwait {
		a.browseScan()
	}
	if a.pui.bpend == "" {
		return
	}
	e, ok := a.browseSel()
	if !ok || e.path != a.pui.bpath {
		a.pui.bpend = "" // moved on to another file
		return
	}
	if _, ok := cio.Seconds(e.path); !ok {
		return
	}
	act := a.pui.bpend
	a.pui.bpend = ""
	switch act {
	case "listen":
		a.browseListen()
	case "load":
		a.browseLoad(false)
	case "chop":
		a.browseLoad(true)
	}
	a.dirty = true
}

// browseWait: the file's length isn't known yet; act when it is.
func (a *app) browseWait(act string, e browseEnt) {
	a.pui.bpend, a.pui.bpath = act, e.path
	a.say("READING THE FILE...")
}

func (a *app) browseSel() (browseEnt, bool) {
	if a.pui.bidx < 0 || a.pui.bidx >= len(a.pui.bents) {
		return browseEnt{}, false
	}
	return a.pui.bents[a.pui.bidx], true
}

// browseTakes: open MIXTAPE with the newest take picked (after "..").
func (a *app) browseTakes() {
	a.pui.bdir, a.pui.bents, a.pui.bwant = a.takesDir(), nil, ""
	a.pui.bidx = 1
	a.browseScan()
}

func (a *app) browseUp() {
	if filepath.Clean(a.pui.bdir) == filepath.Clean(a.cardRoot()) {
		a.say("THIS IS THE TOP OF THE CARD")
		return
	}
	a.pui.bwant = filepath.Base(a.pui.bdir) // selected again once the folder is read
	a.pui.bdir, a.pui.bents = filepath.Dir(a.pui.bdir), nil
	a.browseScan()
}

// browseFile: the picked file's length, and the part to take (reset per
// file). 0.9.30: from the cache; ok is false until the header has been read.
func (a *app) browseFile(e browseEnt) (float64, bool) {
	total, ok := cio.Seconds(e.path)
	if !ok {
		return 0, false
	}
	if a.pui.bfor != e.path {
		a.pui.bfor, a.pui.bstart, a.pui.bwin = e.path, 0, math.Min(total, padWinDflt)
		a.pui.bv0, a.pui.bvz, a.pui.bend, a.pui.bpk = 0, 0, false, nil
	}
	return total, true
}

func (a *app) browseKnob(k, delta int) {
	e, ok := a.browseSel()
	if !ok || e.dir || e.kit {
		return
	}
	total, known := a.browseFile(e)
	if !known {
		return
	}
	a.browseCutKnob(e.path, total, k, delta)
	a.dirty = true
}

func (a *app) browseListen() {
	e, ok := a.browseSel()
	if !ok || e.dir || e.kit {
		return
	}
	if a.mt.playing && a.mt.playPath == e.path {
		a.mtListenStop()
		return
	}
	if _, known := a.browseFile(e); !known {
		a.browseWait("listen", e)
		return
	}
	a.mtListen(e.path, a.pui.bstart)
	a.say("LISTENING  ·  MIDDLE: STOP")
}

// browseLoad: push / right button. A folder opens; a WAV goes onto the pad
// (SHIFT: chopped over the bank's 16 pads); a kit loads.
func (a *app) browseLoad(chop bool) {
	e, ok := a.browseSel()
	if !ok {
		return
	}
	switch {
	case e.dir:
		if e.name == ".." {
			a.browseUp()
			return
		}
		if e.pin {
			os.MkdirAll(e.path, 0755)
			a.browseTakes()
			return
		}
		a.pui.bdir, a.pui.bidx, a.pui.bents = e.path, 0, nil
		a.browseScan()
		return
	case e.proj: // 0.20.0: open the project
		a.projOpenBrowsed(e.path)
		return
	case e.kit:
		b, err := os.ReadFile(e.path)
		var had [padSlots]bool
		for i := range a.pads.s {
			had[i] = !a.pads.s[i].empty()
		}
		if err != nil || !a.kitApply(b) {
			a.say("CAN'T READ THAT KIT")
			return
		}
		a.kitFromFolder(e.path) // 0.16.4: an exported kit's samples are next to it
		for i := range a.pads.s {
			if had[i] || !a.pads.s[i].empty() { // 0.11.0: only the slots that change
				a.padLoad(i)
			}
		}
		a.padsChanged()
		a.say("KIT " + strings.ToUpper(strings.TrimSuffix(e.name, ".json")) + " LOADED")
		a.samplerOpen(smpBanks)
		return
	}
	a.mtListenStop()
	if _, known := a.browseFile(e); !known {
		a.browseWait(map[bool]string{true: "chop", false: "load"}[chop], e)
		return
	}
	if chop { // CHOP: 16 equal pieces of the part, one per pad of the bank
		a.browseChop(e.path)
		return
	}
	i := a.padSel()
	a.padAssign(i, e.path, a.pui.bstart, a.pui.bwin)
	a.say(fmt.Sprintf("%s ONTO %s", strings.ToUpper(strings.TrimSuffix(e.name, filepath.Ext(e.name))), slotName(i)))
	a.pui.page = pageEnv
	a.samplerOpen(smpShaper)
}

// browseChop (0.15.8): SHIFT + PUSH: the part onto pad 1, cut into slices
// over the bank's pads, opened in the CUT editor (RTS on pad 1, TRIM): the
// slices play from their pads at once, and K1 / K3 move their starts and
// ends before you keep them. Pad 1 takes slice 1 when RTS ends (it was 16
// fixed pieces, each trimmed on its own). 0.16.0: it opens in MAKE, cut on
// the hits (or the way used last).
func (a *app) browseChop(path string) {
	a.prtsEnd()
	src := a.slotIdx(0)
	a.padAssign(src, path, a.pui.bstart, a.pui.bwin)
	s := a.pslot(src)
	s.Group = 1 // 0.9.43: the chops of a break cut each other (MUTE GROUP 1; SHIFT + K3 on ENV; the slices take it)
	a.padSend(src)
	a.smp.sel = 0
	a.samplerOpen(smpShaper)
	a.pui.page = pageTrim
	a.prtsToggle() // RTS on pad 1 ...
	a.makeToggle() // 0.16.0: ... cut the way MAKE was set last (HITS at first)
	a.log("CHOP_EDIT src=%s path=%s start=%.3f len=%.3f", slotName(src), path, a.pui.bstart, a.pui.bwin)
}

// ---------------------------------------------------------------- drawing

func (a *app) drawSampler(c *gfx.Canvas) {
	a.padsTick()
	a.puiSane()
	switch a.smp.view {
	case smpTape:
		a.drawBrowser(c)
	case smpBanks:
		a.drawBanks(c)
	case smpRecIn:
		a.drawRecIn(c)
	case smpMap:
		a.drawPadMap(c)
	default:
		switch {
		case a.in.prts: // 0.11.1: RTS on a pad's sound
			a.drawPadRTS(c)
		case a.pui.track: // 0.9.46: the track's effects (any pad, even an empty one)
			a.drawPadFx(c)
		case a.smp.ask >= 0:
			a.drawPadEmpty(c)
		case isFxPage(a.pui.page):
			a.drawPadFx(c)
		case a.pui.page == pageTrim:
			a.drawTrim(c)
		case a.pui.page == pageTune:
			a.drawTune(c)
		case a.pui.page == pageKey:
			a.drawKeyPage(c)
		default:
			a.drawShaper(c)
		}
	}
	a.animate(time.Now().Add(120 * time.Millisecond))
}

// page tabs on the title row: ENV · TRIM · TUNE
func (a *app) padTitle(c *gfx.Canvas, i int) {
	s := a.pslot(i)
	c.Text(10, 46, padName(i), gfx.Big, uText, gfx.Left|gfx.Mid) // 0.11.1: the header names the track
	name := s.Name
	if len(name) > 5 { // 0.9.49: eight tabs now
		name = name[:5]
	}
	if s.loading {
		name += "  ·  LOADING"
	}
	c.Text(64, 47, name, gfx.Small, uDim, gfx.Left|gfx.Mid)
	segTabs(c, 310, 46, pageTabs, a.pui.page, uText)
}

func (a *app) padPlaying(idx int) float64 {
	// 0.13.1: the engine says where the sound is (loops, keyed notes, release
	// tails, sequencer hits all exactly); the clock below is only the fallback
	if a.dsp != nil && a.ppWatch >= 0 && a.ppWatch == a.slotIdx(idx) {
		d := &a.dsp.pads
		d.mu.Lock()
		sl, pos, at := d.ppSlot, d.ppPos, d.ppAt
		d.mu.Unlock()
		if sl == a.ppWatch && !at.IsZero() && time.Since(at) < 400*time.Millisecond {
			return pos // -1: not sounding
		}
		if !at.IsZero() && sl == a.ppWatch && pos < 0 {
			return -1
		}
	}
	if a.smp.hitAt[idx].IsZero() {
		return -1
	}
	s := a.pslot(a.slotIdx(idx))
	dur := s.secs()
	t := time.Since(a.smp.hitAt[idx]).Seconds()
	if (s.Env.Mode == 2 && a.smp.held[idx] || s.Env.Mode == 3 && a.smp.latched[idx]) && dur > 0 {
		return math.Mod(t, dur) / dur
	}
	if dur <= 0 || t > dur || (s.Env.Mode >= 1 && !a.smp.held[idx] && t > envRms(s.Env.R)/1000+0.03) {
		return -1
	}
	return t / dur
}

// trimmed part of the pad's peaks, resampled to cols
func (a *app) padWave(i, cols int) []float64 {
	p := a.padPeaks(i)
	s := a.pslot(i)
	if len(p) < 2 {
		return nil
	}
	out := make([]float64, cols)
	for k := range out {
		t := s.In + (s.Out-s.In)*float64(k)/float64(cols-1)
		x := t * float64(len(p)-1)
		j := int(x)
		f := x - float64(j)
		v := p[min(j, len(p)-1)]
		if j+1 < len(p) {
			v += (p[j+1] - v) * f
		}
		out[k] = v
	}
	if s.Rev {
		for l, r := 0, cols-1; l < r; l, r = l+1, r-1 {
			out[l], out[r] = out[r], out[l]
		}
	}
	return out
}

// ENV: the wave coloured by the envelope stage
func (a *app) drawShaper(c *gfx.Canvas) {
	i := a.padSel()
	s := a.pslot(i)
	e := s.Env
	btnLegend(c, [3]string{smpMotions[e.Mode], "TRACK", "TRIM"}, 0)
	a.padTitle(c, i)
	x0, y0, w, h := 8.0, 58.0, 304.0, 116.0
	glass(c, x0, y0, w, h, 10, 0x9AA0A6)
	for gy := y0 + 6; gy < y0+h-2; gy += 6 {
		for gx := x0 + 6; gx < x0+w-2; gx += 6 {
			c.Circle(gx, gy, 0.5, uDim, 0.12)
		}
	}
	cols := int(w - 16)
	dur := s.secs()
	mid, amp := y0+h/2+6, h/2-12
	R := envRms(e.R) / 1000
	off := math.Max(0, dur-R)
	if e.Mode != 0 {
		off = math.Max(envAms(e.A)/1000+envDms(e.D)/1000, dur*0.7)
	}
	A, D := envAms(e.A)/1000, envDms(e.D)/1000
	// 0.13.4: DATA zooms the ENV view, by hand. It zooms on the point of the
	// knob touched last (ATTACK, DECAY or RELEASE), which stays where it is on
	// the screen; SHIFT + DATA moves the view; PUSH shows the whole sound. The
	// knobs never zoom by themselves; if the point leaves the view the view
	// slides to keep it in sight.
	node := 0.0
	if dur > 0 {
		switch a.smp.envKnob {
		case 0:
			node = math.Min(1, A/dur)
		case 1:
			node = math.Min(1, (A+D)/dur)
		case 2:
			node = math.Min(1, (off+R)/dur)
		}
	}
	a.pui.envNode = node
	t0, t1 := a.envTarget()
	if wz := t1 - t0; wz < 0.999 && time.Since(a.ui.touchAt) < 2*time.Second && strings.HasPrefix(a.ui.touchKey, "smp") {
		if node < t0+wz*0.04 {
			a.envSetView(node-wz*0.04, wz)
		} else if node > t1-wz*0.04 {
			a.envSetView(node-wz*0.96, wz)
		}
		t0, t1 = a.envTarget()
	}
	if a.pui.envV1 <= a.pui.envV0 {
		a.pui.envV0, a.pui.envV1 = t0, t1
	}
	{ // a quick glide (about 80 ms), in zoom (log width) and position together
		cw, tw := a.pui.envV1-a.pui.envV0, t1-t0
		if math.Abs(cw-tw) < tw*0.003 && math.Abs(a.pui.envV0-t0) < tw*0.003 {
			a.pui.envV0, a.pui.envV1 = t0, t1
		} else {
			const k = 0.5
			nw := math.Exp(math.Log(cw) + (math.Log(tw)-math.Log(cw))*k)
			n0 := a.pui.envV0 + (t0-a.pui.envV0)*k
			a.pui.envV0, a.pui.envV1 = n0, n0+nw
			a.ui.animUntil = time.Now().Add(80 * time.Millisecond)
		}
	}
	v0, v1 := a.pui.envV0, a.pui.envV1
	settled := v0 == t0 && v1 == t1
	zoomed := v1-v0 < 0.98
	ex := func(t float64) float64 { return x0 + 8 + (t-v0)/(v1-v0)*(w-16) }
	in := func(t float64) bool { return t >= v0-1e-9 && t <= v1+1e-9 }
	wave := a.padWave(i, cols)
	if zoomed && wave != nil {
		wave = a.envWave(i, v0, v1, cols, settled, wave)
	}
	// 0.13.5: the sound itself when it is in memory (the TRIM page's copy):
	// signed, with its body (RMS) drawn brighter inside the peaks, and close
	// up the samples as a line, so a zoomed view shows the real wave, not a
	// mirrored block
	var pa *padAudio
	if taken := a.padTaken(i); dur > 0 && taken > 0 {
		if p := cio.Audio(s.Path, s.Start, taken); p != nil && len(p.sig) > 0 {
			pa = p
		}
	}
	if pa != nil {
		a.envDrawReal(c, pa, e, s, v0, v1, dur, off, cols, mid, amp, ex)
	} else if wave != nil && dur > 0 {
		// 0.13.3: drawn as smooth filled shapes (anti-aliased edges), not
		// one line per pixel: calm to look at, exact where it matters
		top, bot, xs := make([]float64, cols), make([]float64, cols), make([]float64, cols)
		gt, gb := make([]float64, cols), make([]float64, cols)
		cs := make([]uint32, cols)
		for k := 0; k < cols; k++ {
			t := v0 + (v1-v0)*float64(k)/float64(cols-1)
			g := envAt(e, t*dur, off)
			xs[k] = ex(t)
			gt[k], gb[k] = mid-wave[k]*amp, mid+wave[k]*amp*0.9
			top[k], bot[k] = mid-wave[k]*amp*g, mid+wave[k]*amp*0.9*g
			cs[k] = envCol(e, t*dur, off)
		}
		c.FillBetween(xs, gt, mid, uDim, 0.10)
		c.FillBetween(xs, gb, mid, uDim, 0.08)
		// one fill per run of the same colour (the stages), overlapping by a
		// column so no seam shows
		for k0 := 0; k0 < cols; {
			k1 := k0 + 1
			for k1 < cols && cs[k1] == cs[k0] {
				k1++
			}
			e1 := min(cols, k1+1)
			if e1-k0 >= 2 {
				c.FillBetween(xs[k0:e1], top[k0:e1], mid, cs[k0], 0.55)
				c.FillBetween(xs[k0:e1], bot[k0:e1], mid, cs[k0], 0.38)
			}
			k0 = k1
		}
		for k0 := 0; k0 < cols-1; {
			k1 := k0 + 1
			for k1 < cols-1 && cs[k1] == cs[k0] {
				k1++
			}
			e1 := min(cols, k1+1)
			c.Polyline(xs[k0:e1], top[k0:e1], 1, gfx.Mix(cs[k0], 0xFFFFFF, 0.35), 0.9)
			c.Polyline(xs[k0:e1], bot[k0:e1], 1, cs[k0], 0.7)
			k0 = k1
		}
	}
	if (pa != nil || wave != nil) && dur > 0 {
		if bpm := a.proj.G["tempo"]; bpm > 0 {
			beat := 60 / bpm
			for b := 1; float64(b)*beat < dur && b < 64; b++ {
				if t := float64(b) * beat / dur; in(t) {
					x := ex(t)
					c.Line(x, y0+16, x, y0+h-12, 1, shLime, 0.14)
				}
			}
		}
		if e.Mode >= 2 {
			c.Line(ex(math.Max(v0, 0)), y0+10, ex(math.Min(v1, 1)), y0+10, 1.2, shPink, 0.8)
		}
		ey := func(v float64) float64 { return mid - amp - 4 + (1-v)*(amp*0.9) }
		var exs, eys []float64
		for k := 0; k <= 160; k++ {
			t := v0 + (v1-v0)*float64(k)/160
			exs, eys = append(exs, ex(t)), append(eys, ey(envAt(e, t*dur, off)))
		}
		c.Polyline(exs, eys, 1, 0xFFFFFF, 0.35)
		nodes := [4][2]float64{{A, 1}, {A + D, e.S}, {off, e.S}, {math.Min(dur, off+R), 0}}
		hot := -1
		if time.Since(a.ui.touchAt) < 2*time.Second && a.ui.touchKey == fmt.Sprintf("smp%d", a.smp.envKnob) {
			hot = []int{0, 1, 3}[a.smp.envKnob]
			if a.smp.envSus {
				hot = 2
			}
		}
		for k, nd := range nodes {
			t := math.Min(1, nd[0]/dur)
			if !in(t) {
				continue
			}
			col, r := uint32(0xFFFFFF), 2.2
			if k == hot {
				col, r = knobCols[min(2, a.smp.envKnob)], 3
			}
			c.Circle(ex(t), ey(nd[1]), r, col, 0.95)
		}
		if p := a.padPlaying(a.smp.sel); p >= 0 && in(p) {
			px := ex(p)
			c.Line(px, y0+14, px, y0+h-10, 1.2, shLime, 0.9)
		}
		// 0.13.6: when the view doesn't reach an end of the sound, that edge
		// fades out with an arrow: more sound that way, not a cut-off screen.
		// At the true start a solid line marks where the sound begins.
		edge := func(xe float64, dir float64) {
			for k := 0; k < 12; k++ {
				c.Rect(xe+dir*float64(k)+math.Min(0, dir), y0+8, 1, h-16, uBG, 0.55*(1-float64(k)/12))
			}
			cy := y0 + 16
			c.Poly([]float64{xe + dir*2, xe + dir*7, xe + dir*7}, []float64{cy, cy - 4, cy + 4}, uText, 0.8)
		}
		if v0 > 1e-6 {
			edge(x0+8, 1)
		} else {
			c.Line(x0+8, y0+12, x0+8, y0+h-12, 1, uDim, 0.6)
		}
		if v1 < 1-1e-6 {
			edge(x0+w-8, -1)
		}
		c.Text(x0+10, y0+h-7, secsShow(v0*dur), gfx.Small, uDim, gfx.Left|gfx.Mid)
		c.Text(x0+w-10, y0+h-7, secsShow(v1*dur), gfx.Small, uDim, gfx.Right|gfx.Mid)
		if zoomed {
			c.Text(x0+w/2, y0+h-7, fmt.Sprintf("ZOOM %s  ·  PUSH: ALL", zoomTimes(1/(v1-v0))), gfx.Small, uText, gfx.Center|gfx.Mid)
		}
	} else if s.loading {
		c.Text(160, y0+h/2, "LOADING...", gfx.Label, uDim, gfx.Center|gfx.Mid)
	}
	labels := [3]string{"ATTACK", "DECAY", "RELEASE"}
	vals := [3]string{msText(envAms(e.A)), msText(envDms(e.D)), msText(envRms(e.R))}
	norms := [3]float64{e.A, e.D, e.R}
	if a.shift {
		vi := 0
		for j, n := range padVoices {
			if max(1, s.Poly) >= n {
				vi = j
			}
		}
		labels[0], vals[0], norms[0] = "VOICES", voicesName(max(1, s.Poly)), float64(vi)/float64(len(padVoices)-1)
		labels[1], vals[1], norms[1] = "SUSTAIN", fmt.Sprint(int(e.S*99+0.5)), e.S
		g := groupName(s.Group)
		if s.Group > 0 && s.Role > 0 {
			g += " " + roleNames[s.Role]
		}
		labels[2], vals[2], norms[2] = "MUTE GROUP", g, float64(s.Group)/8
	}
	mockKnobs(c, labels, vals, norms, a.smpHot())
	if s.Group > 0 {
		a.uiBottom(c, "MUTE GROUP "+groupName(s.Group)+" "+roleNames[s.Role]+": "+roleHint[s.Role]+"  ·  SHIFT + LEFT: ROLE")
	} else {
		a.uiBottom(c, "LEFT: ONE SHOT / GATE / LOOP  ·  SHIFT + K1 VOICES  ·  SHIFT + K3 MUTE GROUP")
	}
}

// secsShow: 0:00 / 0.120 S / 1.50 S for the ENV view's ends (0.13.1)
func secsShow(t float64) string {
	switch {
	case t <= 0.0005:
		return "0:00"
	case t < 1:
		return fmt.Sprintf("%.0f MS", t*1000)
	}
	return fmt.Sprintf("%.2f S", t)
}

// envDrawReal (0.13.5): the ENV wave from the pad's audio in memory. Each
// stage in its colour, shaped by the envelope; the unshaped wave faint behind.
func (a *app) envDrawReal(c *gfx.Canvas, pa *padAudio, e padEnv, s *padSlot, v0, v1, dur, off float64, cols int, mid, amp float64, ex func(float64) float64) {
	span := math.Max(1e-9, s.Out-s.In)
	toF := func(t float64) float64 { // view (0..1 of IN..OUT) -> stretch
		if s.Rev {
			t = 1 - t
		}
		return s.In + span*t
	}
	toT := func(f float64) float64 {
		t := (f - s.In) / span
		if s.Rev {
			t = 1 - t
		}
		return t
	}
	f0, f1 := toF(v0), toF(v1)
	if f1 < f0 {
		f0, f1 = f1, f0
	}
	lo, hi, rms, line, pos, vals := pa.envSpan(f0, f1, cols)
	y := func(v float64) float64 { return mid - v*amp }
	if line {
		// 0.13.6: only what is inside the view, cut exactly at its edges
		// (the samples just outside used to be drawn past the frame)
		ts := make([]float64, len(pos))
		for k := range pos {
			ts[k] = toT(pos[k])
		}
		if s.Rev {
			for l, r := 0, len(ts)-1; l < r; l, r = l+1, r-1 {
				ts[l], ts[r], vals[l], vals[r] = ts[r], ts[l], vals[r], vals[l]
			}
		}
		var tt, vv []float64
		for k := range ts {
			if ts[k] < v0 || ts[k] > v1 {
				continue
			}
			if len(tt) == 0 && k > 0 && ts[k-1] < v0 { // the left edge
				f := (v0 - ts[k-1]) / (ts[k] - ts[k-1])
				tt, vv = append(tt, v0), append(vv, vals[k-1]+(vals[k]-vals[k-1])*f)
			}
			tt, vv = append(tt, ts[k]), append(vv, vals[k])
			if k+1 < len(ts) && ts[k+1] > v1 { // the right edge
				f := (v1 - ts[k]) / (ts[k+1] - ts[k])
				tt, vv = append(tt, v1), append(vv, vals[k]+(vals[k+1]-vals[k])*f)
			}
		}
		n := len(tt)
		if n < 2 {
			return
		}
		xs, ys, gs := make([]float64, n), make([]float64, n), make([]float64, n)
		cs := make([]uint32, n)
		for k := range tt {
			g := envAt(e, tt[k]*dur, off)
			xs[k], ys[k], gs[k] = ex(tt[k]), y(vv[k]*g), y(vv[k])
			cs[k] = envCol(e, tt[k]*dur, off)
		}
		c.Polyline(xs, gs, 1, uDim, 0.35)
		for k := 1; k < n; k++ {
			c.Line(xs[k-1], ys[k-1], xs[k], ys[k], 1.4, gfx.Mix(cs[k], 0xFFFFFF, 0.2), 0.95)
		}
		if n > 2 && xs[2]-xs[1] >= 4 {
			for k := 1; k < n-1; k++ { // no dots on the cut edges
				c.Circle(xs[k], ys[k], 1.7, cs[k], 1)
			}
		}
		return
	}
	if s.Rev {
		for l, r := 0, cols-1; l < r; l, r = l+1, r-1 {
			lo[l], lo[r], hi[l], hi[r], rms[l], rms[r] = lo[r], lo[l], hi[r], hi[l], rms[r], rms[l]
		}
	}
	xs := make([]float64, cols)
	gHi, gLo := make([]float64, cols), make([]float64, cols)
	pHi, pLo, rHi, rLo := make([]float64, cols), make([]float64, cols), make([]float64, cols), make([]float64, cols)
	cs := make([]uint32, cols)
	for k := 0; k < cols; k++ {
		t := v0 + (v1-v0)*(float64(k)+0.5)/float64(cols)
		g := envAt(e, t*dur, off)
		xs[k] = ex(t)
		gHi[k], gLo[k] = y(hi[k]), y(lo[k])
		pHi[k], pLo[k] = y(hi[k]*g), y(lo[k]*g)
		// the body stays inside the column's own values: zoomed out it is
		// the loud middle of the sound; zoomed in (a column inside one
		// cycle) it shrinks onto the wave instead of mirroring it
		r := rms[k]
		rHi[k], rLo[k] = y(math.Min(r, hi[k])*g), y(math.Max(-r, lo[k])*g)
		cs[k] = envCol(e, t*dur, off)
	}
	c.FillBand(xs, gHi, gLo, uDim, 0.12)
	for k0 := 0; k0 < cols; {
		k1 := k0 + 1
		for k1 < cols && cs[k1] == cs[k0] {
			k1++
		}
		e1 := min(cols, k1+1)
		if e1-k0 >= 2 {
			col := cs[k0]
			c.FillBand(xs[k0:e1], pHi[k0:e1], pLo[k0:e1], col, 0.42)
			c.FillBand(xs[k0:e1], rHi[k0:e1], rLo[k0:e1], gfx.Mix(col, 0xFFFFFF, 0.25), 0.75)
			// a crisp edge on both sides: where the columns are narrower than
			// a cycle the two edges meet and read as the wave's own line
			c.Polyline(xs[k0:e1], pHi[k0:e1], 1, gfx.Mix(col, 0xFFFFFF, 0.3), 0.85)
			c.Polyline(xs[k0:e1], pLo[k0:e1], 1, col, 0.7)
		}
		k0 = k1
	}
}

// envWave (0.13.3): the ENV view's wave between v0 and v1. From the pad's
// fine peaks straight away (smooth at any zoom, nothing stretched into
// blocks); when the view is closer than those can show and it has settled,
// the samples themselves are read and faded in, at the same level.
func (a *app) envWave(i int, v0, v1 float64, cols int, settled bool, overview []float64) []float64 {
	s := a.pslot(i)
	f0, f1 := s.In+(s.Out-s.In)*v0, s.In+(s.Out-s.In)*v1
	if s.Rev {
		f0, f1 = s.In+(s.Out-s.In)*(1-v1), s.In+(s.Out-s.In)*(1-v0)
	}
	hi := a.padPeaksHi(i)
	base, top := peakWindow(hi, f0, f1, cols)
	if base == nil { // fine peaks still on their way: the overview, eased
		base, top = peakWindow(a.padPeaks(i), f0, f1, cols)
		if base == nil {
			return overview
		}
	}
	if s.Rev {
		for l, r := 0, cols-1; l < r; l, r = l+1, r-1 {
			base[l], base[r] = base[r], base[l]
		}
	}
	// fewer than ~1 fine peak per 2 columns: worth reading the file itself
	fine := len(hi) > 0 && (f1-f0)*float64(len(hi)) < float64(cols)/2
	var det []float64
	if fine {
		det = a.padWaveDetail(i, v0, v1, cols, settled)
	}
	if det != nil && top > 0 {
		a.pui.envDetMix = math.Min(1, a.pui.envDetMix+0.2)
		if a.pui.envDetMix < 1 {
			a.ui.animUntil = time.Now().Add(80 * time.Millisecond)
		}
		m := a.pui.envDetMix
		for k := range base {
			base[k] += (det[k]*top - base[k]) * m // the read is scaled to 0..1: put it back at its level
		}
	} else {
		a.pui.envDetMix = 0
	}
	return base
}

// padWaveDetail (0.13.1): the pad's wave between v0 and v1 (0..1 of IN..OUT)
// read from the file itself, in the background; nil until it's there. ask:
// the view has settled, so ask for it (no reads while it's still moving).
func (a *app) padWaveDetail(i int, v0, v1 float64, cols int, ask bool) []float64 {
	s := a.pslot(i)
	if s.empty() {
		return nil
	}
	taken := a.padTaken(i)
	if taken <= 0 {
		return nil
	}
	f0, f1 := v0, v1
	if s.Rev {
		f0, f1 = 1-v1, 1-v0
	}
	q := func(x float64) float64 { return math.Round(x*2048) / 2048 }
	f0, f1 = q(f0), q(f1)
	st := s.Start + taken*(s.In+(s.Out-s.In)*f0)
	ln := taken * (s.Out - s.In) * (f1 - f0)
	if ln <= 0 {
		return nil
	}
	key := fmt.Sprintf("%s|%.5f|%.5f|%d", s.Path, st, ln, cols)
	if !ask && a.pui.envDetKey != key {
		return nil
	}
	a.pui.envDetKey = key
	p := cio.Peaks(s.Path, st, ln, cols)
	if len(p) != cols {
		return nil
	}
	if s.Rev {
		r := make([]float64, cols)
		for k := range p {
			r[cols-1-k] = p[k]
		}
		p = r
	}
	return p
}

func (a *app) smpHot() int {
	if time.Since(a.ui.touchAt) < 2*time.Second && strings.HasPrefix(a.ui.touchKey, "smp") {
		return a.smp.acc2
	}
	return -1
}

// TRIM: the pad's whole sound, IN / OUT on it (the MIXTAPE way)
func (a *app) drawTrim(c *gfx.Canvas) {
	i := a.padSel()
	s := a.pslot(i)
	btnLegend(c, [3]string{"RTS", "TRACK", "TUNE"}, -1) // 0.11.1: left = RTS on this pad (SHIFT: ENV); middle = TRACK
	a.padTitle(c, i)
	x0, y0, w, h := 8.0, 58.0, 304.0, 116.0
	glass(c, x0, y0, w, h, 10, 0x9AA0A6)
	taken := a.padTaken(i)
	z := a.trimZoom()
	v0 := a.trimV0()
	cols := int(w - 16)
	var lo, hi, pos, vals []float64
	line := false
	if !s.empty() && taken > 0 {
		// 0.9.33: from the pad's audio in memory: every zoom step draws at
		// once (0.9.32 read the card per step: blank frames, jumping height)
		if pa := cio.Audio(s.Path, s.Start, taken); pa != nil && len(pa.sig) > 0 {
			lo, hi, line, pos, vals = pa.span(v0, z, cols)
			if !line {
				a.pui.lastLo, a.pui.lastHi = lo, hi
			}
		} else if len(a.pui.lastHi) == cols { // until it is in memory: the last picture
			lo, hi = a.pui.lastLo, a.pui.lastHi
		}
	}
	mid, amp := y0+h/2, (h/2-14)*math.Min(1, 0.6*a.trimHeight())
	A := amp * a.trimHeight() / math.Max(1, a.trimHeight()*0.6)
	yv := func(v float64) float64 { return math.Max(y0+6, math.Min(y0+h-6, mid-v*A)) }
	ex := func(v float64) float64 { return x0 + 8 + (v-v0)/z*(w-16) }
	colAt := func(v float64) uint32 {
		if v >= s.In && v <= s.Out {
			return cvCol(16 + (v-s.In)/math.Max(1e-6, s.Out-s.In)*288)
		}
		return uDim
	}
	c.Line(x0+8, mid, x0+w-8, mid, 0.6, uLine, 0.6) // the zero line
	if line {                                       // 0.9.56: close up, the wave itself: a line through the samples (dots once they are far apart)
		dots := len(pos) > 1 && ex(pos[1])-ex(pos[0]) >= 4
		for k := 1; k < len(pos); k++ {
			xa, xb := ex(pos[k-1]), ex(pos[k])
			if xb < x0+8 || xa > x0+w-8 {
				continue
			}
			c.Line(math.Max(x0+8, xa), yv(vals[k-1]), math.Min(x0+w-8, xb), yv(vals[k]), 1.3, colAt(pos[k]), 0.9)
		}
		if dots {
			for k := range pos {
				if x := ex(pos[k]); x >= x0+8 && x <= x0+w-8 {
					c.Circle(x, yv(vals[k]), 1.8, colAt(pos[k]), 1)
				}
			}
		}
	} else {
		for k := range hi {
			v := v0 + z*float64(k)/float64(cols-1)
			ya, yb := yv(hi[k]), yv(lo[k])
			if yb-ya < 1 {
				yb = ya + 1
			}
			c.Line(ex(v), ya, ex(v), yb, 1, colAt(v), 0.6)
		}
	}
	xi, xo := ex(s.In), ex(s.Out)
	clip := func(x float64) float64 { return math.Max(x0+8, math.Min(x0+w-8, x)) }
	c.Rect(x0+8, y0+8, math.Max(0, clip(xi)-(x0+8)), h-16, uBG, 0.45)
	c.Rect(clip(xo), y0+8, math.Max(0, x0+w-8-clip(xo)), h-16, uBG, 0.45)
	if xi >= x0+8 && xi <= x0+w-8 {
		c.Line(xi, y0+8, xi, y0+h-12, map[bool]float64{true: 1.4, false: 2.2}[a.pui.trimOut], knobCols[0], 0.95)
	}
	if xo >= x0+8 && xo <= x0+w-8 {
		c.Line(xo, y0+8, xo, y0+h-12, map[bool]float64{true: 2.2, false: 1.4}[a.pui.trimOut], knobCols[2], 0.95)
	}
	if p := a.padPlaying(a.smp.sel); p >= 0 {
		pv := a.trimPlayV(p)
		if x := ex(pv); x >= x0+8 && x <= x0+w-8 {
			c.Line(x, y0+12, x, y0+h-12, 1, shLime, 0.9)
		}
		a.animate(time.Now().Add(30 * time.Millisecond))
	}
	if !s.empty() { // 0.18.3: the playhead DATA moves (0.18.5: lit when the pad plays from it)
		ph := a.trimPH()
		src, tag := a.trimTrig(i)
		al := map[bool]float64{true: 0.9, false: 0.35}[src == trigPlayhead]
		if x := ex(ph); x >= x0+8 && x <= x0+w-8 {
			c.Line(x, y0+10, x, y0+h-12, 1.2, uText, al)
			c.Poly([]float64{x - 4, x + 4, x}, []float64{y0 + 8, y0 + 8, y0 + 14}, uText, al)
		}
		if src == trigPlayhead {
			tag += " " + clockFine(ph*taken)
		}
		tw := gfx.Small.Width("▶ "+tag) + 10 // what the pad plays from
		c.RoundRect(x0+8, y0+6, tw, 13, 6.5, uText, 0.9)
		c.Text(x0+13, y0+12.5, "▶ "+tag, gfx.Small, uBG, gfx.Left|gfx.Mid)
	}
	if a.pui.dataZoom { // 0.18.3: the encoder is zooming
		c.RoundRect(x0+w-50, y0+6, 42, 13, 6.5, shLime, 0.9)
		c.Text(x0+w-29, y0+12.5, "ZOOM", gfx.Small, uBG, gfx.Center|gfx.Mid)
	}
	c.Text(x0+10, y0+h-6, "IN "+clockMs(s.In*taken), gfx.Small, uDim, gfx.Left|gfx.Mid)
	c.Text(x0+w-10, y0+h-6, "OUT "+clockMs(s.Out*taken), gfx.Small, uDim, gfx.Right|gfx.Mid)
	c.Text(160, y0+h-6, fmt.Sprintf("%.3f S", (s.Out-s.In)*taken), gfx.Small, uText, gfx.Center|gfx.Mid)
	zs := fmt.Sprintf("%.2f S", z*taken)
	if z*taken < 1 {
		zs = fmt.Sprintf("%.0f MS", z*taken*1000)
	}
	// 0.15.8: K2 ZOOM (SHIFT: SCROLL); K1 / K3 point into the view
	k2l, k2v, k2key, k2n := "ZOOM", zs, a.trimKey(i, "zoom"), a.trimZoomN(i)
	if a.shift {
		k2l, k2v, k2key, k2n = "SCROLL", clockFine(v0*taken), a.trimKey(i, "scroll"), v0/math.Max(1e-6, 1-z)
	}
	mockKnobs(c, [3]string{"IN", k2l, "OUT"}, [3]string{clockMs(s.In * taken), k2v, clockMs(s.Out * taken)},
		[3]float64{(s.In - v0) / z, k2n, (s.Out - v0) / z}, a.smpHot())
	if !s.empty() {
		cutShow(0, a.trimKey(i, "in"), (s.In-v0)/z, &markLine{x0 + 8, y0 + h - 16, x0 + w - 8, y0 + h - 16, true})
		cutShow(1, k2key, k2n, nil)
		cutShow(2, a.trimKey(i, "out"), (s.Out-v0)/z, &markLine{x0 + 8, y0 + 16, x0 + w - 8, y0 + 16, true})
	}
	a.uiBottom(c, map[bool]string{false: "DATA: PLAYHEAD  ·  PUSH: ZOOM  ·  PAD: FROM ▶", true: "DATA: ZOOM  ·  PUSH: PLAYHEAD  ·  SHIFT + PUSH: ALL"}[a.pui.dataZoom])
}

// a moved marker holds a following view this long
const trimMarkHold = 1500 * time.Millisecond

// trimPlayV: the playhead (0..1 of the pad's played part) on the whole sound
func (a *app) trimPlayV(p float64) float64 {
	s := a.pslot(a.padSel())
	if s.Rev {
		return s.Out - p*(s.Out-s.In)
	}
	return s.In + p*(s.Out-s.In)
}

// trimFocus: what the TRIM view centres on: the marker moved last, or with
// FOLLOW on (0.9.53) the playhead (where it was last, between hits) unless a
// marker has just been moved
// trimV0 (0.12.9): where the TRIM view starts: where K2 moved it, or around
// the marker moved last
func (a *app) trimV0() float64 {
	z := a.trimZoom()
	if a.pui.panOn && z < 1 {
		return math.Max(0, math.Min(1-z, a.pui.pan))
	}
	return math.Max(0, math.Min(1-z, a.trimFocus()-z/2))
}

func (a *app) trimFocus() float64 {
	s := a.pslot(a.padSel())
	mark := s.In
	if a.pui.trimOut {
		mark = s.Out
	}
	if !a.pui.follow || time.Since(a.pui.markAt) < trimMarkHold {
		return mark
	}
	if p := a.padPlaying(a.smp.sel); p >= 0 {
		a.pui.followV = a.trimPlayV(p)
	}
	return a.pui.followV
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func lockIconUI(c *gfx.Canvas, x, y float64, col uint32) {
	c.RoundRect(x-3.5, y-1, 7, 6, 1.5, col, 1)
	c.Arc(x, y-1, 2.6, 1.2, 180, 360, col, 1)
}

// TUNE: pitch, fine, level; SHIFT + K1 pan; left = reverse
func (a *app) drawTune(c *gfx.Canvas) {
	i := a.padSel()
	s := a.pslot(i)
	btnLegend(c, [3]string{map[bool]string{true: "REVERSE", false: "FORWARD"}[s.Rev], "TRACK", "EQ"}, map[bool]int{true: 0, false: -1}[s.Rev])
	a.padTitle(c, i)
	glass(c, 8, 58, 304, 116, 10, 0x9AA0A6)
	wave := a.padWave(i, 288)
	for k, v := range wave {
		x := 16 + float64(k)
		c.Line(x, 116-v*30, x, 116+v*27, 1, cvCol(x), 0.35)
	}
	st := fmt.Sprintf("%+d", int(s.Pitch))
	if s.Pitch == 0 {
		st = "0"
	}
	c.Text(160, 100, st+" ST", gfx.Title, uText, gfx.Center|gfx.Mid)
	c.Text(160, 122, fmt.Sprintf("FINE %+d  ·  LEVEL %d  ·  PAN %s", int(s.Fine), int(s.Level*99/1.5+0.5), panText(s.Pan)), gfx.Small, uDim, gfx.Center|gfx.Mid)
	labels := [3]string{"PITCH", "FINE", "LEVEL"}
	lvl := s.Level
	if a.pui.recLvlOn && a.pui.recLvlSlot == i && a.sq.recArm && a.sq.playing { // 0.17.2: the ride being recorded
		lvl, labels[2] = a.pui.recLvl, "LEVEL ●"
	}
	vals := [3]string{st, fmt.Sprintf("%+d", int(s.Fine)), fmt.Sprint(int(lvl*99/1.5 + 0.5))}
	norms := [3]float64{(s.Pitch + 24) / 48, (s.Fine + 100) / 200, lvl / 1.5}
	if a.shift {
		labels[0], vals[0], norms[0] = "PAN", panText(s.Pan), s.Pan
	}
	mockKnobs(c, labels, vals, norms, a.smpHot())
	a.uiBottom(c, "SHIFT + K1: PAN  ·  LEFT: REVERSE  ·  SEQ RECORD + K3: RIDE THE LEVEL")
}

func panText(p float64) string {
	v := int(math.Round((p - 0.5) * 200))
	switch {
	case v == 0:
		return "C"
	case v < 0:
		return fmt.Sprintf("L%d", -v)
	}
	return fmt.Sprintf("R%d", v)
}

// an empty pad: where does its sound come from
func (a *app) drawPadEmpty(c *gfx.Canvas) {
	i := a.slotIdx(a.smp.ask)
	btnLegend(c, [3]string{"SAMPLE IN", "", "SAMPLE SELECT"}, -1)
	glass(c, 8, 58, 304, 116, 10, 0x9AA0A6)
	for gy := 64.0; gy < 170; gy += 6 {
		for gx := 14.0; gx < 308; gx += 6 {
			c.Circle(gx, gy, 0.5, uDim, 0.12)
		}
	}
	c.RoundRect(40, 84, 240, 64, 12, uBG, 0.92)
	c.RoundRectLine(40, 84, 240, 64, 12, 1, 0x5FE8FF, 0.7)
	c.Text(160, 102, slotName(i)+" IS EMPTY", gfx.Title, uText, gfx.Center|gfx.Mid)
	c.Text(160, 124, "LEFT: RECORD WHAT YOU HEAR  ·  RIGHT: FROM THE CARD", gfx.Small, uDim, gfx.Center|gfx.Mid)
	a.uiBottom(c, "A PAD WITH A SOUND: SHAPE IT  ·  PAD BANK: ALL BANKS")
}

// SAMPLE SELECT: folders on the left, the file's wave and the part to take
func (a *app) drawBrowser(c *gfx.Canvas) {
	if a.pui.bjump { // 0.12.4: straight to the takes, the newest picked
		a.pui.bjump = false
		a.browseTakes()
	}
	if time.Since(a.pui.bscan) > 4*time.Second || a.pui.bents == nil {
		a.browseScan()
	}
	e, ok := a.browseSel()
	right := "TO " + slotName(a.padSel())
	mid := "LISTEN"
	if a.mt.playing {
		mid = "STOP"
	}
	if ok && e.dir {
		right, mid = "OPEN", ""
	} else if ok && e.proj {
		right, mid = "OPEN", ""
	} else if ok && e.kit {
		right, mid = "LOAD KIT", ""
	}
	btnLegend(c, [3]string{"UP", mid, right}, -1)
	c.Text(10, 46, "SAMPLE SELECT", gfx.Big, uText, gfx.Left|gfx.Mid)
	rel, _ := filepath.Rel(a.cardRoot(), a.pui.bdir)
	rel = "/ " + strings.ToUpper(strings.ReplaceAll(rel, string(filepath.Separator), " / "))
	if rel == "/ ." {
		rel = "/ CARD"
	}
	if len(rel) > 24 {
		rel = "..." + rel[len(rel)-21:]
	}
	c.Text(150, 47, rel, gfx.Small, uDim, gfx.Left|gfx.Mid)
	glass(c, 8, 58, 130, 128, 8, 0x9AA0A6)
	n := len(a.pui.bents)
	first := max(0, min(n-7, a.pui.bidx-3))
	for k := first; k < min(n, first+7); k++ {
		be := a.pui.bents[k]
		y := 70 + float64(k-first)*16
		sel := k == a.pui.bidx
		if sel {
			c.RoundRect(12, y-7, 122, 14, 4, shLime, 0.9)
		}
		col := uint32(uText)
		name := strings.ToUpper(be.name)
		if be.dir {
			name = "/ " + name
			col = 0x8FB8C8
		}
		if be.kit {
			col = pYellow
		}
		if be.proj {
			name, col = strings.TrimSuffix(name, ".FMSTEP"), uLime // 0.20.0: a project, in lime
		}
		if be.pin { // 0.12.4: the takes shortcut, in the cassette's colour
			name, col = "> MIXTAPE TAKES", 0xE8A25C
		}
		if sel {
			col = uBG
		}
		if be.take { // 0.12.3: TAKE 013 and, on the right, when
			name, _ = takeTitle(be.path)
			if !be.when.IsZero() {
				dc := uint32(uDim)
				if sel {
					dc = uBG
				}
				c.Text(130, y, wall.short(be.when), gfx.Small, dc, gfx.Right|gfx.Mid)
			}
		}
		if len(name) > 20 {
			name = name[:19] + "~"
		}
		c.Text(18, y, name, gfx.Small, col, gfx.Left|gfx.Mid)
	}
	if n == 0 && a.pui.bwait {
		c.Text(73, 120, "READING THE CARD...", gfx.Small, uDim, gfx.Center|gfx.Mid)
	} else if n == 0 {
		c.Text(73, 120, "NO WAV FILES HERE", gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	glass(c, 144, 58, 168, 128, 8, 0x9AA0A6)
	total, known := 0.0, false
	if ok && !e.dir && !e.kit {
		total, known = a.browseFile(e)
	}
	if ok && !e.dir && !e.kit && !known {
		c.Text(228, 120, "READING...", gfx.Small, uDim, gfx.Center|gfx.Mid)
	} else if ok && !e.dir && !e.kit {
		v0, span := a.browseView(total)        // 0.15.8: K2 zooms (it was the whole file)
		ov := cio.Peaks(e.path, v0, span, 156) // 0.9.30: drawn when it has been read
		if len(ov) == 156 {
			a.pui.bpk = ov
		} else if len(a.pui.bpk) == 156 { // until then, the last picture
			ov = a.pui.bpk
		}
		for k, v := range ov {
			t := v0 + span*float64(k)/155
			x := 150 + float64(k)
			col := uint32(uDim)
			in := t >= a.pui.bstart && t <= a.pui.bstart+a.pui.bwin
			if in {
				col = cvCol(16 + t/math.Max(total, 1e-6)*288)
			}
			c.Line(x, 104-v*30, x, 104+v*27, 1, col, map[bool]float64{true: 0.75, false: 0.35}[in])
		}
		if total > 0 && span > 0 {
			X := func(t float64) float64 { return 150 + (t-v0)/span*156 }
			xa, xb := X(a.pui.bstart), X(a.pui.bstart+a.pui.bwin)
			cl := func(x float64) float64 { return math.Max(150, math.Min(306, x)) }
			if cl(xb) > cl(xa) {
				c.RoundRectLine(cl(xa), 70, math.Max(2, cl(xb)-cl(xa)), 68, 3, 1, shLime, 0.5)
			}
			if xa >= 150 && xa <= 306 {
				c.Line(xa, 68, xa, 140, map[bool]float64{true: 1.2, false: 2}[a.pui.bend], knobCols[0], 0.95)
			}
			if xb >= 150 && xb <= 306 {
				c.Line(xb, 68, xb, 140, map[bool]float64{true: 2, false: 1.2}[a.pui.bend], knobCols[2], 0.95)
			}
			if span < total-1e-6 { // where the view is in the file
				c.Rect(150, 183, 156, 1, uFaint, 0.5)
				c.Rect(150+v0/total*156, 182.5, math.Max(2, span/total*156), 2, uText, 0.8)
			}
			cutShow(0, a.browseKey("start"), (a.pui.bstart-v0)/span, &markLine{150, 136, 306, 136, true})
			cutShow(2, a.browseKey("end"), (a.pui.bstart+a.pui.bwin-v0)/span, &markLine{150, 72, 306, 72, true})
		}
		info := fmt.Sprintf("%.2f S", total)
		if total >= 60 {
			info = clock(total)
		}
		if e.take && !e.when.IsZero() { // 0.12.3
			c.Text(152, 141, "RECORDED "+wall.label(e.when), gfx.Small, uText, gfx.Left|gfx.Mid)
		}
		c.Text(152, 152, strings.ToUpper(info)+" FILE", gfx.Small, uDim, gfx.Left|gfx.Mid)
		if a.pui.bstart == 0 && a.pui.bwin >= total-0.005 { // 0.12.8
			c.Text(152, 166, fmt.Sprintf("TAKE ALL OF IT  ·  %.2f S", a.pui.bwin), gfx.Small, uText, gfx.Left|gfx.Mid)
		} else if total > padMaxSecs && a.pui.bstart == 0 && a.pui.bwin >= padMaxSecs-0.005 {
			c.Text(152, 166, "TAKE THE FIRST 5:00 (A PAD'S MOST)", gfx.Small, uText, gfx.Left|gfx.Mid)
		} else {
			c.Text(152, 166, fmt.Sprintf("TAKE %.2f S FROM %s", a.pui.bwin, clockFine(a.pui.bstart)), gfx.Small, uText, gfx.Left|gfx.Mid)
		}
		c.Text(152, 178, "SHIFT + PUSH: CHOP OVER BANK "+bankName(a.pads.bank), gfx.Small, uDim, gfx.Left|gfx.Mid)
	} else if ok && e.proj {
		c.Text(228, 114, "A PROJECT", gfx.Small, uDim, gfx.Center|gfx.Mid)
		c.Text(228, 128, "RIGHT: OPEN IT", gfx.Small, uDim, gfx.Center|gfx.Mid)
	} else if ok && e.kit {
		c.Text(228, 120, "A KIT: 128 PADS", gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	// 0.15.8: K1 START · K2 ZOOM (SHIFT: SCROLL) · K3 END, as on TRIM
	k2l, k2v, k2n := "ZOOM", "ALL", 0.0
	if total, known := a.browseTotal(); known && total > 0 {
		v0, span := a.browseView(total)
		k2v, k2n = clockFine(span), a.browseZoomN(total)
		if a.shift {
			k2l, k2v, k2n = "SCROLL", clockFine(v0), v0/math.Max(1e-6, total-span)
		}
		cutShow(1, a.browseKey(map[bool]string{false: "zoom", true: "scroll"}[a.shift]), k2n, nil)
	}
	mockKnobs(c, [3]string{"START", k2l, "END"}, [3]string{clockFine(a.pui.bstart), k2v, clockFine(a.pui.bstart + a.pui.bwin)},
		[3]float64{0, k2n, 0}, a.smpHot())
	a.uiBottom(c, "DATA: PICK  ·  PUSH: OPEN / ONTO THE PAD  ·  PADS: WHICH PAD")
}

// PAD BANK: the sample track's 8 banks x 16 pads (0.11.0: each track has its own)
func (a *app) drawBanks(c *gfx.Canvas) {
	btnLegend(c, [3]string{"", "SHAPE", ""}, -1)
	t := a.sampleTrack()
	full := 0
	for p := 0; p < trackPads; p++ {
		if !a.pads.s[trackSlot(t, p)].empty() {
			full++
		}
	}
	c.Text(10, 46, "PAD BANKS", gfx.Big, uText, gfx.Left|gfx.Mid)
	c.Text(112, 47, fmt.Sprintf("TRACK %d  ·  %d SOUNDS  ·  BANK %s", t+1, full, bankName(a.pads.bank)), gfx.Small, uDim, gfx.Left|gfx.Mid)
	for b := 0; b < 8; b++ {
		bx := 8 + float64(b%4)*77
		by := 58 + float64(b/4)*68
		tint := uint32(0x9AA0A6)
		if b == a.pads.bank {
			tint = shLime
		}
		glass(c, bx, by, 73, 64, 6, tint)
		n := 0
		for p := 0; p < 16; p++ {
			if !a.pads.s[bankSlot(t, b, p)].empty() {
				n++
			}
		}
		c.Text(bx+6, by+9, bankName(b), gfx.Label, uText, gfx.Left|gfx.Mid)
		c.Text(bx+68, by+9, fmt.Sprint(n), gfx.Small, uDim, gfx.Right|gfx.Mid)
		for p := 0; p < 16; p++ {
			px := bx + 6 + float64(p%4)*16.5
			py := by + 54 - float64(p/4)*10.5
			s := &a.pads.s[bankSlot(t, b, p)]
			if s.empty() {
				c.Circle(px+6, py, 1, uDim, 0.4)
				continue
			}
			col := tcol(b % 8)
			if b == a.pads.bank && p == a.smp.sel {
				c.RoundRect(px-1, py-5, 14, 10, 2, uText, 0.25)
			}
			if pk := a.padPeaks(bankSlot(t, b, p)); len(pk) > 0 {
				for k := 0; k < 12; k++ {
					v := pk[k*len(pk)/12]
					c.Line(px+float64(k), py-v*4, px+float64(k), py+v*4, 1, col, 0.85)
				}
			} else {
				c.RoundRect(px, py-1, 12, 2, 1, col, 0.6)
			}
		}
	}
	a.uiBottom(c, "PAD BANK: NEXT BANK  ·  PADS: PLAY / PICK  ·  PUSH: SHAPE  ·  ERASE + PAD: EMPTY")
}

// ppWatchSync (0.13.1): the engine reports the playhead of the pad the
// sampler shows (PWATCH), none when no pad page is up
func (a *app) ppWatchSync() {
	want := -1
	if a.smp.view != smpOff {
		want = a.slotIdx(a.smp.sel)
	}
	if want == a.ppWatch || a.dsp == nil {
		return
	}
	a.ppWatch = want
	a.dsp.send("PWATCH %d", want)
}

// padLevelLock (0.17.2): a pad_level lock's value: the pad within its track (0-127) and its
// level (0..1.5) in one number, so a ride takes one of a step's four locks. The engine
// (padsampler.h) gives that pad the level while the step plays.
func padLevelLock(slot int, level float64) float64 {
	return float64(slot%trackPads) + math.Max(0, math.Min(1.5, level))/1.5*0.999
}

// padLevelOf: the pad (within the track) and level a pad_level lock holds
func padLevelOf(v float64) (pad int, level float64) {
	pad = int(math.Floor(v))
	return pad, (v - float64(pad)) / 0.999 * 1.5
}

// recInPadColour (0.18.2): SAMPLE IN's target pad. Purple while it waits (dim: picked; bright:
// armed, waiting for the first hit or the bar), red only while the take is really recording;
// it used to be red for all three, so a pad waiting looked like one recording.
func (a *app) recInPadColour() (byte, byte, byte) {
	if !a.pads.recOn {
		return 30, 4, 52 // picked
	}
	a.dsp.pads.mu.Lock()
	waiting := a.dsp.pads.recWait
	a.dsp.pads.mu.Unlock()
	if waiting && !a.pads.recStop {
		return 80, 10, 127 // armed: waiting for the hit / the bar
	}
	return 127, 0, 0 // recording
}

// trimPH (0.18.3): TRIM's playhead for the picked pad (it starts at IN on a new pad)
func (a *app) trimPH() float64 {
	i := a.padSel()
	s := a.pslot(i)
	if a.pui.phSlot != i+1 {
		a.pui.ph, a.pui.phSlot, a.pui.trigPH = s.In, i+1, false
	}
	a.pui.ph = math.Max(s.In, math.Min(s.Out, a.pui.ph)) // 0.18.5: it stays between IN and OUT
	return a.pui.ph
}

// trimData (0.18.3): DATA on TRIM: moves the playhead (a pixel a click; SHIFT: a sample), the
// view keeping it in sight; after PUSH it zooms the whole wave around the playhead instead.
// It never moves IN or OUT: that was too easy to do by accident (K1 / K3 do it).
func (a *app) trimData(d int) {
	i := a.padSel()
	ph, z, v0 := a.trimPH(), a.trimZoom(), a.trimV0()
	if a.pui.dataZoom {
		f := (ph - v0) / z // where the playhead sits on screen, kept there
		if f < 0 || f > 1 {
			f = 0.5
		}
		nz := math.Max(a.trimZoomMin(i), math.Min(1, z*math.Pow(0.87, float64(d))))
		a.pui.zoom, a.pui.follow = nz, false
		a.pui.pan, a.pui.panOn = math.Max(0, math.Min(1-nz, ph-f*nz)), nz < 1
		return
	}
	step := float64(d*a.padAccel()) * z / 288
	if a.shift {
		a.util.shiftUsed = true
		step = float64(d) / math.Max(1, a.padTaken(i)*48000)
	}
	s := a.pslot(i)
	ph = math.Max(s.In, math.Min(s.Out, ph+step)) // 0.18.5: never past IN or OUT
	a.pui.ph, a.pui.trigPH = ph, true
	if ph < v0 || ph > v0+z { // keep it in sight
		a.pui.pan, a.pui.panOn, a.pui.follow = math.Max(0, math.Min(1-z, ph-z/2)), z < 1, false
	}
}

// trimPlayFrom (0.18.3; 0.18.5: what was touched last): where the pad plays from on TRIM, in
// seconds past IN. The encoder moved last: the playhead. K3 (OUT) last: the last second up to
// OUT, to hear the cut. K1 (IN) last, or nothing yet: from IN, as ever (0).
func (a *app) trimPlayFrom(i int) float64 {
	if a.smp.view != smpShaper || a.pui.page != pageTrim {
		return 0
	}
	s := a.pslot(i)
	if s.Rev {
		return 0
	}
	switch src, _ := a.trimTrig(i); src {
	case trigPlayhead:
		return math.Max(0, (a.trimPH()-s.In)*a.padTaken(i))
	case trigEnd:
		return math.Max(0, (s.Out-s.In)*a.padTaken(i)-trimEndPreview)
	}
	return 0
}

const trimEndPreview = 1.0 // 0.18.5: seconds of the end K3 plays up to OUT

const (
	trigIn = iota
	trigEnd
	trigPlayhead
)

// trimTrig (0.18.5): what the pad plays from on TRIM, and its tag for the screen
func (a *app) trimTrig(i int) (int, string) {
	switch {
	case a.pui.phSlot == i+1 && a.pui.trigPH:
		return trigPlayhead, "PLAYHEAD"
	case a.pui.trimOut && a.pui.trimSet:
		return trigEnd, "END 1 S"
	}
	return trigIn, "IN"
}
