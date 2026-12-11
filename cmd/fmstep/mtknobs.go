package main

// The MIXTAPE knobs (0.9.24).
//
// Recording (and before a take): K1 REC LEVEL (-24..+12 dB), K2 PAD
// (0 / -10 / -20 / -30 / -40 dB), K3 COMP (OFF, GLUE, PUNCH, LIMIT). They act on
// the take only, never on the mix you hear, and are kept between sessions.
//
// A finished take (0.9.25): the left / right screen buttons pick IN / OUT and
// DATA moves it (big moves; DATA push = FINE, tiny steps); the middle button
// plays / pauses. K1 HEIGHT, K2 LOOP (1/4 beat .. 4 bars from the playhead, OUT
// follows), K3 ZOOM. SHIFT + PLAY saves (trimmed to IN-OUT), ERASE twice deletes.
// Recording or idle: the left button is MONITOR (hear level, pad and comp).

import (
	"encoding/binary"
	"fmstep/internal/controls"
	"fmstep/internal/gfx"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"time"
)

var (
	mtPads      = []float64{0, -10, -20, -30, -40}
	mtComps     = []string{"OFF", "GLUE", "PUNCH", "LIMIT"}
	mtLoopBeats = []float64{0, 0.25, 0.5, 1, 2, 4, 8, 16}
	mtLoopNames = []string{"OFF", "1/4", "1/2", "1 BEAT", "2 BEATS", "1 BAR", "2 BARS", "4 BARS"}
)

func init() {
	charDefaults["mt_lvl"] = 24.0 / 36 // 0 dB on a -24..+12 scale
	charDefaults["mt_pad"] = 0
	charDefaults["mt_comp"] = 0
	charDefaults["mt_camt"] = 0.5 // 0.9.26 COMP + FX: AMOUNT
	charDefaults["mt_senda"] = 0  // 0.9.26 COMP + FX: the mix into RACK send A
}

func (a *app) mtLevelDb() float64 { return a.char["mt_lvl"]*36 - 24 }
func (a *app) mtPadIdx() int      { return int(math.Round(a.char["mt_pad"] * 4)) }
func (a *app) mtCompIdx() int     { return int(math.Round(a.char["mt_comp"] * 3)) }

// mtSendRec: the take's level and compressor to the engine.
func (a *app) mtSendRec() {
	if a.dsp == nil || a.char == nil {
		return
	}
	a.dsp.send("MTGAIN %.2f", a.mtLevelDb()+mtPads[a.mtPadIdx()])
	a.mtFxSend()
	a.mtSendA()
}

// mtSendA: SEND A works while the COMP + FX page is up or a take records
func (a *app) mtSendA() {
	v := 0.0
	if a.mt.view && (a.mt.compPage || a.mt.rec) {
		v = a.char["mt_senda"] * math.Round(a.char["mt_senda_on"]) // 0.12.3: SEND A has its own switch
	}
	if v != a.mt.sentSendA && a.dsp != nil {
		a.mt.sentSendA = v
		a.dsp.send("MTSENDA %.3f", v)
	}
}

// mtTrimming: the knobs shape a finished take (not a new one).
func (a *app) mtTrimming() bool {
	return !a.mt.rec && !a.mt.stopping && a.mt.ask && a.mt.path != ""
}

func (a *app) mtTakePath() string {
	if a.mt.ask {
		return a.mt.path
	}
	if a.mt.playing {
		return a.mt.playPath
	}
	return ""
}

func (a *app) mtTotal() float64 {
	if a.mt.playTotal > 0 {
		return float64(a.mt.playTotal) / 48000
	}
	if p := a.mtTakePath(); p != "" {
		if s, _ := cio.Seconds(p); s > 0 { // 0.9.30: from the cache
			return s
		}
	}
	return float64(a.mt.frames) / 48000
}

// mtOut: OUT in seconds (0 means the end).
func (a *app) mtOut() float64 {
	t := a.mtTotal()
	if a.mt.trimOut <= 0 || a.mt.trimOut > t {
		return t
	}
	return a.mt.trimOut
}

