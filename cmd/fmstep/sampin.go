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
	charDefaults["in_len"] = 0 // 0.9.48: K3 LENGTH (inLens)
}

// inLens (0.9.48): K3 LENGTH. FREE records until stopped (up to 5 minutes);
// the others stop by themselves at exactly that many beats at the tempo.
var inLens = []struct {
	name  string
	beats float64
}{{"FREE", 0}, {"1 BEAT", 1}, {"2 BEATS", 2}, {"1 BAR", 4}, {"2 BARS", 8}, {"4 BARS", 16}, {"8 BARS", 32}, {"16 BARS", 64}}

const inFreeMax = 300.0 // seconds: a FREE take (and the longest of any)

func (a *app) inLen() int { return max(0, min(len(inLens)-1, int(a.char["in_len"]))) }

// inLenSecs: how long a take will be (FREE: the most it can be)
func (a *app) inLenSecs() float64 {
	l := inLens[a.inLen()]
	if l.beats == 0 {
		return inFreeMax
	}
	bpm := a.proj.G["tempo"]
	if bpm <= 0 {
		bpm = 120
	}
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
	bandPk   [32]float64 // 0.9.47: the spectrum's falling peak dots
	bandS    [32]float64 // 0.9.48: the spectrum, smoothed for the curve
	lenAcc   int         // 0.9.48: K3 turns, six to a step
	monOn    bool        // 0.9.48: MONITOR is off each time SAMPLE IN opens; PUSH turns it on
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
	a.in.monOn = false // 0.9.48: never straight into the input: PUSH turns MONITOR on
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
		a.inMonSend()
		if a.in.monOn {
			a.say(fmt.Sprintf("MONITOR %d%%", int(math.Round(m*100))))
		} else {
			a.say(fmt.Sprintf("MONITOR %d%% (OFF)  ·  PUSH: LISTEN", int(math.Round(m*100))))
		}
	case 2: // 0.9.48: LENGTH
		if a.pads.recOn {
			a.say("STOP RECORDING TO CHANGE THE LENGTH")
			return
		}
		a.in.lenAcc += delta
		st := a.in.lenAcc / 6
		a.in.lenAcc -= st * 6
		if st == 0 {
			return
		}
		l := max(0, min(len(inLens)-1, a.inLen()+st))
		a.char["in_len"] = float64(l)
		if l == 0 {
			a.say("LENGTH: FREE  ·  UP TO 5 MINUTES  ·  MIDDLE: STOP")
		} else {
			a.say(fmt.Sprintf("LENGTH: %s  ·  %.2f S AT %d BPM  ·  STOPS BY ITSELF", inLens[l].name, a.inLenSecs(), int(math.Round(a.proj.G["tempo"]))))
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

// drawRecIn: SAMPLE IN.
func (a *app) drawRecIn(c *gfx.Canvas) {
	i := a.padSel()
	src := a.inSrc()
	mid := "RECORD"
	if a.pads.recOn {
		mid = "STOP"
		if a.pads.recStop {
			mid = "SAVING"
		}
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
	// 0.9.48: the level: two hairline meters on a dB scale (VU marks), a
	// 1.5 s peak hold, and the GAIN marker riding the same scale (GAIN spans
	// 60 dB like the meter: turn it up 6 dB and the marker and the bars move
	// right by the same amount)
	x0, w := 30.0, 270.0
	mx := func(dbv float64) float64 { return x0 + w*math.Max(0, math.Min(1, (dbv+60)/60)) }
	for _, t := range []float64{-48, -36, -24, -18, -12, -6, -3, 0} {
		x := mx(t)
		al := 0.16
		if t == 0 || t == -6 || t == -18 {
			al = 0.28
		}
		c.Line(x, 62, x, 75, 0.6, 0xFFFFFF, al)
	}
	for ch := 0; ch < 2; ch++ {
		y := 64.0 + float64(ch)*7
		c.Text(x0-9, y+1, []string{"L", "R"}[ch], gfx.Small, uDim, gfx.Center|gfx.Mid)
		c.Line(x0, y+1, x0+w, y+1, 3, uPanel2, 1)
		lv := pos(pk[ch])
		if lv > 0.002 { // green to -18, amber to -6, red above
			segs := []struct {
				to  float64
				col uint32
			}{{(60 - 18) / 60.0, uLime}, {(60 - 6) / 60.0, 0xF2B33D}, {1, uRed}}
			from := 0.0
			for _, sg := range segs {
				if lv <= from {
					break
				}
				to := math.Min(lv, sg.to)
				c.Line(x0+w*from, y+1, x0+w*to, y+1, 3, sg.col, 0.95)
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
		if hx := x0 + w*pos(a.in.hold[ch]); hx > x0+1 {
			c.Line(hx, y-1.5, hx, y+3.5, 1.4, hcol, 1)
		}
	}
	for _, t := range []struct {
		v float64
		s string
	}{{-48, "-48"}, {-24, "-24"}, {-12, "-12"}, {-6, "-6"}, {0, "0"}} {
		c.Text(mx(t.v), 80, t.s, gfx.Small, uFaint, gfx.Center|gfx.Mid)
	}
	{ // GAIN marker
		g := a.char["in_gain"]
		gx := x0 + w*(g+24)/60
		gc := knobCols[0]
		c.Line(x0, 88, x0+w, 88, 0.6, gc, 0.25)
		c.Line(x0+w*24/60, 86, x0+w*24/60, 90, 0.8, gc, 0.4) // 0 dB gain
		c.Poly([]float64{gx - 4, gx + 4, gx}, []float64{91, 91, 85}, gc, 1)
		lab := fmt.Sprintf("GAIN %+.1f", g)
		if gx > x0+w-50 {
			c.Text(gx-7, 88, lab, gfx.Small, gc, gfx.Right|gfx.Mid)
		} else {
			c.Text(gx+7, 88, lab, gfx.Small, gc, gfx.Left|gfx.Mid)
		}
	}
	// ... and what it sounds like: a smooth curve over 32 bands, 40 Hz ..
	// 12 kHz, coloured low to high, with its falling peak line
	var ina inaData
	if a.dsp != nil {
		a.dsp.inMu.Lock()
		ina = a.dsp.ina
		a.dsp.inMu.Unlock()
	}
	live := fresh && time.Since(ina.at) < 600*time.Millisecond
	const sx0, sx1, sy0, sy1 = 16.0, 304.0, 96.0, 134.0
	for _, f := range []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000} { // + marks, as on the EQ pages
		x := sx0 + math.Log(f/40)/math.Log(300)*(sx1-sx0)
		for _, fy := range []float64{0.25, 0.5, 0.75} {
			y := sy0 + (sy1-sy0)*fy
			c.Line(x-1.5, y, x+1.5, y, 0.6, 0xFFFFFF, 0.10)
			c.Line(x, y-1.5, x, y+1.5, 0.6, 0xFFFFFF, 0.10)
		}
	}
	c.Line(sx0, sy1, sx1, sy1, 0.6, 0xFFFFFF, 0.14)
	bx := func(b float64) float64 { return sx0 + (b+0.5)/32*(sx1-sx0) }
	for b := 0; b < 32; b++ {
		v := 0.0
		if live {
			v = math.Max(0, math.Min(1, (ina.bands[b]+66)/60))
		}
		a.in.bandS[b] += (v - a.in.bandS[b]) * 0.5
		a.in.bandPk[b] = math.Max(a.in.bandS[b], a.in.bandPk[b]-0.012)
	}
	curve := func(vals *[32]float64) ([]float64, []float64) { // Catmull-Rom, 4 steps a band
		var xs, ys []float64
		at := func(k int) float64 { return vals[max(0, min(31, k))] }
		for b := 0; b < 31; b++ {
			for st := 0; st < 4; st++ {
				t := float64(st) / 4
				p0, p1, p2, p3 := at(b-1), at(b), at(b+1), at(b+2)
				v := 0.5 * (2*p1 + (p2-p0)*t + (2*p0-5*p1+4*p2-p3)*t*t + (3*p1-p0-3*p2+p3)*t*t*t)
				xs = append(xs, bx(float64(b)+t))
				ys = append(ys, sy1-(sy1-sy0)*math.Max(0, math.Min(1, v)))
			}
		}
		xs = append(xs, bx(31))
		ys = append(ys, sy1-(sy1-sy0)*math.Max(0, math.Min(1, vals[31])))
		return xs, ys
	}
	xs, ys := curve(&a.in.bandS)
	for k := 0; k+1 < len(xs); k++ { // the fill, a column at a time, coloured by pitch
		col := gfx.Mix(knobCols[0], knobCols[2], (xs[k]-sx0)/(sx1-sx0))
		for px := int(xs[k]); px < int(xs[k+1]); px++ {
			t := (float64(px) + 0.5 - xs[k]) / (xs[k+1] - xs[k])
			y := ys[k] + (ys[k+1]-ys[k])*t
			if sy1-y > 0.5 {
				c.Rect(float64(px), y, 1, sy1-y, col, 0.28)
			}
		}
	}
	c.Polyline(xs, ys, 1.3, uText, 0.9)
	pxs, pys := curve(&a.in.bandPk)
	c.Polyline(pxs, pys, 0.8, uText, 0.3)
	for _, l := range []struct {
		f float64
		t string
	}{{100, "100"}, {1000, "1K"}, {10000, "10K"}} {
		c.Text(sx0+math.Log(l.f/40)/math.Log(300)*(sx1-sx0), sy1+5, l.t, gfx.Small, uFaint, gfx.Center|gfx.Mid)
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

	// time, while recording (0.9.48: up to K3 LENGTH, or 5 minutes FREE)
	a.dsp.pads.mu.Lock()
	n := a.dsp.pads.recLen
	a.dsp.pads.mu.Unlock()
	secs := float64(n) / 48000
	limit := a.inLenSecs()
	switch {
	case a.pads.recOn && a.pads.recStop:
		secs = math.Max(secs, float64(a.pads.recFrames)/48000)
		c.Text(36, 151, "SAVING", gfx.Label, uDim, gfx.Left|gfx.Mid)
		if time.Since(a.pads.stopAt) > 30*time.Second { // the engine never answered
			a.pads.recOn = false
		}
	case a.pads.recOn:
		if a.pads.recFrames > 0 {
			if n >= a.pads.recFrames || time.Since(a.pads.recStart).Seconds() > limit+1 {
				a.recInToggle()
			}
		} else {
			secs = math.Max(secs, time.Since(a.pads.recStart).Seconds())
			if secs >= limit+0.2 {
				a.recInToggle()
			}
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
	if inLens[a.inLen()].beats > 0 { // the beats along the bar
		nb := int(inLens[a.inLen()].beats)
		step := max(1, nb/16)
		for k := step; k < nb; k += step {
			x := 84 + 50*float64(k)/float64(nb)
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

	// knobs: GAIN, MONITOR, LENGTH (0.9.48)
	monTxt := "OFF"
	if a.in.monOn {
		monTxt = fmt.Sprintf("%d%%", int(math.Round(a.char["in_mon"]*100)))
	}
	lenTxt := inLens[a.inLen()].name
	if inLens[a.inLen()].beats > 0 {
		lenTxt += "  " + fmtSecs(a.inLenSecs())
	} else {
		lenTxt += "  5 MIN"
	}
	mockKnobs(c, [3]string{"GAIN", "MONITOR", "LENGTH"},
		[3]string{fmt.Sprintf("%+.1f DB", a.char["in_gain"]), monTxt, lenTxt},
		[3]float64{(a.char["in_gain"] + 24) / 60, a.char["in_mon"] * b2f(a.in.monOn), float64(a.inLen()+1) / float64(len(inLens))}, -1)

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
		a.uiBottom(c, "MIDDLE: RECORD · STOP  ·  PUSH: MONITOR  ·  DATA / RIGHT: INPUT")
	}
}
