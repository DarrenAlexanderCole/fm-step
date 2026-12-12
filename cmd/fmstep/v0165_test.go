package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 0.16.5: LISTEN plays any WAV a pad takes (it was silent on a 44.1 kHz
// sample pack): dsp/wavsrc.h against 44.1 / 22.05 / 96 kHz, 8 / 16 / 24-bit,
// float, mono and extensible files
func TestListenAnyWav(t *testing.T) {
	cxx, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("no c++")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "wavsrc")
	if out, err := exec.Command(cxx, "-std=c++17", "-Wall", "-o", bin, "../../dsp/wavsrc_test.cc").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	out, err := exec.Command(bin, dir).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "OK" {
		t.Fatalf("%v: %s", err, out)
	}
}

// 0.16.5: START BAR with the sequencer stopped (sampling another machine)
// starts on the first hit, or on the first bar if PLAY comes first
func TestSampleInBarStopped(t *testing.T) {
	a, w := chopApp(t)
	a.char["in_start"] = inStartBar
	a.sq.playing = false
	if got := a.inTrigText(a.inTrig(0)); !strings.Contains(got, "FIRST HIT") {
		t.Fatalf("stopped: %q", got)
	}
	a.sq.playing = true
	if got := a.inTrigText(a.inTrig(0)); got != "ON THE NEXT BAR" {
		t.Fatalf("playing: %q", got)
	}
	a.sq.playing = false
	w.Reset()
	a.recInToggle()
	if !sentHas(w, fmt.Sprintf("PREC %d 0 2", a.padSel())) || !strings.Contains(a.status, "FIRST HIT") {
		t.Fatalf("sent %q said %q", w.String(), a.status)
	}
}
