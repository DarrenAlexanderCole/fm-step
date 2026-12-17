package main

// projfolder.go (0.20.0): a project is a folder.
//
//	FMSTEP/PROJECTS/NIGHT DRIVE/
//	  NIGHT DRIVE.fmstep   the project: every track's instrument and settings,
//	                       the patterns and their automation, the song, the
//	                       mixer and rack, and the pads (which sound, chops,
//	                       trims, envelopes, groups); small, and opens alone
//	  samples/             a copy of every sample the pads use
//	  mixtape/             a copy of every MIXTAPE take the pads use
//	  README.txt
//
// Paths in the .fmstep are relative to it ("samples/kick.wav"), so the
// folder travels. It also remembers where each copy came from on the card,
// so the .fmstep alone (no samples next to it) still finds its sounds on
// the card they were made on; anywhere else those pads show as missing.
//
// Saving copies a sample into the folder the first time the project uses it
// (in the background); later saves only write the .fmstep. Nothing in the
// folder is ever deleted. The 16 PROJECT SLOTS point at folders
// (user/projects/slots.json); slots saved before 0.20.0 still load, and
// become folders when saved again. SAMPLE SELECT opens any .fmstep, and
// EXPORT writes the same folder to FMSTEP/EXPORT as a copy that stays put.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fmstep/internal/seq"
)

const projExt = ".fmstep"

// projFile: what a .fmstep holds
type projFile struct {
	Fmstep  string            `json:"fmstep"` // "project"
	Format  int               `json:"format"`
	Version string            `json:"version"`
	Saved   string            `json:"saved,omitempty"`
	Name    string            `json:"name"`
	Project json.RawMessage   `json:"project"`
	Kit     json.RawMessage   `json:"kit"`
	From    map[string]string `json:"from,omitempty"` // a copy in the folder -> where it came from on the card
}

type projKit struct {
	Version string             `json:"version"`
	Pads    map[string]padSlot `json:"pads"`
	Keys    map[string]string  `json:"keys,omitempty"`
}

// a sample to copy into a project folder
type projCopy struct{ src, dst string }

// the copying, one folder at a time, off the UI loop
var projCopying struct {
	mu   sync.Mutex
	busy atomic.Int32
}

func (a *app) projRoot() string {
	return filepath.Join(os.Getenv("FMSTEP_SD"), "FMSTEP", "PROJECTS")
}

// folderName: a name the card takes
func folderName(n string) string {
	n = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < ' ' {
			return '-'
		}
		return r
	}, strings.ToUpper(strings.TrimSpace(n)))
	n = strings.Trim(n, ". ")
	if n == "" {
		n = "PROJECT"
	}
	return n
}

// samePath: a and b are the same place (through links too)
func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	ea, err1 := filepath.EvalSymlinks(a)
	eb, err2 := filepath.EvalSymlinks(b)
	return err1 == nil && err2 == nil && ea == eb
}

// projFileIn: the .fmstep in folder dir
func projFileIn(dir string) string { return filepath.Join(dir, filepath.Base(dir)+projExt) }

// isTakePath: a MIXTAPE take (it goes to mixtape/ in the folder)
func isTakePath(p string) bool {
	for _, el := range strings.Split(filepath.ToSlash(filepath.Dir(p)), "/") {
		if strings.EqualFold(el, "MIXTAPE") {
			return true
		}
	}
	return false
}

// relIn: p's path inside folder dir ("samples/kick.wav"), if it is in it.
// The card is reached two ways on HS Boot (FMSTEP_SD's link and the card
// itself), so both are tried.
func (a *app) relIn(dir, p string) (string, bool) {
	dirs := []string{dir}
	if r := os.Getenv("FMSTEP_SD"); r != "" {
		sd, card := filepath.Join(r, "FMSTEP"), filepath.Join(a.cardRoot(), "FMSTEP")
		if strings.HasPrefix(dir, sd) {
			dirs = append(dirs, card+strings.TrimPrefix(dir, sd))
		}
	}
	if d, err := filepath.EvalSymlinks(dir); err == nil {
		dirs = append(dirs, d)
	}
	ps := []string{p}
	if q, err := filepath.EvalSymlinks(p); err == nil {
		ps = append(ps, q)
	}
	for _, d := range dirs {
		for _, q := range ps {
			if r, err := filepath.Rel(d, q); err == nil && r != "." && !strings.HasPrefix(r, "..") {
				return filepath.ToSlash(r), true
			}
		}
	}
	return "", false
}

