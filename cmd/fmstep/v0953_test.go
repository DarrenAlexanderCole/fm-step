package main

import (
	"math"
	"testing"
	"time"

	"fmstep/internal/controls"
)

func pixDiff(a *app, f func()) int {
	a.dirty = true
	a.draw()
	var before [320 * 240]uint32
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			before[y*320+x] = a.scr.RGB(x, y)
		}
	}
	f()
	a.dirty = true
	a.draw()
	n := 0
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			if a.scr.RGB(x, y) != before[y*320+x] {
				n++
			}
		}
	}
	return n
}

// 0.9.53: turning MOD's TYPE or RATE leaves its AMOUNT where it is (zero)
func TestModStaysOff(t *testing.T) {
	a, _ := chopApp(t)
	a.pui.page = pageMod
	knobTo(a, 0, 90)
	knobTo(a, 1, 90)
	if v := a.fxGet("mamt"); v != 0 {
		t.Fatalf("MOD AMOUNT came on by itself: %.2f", v)
	}
}

// 0.9.53: the pick-up stays on the mixer's fader while the knob is away from it
func TestPickupStaysOnFader(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modeTracks)
	a.ui.mixer = true
	a.selectTrack(4)
	a.setVal("level", 0.8)
	cc := controls.CCK1
	a.ccKnown[cc], a.lastCC[cc] = true, 10 // K1 well below the level
	a.kp[0] = knobPickState{}
	shotPNG(t, a, "v0953-mixer-pickup")
	if d := pixDiff(a, func() { a.ccKnown[cc] = false }); d < 20 {
		t.Fatalf("no pick-up drawn on the fader (%d px)", d)
	}
	// the knob brought up to the level: it picks up, and the marker goes
	a.ccKnown[cc] = true
	for v := 11; v <= 110; v++ {
		a.onKnob(0, v)
	}
	if !a.kp[0].picked {
		t.Fatal("the knob didn't pick the level up")
	}
	a.ui.touchKey = "" // past the turn
	a.draw()
	a.dirty = true
	if d := pixDiff(a, func() { a.ccKnown[cc] = false }); d != 0 {
		t.Fatalf("a picked-up knob still shows the pick-up (%d px)", d)
	}
	// another track with its own level: the marker comes back
	a.ccKnown[cc] = true
	a.selectTrack(5)
	a.setVal("level", 0.3)
	shotPNG(t, a, "v0953-mixer-pickup-t6")
	if d := pixDiff(a, func() { a.ccKnown[cc] = false }); d < 20 {
		t.Fatalf("the next track's fader shows no pick-up (%d px)", d)
	}
}

// 0.9.53: TRIM: SHIFT + PUSH follows the playhead; a moved marker holds the view
func TestTrimFollow(t *testing.T) {
	a, _ := chopApp(t)
	a.pui.page = pageTrim
	a.shift = true
	a.smpPush()
	a.shift = false
	if !a.pui.follow || a.trimZoom() > 0.25 {
		t.Fatalf("follow %t zoom %.2f", a.pui.follow, a.trimZoom())
	}
	s := a.pslot(a.padSel())
	s.In, s.Out = 0, 1
	dur := s.secs()
	if dur <= 0 {
		t.Skip("fake pad has no length")
	}
	a.smp.hitAt[a.smp.sel] = time.Now().Add(-time.Duration(dur * 0.5 * float64(time.Second)))
	a.smp.held[a.smp.sel] = true
	if f := a.trimFocus(); math.Abs(f-0.5) > 0.1 {
		t.Fatalf("follow focus %.2f, want the playhead ~0.5", f)
	}
	shotPNG(t, a, "v0953-trim-follow")
	a.trimMarker(true, -3, false)
	if f := a.trimFocus(); math.Abs(f-s.Out) > 1e-9 {
		t.Fatalf("a moved marker should hold the view: %.3f vs OUT %.3f", f, s.Out)
	}
	a.shift = true
	a.smpPush()
	a.shift = false
	if a.pui.follow {
		t.Fatal("SHIFT + PUSH should turn FOLLOW off")
	}
	a.smpPush()
	if a.trimZoom() != 1 {
		t.Fatal("PUSH: ALL")
	}
}
