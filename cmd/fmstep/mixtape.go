package main

// MIXTAPE (0.9.22): a cassette recorder for the whole jam. The engine side
// (a copy of the mix into a ring, a writer thread to the card, LISTEN) is
// dsp/mixtape.h; this file starts and stops takes, asks what to do with them
// and draws the cassette.
//
//   SAMPLE RECORD (tap)     start a take · tap again: stop
//   SHIFT + SAMPLE RECORD   show the cassette (while recording, from any view)
//   on stop                 the screen buttons: DELETE (press twice) · LISTEN · SAVE
//   DATA (listening)        jump 5 s back / forward
//   PAD FX                  the LIBRARY: a saved take is at the top, ready to chop
//
// Takes go to FMSTEP/MIXTAPE/take NNN.wav on the card (16-bit stereo 48 kHz,
// up to 20 minutes, or less when the card is nearly full). Holding SAMPLE
// RECORD with a pad (saving a sound or a project) never starts a take.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/gfx"
)

const (
	mtMaxSecs   = 20 * 60
	mtBytesSec  = 48000 * 4
	mtCardSpare = 64 << 20 // always leave this much free on the card
)

// mtData: what the engine reports (written by the DSP reader goroutine).
type mtData struct {
	mu         sync.Mutex
	gr         float64 // MTG: comp gain 0..1 (1 = no reduction)
	grAt       time.Time
	ggr        float64 // 0.12.3 SUPAGLU
	ggrAt      time.Time
	mpk        [2]float64 // 0.12.6: MONITOR's meter (MTM), what a take would get
	mpkAt      time.Time
	lim        float64 // the limiter's lowest gain since the last report (MTM / MTLG)
	limAt      time.Time
	frames     int
	pk         [2]float64
	drops      int
	recAt      time.Time
	doneSeq    int
	doneFrames int
	donePath   string
	full       bool
	errSeq     int
	err        string
	playPos    int
	playTotal  int
	playAt     time.Time
	endSeq     int
	lv         [lvN]uint8 // 0.9.28: 16 tracks, then the mix (lvMix)
	lvAt       time.Time
	recent     []float64 // the mix level, ~30 a second (-48..0 dB as 0..1), newest last
	recEnv     []float64 // the take being recorded, one level per report (~0.1 s)
	mtlAt      time.Time // 0.9.31: last MTL (recording): LV stops drawing the wave
}

func db48(lin float64) float64 { return math.Max(0, math.Min(1, (20*math.Log10(lin+1e-6)+48)/48)) }

func (d *mtData) parse(line string, logf func(string, ...any)) bool {
	f := strings.Fields(line)
	if len(f) == 0 {
		return false
	}
	switch f[0] {
	case "LV":
		if len(f) == 2 && (len(f[1]) == 2*lvN || len(f[1]) == 18) {
			d.mu.Lock()
			n := len(f[1]) / 2
			for i := 0; i < n; i++ {
				v, _ := strconv.ParseUint(f[1][2*i:2*i+2], 16, 8)
				j := i
				if i == n-1 {
					j = lvMix // the mix is always last
				}
				d.lv[j] = uint8(v)
			}
			d.lvAt = time.Now()
			if time.Since(d.mtlAt) > 300*time.Millisecond { // 0.9.31: while recording, MTL draws the wave
				d.recent = append(d.recent, math.Max(0, (float64(d.lv[lvMix])/255*60-12)/48))
			}
			if len(d.recent) > 300 {
				d.recent = append(d.recent[:0], d.recent[len(d.recent)-150:]...)
			}
			d.mu.Unlock()
		}
		return true
	case "MTM": // 0.12.6: MONITOR's meter: left, right, limiter gain
		if len(f) == 4 {
			d.mu.Lock()
			d.mpk[0], _ = strconv.ParseFloat(f[1], 64)
			d.mpk[1], _ = strconv.ParseFloat(f[2], 64)
			d.lim, _ = strconv.ParseFloat(f[3], 64)
			d.mpkAt, d.limAt = time.Now(), time.Now()
			d.mu.Unlock()
		}
		return true
	case "MTLG":
		if len(f) == 2 {
			d.mu.Lock()
			d.lim, _ = strconv.ParseFloat(f[1], 64)
			d.limAt = time.Now()
			d.mu.Unlock()
		}
		return true
	case "MTR":
		if len(f) == 5 {
			d.mu.Lock()
			d.pk[0], _ = strconv.ParseFloat(f[2], 64)
			d.pk[1], _ = strconv.ParseFloat(f[3], 64)
			nf, _ := strconv.Atoi(f[1])
			if nf > d.frames { // not while paused
				d.recEnv = append(d.recEnv, db48(math.Max(d.pk[0], d.pk[1])))
			}
			d.frames = nf
			d.drops, _ = strconv.Atoi(f[4])
			d.recAt = time.Now()
			d.mu.Unlock()
		}
		return true
	case "MTL": // 0.9.31: what is being recorded, ~30 a second: the live wave while recording
		if len(f) == 2 {
			pk, _ := strconv.ParseFloat(f[1], 64)
			v := 0.0
			if pk > 1e-6 {
				v = math.Max(0, (20*math.Log10(pk)+48)/48)
			}
			d.mu.Lock()
			d.recent = append(d.recent, v)
			if len(d.recent) > 300 {
				d.recent = append(d.recent[:0], d.recent[len(d.recent)-150:]...)
			}
			d.mtlAt = time.Now()
			d.mu.Unlock()
		}
		return true
	case "MTG": // 0.9.26: the take compressor's gain (lowest since the last report)
		if len(f) == 2 {
			d.mu.Lock()
			d.gr, _ = strconv.ParseFloat(f[1], 64)
			d.grAt = time.Now()
			d.mu.Unlock()
		}
		return true
	case "MTGG": // 0.12.3: SUPAGLU's gain (lowest since the last report)
		if len(f) == 2 {
			d.mu.Lock()
			d.ggr, _ = strconv.ParseFloat(f[1], 64)
			d.ggrAt = time.Now()
			d.mu.Unlock()
		}
		return true
	case "MTP":
		if len(f) == 3 {
			d.mu.Lock()
			d.playPos, _ = strconv.Atoi(f[1])
			d.playTotal, _ = strconv.Atoi(f[2])
			d.playAt = time.Now()
			d.mu.Unlock()
		}
		return true
	case "MTPEND":
		d.mu.Lock()
		d.endSeq++
		d.mu.Unlock()
		return true
	case "MTFULL":
		d.mu.Lock()
		d.full = true
		d.mu.Unlock()
		logf("DSP %s", line)
		return true
	case "MTDONE":
		d.mu.Lock()
		if len(f) >= 3 {
			d.doneFrames, _ = strconv.Atoi(f[1])
			d.donePath = strings.SplitN(line, " ", 3)[2]
		}
		d.doneSeq++
		d.mu.Unlock()
		logf("DSP %s", line)
		return true
	case "MTERR":
		d.mu.Lock()
		d.err = line
		d.errSeq++
		d.mu.Unlock()
		logf("DSP %s", line)
		return true
	case "MTSTART":
		logf("DSP %s", line)
		return true
	}
	return false
}

