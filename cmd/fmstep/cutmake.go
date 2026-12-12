package main

// cutmake.go (0.16.0): MAKE, the ways a sound is cut into slices in the CUT
// editor (RTS on a pad): HITS (on its drum hits, K2 the sensitivity), EVEN
// (4 / 8 / 16 / 32 equal slices) and GRID (a note value at the tempo). In
// the editor MIDDLE opens MAKE: K1 picks the way, K2 its amount, and the
// slices change as you turn; the pads play them. MIDDLE or PUSH keeps them.
// CHOP from SAMPLE SELECT opens in MAKE on the way used last (HITS at
// first). The slices go onto the pads from the sound's own pad on, into
// the next banks past 16 (64 at most).

import (
	"fmt"
	"math"
	"os"
	"time"
)

const (
	makeHits = iota
	makeEven
	makeGrid
)

var makeNames = []string{"HITS", "EVEN", "GRID"}
var makeEvens = []int{4, 8, 16, 32}
var makeGrids = []struct {
	name  string
	beats float64
}{{"1 BAR", 4}, {"1/2", 2}, {"1/4", 1}, {"1/8", 0.5}, {"1/16", 0.25}}

const makeMax = 64 // slices at most (four banks)

func init() {
	charDefaults["cut_make"] = makeHits
	charDefaults["cut_sens"] = 0.5
	charDefaults["cut_even"] = 2 // 16
	charDefaults["cut_grid"] = 3 // 1/8
}

func (a *app) makeMode() int { return max(0, min(len(makeNames)-1, int(a.char["cut_make"]))) }

// ---------------------------------------------------------------- HITS

// hitScan: a sound's level as a peak envelope in 0.5 ms hops (dB), read once
// per part of a file; HITS at any sensitivity is worked out from it at once
type hitScan struct {
	key    string
	hop    float64   // seconds a hop
	env    []float32 // dB
	peak   float64   // the loudest (dB)
	refine map[int]float64
}

// scanHits: path's part from start (seconds) for length, read in blocks
// (the whole of a long take never sits in memory)
func scanHits(path string, start, length float64) *hitScan {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	h, ok := readWavHdr(f)
	if !ok || h.rate <= 0 {
		return nil
	}
	r := h.rate
	hopN := max(1, int(r/2000))
	s := &hitScan{hop: float64(hopN) / r, peak: -120, refine: map[int]float64{}}
	fb := int64(h.ch * h.bits / 8)
	at, end := int64(start*r), int64((start+length)*r)
	if length <= 0 || end > h.frames {
		end = h.frames
	}
	rel := math.Exp(-1 / (0.030 * r)) // as SNAP HIT's: up at once, down over 30 ms
	e, hm, n := 0.0, 0.0, 0
	const block = 1 << 15
	buf := make([]byte, block*fb)
	for at < end {
		m := min(int64(block), end-at)
		got, _ := f.ReadAt(buf[:m*fb], h.dataAt+at*fb)
		k := got / int(fb)
		if k <= 0 {
			break
		}
		for i := 0; i < k; i++ {
			e = math.Max(math.Abs(h.sample(buf, i)), e*rel)
			hm = math.Max(hm, e)
			if n++; n == hopN {
				db := 20 * math.Log10(math.Max(hm, 1e-6))
				s.env = append(s.env, float32(db))
				s.peak = math.Max(s.peak, db)
				hm, n = 0, 0
			}
		}
		at += int64(k)
	}
	return s
}

