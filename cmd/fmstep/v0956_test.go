package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 0.9.56: TRIM close up draws the wave (it drew blocks)
func TestTrimWaveClose(t *testing.T) {
	a, _ := chopApp(t)
	p := filepath.Join(t.TempDir(), "kick.wav")
	writeTestWav(t, p, 24000)
	b, _ := os.ReadFile(p)
	for i := 0; 44+i*4+3 < len(b); i++ { // a falling 60 -> 40 Hz kick with a click
		tt := float64(i) / 48000
		v := int16(26000 * math.Exp(-tt*8) * math.Sin(2*math.Pi*(60-20*tt)*tt))
		for ch := 0; ch < 2; ch++ {
			b[44+i*4+ch*2], b[44+i*4+ch*2+1] = byte(v), byte(v>>8)
		}
	}
	os.WriteFile(p, b, 0644)
	s := a.pslot(a.padSel())
	s.Path, s.frames, s.In, s.Out = p, 24000, 0.1, 0.9
	a.pui.page = pageTrim
	for i := 0; i < 500 && cio.Audio(p, s.Start, a.padTaken(a.padSel())) == nil; i++ {
		time.Sleep(2 * time.Millisecond)
	}
	a.pui.zoom = 1
	shotPNG(t, a, "v0956-trim-all")
	a.pui.zoom = 0.012
	shotPNG(t, a, "v0956-trim-close")
	a.pui.zoom = 0.004
	shotPNG(t, a, "v0956-trim-closest")
}