type mtState struct {
	view        bool // the cassette is on screen
	rec         bool // a take is being recorded
	stopping    bool // MTSTOP sent, waiting for MTDONE
	ask         bool // stopped: DELETE · LISTEN · SAVE
	path        string
	name        string // "TAKE 007"
	frames      int
	limit       int // frames: 20 minutes, or what fits on the card
	free        uint64
	started     time.Time
	delArm      time.Time
	saved       string // the LIBRARY selects this take next time it opens
	recDown     time.Time
	recUsed     bool
	playing     bool // a take is being listened to (or paused in it)
	lpaused     bool // listening, paused
	paused      bool // recording, paused
	seekTo      float64
	seekAt      time.Time
	seekPending bool
	playPath    string
	playPos     int
	playTotal   int
	playFrom    time.Time // when LISTEN last (re)started
	doneSeq     int
	errSeq      int
	endSeq      int
	angle       float64
	lastT       time.Time
	pk          [2]float64
	// 0.9.24: trimming a finished take, and the knobs
	trimIn, trimOut float64 // seconds (trimOut 0 = the end)
	loopIdx         int
	fine            bool
	trimFocus       int
	acc             [3]int
	knobK           int
	knobAt          time.Time
	saving          bool
	saveMsg         chan string
	// 0.9.25
	compPage           bool    // 0.9.26: COMP + FX page (right button while recording, SHIFT + pad 5)
	fxStage            int     // 0.9.27 TAPE FX: the stage the knobs work on
	loopA              float64 // 0.9.26: where the loop starts (its own place: IN / OUT stay put)
	inLock, outLock    bool    // 0.9.26: a marker pressed again is locked
	selOutSet          bool    // a marker has been picked (the next press of it locks)
	sentSendA          float64
	viewT              float64 // 0.9.26: SHIFT + DATA: the window's centre (viewSet)
	viewSet            bool
	dataAt             time.Time // DATA acceleration
	height, zoom       float64
	selOut, monitor    bool
	monSent, monSentOK bool       // 0.12.6: what the engine was last told for MONITOR
	hold               [2]float64 // 0.12.6: the meter's peak hold
	holdAt             time.Time
	hotAt              time.Time // the limiter worked (TOO HOT)
	lineKey            string
	lineMin, lineMax   []float64
	wc                 waveCache // 0.12.2: the real wave, column by column
	// mixer dots
	lvShow   [lvN]float64
	lvPeak   [lvN]float64
	lvPeakAt [lvN]time.Time
	lvOn     bool
	lvLast   time.Time
	lvDt     float64
	peaks    map[string][]byte
	peaksSz  map[string]int64
}

func (a *app) mixtapeDir() string {
	return filepath.Join(os.Getenv("FMSTEP_SD"), "FMSTEP", "MIXTAPE")
}

// cardFree: bytes free where dir lives.
func cardFree(dir string) uint64 {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return 0
	}
	return uint64(st.Bavail) * uint64(st.Bsize)
}

var takeRe = regexp.MustCompile(`(?i)^take (\d+)\b.*\.wav$`) // 0.12.3: names carry the date after the number

func nextTake(dir string) (string, int) {
	n := 0
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if m := takeRe.FindStringSubmatch(e.Name()); m != nil {
			if v, _ := strconv.Atoi(m[1]); v > n {
				n = v
			}
		}
	}
	return filepath.Join(dir, takeFileName(n+1, wall.now())), n + 1
}

// mtRecButton: SAMPLE RECORD down / up. A short tap with nothing else
// pressed starts or stops a take; SHIFT + tap just shows the cassette.
func (a *app) mtRecButton(down bool) {
	if down {
		a.mt.recDown, a.mt.recUsed = time.Now(), false
		if a.shift && a.mode != modeConfirmExit { // 0.9.32: SHIFT + SAMPLE RECORD acts on the press
			a.mt.recUsed = true // the release does nothing
			if a.mtOnScreen() {
				a.mtShow(false)
			} else {
				a.sq.muteMode = muteOff // whatever was in front goes
				a.util.menu = false
				a.mtShow(true)
				a.paintPads()
			}
			a.log("MIXTAPE_VIEW %t", a.mt.view)
		}
		return
	}
	if a.mt.recUsed || time.Since(a.mt.recDown) > 700*time.Millisecond || a.mode == modeConfirmExit {
		return
	}
	if a.shift {
		a.mtShow(!a.mt.view)
		return
	}
	if a.mt.rec {
		a.mtStop()
	} else if !a.mt.stopping {
		a.mtStart()
	}
}

