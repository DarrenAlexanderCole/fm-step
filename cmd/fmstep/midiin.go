package main

// midiin.go (0.13.0): MIDI IN. Keyboards, pad controllers and anything else
// that sends MIDI play FM-STEP:
//   - through the MPC's MIDI IN jack (3.5 mm TRS type A: a TRS-to-DIN
//     adapter takes any 5-pin MIDI keyboard or a USB-MIDI host box), or
//   - over the USB-C cable from a computer or iPad ("MIDI Gadget"), so a
//     controller plugged into the computer can be routed to FM-STEP.
// New ports are found while FM-STEP runs (plug and play).
//
// Notes, any channel, play the track you're on: an instrument plays the note
// itself (a keyboard plays real pitches), a sample track plays its pads, C1
// (note 36) = pad 1 of the bank shown, upward across the banks (the MPC's
// layout). Recording, NOTE values for STEPS and the hit display work as from
// the pads.
//
// MIDI LEARN (GLOBAL › MIDI IN, PUSH): move a knob / fader / button on the
// controller, then turn K1, K2 or K3, or press PLAY, STOP, REC or SAMPLE
// RECORD, and it is linked. Learned knobs act as that knob of whatever page
// is up. Links are kept in midi.json. SHIFT + PUSH forgets them all.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/panel"
	"fmstep/internal/seq"
)

type midiEv struct {
	port string
	b    [3]byte
}

type midiLink struct {
	Src    string `json:"src"`    // "cc 1 74" (channel 1, CC 74) or "note 10 36"
	Target string `json:"target"` // "K1".."K3", "PLAY", "STOP", "REC", "SAMPLE REC"
}

type midiIn struct {
	mu      sync.Mutex
	open    map[string]string // dev path -> port name
	ev      chan midiEv
	held    map[byte]int    // external note -> the note it played
	seen    map[string]bool // 0.13.2: ports whose first note is logged
	last    time.Time       // last note in (the screen's MIDI dot)
	lastSrc string
	ports   []string
	// MIDI LEARN
	learn    bool
	learnSrc string
	links    []midiLink
	extCC    map[string]int // learned CC: its last value
	path     string
}

func newMidiIn(user string) *midiIn {
	m := &midiIn{open: map[string]string{}, ev: make(chan midiEv, 512), held: map[byte]int{}, seen: map[string]bool{}, extCC: map[string]int{}, path: filepath.Join(user, "midi.json")}
	if b, err := os.ReadFile(m.path); err == nil {
		json.Unmarshal(b, &m.links)
	}
	return m
}

func (m *midiIn) save() {
	b, _ := json.MarshalIndent(m.links, "", "  ")
	cio.Write(m.path, b, false, nil)
}

// scan: open MIDI ports that appeared (not the MPC's own panel)
func (m *midiIn) scan(logf func(string, ...any)) {
	devs, _ := filepath.Glob("/dev/snd/midiC*D*")
	for _, d := range devs {
		m.mu.Lock()
		_, have := m.open[d]
		m.mu.Unlock()
		if have {
			continue
		}
		f, err := os.OpenFile(d, os.O_RDONLY|syscall.O_NONBLOCK, 0) // a busy port must not hang the open
		if err != nil {
			continue
		}
		syscall.SetNonblock(int(f.Fd()), false) // then the reader waits for bytes
		name := panel.RawmidiName(f)
		if name == "" { // 0.13.2: the ioctl gave nothing: the card's own name
			name = alsaCardName(d)
		}
		if strings.Contains(name, "Control Surface") || strings.Contains(name, "Surface") {
			f.Close()
			m.mu.Lock()
			m.open[d] = name // never ours
			m.mu.Unlock()
			continue
		}
		m.mu.Lock()
		m.open[d] = name
		m.ports = append(m.ports, name)
		sort.Strings(m.ports)
		m.mu.Unlock()
		logf("MIDI_IN_PORT %s %q", d, name)
		go m.read(d, name, f, logf)
	}
}