// onsets: where the hits start (seconds into the part), at sensitivity
// sens 0..1: a rise of 16 dB down to 6 over the level 4 ms before, and
// louder than the loudest less 8 dB up to 48. Each is then put just ahead
// of its attack, on a zero crossing, as SNAP HIT puts a tap (once per hit).
func (s *hitScan) onsets(path string, start, sens float64) []float64 {
	thr := float32(16 - 10*sens)
	floor := float32(s.peak - (8 + 40*sens))
	back := int(math.Round(0.004 / s.hop))
	gap := int(math.Round(0.030 / s.hop))
	ahead := int(math.Round(0.010 / s.hop))
	var out []float64
	last := math.Inf(-1)
	for i := back; i < len(s.env); i++ {
		if s.env[i] < floor || s.env[i]-s.env[i-back] < thr {
			continue
		}
		best := i // the biggest rise in the next 10 ms
		for j := i; j < min(len(s.env), i+ahead); j++ {
			if s.env[j]-s.env[j-back] > s.env[best]-s.env[best-back] {
				best = j
			}
		}
		t, ok := s.refine[best]
		if !ok {
			t = float64(best) * s.hop
			if h, hit := wavHit(path, start+t); hit && math.Abs(h-start-t) < 0.03 && h >= start {
				t = h - start
			}
			s.refine[best] = t
		}
		if t-last >= 0.02 {
			out = append(out, t)
			last = t
		}
		i = best + gap
	}
	return out
}

// ---------------------------------------------------------------- the slices

// makeTimes: the slices' starts (seconds into the played part) the way MAKE
// is set
func (a *app) makeTimes() []float64 {
	from, length, _ := a.prtsRegion()
	end := a.prtsEndT()
	var ts []float64
	switch a.makeMode() {
	case makeHits:
		src := a.pslot(a.in.prtsSrc)
		key := fmt.Sprintf("%s|%.5f|%.5f", src.Path, from, length)
		if a.in.makeScan == nil || a.in.makeScan.key != key {
			a.in.makeScan = scanHits(src.Path, from, length)
			if a.in.makeScan != nil {
				a.in.makeScan.key = key
			}
		}
		if a.in.makeScan != nil {
			for _, t := range a.in.makeScan.onsets(src.Path, from, a.char["cut_sens"]) {
				if t < end-0.01 {
					ts = append(ts, t)
				}
			}
		}
	case makeEven:
		n := makeEvens[max(0, min(len(makeEvens)-1, int(a.char["cut_even"])))]
		for k := 0; k < n; k++ {
			ts = append(ts, end*float64(k)/float64(n))
		}
	case makeGrid:
		g := makeGrids[max(0, min(len(makeGrids)-1, int(a.char["cut_grid"])))]
		step := g.beats * 60 / a.prtsBpm()
		for t := 0.0; t < end-0.01; t += step {
			ts = append(ts, t)
		}
	}
	if len(ts) > makeMax {
		ts = ts[:makeMax]
	}
	return ts
}

// makeApply: the slices cut the way MAKE is set, onto the pads from the
// sound's own pad on (a pad a slice left is emptied); the pads take them
// when the knobs settle (prtsTick)
func (a *app) makeApply() int {
	ts := a.makeTimes()
	if len(ts) == 0 {
		a.say("NO HITS FOUND  ·  K2: MORE SENSITIVE, OR K1: EVEN / GRID")
		return 0
	}
	src := a.in.prtsSrc
	tr, p0 := slotTrack(src), src%trackPads
	var ms []rtsMark
	for k, t := range ts {
		if p0+k >= trackPads {
			break
		}
		ms = append(ms, rtsMark{t, trackSlot(tr, p0+k)})
	}
	keep := map[int]bool{}
	for _, m := range ms {
		keep[m.slot] = true
	}
	for _, m := range a.prtsOrder() {
		if m.slot >= 0 && m.slot != src && !keep[m.slot] && !a.pslot(m.slot).empty() {
			a.padClear(m.slot)
		}
	}
	a.in.prtsMarks, a.in.prtsSel, a.in.prtsCur, a.in.prtsGrab = ms, 0, ms[0].slot, 0
	a.pslot(src).SliceEnd = 0
	a.in.prtsEdit, a.in.prtsEditAt = true, time.Now()
	a.paintPads()
	a.dirty = true
	return len(ms)
}