// mtOnScreen: the tape is what the screen shows (not just switched on behind
// MUTE or the PROJECT menu).
func (a *app) mtOnScreen() bool {
	return a.mt.view && a.sq.muteMode == muteOff && !a.util.menu && a.mode != modeConfirmExit
}

func (a *app) mtShow(on bool) {
	if on && a.smp.view != smpOff {
		a.smpLeave()
	}
	a.mt.view = on
	a.mtSendA()
	if a.scr != nil {
		a.scr.Invalidate()
	}
	a.dirty = true
}

func (a *app) mtStart() {
	if os.Getenv("FMSTEP_SD") == "" {
		a.say("NO CARD TO RECORD TO")
		return
	}
	dir := a.mixtapeDir()
	os.MkdirAll(dir, 0755)
	free := cardFree(dir)
	secs := mtMaxSecs
	if free > 0 {
		fit := 0
		if free > mtCardSpare {
			fit = int((free - mtCardSpare) / mtBytesSec)
		}
		secs = min(secs, fit)
	}
	if secs < 10 {
		a.say("THE CARD IS FULL  ·  NO ROOM FOR A TAKE")
		a.log("MIXTAPE_NOSPACE free=%d", free)
		return
	}
	a.mtListenStop()
	if a.mt.ask && a.mt.path != "" { // 0.9.29: a new take keeps the last one (whole)
		a.log("MIXTAPE_SAVE %s (new take)", a.mt.path)
		a.mt.saved = a.mt.path
		a.smp.scanned = time.Time{}
	}
	path, n := nextTake(dir)
	a.mt.rec, a.mt.stopping, a.mt.ask, a.mt.paused = true, false, false, false
	a.mt.path, a.mt.name = path, fmt.Sprintf("TAKE %03d", n)
	a.mt.frames, a.mt.limit, a.mt.free = 0, secs*48000, free
	a.mt.started = time.Now()
	a.mt.delArm = time.Time{}
	d := &a.dsp.mt
	d.mu.Lock()
	d.frames, d.recAt, d.full, d.recEnv = 0, time.Now(), false, nil
	d.mu.Unlock()
	a.mtSendRec()
	a.dsp.send("MTREC %s", path)
	if a.smp.view == smpOff { // chopping: keep chopping, the badge shows the take
		a.mtShow(true)
	}
	a.say("RECORDING " + a.mt.name + "  ·  SAMPLE RECORD: STOP")
	a.log("MIXTAPE_START %s limit_s=%d free=%d", path, secs, free)
	a.animate(time.Now().Add(time.Second))
}

func (a *app) mtStop() {
	if !a.mt.rec {
		return
	}
	a.dsp.send("MTSTOP")
	a.mt.rec, a.mt.stopping = false, true
	a.say("FINISHING " + a.mt.name + "...")
	a.log("MIXTAPE_STOP frames=%d", a.mt.frames)
	a.dirty = true
}

// mtTick runs every loop: engine news, the length limit, a lost engine.
func (a *app) mtTick() {
	a.tallyLights()
	if a.dsp == nil {
		return
	}
	a.mtSendA()
	a.mtMonSync()
	d := &a.dsp.mt
	d.mu.Lock()
	frames, pk, recAt := d.frames, d.pk, d.recAt
	doneSeq, doneFrames, donePath, full := d.doneSeq, d.doneFrames, d.donePath, d.full
	errSeq, errMsg := d.errSeq, d.err
	pp, pt, pAt, endSeq := d.playPos, d.playTotal, d.playAt, d.endSeq
	d.mu.Unlock()
	if a.mt.rec {
		if frames != a.mt.frames {
			a.mt.frames = frames
			a.dirty = true
		}
		for i := range pk {
			a.mt.pk[i] = math.Max(pk[i], a.mt.pk[i]*0.85)
		}
		a.mtHold(pk)
		if a.mt.limit > 0 && frames >= a.mt.limit {
			a.mtStop()
		}
		if time.Since(recAt) > 3*time.Second && time.Since(a.mt.started) > 3*time.Second {
			// the engine restarted: the take on the card is good up to the last second
			a.mt.rec, a.mt.stopping, a.mt.ask = false, false, true
			a.say("RECORDING STOPPED  ·  THE TAKE IS ON THE CARD")
			a.log("MIXTAPE_LOST frames=%d", a.mt.frames)
		}
	}
	if errSeq != a.mt.errSeq {
		a.mt.errSeq = errSeq
		switch {
		case strings.HasPrefix(errMsg, "MTERR open"), strings.HasPrefix(errMsg, "MTERR thread"):
			a.mt.rec, a.mt.stopping = false, false
			a.say("COULDN'T START RECORDING ON THE CARD")
		case strings.HasPrefix(errMsg, "MTERR write"):
			a.say("THE CARD STOPPED WRITING  ·  THE TAKE IS KEPT UP TO THERE")
		case strings.HasPrefix(errMsg, "MTERR play"):
			a.mt.playing = false
			a.say("CAN'T PLAY THAT TAKE")
		case strings.HasPrefix(errMsg, "MTERR busy"):
			a.mt.rec, a.mt.stopping = false, false
			a.say("STILL FINISHING THE LAST TAKE  ·  TRY AGAIN")
		}
	}
	if doneSeq != a.mt.doneSeq {
		a.mt.doneSeq = doneSeq
		a.mt.rec, a.mt.stopping = false, false
		a.mt.frames = doneFrames
		if donePath != "" {
			a.mt.path = donePath
		}
		d.mu.Lock()
		drops := d.drops
		d.mu.Unlock()
		a.log("MIXTAPE_DONE frames=%d secs=%.1f full=%t drops=%d", doneFrames, float64(doneFrames)/48000, full, drops)
		cio.Invalidate(a.mt.path) // 0.9.30: the cached length/wave is out of date
		if doneFrames < 24000 {
			os.Remove(a.mt.path)
			os.Remove(peaksPath(a.mt.path))
			a.mt.ask = false
			a.say("TOO SHORT  ·  NOTHING KEPT")
		} else {
			a.mt.ask = true
			a.mtResetTrim()
			a.mtShow(true)
			if full {
				a.say("THE TAPE IS FULL  ·  KEEP " + a.mt.name + "?")
			} else {
				a.say("KEEP " + a.mt.name + "?")
			}
		}
	}
	if a.mt.saving {
		select {
		case m := <-a.mt.saveMsg:
			a.mt.saving = false
			if m == "OK" {
				a.mt.ask, a.mt.saved = false, a.mt.path
				cio.Invalidate(a.mt.path)
				a.mt.frames = int(wavSeconds(a.mt.path) * 48000)
				a.mt.peaks = nil
				a.smp.scanned = time.Time{}
				a.log("MIXTAPE_SAVE %s trimmed", a.mt.path)
				a.say("KEPT " + a.mt.name + " (TRIMMED)  ·  SAMPLE SELECT: THE LIBRARY")
				a.mtResetTrim()
			} else {
				a.log("MIXTAPE_TRIM_FAILED %s", m)
				a.say("COULDN'T TRIM  ·  THE WHOLE TAKE IS STILL ON THE CARD")
			}
			a.dirty = true
		default:
		}
	}
	if a.mt.playing && a.mt.seekPending && time.Since(a.mt.seekAt) > 120*time.Millisecond {
		a.mt.seekPending = false
		a.mtListen(a.mt.playPath, a.mt.seekTo)
	}
	if a.mt.playing {
		if pp != a.mt.playPos && pAt.After(a.mt.playFrom) {
			a.mt.playPos, a.mt.playTotal = pp, pt
			a.dirty = true
		}
		if endSeq != a.mt.endSeq {
			a.mt.endSeq = endSeq
			a.mt.playing, a.mt.lpaused = false, false
			if a.mt.ask {
				a.say("THE END  ·  KEEP " + a.mt.name + "?")
			}
			a.dirty = true
		}
	} else {
		a.mt.endSeq = endSeq
	}
	// levels for the mixer dots (and the cassette while listening)
	want := a.mt.view || (a.mode == modeTracks && a.ui.mixer && a.smp.view == smpOff) || a.sq.muteMode != muteOff // 0.9.32: MUTE shows activity
	if want != a.mt.lvOn {
		a.mt.lvOn = want
		a.dsp.send("LEVELS %d", b2i(want))
	}
}

