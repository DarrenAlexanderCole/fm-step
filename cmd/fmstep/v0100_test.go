package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"fmstep/internal/controls"
)

// 0.10.0: HELP replaces the tour; it always closes.
func TestHelp(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modePlay)
	// SHIFT + 16 LEVELS opens it, releasing SHIFT keeps it open
	a.onButton(controls.BtnShift, true)
	a.onButton(controls.Btn16Levels, true)
	a.onButton(controls.Btn16Levels, false)
	a.onButton(controls.BtnShift, false)
	if !a.help.on || a.help.page != 0 || a.shift {
		t.Fatalf("open: %+v shift %v", a.help, a.shift)
	}
	for i := range helpPages {
		a.help.page = i
		shotPNG(t, a, fmt.Sprintf("v0100-help-%d", i+1))
		a.help.page = 0
	}
	a.onButton(controls.BtnScreenRight, true)
	a.onButton(controls.BtnPlus, true)
	a.onButton(controls.BtnScreenLeft, true)
	if a.help.page != 1 {
		t.Fatalf("page %d", a.help.page)
	}
	a.onButton(controls.BtnScreenLeft, true)
	a.onButton(controls.BtnScreenLeft, true) // wraps to the last
	if a.help.page != len(helpPages)-1 {
		t.Fatalf("wrap %d", a.help.page)
	}
	// any other button closes and does nothing else
	mode := a.mode
	a.onButton(controls.BtnSeq, true)
	if a.help.on || a.mode != mode {
		t.Fatalf("close: on=%v mode %d->%d", a.help.on, mode, a.mode)
	}
	if _, err := os.Stat(filepath.Join(a.user, "help_v1_seen")); err != nil {
		t.Fatal("seen flag not written")
	}
	// SHIFT + STOP still asks to exit (HELP closed)
	a.onButton(controls.BtnShift, true)
	a.onButton(controls.BtnStop, true)
	a.onButton(controls.BtnShift, false)
	if a.mode != modeConfirmExit {
		t.Fatalf("exit confirm not shown, mode %d", a.mode)
	}
	// every page's lines fit the screen
	for _, p := range helpPages {
		if len(p.lines) > 8 {
			t.Fatalf("%s: %d lines", p.title, len(p.lines))
		}
		for _, l := range p.lines {
			if (l[0] == "" && len(l[1]) > 40) || len(l[0]) > 19 || (l[0] != "" && len(l[1]) > 26) {
				t.Fatalf("%s: too long %q", p.title, l)
			}
		}
	}
}
