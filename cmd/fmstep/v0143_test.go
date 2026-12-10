package main

import (
	"testing"

	"fmstep/internal/controls"
)

// 0.14.3: SHIFT + STOP's screen offers POWER OFF on PLAY; STOP still exits to the MPC.
func TestPowerOffChoice(t *testing.T) {
	for _, c := range []struct {
		btn   byte
		exit  bool
		power bool
	}{{controls.BtnStop, true, false}, {controls.BtnPlay, true, true}, {controls.BtnMinus, false, false}} {
		a := newTestApp(t)
		a.tourDone = true
		a.setMode(modePlay)
		a.onButton(controls.BtnShift, true)
		a.onButton(controls.BtnStop, true)
		a.onButton(controls.BtnShift, false)
		if a.mode != modeConfirmExit {
			t.Fatalf("exit screen not shown, mode %d", a.mode)
		}
		shotPNG(t, a, "v0143-exit-screen")
		exit := a.onButton(c.btn, true)
		if exit != c.exit || a.powerOff != c.power {
			t.Fatalf("button %d: exit %v power off %v", c.btn, exit, a.powerOff)
		}
		if !c.exit && a.mode == modeConfirmExit {
			t.Fatal("another button should cancel")
		}
	}
}
