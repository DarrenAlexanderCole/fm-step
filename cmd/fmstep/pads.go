package main

// PADS (0.9.27): every pad its own sound. 0.11.0: each sample track (9-16)
// holds 8 banks x 16 pads = 128 pads: 1024 slots in all
// (slot = (track-8)*128 + bank*16 + pad). PAD BANK pages A-H on the track. The engine side is dsp/padsampler.h; this keeps
// the kit (which file on which pad, with its trim, envelope, mode, tune,
// level, pan, reverse), loads it into the engine, and reads the waves it
// shows straight from the WAV files on the card.
//
// The kit is kept in kit.json next to character.json (saved as you go);
// SHIFT + pad 16 PROJECT saves / loads named kits in FMSTEP/kits.

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"fmstep/internal/seq"
)

const (
	padSlots     = seq.SamplePads // 0.11.0: 1024 (was 128)
	trackPads    = seq.TrackPads  // 128 on each sample track
	padMaxSecs   = 300.0          // 0.9.48: 5 minutes (was 20 s): SAMPLE IN FREE, and the most a pad can take
	padWinDflt   = padMaxSecs     // 0.12.8: SAMPLE SELECT takes the whole file (was the first 20 s), up to 5 minutes
	padTrackDflt = 7              // T8: the sampler track
)

type padSlot struct {
	Path  string  `json:"path,omitempty"`
	Start float64 `json:"start,omitempty"` // seconds into the file
	Len   float64 `json:"len,omitempty"`   // seconds taken (0 = to the end, up to 20 s)
	Name  string  `json:"name,omitempty"`
	In    float64 `json:"in"`  // trim, 0..1 of what was taken
	Out   float64 `json:"out"` //
	Env   padEnv  `json:"env"`
	Pitch float64 `json:"pitch,omitempty"` // semitones
	Fine  float64 `json:"fine,omitempty"`  // cents
	Level float64 `json:"level"`
	Pan   float64 `json:"pan"`
	Rev   bool    `json:"rev,omitempty"`
	Group int     `json:"group,omitempty"` // 0.9.43 MUTE GROUP: 0 off, 1-8 (pads of a group on a track cut each other, across its banks)
	Role  int     `json:"role,omitempty"`  // 0.16.1: in its group: 0 both, 1 MASTER (cuts, isn't cut), 2 RECEIVE (is cut, doesn't cut)
	Poly  int     `json:"poly,omitempty"`  // 0.16.1 VOICES: 0 / 1 MONO (a hit cuts its last), 2-8 POLY (they ring on)
	Trim  float64 `json:"trim,omitempty"`  // 0.15.3: a MIXTAPE take's make-up, so it plays back at the level it was recorded (0: none)
	Fx    *padFx  `json:"fx,omitempty"`    // 0.9.46 PAD DESIGN: MOD, DELAY, REVERB (padfx.go); nil = none yet
	// 0.11.3 RTS on a pad: its slice points (seconds into the part that
	// plays) and the pad each went to, kept until it is cut again
	Slices   []padCut `json:"slices,omitempty"`
	SliceEnd float64  `json:"slice_end,omitempty"` // 0.11.4: where the last slice ends (0: at OUT)
	// 0.15.7: the pad holds one of its own slices; the whole sound it was
	// cut from (RTS on it plays this again). nil: it holds the whole sound
	SliceSrc *padSource `json:"slice_src,omitempty"`

	frames  int // loaded in the engine (0: empty or still loading)
	loading bool
	err     string
	peaks   []float64 // 1024 peaks over what was taken (0..1)
	peaksHi []float64 // 0.13.3: padHiCols peaks over the same, for the zoomed ENV view
}

func newSlot() padSlot { return padSlot{Out: 1, Env: defaultEnv, Level: 0.8, Pan: 0.5} }

func (s *padSlot) empty() bool { return s.Path == "" }

