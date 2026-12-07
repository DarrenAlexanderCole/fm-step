package main

import (
	"fmstep/internal/controls"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type stuckWriter struct{ mu sync.Mutex }

func (s *stuckWriter) Write(p []byte) (int, error) { s.mu.Lock(); select {} }

type slowBuf struct {
	mu sync.Mutex
	sb strings.Builder
}

func (s *slowBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sb.Write(p)
}

// 0.13.1: a card that stops answering can't hold the app up through its log
func TestLogNeverBlocks(t *testing.T) {
	l := &asyncLog{ch: make(chan string, 64), out: &stuckWriter{}, flushed: make(chan chan struct{})}
	t0 := time.Now()
	for i := 0; i < 20000; i++ {
		l.line("x\n")
	}
	if d := time.Since(t0); d > 200*time.Millisecond {
		t.Fatalf("logging waited %v", d)
	}
	if l.dropped.Load() == 0 {
		t.Fatal("nothing counted as dropped")
	}
	l.flush(50 * time.Millisecond) // gives up instead of hanging
	// and a working card gets every line, in order, plus the drop count
	b := &slowBuf{}
	l2 := &asyncLog{ch: make(chan string, 8192), out: b, flushed: make(chan chan struct{})}
	for i := 0; i < 1000; i++ {
		l2.line("line\n")
	}
	l2.flush(time.Second)
	b.mu.Lock()
	n := strings.Count(b.sb.String(), "line\n")
	b.mu.Unlock()
	if n != 1000 {
		t.Fatalf("got %d lines", n)
	}
}

// 0.13.1: ENV zooms onto what the knob shapes; the playhead is the engine's
func TestEnvZoomAndPlayhead(t *testing.T) {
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
	a.draw()
	shotPNG(t, a, "v0131-env-whole")
	a.smpKnob(0, 1) // ATTACK: the knob alone doesn't zoom (0.13.4) ...
	a.draw()
	if a.pui.envV1-a.pui.envV0 < 0.99 {
		t.Fatalf("the knob zoomed by itself: %.3f..%.3f", a.pui.envV0, a.pui.envV1)
	}
	sel := a.smp.sel
	for k := 0; k < 12; k++ { // ... DATA does, on the ATTACK point, quickly
		a.pui.dataAt = time.Time{}
		a.smpData(1)
	}
	if a.smp.sel != sel {
		t.Fatal("DATA changed the pad")
	}
	for k := 0; k < 8; k++ {
		a.draw()
	}
	if a.pui.envV1 > 0.6 {
		t.Fatalf("didn't zoom on the start: %.3f..%.3f", a.pui.envV0, a.pui.envV1)
	}
	cardQuiet()
	a.draw()
	shotPNG(t, a, "v0131-env-attack")
	a.onButton(controls.BtnDataPush, true) // PUSH: all
	for k := 0; k < 8; k++ {
		a.draw()
	}
	if a.pui.envV1-a.pui.envV0 < 0.99 {
		t.Fatalf("PUSH didn't show it all: %.3f..%.3f", a.pui.envV0, a.pui.envV1)
	}
	a.smpKnob(2, 1) // RELEASE, then DATA zooms on the tail
	for k := 0; k < 12; k++ {
		a.pui.dataAt = time.Time{}
		a.smpData(1)
	}
	for k := 0; k < 8; k++ {
		a.draw()
	}
	if a.pui.envV0 < 0.3 {
		t.Fatalf("didn't zoom on the tail: %.3f..%.3f", a.pui.envV0, a.pui.envV1)
	}
	cardQuiet()
	a.draw()
	shotPNG(t, a, "v0131-env-release")
	// the playhead comes from the engine
	a.ppWatchSync()
	sl := a.slotIdx(a.smp.sel)
	if a.ppWatch != sl {
		t.Fatalf("watching %d, want %d", a.ppWatch, sl)
	}
	a.dsp.pads.parse(fmt.Sprintf("PPOS %d 0.4200", sl))
	if pp := a.padPlaying(a.smp.sel); pp != 0.42 {
		t.Fatalf("playhead %.3f", pp)
	}
	a.dsp.pads.parse(fmt.Sprintf("PPOS %d -1.0000", sl))
	if pp := a.padPlaying(a.smp.sel); pp >= 0 {
		t.Fatal("still showing a playhead after the sound stopped")
	}
}
