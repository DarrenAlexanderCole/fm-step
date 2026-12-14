package main

// sampin.go (0.9.31): SAMPLE IN from the rear inputs, the mic or USB-C.
//
// Until 0.9.30 SAMPLE IN recorded only what FM-STEP plays. Now the right
// screen button is INPUT: a short list drops down (REAR IN · MIC · USB-C ·
// MIX); each press moves down, DATA turns it too, and it closes by itself.
// K1 GAIN (-24..+36 dB) and K2 MONITOR (how much of the input you hear) sit
// under a live stereo meter with a peak hold and a TOO HOT warning, so the
// level can be set before recording. The engine side is dsp/audioin.h.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"fmstep/internal/gfx"
)

const (
	inMix = iota
	inRear
	inMic
	inUSB
)

var inNames = [4]string{"MIX", "REAR IN", "MIC", "USB-C"}
var inHints = [4]string{
	"WHAT FM-STEP PLAYS",
	"THE 1/4\" INPUTS ON THE BACK",
	"THE BUILT-IN MICROPHONE",
	"A PHONE OR COMPUTER PLAYING INTO THE MPC",
}

func init() {
	charDefaults["in_src"] = inRear
	charDefaults["in_gain"] = 0 // dB
	charDefaults["in_mon"] = 1  // REAR / USB: hear it; MIC starts at 0 (feedback)
	charDefaults["usb_fix_0932"] = 0
	charDefaults["in_len"] = 0             // 0.9.48: K3 LENGTH (inLens)
	charDefaults["in_start"] = inStartAuto // 0.16.2: SHIFT + K3 START (inStarts)
	// 0.9.49: the input EQ (the instruments' EQ values: 0.5 flat)
	for k, v := range map[string]float64{"in_eq_low": 0.5, "in_eq_mid": 0.5, "in_eq_high": 0.5, "in_eq_low_freq": 0.574, "in_eq_mid_freq": 0.5, "in_eq_high_freq": 0.5283} {
		charDefaults[k] = v
	}
}

// inLens (0.9.48): K3 LENGTH. FREE records until stopped (up to 5 minutes);
// the others stop by themselves at exactly that many beats at the tempo.
var inLens = []struct {
	name  string
	beats float64
}{{"FREE", 0}, {"1 BEAT", 1}, {"2 BEATS", 2}, {"1 BAR", 4}, {"2 BARS", 8}, {"4 BARS", 16}, {"8 BARS", 32}, {"16 BARS", 64}}

const inFreeMax = 300.0 // seconds: a FREE take (and the longest of any)

// inStarts (0.16.2): SHIFT + K3 START: when a take starts. AUTO is as it
// was (FREE at once, a set LENGTH on the first hit); BAR starts on the next
// bar line of FM-STEP's sequencer, to the frame (stopped: when PLAY starts),
// so a 1 BAR take is that bar exactly.
const (
	inStartAuto = iota
	inStartNow
	inStartHit
	inStartBar
)

var inStarts = []string{"AUTO", "NOW", "HIT", "BAR"}
var inStartSay = []string{"AUTO  ·  FREE AT ONCE, A SET LENGTH ON THE FIRST HIT", "NOW  ·  AS SOON AS YOU HIT THE PAD", "HIT  ·  ON THE FIRST HIT IT HEARS", "BAR  ·  ON THE NEXT BAR (STOPPED: THE FIRST HIT, OR PLAY)"}
var inTrigSay = []string{"AT ONCE", "ON THE FIRST HIT", "ON THE NEXT BAR"}

func (a *app) inStart() int { return max(0, min(len(inStarts)-1, int(a.char["in_start"]))) }

// inTrig: PREC's start for a take of frames (0: FREE): 0 now, 1 hit, 2 bar
func (a *app) inTrig(frames int) int {
	switch a.inStart() {
	case inStartNow:
		return 0
	case inStartHit:
		return 1
	case inStartBar:
		return 2
	}
	return b2i(frames > 0)
}

// inTrigText: when a take of trig starts, as the screen says it (0.16.5:
// BAR with the sequencer stopped starts on the first hit, or on PLAY's bar)
func (a *app) inTrigText(trig int) string {
	if trig == 2 && !a.sq.playing {
		return "ON THE FIRST HIT (OR PLAY: THE FIRST BAR)"
	}
	return inTrigSay[trig]
}

func (a *app) inLen() int { return max(0, min(len(inLens)-1, int(a.char["in_len"]))) }

// inLenSecs: how long a take will be (FREE: the most it can be)
func (a *app) inLenSecs() float64 {
	l := inLens[a.inLen()]
	if l.beats == 0 {
		return inFreeMax
	}
	bpm, _ := a.inBpm()
	return math.Min(inFreeMax, l.beats*60/bpm)
}

// inMonSend: what the engine gets for MONITOR (nothing until it is turned on)
func (a *app) inMonSend() {
	if a.dsp == nil {
		return
	}
	m := 0.0
	if a.in.monOn {
		m = a.char["in_mon"]
	}
	a.dsp.send("INMON %.3f", m)
}

// inMonToggle: PUSH on SAMPLE IN. The input is heard only when asked for.
func (a *app) inMonToggle() {
	a.in.monOn = !a.in.monOn
	if !a.in.monOn {
		a.in.keep = false
	}
	if a.in.monOn && a.char["in_mon"] < 0.02 {
		a.char["in_mon"] = 0.5
	}
	a.inMonSend()
	if a.in.monOn {
		a.say(fmt.Sprintf("MONITOR ON  ·  %d%%  ·  K2: HOW MUCH", int(math.Round(a.char["in_mon"]*100))))
	} else {
		a.say("MONITOR OFF  ·  PUSH: LISTEN TO THE INPUT")
	}
	a.dirty = true
}