// mtLoopRange: what plays: [IN, OUT], or the loop from IN.
// 0.9.26: the loop has its own place (loopA), anywhere in the take; IN / OUT stay put.
func (a *app) mtLoopRange() (float64, float64, bool) {
	in, out := a.mt.trimIn, a.mtOut()
	if b := mtLoopBeats[a.mt.loopIdx]; b > 0 {
		bpm := math.Max(40, a.proj.G["tempo"])
		total := a.mtTotal()
		l := math.Min(total, b*60/bpm)
		la := math.Max(0, math.Min(total-l, a.mt.loopA))
		return la, la + l, true
	}
	return in, out, false
}

func (a *app) mtResetTrim() {
	a.mt.trimIn, a.mt.trimOut, a.mt.loopIdx, a.mt.fine = 0, 0, 0, false
	a.mt.height, a.mt.zoom, a.mt.selOut = 1, 0, false
	a.mt.loopA, a.mt.inLock, a.mt.outLock, a.mt.viewSet, a.mt.selOutSet = 0, false, false, false, false
}

// mtStep: a stepped knob moves one place per 6 ticks.
func (a *app) mtStep(k, delta int) int {
	a.mt.acc[k] += delta
	s := a.mt.acc[k] / 6
	a.mt.acc[k] -= s * 6
	return s
}

func (a *app) mtKnob(k, delta int) {
	a.touched(fmt.Sprintf("mt%d", k))
	a.mt.knobK, a.mt.knobAt = k, time.Now()
	defer func() { a.dirty = true }()
	if !a.mtTrimming() && a.mt.compPage { // 0.9.27 TAPE FX: the picked stage's knobs
		if p := a.mtFxParam(k); p != "" { // 0.9.28: pick-up
			if n, ok := a.knobPick(k, delta, "mt:"+p, a.char[p]); ok {
				a.char[p] = n
			}
		}
		a.mtSendRec()
		a.saveCharacter()
		return
	}
	if !a.mtTrimming() {
		switch k {
		case 0: // 0.9.28: pick-up, then the knob's whole range
			if n, ok := a.knobPick(k, delta, "mt:lvl", a.char["mt_lvl"]); ok {
				db := math.Round((n*36-24)*4) / 4 // quarter dB steps
				a.char["mt_lvl"] = (db + 24) / 36
			}
		case 1:
			if s := a.mtStep(k, delta); s != 0 {
				a.char["mt_pad"] = float64(max(0, min(4, a.mtPadIdx()+s))) / 4
			}
		case 2:
			if s := a.mtStep(k, delta); s != 0 {
				a.char["mt_comp"] = float64(max(0, min(3, a.mtCompIdx()+s))) / 3
				a.mtCompPreset(a.mtCompIdx())
			}
		}
		a.mtSendRec()
		a.saveCharacter()
		return
	}
	// 0.9.25 trimming: K1 HEIGHT, K2 LOOP (from the playhead, OUT follows), K3 ZOOM
	total := a.mtTotal()
	if total <= 0 {
		return
	}
	switch k {
	case 0:
		a.mt.height = math.Max(1, math.Min(16, a.mtHeight()*math.Pow(1.04, float64(delta))))
	case 2:
		a.mt.zoom = math.Max(0.05, math.Min(total, a.mtZoom()*math.Pow(1.05, -float64(delta))))
	case 1:
		if s := a.mtStep(k, delta); s != 0 {
			was := a.mt.loopIdx
			a.mt.loopIdx = max(0, min(len(mtLoopBeats)-1, a.mt.loopIdx+s))
			if a.mt.loopIdx > 0 && was == 0 { // the loop starts where the playhead is (IN / OUT stay)
				a.mt.loopA = math.Min(math.Max(0, a.mtPos()), math.Max(0, total-0.05))
				if !a.mt.playing && a.mt.playPos <= 0 {
					a.mt.loopA = a.mt.trimIn
				}
			}
			a.mt.viewSet = false
			a.mtSendLoop()
			la, _, _ := a.mtLoopRange()
			if !a.mt.playing {
				a.mtStartListen(la)
			}
			if a.mt.loopIdx == 0 {
				a.say("LOOP OFF  ·  BACK TO IN - OUT")
			} else {
				a.say("LOOP " + mtLoopNames[a.mt.loopIdx] + "  ·  DATA SLIDES IT  ·  IN / OUT STAY")
			}
		}
	}
}

func (a *app) mtHeight() float64 {
	if a.mt.height < 1 {
		return 1
	}
	return a.mt.height
}

