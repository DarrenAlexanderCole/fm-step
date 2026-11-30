package main

import (
	"encoding/json"
	"strings"
	"testing"

	"fmstep/internal/controls"
	"fmstep/internal/seq"
)

// 0.9.57: SONG: drop patterns in, repeats, move, take out, play from a section
func TestSongFace(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	w := &capWC{}
	a.dsp.in = w
	for _, p := range []int{0, 1, 2, 16} { // a few patterns with notes
		a.proj.Pat[p].Len = 16 * (1 + p%2)
		for tr := 0; tr < 12; tr += 1 + p%3 {
			for s := 0; s < a.proj.Pat[p].Len; s += 2 + tr%3 {
				a.proj.Pat[p].S[tr][s].On = true
			}
		}
	}
	a.setMode(modeStep)
	a.setFace(faceSong)
	shotPNG(t, a, "v0957-song-empty")
	a.onSeqPad(0, 100, true) // A1
	a.onSeqPad(1, 100, true) // A2
	a.onSeqPad(2, 100, true) // A3
	if len(a.proj.Song) != 3 || a.proj.Song[2].Pat != 2 || a.sng.sel != 2 {
		t.Fatalf("song %v sel %d", a.proj.Song, a.sng.sel)
	}
	for i := 0; i < 9; i++ { // K2: repeats
		a.songKnob(1, 1)
	}
	if a.proj.Song[2].Reps != 4 {
		t.Fatalf("reps %d", a.proj.Song[2].Reps)
	}
	a.songData(-2) // to A1, then K3: move it to the end
	for i := 0; i < 6; i++ {
		a.songKnob(2, 1)
	}
	if a.proj.Song[2].Pat != 0 || a.sng.sel != 2 {
		t.Fatalf("move: %v sel %d", a.proj.Song, a.sng.sel)
	}
	a.patBankStep(1) // bank B: B1 after the picked one
	a.onSeqPad(0, 100, true)
	if a.proj.Song[3].Pat != 16 {
		t.Fatalf("bank B pad: %v", a.proj.Song)
	}
	a.songData(-1)
	a.onButton(controls.BtnErase, true)
	a.onButton(controls.BtnErase, false)
	if len(a.proj.Song) != 3 {
		t.Fatalf("erase: %v", a.proj.Song)
	}
	a.songData(-5)
	w.Reset()
	a.onSeqButton(controls.BtnPlay)
	out := w.String()
	if !strings.Contains(out, "SONGLEN 3") || !strings.Contains(out, "SONGON 1 0") || !strings.Contains(out, "PLAY") {
		t.Fatalf("play sent: %q", out)
	}
	a.onEngineLine("SONGPOS 1 2")
	a.onEngineLine("POS 2 5")
	shotPNG(t, a, "v0957-song-playing")
	if a.sng.sec != 1 || a.sng.rep != 2 {
		t.Fatalf("songpos %d %d", a.sng.sec, a.sng.rep)
	}
	a.onEngineLine("SONGEND")
	if !a.sng.ended {
		t.Fatal("SONGEND not taken")
	}
	// PLAY outside SONG switches the song off
	a.setFace(faceSteps)
	w.Reset()
	a.onSeqButton(controls.BtnPlay)
	if !strings.Contains(w.String(), "SONGON 0") || a.sng.on {
		t.Fatal("PLAY in STEPS should leave the song")
	}
	// saved with the project
	b, _ := json.Marshal(&a.proj)
	var p2 seq.Project
	if err := json.Unmarshal(b, &p2); err != nil || len(p2.Song) != 3 || p2.Song[1].Reps != a.proj.Song[1].Reps {
		t.Fatalf("project round trip: %v %v", err, p2.Song)
	}
}
