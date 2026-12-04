package main

// drumkit.go (0.12.7): FM-STEP DRUMS, an original drum kit made by FM-STEP
// itself (synthesised here, no samples from anyone), written to the card the
// first time 0.12.7 starts: FMSTEP/samples/FM-STEP DRUMS/01 KICK.wav ... and a
// kit, FMSTEP/kits/FM-STEP DRUMS.json, that puts them on track 9's pads A01-A16.
// Free to use in anything you make.

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const drumKitName = "FM-STEP DRUMS"
const drumKitVer = 1 // (bump to rewrite the sounds on cards that have them) // a new version writes the sounds again

type drumGen struct {
	rng uint32
}

func (g *drumGen) noise() float64 {
	g.rng ^= g.rng << 13
	g.rng ^= g.rng >> 17
	g.rng ^= g.rng << 5
	return float64(g.rng)/float64(1<<31) - 1
}

// biquad (RBJ), mono
type dkBiq struct{ b0, b1, b2, a1, a2, x1, x2, y1, y2 float64 }

func dkFilter(kind string, f, q float64) *dkBiq {
	w := 2 * math.Pi * f / 48000
	c, s := math.Cos(w), math.Sin(w)
	al := s / (2 * q)
	var b0, b1, b2, a0, a1, a2 float64
	switch kind {
	case "hp":
		b0, b1, b2 = (1+c)/2, -(1 + c), (1+c)/2
	case "bp":
		b0, b1, b2 = al, 0, -al
	default: // lp
		b0, b1, b2 = (1-c)/2, 1-c, (1-c)/2
	}
	a0, a1, a2 = 1+al, -2*c, 1-al
	return &dkBiq{b0: b0 / a0, b1: b1 / a0, b2: b2 / a0, a1: a1 / a0, a2: a2 / a0}
}

func (b *dkBiq) run(x float64) float64 {
	y := b.b0*x + b.b1*b.x1 + b.b2*b.x2 - b.a1*b.y1 - b.a2*b.y2
	b.x2, b.x1, b.y2, b.y1 = b.x1, x, b.y1, y
	return y
}

func env(t, a, d float64) float64 { // attack then exponential decay (d: time to -60 dB)
	if t < a {
		return t / a
	}
	return math.Exp(-6.9 * (t - a) / d)
}

// the sounds: name, seconds, and how each sample is made
type drumDef struct {
	name string
	secs float64
	gen  func(g *drumGen, n int) []float64
}