func (m *midiIn) read(dev, name string, f *os.File, logf func(string, ...any)) {
	defer func() {
		f.Close()
		m.mu.Lock()
		delete(m.open, dev)
		for i, p := range m.ports {
			if p == name {
				m.ports = append(m.ports[:i], m.ports[i+1:]...)
				break
			}
		}
		m.mu.Unlock()
		logf("MIDI_IN_GONE %s %q", dev, name)
	}()
	buf := make([]byte, 256)
	var st byte
	var d [2]byte
	n := 0
	sysex := false
	for {
		k, err := f.Read(buf)
		if err != nil || k == 0 {
			return
		}
		for _, b := range buf[:k] {
			switch {
			case b >= 0xF8: // clock and friends: not yet
				continue
			case b == 0xF0:
				sysex = true
				continue
			case b == 0xF7:
				sysex = false
				continue
			case b&0x80 != 0:
				sysex = false
				if b >= 0xF0 {
					st = 0
					continue
				}
				st, n = b, 0
				continue
			}
			if sysex || st == 0 {
				continue
			}
			d[n] = b
			n++
			need := 2
			if t := st & 0xF0; t == 0xC0 || t == 0xD0 {
				need = 1
			}
			if n < need {
				continue
			}
			if need == 1 {
				d[1] = 0
			}
			n = 0 // running status: the next bytes reuse st
			select {
			case m.ev <- midiEv{port: name, b: [3]byte{st, d[0], d[1]}}:
			default: // the app is busy: drop rather than block
			}
		}
	}
}

// midiTick: every frame, in the app's loop
func (a *app) midiTick() {
	if a.mi == nil {
		return
	}
	if time.Since(a.miScan) > 2*time.Second {
		a.miScan = time.Now()
		go a.mi.scan(a.log)
	}
	for i := 0; i < 256; i++ {
		select {
		case e := <-a.mi.ev:
			a.onExtMidi(e)
		default:
			return
		}
	}
}

func (a *app) onExtMidi(e midiEv) {
	m := a.mi
	m.lastSrc = e.port
	st, d1, d2 := e.b[0], e.b[1], e.b[2]
	ch := int(st&0x0F) + 1
	kind := st & 0xF0
	if kind == 0x90 && d2 == 0 {
		kind = 0x80
	}
	src := ""
	switch kind {
	case 0xB0:
		src = fmt.Sprintf("cc %d %d", ch, d1)
	case 0x90, 0x80:
		src = fmt.Sprintf("note %d %d", ch, d1)
	}
	a.histPoke()
	// MIDI LEARN: the first thing moved is the source
	if m.learn && m.learnSrc == "" && src != "" && (kind == 0xB0 || kind == 0x90) {
		m.learnSrc = src
		m.extCC[src] = int(d2)
		a.say(strings.ToUpper(src) + "  ·  NOW TURN K1, K2 OR K3, OR PRESS PLAY / STOP / REC")
		a.dirty = true
		return
	}
	if src != "" {
		if t := m.target(src); t != "" {
			a.midiLinked(t, src, kind, int(d2))
			return
		}
	}
	switch kind {
	case 0x90:
		a.extNote(d1, d2, true)
	case 0x80:
		a.extNote(d1, 0, false)
	}
}

func (m *midiIn) target(src string) string {
	for _, l := range m.links {
		if l.Src == src {
			return l.Target
		}
	}
	return ""
}

// midiLinked: a learned control moved
func (a *app) midiLinked(t, src string, kind byte, v int) {
	m := a.mi
	switch t {
	case "K1", "K2", "K3":
		if kind != 0xB0 {
			return
		}
		k := int(t[1] - '1')
		prev, ok := m.extCC[src]
		m.extCC[src] = v
		if !ok || prev == v {
			return
		}
		// the learned control is a second hand on knob k: its own position
		cc := controls.CCK1 + k
		hw, hwKnown := a.lastCC[cc], a.ccKnown[cc]
		if a.knobSrc[k] != src {
			a.kp[k].picked = false
			a.knobSrc[k] = src
		}
		a.lastCC[cc], a.ccKnown[cc] = prev, true
		a.extKnob = true
		a.onKnob(k, v)
		a.extKnob = false
		a.lastCC[cc], a.ccKnown[cc] = hw, hwKnown
	default:
		down := (kind == 0x90 && v > 0) || (kind == 0xB0 && v >= 64)
		prev := m.extCC[src] >= 64
		if kind == 0xB0 {
			m.extCC[src] = v
			if down == prev {
				return
			}
		}
		btn := map[string]byte{"PLAY": controls.BtnPlay, "STOP": controls.BtnStop, "REC": controls.BtnSeqRecord, "SAMPLE REC": controls.BtnSampleRecord}[t]
		if btn != 0 {
			a.onButton(btn, down)
		}
	}
}