type inState struct {
	menuAt   time.Time // the drop-down list shows until 2.5 s after the last press
	hold     [2]float64
	holdAt   time.Time
	bandPk   [64]float64 // 0.9.47: the spectrum's falling peak line
	bandS    [64]float64 // 0.9.48: the spectrum, smoothed for the curve
	nb       int         // 0.9.49: bands the engine sends (64)
	eqView   bool        // 0.9.49: the middle button: the input EQ
	eqKey    string      // the EQ knob last turned
	keep     bool        // 0.9.49: SHIFT + PUSH: MONITOR stays on outside SAMPLE IN
	lenAcc   int         // 0.9.48: K3 turns, six to a step
	monOn    bool        // 0.9.48: MONITOR is off each time SAMPLE IN opens; PUSH turns it on
	hotAt    time.Time   // last time the input went over -1 dBFS
	lastSrc  int
	lastStat int
	// 0.10.2 RTS: realtime slicing (rts.go)
	rts        bool      // the left button: pads cut slices
	rtsTake    bool      // the take is running (or being saved)
	rtsMarks   []rtsMark // where each tap cut, and onto which pad
	rtsFlash   int       // the slot just hit
	rtsFlashAt time.Time
	rtsBpm     float64 // 0.11.1: the tempo SNAP counts in, caught at the first tap
	rtsHeard   bool
	stamps     []stampReq      // 0.15.5: taps waiting for the engine's PSTAMP (cutstamp.go)
	stampTag   int             // the last tag asked
	stampGot   map[int]float64 // answers not yet used (by tag)
	// 0.11.1 RTS on a pad (rtspad.go): the pad's own sound plays, taps cut it
	prts        bool      // armed (TRIM's left button)
	prtsTake    bool      // the sound is playing and taps cut it
	prtsSrc     int       // the pad played (slot)
	prtsStart   time.Time // when it started
	prtsMarks   []rtsMark // secs: into the played part, at the pad's own speed
	prtsMake    bool      // 0.16.0: MAKE (cutmake.go): K1 / K2 cut the slices
	makeScan    *hitScan  // HITS: the sound's level, read once
	prtsSel     int       // 0.11.3: the slice DATA picked (in time order)
	prtsSend    bool      // SHIFT + middle: the next pad tapped gets the picked slice
	prtsBase    float64   // 0.11.4: where in the sound it was at prtsStart (a retrigger jumps back)
	prtsPlayEnd float64   // 0.15.6: where the slice playing stops (seconds into the played part)
	prtsCur     int       // the slot of the slice playing now (its pad again: retrigger)
	prtsEditAt  time.Time // K1 / K3 moved a point: the pads follow once it settles
	prtsEdit    bool
	prtsZoom    float64 // 0.11.5: DATA zooms the wave (1 = all of it)
	prtsPan     float64 // 0.12.9: where K2 moved the zoomed view (seconds) ...
	prtsPanOn   bool    // ... until a mark is grabbed
	prtsGrab    int     // 0.11.8: the mark DATA moves: 0 none, 1 START (K1), 2 END (K3)
	prtsFollow  bool    // 0.11.8: the view rides the playhead (SHIFT + DATA)
}

func (a *app) inSrc() int { return max(0, min(3, int(a.char["in_src"]))) }

// inApply sends the picked input to the engine (and the codec's input switch).
func (a *app) inApply() {
	if a.dsp == nil {
		return
	}
	src := a.inSrc()
	a.dsp.send("INSRC %d", src)
	a.dsp.send("INGAIN %.1f", a.char["in_gain"])
	a.inEqSend()
	a.inMonSend()
	if src == inRear || src == inMic {
		go inputSwitch(src, a.log)
	}
}

// inActive: the engine opens the input only while SAMPLE IN is on screen.
func (a *app) inActive(on bool) {
	if a.dsp == nil {
		return
	}
	if a.in.keep && a.in.monOn { // 0.9.49: MONITOR stays on: the input keeps running everywhere
		if on {
			a.inApply()
		}
		a.dsp.send("INACT 1")
		return
	}
	a.in.monOn = false // 0.9.48: never straight into the input: PUSH turns MONITOR on
	if on {
		a.inApply()
	}
	a.dsp.send("INACT %d", b2i(on))
}

// inKeepToggle (0.9.49): SHIFT + PUSH: MONITOR stays on after SAMPLE IN
// (play along with the phone while jamming)
func (a *app) inKeepToggle() {
	a.in.keep = !a.in.keep
	if a.in.keep && !a.in.monOn {
		a.inMonToggle()
	}
	if a.in.keep {
		a.say("MONITOR STAYS ON  ·  " + inNames[a.inSrc()] + " PLAYS UNDER EVERYTHING  ·  SHIFT + PUSH: OFF")
	} else {
		a.say("MONITOR ONLY IN SAMPLE IN")
	}
	a.dirty = true
}

