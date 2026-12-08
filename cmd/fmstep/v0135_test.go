package main

import (
	"path/filepath"
	"testing"
	"time"
)

// 0.13.5: zoomed in, ENV draws the sound itself (signed, its body inside),
// and close up the samples as a line
func TestEnvRealWave(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	a.padsInit()
	p := filepath.Join(sd, "drums.wav")
	drumTake(t, p, 2)
	i := a.padSel()
	s := a.pslot(i)
	s.Path, s.Start, s.Len, s.In, s.Out = p, 0, 2, 0, 1
	s.Env.A, s.Env.D, s.Env.S, s.Env.R = 0.25, 0.3, 0.5, 0.3
	a.samplerOpen(smpShaper)
	a.pui.page = pageEnv
	a.smp.envKnob = 0
	for k := 0; k < 20; k++ {
		a.draw()
		cardQuiet()
	}
	shotPNG(t, a, "v0135-env-whole")
	zoom := func(n int, name string) {
		for k := 0; k < n; k++ {
			a.pui.dataAt = time.Time{}
			a.smpData(1)
		}
		for k := 0; k < 12; k++ {
			a.draw()
		}
		cardQuiet()
		a.draw()
		pa := cio.Audio(s.Path, s.Start, a.padTaken(i))
		t.Logf("%s: audio=%v view %.4f..%.4f", name, pa != nil && len(pa.sig) > 0, a.pui.envV0, a.pui.envV1)
		shotPNG(t, a, name)
	}
	zoom(12, "v0135-env-zoom")
	zoom(14, "v0135-env-closer")
	zoom(10, "v0135-env-samples")
	if a.pui.envV1-a.pui.envV0 > 0.01 {
		t.Fatalf("not zoomed in: %.4f..%.4f", a.pui.envV0, a.pui.envV1)
	}
	pa := cio.Audio(s.Path, s.Start, a.padTaken(i))
	if pa == nil || len(pa.sig) == 0 {
		t.Fatal("the pad's audio never came into memory")
	}
	if _, _, _, line, _, _ := pa.envSpan(0, 0.001, 288); !line {
		t.Fatal("2 ms over 288 columns should draw the samples")
	}
}

// 0.13.6: zooming on ATTACK keeps the start of the sound on the left edge;
// a view inside the sound shows that there is more on each side
func TestEnvEdges(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	a.padsInit()
	p := filepath.Join(sd, "drums.wav")
	drumTake(t, p, 2)
	s := a.pslot(a.padSel())
	s.Path, s.Start, s.Len, s.In, s.Out = p, 0, 2, 0, 1
	s.Env.A, s.Env.D, s.Env.S, s.Env.R = 0.25, 0.3, 0.5, 0.3
	a.samplerOpen(smpShaper)
	a.pui.page = pageEnv
	a.smp.envKnob = 0
	settle := func() {
		for k := 0; k < 14; k++ {
			a.draw()
			cardQuiet()
		}
	}
	settle()
	for k := 0; k < 30; k++ {
		a.pui.dataAt = time.Time{}
		a.smpData(1)
		if t0, _ := a.envTarget(); t0 != 0 {
			t.Fatalf("zoom %d: the view left the start (%.5f)", k, t0)
		}
	}
	settle()
	shotPNG(t, a, "v0136-env-start")
	a.shift = true
	for k := 0; k < 6; k++ {
		a.pui.dataAt = time.Time{}
		a.smpData(1)
	}
	a.shift = false
	settle()
	shotPNG(t, a, "v0136-env-inside")
}