func peaksPath(wav string) string {
	dir, name := filepath.Split(wav)
	return filepath.Join(dir, ".peaks", strings.TrimSuffix(name, filepath.Ext(name))+".pk")
}

// mtPeaks: a take's overview (one level per 0.1 s), cached while unchanged.
func (a *app) mtPeaks(wav string) []byte {
	p := peaksPath(wav)
	st, err := os.Stat(p)
	if err != nil {
		return nil
	}
	if a.mt.peaks == nil {
		a.mt.peaks, a.mt.peaksSz = map[string][]byte{}, map[string]int64{}
	}
	if a.mt.peaksSz[p] != st.Size() {
		b, _ := os.ReadFile(p)
		a.mt.peaks[p], a.mt.peaksSz[p] = b, st.Size()
	}
	return a.mt.peaks[p]
}

func (a *app) mtListen(path string, from float64) {
	a.mtSendLoop()
	a.dsp.send("MTPLAY %.2f %s", math.Max(0, from), path)
	if a.mt.lpaused {
		a.dsp.send("MTPPAUSE 1") // a jump while paused stays paused
	}
	a.mt.playFrom = time.Now()
	a.mt.playing, a.mt.playPath = true, path
	a.mt.playPos, a.mt.playTotal = int(from*48000), int(wavSeconds(path)*48000)
	a.log("MIXTAPE_LISTEN %s from=%.1f", filepath.Base(path), from)
	a.animate(time.Now().Add(500 * time.Millisecond))
	a.dirty = true
}

func (a *app) mtListenStop() {
	if a.mt.playing && a.dsp != nil {
		a.dsp.send("MTPLAYSTOP")
	}
	a.mt.playing, a.mt.lpaused, a.mt.seekPending = false, false, false
}

// mtListenTake: the LIBRARY's middle button on a take: LISTEN from START / stop.
func (a *app) mtListenTake(e cardEntry) {
	if a.mt.playing && a.mt.playPath == e.path {
		a.mtListenStop()
		a.say("STOPPED")
		return
	}
	a.mt.lpaused = false
	a.mtListen(e.path, a.takeFrom(e))
	a.say("LISTENING FROM " + clock(a.takeFrom(e)) + "  ·  MIDDLE: STOP")
}

// mtPos: where the listening head is (seconds), counting a jump not yet sent.
func (a *app) mtPos() float64 {
	if a.mt.seekPending {
		return a.mt.seekTo
	}
	return a.mtShownPos(float64(a.mt.playPos) / 48000)
}

// mtNudge: move the listening head (sent once the turning or pressing settles).
func (a *app) mtNudge(d float64) {
	total := float64(a.mt.playTotal) / 48000
	to := math.Max(0, a.mtPos()+d)
	if total > 0 {
		to = math.Min(to, math.Max(0, total-0.5))
	}
	a.mt.seekTo, a.mt.seekAt, a.mt.seekPending = to, time.Now(), true
	a.dirty = true
}

func (a *app) mtPauseListen(on bool) {
	a.mt.lpaused = on
	a.dsp.send("MTPPAUSE %d", b2i(on))
	a.dirty = true
}