// inNext: the INPUT button. First press opens the list, the next ones move.
func (a *app) inNext(dir int) {
	if a.pads.recOn {
		a.say("STOP RECORDING TO CHANGE THE INPUT")
		return
	}
	if time.Since(a.in.menuAt) < 2500*time.Millisecond {
		src := (a.inSrc() + dir + 4) % 4
		a.char["in_src"] = float64(src)
		a.in.monOn = false // 0.9.48: another input starts unheard too
		a.saveCharacter()
		a.inApply()
		a.log("INPUT %s", inNames[src])
	}
	a.in.menuAt = time.Now()
	a.in.hold, a.in.holdAt = [2]float64{}, time.Time{}
	a.say("INPUT  ·  " + inNames[a.inSrc()] + "  ·  " + inHints[a.inSrc()])
	a.dirty = true
}

// inKnob: K1 GAIN, K2 MONITOR, K3 LENGTH; on the EQ face K1 LOW, K2 MID,
// K3 HIGH (SHIFT: their frequencies), also while recording.
func (a *app) inKnob(k, delta int) {
	if a.in.eqView {
		key := "in_eq_" + []string{"low", "mid", "high"}[k]
		if a.shift {
			key += "_freq"
		}
		v, ok := a.knobPick(k, delta, "in:"+key, a.char[key]) // 0.16.2: pick-up (a step a click stalled at the knob's stops)
		if !ok {
			return
		}
		if !a.shift && math.Abs(v-0.5) < 0.012 { // a soft stop at flat
			v = 0.5
		}
		a.char[key] = v
		a.in.eqKey = strings.TrimPrefix(key, "in_")
		a.inEqSend()
		switch {
		case strings.HasSuffix(key, "low_freq"):
			a.say("LOW FREQ " + hzShow(eqLowHz(v)))
		case strings.HasSuffix(key, "mid_freq"):
			a.say("MID FREQ " + hzShow(eqMidHz(v)))
		case strings.HasSuffix(key, "high_freq"):
			a.say("HIGH FREQ " + hzShow(eqHighHz(v)))
		default:
			a.say(strings.ToUpper(strings.TrimPrefix(key, "in_eq_")) + " " + dbShow(v))
		}
		a.saveCharacter()
		a.dirty = true
		return
	}
	// 0.16.2: pick-up on every knob here (they took a step a click, and
	// stalled at the knob's stops)
	switch {
	case k == 2 && a.shift && !a.in.rts: // START
		a.util.shiftUsed = true
		v, ok := a.knobPick(k, delta, "in:start", float64(a.inStart())/float64(len(inStarts)-1))
		if st := int(math.Round(v * float64(len(inStarts)-1))); ok && st != a.inStart() {
			a.char["in_start"] = float64(st)
			a.say("START: " + inStartSay[st])
		}
	case k == 0:
		v, ok := a.knobPick(k, delta, "in:gain", (a.char["in_gain"]+24)/60)
		if !ok {
			return
		}
		a.char["in_gain"] = math.Round((v*60-24)*2) / 2
		a.dsp.send("INGAIN %.1f", a.char["in_gain"])
		a.say(fmt.Sprintf("GAIN %+.1f DB", a.char["in_gain"]))
	case k == 1:
		m, ok := a.knobPick(k, delta, "in:mon", a.char["in_mon"])
		if !ok {
			return
		}
		a.char["in_mon"] = m
		a.inMonSend()
		if a.in.monOn {
			a.say(fmt.Sprintf("MONITOR %d%%", int(math.Round(m*100))))
		} else {
			a.say(fmt.Sprintf("MONITOR %d%% (OFF)  ·  PUSH: LISTEN", int(math.Round(m*100))))
		}
	case k == 2: // 0.9.48: LENGTH
		if a.in.rts { // 0.11.1: K3 is SNAP in RTS (the take runs until LEFT or STOP)
			v, ok := a.knobPick(k, delta, "in:snap", float64(a.rtsSnapIdx())/float64(len(rtsSnaps)-1))
			if st := int(math.Round(v*float64(len(rtsSnaps)-1))) - a.rtsSnapIdx(); ok && st != 0 {
				a.rtsSnapKnob(st * 6)
			}
			return
		}
		if a.pads.recOn {
			a.say("STOP RECORDING TO CHANGE THE LENGTH")
			return
		}
		v, ok := a.knobPick(k, delta, "in:len", float64(a.inLen())/float64(len(inLens)-1))
		l := int(math.Round(v * float64(len(inLens)-1)))
		if !ok || l == a.inLen() {
			return
		}
		a.char["in_len"] = float64(l)
		if l == 0 {
			a.say("LENGTH: FREE  ·  UP TO 5 MINUTES  ·  MIDDLE: STOP")
		} else {
			bpm, heard := a.inBpm()
			a.say(fmt.Sprintf("LENGTH: %s  ·  %.2f S AT %.0f BPM%s  ·  STARTS %s", inLens[l].name, a.inLenSecs(), bpm, map[bool]string{true: " (HEARD)", false: ""}[heard], a.inTrigText(a.inTrig(1))))
		}
	default:
		return
	}
	a.saveCharacter()
	a.dirty = true
}

// parseIL: the engine's meter line, IL <peakL> <peakR> <src> <state>.
func (d *dsp) parseIL(line string) {
	var l, r float64
	var src, st int
	var gap float64
	n, _ := fmt.Sscanf(line, "IL %g %g %d %d %g", &l, &r, &src, &st, &gap)
	if n < 4 {
		return
	}
	d.inMu.Lock()
	d.inPk, d.inSrcSeen, d.inState, d.inAt = [2]float64{l, r}, src, st, time.Now()
	d.inGap = gap
	if gap > 2 {
		d.inGapAt = time.Now()
	}
	d.inMu.Unlock()
}

