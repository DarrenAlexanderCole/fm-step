package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 0.12.4: on HS Boot FMSTEP_SD is a RAM folder with a link to the card's
// FMSTEP. UP must reach the real card, and MIXTAPE TAKES is one press away.
func TestBrowserHSBootCard(t *testing.T) {
	card := t.TempDir()
	ram := t.TempDir()
	for _, d := range []string{"FMSTEP/samples/drums", "FMSTEP/MIXTAPE", "FMSTEP/kits", "Samples Pack", "autorun"} {
		os.MkdirAll(filepath.Join(card, d), 0755)
	}
	os.MkdirAll(filepath.Join(ram, "autorun", "mods", "FM-STEP"), 0755)
	if err := os.Symlink(filepath.Join(card, "FMSTEP"), filepath.Join(ram, "FMSTEP")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FMSTEP_SD", ram)
	a := newTestApp(t)
	mt := filepath.Join(card, "FMSTEP", "MIXTAPE")
	old := time.Now().Add(-30 * time.Hour)
	for i, n := range []string{"take 001.wav", "take 002.wav"} {
		p := filepath.Join(mt, n)
		writeTestWav(t, p, 4800)
		ts := old.Add(time.Duration(i) * time.Hour)
		os.Chtimes(p, ts, ts)
	}
	writeTestWav(t, filepath.Join(mt, takeFileName(3, wall.now())), 4800)

	scan := func() {
		for i := 0; i < 100; i++ {
			a.browseScan()
			if !a.pui.bwait && a.pui.bents != nil {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("folder never read")
	}
	names := func() []string {
		var r []string
		for _, e := range a.pui.bents {
			r = append(r, e.name)
		}
		return r
	}
	// an old path through the RAM link is mapped onto the card
	a.pui.bdir = filepath.Join(ram, "FMSTEP", "samples")
	scan()
	want, _ := filepath.EvalSymlinks(filepath.Join(card, "FMSTEP", "samples"))
	if a.pui.bdir != want {
		t.Fatalf("bdir %s, want %s", a.pui.bdir, want)
	}
	if n := names(); len(n) < 3 || n[0] != ".." || n[1] != "MIXTAPE TAKES" || n[2] != "drums" {
		t.Fatalf("samples: %q", n)
	}
	// UP, UP: the top of the real card, with everything on it
	a.browseUp()
	scan()
	a.browseUp()
	scan()
	n := strings.Join(names(), ",")
	for _, w := range []string{"FMSTEP", "Samples Pack", "autorun", "MIXTAPE TAKES"} {
		if !strings.Contains(n, w) {
			t.Fatalf("card top lacks %s: %s", w, n)
		}
	}
	a.samplerOpen(smpTape)
	a.pui.bidx = 1
	shotPNG(t, a, "v0124-cardtop")
	a.browseUp() // already the top: stays
	scan()
	if strings.Join(names(), ",") != n {
		t.Fatal("went above the card")
	}
	// the pinned row opens MIXTAPE, newest picked
	for i, e := range a.pui.bents {
		if e.pin {
			a.pui.bidx = i
		}
	}
	a.browseLoad(false)
	scan()
	sel, _ := a.browseSel()
	if !strings.HasPrefix(filepath.Base(sel.path), "take 003 ") {
		t.Fatalf("picked %q in %q", sel.path, names())
	}
	if n := names(); n[len(n)-1] != "take 001.wav" {
		t.Fatalf("order %q", n)
	}
	shotPNG(t, a, "v0124-takes")
	// KEEP sends SAMPLE SELECT to the takes next time it opens
	a.pui.bdir, a.pui.bents = filepath.Join(card, "Samples Pack"), nil
	a.pui.bjump = true
	a.samplerOpen(smpTape)
	a.draw()
	if filepath.Base(a.pui.bdir) != "MIXTAPE" || a.pui.bidx != 1 {
		t.Fatalf("after keep: %s %d", a.pui.bdir, a.pui.bidx)
	}
}
