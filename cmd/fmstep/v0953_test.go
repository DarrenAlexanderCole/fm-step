package main

import (
	"testing"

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
	// 0.18.3: TRIM's FOLLOW is gone: SHIFT + PUSH shows the whole sound, PUSH switches DATA
	// between the playhead and zooming around it (v0183_test.go)
	a, _ := chopApp(t)
	a.pui.page = pageTrim
	a.pui.zoom = 0.1
	a.shift = true
	a.smpPush()
	a.shift = false
	if a.pui.follow || a.trimZoom() != 1 {
		t.Fatalf("follow %t zoom %.2f", a.pui.follow, a.trimZoom())
	}
	shotPNG(t, a, "v0953-trim-follow")
}
