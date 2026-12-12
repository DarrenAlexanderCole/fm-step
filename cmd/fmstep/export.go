package main

// export.go (0.16.4): EXPORT · PROJECT FOLDER (UTILITY). The project goes
// to FMSTEP/EXPORT/<its name> as a folder that travels on its own:
//
//	project.json   the patterns, song, mixer and sounds
//	kit.json       the pads (which sound, chops, trims, envelopes); its
//	               paths point into samples/, next to it
//	samples/       a copy of every WAV a pad uses (MIXTAPE takes, chops,
//	               samples), so deleting a take later keeps the project whole
//	README.txt     what is in it
//
// The copies are made off the UI loop (a long take is tens of MB on the
// card); the screen says when it is done. SAMPLE SELECT loads the folder's
// kit.json as a kit (its samples come from the folder).

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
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
	n := strings.ToUpper(strings.TrimSpace(a.proj.Name))
	if projDefaultName(a.proj.Name) {
		n = "PROJECT " + now.Format("2006-01-02 1504")
	}
	n = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < ' ' {
			return '-'
		}
		return r
	}, n)
	base := filepath.Join(a.exportDir(), n)
	p := base
	for i := 2; ; i++ {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
		p = fmt.Sprintf("%s %d", base, i)
	}
}

// exportKit: the pads as kit.json with each path made "samples/<file>",
// and the files to copy there (source -> name in samples/)
func (a *app) exportKit() ([]byte, map[string]string) {
	var k struct {
		Version string             `json:"version"`
		Pads    map[string]padSlot `json:"pads"`
		Keys    map[string]string  `json:"keys,omitempty"`
	}
	json.Unmarshal(a.kitJSON(), &k)
	copies, taken := map[string]string{}, map[string]bool{}
	keys := make([]string, 0, len(k.Pads))
	for key := range k.Pads {
		keys = append(keys, key)
	}
	sort.Strings(keys) // the same names each time for the same pads
	for _, key := range keys {
		s := k.Pads[key]
		name, ok := copies[s.Path]
		if !ok {
			ext := filepath.Ext(s.Path)
			stem := strings.TrimSuffix(filepath.Base(s.Path), ext)
			name = stem + ext
			for i := 2; taken[strings.ToLower(name)]; i++ { // two takes both called take 001.wav
				name = fmt.Sprintf("%s %d%s", stem, i, ext)
			}
			taken[strings.ToLower(name)] = true
			copies[s.Path] = name
		}
		s.Path = "samples/" + name
		k.Pads[key] = s
	}
	b, _ := json.MarshalIndent(k, "", "  ")
	return b, copies
}

const exportReadme = `FM-STEP project folder

%s, exported by FM-STEP %s on %s.

  project.json   the patterns, song, mixer and sounds
  kit.json       the pads: which sound, chops, trims, envelopes
  samples/       a copy of every WAV the pads use (%d)

On the MPC: SAMPLE SELECT, go to FMSTEP > EXPORT > this folder and load
kit.json to bring the pads back, with the samples from this folder.
On a computer: the WAVs in samples/ are ordinary 48 kHz WAV files.
`

// utilExport: EXPORT · PROJECT FOLDER
func (a *app) utilExport() {
	if exportRun.busy.Load() {
		a.say("EXPORT  ·  STILL COPYING THE LAST ONE")
		return
	}
	now := time.Now()
	dir := a.exportName(now)
	pj, err := a.proj.JSON()
	if err != nil {
		a.say("EXPORT  ·  COULDN'T WRITE THE PROJECT")
		return
	}
	kit, copies := a.exportKit()
	title := strings.ToUpper(filepath.Base(dir))
	readme := fmt.Sprintf(exportReadme, title, appVersion, now.Format("2 Jan 2006 15:04"), len(copies))
	exportRun.busy.Store(true)
	a.say(fmt.Sprintf("EXPORTING %s  ·  %d SAMPLES", title, len(copies)))
	a.log("EXPORT_START dir=%q samples=%d", dir, len(copies))
	logf := a.log
	go func() {
		defer exportRun.busy.Store(false)
		msg := exportWrite(dir, pj, kit, []byte(readme), copies, logf)
		exportRun.done.Store(&msg)
	}()
}

// exportWrite: the folder, off the UI loop; what to say when it is done
func exportWrite(dir string, pj, kit, readme []byte, copies map[string]string, logf func(string, ...any)) string {
	title := strings.ToUpper(filepath.Base(dir))
	if err := os.MkdirAll(filepath.Join(dir, "samples"), 0755); err != nil {
		logf("EXPORT_FAILED %v", err)
		return "EXPORT FAILED: CAN'T WRITE TO THE CARD"
	}
	missing, bytes := 0, int64(0)
	for src, name := range copies {
		n, err := copyFile(src, filepath.Join(dir, "samples", name))
		if err != nil {
			missing++
			logf("EXPORT_MISSING %q %v", src, err)
			continue
		}
		bytes += n
	}
	for name, b := range map[string][]byte{"project.json": pj, "kit.json": kit, "README.txt": readme} {
		if err := writeAtomic(filepath.Join(dir, name), b, true); err != nil {
			logf("EXPORT_FAILED %s %v", name, err)
			return "EXPORT FAILED: CAN'T WRITE TO THE CARD"
		}
	}
	logf("EXPORT_DONE dir=%q samples=%d missing=%d mb=%.1f", dir, len(copies)-missing, missing, float64(bytes)/1e6)
	if missing > 0 {
		return fmt.Sprintf("EXPORTED TO FMSTEP/EXPORT/%s  ·  %d SAMPLES NOT FOUND (SEE THE LOG)", title, missing)
	}
	return fmt.Sprintf("EXPORTED TO FMSTEP/EXPORT/%s  ·  %d SAMPLES, %.0f MB", title, len(copies), float64(bytes)/1e6)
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
