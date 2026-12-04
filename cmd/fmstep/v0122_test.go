package main

import (
	"encoding/binary"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// drumTake writes a stereo 16-bit 48 kHz WAV of a beat (kick, snare, hats,
// a bass line) and its overview, like a real mixtape take.
func drumTake(t *testing.T, path string, secs float64) {
	t.Helper()
	n := int(secs * 48000)
	l := make([]float64, n)
	r := rand.New(rand.NewSource(3))
	beat := 60.0 / 92 * 48000
	for b := 0; float64(b)*beat < float64(n); b++ {
		at := int(float64(b) * beat)
		for i := 0; i < 24000 && at+i < n; i++ { // kick
			e := math.Exp(-float64(i) / 4000)
			l[at+i] += 0.85 * e * math.Sin(2*math.Pi*(50+90*math.Exp(-float64(i)/900))*float64(i)/48000)
		}
		if b%2 == 1 {
			for i := 0; i < 14000 && at+i < n; i++ { // snare
				e := math.Exp(-float64(i) / 2600)
				l[at+i] += 0.55 * e * (r.Float64()*2 - 1)
			}
		}
		for h := 0; h < 2; h++ { // hats
			hat := at + h*int(beat/2)
			for i := 0; i < 2400 && hat+i < n; i++ {
				l[hat+i] += 0.18 * math.Exp(-float64(i)/400) * (r.Float64()*2 - 1)
			}
		}
	}
	for i := range l { // bass
		l[i] += 0.12 * math.Sin(2*math.Pi*55*float64(i)/48000) * (0.6 + 0.4*math.Sin(float64(i)/48000))
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	h := make([]byte, 44)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+n*4))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 2)
	binary.LittleEndian.PutUint32(h[24:], 48000)
	binary.LittleEndian.PutUint32(h[28:], 48000*4)
	binary.LittleEndian.PutUint16(h[32:], 4)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(n*4))
	f.Write(h)
	buf := make([]byte, n*4)
	var pk []byte
	peak := 0.0
	for i, v := range l {
		v = math.Max(-1, math.Min(1, v))
		s := int16(v * 32000)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(s))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(s))
		peak = math.Max(peak, math.Abs(v))
		if i%4800 == 4799 {
			pk = append(pk, levelByte(peak))
			peak = 0
		}
	}
	f.Write(buf)
	f.Close()
	os.MkdirAll(filepath.Dir(peaksPath(path)), 0755)
	os.WriteFile(peaksPath(path), pk, 0644)
}

func TestMixtapeWaveShots(t *testing.T) {
	sd := t.TempDir()
	t.Setenv("FMSTEP_SD", sd)
	a := newTestApp(t)
	tk := filepath.Join(sd, "take 012.wav")
	drumTake(t, tk, 40)
	a.mt = mtState{view: true, name: "TAKE 012", frames: 40 * 48000, limit: 20 * 60 * 48000, free: 100 << 30, path: tk,
		playing: true, playPos: 12 * 48000, playTotal: 40 * 48000, playPath: tk, started: time.Now()}
	a.statusAt = time.Time{}
	shotPNG(t, a, "v0122-mixtape-listen")
	a.mt.playing = false
	shotPNG(t, a, "v0122-mixtape-stopped")
	if a.mt.wc.cols == nil || len(a.mt.wc.cols) < recCols {
		t.Fatalf("columns not cached: %d", len(a.mt.wc.cols))
	}
	// scrolling 0.1 s on reads only the new columns
	before := len(a.mt.wc.cols)
	a.mt.playing, a.mt.playPos = true, 12*48000+4800
	a.draw()
	if grown := len(a.mt.wc.cols) - before; grown < 1 || grown > 8 {
		t.Fatalf("scrolling 0.1 s added %d columns", grown)
	}
	// the take before keep: whole take, then zoomed to 2 s with IN / OUT
	a.mt.playing, a.mt.ask, a.mt.trimIn, a.mt.trimOut = false, true, 10, 30
	a.mt.knobAt = time.Now()
	shotPNG(t, a, "v0122-mixtape-trim")
	a.mt.zoom = 2
	shotPNG(t, a, "v0122-mixtape-trim-zoom")
	// a quiet take still fills the card
	if n := a.mtNorm(tk); n < 0.5 || n > 1.01 {
		t.Fatalf("norm %v", n)
	}
}