// mtZoom: the seconds the card shows (0 = the whole take).
func (a *app) mtZoom() float64 {
	t := a.mtTotal()
	if a.mt.zoom <= 0 || a.mt.zoom > t {
		return t
	}
	return a.mt.zoom
}

// mtStartListen plays the take from t (the engine keeps to IN / OUT / LOOP).
func (a *app) mtStartListen(t float64) {
	a.mt.lpaused = false
	a.mtListen(a.mtTakePath(), t)
}

// mtSelect: the left / right buttons pick which marker DATA moves.
func (a *app) mtSelect(out bool) {
	if a.mt.selOut == out && a.mt.selOutSet { // pressed again: lock / unlock that marker
		lk := &a.mt.inLock
		name := "IN"
		if out {
			lk, name = &a.mt.outLock, "OUT"
		}
		*lk = !*lk
		if *lk {
			a.say(name + " LOCKED  ·  PRESS AGAIN TO UNLOCK")
		} else {
			a.say(name + " UNLOCKED")
		}
		a.dirty = true
		return
	}
	a.mt.selOut, a.mt.selOutSet, a.mt.viewSet = out, true, false
	if out {
		a.say("OUT  ·  TURN DATA TO MOVE IT  ·  PUSH: FINE")
	} else {
		a.say("IN  ·  TURN DATA TO MOVE IT  ·  PUSH: FINE")
	}
	a.dirty = true
}

// mtMoveMarker: DATA turns move the picked marker: big moves, or tiny ones in FINE.
func (a *app) mtMoveMarker(clicks int) {
	total := a.mtTotal()
	if total <= 0 {
		return
	}
	step := a.mtZoom() / 60
	if a.mt.fine {
		step = a.mtZoom() / 1200
	}
	mv := float64(clicks) * step
	a.mt.viewSet = false
	if _, _, loop := a.mtLoopRange(); loop { // 0.9.26: with a loop on, DATA slides the loop
		a.mt.loopA = math.Max(0, math.Min(total-0.01, a.mt.loopA+mv))
		a.mtSendLoop()
		a.dirty = true
		return
	}
	if (a.mt.selOut && a.mt.outLock) || (!a.mt.selOut && a.mt.inLock) {
		a.say(map[bool]string{false: "IN", true: "OUT"}[a.mt.selOut] + " IS LOCKED  ·  PRESS ITS BUTTON AGAIN TO UNLOCK")
		return
	}
	if a.mt.selOut {
		a.mt.trimOut = math.Max(a.mt.trimIn+0.01, math.Min(total, a.mtOut()+mv))
	} else {
		out := a.mtOut()
		a.mt.trimIn = math.Max(0, math.Min(out-0.01, a.mt.trimIn+mv))
	}
	a.mtSendLoop() // the engine follows at once, no restart
	a.dirty = true
}

// mtSendLoop: the part to play (the engine follows it live).
func (a *app) mtSendLoop() {
	if a.dsp == nil {
		return
	}
	if !a.mtTrimming() {
		a.dsp.send("MTLOOP 0 0 0")
		return
	}
	in, out, loop := a.mtLoopRange()
	a.dsp.send("MTLOOP %.3f %.3f %d", in, out, b2i(loop))
}

// mtShownPos: since 0.9.25 the engine reports the true place in the file.
func (a *app) mtShownPos(raw float64) float64 { return raw }

// mtDataPush: while trimming, PUSH picks IN / OUT and SHIFT + PUSH is FINE.
func (a *app) mtDataPush() {
	if a.mt.compPage && !a.mtTrimming() { // TAPE FX: the stage on / off
		a.mtFxToggle()
		return
	}
	if !a.mtTrimming() {
		return
	}
	if !a.shift { // 0.9.29: PUSH switches between IN and OUT (the screen buttons are DELETE · LISTEN · KEEP)
		a.mt.selOut, a.mt.selOutSet, a.mt.viewSet = !a.mt.selOut, true, false
		a.say(map[bool]string{false: "IN", true: "OUT"}[a.mt.selOut] + "  ·  TURN DATA TO MOVE IT  ·  PUSH: " + map[bool]string{false: "OUT", true: "IN"}[a.mt.selOut])
		a.dirty = true
		return
	}
	a.mt.fine = !a.mt.fine // SHIFT + PUSH: FINE
	if a.mt.fine {
		a.say("FINE  ·  DATA MOVES IN TINY STEPS  ·  SHIFT + PUSH: BIG MOVES")
	} else {
		a.say("BIG MOVES  ·  SHIFT + PUSH: FINE")
	}
	a.dirty = true
}

