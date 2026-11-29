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
}

type inState struct {
	menuAt   time.Time // the drop-down list shows until 2.5 s after the last press
	hold     [2]float64
	holdAt   time.Time
	bandPk   [32]float64 // 0.9.47: the spectrum's falling peak dots
	hotAt    time.Time   // last time the input went over -1 dBFS
	lastSrc  int
	lastStat int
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
	a.dsp.send("INMON %.3f", a.char["in_mon"])
	if src == inRear || src == inMic {
		go inputSwitch(src, a.log)
	}
}

// inActive: the engine opens the input only while SAMPLE IN is on screen.
func (a *app) inActive(on bool) {
	if a.dsp == nil {
		return
	}
	if on {
		a.inApply()
	}
	a.dsp.send("INACT %d", b2i(on))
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
		a.char["in_mon"] = map[bool]float64{true: 0, false: 1}[src == inMic] // the mic and the speaker: feedback
		a.saveCharacter()
		a.inApply()
		a.log("INPUT %s", inNames[src])
	}
	a.in.menuAt = time.Now()
	a.in.hold, a.in.holdAt = [2]float64{}, time.Time{}
	a.say("INPUT  ·  " + inNames[a.inSrc()] + "  ·  " + inHints[a.inSrc()])
	a.dirty = true
}