// seconds of the pad as it plays (trimmed, at its pitch)
func (s *padSlot) secs() float64 {
	n := float64(s.frames) / 48000
	if n <= 0 {
		n = s.Len
	}
	return n * (s.Out - s.In) / math.Pow(2, (s.Pitch+s.Fine/100)/12)
}

type padsState struct {
	s         [padSlots]padSlot
	keys      [8]int // 0.9.52 KEY: per sample track, the pad it plays as keys (slot + 1; 0: the pads as pads)
	keySent   [8]int // what the engine has (slot + 1, -1 unknown)
	trk       int    // 0.11.0: the sample track the pads play (0-7: tracks 9-16)
	bank      int    // its bank on the pads (A-H: 0-7)
	bankOf    [8]int // each sample track's bank, kept when you go to another
	track     int
	inited    bool
	dirty     bool
	savedAt   time.Time
	recSlot   int
	recOn     bool
	recStop   bool      // 0.9.34: the stop is on its way (ask only once)
	stopAt    time.Time // 0.9.48: when it was asked (the file is written after)
	recFrames int       // 0.9.48: K3 LENGTH: the take's exact length (0: FREE)
	recTrig   int       // 0.16.2: how it starts: 0 now, 1 on the first hit, 2 on the next bar
	recStart  time.Time
}

// padData: engine replies (written by the DSP reader goroutine)
type padData struct {
	mu       sync.Mutex
	events   []string
	recLen   int
	recLenAt time.Time  // 0.10.2: when recLen came (RTS times its taps from it)
	recWait  bool       // 0.9.49: the take waits for its first hit
	mgr      [2]float64 // RACK MASTER gain: comp, limiter (1 = none)
	mgrAt    time.Time
	// 0.13.1: the watched pad's real playhead from the engine (PPOS)
	ppSlot int
	ppPos  float64
	ppAt   time.Time
	stamps map[int]float64 // 0.15.5: PSTAMP answers by tag (cutstamp.go)
}

func (d *padData) parse(line string) bool {
	switch {
	case strings.HasPrefix(line, "PPOS "): // 0.13.1
		var sl int
		var pos float64
		if n, _ := fmt.Sscanf(line, "PPOS %d %f", &sl, &pos); n == 2 {
			d.mu.Lock()
			d.ppSlot, d.ppPos, d.ppAt = sl, pos, time.Now()
			d.mu.Unlock()
		}
		return true
	case strings.HasPrefix(line, "PSTAMP "): // 0.15.5
		var tag int
		var secs float64
		if n, _ := fmt.Sscanf(line, "PSTAMP %d %f", &tag, &secs); n == 2 {
			d.mu.Lock()
			if d.stamps == nil {
				d.stamps = map[int]float64{}
			}
			d.stamps[tag] = secs
			d.mu.Unlock()
		}
		return true
	case strings.HasPrefix(line, "PLOADED "), strings.HasPrefix(line, "PLOADERR "), strings.HasPrefix(line, "PRECDONE "):
		d.mu.Lock()
		d.events = append(d.events, line)
		d.mu.Unlock()
		return true
	case strings.HasPrefix(line, "PRECLEN "):
		var n, w int
		fmt.Sscanf(line, "PRECLEN %d %d", &n, &w) // 0.9.49: and whether it still waits for the first hit
		d.mu.Lock()
		d.recLen, d.recWait, d.recLenAt = n, w != 0, time.Now()
		d.mu.Unlock()
		return true
	case strings.HasPrefix(line, "MGR "):
		f := strings.Fields(line)
		if len(f) == 3 {
			d.mu.Lock()
			d.mgr[0], _ = strconv.ParseFloat(f[1], 64)
			d.mgr[1], _ = strconv.ParseFloat(f[2], 64)
			d.mgrAt = time.Now()
			d.mu.Unlock()
		}
		return true
	}
	return false
}