// inaData (0.9.47): the engine's SAMPLE IN analysis, INA lines (~12 a second)
type inaData struct {
	bands   [64]float64 // dB, 40 Hz .. 12 kHz (0.9.49: 64 bands; 32 before)
	n       int
	key     int // 0-11 major, 12-23 minor, -1 none yet
	keyConf int
	bpm     float64
	bpmConf int
	level   float64
	at      time.Time
}

func (d *dsp) parseINA(line string) {
	f := strings.Fields(line)
	if len(f) < 7 || (len(f[1]) != 64 && len(f[1]) != 128) {
		return
	}
	var x inaData
	x.n = len(f[1]) / 2
	for b := 0; b < x.n; b++ {
		v, err := strconv.ParseUint(f[1][2*b:2*b+2], 16, 8)
		if err != nil {
			return
		}
		x.bands[b] = float64(v)/255*78 - 78
	}
	x.key, _ = strconv.Atoi(f[2])
	x.keyConf, _ = strconv.Atoi(f[3])
	b10, _ := strconv.Atoi(f[4])
	x.bpm = float64(b10) / 10
	x.bpmConf, _ = strconv.Atoi(f[5])
	x.level, _ = strconv.ParseFloat(f[6], 64)
	x.at = time.Now()
	d.inMu.Lock()
	d.ina = x
	d.inMu.Unlock()
}

var noteNames12 = []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// keyText: 21 -> "A MIN", 0 -> "C MAJ"
func keyText(k int) string {
	if k < 0 || k > 23 {
		return "-"
	}
	if k >= 12 {
		return noteNames12[k-12] + " MIN"
	}
	return noteNames12[k] + " MAJ"
}

// fmtSecs: 7.5 S, 1:05
func fmtSecs(t float64) string {
	if t < 60 {
		return fmt.Sprintf("%.1f S", t)
	}
	return fmt.Sprintf("%d:%02d", int(t)/60, int(t)%60)
}

// inGapRecent: the input had holes in the last 1.5 s.
func (d *dsp) inGapRecent() bool {
	d.inMu.Lock()
	defer d.inMu.Unlock()
	return !d.inGapAt.IsZero() && time.Since(d.inGapAt) < 1500*time.Millisecond
}

