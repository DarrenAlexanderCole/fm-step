package main

// xpj.go (0.20.1): EXPORT · STOCK MPC PROJECT (UTILITY). The project as a
// project the MPC's own software opens: FMSTEP/EXPORT/<NAME> MPC/ holds
// <NAME>.xpj and <NAME>_[ProjectData]/ with the WAVs, as the MPC saves them.
//
// An .xpj (firmware 1.3.0.12) is gzip: five lines (ACVS, the firmware, ...)
// and then one JSON object. The programs live inside it. The export starts
// from a project the MPC Sample saved itself (xpj_template.json.gz, made by
// tools/xpj_template.py) and fills in only what FM-STEP has:
//
//   - each sample track (9-16) with pads becomes a drum track. Pad p (bank*16
//     + pad) is the MPC's pad p, note 36 + p. A pad's part of its sound is the
//     layer's slice (Start/End in frames of the WAV), so chops of one take
//     stay one WAV. Its tune, level, pan, mute group and voices come along.
//   - each pattern with notes on those tracks becomes a sequence (A1, A2...),
//     960 pulses a beat, a step a 16th (240). Swing and micro timing are
//     played into the notes' times; gate is the length.
//   - KEY notes (a pad played up and down the keys) get pads of their own at
//     the top of the program, the pad tuned to each note.
//
// Synth tracks are not sounds the MPC has; bouncing them to audio is the
// next step. Pad envelopes, FX and reverse don't come along yet.

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"fmstep/internal/seq"
)

//go:embed xpj_template.json.gz
var xpjTemplate []byte

const (
	xpjHeader = "ACVS\n1.3.0.12\nSerialisableProjectData\njson\nLinux\n"
	xpjBeat   = 960                // pulses a beat
	xpjStep   = 240                // a 16th
	xpjVol0   = 0.7079457640647888 // the MPC's pad volume as it comes (-3 dB)
)

// an MPC note event, as the MPC writes one
const xpjNoteEv = `{"version":2,"time":0,"type":3,"channel":0,"selected":false,"muted":false,"invented":false,"note":{"version":1,"note":36,"velocity":0.8,"length":120,"probability":100,"ratchet":1,"articulation":197,"modifierValue0":0.5,"modifierActiveState0":false,"modifierValue1":0.5,"modifierActiveState1":false,"modifierValue2":0.0,"modifierActiveState2":false,"modifierValue3":0.0,"modifierActiveState3":false,"modifierValue4":0.0,"modifierActiveState4":false,"modifierValue5":0.5,"modifierActiveState5":false,"modifierValue6":1.0,"modifierActiveState6":false,"modifierValue7":0.0,"modifierActiveState7":false,"modifierValue8":0.0,"modifierActiveState8":false,"modifierValue9":0.0,"modifierActiveState9":false,"modifierValue10":0.0,"modifierActiveState10":false,"modifierValue11":0.0,"modifierActiveState11":false,"modifierValue12":0.0,"modifierActiveState12":false,"modifierValue13":0.0,"modifierActiveState13":false,"modifierValue14":0.0,"modifierActiveState14":false,"modifierValue15":0.0,"modifierActiveState15":false,"EnumCerealisationWrapper(selectedModifierType)":"Tuning (coarse)"}}`

// xpjIn: what the export reads (a copy, so it can run off the UI loop)
type xpjIn struct {
	proj  seq.Project
	pads  [padSlots]padSlot
	keys  [8]int
	tempo float64
	swing float64
}

// xpjOut: the .xpj and the WAVs it needs
type xpjOut struct {
	file                      []byte
	copies                    []projCopy
	tracks, pads, seqs, notes int
	missing                   int      // pads whose WAV couldn't be read
	left                      []string // what didn't come along, for the log
}

type xpjSample struct {
	name   string
	rate   float64
	frames int64
}