func (a *app) slotIdx(pad int) int  { return a.pads.trk*trackPads + a.pads.bank*16 + pad }
func (a *app) padSel() int          { return a.slotIdx(a.smp.sel) }
func (a *app) pslot(i int) *padSlot { return &a.pads.s[max(0, min(padSlots-1, i))] }
func bankName(b int) string         { return string(rune('A' + b)) }

// slotName (0.11.0): "T10 A05": the track, then its bank and pad
func slotName(i int) string { return fmt.Sprintf("T%d %s", slotTrack(i)+1, padName(i)) }

// padName: "A05": the bank and pad within its track
func padName(i int) string { return fmt.Sprintf("%s%02d", bankName(i%trackPads/16), i%16+1) }

func slotTrack(i int) int        { return 8 + i/trackPads }     // the sample track (8-15)
func slotBank(i int) int         { return i % trackPads / 16 }  // its bank (0-7)
func trackSlot(t, p int) int     { return (t-8)*trackPads + p } // pad p (0-127) of sample track t
func bankSlot(t, b, pad int) int { return trackSlot(t, b*16+pad) }

// sampleTrack (0.11.0): the sample track the pads play now (8-15)
func (a *app) sampleTrack() int { return 8 + a.pads.trk }

// setSampleTrack: the pads go to sample track t, on the bank it was left on
func (a *app) setSampleTrack(t int) {
	if t < 8 || t > 15 || t-8 == a.pads.trk {
		return
	}
	a.pads.bankOf[a.pads.trk] = a.pads.bank
	a.pads.trk = t - 8
	a.pads.bank = a.pads.bankOf[a.pads.trk]
}

// setPadBank: the bank (A-H) of the sample track on the pads
func (a *app) setPadBank(b int) {
	a.pads.bank = (b%8 + 8) % 8
	a.pads.bankOf[a.pads.trk] = a.pads.bank
}

// padNote: the note that plays slot i on its track
func padNote(i int) int { return seq.PadNote(i % trackPads) }

func (a *app) kitPath() string { return filepath.Join(a.user, "kit.json") }
func (a *app) kitsDir() string {
	return filepath.Join(os.Getenv("FMSTEP_SD"), "FMSTEP", "kits")
}

func (a *app) padsInit() {
	if a.pads.inited {
		return
	}
	a.pads.inited = true
	a.pads.track = padTrackDflt
	for i := range a.pads.s {
		a.pads.s[i] = newSlot()
	}
	if b, err := os.ReadFile(a.kitPath()); err == nil {
		a.kitApply(b)
	}
	if a.dsp != nil {
		a.dsp.send("CHOPTRK -1")
		a.dsp.send("PTRK -1") // 0.9.28: tracks 9-16 play the pads
	}
	for i := range a.pads.s {
		if !a.pads.s[i].empty() { // 0.11.0: the engine starts empty (1024 slots: no PCLR for each)
			a.padLoad(i)
		}
	}
	a.pads.keySent = [8]int{-1, -1, -1, -1, -1, -1, -1, -1}
	for b := 0; b < 8; b++ {
		a.keySend(b, a.pads.keys[b]-1)
	}
}

// keySend (0.9.52): tell the engine which pad sample track 8+b plays as keys
func (a *app) keySend(b, slot int) {
	if a.dsp == nil || b < 0 || b > 7 || a.pads.keySent[b] == slot+1 {
		return
	}
	a.pads.keySent[b] = slot + 1
	a.dsp.send("PKEYS %d %d", 8+b, slot)
}

