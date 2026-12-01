package main

import (
	"math"
	"testing"
	"time"
)

// feedMix: a synthetic groove for the visualizer: a kick every 8 frames,
// a mid pad that swells, hats; stereo readings to match.
func feedMix(a *app, i int, wide float64) {
	now := time.Now()
	kick := math.Exp(-float64(i%8) * 0.7)
	swell := 0.5 + 0.5*math.Sin(float64(i)*0.15)
	for b := 0; b < specBands; b++ {
		f := specFreq(float64(b))
		v := -70.0
		v = math.Max(v, -8-30*math.Abs(math.Log2(f/60))+(-14+14*kick)) // kick body
		v = math.Max(v, -26-22*math.Abs(math.Log2(f/700))+8*swell)     // pad
		mel := 300 * math.Pow(2, float64([]int{0, 3, 7, 5, 10, 7, 3, 12}[(i/4)%8])/12)
		v = math.Max(v, -12-40*math.Abs(math.Log2(f/mel))-6*float64(i%4)) // a melody stepping
		v = math.Max(v, -34-10*math.Abs(math.Log2(f/9000))+6*math.Sin(float64(i)*1.3))
		a.dsp.spec[b] = math.Max(-88, math.Min(0, v))
	}
	a.dsp.peakL, a.dsp.peakR, a.dsp.specAt = 0.55+0.3*kick, 0.5+0.3*kick, now
	ms := 0.02 + 0.03*kick
	a.dsp.mix = append(a.dsp.mix, mixSample{now, ms * 1.4, ms, ms * 0.95, ms * (1 - wide), 0.55 + 0.3*kick})
}

// 0.9.59: TERRAIN + MIX READINGS on 16 LEVELS
func TestTerrain(t *testing.T) {
	a := newTestApp(t)
	a.tourDone = true
	a.setMode(modePlay)
	a.ui.scope = 1
	a.sq.playing = true
	for i := 0; i < 40; i++ {
		feedMix(a, i, 0.3)
		a.ui.ter.at = time.Now().Add(-terStep) // one ridge per frame
		a.draw()
		time.Sleep(2 * time.Millisecond)
	}
	m := a.mixReadings()
	if !m.live || m.lufsS > 0 || m.lufsS < -40 {
		t.Fatalf("loudness %+v", m)
	}
	if m.corr < 0.5 || m.corr > 0.9 || m.width <= 0 {
		t.Fatalf("stereo corr %.2f width %.2f", m.corr, m.width)
	}
	shotPNG(t, a, "v0959-terrain")
	// silence: readings show dashes, the land flattens
	a.dsp.mix = nil
	a.dsp.specAt = time.Now().Add(-time.Second)
	for i := 0; i < 30; i++ {
		a.ui.ter.at = time.Now().Add(-terStep)
		a.draw()
	}
	if a.mixReadings().live {
		t.Fatal("silence still live")
	}
	shotPNG(t, a, "v0959-terrain-silent")
}

// draw cost: the terrain must stay cheap on the MPC's CPU
func BenchmarkTerrain(b *testing.B) {
	a := newTestApp(&testing.T{})
	a.tourDone = true
	a.setMode(modePlay)
	a.ui.scope = 1
	for i := 0; i < 30; i++ {
		feedMix(a, i, 0.3)
		a.ui.ter.at = time.Now().Add(-terStep)
		a.terPush(time.Now())
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.draw()
	}
}
