package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func shotPNG(t *testing.T, a *app, name string) {
	a.draw()
	dir := os.Getenv("FMSTEP_PREVIEW")
	if dir == "" {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			c := a.scr.RGB(x, y)
			img.Set(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
	f, _ := os.Create(filepath.Join(dir, name+".png"))
	png.Encode(f, img)
	f.Close()
}

// 0.9.31: SAMPLE IN's input list, meter, gain and monitor.
func TestSampleInInputs(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.samplerOpen(smpShaper)
	a.smpEnter(smpRecIn)
	if a.smp.view != smpRecIn {
		t.Fatalf("view %d", a.smp.view)
	}
	a.dsp.parseIL("IL 0.3000 0.2500 1 1")
	shotPNG(t, a, "v0931-samplein-rear")
	a.inNext(1) // opens the list
	if a.inSrc() != inRear {
		t.Fatalf("first press changed the input: %d", a.inSrc())
	}
	a.inNext(1) // REAR -> MIC
	if a.inSrc() != inMic || a.in.monOn {
		t.Fatalf("mic: src %d mon %t", a.inSrc(), a.in.monOn)
	}
	a.inNext(1) // -> USB-C (0.9.48: unheard until PUSH)
	if a.inSrc() != inUSB || a.in.monOn {
		t.Fatalf("usb: src %d mon %t", a.inSrc(), a.in.monOn)
	}
	a.dsp.parseIL("IL 0.0 0.0 3 2")
	shotPNG(t, a, "v0931-samplein-usb-menu")
	a.in.menuAt = time.Time{}
	a.in.holdAt = time.Time{}
	a.dsp.parseIL("IL 0.99 0.97 3 1")
	shotPNG(t, a, "v0931-samplein-hot")
	knobSweep(a, 0, 60) // 0.16.2: pick-up: through 0 dB (51), then down to -5 dB
	knobSweep(a, 0, 40)
	if a.char["in_gain"] != -5 {
		t.Fatalf("gain %.1f", a.char["in_gain"])
	}
	a.recInToggle()
	if !a.pads.recOn {
		t.Fatal("not recording")
	}
	a.inNext(1)
	if a.inSrc() != inUSB {
		t.Fatal("input changed while recording")
	}
}

// 0.9.31: while recording, the live wave comes from MTL (what goes to the card).
func TestMixtapeLiveWaveFromRecording(t *testing.T) {
	var d dsp
	logf := func(string, ...any) {}
	d.mt.parse("MTL 0.5000", logf)
	n := len(d.mt.recent)
	d.mt.parse("LV "+strings.Repeat("ff", 17), logf)
	if len(d.mt.recent) != n || n != 1 {
		t.Fatalf("LV drew while recording: %d -> %d", n, len(d.mt.recent))
	}
}

// 0.9.32: SHIFT + SAMPLE RECORD brings the tape to the front from MUTE, on the press.
func TestShiftRecShowsTape(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.sq.muteMode = muteTracks
	a.mt.view = true // switched on, but MUTE is in front
	a.shift = true
	a.mtRecButton(true)
	if !a.mtOnScreen() || a.sq.muteMode != muteOff {
		t.Fatalf("tape not in front: view=%t mute=%d", a.mt.view, a.sq.muteMode)
	}
	a.shift = false // SHIFT let go first: the release must not start a take
	a.mtRecButton(false)
	if a.mt.rec {
		t.Fatal("release started recording")
	}
	a.shift = true
	a.mtRecButton(true)
	if a.mt.view {
		t.Fatal("second press did not hide the tape")
	}
}

// 0.9.32: with the INPUT list open, PUSH picks; it does not record.
// 0.9.48: with it closed, PUSH is MONITOR (MIDDLE records).
func TestSampleInPushPicks(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.samplerOpen(smpShaper)
	a.smpEnter(smpRecIn)
	a.smpData(1) // DATA opens the list
	a.smpPush()
	if a.pads.recOn {
		t.Fatal("PUSH recorded with the list open")
	}
	a.smpPush()
	if a.pads.recOn || !a.in.monOn {
		t.Fatalf("PUSH with the list closed: rec %t monitor %t", a.pads.recOn, a.in.monOn)
	}
}