// mtButton: buttons while SUPA TAPE is on screen. Returns true when used.
func (a *app) mtButton(note byte, down bool) bool {
	if !a.mt.view || a.mode == modeConfirmExit {
		return false
	}
	switch note {
	case controls.BtnStop:
		if a.mt.playing { // STOP ends listening (the sequencer is left alone)
			if down {
				a.mtListenStop()
				if a.mt.ask {
					a.say("KEEP " + a.mt.name + "?")
				} else {
					a.say("STOPPED")
				}
			}
			return true
		}
		return false
	case controls.BtnPlay:
		if a.mtTrimming() && a.shift { // 0.9.25: SHIFT + PLAY saves the take (trimmed to IN-OUT)
			if down {
				a.mtSave()
			}
			return true
		}
		return false
	case controls.BtnErase:
		if a.mtTrimming() { // ERASE twice: delete the take
			if down {
				a.mtDelete()
			}
			return true
		}
		return false
	case controls.BtnShift, controls.BtnTapTempo, controls.BtnPlus,
		controls.BtnMinus, controls.BtnSeqRecord, controls.BtnSampleRecord, controls.BtnNoteRepeat, controls.BtnPadFX:
		return false // these keep working (PAD FX opens the LIBRARY)
	case controls.BtnScreenLeft, controls.BtnScreenMiddle, controls.BtnScreenRight:
		if down {
			a.mtScreen(note)
		}
		return true
	case controls.BtnDataPush:
		if down {
			a.mtDataPush()
		}
		return true
	}
	if a.mt.ask && !a.mt.saving { // 0.9.29: the question stays until it is answered
		if down {
			a.say("KEEP OR DELETE " + a.mt.name + " FIRST  ·  RIGHT: KEEP  ·  LEFT: DELETE")
			a.dirty = true
		}
		return true
	}
	// any other button: put the tape away, then do what it normally does
	if down {
		a.mtShow(false)
		a.mtListenStop()
	}
	return false
}

func (a *app) mtScreen(note byte) {
	defer func() { a.dirty = true }()
	if a.mt.stopping {
		return
	}
	if a.mt.rec { // recording: the middle button pauses
		if note == controls.BtnScreenMiddle {
			a.mt.paused = !a.mt.paused
			a.dsp.send("MTPAUSE %d", b2i(a.mt.paused))
			a.log("MIXTAPE_PAUSE %t at=%.1f", a.mt.paused, float64(a.mt.frames)/48000)
			if a.mt.paused {
				a.say("PAUSED  ·  MIDDLE: CARRY ON RECORDING")
			} else {
				a.say("RECORDING " + a.mt.name)
			}
		} else if note == controls.BtnScreenLeft {
			a.mtMonitor(!a.mt.monitor)
		} else {
			a.mtCompToggle()
		}
		return
	}
	if a.mt.playing && !a.mt.ask { // listening (a LIBRARY take): the transport
		jump := 5.0
		if a.shift {
			jump = 30
		}
		switch note {
		case controls.BtnScreenLeft:
			a.mtNudge(-jump)
		case controls.BtnScreenRight:
			a.mtNudge(jump)
		case controls.BtnScreenMiddle:
			a.mtPauseListen(!a.mt.lpaused)
		}
		return
	}
	if !a.mt.ask {
		if note == controls.BtnScreenLeft {
			a.mtMonitor(!a.mt.monitor)
			return
		}
		if note == controls.BtnScreenRight {
			a.mtCompToggle()
			return
		}
		if note == controls.BtnScreenMiddle && a.mt.path != "" {
			if _, err := os.Stat(a.mt.path); err == nil {
				a.mt.lpaused = false
				a.mtListen(a.mt.path, 0)
				return
			}
		}
		a.say("SAMPLE RECORD: NEW TAKE  ·  SAMPLE SELECT: THE LIBRARY")
		return
	}
	switch note { // 0.9.29: DELETE · LISTEN · KEEP (DATA trims: PUSH picks IN / OUT)
	case controls.BtnScreenLeft:
		a.mtDelete()
	case controls.BtnScreenRight:
		a.mtSave()
	case controls.BtnScreenMiddle:
		if a.mt.playing {
			a.mtPauseListen(!a.mt.lpaused)
		} else {
			from := a.mt.trimIn
			if a.mt.playPos > 0 && float64(a.mt.playPos)/48000 > from && float64(a.mt.playPos)/48000 < a.mtOut() {
				from = float64(a.mt.playPos) / 48000
			}
			a.mtStartListen(from)
			a.say("LISTENING  ·  MIDDLE: PAUSE  ·  RIGHT: KEEP")
		}
	}
}

// mtDelete: DELETE (left) or ERASE, twice, throws the take away.
func (a *app) mtDelete() {
	if time.Since(a.mt.delArm) > 3*time.Second {
		a.mt.delArm = time.Now()
		a.say("PRESS DELETE AGAIN TO THROW " + a.mt.name + " AWAY")
		a.animate(time.Now().Add(3 * time.Second))
		return
	}
	a.mtListenStop()
	os.Remove(a.mt.path)
	os.Remove(peaksPath(a.mt.path))
	cio.Invalidate(a.mt.path)
	a.log("MIXTAPE_DELETE %s", a.mt.path)
	a.say(a.mt.name + " DELETED")
	a.mt.ask, a.mt.path, a.mt.delArm = false, "", time.Time{}
	a.smp.scanned = time.Time{}
	a.dirty = true
}

