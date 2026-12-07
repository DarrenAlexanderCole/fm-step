package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

func feed(a *app, b ...byte) {
	a.onExtMidi(midiEv{port: "External MIDI", b: [3]byte{b[0], b[1], b[2]}})
}

// 0.13.0: notes from a keyboard play the track you're on; a sample track's
// pads from C1; MIDI LEARN links a controller knob to K1 and a button to PLAY
func TestMidiIn(t *testing.T) {
	t.Setenv("FMSTEP_SD", t.TempDir())
	a := newTestApp(t)
	var buf bytes.Buffer
	a.dsp = &dsp{in: nopWC{&buf}}
	a.mi = newMidiIn(t.TempDir())
	// an instrument: the note itself
	a.proj.Track = 0
	feed(a, 0x90, 60, 100)
	feed(a, 0x80, 60, 0)
	if !strings.Contains(buf.String(), "N 60 0.787") || !strings.Contains(buf.String(), "O 60") || a.proj.Tracks[0].Note != 60 {
		t.Fatalf("instrument:\n%s", buf.String())
	}
	// a sample track: C1 = pad 1, D1 = pad 3 (channel 10, note-on velocity 0 = off)
	buf.Reset()
	a.proj.Track = 8
	feed(a, 0x99, 38, 90)
	feed(a, 0x99, 38, 0)
	want := padNote(bankSlot(8, a.trackBank(8), 2))
	if a.proj.Tracks[8].Note != want || !strings.Contains(buf.String(), "O ") {
		t.Fatalf("pad: note %d want %d\n%s", a.proj.Tracks[8].Note, want, buf.String())
	}
	// recording: R / r
	buf.Reset()
	a.sq.recArm, a.sq.playing = true, true
	feed(a, 0x99, 36, 127)
	feed(a, 0x89, 36, 0)
	if !strings.Contains(buf.String(), "R ") || !strings.Contains(buf.String(), "r ") {
		t.Fatalf("rec:\n%s", buf.String())
	}
	a.sq.recArm, a.sq.playing = false, false
	// MIDI LEARN: CC 74 on channel 1 -> K1 ; note 40 on channel 10 -> PLAY
	a.proj.Track = 0
	a.mi.learn = true
	feed(a, 0xB0, 74, 10)
	if a.mi.learnSrc != "cc 1 74" {
		t.Fatalf("learn src %q", a.mi.learnSrc)
	}
	a.ccKnown[controls.CCK1], a.lastCC[controls.CCK1] = true, 64
	a.onKnob(0, 66) // turning K1 binds it
	feed(a, 0x99, 40, 100)
	a.onButton(controls.BtnPlay, true)
	a.onButton(controls.BtnPlay, false)
	a.mi.learn = false
	if a.mi.target("cc 1 74") != "K1" || a.mi.target("note 10 40") != "PLAY" {
		t.Fatalf("links %+v", a.mi.links)
	}
	if a.sq.playing {
		t.Fatal("PLAY ran while learning")
	}
	// the learned knob moves K1's parameter, from its own position (pick-up)
	pr := a.knobParam(0)
	before := a.val(pr.key)
	for v := 0; v <= 127; v += 4 {
		feed(a, 0xB0, 74, byte(v))
	}
	if a.val(pr.key) == before {
		t.Fatalf("K1 (%s) didn't move", pr.key)
	}
	if a.lastCC[controls.CCK1] != 66 {
		t.Fatal("the MPC's own K1 position was disturbed")
	}
	// the learned button plays
	feed(a, 0x99, 40, 100)
	if !a.sq.playing {
		t.Fatal("learned PLAY")
	}
	// links are kept
	cardQuiet()
	if m2 := newMidiIn(strings.TrimSuffix(a.mi.path, "/midi.json")); len(m2.links) != 2 {
		t.Fatalf("kept links: %+v", m2.links)
	}
	_ = seq.IsSample
	// the GLOBAL row
	a.setMode(modeRack)
	a.ui.rackFace, a.ui.globSlot = 1, rowMidiIn
	shotPNG(t, a, "v0130-global-midi")
}

// the reader: running status, clock bytes mid-message, SysEx skipped
func TestMidiInParse(t *testing.T) {
	m := newMidiIn(t.TempDir())
	r, w, _ := os.Pipe()
	go m.read("/dev/test", "Test Port", r, t.Logf)
	w.Write([]byte{0x90, 60, 100, 62, 90, 0xF8, 64, 0xF8, 80, 0xF0, 1, 2, 3, 0xF7, 0xB0, 74, 0xFE, 33, 0xC0, 5, 0x80, 60, 0})
	w.Close()
	want := [][3]byte{{0x90, 60, 100}, {0x90, 62, 90}, {0x90, 64, 80}, {0xB0, 74, 33}, {0xC0, 5, 0}, {0x80, 60, 0}}
	for i, wv := range want {
		select {
		case e := <-m.ev:
			if e.b != wv {
				t.Fatalf("msg %d: %v want %v", i, e.b, wv)
			}
		case <-time.After(time.Second):
			t.Fatalf("msg %d missing", i)
		}
	}
}
