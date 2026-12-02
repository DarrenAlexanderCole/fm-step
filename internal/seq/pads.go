package seq

import (
	"encoding/json"
	"fmt"
)

// 0.11.0: each sample track (9-16) holds 8 banks (A-H) of 16 pads: 128 pads.
// Pad p of a track (0..127 = bank*16 + pad) is played by a note:
//
//	bank A (pads 0-15):    notes 36-51, as before (old projects play as they did)
//	banks B-H (16-127):    notes 144-255 (128 + p)
//	notes 52-127:          the track's KEY pad, pitched (0.9.52)
//
// The engine decodes the same way (NotePad in dsp/fmstep_dsp.cc).
const (
	PadBanks    = 8
	TrackPads   = PadBanks * 16 // pads per sample track
	SamplePads  = (Tracks - Synths) * TrackPads
	MaxPadNote  = 255
	padNoteHigh = 128
)

// PadNote: the note that plays pad p (0..127) of a sample track
func PadNote(p int) int {
	p = max(0, min(TrackPads-1, p))
	if p < 16 {
		return 36 + p
	}
	return padNoteHigh + p
}

// NotePad: the pad (0..127) a sample track's note plays, or -1 (a key note)
func NotePad(n int) int {
	switch {
	case n >= 36 && n < 52:
		return n - 36
	case n >= padNoteHigh && n <= MaxPadNote:
		return n - padNoteHigh
	}
	return -1
}

// MaxNote: the highest note a step on track t can hold
func MaxNote(t int) int {
	if IsSample(t) {
		return MaxPadNote
	}
	return 127
}

// PadBits: a bit per pad of a sample track (128). It reads the old
// single-number form (bank A's 16 pads, before 0.11.0) too.
type PadBits [2]uint64

func (b PadBits) Get(p int) bool {
	if p < 0 || p >= TrackPads {
		return false
	}
	return b[p/64]>>(p%64)&1 == 1
}

func (b *PadBits) Set(p int, on bool) {
	if p < 0 || p >= TrackPads {
		return
	}
	if on {
		b[p/64] |= 1 << (p % 64)
	} else {
		b[p/64] &^= 1 << (p % 64)
	}
}

func (b *PadBits) Toggle(p int) bool { b.Set(p, !b.Get(p)); return b.Get(p) }

func (b PadBits) Any() bool { return b[0]|b[1] != 0 }

func (b PadBits) IsZero() bool { return !b.Any() }

func (b PadBits) Count() int {
	n := 0
	for p := 0; p < TrackPads; p++ {
		if b.Get(p) {
			n++
		}
	}
	return n
}

func (b PadBits) MarshalJSON() ([]byte, error) {
	if b[1] == 0 && b[0] < 1<<53 {
		return json.Marshal(b[0]) // small: the plain number (bank A alone reads as before)
	}
	return json.Marshal([2]uint64(b))
}

func (b *PadBits) UnmarshalJSON(d []byte) error {
	var n uint64
	if err := json.Unmarshal(d, &n); err == nil {
		*b = PadBits{n, 0}
		return nil
	}
	var a [2]uint64
	if err := json.Unmarshal(d, &a); err != nil {
		return fmt.Errorf("padmute: %w", err)
	}
	*b = PadBits(a)
	return nil
}