// mtSave: SHIFT + PLAY keeps the take, trimmed to IN-OUT when it was trimmed.
func (a *app) mtSave() {
	a.mtListenStop()
	a.pui.bjump = true // 0.12.4: SAMPLE SELECT opens on the takes, this one first
	if total := a.mtTotal(); a.mt.trimIn > 0.01 || (a.mt.trimOut > 0 && a.mt.trimOut < total-0.01) {
		if a.mt.saving {
			return
		}
		a.mt.saving = true
		a.mt.saveMsg = make(chan string, 1)
		path, in, out, name, ch := a.mt.path, a.mt.trimIn, a.mtOut(), a.mt.name, a.mt.saveMsg
		a.say("SAVING " + name + " TRIMMED...")
		a.log("MIXTAPE_TRIM %s in=%.3f out=%.3f", path, in, out)
		go func() {
			if err := mtSaveTrimmed(path, in, out); err != nil {
				ch <- "ERR " + err.Error()
				return
			}
			ch <- "OK"
		}()
		return
	}
	a.mt.ask, a.mt.saved = false, a.mt.path
	a.smp.scanned = time.Time{}
	a.log("MIXTAPE_SAVE %s", a.mt.path)
	a.say("KEPT " + a.mt.name + "  ·  SAMPLE SELECT: THE LIBRARY")
	a.dirty = true
}

// mtDataTurn: DATA while listening jogs the head: 1 s a click (SHIFT: 10 s).
func (a *app) mtDataTurn(d2 byte) {
	if a.mt.compPage && !a.mtTrimming() { // 0.9.27 TAPE FX: DATA picks the stage
		d := 1
		if d2 > 64 {
			d = -1
		}
		a.mt.fxStage = max(0, min(len(mtStages)-1, a.mt.fxStage+d))
		a.dirty = true
		return
	}
	if a.mtTrimming() { // 0.9.25: DATA moves the picked marker (IN or OUT) · 0.9.26: fast spins go far
		c := a.dataAccel()
		if d2 > 64 {
			c = -c
		}
		if a.shift { // SHIFT + DATA: slide the view
			a.mtScroll(c)
			return
		}
		a.mtMoveMarker(c)
		return
	}
	if !a.mt.playing {
		return
	}
	d := 1.0
	if a.shift {
		d = 10
	}
	if a.mt.fine {
		d /= 10
	}
	if d2 > 64 {
		d = -d
	}
	a.mtNudge(d)
}

// ---------------------------------------------------------------- drawing

// mtBadge: on every screen while recording, a red light and the time.
func (a *app) mtBadge(c *gfx.Canvas) {
	if !a.mt.rec && !a.mt.stopping {
		return
	}
	secs := float64(a.mt.frames) / 48000
	c.RoundRect(158, 5, 52, 17, 8.5, 0x3A1512, 1)
	switch {
	case a.mt.paused:
		drawIcon(c, icPause, 163.5, 13.5, uRed)
	case a.mt.stopping || int(time.Since(a.mt.started).Seconds()*2)%2 == 0:
		c.Circle(167, 13.5, 3.2, uRed, 1)
	}
	c.Dots(174, 8.5, clock(secs), dotGlyph, 1.42, uRed, 0x3A1512)
	a.animate(time.Now().Add(600 * time.Millisecond))
}

// mtSupa: the live recorder as the SUPA TAPE picture.
func (a *app) mtSupa() supa {
	s := supa{name: a.mt.name, angle: a.mt.angle}
	if a.mt.path != "" && !a.mt.playing { // 0.12.3: when it was recorded
		if _, lab := takeTitle(a.mt.path); lab != "" {
			s.name += " · " + lab
		}
	}
	if s.name == "" {
		s.name = "NO TAKE YET"
	}
	limit := float64(a.mt.limit) / 48000
	if limit <= 0 {
		limit = mtMaxSecs
	}
	s.limit = limit
	s.free = float64(a.mt.free) / (1 << 30)
	d := &a.dsp.mt
	d.mu.Lock()
	recent := append([]float64(nil), d.recent...)
	recEnv := append([]float64(nil), d.recEnv...)
	m := float64(d.lv[lvMix]) / 255
	d.mu.Unlock()
	if len(recent) > 150 { // the last ~5 s
		recent = recent[len(recent)-150:]
	}
	s.recent = recent
	switch {
	case a.mt.rec || a.mt.stopping:
		s.state = supaRec
		if a.mt.paused {
			s.state = supaRecPaused
		}
		s.secs = float64(a.mt.frames) / 48000
		s.env = recEnv
		s.level = a.mt.pk
	case a.mt.playing:
		s.state = supaListen
		if a.mt.lpaused {
			s.state = supaListenPaused
		}
		s.secs = a.mtPos()
		s.total = float64(a.mt.playTotal) / 48000
		if pk := a.mtPeaks(a.mt.playPath); len(pk) > 0 {
			s.env = make([]float64, len(pk))
			for i, b := range pk {
				s.env[i] = float64(b) / 255
			}
		}
		if a.mt.playPath != "" { // 0.12.3: the take's number and when
			name, lab := takeTitle(a.mt.playPath)
			s.name = name
			if lab != "" {
				s.name += " · " + lab
			}
		}
	default: // stopped: the last take, ready to listen to
		if a.mt.path != "" {
			s.total = float64(a.mt.frames) / 48000
			if pk := a.mtPeaks(a.mt.path); len(pk) > 0 {
				s.env = make([]float64, len(pk))
				for i, b := range pk {
					s.env[i] = float64(b) / 255
				}
			}
		}
	}
	if !a.mt.rec {
		lv := math.Pow(10, (m*60-60)/20)
		s.level = [2]float64{lv, lv}
		if a.dsp != nil { // 0.12.6: MONITOR on: what a take would get
			d := &a.dsp.mt
			d.mu.Lock()
			mpk, at := d.mpk, d.mpkAt
			d.mu.Unlock()
			if time.Since(at) < 500*time.Millisecond {
				for i := range mpk {
					a.mt.pk[i] = math.Max(mpk[i], a.mt.pk[i]*0.85)
				}
				a.mtHold(mpk)
				s.level = a.mt.pk
			}
		}
	}
	s.knobs = a.mtKnobRow()
	s.knobHot = -1
	if time.Since(a.mt.knobAt) < 2*time.Second {
		s.knobHot = a.mt.knobK
	}
	if !a.mtTrimming() && s.total > 0 && (s.state == supaListen || s.state == supaListenPaused || s.state == supaIdle) {
		// 0.12.2: the real wave around the head while listening (and stopped), not the 0.1 s overview
		path := a.mt.path
		if s.state != supaIdle {
			path = a.mt.playPath
		}
		s.lineDur = recWindowSecs / recCols
		i0 := int(math.Floor((s.secs - recWindowSecs/2) / s.lineDur))
		s.lineT0 = float64(i0) * s.lineDur
		s.lineMin, s.lineMax, s.lineRMS = a.mtCols(path, s.lineDur, i0, recCols+1)
		s.lineNorm = a.mtNorm(path)
	}
	if a.mtTrimming() {
		s.trimming = true
		if s.total <= 0 {
			s.total = a.mtTotal()
		}
		if s.state == supaIdle && s.secs == 0 {
			s.secs = a.mt.trimIn
		}
		s.trimIn, s.trimOut = a.mt.trimIn, a.mtOut()
		s.loopA, s.loopB, s.loop = a.mtLoopRange()
		// 0.9.25: K3 ZOOM sets the window, centred on the picked marker; K1 HEIGHT
		s.window = a.mtZoom()
		s.focusT = s.trimIn
		if a.mt.selOut {
			s.focusT = s.trimOut
		}
		if s.loop {
			s.focusT = (s.loopA + s.loopB) / 2
		}
		if a.mt.viewSet {
			s.focusT = a.mt.viewT
		}
		if s.window >= s.total {
			s.focusT = s.total / 2
		}
		s.height = a.mtHeight()
		s.selOut = a.mt.selOut
		t0 := math.Max(0, math.Min(s.total-s.window, s.focusT-s.window/2))
		if s.window <= 60 { // 0.12.2: columns from the cache (wider views keep the overview)
			s.lineDur = s.window / recCols
			i0 := int(math.Floor(t0 / s.lineDur))
			s.lineT0 = float64(i0) * s.lineDur
			s.lineMin, s.lineMax, s.lineRMS = a.mtCols(a.mt.path, s.lineDur, i0, recCols+1)
			s.lineNorm = a.mtNorm(a.mt.path)
		}
	}
	return s
}

