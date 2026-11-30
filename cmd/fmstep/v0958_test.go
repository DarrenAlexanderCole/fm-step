package main

import (
	"math"
	"testing"
	"time"
)

// 0.9.58: the visualizer's shapes (squares; deep lows round as they fill)
func TestSpecShapes(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.ui.scope = 1
	for i := 0; i < 30; i++ {
		for b := 0; b < specBands; b++ {
			f := 35 * math.Pow(16000.0/35, (float64(b)+0.5)/specBands)
			v := -18 - 14*math.Log2(f/60) // loud lows, falling off
			if f < 90 {
				v = -2
			}
			a.dsp.spec[b] = math.Max(-88, math.Min(0, v+4*math.Sin(float64(b))))
		}
		a.dsp.peakL, a.dsp.peakR, a.dsp.specAt = 0.7, 0.7, time.Now()
		a.draw()
		time.Sleep(5 * time.Millisecond)
	}
	shotPNG(t, a, "v0958-visualizer-shapes")
}
