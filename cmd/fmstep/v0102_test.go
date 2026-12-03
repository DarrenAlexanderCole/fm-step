package main

// 0.10.2: RTS realtime slicing on SAMPLE IN, and the sampler moving the
// selected track onto a sample track.

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

func TestRtsCuts(t *testing.T) {
	marks := []rtsMark{{0, 0}, {1.0, 3}, {2.5, 5}, {3.0, 3}, {3.004, 7}}
	c := rtsCuts(marks, 4)
	want := map[int][2]float64{0: {0, 1}, 5: {2.5, 0.5}, 3: {3.0, 0.004}, 7: {3.004, 0.996}}
	// pad 3 was hit twice: it keeps its last piece, but that one is under 10 ms, so it is skipped
	// and pad 3 keeps the first (1.0 .. 2.5)
	want[3] = [2]float64{1.0, 1.5}
	if len(c) != len(want) {
		t.Fatalf("cuts %v", c)
	}
	for s, w := range want {
		g, ok := c[s]
		if !ok || math.Abs(g[0]-w[0]) > 1e-9 || math.Abs(g[1]-w[1]) > 1e-9 {
			t.Fatalf("slot %d: got %v want %v (all %v)", s, g, w, c)
		}
	}
}

// writeRtsWav: n frames of a 48 kHz stereo saw, for the cuts to land in
func writeRtsWav(t *testing.T, path string, n int) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	u32 := func(v uint32) { binary.Write(f, binary.LittleEndian, v) }
	u16 := func(v uint16) { binary.Write(f, binary.LittleEndian, v) }
	f.Write([]byte("RIFF"))
	u32(36 + uint32(n)*4)
	f.Write([]byte("WAVEfmt "))
	u32(16)
	u16(1)
	u16(2)
	u32(48000)
	u32(48000 * 4)
	u16(4)
	u16(16)
	f.Write([]byte("data"))
	u32(uint32(n) * 4)
	for i := 0; i < n; i++ {
		v := int16(math.Sin(float64(i)*2*math.Pi*110/48000) * 12000)
		u16(uint16(v))
		u16(uint16(v))
	}
}

func TestRtsTakeOntoPads(t *testing.T) {
	a, w := chopApp(t)
	a.char["rts_snap"] = 0 // 0.11.1: exact tap times here (SNAP has its own test)
	if !seq.IsSample(a.proj.Track) || a.proj.Track != 8+a.pads.bank {
		t.Fatalf("the sampler should select the sample track: track %d bank %d", a.proj.Track, a.pads.bank)
	}
	a.smpEnter(smpRecIn)
	a.onButton(controls.BtnScreenLeft, true)
	if !a.in.rts || a.in.rtsTake {
		t.Fatalf("RTS armed: rts %t take %t", a.in.rts, a.in.rtsTake)
	}
	feedSampleIn(a, 0.4)
	shotPNG(t, a, "v0102-rts-armed")
	w.Reset()
	a.onPad(0, 100, true) // the first tap starts the take
	if !a.in.rtsTake || !a.pads.recOn || !sentHas(w, fmt.Sprintf("PREC %d 0 0", a.slotIdx(0))) {
		t.Fatalf("take: %t %q", a.in.rtsTake, w.String())
	}
	// two more taps on this bank, one on the next bank of the same track (0.11.0: PAD BANK keeps the take going)
	a.pads.recStart = time.Now().Add(-1 * time.Second)
	a.onPad(3, 100, true)
	a.pads.recStart = time.Now().Add(-2 * time.Second)
	a.onPad(5, 100, true)
	bank0, trk0 := a.pads.bank, a.proj.Track
	a.onButton(controls.BtnPadBank, true)
	if a.smp.view != smpRecIn || a.pads.bank != (bank0+1)%8 || a.proj.Track != trk0 || a.sampleTrack() != trk0 || !a.in.rtsTake {
		t.Fatalf("pad bank in RTS: view %d bank %d track %d take %t", a.smp.view, a.pads.bank, a.proj.Track, a.in.rtsTake)
	}
	a.pads.recStart = time.Now().Add(-3 * time.Second)
	a.onPad(0, 100, true)
	if len(a.in.rtsMarks) != 4 {
		t.Fatalf("marks %v", a.in.rtsMarks)
	}
	feedSampleIn(a, 0.5)
	shotPNG(t, a, "v0102-rts-take")
	w.Reset()
	a.onButton(controls.BtnScreenLeft, true) // done
	if !a.pads.recStop || !sentHas(w, "PRECSTOP ") {
		t.Fatalf("stop %q", w.String())
	}
	// the engine writes the file and answers
	path := filepath.Join(t.TempDir(), "RTS 001.wav")
	n := 4 * 48000
	writeRtsWav(t, path, n)
	a.dsp.pads.mu.Lock()
	a.dsp.pads.events = append(a.dsp.pads.events, fmt.Sprintf("PRECDONE %d %d %s", a.pads.recSlot, n, path))
	a.dsp.pads.mu.Unlock()
	a.padsTick()
	if a.in.rts || a.in.rtsTake || a.pads.recOn {
		t.Fatalf("after: rts %t take %t rec %t", a.in.rts, a.in.rtsTake, a.pads.recOn)
	}
	b0 := bank0 * 16
	b1 := ((bank0 + 1) % 8) * 16
	for _, c := range []struct {
		slot       int
		start, len float64
	}{{b0 + 0, 0, 1}, {b0 + 3, 1, 1}, {b0 + 5, 2, 1}, {b1 + 0, 3, 1}} {
		s := a.pslot(c.slot)
		if s.Path != path || math.Abs(s.Start-c.start) > 0.02 || math.Abs(s.Start+s.Len-(c.start+c.len)) > 0.02 {
			t.Fatalf("%s: path %q start %.3f len %.3f, want %.1f +%.1f", slotName(c.slot), s.Path, s.Start, s.Len, c.start, c.len)
		}
	}
	a.draw()
}

