package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 0.15.4: UNDO sends the engine only what changed. It sent the whole project
// (~3000 lines, a clear of all 128 patterns): 10 ms audio periods mid-jam.
func TestUndoSendsOnlyTheChange(t *testing.T) {
	a := newTestApp(t)
	a.setMode(modePlay)
	a.padsInit()
	w := &bufWC{}
	a.dsp.in = w
	for p := 0; p < 8; p++ { // a project with something in it
		for s := 0; s < 16; s += 2 {
			a.proj.Pat[p].S[9][s].On = true
		}
	}
	now := time.Now()
	a.histTick(now)
	a.proj.Pat[2].S[9][3].On = true
	a.histPoke()
	a.histTick(now.Add(time.Second))
	w.Reset()
	a.histUndo()
	if a.proj.Pat[2].S[9][3].On {
		t.Fatal("the step is not undone")
	}
	ls := strings.Split(strings.TrimSpace(w.String()), "\n")
	clr := 0
	for _, l := range ls {
		if strings.HasPrefix(l, "CLR ") {
			clr++
			if l != "CLR 2" {
				t.Fatalf("cleared another pattern: %q", l)
			}
		}
		if strings.HasPrefix(l, "T ") {
			t.Fatalf("resent a track's sound: %q", l)
		}
	}
	if clr != 1 || len(ls) > 120 { // one pattern, the mutes and pad solos (it was ~3000)
		t.Fatalf("want pattern 3 only, got %d lines, %d clears\n%s", len(ls), clr, w.String())
	}
	// a sound edit resends that track only
	a.histTick(time.Now())
	a.preset.P["cutoff"] = 0.11
	a.histPoke()
	a.histTick(time.Now().Add(time.Second))
	w.Reset()
	a.histUndo()
	for _, l := range strings.Split(strings.TrimSpace(w.String()), "\n") {
		if strings.HasPrefix(l, "CLR ") || (strings.HasPrefix(l, "T ") && !strings.HasPrefix(l, "T 4 ")) {
			t.Fatalf("sent more than track 5: %q", l)
		}
	}
}

// 0.15.4: TRIM / ENV draw the whole pad. The picture held only its first 30 s
// and stretched them over the width: on a 60 s pad a click at 75% of the picture
// was 22.5 s into the sound, while IN there plays from 45 s.
func TestPadAudioWholePad(t *testing.T) {
	p := filepath.Join(t.TempDir(), "long.wav")
	const n = 60 * 48000
	writeTestWav(t, p, n)
	b, _ := os.ReadFile(p)
	at := 44 + (n*3/4)*4 // a click at 45 s (75%)
	for i := 0; i < 4; i++ {
		b[at+i*4+1], b[at+i*4+3] = 0x70, 0x70
	}
	os.WriteFile(p, b, 0644)
	var pa *padAudio
	for i := 0; i < 2000 && pa == nil; i++ {
		pa = cio.Audio(p, 0, 60)
		time.Sleep(2 * time.Millisecond)
	}
	if pa == nil || len(pa.sig) != n {
		t.Fatalf("want the whole 60 s in memory")
	}
	_, hi, _, _, _ := pa.span(0, 1, 100)
	for c, v := range hi {
		if (c == 75) != (v > 0.5) {
			t.Fatalf("the click is drawn at column %d (%.2f), want 75", c, v)
		}
	}
}