// drawRecIn: SAMPLE IN. 0.9.49: two faces on the middle button: the take
// (level, spectrum, KEY / BPM, time) and the input EQ; the pad you are
// sampling onto starts and stops the take.
func (a *app) drawRecIn(c *gfx.Canvas) {
	if i := a.smp.sel; i >= 0 && i < 16 && !a.in.rts { // 0.18.2: the target pad follows the take (waiting > recording) as it happens
		r, g, b := a.recInPadColour()
		a.padColour(i, r, g, b)
	}
	i := a.padSel()
	src := a.inSrc()
	lit := -1
	switch {
	case a.in.rts:
		lit = 0
	case a.in.eqView:
		lit = 1
	}
	btnLegend(c, [3]string{"RTS", "EQ", "INPUT"}, lit)
	a.recAutoStop()
	if !a.in.eqView {
		if a.in.rts { // 0.10.2
			w := c.Text(10, 46, "RTS", gfx.Big, uRed, gfx.Left|gfx.Mid)
			c.Text(10+w+8, 47, fmt.Sprintf("REALTIME SLICES ONTO TRACK %d BANK %s  ·  %s", a.sampleTrack()+1, bankName(a.pads.bank), inNames[src]), gfx.Small, uDim, gfx.Left|gfx.Mid)
		} else {
			w := c.Text(10, 46, "SAMPLE IN", gfx.Big, uText, gfx.Left|gfx.Mid)
			c.Text(10+w+8, 47, "ONTO "+slotName(i)+"  ·  "+inNames[src], gfx.Small, uDim, gfx.Left|gfx.Mid)
		}
	}

	// the level and the analysis (both faces)
	var pk [2]float64
	st := 1
	fresh := false
	if a.dsp != nil {
		a.dsp.inMu.Lock()
		pk, st = a.dsp.inPk, a.dsp.inState
		fresh = time.Since(a.dsp.inAt) < 500*time.Millisecond && a.dsp.inSrcSeen == src
		a.dsp.inMu.Unlock()
	}
	if !fresh {
		pk = [2]float64{}
	}
	if expired := time.Since(a.in.holdAt) > 1500*time.Millisecond; expired {
		a.in.hold, a.in.holdAt = pk, time.Now()
	} else {
		a.in.hold = [2]float64{math.Max(a.in.hold[0], pk[0]), math.Max(a.in.hold[1], pk[1])}
	}
	db := func(v float64) float64 {
		if v < 1e-6 {
			return -120
		}
		return 20 * math.Log10(v)
	}
	pos := func(v float64) float64 { return math.Max(0, math.Min(1, (db(v)+60)/60)) }
	if db(math.Max(pk[0], pk[1])) > -1 {
		a.in.hotAt = time.Now()
	}
	var ina inaData
	if a.dsp != nil {
		a.dsp.inMu.Lock()
		ina = a.dsp.ina
		a.dsp.inMu.Unlock()
	}
	live := fresh && time.Since(ina.at) < 600*time.Millisecond
	nb := ina.n
	if nb == 0 {
		nb = 64
	}
	for b := 0; b < 64; b++ {
		v := 0.0
		if live && b < nb {
			v = math.Max(0, math.Min(1, (ina.bands[b]+66)/60))
		}
		a.in.bandS[b] += (v - a.in.bandS[b]) * 0.6
		a.in.bandPk[b] = math.Max(a.in.bandS[b], a.in.bandPk[b]-0.01)
	}
	a.in.nb = nb

	if a.in.eqView {
		c.RoundRect(8, 40, 304, 98, 10, uPanel, 1)
		a.ui.eqInput = true
		a.graphEQWith(c, uRed, a.inEqVal, a.in.eqKey)
		a.ui.eqInput = false
		w := c.Text(10, 148, "INPUT EQ", gfx.Label, uText, gfx.Left|gfx.Mid)
		c.Text(10+w+8, 148, "ONTO "+slotName(i)+"  ·  "+inNames[src], gfx.Small, uDim, gfx.Left|gfx.Mid)
		if a.pads.recOn {
			if int(time.Since(a.pads.recStart).Seconds()*2)%2 == 0 {
				c.Circle(240, 148, 3.5, uRed, 1)
			}
			c.Text(247, 148, "RECORDING", gfx.Small, uRed, gfx.Left|gfx.Mid)
		}
		// a slim meter so the level can be watched while the EQ moves
		for ch := 0; ch < 2; ch++ {
			y := 158.0 + float64(ch)*5
			c.Line(30, y, 300, y, 2.5, uPanel2, 1)
			if lv := pos(pk[ch]); lv > 0.002 {
				col := uint32(uLime)
				if db(pk[ch]) > -6 {
					col = 0xF2B33D
				}
				if db(pk[ch]) > -1 {
					col = uRed
				}
				c.Line(30, y, 30+270*lv, y, 2.5, col, 0.95)
			}
		}
		lab := func(k int, key string) string {
			return dbShow(a.char["in_eq_"+key])
		}
		active := -1
		if time.Since(a.ui.touchAt) < 2*time.Second && strings.HasPrefix(a.ui.touchKey, "smp") {
			active = int(a.ui.touchKey[3] - '0')
		}
		for k, key := range []string{"low", "mid", "high"} { // 0.16.2: the pick-up
			if a.shift {
				key += "_freq"
			}
			cutShow(k, "in:in_eq_"+key, a.char["in_eq_"+key], nil)
		}
		if a.shift {
			mockKnobs(c, [3]string{"LOW FREQ", "MID FREQ", "HIGH FREQ"},
				[3]string{hzShow(eqLowHz(a.char["in_eq_low_freq"])), hzShow(eqMidHz(a.char["in_eq_mid_freq"])), hzShow(eqHighHz(a.char["in_eq_high_freq"]))},
				[3]float64{a.char["in_eq_low_freq"], a.char["in_eq_mid_freq"], a.char["in_eq_high_freq"]}, active)
		} else {
			mockKnobs(c, [3]string{"LOW", "MID", "HIGH"}, [3]string{lab(0, "low"), lab(1, "mid"), lab(2, "high")},
				[3]float64{a.char["in_eq_low"], a.char["in_eq_mid"], a.char["in_eq_high"]}, active)
		}
		a.animate(time.Now().Add(80 * time.Millisecond))
		a.uiBottom(c, "PAD "+slotName(i)+": RECORD  ·  ERASE: FLAT  ·  SHIFT: FREQUENCIES  ·  MIDDLE: BACK")
		return
	}

	glass(c, 8, 58, 304, 116, 10, uRed)
	// level: hairline meters on a dB scale and the GAIN marker on the same scale
	x0, wm := 30.0, 270.0
	mx := func(dbv float64) float64 { return x0 + wm*math.Max(0, math.Min(1, (dbv+60)/60)) }
	for _, t := range []float64{-48, -36, -24, -18, -12, -6, -3, 0} {
		al := 0.16
		if t == 0 || t == -6 || t == -18 {
			al = 0.28
		}
		c.Line(mx(t), 62, mx(t), 75, 0.6, 0xFFFFFF, al)
	}
	for ch := 0; ch < 2; ch++ {
		y := 64.0 + float64(ch)*7
		c.Text(x0-9, y+1, []string{"L", "R"}[ch], gfx.Small, uDim, gfx.Center|gfx.Mid)
		c.Line(x0, y+1, x0+wm, y+1, 3, uPanel2, 1)
		if lv := pos(pk[ch]); lv > 0.002 {
			from := 0.0
			for _, sg := range []struct {
				to  float64
				col uint32
			}{{(60 - 18) / 60.0, uLime}, {(60 - 6) / 60.0, 0xF2B33D}, {1, uRed}} {
				if lv <= from {
					break
				}
				c.Line(x0+wm*from, y+1, x0+wm*math.Min(lv, sg.to), y+1, 3, sg.col, 0.95)
				from = sg.to
			}
		}
		hcol := uint32(uLime)
		if db(a.in.hold[ch]) > -6 {
			hcol = 0xF2B33D
		}
		if db(a.in.hold[ch]) > -1 {
			hcol = uRed
		}
		if hx := x0 + wm*pos(a.in.hold[ch]); hx > x0+1 {
			c.Line(hx, y-1.5, hx, y+3.5, 1.4, hcol, 1)
		}
	}
	for _, t := range []struct {
		v float64
		s string
	}{{-48, "-48"}, {-24, "-24"}, {-12, "-12"}, {-6, "-6"}, {0, "0"}} {
		c.Text(mx(t.v), 80, t.s, gfx.Small, uFaint, gfx.Center|gfx.Mid)
	}
	{
		g := a.char["in_gain"]
		gx := x0 + wm*(g+24)/60
		gc := knobCols[0]
		c.Line(x0, 88, x0+wm, 88, 0.6, gc, 0.25)
		c.Line(x0+wm*24/60, 86, x0+wm*24/60, 90, 0.8, gc, 0.4)
		c.Poly([]float64{gx - 4, gx + 4, gx}, []float64{91, 91, 85}, gc, 1)
		lab := fmt.Sprintf("GAIN %+.1f", g)
		if a.inEqOn() {
			lab += "  ·  EQ ON"
		}
		if gx > x0+wm-80 {
			c.Text(gx-7, 88, lab, gfx.Small, gc, gfx.Right|gfx.Mid)
		} else {
			c.Text(gx+7, 88, lab, gfx.Small, gc, gfx.Left|gfx.Mid)
		}
	}
	// the spectrum, as on the parameter pages: a soft fill, a bright line,
	// the peaks falling slowly, the + grid behind. 0.10.2: RTS draws its
	// slices there instead.
	const sx0, sx1, sy0, sy1 = 16.0, 304.0, 96.0, 134.0
	if a.in.rts {
		a.drawRTS(c)
	}
	if !a.in.rts {
		for _, f := range []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000} {
			x := sx0 + math.Log(f/40)/math.Log(300)*(sx1-sx0)
			for _, fy := range []float64{0.25, 0.5, 0.75} {
				y := sy0 + (sy1-sy0)*fy
				c.Line(x-1.5, y, x+1.5, y, 0.6, 0xFFFFFF, 0.10)
				c.Line(x, y-1.5, x, y+1.5, 0.6, 0xFFFFFF, 0.10)
			}
		}
		c.Line(sx0, sy1, sx1, sy1, 0.6, 0xFFFFFF, 0.14)
		// 0.9.52: a dot matrix: a column of dots per band (the bars' clarity,
		// finer), coloured low to high, the falling peak a brighter dot
		nb = max(2, a.in.nb)
		cw := (sx1 - sx0) / float64(nb)
		pitch := 3.0
		rows := int((sy1 - sy0) / pitch)
		for b := 0; b < nb; b++ {
			x := sx0 + (float64(b)+0.5)*cw
			col := gfx.Mix(knobCols[0], knobCols[2], float64(b)/float64(nb-1))
			lit := int(math.Round(a.in.bandS[b] * float64(rows)))
			for r := 0; r < rows; r++ {
				y := sy1 - 1.5 - float64(r)*pitch
				if r < lit {
					c.Circle(x, y, 1.05, col, 0.55+0.45*float64(r)/float64(rows))
				} else {
					c.Circle(x, y, 0.55, 0xFFFFFF, 0.07)
				}
			}
			if pk := int(math.Round(a.in.bandPk[b] * float64(rows))); pk > 0 && pk <= rows {
				c.Circle(x, sy1-1.5-float64(pk-1)*pitch, 1.15, uText, 0.85)
			}
		}
		for _, l := range []struct {
			f float64
			t string
		}{{100, "100"}, {1000, "1K"}, {10000, "10K"}} {
			c.Text(sx0+math.Log(l.f/40)/math.Log(300)*(sx1-sx0), sy1+5, l.t, gfx.Small, uFaint, gfx.Center|gfx.Mid)
		}
	}
	chip := func(xr float64, big, small string, sure bool) {
		bwd := gfx.Label.Width(big) + gfx.Small.Width(small) + 20
		col := uint32(uText)
		if !sure {
			col = uDim
		}
		c.RoundRectLine(xr-bwd, 143, bwd, 16, 8, 1, col, 0.6)
		wb := c.Text(xr-bwd+8, 151, big, gfx.Label, col, gfx.Left|gfx.Mid)
		c.Text(xr-bwd+12+wb, 151.5, small, gfx.Small, uDim, gfx.Left|gfx.Mid)
	}
	switch {
	case !live:
		chip(304, "BPM", "-", false)
		chip(214, "KEY", "-", false)
	default:
		bt, bs := "BPM", "LISTENING"
		if ina.bpm > 0 {
			bt, bs = fmt.Sprintf("%.0f BPM", ina.bpm), fmt.Sprintf("%d%%", ina.bpmConf)
		}
		chip(304, bt, bs, ina.bpmConf >= 25)
		kt, ks := "KEY", "LISTENING"
		if ina.key >= 0 {
			kt, ks = keyText(ina.key), fmt.Sprintf("%d%%", ina.keyConf)
		}
		chip(214, kt, ks, ina.keyConf >= 40)
	}
	a.dsp.pads.mu.Lock()
	n, waiting := a.dsp.pads.recLen, a.dsp.pads.recWait
	a.dsp.pads.mu.Unlock()
	status := ""
	switch {
	case a.pads.recOn && !a.pads.recStop && waiting && a.pads.recTrig == 2: // 0.16.2
		status = map[bool]string{true: "WAITING FOR THE NEXT BAR  ·  THE TAKE STARTS ON IT", false: "WAITING FOR THE FIRST HIT  ·  OR PRESS PLAY: THE FIRST BAR"}[a.sq.playing] // 0.16.5
	case a.pads.recOn && !a.pads.recStop && waiting:
		status = "WAITING FOR THE FIRST HIT  ·  THE LOOP STARTS ON IT"
	case src == inUSB && a.dsp != nil && a.dsp.inGapRecent():
		a.dsp.inMu.Lock()
		g := a.dsp.inGap
		a.dsp.inMu.Unlock()
		status = fmt.Sprintf("HOLES IN WHAT THE PHONE SENDS (%.0f %%)  ·  NOT THE MPC", math.Max(2, g))
	case time.Since(a.in.hotAt) < 1500*time.Millisecond:
		status = "TOO HOT  ·  TURN K1 GAIN DOWN"
	case src != inMix && st == 2:
		status = map[bool]string{true: "WAITING FOR THE PHONE  ·  PICK THE MPC AS ITS SPEAKER AND PRESS PLAY", false: "WAITING FOR SOUND"}[src == inUSB]
	case src != inMix && st < 0:
		status = "THIS INPUT DID NOT OPEN  ·  SEE APP.LOG"
	case fresh && db(math.Max(a.in.hold[0], a.in.hold[1])) < -40:
		status = "VERY QUIET  ·  TURN K1 GAIN UP"
	case a.in.keep && a.in.monOn:
		status = "MONITOR STAYS ON OUTSIDE SAMPLE IN  ·  SHIFT + PUSH: OFF"
	}
	secs := float64(n) / 48000
	limit := a.inLenSecs()
	if a.in.rts {
		limit = inFreeMax
	}
	switch {
	case a.pads.recOn && a.pads.recStop:
		secs = math.Max(secs, float64(a.pads.recFrames)/48000)
		c.Text(36, 151, "SAVING", gfx.Label, uDim, gfx.Left|gfx.Mid)
	case a.pads.recOn:
		if a.pads.recFrames == 0 {
			secs = math.Max(secs, time.Since(a.pads.recStart).Seconds())
		}
		if int(time.Since(a.pads.recStart).Seconds()*2)%2 == 0 {
			c.Circle(24, 151, 4, uRed, 1)
		}
	}
	if !(a.pads.recOn && a.pads.recStop) {
		c.Text(36, 151, fmtSecs(math.Min(secs, limit)), gfx.Label, uText, gfx.Left|gfx.Mid)
	}
	c.Line(84, 151, 134, 151, 3, uPanel2, 1)
	if f := math.Min(1, secs/limit); f > 0 {
		c.Line(84, 151, 84+50*f, 151, 3, uRed, 0.95)
	}
	if inLens[a.inLen()].beats > 0 {
		nbt := int(inLens[a.inLen()].beats)
		step := max(1, nbt/16)
		for k := step; k < nbt; k += step {
			x := 84 + 50*float64(k)/float64(nbt)
			c.Line(x, 148.5, x, 153.5, 0.6, uText, 0.35)
		}
	}
	if status != "" {
		col := uint32(uDim)
		if strings.HasPrefix(status, "TOO HOT") {
			col = uRed
		}
		c.Text(160, 167, status, gfx.Small, col, gfx.Center|gfx.Mid)
	}
	monTxt := "OFF"
	if a.in.monOn {
		monTxt = fmt.Sprintf("%d%%", int(math.Round(a.char["in_mon"]*100)))
		if a.in.keep {
			monTxt += " KEEP"
		}
	}
	lenTxt := inLens[a.inLen()].name
	if inLens[a.inLen()].beats > 0 {
		bpm, heard := a.inBpm()
		lenTxt += fmt.Sprintf("  %.0f", bpm)
		if heard {
			lenTxt += " HEARD"
		}
	} else {
		lenTxt += "  5 MIN"
	}
	k3l, k3n, k3key := "LENGTH", float64(a.inLen())/float64(len(inLens)-1), "in:len"
	if a.shift && !a.in.rts { // 0.16.2
		k3l, k3n, k3key, lenTxt = "START", float64(a.inStart())/float64(len(inStarts)-1), "in:start", inStarts[a.inStart()]
	}
	if a.in.rts { // 0.11.1: SNAP
		bpm, heard := a.rtsBpmNow()
		k3l, k3n, k3key = "SNAP", float64(a.rtsSnapIdx())/float64(len(rtsSnaps)-1), "in:snap"
		lenTxt = rtsSnaps[a.rtsSnapIdx()].name + fmt.Sprintf("  %.0f", bpm)
		if heard {
			lenTxt += " HEARD"
		}
	}
	mockKnobs(c, [3]string{"GAIN", "MONITOR", k3l},
		[3]string{fmt.Sprintf("%+.1f DB", a.char["in_gain"]), monTxt, lenTxt},
		[3]float64{(a.char["in_gain"] + 24) / 60, a.char["in_mon"] * b2f(a.in.monOn), k3n}, -1)
	cutShow(0, "in:gain", (a.char["in_gain"]+24)/60, nil) // 0.16.2: the pick-up shows on the knob bars
	cutShow(1, "in:mon", a.char["in_mon"], nil)
	cutShow(2, k3key, k3n, nil)

	if time.Since(a.in.menuAt) < 2500*time.Millisecond {
		mx0, my := 196.0, 58.0
		c.RoundRect(mx0, my, 116, 4*20+8, 8, uBG, 0.96)
		c.RoundRect(mx0, my, 116, 4*20+8, 8, uRed, 0.12)
		for k := 0; k < 4; k++ {
			y := my + 14 + float64(k)*20
			if k == src {
				c.RoundRect(mx0+6, y-8, 104, 16, 8, uRed, 0.9)
				c.Text(mx0+58, y, inNames[k], gfx.Label, uBG, gfx.Center|gfx.Mid)
			} else {
				c.Text(mx0+58, y, inNames[k], gfx.Label, uDim, gfx.Center|gfx.Mid)
			}
		}
		a.animate(time.Now().Add(200 * time.Millisecond))
	}
	a.animate(time.Now().Add(80 * time.Millisecond))
	if time.Since(a.in.menuAt) < 2500*time.Millisecond {
		a.uiBottom(c, "DATA / RIGHT: MOVE  ·  PUSH: PICK")
	} else if a.in.rts && a.in.rtsTake {
		a.uiBottom(c, "PADS: CUT A SLICE  ·  PAD BANK: NEXT TRACK  ·  LEFT: DONE")
	} else if a.in.rts {
		a.uiBottom(c, "TAP A PAD TO START  ·  PAD BANK: TRACK  ·  LEFT: RTS OFF")
	} else {
		a.uiBottom(c, "PAD "+slotName(i)+": RECORD · STOP  ·  MIDDLE: EQ  ·  PUSH: MONITOR")
	}
}

