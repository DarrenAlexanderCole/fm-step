package main

import (
	"strings"
	"testing"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

// 0.15.1 one room: on the MIXER, SHIFT + K2 is where the track stands and
// SHIFT + K3 its SPEAKER (instrument tracks); GLOBAL has ROOM (SIZE, AMOUNT),
// saved with the project and off in a new one.
func TestRoomControls(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modeTracks)
	a.ui.mixer = true
	a.selectTrack(2)
	a.shift = true
	if a.knobParam(1).key != "room_pos" || a.knobParam(2).key != "speaker" {
		t.Fatalf("SHIFT on the mixer: K2 %q K3 %q", a.knobParam(1).key, a.knobParam(2).key)
	}
	if a.val("speaker") != 0 || a.val("room_pos") != 0.35 {
		t.Fatalf("a track starts at SPEAKER %v, ROOM POS %v", a.val("speaker"), a.val("room_pos"))
	}
	a.setVal("speaker", 4)
	if got := pSpeaker.show(a.val("speaker")); got != "ROTARY SLOW" {
		t.Fatalf("speaker 4 shows %q", got)
	}
	shotPNG(t, a, "v0151-mixer-shift")
	a.selectTrack(9)
	if a.knobParam(2).key == "speaker" {
		t.Fatalf("a sample track has no SPEAKER")
	}
	a.shift = false
	if a.proj.G["room_amt"] != 0 || !seq.IsGlobal("room_size") {
		t.Fatalf("ROOM in a new project: %v", a.proj.G["room_amt"])
	}
	a.setMode(modeRack)
	a.ui.rackFace, a.ui.globSlot = 1, rowRoom
	if p := a.rackParams(); p[0].key != "room_size" || p[2].key != "room_amt" {
		t.Fatalf("GLOBAL ROOM row: %q %q", p[0].key, p[2].key)
	}
	a.setVal("room_amt", 0.4)
	if !strings.Contains(strings.Join(a.proj.Commands(), "\n"), "P room_amt 0.4") {
		t.Fatalf("ROOM AMOUNT not in the project's commands")
	}
	shotPNG(t, a, "v0151-global-room")
}

// 0.15.1: sample tracks start out of the room (a take of the mix has its
// room already), in a new project and in one saved before the room
func TestRoomSampleTracksOut(t *testing.T) {
	p := seq.New()
	if p.Tracks[0].Sound.P["room_pos"] != 0.35 || p.Tracks[9].Sound.P["room_pos"] != 0 {
		t.Fatalf("new project: T1 %v T10 %v", p.Tracks[0].Sound.P["room_pos"], p.Tracks[9].Sound.P["room_pos"])
	}
	for i := range p.Tracks {
		delete(p.Tracks[i].Sound.P, "room_pos")
	}
	b, _ := p.JSON()
	q := seq.New()
	if err := q.UnmarshalJSON(b); err != nil {
		t.Fatal(err)
	}
	if q.Tracks[0].Sound.P["room_pos"] != 0.35 || q.Tracks[9].Sound.P["room_pos"] != 0 {
		t.Fatalf("old project: T1 %v T10 %v", q.Tracks[0].Sound.P["room_pos"], q.Tracks[9].Sound.P["room_pos"])
	}
	if pRoomPos.show(0) != "OUT OF THE ROOM" {
		t.Fatalf("0 shows %q", pRoomPos.show(0))
	}
}

// 0.15.1: SPEAKER and IN THE ROOM turn from where they are (no pick-up)
func TestRoomKnobsRelative(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modeTracks)
	a.ui.mixer = true
	a.selectTrack(2)
	a.onButton(controls.BtnShift, true)
	for k := 1; k < 3; k++ {
		a.onKnob(k, 60) // the knob somewhere past the value: it moves at once anyway
		for v := 63; v <= 100; v += 3 {
			a.onKnob(k, v)
		}
	}
	if a.val("room_pos") < 0.5 || a.val("speaker") < 2 {
		t.Fatalf("turned up: room_pos %v speaker %v", a.val("room_pos"), a.val("speaker"))
	}
	for v := 97; v >= 0; v -= 3 {
		a.onKnob(2, v)
	}
	if a.val("speaker") != 0 {
		t.Fatalf("turned down: speaker %v", a.val("speaker"))
	}
}