// makeSay: what MAKE is set to, and how many slices it made
func (a *app) makeSay(n int) {
	what := makeNames[a.makeMode()]
	switch a.makeMode() {
	case makeHits:
		what += fmt.Sprintf(" %.0f%%", a.char["cut_sens"]*100)
	case makeEven:
		what += fmt.Sprintf(" %d", makeEvens[int(a.char["cut_even"])])
	case makeGrid:
		what += " " + makeGrids[int(a.char["cut_grid"])].name
	}
	a.say(fmt.Sprintf("MAKE %s  ·  %d SLICES  ·  PADS PLAY THEM  ·  K1 HOW  ·  K2 %s  ·  MIDDLE: KEEP", what, n, a.makeAmountName()))
}

func (a *app) makeAmountName() string {
	return map[int]string{makeHits: "SENSITIVITY", makeEven: "HOW MANY", makeGrid: "NOTE"}[a.makeMode()]
}

// makeAmountN: K2's value 0..1 for the way MAKE is set
func (a *app) makeAmountN() float64 {
	switch a.makeMode() {
	case makeEven:
		return float64(int(a.char["cut_even"])) / float64(len(makeEvens)-1)
	case makeGrid:
		return float64(int(a.char["cut_grid"])) / float64(len(makeGrids)-1)
	}
	return a.char["cut_sens"]
}

func (a *app) makeAmountText() string {
	switch a.makeMode() {
	case makeEven:
		return fmt.Sprint(makeEvens[int(a.char["cut_even"])])
	case makeGrid:
		return makeGrids[int(a.char["cut_grid"])].name
	}
	return fmt.Sprintf("%.0f%%", a.char["cut_sens"]*100)
}

// makeToggle: MIDDLE in the editor: MAKE on (the slices cut the way it is
// set) / off (kept)
func (a *app) makeToggle() {
	if a.in.prtsTake {
		a.prtsDone()
	}
	a.in.prtsMake = !a.in.prtsMake
	if a.in.prtsMake {
		a.makeSay(a.makeApply())
		a.log("MAKE_ON src=%s how=%s", slotName(a.in.prtsSrc), makeNames[a.makeMode()])
		return
	}
	a.makeKeep()
}

// makeKeep: MAKE off, the slices onto their pads now
func (a *app) makeKeep() {
	a.in.prtsMake = false
	a.in.prtsEdit, a.in.prtsEditAt = true, time.Now().Add(-time.Second)
	a.prtsTick()
	n := len(a.prtsSorted())
	a.say(fmt.Sprintf("%d SLICES KEPT  ·  K1 START  ·  K3 END TO FIX ONE  ·  LEFT: DONE", n))
	a.log("MAKE_KEEP src=%s how=%s slices=%d", slotName(a.in.prtsSrc), makeNames[a.makeMode()], n)
	a.dirty = true
}

// makeKnob: K1 how (HITS / EVEN / GRID), K2 its amount; the slices follow
func (a *app) makeKnob(k, delta int) {
	src := a.in.prtsSrc
	switch k {
	case 0:
		n := float64(a.makeMode()) / float64(len(makeNames)-1)
		v, ok := a.knobPick(k, delta, fmt.Sprintf("make%d:how", src), n)
		if m := int(math.Round(v * float64(len(makeNames)-1))); ok && m != a.makeMode() {
			a.char["cut_make"] = float64(m)
			a.saveCharacter()
			a.makeSay(a.makeApply())
		}
	case 1:
		key := fmt.Sprintf("make%d:%d", src, a.makeMode())
		v, ok := a.knobPick(k, delta, key, a.makeAmountN())
		if !ok {
			return
		}
		was := a.makeAmountN()
		switch a.makeMode() {
		case makeHits:
			a.char["cut_sens"] = math.Round(v*100) / 100
		case makeEven:
			a.char["cut_even"] = math.Round(v * float64(len(makeEvens)-1))
		case makeGrid:
			a.char["cut_grid"] = math.Round(v * float64(len(makeGrids)-1))
		}
		if a.makeAmountN() != was {
			a.saveCharacter()
			a.makeSay(a.makeApply())
		}
	}
}
