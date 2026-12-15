package main

// 0.20.0: a project is a folder: <name>.fmstep, samples/, mixtape/.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fmstep/internal/seq"
)

func projWait(t *testing.T) {
	t.Helper()
	for i := 0; projCopying.busy.Load() > 0 && i < 300; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if projCopying.busy.Load() > 0 {
		t.Fatal("copies never finished")
	}
}

func TestProjectFolder(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	a.padsInit()
	a.proj.Name = "NIGHT DRIVE"
	takes := filepath.Join(sd, "FMSTEP", "MIXTAPE")
	lib := filepath.Join(sd, "FMSTEP", "samples", "drums")
	os.MkdirAll(takes, 0755)
	os.MkdirAll(lib, 0755)
	take, kick := filepath.Join(takes, "take 001.wav"), filepath.Join(lib, "kick.wav")
	writeTestWav(t, take, 48000)
	writeTestWav(t, kick, 4800)
	for i, p := range []string{take, take, kick} { // two chops of one take, and a sample
		s := a.pslot(a.slotIdx(i))
		s.Path, s.Start, s.Len, s.In, s.Out = p, float64(i)*0.1, 0.1, 0, 1
	}
	// an instrument setting and a recorded knob move
	a.proj.Tracks[0].Sound.P["timbre"] = 0.77
	a.proj.Pat[0].S[0][4].On = true
	a.proj.Pat[0].S[0][4].Locks = []seq.Lock{{Key: "morph", V: 0.31}}

	a.projSaveSlot(3)
	projWait(t)
	dir := filepath.Join(sd, "FMSTEP", "PROJECTS", "NIGHT DRIVE")
	for _, f := range []string{"NIGHT DRIVE.fmstep", "README.txt", "mixtape/take 001.wav", "samples/kick.wav"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("no %s: %v", f, err)
		}
	}
	f, err := projReadFile(projFileIn(dir))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(f.Kit), sd) {
		t.Fatalf("the pads keep card paths: %s", f.Kit)
	}
	if f.From["mixtape/take 001.wav"] != take || f.From["samples/kick.wav"] != kick {
		t.Fatalf("from: %v", f.From)
	}
	if a.sq.projSlot != 3 || a.slotNames()[2] != "NIGHT DRIVE" {
		t.Fatalf("slot %d names %q", a.sq.projSlot, a.slotNames())
	}

	// saving again copies nothing new
	st0, _ := os.Stat(filepath.Join(dir, "samples/kick.wav"))
	time.Sleep(20 * time.Millisecond)
	a.projSaveSlot(3)
	projWait(t)
	if st1, _ := os.Stat(filepath.Join(dir, "samples/kick.wav")); !st1.ModTime().Equal(st0.ModTime()) {
		t.Fatal("kick.wav copied again")
	}
	if _, err := os.Stat(filepath.Join(sd, "FMSTEP", "PROJECTS", "NIGHT DRIVE 2")); err == nil {
		t.Fatal("a second save made a second folder")
	}

	// something else, then load slot 3: everything comes back, the pads from the folder
	a.proj.Tracks[0].Sound.P["timbre"] = 0.1
	a.proj.Pat[0].S[0][4].Locks = nil
	a.pslot(a.slotIdx(0)).Path = ""
	a.onProjectPad(2)
	if v := a.proj.Tracks[0].Sound.P["timbre"]; v != 0.77 {
		t.Fatalf("timbre %v", v)
	}
	if l := a.proj.Pat[0].S[0][4].Locks; len(l) != 1 || l[0].V != 0.31 {
		t.Fatalf("automation %v", l)
	}
	for i := 0; i < 3; i++ {
		p := a.pslot(a.slotIdx(i)).Path
		if _, ok := a.relIn(dir, p); !ok {
			t.Fatalf("pad %d plays %q, not from the folder", i+1, p)
		}
	}
	if a.pslot(a.slotIdx(1)).Start != 0.1 {
		t.Fatalf("chop: %+v", a.pslot(a.slotIdx(1)))
	}

	// the .fmstep alone finds its samples where they came from on the card...
	light := filepath.Join(t.TempDir(), "NIGHT DRIVE.fmstep")
	b, _ := os.ReadFile(projFileIn(dir))
	os.WriteFile(light, b, 0644)
	_, kit, missing, err := projUnpack(light)
	if err != nil || missing != 0 || !strings.Contains(string(kit), kick) {
		t.Fatalf("alone: missing %d err %v kit %s", missing, err, kit)
	}
	// ...and says which are missing when they aren't there either
	os.Remove(take)
	os.Remove(kick)
	if _, _, missing, _ := projUnpack(light); missing != 3 {
		t.Fatalf("alone, originals gone: %d missing, want 3", missing)
	}
	if _, _, missing, _ := projUnpack(projFileIn(dir)); missing != 0 {
		t.Fatalf("the folder needs nothing outside it: %d missing", missing)
	}

	// another slot (or another project) of the same name gets its own folder
	a.projSaveSlot(4)
	projWait(t)
	if _, err := os.Stat(projFileIn(filepath.Join(sd, "FMSTEP", "PROJECTS", "NIGHT DRIVE 2"))); err != nil {
		t.Fatalf("slot 4: %v", err)
	}
	// and its pads, already in folder 1, were copied into its own
	if _, err := os.Stat(filepath.Join(sd, "FMSTEP", "PROJECTS", "NIGHT DRIVE 2", "samples", "kick.wav")); err != nil {
		t.Fatalf("slot 4's samples: %v", err)
	}

	// a slot saved before 0.20.0 still shows and loads
	old := seq.New()
	old.Name = "OLD ONE"
	old.Save(seq.SlotPath(a.projectsDir(), 5))
	if n := a.slotNames()[4]; n != "OLD ONE" {
		t.Fatalf("old slot: %q", n)
	}
	a.onProjectPad(4)
	if a.proj.Name != "OLD ONE" || a.sq.projDir != "" {
		t.Fatalf("old slot loaded %q dir %q", a.proj.Name, a.sq.projDir)
	}

	// SAMPLE SELECT lists the .fmstep as a project and opens it
	a.pui.bdir, a.pui.bents = dir, nil
	for i := 0; i < 100 && (a.pui.bents == nil || a.pui.bwait); i++ {
		a.browseScan()
		time.Sleep(5 * time.Millisecond)
	}
	var pe *browseEnt
	for i, e := range a.pui.bents {
		if e.proj {
			pe = &a.pui.bents[i]
		}
	}
	if pe == nil || !pe.kit {
		t.Fatalf("not listed: %+v", a.pui.bents)
	}
	a.samplerOpen(smpTape)
	a.pui.bdir, a.pui.bents = dir, nil
	for i := 0; i < 100 && (a.pui.bents == nil || a.pui.bwait); i++ {
		a.browseScan()
		time.Sleep(5 * time.Millisecond)
	}
	for i, e := range a.pui.bents {
		if e.proj {
			a.pui.bidx = i
		}
	}
	shotPNG(t, a, "v0200-open")
	a.projOpenBrowsed(pe.path)
	if a.proj.Name != "NIGHT DRIVE" || a.sq.projSlot != 3 {
		t.Fatalf("opened %q slot %d", a.proj.Name, a.sq.projSlot)
	}
}

func TestFolderName(t *testing.T) {
	for in, want := range map[string]string{"night drive": "NIGHT DRIVE", "A/B: C?": "A-B- C-", "  ": "PROJECT", "..": "PROJECT"} {
		if got := folderName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