// projPack: the project as a .fmstep for folder dir, and the samples to copy
// into it. prev is the From of the .fmstep already there (so a sample keeps
// its name in the folder from one save to the next).
func (a *app) projPack(dir string, prev map[string]string) ([]byte, []projCopy, error) {
	pj, err := a.proj.JSON()
	if err != nil {
		return nil, nil, err
	}
	a.padsInit()
	var k projKit
	json.Unmarshal(a.kitJSON(), &k)
	from := map[string]string{}
	bySrc := map[string]string{} // this save: a source -> its name in the folder
	taken := map[string]bool{}   // names used (lower case)
	var copies []projCopy
	keys := make([]string, 0, len(k.Pads))
	for key := range k.Pads {
		keys = append(keys, key)
	}
	sort.Strings(keys) // the same names each time for the same pads
	// pads already playing from the folder keep their files
	for _, key := range keys {
		s := k.Pads[key]
		if rel, ok := a.relIn(dir, s.Path); ok {
			taken[strings.ToLower(rel)] = true
			if prev[rel] != "" {
				from[rel] = prev[rel]
			}
		}
	}
	for _, key := range keys {
		s := k.Pads[key]
		if rel, ok := a.relIn(dir, s.Path); ok {
			s.Path = rel
			k.Pads[key] = s
			continue
		}
		src := s.Path
		rel, ok := bySrc[src]
		if !ok {
			for r, f := range prev { // the name it had last time
				if f == src && !taken[strings.ToLower(r)] {
					rel, ok = r, true
					break
				}
			}
		}
		if !ok {
			sub := "samples"
			if isTakePath(src) {
				sub = "mixtape"
			}
			ext := filepath.Ext(src)
			stem := strings.TrimSuffix(filepath.Base(src), ext)
			for i := 1; ; i++ {
				name := stem + ext
				if i > 1 {
					name = fmt.Sprintf("%s %d%s", stem, i, ext)
				}
				rel = sub + "/" + name
				if taken[strings.ToLower(rel)] {
					continue
				}
				// a file of that name already in the folder, from somewhere else
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err == nil && prev[rel] != src {
					continue
				}
				break
			}
		}
		if _, done := bySrc[src]; !done {
			bySrc[src] = rel
			taken[strings.ToLower(rel)] = true
			copies = append(copies, projCopy{src, filepath.Join(dir, filepath.FromSlash(rel))})
		}
		from[rel] = src
		s.Path = rel
		k.Pads[key] = s
	}
	kb, _ := json.Marshal(k)
	f := projFile{Fmstep: "project", Format: 1, Version: appVersion, Saved: wall.now().Format("2006-01-02 15:04"),
		Name: a.proj.Name, Project: json.RawMessage(pj), Kit: kb, From: from}
	b, err := json.MarshalIndent(f, "", " ")
	return b, copies, err
}

// projReadFile: a .fmstep
func projReadFile(path string) (*projFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f projFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if f.Fmstep != "project" || len(f.Project) == 0 {
		return nil, fmt.Errorf("not an FM-STEP project")
	}
	return &f, nil
}

// projUnpack: the project and its pads from a .fmstep, each pad's sample
// found next to it, or where it came from on this card. missing: pads whose
// sample is in neither place.
func projUnpack(path string) (*seq.Project, []byte, int, error) {
	f, err := projReadFile(path)
	if err != nil {
		return nil, nil, 0, err
	}
	p := seq.New()
	if err := json.Unmarshal(f.Project, p); err != nil {
		return nil, nil, 0, err
	}
	var k projKit
	if len(f.Kit) > 0 {
		json.Unmarshal(f.Kit, &k)
	}
	dir, missing := filepath.Dir(path), 0
	for key, s := range k.Pads {
		if s.Path == "" || filepath.IsAbs(s.Path) {
			continue
		}
		here := filepath.Join(dir, filepath.FromSlash(s.Path))
		if _, err := os.Stat(here); err != nil {
			src := f.From[s.Path]
			if _, err := os.Stat(src); src == "" || err != nil {
				missing++
			}
			if src != "" {
				here = src // there, or at least where it came from (a later save still knows)
			}
		}
		s.Path = here
		k.Pads[key] = s
	}
	if k.Pads == nil {
		k.Pads = map[string]padSlot{}
	}
	kb, _ := json.Marshal(k)
	return p, kb, missing, nil
}