// mtMonitor: hear the take's sound (level, pad, FX, limiter) instead of the
// plain mix. 0.12.6: on by default and kept, like SAMPLE IN's MONITOR: what
// you hear while the cassette is up or a take records is what goes on the card.
func (a *app) mtMonitor(on bool) {
	a.char["mt_mon"] = float64(b2i(on))
	a.saveCharacter()
	a.mtMonSync()
	if on {
		a.say("MONITOR ON  ·  YOU HEAR WHAT THE TAKE GETS")
	} else {
		a.say("MONITOR OFF  ·  YOU HEAR THE PLAIN MIX (THE TAKE MAY DIFFER)")
	}
	a.dirty = true
}

// mtMonSync: MONITOR runs while the cassette is up or a take records
func (a *app) mtMonSync() {
	if a.char == nil {
		return
	}
	want := a.char["mt_mon"] > 0.5 && (a.mt.view || a.mt.rec || a.mt.stopping)
	a.mt.monitor = a.char["mt_mon"] > 0.5
	if a.dsp == nil || (a.mt.monSentOK && a.mt.monSent == want) {
		return
	}
	if want {
		a.mtSendRec()
	}
	a.dsp.send("MTMON %d", b2i(want))
	a.mt.monSent, a.mt.monSentOK = want, true
}

// ---------------------------------------------------------------- the real wave

// mtLine: min / max per column of the take between t0 and t0+win (seconds),
// read from the WAV (16-bit), cached; nil for wide views (the overview is used).
func (a *app) mtLine(path string, t0, win float64, cols int) ([]float64, []float64) {
	if path == "" || win <= 0 || win > 30 {
		return nil, nil
	}
	key := fmt.Sprintf("%s|%.4f|%.4f|%d", path, t0, win, cols)
	if key == a.mt.lineKey {
		return a.mt.lineMin, a.mt.lineMax
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()
	dataAt, ch := int64(44), 2
	var hdr [44]byte
	if _, err := io.ReadFull(f, hdr[:]); err == nil && string(hdr[36:40]) == "data" {
		ch = int(binary.LittleEndian.Uint16(hdr[22:]))
	}
	fb := int64(2 * ch)
	a0, n := int64(t0*48000), int64(win*48000)
	buf := make([]byte, n*fb)
	got, _ := f.ReadAt(buf, dataAt+a0*fb)
	frames := int64(got) / fb
	mn, mx := make([]float64, cols), make([]float64, cols)
	for c := 0; c < cols; c++ {
		i0, i1 := int64(c)*n/int64(cols), max(int64(c)*n/int64(cols)+1, int64(c+1)*n/int64(cols))
		lo, hi := 0.0, 0.0
		for i := i0; i < i1 && i < frames; i++ {
			v := float64(int16(binary.LittleEndian.Uint16(buf[i*fb:]))) / 32768
			if ch > 1 {
				v = (v + float64(int16(binary.LittleEndian.Uint16(buf[i*fb+2:])))/32768) / 2
			}
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
		mn[c], mx[c] = lo, hi
	}
	a.mt.lineKey, a.mt.lineMin, a.mt.lineMax = key, mn, mx
	return mn, mx
}

// ---------------------------------------------------------------- saving trimmed

// mtSaveTrimmed rewrites a take keeping only [in, out] seconds, and its overview.
func mtSaveTrimmed(path string, in, out float64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var hdr [12]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil || string(hdr[:4]) != "RIFF" || string(hdr[8:]) != "WAVE" {
		return fmt.Errorf("not a WAV")
	}
	var dataAt, dataSz int64
	ch := 2
	for {
		var c [8]byte
		if _, err := io.ReadFull(f, c[:]); err != nil {
			return fmt.Errorf("no data")
		}
		sz := int64(binary.LittleEndian.Uint32(c[4:]))
		here, _ := f.Seek(0, io.SeekCurrent)
		if string(c[:4]) == "fmt " {
			var b [16]byte
			io.ReadFull(f, b[:])
			ch = int(binary.LittleEndian.Uint16(b[2:]))
		}
		if string(c[:4]) == "data" {
			dataAt = here
			end, _ := f.Seek(0, io.SeekEnd)
			dataSz = min(sz, end-dataAt)
			if sz == 0 {
				dataSz = end - dataAt
			}
			break
		}
		f.Seek(here+sz+sz&1, io.SeekStart)
	}
	fb := int64(2 * ch)
	total := dataSz / fb
	a := max(0, min(total, int64(math.Round(in*48000))))
	b := max(a+1, min(total, int64(math.Round(out*48000))))
	tmp := filepath.Join(filepath.Dir(path), ".trim-"+filepath.Base(path))
	o, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n := b - a
	h := make([]byte, 44)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+n*fb))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], uint16(ch))
	binary.LittleEndian.PutUint32(h[24:], 48000)
	binary.LittleEndian.PutUint32(h[28:], uint32(48000*fb))
	binary.LittleEndian.PutUint16(h[32:], uint16(fb))
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(n*fb))
	o.Write(h)
	f.Seek(dataAt+a*fb, io.SeekStart)
	var pk []byte
	acc, peak := 0, 0.0
	buf := make([]byte, 65536*fb)
	left := n * fb
	for left > 0 {
		m := min(int64(len(buf)), left)
		got, err := io.ReadFull(f, buf[:m])
		if got <= 0 {
			if err != nil {
				break
			}
		}
		if _, err := o.Write(buf[:got]); err != nil {
			o.Close()
			os.Remove(tmp)
			return err
		}
		for i := 0; i+int(fb) <= got; i += int(fb) {
			s := 0.0
			for c := 0; c < ch; c++ {
				s += math.Abs(float64(int16(binary.LittleEndian.Uint16(buf[i+2*c:]))))
			}
			s = s / float64(ch) / 32768
			peak = math.Max(peak, s)
			if acc++; acc == 4800 {
				pk = append(pk, levelByte(peak))
				acc, peak = 0, 0
			}
		}
		left -= int64(got)
	}
	if acc > 0 {
		pk = append(pk, levelByte(peak))
	}
	o.Sync()
	if err := o.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(peaksPath(path)), 0755)
	os.WriteFile(peaksPath(path), pk, 0644)
	return nil
}

