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
	if a.inSrc() != inMic || a.char["in_mon"] != 0 {
		t.Fatalf("mic: src %d mon %.2f", a.inSrc(), a.char["in_mon"])
	}
	a.inNext(1) // -> USB-C
	if a.inSrc() != inUSB || a.char["in_mon"] != 1 {
		t.Fatalf("usb: src %d mon %.2f", a.inSrc(), a.char["in_mon"])
	}
	a.dsp.parseIL("IL 0.0 0.0 3 2")
	shotPNG(t, a, "v0931-samplein-usb-menu")
	a.in.menuAt = time.Time{}
	a.in.holdAt = time.Time{}
	a.dsp.parseIL("IL 0.99 0.97 3 1")
	shotPNG(t, a, "v0931-samplein-hot")
	for i := 0; i < 10; i++ {
		a.inKnob(0, -1)
	}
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
