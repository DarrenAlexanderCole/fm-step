package main

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 0.16.6: SEQ RECORD puts a hit where it was played: dsp/recplace.h against
// hits that reach the engine a UI frame plus the output buffer late (they
// clumped onto either side of the beat)
func TestRecPlace(t *testing.T) {
	cxx, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("no c++")
	}
	bin := filepath.Join(t.TempDir(), "recplace")
	if out, err := exec.Command(cxx, "-std=c++17", "-Wall", "-o", bin, "../../dsp/recplace_test.cc").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "OK" {
		t.Fatalf("%v: %s", err, out)
	}
}

// 0.16.6: a recorded pad hit tells the engine how long ago it was hit
func TestRecSendsHitAge(t *testing.T) {
	a := newTestApp(t)
	w := &capWC{}
	a.dsp.in = w
	a.setMode(modePlay)
	a.sq.recArm, a.sq.playing, a.sq.posPat = true, true, 0
	a.padAt = time.Now().Add(-40 * time.Millisecond)
	w.Reset()
	a.onPad(0, 100, true)
	var age float64
	for _, l := range strings.Split(w.String(), "\n") {
		if strings.HasPrefix(l, "R ") {
			f := strings.Fields(l)
			if len(f) != 4 {
				t.Fatalf("R without the age: %q", l)
			}
			age, _ = strconv.ParseFloat(f[3], 64)
		}
	}
	if age < 35 || age > 200 {
		t.Fatalf("age %.1f ms, want about 40: %q", age, w.String())
	}
	a.padAt = time.Now().Add(-time.Second) // stale: not sent as an age
	if a.padAge() != 0 {
		t.Fatalf("stale age %.1f", a.padAge())
	}
	a.onPad(0, 0, false)
}