// projWriteFolder: the .fmstep (on the spot) and the copies (in the
// background); done gets what to say when the copies are in
func (a *app) projWriteFolder(dir string, file []byte, copies []projCopy, readme string, done func(copied, missing int, mb float64)) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err := writeAtomic(projFileIn(dir), file, true); err != nil {
		return err
	}
	if readme != "" {
		writeAtomic(filepath.Join(dir, "README.txt"), []byte(readme), false)
	}
	a.projCopyAsync(dir, copies, done)
	return nil
}

// projCopyAsync: the copies, off the UI loop, one folder at a time; done says
// how it went (0.20.1: the stock MPC export copies this way too)
func (a *app) projCopyAsync(dir string, copies []projCopy, done func(copied, missing int, mb float64)) {
	logf := a.log
	projCopying.busy.Add(1)
	go func() {
		defer projCopying.busy.Add(-1)
		projCopying.mu.Lock()
		defer projCopying.mu.Unlock()
		copied, missing, bytes := 0, 0, int64(0)
		for _, c := range copies {
			st, err := os.Stat(c.src)
			if err != nil {
				missing++
				logf("PROJECT_SAMPLE_MISSING %q", c.src)
				continue
			}
			if dt, err := os.Stat(c.dst); err == nil && dt.Size() == st.Size() {
				continue // already in the folder
			}
			os.MkdirAll(filepath.Dir(c.dst), 0755)
			n, err := copyFile(c.src, c.dst)
			if err != nil {
				missing++
				logf("PROJECT_COPY_FAILED %q %v", c.src, err)
				continue
			}
			copied++
			bytes += n
		}
		logf("PROJECT_FOLDER dir=%q copied=%d missing=%d mb=%.1f", dir, copied, missing, float64(bytes)/1e6)
		if done != nil {
			done(copied, missing, float64(bytes)/1e6)
		}
	}()
}

const projReadme = `FM-STEP project: %s
Saved by FM-STEP %s.

  %s   the project: instruments and their settings,
                  patterns and automation, song, mixer, and the pads
  samples/        a copy of every sample the pads use
  mixtape/        a copy of every MIXTAPE take the pads use

Copy the whole folder to carry everything. The .fmstep alone is small: it
holds everything but the audio. On the card it was made on, it still finds
its samples where they came from; anywhere else those pads show as missing.

On the MPC: SAMPLE SELECT > FMSTEP > PROJECTS > this folder, and open the
.fmstep. On a computer the WAVs are ordinary 48 kHz WAV files.
`

// ---------------------------------------------------------------- slots

type slotRef struct {
	Dir  string `json:"dir"` // the folder's name in FMSTEP/PROJECTS
	Name string `json:"name"`
}

func (a *app) slotsPath() string { return filepath.Join(a.projectsDir(), "slots.json") }

func (a *app) slotsRead() map[int]slotRef {
	m := map[int]slotRef{}
	b, err := os.ReadFile(a.slotsPath())
	if err != nil {
		return m
	}
	var raw map[string]slotRef
	if json.Unmarshal(b, &raw) != nil {
		return m
	}
	for k, v := range raw {
		if n, err := strconv.Atoi(k); err == nil && n >= 1 && n <= 16 && v.Dir != "" {
			m[n] = v
		}
	}
	return m
}

func (a *app) slotsWrite(m map[int]slotRef) {
	raw := map[string]slotRef{}
	for n, v := range m {
		raw[strconv.Itoa(n)] = v
	}
	b, _ := json.MarshalIndent(raw, "", "  ")
	writeAtomic(a.slotsPath(), b, true)
}

// slotFolder: slot n's folder, if it is one and is still there
func (a *app) slotFolder(n int) (string, bool) {
	r, ok := a.slotsRead()[n]
	if !ok {
		return "", false
	}
	dir := filepath.Join(a.projRoot(), r.Dir)
	if _, err := os.Stat(projFileIn(dir)); err != nil {
		return "", false
	}
	return dir, true
}

// slotNames: the 16 slots' project names (folders, or the files before 0.20.0)
func (a *app) slotNames() [16]string {
	var names [16]string
	refs := a.slotsRead()
	for i := range names {
		if r, ok := refs[i+1]; ok {
			if _, err := os.Stat(projFileIn(filepath.Join(a.projRoot(), r.Dir))); err == nil {
				names[i] = r.Name
				continue
			}
		}
		if p, err := seq.Load(seq.SlotPath(a.projectsDir(), i+1)); err == nil {
			names[i] = p.Name
		}
	}
	return names
}