func levelByte(x float64) byte {
	db := 20 * math.Log10(x+1e-6)
	return byte(math.Max(0, math.Min(255, (db+48)/48*255)))
}

// mtKnobRow: what K1-K3 do here, in the knob colours (one line above the meters).
func (a *app) mtKnobRow() [3][2]string {
	if a.mtTrimming() {
		z := a.mtZoom()
		zs := fmt.Sprintf("%.1f S", z)
		if z < 1 {
			zs = fmt.Sprintf("%.0f MS", z*1000)
		}
		return [3][2]string{
			{"HEIGHT", fmt.Sprintf("x%.1f", a.mtHeight())},
			{"LOOP", mtLoopNames[a.mt.loopIdx]},
			{"ZOOM", zs},
		}
	}
	return [3][2]string{
		{"REC LEVEL", fmt.Sprintf("%+.1f DB", a.mtLevelDb())},
		{"PAD", fmt.Sprintf("%.0f DB", mtPads[a.mtPadIdx()])},
		{"COMP", mtComps[a.mtCompIdx()]},
	}
}

func clockFine(s float64) string {
	m := int(s) / 60
	return fmt.Sprintf("%d:%04.1f", m, s-float64(m*60))
}

// clockMs (0.15.4): to the millisecond, for IN / OUT (a fine move showed no change)
func clockMs(s float64) string {
	m := int(s) / 60
	return fmt.Sprintf("%d:%06.3f", m, s-float64(m*60))
}

// knobMove: a knob position 0..1 moved the way the pages move theirs: the
// rest of the range is spread over the rest of the knob's travel, so the
// whole range is always one turn away (0.9.26: REC LEVEL could get stuck).
func (a *app) knobMove(k, delta int, n float64) float64 {
	val := a.lastCC[controls.CCK1+k]
	prev := val - delta
	switch {
	case delta > 0 && prev < 127:
		n += (1 - n) * float64(delta) / float64(127-prev)
	case delta < 0 && prev > 0:
		n -= n * float64(-delta) / float64(prev)
	}
	return math.Max(0, math.Min(1, n))
}