// CHOP on a synth track: the sampler opens on the bank's sample track
func TestChopMovesToSampleTrack(t *testing.T) {
	a := newTestApp(t)
	w := &capWC{}
	a.dsp.in = w
	a.setMode(modePlay)
	a.padsInit()
	a.selectTrack(2)
	a.setSampleTrack(11) // the sample track last used
	a.onButton(controls.BtnChop, true)
	a.onButton(controls.BtnChop, false)
	if !a.sampOn() || a.proj.Track != 11 {
		t.Fatalf("CHOP from track 3: sampler %t track %d", a.sampOn(), a.proj.Track+1)
	}
	a.onButton(controls.BtnPadBank, true) // the banks view
	a.onButton(controls.BtnPadBank, true) // the next bank: 0.11.0: the track stays (its own banks A-H)
	if a.pads.bank != 1 || a.proj.Track != 11 || a.pslot(a.slotIdx(0)) != &a.pads.s[trackSlot(11, 16)] {
		t.Fatalf("bank %d track %d", a.pads.bank, a.proj.Track+1)
	}
}

// 0.10.3: a second RTS take starts (recStop stayed set after the first)
func TestRtsSecondTake(t *testing.T) {
	a, w := chopApp(t)
	a.smpEnter(smpRecIn)
	for take := 1; take <= 2; take++ {
		a.onButton(controls.BtnScreenLeft, true)
		w.Reset()
		a.onPad(0, 100, true)
		if !a.in.rtsTake || !sentHas(w, "PREC ") {
			t.Fatalf("take %d did not start: %q", take, w.String())
		}
		a.pads.recStart = time.Now().Add(-time.Second)
		a.onPad(1, 100, true)
		a.onButton(controls.BtnScreenLeft, true)
		path := filepath.Join(t.TempDir(), fmt.Sprintf("RTS %03d.wav", take))
		writeRtsWav(t, path, 2*48000)
		a.dsp.pads.mu.Lock()
		a.dsp.pads.events = append(a.dsp.pads.events, fmt.Sprintf("PRECDONE %d %d %s", a.pads.recSlot, 2*48000, path))
		a.dsp.pads.mu.Unlock()
		a.padsTick()
		if a.pslot(a.slotIdx(1)).Path != path {
			t.Fatalf("take %d: pad 2 has %q", take, a.pslot(a.slotIdx(1)).Path)
		}
	}
}

// 0.10.3: GLOBAL MUTE GROUPS: new sounds start in the group; PUSH moves the pads
func TestMuteGroupStartAndMove(t *testing.T) {
	a, _ := chopApp(t)
	if a.padGroupStart() != 1 {
		t.Fatalf("default start %d", a.padGroupStart())
	}
	path := filepath.Join(t.TempDir(), "x.wav")
	writeRtsWav(t, path, 48000)
	a.padClear(a.slotIdx(9))
	a.padAssign(a.slotIdx(9), path, 0, 1)
	if g := a.pslot(a.slotIdx(9)).Group; g != 1 {
		t.Fatalf("new sound group %d", g)
	}
	a.char["pad_group_start"] = 3
	a.smpLeave()
	a.setMode(modeRack)
	a.ui.rackFace, a.ui.globSlot = 1, rowMuteGroups
	a.rackPush()
	for p := 0; p < 16; p++ {
		if s := a.pslot(a.slotIdx(p)); !s.empty() && s.Group != 3 {
			t.Fatalf("pad %d group %d", p+1, s.Group)
		}
	}
	other := ((a.pads.bank + 1) % 8) * 16
	a.padAssign(other, path, 0, 1)
	a.pslot(other).Group = 0
	a.char["pad_group_scope"] = 1
	a.rackPush()
	if a.pslot(other).Group != 3 {
		t.Fatalf("all tracks: %d", a.pslot(other).Group)
	}
	shotPNG(t, a, "v0103-global-mutegroups")
}