func (a *app) kitApply(b []byte) bool {
	var k struct {
		Pads map[string]padSlot `json:"pads"`
		Keys map[string]string  `json:"keys"`
	}
	if json.Unmarshal(b, &k) != nil {
		return false
	}
	a.pads.keys = [8]int{}
	for key, name := range k.Keys { // 0.11.0: "T10" -> "T10 A05" (before: bank "B" -> "B05", now track 10's A05)
		b, i := -1, kitSlot(name)
		if n, err := strconv.Atoi(strings.TrimPrefix(key, "T")); err == nil && strings.HasPrefix(key, "T") && n >= 9 && n <= 16 {
			b = n - 9
		} else if len(key) == 1 && key[0] >= 'A' && key[0] <= 'H' {
			b = int(key[0] - 'A')
		}
		if b >= 0 && i >= 0 && slotTrack(i) == 8+b {
			a.pads.keys[b] = i + 1
		}
	}
	a.pads.keySent = [8]int{-1, -1, -1, -1, -1, -1, -1, -1}
	for i := range a.pads.s {
		a.pads.s[i] = newSlot()
	}
	for key, s := range k.Pads {
		i := kitSlot(key)
		if i < 0 {
			continue
		}
		s.In, s.Out = clamp01(s.In), clamp01(s.Out)
		if s.Out <= s.In {
			s.In, s.Out = 0, 1
		}
		s.Level, s.Pan, s.Trim = math.Max(0, math.Min(2, s.Level)), clamp01(s.Pan), math.Max(0, math.Min(16, s.Trim))
		s.Env.A, s.Env.D, s.Env.S, s.Env.R = clamp01(s.Env.A), clamp01(s.Env.D), clamp01(s.Env.S), clamp01(s.Env.R)
		s.Env.Mode = max(0, min(len(smpMotions)-1, s.Env.Mode))
		a.pads.s[i] = s
	}
	return true
}

// kitSlot (0.11.0): the slot a kit key names: "T10 B05" (track 10, bank B,
// pad 5), or the form before 0.11.0, "B05": bank B was track 10, so it is
// track 10's bank A now (its notes 36-51 play it as they did).
func kitSlot(key string) int {
	key = strings.TrimSpace(key)
	var t, n int
	var b rune
	if c, _ := fmt.Sscanf(key, "T%d %c%d", &t, &b, &n); c == 3 && t >= 9 && t <= 16 && b >= 'A' && b <= 'H' && n >= 1 && n <= 16 {
		return bankSlot(t-1, int(b-'A'), n-1)
	}
	if len(key) == 3 && key[0] >= 'A' && key[0] <= 'H' {
		if n, err := strconv.Atoi(key[1:]); err == nil && n >= 1 && n <= 16 {
			return bankSlot(8+int(key[0]-'A'), 0, n-1)
		}
	}
	return -1
}

func (a *app) kitJSON() []byte {
	k := struct {
		Version string             `json:"version"`
		Pads    map[string]padSlot `json:"pads"`
		Keys    map[string]string  `json:"keys,omitempty"` // 0.9.52: track -> the pad played as keys
	}{appVersion, map[string]padSlot{}, map[string]string{}}
	for b, ks := range a.pads.keys {
		if ks > 0 {
			k.Keys[fmt.Sprintf("T%d", 9+b)] = slotName(ks - 1)
		}
	}
	for i, s := range a.pads.s {
		if !s.empty() {
			k.Pads[slotName(i)] = s
		}
	}
	b, _ := json.MarshalIndent(k, "", "  ")
	return b
}

// padsSave: the kit as it is now (at most every 2 s unless now)
func (a *app) padsSave(now bool) {
	if !a.pads.dirty || (!now && time.Since(a.pads.savedAt) < 2*time.Second) {
		return
	}
	if now { // exit: on the spot, after anything still queued
		cio.Flush(2*time.Second, nil)
		if os.WriteFile(a.kitPath(), a.kitJSON(), 0644) == nil {
			a.pads.dirty, a.pads.savedAt = false, time.Now()
		}
		return
	}
	cio.Write(a.kitPath(), a.kitJSON(), false, nil) // 0.9.30: in the background
	a.pads.dirty, a.pads.savedAt = false, time.Now()
}

func (a *app) padsChanged() {
	a.pads.dirty = true
	a.padsSave(false)
}