func (a *app) xpjSnapshot() *xpjIn {
	in := &xpjIn{proj: *a.proj, pads: a.pads.s, keys: a.pads.keys}
	in.tempo = a.proj.G["tempo"]
	if in.tempo <= 0 {
		in.tempo = 120
	}
	in.swing = a.proj.G["swing"]
	return in
}

// xpjPadNote: the MPC note of pad p (0..127)
func xpjPadNote(p int) int { return (36 + p) % 128 }

// xpjBuild: the project as an .xpj whose samples are in dataDir
func xpjBuild(in *xpjIn, dataDir string) (*xpjOut, error) {
	zr, err := gzip.NewReader(bytes.NewReader(xpjTemplate))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	root, err := jparse(raw)
	if err != nil {
		return nil, err
	}
	evProto, _ := jparse([]byte(xpjNoteEv))
	data := root.get("data")
	out := &xpjOut{}
	left := map[string]bool{}

	tracks := data.get("tracks")
	var drumProto *jv
	var others []*jv
	for _, t := range tracks.vals {
		if drumProto == nil && t.at("program", "type").num() == 0 {
			drumProto = t
		} else {
			others = append(others, t)
		}
	}
	if drumProto == nil {
		return nil, fmt.Errorf("xpj template: no drum track")
	}
	emptyIns := drumProto.at("program", "drum", "instruments", 0).clone()

	// the samples, one per WAV however many pads play it
	samples := map[string]*xpjSample{}
	names := map[string]bool{}
	var sampleList []*jv
	sampleOf := func(path string) *xpjSample {
		if s, ok := samples[path]; ok {
			return s
		}
		var s *xpjSample
		if f, err := os.Open(path); err == nil {
			h, ok := readWavHdr(f)
			f.Close()
			if ok && h.rate > 0 && h.frames > 0 {
				base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
				n := base
				for i := 2; names[strings.ToLower(n)]; i++ {
					n = fmt.Sprintf("%s %d", base, i)
				}
				names[strings.ToLower(n)] = true
				s = &xpjSample{name: n, rate: h.rate, frames: h.frames}
				out.copies = append(out.copies, projCopy{path, filepath.Join(dataDir, n+".wav")})
				sampleList = append(sampleList, xpjSampleEntry(n))
			}
		}
		samples[path] = s
		return s
	}

	// a pad: an empty instrument with the slot's sound on its first layer
	padIns := func(s *padSlot, semis float64) *jv {
		sm := sampleOf(s.Path)
		if sm == nil {
			out.missing++
			return nil
		}
		total := float64(sm.frames) / sm.rate
		take := s.Len
		if take <= 0 {
			take = math.Min(total-s.Start, padMaxSecs)
		}
		st := int64(math.Round((s.Start + s.In*take) * sm.rate))
		en := int64(math.Round((s.Start + s.Out*take) * sm.rate))
		st = max(0, min(sm.frames-1, st))
		en = max(st+1, min(sm.frames-1, en))
		ins := emptyIns.clone()
		l := ins.at("layersv", 0)
		l.setStr("sampleName", sm.name)
		l.setStr("sampleFile", sm.name+".wav")
		si := l.get("sliceInfo")
		si.set("Start", jint(int(st)))
		si.set("End", jint(int(en)))
		si.set("LoopStart", jint(int(st)))
		for i := 1; i < len(ins.get("layersv").vals); i++ {
			ins.at("layersv", i).setInt("sliceIndex", 128) // as the MPC marks the unused layers of a pad that plays
		}
		cents := math.Round((s.Pitch+semis)*100 + s.Fine)
		coarse := math.Round(cents / 100)
		l.setInt("coarseTune", int(coarse))
		l.setInt("fineTune", int(cents-coarse*100))
		vol := xpjVol0 * s.Level / 0.8
		if s.Trim > 0 {
			vol *= s.Trim
		}
		mx := ins.get("mixable")
		mx.setNum("volume", math.Max(0, math.Min(1, vol)))
		mx.setNum("pan", math.Max(0, math.Min(1, s.Pan)))
		ins.setInt("whichMuteGroup", s.Group)
		ins.setBool("monophonic", s.Poly <= 1)
		ins.setInt("polyphony", max(1, s.Poly))
		if s.Rev {
			left["a reversed pad plays forward"] = true
		}
		if s.Fx != nil {
			left["pad FX"] = true
		}
		return ins
	}

	type trk struct {
		t     int // FM-STEP track (8..15)
		name  string
		node  *jv
		key   map[int]int // KEY note -> its MPC pad
		used  [128]bool
		keyAt int
	}
	var trks []*trk
	for t := seq.Synths; t < seq.Tracks; t++ {
		b := t - seq.Synths
		any := false
		for p := 0; p < trackPads; p++ {
			if !in.pads[b*trackPads+p].empty() {
				any = true
				break
			}
		}
		if !any {
			continue
		}
		tr := &trk{t: t, name: fmt.Sprintf("Track %02d", t+1), key: map[int]int{}, keyAt: 127}
		n := drumProto.clone()
		n.setStr("name", tr.name)
		n.at("program").setStr("name", tr.name)
		n.setBool("mute", in.proj.Tracks[t].Muted)
		insList := n.at("program", "drum", "instruments")
		for p := 0; p < trackPads && p < len(insList.vals); p++ {
			s := &in.pads[b*trackPads+p]
			if s.empty() {
				continue
			}
			if ins := padIns(s, 0); ins != nil {
				insList.vals[p] = ins
				tr.used[p] = true
				out.pads++
			}
		}
		tr.node = n
		trks = append(trks, tr)
	}
	if len(trks) == 0 {
		return nil, fmt.Errorf("no sample track has pads")
	}

	// a track's MPC note for a step's note (-1: none)
	noteFor := func(tr *trk, n int) int {
		if p := seq.NotePad(n); p >= 0 {
			if !tr.used[p] {
				return -1
			}
			return xpjPadNote(p)
		}
		if n < 52 || n > 127 {
			return -1
		}
		if p, ok := tr.key[n]; ok {
			return xpjPadNote(p)
		}
		k := in.keys[tr.t-seq.Synths] - 1
		if k < 0 || k >= padSlots || in.pads[k].empty() {
			left["KEY notes with no KEY pad"] = true
			return -1
		}
		for tr.keyAt >= 0 && tr.used[tr.keyAt] {
			tr.keyAt--
		}
		if tr.keyAt < 0 {
			left["KEY notes past a full program"] = true
			return -1
		}
		ins := padIns(&in.pads[k], float64(n-64))
		if ins == nil {
			return -1
		}
		p := tr.keyAt
		tr.node.at("program", "drum", "instruments").vals[p] = ins
		tr.used[p], tr.key[n] = true, p
		out.pads++
		return xpjPadNote(p)
	}

	// the sequences: each track's clip is a copy of the template's drum clip
	seqProto := data.at("sequences", 0)
	clipRow := func(sq *jv, evs map[*trk][]*jv, pulses int) {
		row := sq.at("value", "trackClipMaps", 0)
		var proto *jv
		var rest []*jv
		for _, c := range row.vals {
			if proto == nil && c.get("key").str() == drumProto.get("name").str() {
				proto = c
			} else {
				rest = append(rest, c)
			}
		}
		var clips []*jv
		for _, tr := range trks {
			c := proto.clone()
			c.setStr("key", tr.name)
			cv := c.get("value")
			cv.setStr("name", tr.name)
			cv.get("eventList").set("events", &jv{kind: 'a', vals: evs[tr]})
			clips = append(clips, c)
		}
		row.vals = append(clips, rest...)
		for _, c := range row.vals {
			cv := c.get("value")
			cv.setInt("endPulses", pulses)
			cv.setInt("loopEndPulses", pulses)
		}
	}
	var seqs []*jv
	for pi := 0; pi < seq.Patterns; pi++ {
		pat := &in.proj.Pat[pi]
		ln := max(1, min(seq.Steps, pat.Len))
		evs := map[*trk][]*jv{}
		count := 0
		for _, tr := range trks {
			type ev struct {
				t   int
				n   *jv
				ord int
			}
			var list []ev
			for s := 0; s < ln; s++ {
				st := &pat.S[tr.t][s]
				if !st.On {
					continue
				}
				off := st.Micro
				if s&1 == 1 {
					off += math.Max(0, math.Min(1, in.swing)) * 0.42
				}
				tm := int(math.Round((float64(s) + off) * xpjStep))
				tm = ((tm % (ln * xpjStep)) + ln*xpjStep) % (ln * xpjStep)
				gl := max(1, int(math.Round(st.Gate*xpjStep)))
				notes := append([]seq.Note{{N: st.Note, V: st.Vel}}, st.Ext...)
				for _, nt := range notes {
					mn := noteFor(tr, nt.N)
					if mn < 0 {
						continue
					}
					e := evProto.clone()
					e.setInt("time", tm)
					nn := e.get("note")
					nn.setInt("note", mn)
					nn.setNum("velocity", math.Max(1, math.Min(127, math.Round(nt.V*127)))/127)
					nn.setInt("length", gl)
					list = append(list, ev{tm, e, len(list)})
				}
			}
			sort.SliceStable(list, func(i, j int) bool { return list[i].t < list[j].t })
			for _, e := range list {
				evs[tr] = append(evs[tr], e.n)
			}
			count += len(list)
		}
		if count == 0 {
			continue
		}
		sq := seqProto.clone()
		sq.set("key", jint(len(seqs)))
		v := sq.get("value")
		v.setStr("name", patName(pi))
		v.setNum("bpm", in.tempo)
		bars, beats, pulses := (ln+15)/16, 4, ln*xpjStep
		switch {
		case ln%16 == 0:
		case ln%4 == 0 && ln < 16:
			bars, beats = 1, ln/4
		default:
			pulses = bars * 16 * xpjStep
			left[fmt.Sprintf("pattern %s's length (%d steps) rounded up to whole bars", patName(pi), ln)] = true
		}
		v.setInt("lengthBars", bars)
		v.setInt("loopEndBar", bars)
		v.setInt("lengthPulses", pulses)
		v.setInt("loopEndPulses", pulses)
		if ts := v.at("timeSignatureTrack", "timeSignatures", 0); ts != nil {
			ts.setInt("beatsPerBar", beats)
		}
		clipRow(sq, evs, pulses)
		seqs = append(seqs, sq)
		out.notes += count
	}
	if len(seqs) == 0 { // the pads alone: one empty sequence, as a new MPC project has
		sq := seqProto.clone()
		clipRow(sq, nil, int(sq.at("value", "lengthPulses").num()))
		sq.get("value").setNum("bpm", in.tempo)
		seqs = append(seqs, sq)
	}

	// the tracks, the samples, what plays first
	var tv []*jv
	for _, tr := range trks {
		tv = append(tv, tr.node)
	}
	tracks.vals = append(tv, others...)
	for _, tr := range trks {
		var ts []*jv
		for _, l := range tr.node.at("program", "drum", "instruments").vals {
			if n := l.at("layersv", 0, "sampleName").str(); n != "" {
				dup := false
				for _, x := range ts {
					if x.get("name").str() == n {
						dup = true
					}
				}
				if !dup {
					ts = append(ts, xpjSampleEntry(n))
				}
			}
		}
		tr.node.set("samples", &jv{kind: 'a', vals: ts})
	}
	data.set("samples", &jv{kind: 'a', vals: sampleList})
	data.set("sequences", &jv{kind: 'a', vals: seqs})
	data.setInt("currentSequence", 0)
	data.setInt("currentTrackIndex", 0)
	data.setNum("masterTempo", in.tempo)
	if m := data.at("clipPlayerData", "trackClipTransportMap"); m != nil {
		var proto *jv
		var rest []*jv
		for _, e := range m.vals {
			if proto == nil && e.get("key").str() == drumProto.get("name").str() {
				proto = e
			} else {
				rest = append(rest, e)
			}
		}
		if proto != nil {
			var es []*jv
			for _, tr := range trks {
				e := proto.clone()
				e.setStr("key", tr.name)
				es = append(es, e)
			}
			m.vals = append(es, rest...)
		}
	}
	if xpjSynthsPlay(&in.proj) {
		left["synth tracks (bounce to audio is next)"] = true
	}
	for k := range left {
		out.left = append(out.left, k)
	}
	sort.Strings(out.left)
	out.tracks, out.seqs = len(trks), len(seqs)

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	io.WriteString(zw, xpjHeader)
	if err := root.write(zw); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	out.file = buf.Bytes()
	return out, nil
}

