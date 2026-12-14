package main

// SPEECH: three speech synths in one. HARMONICS walks from formant vowels, through SAM (the old
// home-computer voice) and LPC vowels, into five banks of real spoken words (colours, numbers,
// letters, the NATO alphabet and synth words). MORPH picks the vowel or the word, TIMBRE shifts
// the formants (a smaller or a larger throat: "species"). The picture: a mouth shaping the vowel
// (or saying the word, opening as it sounds), the word itself and its bank; on the right the
// vowel's formants, shifted by TIMBRE.

import (
	"fmt"
	"math"
	"strings"

	"fmstep/internal/gfx"
)

func init() {
	plModels[15] = &plModel{tag: "VOWELS, SAM AND REAL WORDS", leg: plSpLeg, draw: drawPlSp}
}

var plSpBanks = [5][]string{
	{"RED", "ORANGE", "YELLOW", "GREEN", "BLUE", "INDIGO", "VIOLET"},
	{"ZERO", "ONE", "TWO", "THREE", "FOUR", "FIVE", "SIX", "SEVEN", "EIGHT", "NINE", "TEN"},
	strings.Split("A B C D E F G H I J K L M N O P Q R S T U V W X Y Z", " "),
	strings.Split("ALPHA BRAVO CHARLIE DELTA ECHO FOXTROT GOLF HOTEL INDIA JULIET KILO LIMA MIKE NOVEMBER OSCAR PAPA QUEBEC ROMEO SIERRA TANGO UNIFORM VICTOR WHISKEY XRAY YANKEE ZULU", " "),
	strings.Split("ANALOG CIRCUIT CLOCK CONTROL DIGITAL ELECTRONIC FILTER FREQUENCY GENERATOR INSTRUMENT KNOB MACHINE MODULAR MODULATOR OPERATOR OSCILLATOR PATCH SEQUENCER SYNTHESIZER VCA VOLTAGE WAVEFORM", " "),
}

var plSpBankNames = []string{"COLOURS", "NUMBERS", "LETTERS", "NATO", "SYNTH WORDS"}

// the naive synth's vowels: formants (note, level) at the middle register (Plaits' table)
var plSpVowels = [5][5][2]float64{
	{{76, 255}, {85, 128}, {100, 18}, {102, 16}, {104, 3}},
	{{69, 255}, {93, 51}, {100, 32}, {102, 25}, {103, 25}},
	{{60, 255}, {93, 16}, {101, 16}, {104, 4}, {105, 4}},
	{{68, 255}, {79, 80}, {100, 12}, {102, 20}, {103, 5}},
	{{66, 255}, {75, 25}, {100, 18}, {102, 8}, {104, 5}},
}

// plSpMode: -1 vowels (with the blend to SAM / LPC), 0..4 a word bank
func plSpMode(H float64) (bank int, name string) {
	g := H * 6
	switch {
	case g < 0.5:
		return -1, "FORMANT VOWELS"
	case g < 1.5:
		return -1, "SAM VOWELS"
	case g < 2.15:
		return -1, "LPC VOWELS"
	}
	b := min(5, int((g-2)*0.275*6)) - 1
	if b < 0 {
		return -1, "LPC PHONEMES"
	}
	return b, "WORDS · " + plSpBankNames[b]
}

func plSpWord(b int, M float64) string {
	w := plSpBanks[b]
	return w[min(len(w)-1, int(M*float64(len(w))))]
}

func plSpVowel(M float64) (int, int, float64) {
	v := M * 3.999
	i := int(v)
	return i, i + 1, v - float64(i)
}

func plSpLeg(H, T, M float64) [3]string {
	b, name := plSpMode(H)
	m := ""
	if b >= 0 {
		m = "SAYS " + plSpWord(b, M)
	} else {
		i, j, f := plSpVowel(M)
		m = "VOWEL " + string("AEIOU"[i])
		if f > 0.15 && f < 0.85 {
			m += " > " + string("AEIOU"[j])
		} else if f >= 0.85 {
			m = "VOWEL " + string("AEIOU"[j])
		}
	}
	return [3]string{name, fmt.Sprintf("THROAT %+d", int(math.Round((0.5-T)*198))), m}
}