// padLoad: send slot i to the engine (its file, then its settings)
func (a *app) padLoad(i int) {
	s := a.pslot(i)
	s.frames, s.err, s.peaks, s.peaksHi = 0, "", nil, nil
	if s.empty() || a.dsp == nil {
		s.loading = false
		if a.dsp != nil {
			a.dsp.send("PCLR %d", i)
		}
		return
	}
	s.loading = true
	a.dsp.send("PLOAD %d %.4f %.4f %s", i, s.Start, s.Len, s.Path)
	a.padSend(i)
}

// padSend: slot i's settings to the engine
func (a *app) padSend(i int) {
	if a.dsp == nil {
		return
	}
	s := a.pslot(i)
	e := s.Env
	trim := s.Trim
	if trim <= 0 {
		trim = 1
	}
	a.dsp.send("PSET %d %.7f %.7f %.1f %.1f %.3f %.1f %d %.2f %.1f %.3f %.3f %d %d %.4f %d %d", i, s.In, s.Out,
		envAms(e.A), envDms(e.D), e.S, envRms(e.R), e.Mode, s.Pitch, s.Fine, s.Level, s.Pan, b2i(s.Rev), s.Group, trim, max(1, s.Poly), s.Role)
	a.padSendFx(i)
}

// padAssign: a part of a WAV onto slot i (from SAMPLE SELECT or a CHOP)
func (a *app) padAssign(i int, path string, start, length float64) {
	s := a.pslot(i)
	keep := *s
	*s = newSlot()
	s.Group = a.padGroupStart() // 0.10.3: a new sound starts in GLOBAL's MUTE GROUP
	if !keep.empty() {          // a pad keeps its sound settings when it gets a new sound
		s.Env, s.Level, s.Pan, s.Pitch, s.Fine, s.Fx, s.Group = keep.Env, keep.Level, keep.Pan, keep.Pitch, keep.Fine, keep.Fx, keep.Group
		s.Poly, s.Role = keep.Poly, keep.Role // 0.16.1
	}
	s.Path, s.Start, s.Len = path, math.Max(0, start), math.Min(padMaxSecs, math.Max(0, length))
	s.Name = strings.ToUpper(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	s.Trim = a.takeTrim(path)
	a.padLoad(i)
	a.padsChanged()
	a.log("PAD_ASSIGN %s %s start=%.3f len=%.3f", slotName(i), path, start, length)
}

// takeTrim (0.15.3): a MIXTAPE take is the mix after MASTER LEVEL and the
// take's own LEVEL; a pad plays at half (kPadGain) and goes through MASTER
// LEVEL again. This puts it back: at the pad's and the track's own LEVEL
// (0.8, as they start) it sounds as it did when it was recorded. Other
// sounds: 0 (none).
func (a *app) takeTrim(path string) float64 {
	if !strings.EqualFold(filepath.Base(filepath.Dir(path)), "MIXTAPE") || a.char == nil {
		return 0
	}
	bus := math.Pow(10, (-24+30*a.char["bus_level"])/20)
	rec := math.Pow(10, (a.mtLevelDb()+mtPads[a.mtPadIdx()])/20)
	return math.Max(0, math.Min(16, 1/(0.8*0.5*bus*rec)))
}

func (a *app) padClear(i int) {
	*a.pslot(i) = newSlot()
	a.padLoad(i)
	a.padsChanged()
}

// padsTick: engine news (loads done, recordings done)
func (a *app) padsTick() {
	a.stampTick() // 0.15.5: RTS cuts, before a take's end uses them
	if a.dsp == nil || !a.pads.inited {
		return
	}
	d := &a.dsp.pads
	d.mu.Lock()
	ev := d.events
	d.events = nil
	d.mu.Unlock()
	for _, l := range ev {
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		i, _ := strconv.Atoi(f[1])
		if i < 0 || i >= padSlots {
			continue
		}
		s := a.pslot(i)
		switch f[0] {
		case "PLOADED":
			s.frames, _ = strconv.Atoi(f[2])
			s.loading = false
			a.log("PAD_LOADED %s frames=%d", slotName(i), s.frames)
		case "PLOADERR":
			s.loading, s.err = false, f[2]
			a.say(fmt.Sprintf("PAD %s: CAN'T LOAD (%s)", slotName(i), strings.ToUpper(f[2])))
			a.log("PAD_LOADERR %s %s", slotName(i), l)
		case "PRECDONE":
			n, _ := strconv.Atoi(f[2])
			if a.in.rtsTake && i == a.pads.recSlot { // 0.10.2: an RTS take: cut it onto the pads
				path := ""
				if len(f) >= 4 {
					path = strings.Join(f[3:], " ")
				}
				a.rtsDone(n, path)
				defer a.paintPads()
				break
			}
			a.pads.recOn = false
			defer a.paintPads()
			if n <= 0 || len(f) < 4 || f[3] == "-" {
				a.say("NOTHING RECORDED")
				break
			}
			path := strings.Join(f[3:], " ")
			keep := *s
			*s = newSlot()
			s.Group = a.padGroupStart() // 0.10.3
			if !keep.empty() {
				s.Env, s.Level, s.Pan, s.Group = keep.Env, keep.Level, keep.Pan, keep.Group
			}
			s.Path, s.Name, s.frames = path, strings.ToUpper(strings.TrimSuffix(filepath.Base(path), ".wav")), n
			a.padSend(i)
			a.padsChanged()
			a.say(fmt.Sprintf("PAD %s: %.1f S RECORDED", slotName(i), float64(n)/48000))
			a.log("PAD_RECORDED %s frames=%d %s", slotName(i), n, path)
		}
		a.dirty = true
	}
	a.padsSave(false)
}

// ---------------------------------------------------------------- WAV reading (for the waves on screen)

type wavHdr struct {
	fmt, ch, bits int
	rate          float64
	dataAt        int64
	frames        int64
}

func readWavHdr(f *os.File) (wavHdr, bool) {
	var h wavHdr
	b := make([]byte, 12)
	if _, err := io.ReadFull(f, b); err != nil || string(b[:4]) != "RIFF" || string(b[8:]) != "WAVE" {
		return h, false
	}
	pos := int64(12)
	for i := 0; i < 64; i++ {
		c := make([]byte, 8)
		if _, err := f.ReadAt(c, pos); err != nil {
			return h, false
		}
		sz := int64(binary.LittleEndian.Uint32(c[4:]))
		switch string(c[:4]) {
		case "fmt ":
			fb := make([]byte, min(sz, 40))
			f.ReadAt(fb, pos+8)
			if len(fb) >= 16 {
				h.fmt = int(binary.LittleEndian.Uint16(fb))
				h.ch = int(binary.LittleEndian.Uint16(fb[2:]))
				h.rate = float64(binary.LittleEndian.Uint32(fb[4:]))
				h.bits = int(binary.LittleEndian.Uint16(fb[14:]))
				if h.fmt == 0xFFFE && len(fb) >= 26 {
					h.fmt = int(binary.LittleEndian.Uint16(fb[24:]))
				}
			}
		case "data":
			h.dataAt = pos + 8
			if h.ch > 0 && h.bits >= 8 {
				h.frames = sz / int64(h.ch*h.bits/8)
				if st, err := f.Stat(); err == nil {
					h.frames = min(h.frames, (st.Size()-h.dataAt)/int64(h.ch*h.bits/8))
				}
			}
			ok := h.ch > 0 && h.rate > 0 && (h.fmt == 1 || h.fmt == 3) && (h.bits == 8 || h.bits == 16 || h.bits == 24 || h.bits == 32)
			return h, ok
		}
		pos += 8 + sz + sz&1
	}
	return h, false
}

// mono sample at byte offset (the channels averaged)
func (h wavHdr) sample(b []byte, i int) float64 {
	bps := h.bits / 8
	v := 0.0
	for c := 0; c < h.ch && c < 2; c++ {
		q := b[(i*h.ch+c)*bps:]
		switch {
		case h.fmt == 3 && h.bits == 32:
			v += float64(math.Float32frombits(binary.LittleEndian.Uint32(q)))
		case h.bits == 8:
			v += (float64(q[0]) - 128) / 128
		case h.bits == 16:
			v += float64(int16(binary.LittleEndian.Uint16(q))) / 32768
		case h.bits == 24:
			v += float64(int32(uint32(q[0])<<8|uint32(q[1])<<16|uint32(q[2])<<24)) / 2147483648
		default:
			v += float64(int32(binary.LittleEndian.Uint32(q))) / 2147483648
		}
	}
	return v / float64(min(h.ch, 2))
}

var wavCache = struct {
	sync.Mutex
	m map[string][]float64
}{m: map[string][]float64{}}

// wavPeaks: cols abs peaks (0..1) over [start, start+length] seconds of a
// WAV (length 0 = to the end). Long stretches are sampled, not read whole.
func wavPeaks(path string, start, length float64, cols int) ([]float64, float64) {
	key := fmt.Sprintf("%s|%.4f|%.4f|%d", path, start, length, cols)
	f, err := os.Open(path)
	if err != nil {
		return nil, 0
	}
	defer f.Close()
	h, ok := readWavHdr(f)
	if !ok || h.frames <= 0 {
		return nil, 0
	}
	total := float64(h.frames) / h.rate
	wavCache.Lock()
	if p, ok := wavCache.m[key]; ok {
		wavCache.Unlock()
		return p, total
	}
	wavCache.Unlock()
	a0 := int64(math.Max(0, start) * h.rate)
	n := h.frames - a0
	if length > 0 {
		n = min(n, int64(length*h.rate))
	}
	if n <= 0 {
		return nil, total
	}
	fb := int64(h.ch * h.bits / 8)
	out := make([]float64, cols)
	per := n / int64(cols)
	read := min(max(per, 1), 2048) // frames read per column
	buf := make([]byte, read*fb)
	pk := 0.0
	for c := 0; c < cols; c++ {
		at := a0 + int64(c)*n/int64(cols)
		got, _ := f.ReadAt(buf, h.dataAt+at*fb)
		m := 0.0
		for i := 0; i < got/int(fb); i++ {
			m = math.Max(m, math.Abs(h.sample(buf, i)))
		}
		out[c] = m
		pk = math.Max(pk, m)
	}
	if pk > 0 {
		for c := range out {
			out[c] = math.Min(1, out[c]/pk)
		}
	}
	wavCache.Lock()
	if len(wavCache.m) > 256 {
		wavCache.m = map[string][]float64{}
	}
	wavCache.m[key] = out
	wavCache.Unlock()
	return out, total
}

// wavZero: the nearest point to t (seconds) where the sound crosses zero
func wavZero(path string, t float64) float64 {
	f, err := os.Open(path)
	if err != nil {
		return t
	}
	defer f.Close()
	h, ok := readWavHdr(f)
	if !ok {
		return t
	}
	const win = 2400 // 50 ms each side
	c := int64(t * h.rate)
	a0 := max(0, c-win)
	fb := int64(h.ch * h.bits / 8)
	buf := make([]byte, 2*win*fb)
	got, _ := f.ReadAt(buf, h.dataAt+a0*fb)
	nfr := got / int(fb)
	best, bd := c, int64(1<<40)
	prev := 0.0
	for i := 0; i < nfr; i++ {
		v := h.sample(buf, i)
		if i > 0 && (prev <= 0) != (v <= 0) {
			p := a0 + int64(i)
			if d := abs64(p - c); d < bd {
				best, bd = p, d
			}
		}
		prev = v
	}
	return float64(best) / h.rate
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// padPeaks: slot i's wave (what was taken), cached on the slot
func (a *app) padPeaks(i int) []float64 {
	s := a.pslot(i)
	if s.empty() {
		return nil
	}
	if s.peaks == nil { // 0.9.30: read in the background, drawn when it arrives
		s.peaks = cio.Peaks(s.Path, s.Start, s.Len, 1024)
	}
	return s.peaks
}

// padHiCols (0.13.3): peaks kept per pad for zooming: about one per 1.2 ms
// of a 20 s pad, so the ENV view stays smooth while it zooms, with no wait
const padHiCols = 16384

func (a *app) padPeaksHi(i int) []float64 {
	s := a.pslot(i)
	if s.empty() {
		return nil
	}
	if s.peaksHi == nil {
		s.peaksHi = cio.Peaks(s.Path, s.Start, s.Len, padHiCols)
	}
	return s.peaksHi
}

// peakWindow (0.13.3): cols values from peaks p between f0 and f1 (0..1 of p).
// A column wider than a peak takes the loudest peak it covers (nothing is lost
// between pixels); narrower ones are eased between neighbours, never stepped.
// Also gives the loudest value in the window.
func peakWindow(p []float64, f0, f1 float64, cols int) ([]float64, float64) {
	n := len(p)
	if n < 2 || cols < 2 || f1 <= f0 {
		return nil, 0
	}
	at := func(x float64) float64 { // smooth (cosine) between neighbours
		x = math.Max(0, math.Min(float64(n-1), x))
		j := min(int(x), n-2)
		f := x - float64(j)
		f = (1 - math.Cos(f*math.Pi)) / 2
		return p[j] + (p[j+1]-p[j])*f
	}
	out, top := make([]float64, cols), 0.0
	span := (f1 - f0) * float64(n-1)
	per := span / float64(cols)
	for k := range out {
		x0 := f0*float64(n-1) + span*float64(k)/float64(cols)
		v := 0.0
		if per >= 1 {
			for j := int(x0); j < int(x0+per+0.5) && j < n; j++ {
				v = math.Max(v, p[max(j, 0)])
			}
		} else {
			v = at(x0 + per/2)
		}
		out[k] = v
		top = math.Max(top, v)
	}
	return out, top
}

// padTaken: seconds taken from the file (what the pad holds)
func (a *app) padTaken(i int) float64 {
	s := a.pslot(i)
	if s.frames > 0 {
		return float64(s.frames) / 48000
	}
	if s.Len > 0 {
		return s.Len
	}
	if t, _ := cio.Seconds(s.Path); t > 0 { // 0.9.30: from the cache
		return math.Min(padMaxSecs, t-s.Start)
	}
	return 0
}

// groupName: a MUTE GROUP for the screen (0.9.43)
// 0.16.1 VOICES and a MUTE GROUP pad's role
var padVoices = []int{1, 2, 4, 8}
var roleNames = []string{"BOTH", "MASTER", "RECEIVE"}
var roleHint = []string{"CUTS THE OTHERS, THEY CUT IT", "CUTS THE OTHERS, NOTHING CUTS IT", "THE OTHERS CUT IT, IT CUTS NONE"}

func voicesName(n int) string {
	if n <= 1 {
		return "MONO"
	}
	return fmt.Sprintf("POLY %d", n)
}

func groupName(g int) string {
	if g <= 0 {
		return "OFF"
	}
	return fmt.Sprint(g)
}

// padCut (0.11.3): one slice point of a pad's sound (RTS on a pad)
type padSource struct {
	Start float64 `json:"start"`
	Len   float64 `json:"len"`
	In    float64 `json:"in"`
	Out   float64 `json:"out"`
}

type padCut struct {
	T    float64 `json:"t"`    // seconds into the played part (IN .. OUT)
	Slot int     `json:"slot"` // the pad it is on (-1: none)
}