// midiLearnBind: during MIDI LEARN, a knob turned or a button pressed takes
// the source moved last. True when it was used.
func (a *app) midiLearnBind(target string) bool {
	m := a.mi
	if m == nil || !m.learn || m.learnSrc == "" {
		return false
	}
	var keep []midiLink
	for _, l := range m.links {
		if l.Src != m.learnSrc && l.Target != target {
			keep = append(keep, l)
		}
	}
	m.links = append(keep, midiLink{Src: m.learnSrc, Target: target})
	m.save()
	a.log("MIDI_LEARN %s -> %s", m.learnSrc, target)
	a.say(strings.ToUpper(m.learnSrc) + "  →  " + target + "  ·  LEARNED  ·  MOVE THE NEXT ONE, OR PUSH TO FINISH")
	m.learnSrc = ""
	a.dirty = true
	return true
}

// midiLearnToggle: GLOBAL › MIDI IN, PUSH (SHIFT + PUSH: forget every link)
func (a *app) midiLearnToggle() {
	m := a.mi
	if m == nil {
		return
	}
	if a.shift {
		a.util.shiftUsed = true
		n := len(m.links)
		m.links, m.learn, m.learnSrc = nil, false, ""
		m.save()
		a.log("MIDI_LEARN_CLEARED %d", n)
		a.say(fmt.Sprintf("MIDI LEARN: %d LINKS FORGOTTEN", n))
		return
	}
	m.learn, m.learnSrc = !m.learn, ""
	if m.learn {
		a.say("MIDI LEARN  ·  MOVE A KNOB, FADER OR BUTTON ON YOUR CONTROLLER")
	} else {
		a.say(fmt.Sprintf("MIDI LEARN DONE  ·  %d LINKS", len(m.links)))
	}
	a.dirty = true
}

// extNote: a note from outside plays the track you're on
func (a *app) extNote(n, vel byte, on bool) {
	m := a.mi
	if !on {
		if note, ok := m.held[n]; ok {
			if a.sq.recArm && a.sq.playing {
				a.dsp.send("r %d", note)
			} else {
				a.dsp.send("O %d", note)
			}
			delete(m.held, n)
		}
		return
	}
	t := a.proj.Track
	note := int(n)
	if seq.IsSample(t) { // C1 (36) = pad 1 of the bank shown, upward across the banks
		idx := int(n) - 36 + 16*a.trackBank(t)
		if idx < 0 || idx >= 128 {
			return
		}
		note = padNote(bankSlot(t, idx/16, idx%16))
	}
	if old, ok := m.held[n]; ok { // a repeat without its note off
		a.dsp.send("O %d", old)
	}
	v := float64(vel) / 127
	if a.sq.recArm && a.sq.playing {
		a.dsp.send("R %d %.3f", note, v)
	} else {
		a.dsp.send("N %d %.3f", note, v)
	}
	if a.sq.playing && a.sq.posPat >= 0 {
		a.addHit(t, note, v, a.sq.posStep, a.proj.Pat[a.sq.posPat].Len)
	} else {
		a.addHit(t, note, v, int(time.Since(appStart).Seconds()*8)%16, 16)
	}
	m.held[n] = note
	if m.lastSrc != "" && !m.seen[m.lastSrc] { // 0.13.2: the first note from each port, in the log
		m.seen[m.lastSrc] = true
		a.log("MIDI_IN_FIRST port=%q note=%d vel=%d track=%d", m.lastSrc, n, vel, t+1)
	}
	m.last = time.Now()
	a.played++
	a.proj.Tracks[t].Note = note
	a.dirty = true
}

// midiPortsLine: for the GLOBAL hint
func (a *app) midiPortsLine() string {
	if a.mi == nil {
		return ""
	}
	a.mi.mu.Lock()
	defer a.mi.mu.Unlock()
	if len(a.mi.ports) == 0 {
		return "NOTHING PLUGGED IN"
	}
	return strings.ToUpper(strings.Join(a.mi.ports, " · "))
}

// alsaCardName (0.13.2): "/dev/snd/midiC4D0" -> the card's name from
// /proc/asound/cards, e.g. "MIDI Gadget - f_midi"
func alsaCardName(dev string) string {
	var c, d int
	if _, err := fmt.Sscanf(filepath.Base(dev), "midiC%dD%d", &c, &d); err != nil {
		return filepath.Base(dev)
	}
	b, _ := os.ReadFile("/proc/asound/cards")
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) > 1 && f[0] == fmt.Sprint(c) {
			if i := strings.Index(l, "]: "); i >= 0 {
				return strings.TrimSpace(l[i+3:])
			}
		}
	}
	return filepath.Base(dev)
}
