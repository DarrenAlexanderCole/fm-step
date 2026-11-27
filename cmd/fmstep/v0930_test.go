package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 0.9.30: the USB meter on GLOBAL and the OUTPUT CHECK bar (FMSTEP_PREVIEW=dir).
func TestUsbMeterAndOutputCheck(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.pageIdx = pageIndex("GLOBAL")
	shot := func(name string) {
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
		f, _ := os.Create(filepath.Join(dir, "v0930-"+name+".png"))
		png.Encode(f, img)
		f.Close()
	}
	a.dsp.usbPeak.Store(math.Float64bits(0.25)) // -12 dBFS
	a.dsp.usbReading.Store(true)
	shot("global-usb")
	a.dsp.usbPeak.Store(math.Float64bits(0.98)) // too hot
	a.usbHoldAt = time.Time{}
	shot("global-usb-hot")

	var log strings.Builder
	_ = log
	a.dsp.usbReading.Store(false)
	a.ioCheckStart()
	a.ioTick()
	if !a.ioc.on || a.tourIdx != 0 {
		t.Fatal("output check did not start")
	}
	shot("outputcheck")
	a.ioc.stepAt = time.Now().Add(-ioStepTime) // step 1 over
	a.ioTick()
	a.ioTick()
	if a.tourIdx != 1 {
		t.Fatalf("step %d", a.tourIdx)
	}
	for i := 0; i < len(ioTour); i++ {
		a.ioc.stepAt = time.Now().Add(-ioStepTime)
		a.ioTick()
		a.ioTick()
	}
	if a.ioc.on || !a.tourDone {
		t.Fatalf("not finished: on=%t idx=%d done=%t", a.ioc.on, a.tourIdx, a.tourDone)
	}
}