// recAutoStop: a take stops at its LENGTH (or 5 minutes), on either face
func (a *app) recAutoStop() {
	if !a.pads.recOn || a.dsp == nil {
		return
	}
	if a.in.rtsTake && !a.pads.recStop && time.Since(a.pads.recStart).Seconds() >= inFreeMax+0.2 { // 0.10.2
		a.rtsToggle()
		return
	}
	if a.pads.recStop {
		if time.Since(a.pads.stopAt) > 30*time.Second { // the engine never answered
			a.pads.recOn = false
		}
		return
	}
	a.dsp.pads.mu.Lock()
	n := a.dsp.pads.recLen
	a.dsp.pads.mu.Unlock()
	if a.pads.recFrames > 0 {
		if n >= a.pads.recFrames {
			a.recInToggle()
		}
	} else if time.Since(a.pads.recStart).Seconds() >= inFreeMax+0.2 {
		a.recInToggle()
	}
}

// inCurve: the input's bands as a smooth curve (log 40 Hz .. 12 kHz)
func (a *app) inCurve(v []float64, x0, y0, x1, y1 float64) ([]float64, []float64) {
	nb := max(2, min(len(v), a.in.nb))
	bx := func(b float64) float64 { return x0 + (b+0.5)/float64(nb)*(x1-x0) }
	at := func(k int) float64 { return v[max(0, min(nb-1, k))] }
	var xs, ys []float64
	for b := 0; b < nb-1; b++ {
		for st := 0; st < 3; st++ {
			t := float64(st) / 3
			p0, p1, p2, p3 := at(b-1), at(b), at(b+1), at(b+2)
			u := 0.5 * (2*p1 + (p2-p0)*t + (2*p0-5*p1+4*p2-p3)*t*t + (3*p1-p0-3*p2+p3)*t*t*t)
			xs = append(xs, bx(float64(b)+t))
			ys = append(ys, y1-(y1-y0)*math.Max(0, math.Min(1, u)))
		}
	}
	xs = append(xs, bx(float64(nb-1)))
	ys = append(ys, y1-(y1-y0)*math.Max(0, math.Min(1, v[nb-1])))
	return xs, ys
}

