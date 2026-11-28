package main

// ioroute.go (0.9.31): the speaker follows the jacks, and SAMPLE IN picks the
// analog input.
//
// The 0.9.30 OUTPUT CHECK logs showed the MPC's codec card ("I2S") reports
// "Headphones Jack" and "Line Out Jack" and has a "Builtin Speaker Switch".
// The stock software flips that switch; FM-STEP stops it, so FM-STEP does it:
// the speaker plays only when nothing is in the headphones or the rear outs.
// The same card has "TRS Switch" and "Builtin Microphone Switch", which pick
// the converter's input (rear 1/4" inputs or the built-in mic).

import (
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const ctlElemWrite = 0xC4C85513 // SNDRV_CTL_IOCTL_ELEM_WRITE, snd_ctl_elem_value 1224 bytes

// codecCtl: the codec card's control device and its controls by name.
type codecCtl struct {
	mu   sync.Mutex
	f    *os.File
	ctls map[string]mixCtl
	orig map[string]string // values found at start (restored at exit)
}

var codec codecCtl

// cardIndex finds a card number in /proc/asound/cards by its short name.
func cardIndex(name string) int {
	b, err := os.ReadFile("/proc/asound/cards")
	if err != nil {
		return -1
	}
	for _, l := range strings.Split(string(b), "\n") {
		if i := strings.Index(l, "["); i > 0 && strings.Contains(l, "["+name) {
			if n, err := strconv.Atoi(strings.TrimSpace(l[:i])); err == nil {
				return n
			}
		}
	}
	return -1
}

func (c *codecCtl) open() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.f != nil {
		return nil
	}
	n := cardIndex("I2S")
	if n < 0 {
		return fmt.Errorf("no I2S card")
	}
	f, err := os.OpenFile(fmt.Sprintf("/dev/snd/controlC%d", n), os.O_RDWR, 0)
	if err != nil {
		return err
	}
	list, err := mixList(f)
	if err != nil {
		f.Close()
		return err
	}
	c.f, c.ctls, c.orig = f, map[string]mixCtl{}, map[string]string{}
	for _, m := range list {
		c.ctls[m.name] = m
		c.orig[m.name] = mixRead(f, m)
	}
	return nil
}

// get: a boolean control's first value (ok false when missing).
func (c *codecCtl) get(name string) (on, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, found := c.ctls[name]
	if c.f == nil || !found {
		return false, false
	}
	v := mixRead(c.f, m)
	if v == "" || v == "?" {
		return false, false
	}
	return strings.HasPrefix(v, "on"), true
}

// set: a boolean control, every channel.
func (c *codecCtl) set(name string, on bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, found := c.ctls[name]
	if c.f == nil || !found {
		return fmt.Errorf("no control %q", name)
	}
	if m.typ != 1 {
		return fmt.Errorf("%q is not a switch", name)
	}
	v := make([]byte, 1224)
	binary.LittleEndian.PutUint32(v[0:], m.numid)
	for i := 0; i < int(max(1, min(m.count, 8))); i++ {
		if on {
			binary.LittleEndian.PutUint64(v[72+8*i:], 1)
		}
	}
	return ioctlBuf(c.f.Fd(), ctlElemWrite, v)
}

// restore puts back the input switches found at start (the stock software
// expects its own settings after Exit to Stock). The speaker switch is left
// as the jacks say.
func (c *codecCtl) restore(logf func(string, ...any)) {
	for _, n := range []string{"TRS Switch", "Builtin Microphone Switch"} {
		c.mu.Lock()
		was, ok := c.orig[n]
		c.mu.Unlock()
		if ok && (was == "on" || was == "off") {
			if err := c.set(n, was == "on"); err != nil {
				logf("IO_RESTORE_FAILED %q %v", n, err)
			}
		}
	}
}

// speakerRoute (goroutine): speaker on only when neither jack is in.
func speakerRoute(logf func(string, ...any)) {
	if err := codec.open(); err != nil {
		logf("IO_SPEAKER_OFFLINE %v", err)
		return
	}
	last := ""
	failed := false
	for {
		hp, okH := codec.get("Headphones Jack")
		lo, okL := codec.get("Line Out Jack")
		spk, okS := codec.get("Builtin Speaker Switch")
		if okH && okL && okS {
			want := !hp && !lo
			state := fmt.Sprintf("hp=%t out=%t", hp, lo)
			if spk != want {
				if err := codec.set("Builtin Speaker Switch", want); err != nil {
					if !failed {
						logf("IO_SPEAKER_SET_FAILED %v", err)
						failed = true
					}
				} else {
					logf("IO_SPEAKER %s (%s)", map[bool]string{true: "on", false: "off"}[want], state)
					failed = false
				}
			} else if state != last && last == "" {
				logf("IO_SPEAKER %s (%s, already)", map[bool]string{true: "on", false: "off"}[spk], state)
			}
			last = state
		}
		time.Sleep(150 * time.Millisecond)
	}
}

// inputSwitch: SAMPLE IN's REAR or MIC on the codec (other sources leave it).
func inputSwitch(src int, logf func(string, ...any)) {
	if src != inRear && src != inMic {
		return
	}
	if err := codec.open(); err != nil {
		logf("IO_INPUT_SWITCH_FAILED %v", err)
		return
	}
	mic := src == inMic
	// 0.9.34: flip a switch only when it is not already where we want it (each
	// write clicked the converter: the pop on opening SAMPLE IN)
	trs, ok1 := codec.get("TRS Switch")
	bm, ok2 := codec.get("Builtin Microphone Switch")
	if ok1 && ok2 && trs == !mic && bm == mic {
		return
	}
	var e1, e2 error
	if !ok1 || trs != !mic {
		e1 = codec.set("TRS Switch", !mic)
	}
	if !ok2 || bm != mic {
		e2 = codec.set("Builtin Microphone Switch", mic)
	}
	if e1 != nil || e2 != nil {
		logf("IO_INPUT_SWITCH_FAILED trs=%v mic=%v", e1, e2)
		return
	}
	logf("IO_INPUT_SWITCH %s", map[bool]string{true: "MIC", false: "REAR"}[mic])
}