// dataAccel: DATA clicks close together go further (one slow click is one).
func (a *app) dataAccel() int {
	dt := time.Since(a.mt.dataAt)
	a.mt.dataAt = time.Now()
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

// mtScroll: SHIFT + DATA slides the view along the take.
func (a *app) mtScroll(clicks int) {
	total, w := a.mtTotal(), a.mtZoom()
	if !a.mt.viewSet {
		s := a.mtSupa()
		a.mt.viewT = s.focusT
	}
	a.mt.viewT = math.Max(w/2, math.Min(total-w/2, a.mt.viewT+float64(clicks)*w/20))
	a.mt.viewSet = true
	a.dirty = true
}

// mtCompToggle: the right button (recording / before a take): COMP + FX
func (a *app) mtCompToggle() {
	a.mt.compPage = !a.mt.compPage
	a.mtSendA()
	if a.mt.compPage {
		a.say("COMP + FX  ·  RIGHT: BACK TO THE TAPE")
	}
	a.dirty = true
}

// knobPick (0.9.28): pick-up for the K knobs (they stop at both ends, so a
// value can only be reached from where it is). Until the knob passes the
// stored value n it changes nothing; after that the value is the knob.
// key names what the knob is on now (a new key starts a new pick-up).
func (a *app) knobPick(k, delta int, key string, n float64) (float64, bool) {
	val := a.lastCC[controls.CCK1+k]
	pos, prev := float64(val)/127, float64(val-delta)/127
	p := &a.kp[k]
	if p.key != key {
		p.key, p.picked = key, false
	}
	p.pos, p.n, p.at = pos, n, time.Now()
	if !p.picked {
		if math.Abs(pos-n) < 0.03 || math.Abs(prev-n) < 0.03 || (prev-n)*(pos-n) <= 0 || (n <= 0.001 && pos <= 0.01) || (n >= 0.999 && pos >= 0.99) {
			p.picked = true
		} else {
			return n, false
		}
	}
	return pos, true
}

// dialPos (0.9.52): where this frame drew knob k's dial, for the pick-up path
type dialPos struct {
	x, y, r float64
	ok      bool
}

var dialAt [3]dialPos

type knobPickState struct {
	key    string
	picked bool
	pos, n float64
	at     time.Time
}

// knobTarget (0.9.53): what knob k is on in this frame, for a screen that
// isn't one of the knob pages (they work it out from knobParam)
type knobTarget struct {
	key string
	n   float64
	ok  bool
}

var knobShow [3]knobTarget

// markLine (0.9.53): a fader or bar a screen drew for knob k: value 0 at
// (x0,y0), 1 at (x1,y1). The pick-up shows the knob on it.
type markLine struct {
	x0, y0, x1, y1 float64
	ok             bool
}

var markAt [3]markLine

// pickTarget: the key and value knob k would set right now
func (a *app) pickTarget(k int) (string, float64, bool) {
	if t := knobShow[k]; t.ok {
		return t.key, t.n, true
	}
	if a.tapHeld || (a.mt.view && a.smp.view == smpOff) || a.smp.view != smpOff {
		return "", 0, false
	}
	if a.mode == modeStep && (a.sq.face != faceSteps || a.sq.held > 0) {
		return "", 0, false
	}
	if a.mode != modePlay && a.mode != modeStep && a.mode != modeTracks && a.mode != modeRack {
		return "", 0, false
	}
	pr := a.knobParam(k)
	if pr.key == "" {
		return "", 0, false
	}
	return fmt.Sprintf("%d:%s", a.proj.Track, pr.key), pr.norm(a.val(pr.key)), true
}

// drawPickup: where a knob is that hasn't picked its value up yet. Right
// after a turn it shows wherever the knob is; since 0.9.53 it also stays on
// every dial, fader and bar whose knob sits away from the value (until the
// knob comes to it), so a knob never jumps a value the wrong way.
func (a *app) drawPickup(c *gfx.Canvas) {
	for k := 0; k < 3; k++ {
		p := a.kp[k]
		if !p.picked && p.key != "" && time.Since(p.at) <= 2500*time.Millisecond {
			if t, _, ok := a.pickTarget(k); !ok || t == p.key {
				a.drawPickOne(c, k, p.pos, p.n, 1, true)
				a.animate(time.Now().Add(200 * time.Millisecond))
				continue
			}
		}
		key, n, ok := a.pickTarget(k)
		if !ok || !a.ccKnown[controls.CCK1+k] {
			continue
		}
		if p.key == key && p.picked {
			continue // the knob is the value
		}
		pos := float64(a.lastCC[controls.CCK1+k]) / 127
		if math.Abs(pos-n) < 0.03 || (n <= 0.001 && pos <= 0.01) || (n >= 0.999 && pos >= 0.99) {
			continue
		}
		a.drawPickOne(c, k, pos, n, 0.7, false)
	}
}

// drawPickOne: knob k at pos, its value at n (alpha al); words only right
// after a turn (a standing line of them would be noise)
func (a *app) drawPickOne(c *gfx.Canvas, k int, pos, n, al float64, words bool) {
	arrow := func(tx, ty, nx, ny, ox, oy float64) {
		c.Poly([]float64{tx + nx*4, tx - nx*1.5 + ox*3, tx - nx*1.5 - ox*3}, []float64{ty + ny*4, ty - ny*1.5 + oy*3, ty - ny*1.5 - oy*3}, uText, 0.95*al)
	}
	if d := dialAt[k]; d.ok { // 0.9.52: on the dial: where the knob really is, and the way to the value
		pa := (135 + 270*math.Max(0, math.Min(1, pos))) * math.Pi / 180
		va := (135 + 270*math.Max(0, math.Min(1, n))) * math.Pi / 180
		rr := d.r + 7
		lo, hi := math.Min(pa, va), math.Max(pa, va)
		for t := lo; t <= hi; t += 0.11 { // the path: dots from the knob to the value
			c.Circle(d.x+rr*math.Cos(t), d.y+rr*math.Sin(t), 1.0, uText, 0.75*al)
		}
		px, py := d.x+rr*math.Cos(pa), d.y+rr*math.Sin(pa)
		c.Circle(px, py, 3.6, uBG, 1)
		c.Ring(px, py, 3.6, 1.3, uText, al)
		dir := 1.0 // an arrow at the knob, pointing the way to turn
		if va < pa {
			dir = -1
		}
		ta := pa + dir*0.22
		tx, ty := d.x+rr*math.Cos(ta), d.y+rr*math.Sin(ta)
		arrow(tx, ty, -math.Sin(ta)*dir, math.Cos(ta)*dir, math.Cos(ta), math.Sin(ta))
		return
	}
	if m := markAt[k]; m.ok { // 0.9.53: on the fader / bar
		cl := func(v float64) float64 { return math.Max(0, math.Min(1, v)) }
		kx, ky := m.x0+(m.x1-m.x0)*cl(pos), m.y0+(m.y1-m.y0)*cl(pos)
		vx, vy := m.x0+(m.x1-m.x0)*cl(n), m.y0+(m.y1-m.y0)*cl(n)
		L := math.Hypot(vx-kx, vy-ky)
		ux, uy := (vx-kx)/math.Max(L, 0.01), (vy-ky)/math.Max(L, 0.01)
		for t := 6.0; t < L-4; t += 3.2 {
			c.Circle(kx+ux*t, ky+uy*t, 0.9, uText, 0.75*al)
		}
		vert := math.Abs(m.y1-m.y0) > math.Abs(m.x1-m.x0)
		if vert {
			c.RoundRect(kx-5, ky-2.5, 10, 5, 2.5, uBG, 1)
			c.RoundRectLine(kx-5, ky-2.5, 10, 5, 2.5, 1.2, uText, al)
		} else {
			c.Circle(kx, ky, 3.2, uBG, 1)
			c.Ring(kx, ky, 3.2, 1.2, uText, al)
		}
		if L > 9 {
			arrow(kx+ux*7, ky+uy*7, ux, uy, -uy, ux)
		}
		return
	}
	if mockKnobsDrawn {
		bx, bw, y := 10+float64(k)*101, 96.0, 196.0
		kx := bx + bw*pos
		c.Line(bx+bw*n, y+8, kx, y+8, 1, uText, 0.3*al)
		c.RoundRectLine(kx-2.5, y+3, 5, 10, 2, 1, uText, 0.95*al)
		return
	}
	if words {
		dir := "UP"
		if pos > n {
			dir = "DOWN"
		}
		c.RoundRect(60, 222, 200, 14, 7, uBG, 1)
		c.Text(160, 229, fmt.Sprintf("K%d: TURN %s TO PICK IT UP", k+1, dir), gfx.Small, uText, gfx.Center|gfx.Mid)
	}
}

// ---------------------------------------------------------------- 0.12.2 the wave, cached by column

// waveCache keeps min / max / RMS per column of one take at one column length,
// keyed by the column's number from the start, so a scrolling view only reads
// the new columns from the card (a few KB a frame instead of the whole window).
type waveCache struct {
	path string
	dur  float64
	mod  time.Time
	size int64
	cols map[int][3]float32
	norm float64
	nmod time.Time
	npth string
}

func (a *app) mtCols(path string, dur float64, i0, n int) (mn, mx, rms []float64) {
	if path == "" || dur <= 0 || n <= 0 {
		return nil, nil, nil
	}
	st, err := os.Stat(path)
	if err != nil {
		return nil, nil, nil
	}
	w := &a.mt.wc
	if w.path != path || w.dur != dur || !w.mod.Equal(st.ModTime()) || w.size != st.Size() || len(w.cols) > 20000 {
		w.path, w.dur, w.mod, w.size, w.cols = path, dur, st.ModTime(), st.Size(), map[int][3]float32{}
	}
	lo, hi := -1, -1 // the missing span
	for i := i0; i < i0+n; i++ {
		if _, ok := w.cols[i]; !ok && i >= 0 {
			if lo < 0 {
				lo = i
			}
			hi = i
		}
	}
	if lo >= 0 {
		readWaveCols(path, dur, lo, hi-lo+1, w.cols)
	}
	mn, mx, rms = make([]float64, n), make([]float64, n), make([]float64, n)
	for k := 0; k < n; k++ {
		if v, ok := w.cols[i0+k]; ok {
			mn[k], mx[k], rms[k] = float64(v[0]), float64(v[1]), float64(v[2])
		}
	}
	return mn, mx, rms
}

// readWaveCols reads columns [c0, c0+n) of dur seconds each from a 16-bit WAV.
func readWaveCols(path string, dur float64, c0, n int, out map[int][3]float32) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	dataAt, ch := int64(44), 2
	var hdr [44]byte
	if _, err := io.ReadFull(f, hdr[:]); err == nil && string(hdr[36:40]) == "data" {
		ch = max(1, int(binary.LittleEndian.Uint16(hdr[22:])))
	}
	fb := int64(2 * ch)
	at := func(c int) int64 { return int64(math.Round(float64(c) * dur * 48000)) }
	a0, a1 := at(c0), at(c0+n)
	if a1 <= a0 {
		return
	}
	buf := make([]byte, (a1-a0)*fb)
	got, _ := f.ReadAt(buf, dataAt+a0*fb)
	frames := int64(got) / fb
	for c := c0; c < c0+n; c++ {
		i0, i1 := at(c)-a0, max(at(c)-a0+1, at(c+1)-a0)
		if i0 >= frames {
			break // past the end of the take (or what is written so far)
		}
		lo, hi, sq, k := 0.0, 0.0, 0.0, 0
		for i := i0; i < i1 && i < frames; i++ {
			v := float64(int16(binary.LittleEndian.Uint16(buf[i*fb:]))) / 32768
			if ch > 1 {
				v = (v + float64(int16(binary.LittleEndian.Uint16(buf[i*fb+2:])))/32768) / 2
			}
			lo, hi, sq, k = math.Min(lo, v), math.Max(hi, v), sq+v*v, k+1
		}
		r := 0.0
		if k > 0 {
			r = math.Sqrt(sq / float64(k))
		}
		out[c] = [3]float32{float32(lo), float32(hi), float32(r)}
	}
}

// mtNorm: the take's loudest peak (linear), from its overview.
func (a *app) mtNorm(path string) float64 {
	w := &a.mt.wc
	st, err := os.Stat(peaksPath(path))
	if err != nil {
		return 0
	}
	if w.npth == path && w.nmod.Equal(st.ModTime()) {
		return w.norm
	}
	top := 0
	for _, b := range a.mtPeaks(path) {
		top = max(top, int(b))
	}
	w.npth, w.nmod = path, st.ModTime()
	w.norm = math.Pow(10, (float64(top)/255*48-48)/20)
	return w.norm
}