// inEqVal: the input EQ's values under the instruments' EQ names
func (a *app) inEqVal(key string) float64 {
	if v, ok := a.char["in_"+key]; ok {
		return v
	}
	return 0.5
}

// inEqFlat (0.9.52): ERASE on the EQ face: flat again (the frequencies too)
func (a *app) inEqFlat() {
	for k, v := range map[string]float64{"in_eq_low": 0.5, "in_eq_mid": 0.5, "in_eq_high": 0.5, "in_eq_low_freq": 0.574, "in_eq_mid_freq": 0.5, "in_eq_high_freq": 0.5283} {
		a.char[k] = v
	}
	a.inEqSend()
	a.saveCharacter()
	a.say("INPUT EQ FLAT")
	a.dirty = true
}

func (a *app) inEqOn() bool {
	for _, k := range []string{"in_eq_low", "in_eq_mid", "in_eq_high"} {
		if math.Abs(a.char[k]-0.5) > 0.004 {
			return true
		}
	}
	return false
}

func (a *app) inEqSend() {
	if a.dsp == nil {
		return
	}
	c := a.char
	a.dsp.send("INEQ %.4f %.4f %.4f %.4f %.4f %.4f", c["in_eq_low"], c["in_eq_mid"], c["in_eq_high"], c["in_eq_low_freq"], c["in_eq_mid_freq"], c["in_eq_high_freq"])
}

// inBpm: the tempo a set LENGTH counts in: the BPM heard on an input when
// sure enough (a phone playing its own song), else FM-STEP's tempo
func (a *app) inBpm() (float64, bool) {
	if a.inSrc() != inMix && a.dsp != nil {
		a.dsp.inMu.Lock()
		ina := a.dsp.ina
		a.dsp.inMu.Unlock()
		if time.Since(ina.at) < 3*time.Second && ina.bpm > 0 && ina.bpmConf >= 45 {
			return ina.bpm, true
		}
	}
	bpm := a.proj.G["tempo"]
	if bpm <= 0 {
		bpm = 120
	}
	return bpm, false
}