func (a *app) drawMixtape(c *gfx.Canvas) {
	now := time.Now()
	dt := 0.0
	if !a.mt.lastT.IsZero() {
		dt = math.Min(0.1, now.Sub(a.mt.lastT).Seconds())
	}
	a.mt.lastT = now
	s := a.mtSupa()
	if s.moving() {
		a.mt.angle += dt * 2.4
		s.angle = a.mt.angle
	}
	a.animate(now.Add(120 * time.Millisecond))
	blink := int(time.Since(a.mt.started).Seconds()*2)%2 == 0
	// what the screen buttons do
	var b [3]supaBtn
	hint := ""
	mon := supaBtn{icon: icText, text: "MONITOR", on: a.mt.monitor}
	switch {
	case a.mt.rec:
		if a.mt.paused {
			b[1] = supaBtn{icon: icRec, text: "CARRY ON", on: true}
			hint = "MIDDLE: CARRY ON  ·  SAMPLE RECORD: STOP"
		} else {
			b[1] = supaBtn{icon: icPause, text: "PAUSE"}
			hint = "LEFT: MONITOR  ·  MIDDLE: PAUSE  ·  SAMPLE RECORD: STOP"
		}
		b[0] = mon
	case a.mt.stopping:
		hint = "FINISHING THE TAKE..."
	case a.mt.ask: // 0.9.29: DELETE · LISTEN · KEEP
		mid := supaBtn{icon: icPlay, text: "LISTEN"}
		if a.mt.playing && !a.mt.lpaused {
			mid = supaBtn{icon: icPause, text: "PAUSE"}
		}
		del := supaBtn{icon: icText, text: "DELETE"}
		if time.Since(a.mt.delArm) < 3*time.Second {
			del = supaBtn{icon: icText, text: "DELETE?", on: true}
		}
		b = [3]supaBtn{del, mid, {icon: icText, text: "KEEP", on: true}}
		hint = "DATA: TRIM " + map[bool]string{false: "IN", true: "OUT"}[a.mt.selOut] + "  ·  PUSH: IN / OUT  ·  SHIFT + PUSH: FINE"
		if time.Since(a.mt.delArm) < 3*time.Second {
			hint = "DELETE AGAIN: THROW " + a.mt.name + " AWAY"
		}
	case a.mt.playing:
		jump := "5 S"
		if a.shift {
			jump = "30 S"
		}
		mid := supaBtn{icon: icPause, text: "PAUSE"}
		if a.mt.lpaused {
			mid = supaBtn{icon: icPlay, text: "PLAY", on: true}
		}
		b = [3]supaBtn{{icon: icRew, text: jump}, mid, {icon: icFF, text: jump}}
		hint = "DATA: JOG 1 S (SHIFT 10 S)  ·  STOP: DONE"
	case a.mt.path != "":
		b[0], b[1] = mon, supaBtn{icon: icPlay, text: "LISTEN"}
		hint = "SAMPLE RECORD: NEW TAKE  ·  SAMPLE SELECT: THE LIBRARY"
	default:
		b[0] = mon
		hint = "SAMPLE RECORD: START A TAKE (UP TO 20 MIN)"
	}
	if !a.mt.ask && !a.mt.stopping && !(a.mt.playing && !a.mt.ask) { // 0.9.26: the right button: COMP + FX
		b[2] = supaBtn{icon: icText, text: "FX", on: a.mt.compPage}
		if a.mt.compPage {
			supaButtons(c, b)
			a.drawMtComp(c)
			return
		}
	}
	if a.mtTooHot() && (a.mt.rec || !a.mt.ask) {
		hint = "TOO HOT  ·  THE LIMITER IS WORKING  ·  TURN K1 REC LEVEL DOWN"
	}
	supaButtons(c, b)
	drawRecorder(c, &s, blink, tcol(a.proj.Track))
	supaLevel(c, s.level)
	a.mtMeterExtras(c) // 0.12.6: peak hold, -1 dB mark, TOO HOT
	untouched := a.mt.trimIn == 0 && a.mt.trimOut == 0 && a.mt.loopIdx == 0 && !a.mt.fine && a.mt.knobAt.IsZero() && !a.mt.selOut && !a.mt.selOutSet
	if a.mt.ask && !a.mt.playing && untouched && !a.mt.saving {
		c.RoundRect(52, 92, 216, 52, 10, uBG, 0.94)
		c.RoundRectLine(52, 92, 216, 52, 10, 1, uFaint, 1)
		c.Text(160, 110, "KEEP "+a.mt.name+"?", gfx.Title, uText, gfx.Center|gfx.Mid)
		tsecs := float64(a.mt.frames) / 48000
		c.Text(160, 129, fmt.Sprintf("%d MIN %d S  ·  %d MB", int(tsecs)/60, int(tsecs)%60, a.mt.frames*4>>20), gfx.Small, uDim, gfx.Center|gfx.Mid)
	}
	a.uiBottom(c, hint)
}