// inKnob: K1 GAIN, K2 MONITOR.
func (a *app) inKnob(k, delta int) {
	switch k {
	case 0:
		g := math.Max(-24, math.Min(36, a.char["in_gain"]+0.5*float64(delta)))
		a.char["in_gain"] = math.Round(g*2) / 2
		a.dsp.send("INGAIN %.1f", a.char["in_gain"])
		a.say(fmt.Sprintf("GAIN %+.1f DB", a.char["in_gain"]))
	case 1:
		m := math.Max(0, math.Min(1, a.char["in_mon"]+0.02*float64(delta)))
		a.char["in_mon"] = m
		a.dsp.send("INMON %.3f", m)
		a.say(fmt.Sprintf("MONITOR %d%%", int(math.Round(m*100))))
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
	bands   [32]float64 // dB, 40 Hz .. 12 kHz
	key     int         // 0-11 major, 12-23 minor, -1 none yet
	keyConf int
	bpm     float64
	bpmConf int
	level   float64
	at      time.Time
}

func (d *dsp) parseINA(line string) {
	f := strings.Fields(line)
	if len(f) < 7 || len(f[1]) != 64 {
		return
	}
	var x inaData
	for b := 0; b < 32; b++ {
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

// inGapRecent: the input had holes in the last 1.5 s.
func (d *dsp) inGapRecent() bool {
	d.inMu.Lock()
	defer d.inMu.Unlock()
	return !d.inGapAt.IsZero() && time.Since(d.inGapAt) < 1500*time.Millisecond
}

// drawRecIn: SAMPLE IN.
func (a *app) drawRecIn(c *gfx.Canvas) {
	i := a.padSel()
	src := a.inSrc()
	mid := "RECORD"
	if a.pads.recOn {
		mid = "STOP"
	}
	btnLegend(c, [3]string{"BACK", mid, "INPUT"}, map[bool]int{true: 1, false: -1}[a.pads.recOn])
	c.Text(10, 46, "SAMPLE IN", gfx.Big, uText, gfx.Left|gfx.Mid)
	c.Text(112, 47, "ONTO "+slotName(i)+"  ·  "+inNames[src], gfx.Small, uDim, gfx.Left|gfx.Mid)
	glass(c, 8, 58, 304, 116, 10, uRed)

	// the level: two bars, -60..0 dBFS, 1.5 s peak hold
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
	// 0.9.47: the level (two thin bars, -60..0 dBFS, 1.5 s peak hold) ...
	x0, w := 30.0, 270.0
	for ch := 0; ch < 2; ch++ {
		y := 64.0 + float64(ch)*8
		col := uint32(uLime)
		if db(a.in.hold[ch]) > -6 {
			col = 0xF2B33D // amber: loud
		}
		if db(a.in.hold[ch]) > -1 {
			col = uRed
		}
		c.Text(x0-9, y+2.5, []string{"L", "R"}[ch], gfx.Small, uDim, gfx.Center|gfx.Mid)
		c.RoundRect(x0, y, w, 5, 2.5, uPanel2, 1)
		c.RoundRect(x0, y, w*pos(pk[ch]), 5, 2.5, col, 0.95)
		hx := x0 + w*pos(a.in.hold[ch])
		c.Line(hx, y-1.5, hx, y+6.5, 1.2, col, 1)
	}
	// ... and what it sounds like: 32 bands, 40 Hz .. 12 kHz, with a peak dot
	var ina inaData
	if a.dsp != nil {
		a.dsp.inMu.Lock()
		ina = a.dsp.ina
		a.dsp.inMu.Unlock()
	}
	live := fresh && time.Since(ina.at) < 600*time.Millisecond
	const sx0, sy0, sy1 = 16.0, 84.0, 130.0
	bw := (304 - sx0) / 32
	for b := 0; b < 32; b++ {
		v := 0.0
		if live {
			v = math.Max(0, math.Min(1, (ina.bands[b]+66)/60))
		}
		a.in.bandPk[b] = math.Max(v, a.in.bandPk[b]-0.012)
		x := sx0 + float64(b)*bw
		col := gfx.Mix(knobCols[0], knobCols[2], float64(b)/31)
		c.RoundRect(x+1, sy0, bw-2, sy1-sy0, 1.5, uPanel2, 0.5)
		if h := (sy1 - sy0) * v; h > 0.5 {
			c.RoundRect(x+1, sy1-h, bw-2, h, 1.5, col, 0.85)
		}
		c.Line(x+1.5, sy1-(sy1-sy0)*a.in.bandPk[b], x+bw-1.5, sy1-(sy1-sy0)*a.in.bandPk[b], 1, col, 0.9)
	}
	for _, l := range []struct {
		f float64
		t string
	}{{100, "100"}, {1000, "1K"}, {10000, "10K"}} {
		c.Text(sx0+math.Log(l.f/40)/math.Log(300)*32*bw, sy1+6, l.t, gfx.Small, uFaint, gfx.Center|gfx.Mid)
	}
	// KEY and BPM, as far as the last few seconds tell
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
	status := ""
	switch {
	case src == inUSB && a.dsp != nil && a.dsp.inGapRecent():
		// 0.9.35: B05's raw take: the iPhone sent ~400 frames of silence in
		// every 1024 (its 23 ms audio cycle) - holes that arrive in the data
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
	}

	// time, while recording
	a.dsp.pads.mu.Lock()
	n := a.dsp.pads.recLen
	a.dsp.pads.mu.Unlock()
	secs := float64(n) / 48000
	if a.pads.recOn {
		secs = math.Max(secs, time.Since(a.pads.recStart).Seconds())
		if secs >= padMaxSecs+0.2 {
			a.recInToggle()
		}
		if int(time.Since(a.pads.recStart).Seconds()*2)%2 == 0 {
			c.Circle(24, 151, 4, uRed, 1)
		}
	}
	c.Text(36, 151, fmt.Sprintf("%.1f S", math.Min(secs, padMaxSecs)), gfx.Label, uText, gfx.Left|gfx.Mid)
	c.RoundRect(80, 149, 50, 4, 2, uPanel2, 1)
	c.RoundRect(80, 149, 50*math.Min(1, secs/padMaxSecs), 4, 2, uRed, 0.9)
	if status != "" {
		col := uint32(uDim)
		if strings.HasPrefix(status, "TOO HOT") {
			col = uRed
		}
		c.Text(160, 167, status, gfx.Small, col, gfx.Center|gfx.Mid)
	}

	// knobs: GAIN, MONITOR
	c.Text(60, 190, fmt.Sprintf("GAIN %+.1f DB", a.char["in_gain"]), gfx.Label, uText, gfx.Center|gfx.Mid)
	c.Text(160, 190, fmt.Sprintf("MONITOR %d%%", int(math.Round(a.char["in_mon"]*100))), gfx.Label, uText, gfx.Center|gfx.Mid)

	// the INPUT drop-down
	if time.Since(a.in.menuAt) < 2500*time.Millisecond {
		mx, my := 196.0, 58.0
		c.RoundRect(mx, my, 116, 4*20+8, 8, uBG, 0.96)
		c.RoundRect(mx, my, 116, 4*20+8, 8, uRed, 0.12)
		for k := 0; k < 4; k++ {
			y := my + 14 + float64(k)*20
			if k == src {
				c.RoundRect(mx+6, y-8, 104, 16, 8, uRed, 0.9)
				c.Text(mx+58, y, inNames[k], gfx.Label, uBG, gfx.Center|gfx.Mid)
			} else {
				c.Text(mx+58, y, inNames[k], gfx.Label, uDim, gfx.Center|gfx.Mid)
			}
		}
		a.animate(time.Now().Add(200 * time.Millisecond))
	}
	a.animate(time.Now().Add(120 * time.Millisecond)) // the meter moves
	if time.Since(a.in.menuAt) < 2500*time.Millisecond {
		a.uiBottom(c, "DATA / RIGHT: MOVE  ·  PUSH: PICK")
	} else {
		a.uiBottom(c, "MIDDLE: RECORD · STOP  ·  DATA / RIGHT: INPUT  ·  K1 GAIN  ·  K2 MONITOR")
	}
}
