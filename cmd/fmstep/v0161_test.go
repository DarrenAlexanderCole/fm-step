package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"fmstep/internal/controls"
)

// 0.16.1: the engine's choke rules (dsp/padchoke.h), built and run natively
// where a C++ compiler is (the Mac, CI)
func TestPadChokeRules(t *testing.T) {
	cxx, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("no c++")
	}
	bin := filepath.Join(t.TempDir(), "padchoke")
	if out, err := exec.Command(cxx, "-std=c++17", "-Wall", "-o", bin, "../../dsp/padchoke_test.cc").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "OK" {
		t.Fatalf("%v: %s", err, out)
	}
}

// 0.16.1: SHIFT + K1 on ENV sets VOICES, SHIFT + LEFT the pad's role in its
// MUTE GROUP; both go to the engine, stay with the kit and with a new sound
func TestPadVoicesAndRole(t *testing.T) {
	a, w := chopApp(t)
	i := a.padSel()
	s := a.pslot(i)
	a.pui.page = pageEnv
	a.shift = true
	a.onKnob(0, 0)
	knobSweep(a, 0, 127) // VOICES: POLY 8
	a.shift = false
	if s.Poly != 8 {
		t.Fatalf("voices %d", s.Poly)
	}
	a.shift = true
	a.onButton(controls.BtnScreenLeft, true) // no group yet: says so
	a.shift = false
	if s.Role != 0 {
		t.Fatal("role with no group")
	}
	s.Group = 1
	w.Reset()
	a.shift = true
	a.onButton(controls.BtnScreenLeft, true) // MASTER
	a.shift = false
	if s.Role != 1 || !strings.Contains(w.String(), " 8 1\n") {
		t.Fatalf("role %d sent %q", s.Role, w.String())
	}
	shotPNG(t, a, "v0161-env-voices")
	a.padAssign(i, s.Path, 0, 1) // a new sound keeps them
	if s := a.pslot(i); s.Poly != 8 || s.Role != 1 {
		t.Fatalf("new sound: voices %d role %d", s.Poly, s.Role)
	}
}