// tallyLights (0.9.27): the button lights. The MCU takes CC on channel 1
// with the button's note as the controller: B0 <note> 08 lights it, 00 is
// off (verified on a unit by the mpc-sample-lab reverse engineering). The
// record buttons are tally lights; the view buttons show where you are.
var lightButtons = []byte{controls.BtnSeqRecord, controls.BtnSampleRecord, controls.BtnPlay, controls.BtnSeq, controls.BtnSample,
	controls.BtnPadFX, controls.BtnKnobFX, controls.BtnChop, controls.BtnSampleSelect, controls.Btn16Levels, controls.BtnLoop, controls.BtnPadBank}

func (a *app) wantLights() map[byte]bool {
	smp := a.sampOn()
	play := a.mode == modePlay && !smp && !a.mt.view
	return map[byte]bool{
		controls.BtnSeqRecord:    a.sq.recArm,
		controls.BtnSampleRecord: (a.mt.rec && !a.mt.paused) || a.pads.recOn,
		controls.BtnPlay:         a.sq.playing,
		controls.BtnSeq:          !smp && (a.mode == modeStep || (a.mode == modeTracks && !a.ui.mixer)),
		controls.BtnSample:       play && a.ui.scope == 0,
		controls.BtnPadFX:        !smp && (a.mode == modeFX || a.mode == modeRack),
		controls.BtnKnobFX:       !smp && a.mode == modeTracks && a.ui.mixer,
		controls.BtnChop:         smp && a.smp.view != smpTape,
		controls.BtnSampleSelect: smp && a.smp.view == smpTape,
		controls.Btn16Levels:     play && a.ui.scope > 0,
		controls.BtnLoop:         !smp && a.mode == modePatterns,
		controls.BtnPadBank:      smp && a.smp.view == smpBanks,
	}
}

func (a *app) tallyLights() {
	if a.cs == nil {
		return
	}
	if a.lights == nil {
		a.lights = map[byte]bool{}
	}
	want := a.wantLights()
	for _, n := range lightButtons {
		on := want[n]
		if was, ok := a.lights[n]; ok && was == on {
			continue
		}
		v := byte(0)
		if on {
			v = 8
		}
		a.cs.Write([]byte{0xB0, n, v})
		a.lights[n] = on
		if n == controls.BtnSeqRecord || n == controls.BtnSampleRecord {
			a.log("TALLY %d=%t", n, on)
		}
	}
}

// lightsOff: before going back to the stock software
func (a *app) lightsOff() {
	if a.cs == nil {
		return
	}
	for _, n := range lightButtons {
		a.cs.Write([]byte{0xB0, n, 0})
	}
}

const (
	lvN   = 17 // 16 tracks + the mix
	lvMix = 16
)

// mtHold (0.12.6): the meter's peak hold (2 s), and the limiter's TOO HOT
func (a *app) mtHold(pk [2]float64) {
	if time.Since(a.mt.holdAt) > 2*time.Second {
		a.mt.hold = [2]float64{}
	}
	for i := range pk {
		if pk[i] >= a.mt.hold[i] {
			a.mt.hold[i], a.mt.holdAt = pk[i], time.Now()
		}
	}
	if a.dsp != nil {
		d := &a.dsp.mt
		d.mu.Lock()
		lim, at := d.lim, d.limAt
		d.mu.Unlock()
		if time.Since(at) < 600*time.Millisecond && lim > 0 && lim < 0.97 { // more than 0.25 dB off a peak
			a.mt.hotAt = time.Now()
		}
	}
}

func (a *app) mtTooHot() bool { return time.Since(a.mt.hotAt) < 1500*time.Millisecond }

// mtMeterExtras: on the recorder's stereo meter: the peak hold, a mark at
// -1 dB (where the limiter starts), and the bars red while it is TOO HOT
func (a *app) mtMeterExtras(c *gfx.Canvas) {
	mx := 12 + 296*(1.0-1.0/48)
	c.Line(mx, 208, mx, 218, 0.8, uText, 0.5)
	for i := 0; i < 2; i++ {
		if a.mt.hold[i] <= 0 {
			continue
		}
		db := 20 * math.Log10(a.mt.hold[i]+1e-6)
		f := math.Max(0, math.Min(1, (db+48)/48))
		col := uint32(uText)
		if a.mtTooHot() {
			col = uRed
		}
		c.RoundRect(12+296*f-1.5, 210+float64(i)*4, 3, 3, 1, col, 1)
	}
}
