package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 0.16.4 EXPORT · PROJECT FOLDER: the project, its pads and a copy of every
// WAV they use go to FMSTEP/EXPORT/<name>; its kit.json loads back from the
// folder after the takes are gone
func TestExportProjectFolder(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	a.padsInit()
	a.proj.Name = "DUB SUB"
	takes := filepath.Join(sd, "FMSTEP", "MIXTAPE")
	other := filepath.Join(sd, "FMSTEP", "samples", "old")
	os.MkdirAll(takes, 0755)
	os.MkdirAll(other, 0755)
	t1, t2 := filepath.Join(takes, "take 001.wav"), filepath.Join(other, "take 001.wav")
	writeTestWav(t, t1, 48000)
	writeTestWav(t, t2, 24000)
	for i, p := range []string{t1, t1, t2} { // two chops of one take, and another file of the same name
		s := a.pslot(a.slotIdx(i))
		s.Path, s.Start, s.Len, s.In, s.Out = p, float64(i)*0.1, 0.1, 0, 1
	}
	gone := a.pslot(a.slotIdx(3))
	gone.Path, gone.Len, gone.In, gone.Out = filepath.Join(takes, "deleted.wav"), 1, 0, 1
	a.utilExport()
	for i := 0; exportRun.busy.Load() && i < 200; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	projWait(t)
	a.exportTick()
	dir := filepath.Join(sd, "FMSTEP", "EXPORT", "DUB SUB")
	// 0.20.0: the same folder a save makes
	for _, f := range []string{"DUB SUB.fmstep", "README.txt", "mixtape/take 001.wav", "samples/take 001.wav"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("no %s: %v", f, err)
		}
	}
	if !strings.Contains(a.status, "1 SAMPLES NOT FOUND") {
		t.Fatalf("said %q", a.status)
	}
	// the takes go; the exported project still opens whole, from its folder
	os.Remove(t1)
	os.Remove(t2)
	_, kit, missing, err := projUnpack(projFileIn(dir))
	if err != nil || missing != 1 { // only the one that was never there
		t.Fatalf("missing %d err %v", missing, err)
	}
	if !a.kitApply(kit) {
		t.Fatal("its pads don't load")
	}
	for i := 0; i < 3; i++ {
		if _, err := os.Stat(a.pslot(a.slotIdx(i)).Path); err != nil {
			t.Fatalf("pad %d: %v", i+1, err)
		}
	}
	if a.pslot(a.slotIdx(0)).Path != a.pslot(a.slotIdx(1)).Path || a.pslot(a.slotIdx(1)).Start != 0.1 {
		t.Fatalf("chops of one take: %+v", a.pslot(a.slotIdx(1)))
	}
	// SAMPLE SELECT lists the folder's kit.json as a kit
	a.pui.bdir, a.pui.bents = dir, nil
	for i := 0; i < 100 && (a.pui.bents == nil || a.pui.bwait); i++ {
		a.browseScan()
		time.Sleep(5 * time.Millisecond)
	}
	found := false
	for _, e := range a.pui.bents {
		found = found || (e.proj && e.name == "DUB SUB.fmstep")
	}
	if !found {
		t.Fatalf("the project not listed: %+v", a.pui.bents)
	}
	// a second export of the same name goes next to it
	a.utilExport()
	for i := 0; exportRun.busy.Load() && i < 200; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(dir + " 2"); err != nil {
		t.Fatalf("second export: %v", err)
	}
}