func drawPlSp(c *gfx.Canvas, p *plV) {
	b, _ := plSpMode(p.H)
	i, j, f := plSpVowel(p.M)
	// the mouth's shape per vowel: width, opening
	shape := [5][2]float64{{1.0, 0.85}, {1.1, 0.45}, {1.15, 0.2}, {0.6, 0.75}, {0.45, 0.5}}
	w := shape[i][0]*(1-f) + shape[j][0]*f
	o := shape[i][1]*(1-f) + shape[j][1]*f
	if b >= 0 {
		w, o = 0.85, 0.3
	}
	o *= 0.35 + 0.65*math.Max(p.live, 0.25)
	if b >= 0 && p.live > 0 {
		o *= 0.6 + 0.4*math.Abs(math.Sin(p.t*11)) // saying the word
	}
	cx, cy := gx0+42, (p.top+p.bot)/2
	rx, ry := 26*w, 3+16*o
	var xs, ys, xl, yl []float64
	for k := 0; k <= 40; k++ {
		a := math.Pi * float64(k) / 40
		xs = append(xs, cx-rx*math.Cos(a))
		ys = append(ys, cy-ry*math.Sin(a)*0.8-2)
		xl = append(xl, cx-rx*math.Cos(a))
		yl = append(yl, cy+ry*math.Sin(a))
	}
	c.FillBand(xs, ys, yl, uBG, 0.9)
	c.Polyline(xs, ys, 3, p.col, 1)
	c.Polyline(xl, yl, 3, p.col, 1)
	c.Line(cx-rx-3, cy-1, cx+rx+3, cy-1, 1, p.col, 0.6)
	plTag(c, p, gx0+6, p.top+3, 2)

	// the word, or the vowel, big
	tx := gx0 + 80
	if b >= 0 {
		word := plSpWord(b, p.M)
		c.Text(tx, cy-6, word, plSpFont(word), gfx.Mix(p.col, uText, p.live), gfx.Left|gfx.Mid)
		list := plSpBanks[b]
		k := min(len(list)-1, int(p.M*float64(len(list))))
		// the words after it in the bank, as many as fit before the formants
		next := ""
		for d := 1; k+d < len(list); d++ {
			s := strings.TrimSpace(next + "  " + list[k+d])
			if tx+gfx.Small.Width(s) > gx1-110 {
				break
			}
			next = s
		}
		c.Text(tx, cy+12, next, gfx.Small, uFaint, gfx.Left|gfx.Mid)
	} else {
		c.Text(tx, cy-4, string("AEIOU"[int(math.Round(float64(i)+f))]), gfx.Big, gfx.Mix(p.col, uText, p.live), gfx.Left|gfx.Mid)
		for k := 0; k < 5; k++ {
			al := 0.3
			if k == i || (k == j && f > 0.5) {
				al = 1
			}
			c.Text(tx+float64(k)*9, cy+12, string("AEIOU"[k]), gfx.Small, gfx.Mix(uFaint, uText, al), gfx.Left|gfx.Mid)
		}
		ux := tx + (float64(i)+f)*9 + 2
		c.Line(ux, cy+17, ux+4, cy+17, 1.5, knobCols[2], 1)
	}

	// the formants: five humps, shifted by TIMBRE
	sx0, sx1 := gx1-104, gx1-4
	c.RoundRectLine(sx0, p.top, sx1-sx0, p.bot-p.top, 3, 1, uFaint, 1)
	shift := (p.T - 0.5) * 12 // semitones: a smaller throat, higher formants
	X := func(n float64) float64 { return sx0 + 3 + clampf((n-48)/66, 0, 1)*(sx1-sx0-6) }
	var hx, hy []float64
	for k := 0; k <= 70; k++ {
		n := 48 + float64(k)/70*66
		v := 0.0
		for q := 0; q < 5; q++ {
			fn := plSpVowels[i][q][0]*(1-f) + plSpVowels[j][q][0]*f + shift
			lv := (plSpVowels[i][q][1]*(1-f) + plSpVowels[j][q][1]*f) / 255
			d := (n - fn) / 2.2
			v = math.Max(v, math.Sqrt(lv)*math.Exp(-d*d))
		}
		hx = append(hx, X(n))
		hy = append(hy, p.bot-3-v*(p.bot-p.top-8)*(0.6+0.4*math.Max(p.live, 0.3)))
	}
	c.FillUnder(hx, hy, p.bot-3, p.col, 0.2)
	c.Polyline(hx, hy, 1.4, p.col, 1)
	plTag(c, p, sx0+8, p.top+6, 1)
	plTag(c, p, sx1-8, p.top+6, 0)
}

// plSpFont: the word as big as fits between the mouth and the formants
func plSpFont(w string) *gfx.Font {
	if gx0+80+gfx.Big.Width(w) > gx1-106 {
		return gfx.Title
	}
	return gfx.Big
}