func drumDefs() []drumDef {
	tone := func(secs, f0, f1, sweep, decay, click float64) func(*drumGen, int) []float64 {
		return func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			ph := 0.0
			hp := dkFilter("hp", 2000, 0.7)
			for i := range out {
				t := float64(i) / 48000
				f := f1 + (f0-f1)*math.Exp(-t/sweep)
				ph += 2 * math.Pi * f / 48000
				v := math.Sin(ph) * env(t, 0.001, decay)
				v += click * hp.run(g.noise()) * env(t, 0.0005, 0.012)
				out[i] = v
			}
			return out
		}
	}
	metal := func(decay, hpF float64, freqs []float64) func(*drumGen, int) []float64 {
		return func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			ph := make([]float64, len(freqs))
			hp := dkFilter("hp", hpF, 0.7)
			hp2 := dkFilter("hp", hpF, 0.7)
			for i := range out {
				t := float64(i) / 48000
				s := 0.0
				for k, f := range freqs {
					ph[k] += f / 48000
					if math.Mod(ph[k], 1) < 0.5 {
						s += 1
					} else {
						s -= 1
					}
				}
				s = s/float64(len(freqs)) + 0.5*g.noise()
				out[i] = hp2.run(hp.run(s)) * env(t, 0.0005, decay)
			}
			return out
		}
	}
	hatF := []float64{205.3, 304.4, 369.6, 522.7, 540, 800}
	return []drumDef{
		{"01 KICK", 0.6, tone(0.6, 160, 48, 0.035, 0.45, 0.35)},
		{"02 KICK PUNCH", 0.45, func(g *drumGen, n int) []float64 {
			k := tone(0.45, 220, 55, 0.02, 0.3, 0.6)(g, n)
			for i := range k {
				k[i] = math.Tanh(k[i] * 2.2)
			}
			return k
		}},
		{"03 808 LONG", 1.8, tone(1.8, 110, 43, 0.06, 1.6, 0.15)},
		{"04 SNARE", 0.4, func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			bp := dkFilter("bp", 2400, 0.6)
			hp := dkFilter("hp", 700, 0.7)
			ph1, ph2 := 0.0, 0.0
			for i := range out {
				t := float64(i) / 48000
				f := 185 + 60*math.Exp(-t/0.01)
				ph1 += 2 * math.Pi * f / 48000
				ph2 += 2 * math.Pi * f * 1.6 / 48000
				body := (math.Sin(ph1) + 0.5*math.Sin(ph2)) * env(t, 0.001, 0.12)
				nz := hp.run(bp.run(g.noise())*2.5) * env(t, 0.001, 0.25)
				out[i] = 0.9*body + 0.7*nz
			}
			return out
		}},
		{"05 CLAP", 0.5, func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			bp := dkFilter("bp", 1300, 1.2)
			for i := range out {
				t := float64(i) / 48000
				e := env(t-0.022, 0.001, 0.3)
				if t < 0.022 { // three quick hits before the tail
					e = math.Exp(-math.Mod(t, 0.0075) / 0.0018)
				}
				out[i] = bp.run(g.noise()) * e * 3
			}
			return out
		}},
		{"06 RIM", 0.12, func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			bp := dkFilter("bp", 1700, 4)
			ph := 0.0
			for i := range out {
				t := float64(i) / 48000
				ph += 2 * math.Pi * 820 / 48000
				out[i] = (0.7*math.Sin(ph) + bp.run(g.noise())*2) * env(t, 0.0003, 0.05)
			}
			return out
		}},
		{"07 HAT CLOSED", 0.12, metal(0.06, 4500, hatF)},
		{"08 HAT OPEN", 0.7, metal(0.55, 4000, hatF)},
		{"09 TOM LOW", 0.6, tone(0.6, 130, 85, 0.05, 0.45, 0.08)},
		{"10 TOM MID", 0.5, tone(0.5, 190, 125, 0.045, 0.38, 0.08)},
		{"11 TOM HIGH", 0.45, tone(0.45, 270, 180, 0.04, 0.32, 0.08)},
		{"12 COWBELL", 0.5, func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			bp := dkFilter("bp", 800, 2.5)
			p1, p2 := 0.0, 0.0
			for i := range out {
				t := float64(i) / 48000
				p1 += 540 / 48000.0
				p2 += 800 / 48000.0
				sq := 0.0
				if math.Mod(p1, 1) < 0.5 {
					sq += 1
				} else {
					sq -= 1
				}
				if math.Mod(p2, 1) < 0.5 {
					sq += 1
				} else {
					sq -= 1
				}
				out[i] = bp.run(sq) * 2.2 * (0.6*env(t, 0.0005, 0.06) + 0.4*env(t, 0.0005, 0.4))
			}
			return out
		}},
		{"13 SHAKER", 0.18, func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			hp := dkFilter("hp", 5000, 0.7)
			for i := range out {
				t := float64(i) / 48000
				e := math.Min(1, t/0.03) * math.Exp(-6.9*math.Max(0, t-0.03)/0.12)
				out[i] = hp.run(g.noise()) * e
			}
			return out
		}},
		{"14 CRASH", 2.2, metal(2.0, 4000, []float64{233, 347, 421, 563, 677, 743, 911, 1033})},
		{"15 SNAP", 0.2, func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			bp := dkFilter("bp", 2500, 1.5)
			for i := range out {
				t := float64(i) / 48000
				out[i] = bp.run(g.noise()) * 3 * env(t, 0.0003, 0.08)
			}
			return out
		}},
		{"16 PERC BLIP", 0.25, func(g *drumGen, n int) []float64 {
			out := make([]float64, n)
			ph, mph := 0.0, 0.0
			for i := range out {
				t := float64(i) / 48000
				mph += 2 * math.Pi * 1240 / 48000
				ph += 2*math.Pi*620/48000 + 0.9*math.Sin(mph)*env(t, 0, 0.05)/8 // a little FM
				out[i] = math.Sin(ph) * env(t, 0.0005, 0.16)
			}
			return out
		}},
	}
}

