package main

// export.go (0.16.4): EXPORT · PROJECT FOLDER (UTILITY). The project goes
// to FMSTEP/EXPORT/<its name> as a folder that travels on its own. Since
// 0.20.0 it is the same folder a save makes (projfolder.go): <name>.fmstep,
// samples/, mixtape/. The copies are made off the UI loop; the screen says
// when it is done. Folders exported before 0.20.0 (project.json, kit.json)
// still load their pads: SAMPLE SELECT loads such a kit.json as a kit.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

// exportRun: the copy in the background; done holds what to say at the end
var exportRun struct {
	busy atomic.Bool
	done atomic.Pointer[string]
}

func (a *app) exportDir() string {
	return filepath.Join(os.Getenv("FMSTEP_SD"), "FMSTEP", "EXPORT")
}

// exportName: the folder's name: the project's own, or the date and time
func (a *app) exportName(now time.Time) string {
	n := folderName(a.proj.Name)
	if projDefaultName(a.proj.Name) {
		n = "PROJECT " + now.Format("2006-01-02 1504")
	}
	base := filepath.Join(a.exportDir(), n)
	p := base
	for i := 2; ; i++ {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
		p = fmt.Sprintf("%s %d", base, i)
	}
}

// utilExport: EXPORT · PROJECT FOLDER (0.20.0: the same folder a save
// makes, a copy in FMSTEP/EXPORT that stays as it is)
func (a *app) utilExport() {
	if exportRun.busy.Load() {
		a.say("EXPORT  ·  STILL COPYING THE LAST ONE")
		return
	}
	dir := a.exportName(time.Now())
	title := filepath.Base(dir)
	file, copies, err := a.projPack(dir, nil)
	if err != nil {
		a.say("EXPORT  ·  COULDN'T WRITE THE PROJECT")
		return
	}
	exportRun.busy.Store(true)
	readme := fmt.Sprintf(projReadme, title, appVersion, title+projExt)
	err = a.projWriteFolder(dir, file, copies, readme, func(copied, missing int, mb float64) {
		m := fmt.Sprintf("EXPORTED TO FMSTEP/EXPORT/%s  ·  %d SAMPLES, %.0f MB", title, copied, mb)
		if missing > 0 {
			m = fmt.Sprintf("EXPORTED TO FMSTEP/EXPORT/%s  ·  %d SAMPLES NOT FOUND (SEE THE LOG)", title, missing)
		}
		exportRun.done.Store(&m)
		exportRun.busy.Store(false)
	})
	if err != nil {
		exportRun.busy.Store(false)
		a.log("EXPORT_FAILED %v", err)
		a.say("EXPORT FAILED: CAN'T WRITE TO THE CARD")
		return
	}
	a.say(fmt.Sprintf("EXPORTING %s  ·  %d SAMPLES", title, len(copies)))
	a.log("EXPORT_START dir=%q samples=%d", dir, len(copies))
}

// copyFile: src to dst, synced (tmp + rename, as the other card writes)
func copyFile(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return 0, err
	}
	return n, os.Rename(tmp, dst)
}

// exportTick: the main loop: say so when an export is done
func (a *app) exportTick() {
	if m := exportRun.done.Swap(nil); m != nil {
		a.say(*m)
		a.dirty = true
	}
}

// kitFromFolder (0.16.4): pads whose path is relative (an exported kit)
// take their samples from next to the kit file
func (a *app) kitFromFolder(kitPath string) {
	dir := filepath.Dir(kitPath)
	for i := range a.pads.s {
		if p := a.pads.s[i].Path; p != "" && !filepath.IsAbs(p) {
			a.pads.s[i].Path = filepath.Join(dir, filepath.FromSlash(p))
		}
	}
}