// xpjSynthsPlay: a synth track has notes in some pattern
func xpjSynthsPlay(p *seq.Project) bool {
	for i := range p.Pat {
		for t := 0; t < seq.Synths; t++ {
			for s := 0; s < max(1, min(seq.Steps, p.Pat[i].Len)); s++ {
				if p.Pat[i].S[t][s].On {
					return true
				}
			}
		}
	}
	return false
}

func xpjSampleEntry(name string) *jv {
	e := &jv{kind: 'o'}
	e.setInt("version", 1)
	e.setStr("name", name)
	e.setStr("path", name+".wav")
	e.setInt("loadImpl", 0)
	m := &jv{kind: 'o'}
	m.setNum("tempo", 0)
	m.setInt("rootNote", 60)
	m.setNum("tune", 0)
	m.setStr("key", "C Major")
	e.set("metadata", m)
	return e
}

// utilExportMPC: EXPORT · STOCK MPC PROJECT
func (a *app) utilExportMPC() {
	if exportRun.busy.Load() {
		a.say("EXPORT  ·  STILL COPYING THE LAST ONE")
		return
	}
	base := a.exportName(time.Now())
	title := filepath.Base(base)
	dir := base + " MPC"
	for i := 2; ; i++ {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			break
		}
		dir = fmt.Sprintf("%s MPC %d", base, i)
	}
	in := a.xpjSnapshot()
	exportRun.busy.Store(true)
	a.say("EXPORTING " + title + " FOR THE STOCK MPC")
	logf := a.log
	go func() {
		say := func(m string) { exportRun.done.Store(&m); exportRun.busy.Store(false) }
		out, err := xpjBuild(in, filepath.Join(dir, title+"_[ProjectData]"))
		if err != nil {
			logf("XPJ_FAILED %v", err)
			if strings.Contains(err.Error(), "no sample track") {
				say("EXPORT  ·  NO PADS ON TRACKS 9-16 TO EXPORT")
			} else {
				say("EXPORT FAILED (SEE THE LOG)")
			}
			return
		}
		if err := os.MkdirAll(dir, 0755); err == nil {
			err = writeAtomic(filepath.Join(dir, title+".xpj"), out.file, true)
		}
		if err != nil {
			logf("XPJ_FAILED %v", err)
			say("EXPORT FAILED: CAN'T WRITE TO THE CARD")
			return
		}
		logf("XPJ dir=%q tracks=%d pads=%d sequences=%d notes=%d missing=%d left=%q", dir, out.tracks, out.pads, out.seqs, out.notes, out.missing, out.left)
		a.projCopyAsync(dir, out.copies, func(copied, missing int, mb float64) {
			m := fmt.Sprintf("MPC PROJECT IN FMSTEP/EXPORT/%s  ·  %d TRACKS, %d SEQUENCES", filepath.Base(dir), out.tracks, out.seqs)
			if missing+out.missing > 0 {
				m = fmt.Sprintf("MPC PROJECT IN FMSTEP/EXPORT/%s  ·  %d SAMPLES NOT FOUND (SEE THE LOG)", filepath.Base(dir), missing+out.missing)
			}
			say(m)
		})
	}()
}