// drumWav: 16-bit stereo 48 kHz, peak at -1 dBFS
func drumWav(x []float64) []byte {
	pk := 1e-9
	for _, v := range x {
		pk = math.Max(pk, math.Abs(v))
	}
	g := 0.891 / pk
	n := len(x)
	b := make([]byte, 44+n*4)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+n*4))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 2)
	binary.LittleEndian.PutUint32(b[24:], 48000)
	binary.LittleEndian.PutUint32(b[28:], 192000)
	binary.LittleEndian.PutUint16(b[32:], 4)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(n*4))
	for i, v := range x {
		// a 2 ms fade at the end so nothing clicks
		if r := n - i; r < 96 {
			v *= float64(r) / 96
		}
		s := int16(math.Max(-32767, math.Min(32767, math.Round(v*g*32767))))
		binary.LittleEndian.PutUint16(b[44+4*i:], uint16(s))
		binary.LittleEndian.PutUint16(b[46+4*i:], uint16(s))
	}
	return b
}

// drumKitEnsure: writes FM-STEP DRUMS to the card once (a marker file keeps
// the version). Returns how many files it wrote.
func drumKitEnsure(card string, logf func(string, ...any)) int {
	if card == "" {
		return 0
	}
	dir := filepath.Join(card, "FMSTEP", "samples", drumKitName)
	mark := filepath.Join(dir, ".fmstep-kit")
	if b, err := os.ReadFile(mark); err == nil && string(b) == fmt.Sprint(drumKitVer) {
		return 0
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		logf("DRUMKIT_ERR %v", err)
		return 0
	}
	pads := map[string]padSlot{}
	wrote := 0
	for i, d := range drumDefs() {
		g := &drumGen{rng: 0x9E3779B9 ^ uint32(i*7919+1)}
		x := d.gen(g, int(d.secs*48000))
		p := filepath.Join(dir, d.name+".wav")
		if err := os.WriteFile(p, drumWav(x), 0644); err != nil {
			logf("DRUMKIT_ERR %s %v", p, err)
			return wrote
		}
		wrote++
		s := newSlot()
		s.Path = p
		pads[slotName(bankSlot(8, 0, i))] = s
	}
	kits := filepath.Join(card, "FMSTEP", "kits")
	os.MkdirAll(kits, 0755)
	kb, _ := json.MarshalIndent(struct {
		Version string             `json:"version"`
		Pads    map[string]padSlot `json:"pads"`
	}{appVersion, pads}, "", "  ")
	os.WriteFile(filepath.Join(kits, drumKitName+".json"), kb, 0644)
	os.WriteFile(filepath.Join(dir, "README.txt"), []byte("FM-STEP DRUMS: an original kit made by FM-STEP itself (synthesised, no samples from anyone). Free to use in anything you make.\nLOAD KIT > FM-STEP DRUMS puts them on track 9, pads A01-A16.\n"), 0644)
	os.WriteFile(mark, []byte(fmt.Sprint(drumKitVer)), 0644)
	logf("DRUMKIT_WRITTEN %d sounds to %s", wrote, dir)
	return wrote
}