// projSaveSlot: SAVE to slot n: the project's folder, and the slot pointing
// at it. The folder is the project's name; a project saved to a second slot,
// or another project of the same name, gets a folder of its own ("NAME 2").
func (a *app) projSaveSlot(n int) {
	if a.proj.Name == "" || a.proj.Name == "NEW PROJECT" || a.proj.Name == "STARTER GROOVES" {
		a.proj.Name = strings.ToUpper(wall.now().Format("Jan 2 3:04 PM")) // 0.12.5: unnamed: when it was saved
	}
	refs := a.slotsRead()
	base := folderName(a.proj.Name)
	dir := ""
	for i := 1; ; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s %d", base, i)
		}
		cand := filepath.Join(a.projRoot(), name)
		if r, ok := refs[n]; ok && r.Dir == name {
			dir = cand // this slot's own folder
			break
		}
		owned := false // another slot's folder
		for m, r := range refs {
			owned = owned || (m != n && r.Dir == name)
		}
		if owned {
			continue
		}
		if samePath(cand, a.sq.projDir) {
			dir = cand // the folder it was opened from
			break
		}
		if _, err := os.Stat(cand); err == nil {
			continue // someone else's
		}
		dir = cand
		break
	}
	var prev map[string]string
	if f, err := projReadFile(projFileIn(dir)); err == nil {
		prev = f.From
	}
	file, copies, err := a.projPack(dir, prev)
	if err == nil {
		readme := fmt.Sprintf(projReadme, filepath.Base(dir), appVersion, filepath.Base(dir)+projExt)
		name := a.proj.Name
		err = a.projWriteFolder(dir, file, copies, readme, func(copied, missing int, mb float64) {
			if copied == 0 && missing == 0 {
				return
			}
			m := fmt.Sprintf("%s  ·  %d NEW SAMPLES IN ITS FOLDER (%.0f MB)", name, copied, mb)
			if missing > 0 {
				m = fmt.Sprintf("%s  ·  %d SAMPLES NOT FOUND (SEE THE LOG)", name, missing)
			}
			exportRun.done.Store(&m)
		})
	}
	if err != nil {
		a.say("SAVE FAILED")
		a.log("PROJECT_SAVE_FAILED slot=%d err=%v", n, err)
		return
	}
	refs[n] = slotRef{Dir: filepath.Base(dir), Name: a.proj.Name}
	a.slotsWrite(refs)
	a.sq.projSlot, a.sq.projNames[n-1], a.sq.projDir = n, a.proj.Name, dir
	a.saveSession()
	msg := fmt.Sprintf("SAVED TO SLOT %d: %s  ·  %d SAMPLE PADS", n, a.proj.Name, a.padsUsed())
	if len(copies) > 0 {
		msg += "  ·  COPYING SAMPLES"
	}
	a.say(msg)
	a.log("PROJECT_SAVED slot=%d name=%q dir=%q pads=%d copies=%d", n, a.proj.Name, dir, a.padsUsed(), len(copies))
}

// projOpen: a .fmstep becomes the project (a copy of the one open goes to
// projects/before_load first)
func (a *app) projOpen(path string) (string, bool) {
	p, kit, missing, err := projUnpack(path)
	if err != nil {
		a.log("PROJECT_OPEN_FAILED %q %v", path, err)
		return "CAN'T READ THAT PROJECT", false
	}
	bl := filepath.Join(a.projectsDir(), "before_load.json")
	a.proj.Save(bl) // safety copy
	cio.Write(kitSide(bl), a.kitJSON(), false, nil)
	a.setProject(p)
	cio.Flush(time.Second, nil)
	a.kitReplace(kit)
	a.sq.projDir = filepath.Dir(path)
	a.sq.projSlot = 0
	for n, r := range a.slotsRead() { // a slot's folder: that slot
		if samePath(filepath.Join(a.projRoot(), r.Dir), a.sq.projDir) {
			a.sq.projSlot = n
		}
	}
	a.log("PROJECT_OPENED %q pads=%d missing=%d", path, a.padsUsed(), missing)
	msg := fmt.Sprintf("%s  ·  %d SAMPLE PADS", p.Name, a.padsUsed())
	if missing > 0 {
		msg += fmt.Sprintf("  ·  %d MISSING", missing)
	}
	return msg, true
}

// projOpenBrowsed: SAMPLE SELECT on a .fmstep
func (a *app) projOpenBrowsed(path string) {
	msg, ok := a.projOpen(path)
	if !ok {
		a.say(msg)
		return
	}
	a.sq.projDirty = true
	if a.smp.view != smpOff {
		a.smpLeave()
	}
	a.setMode(modeStep)
	a.say("OPENED " + msg)
}
