// FM-STEP: WPST, kind 20, engine 44. After the Cre8audio West Pest (Instruments/West+Pest+Manual+v1_2.pdf),
// written from its manual: its internally patched single-oscillator voice (p6: the oscillator into the
// Waveform Contour wavefolder into the Dynamics Controller, the LFO into the oscillator's FM), one voice
// of it (the track's VOICES knob makes it polyphonic).
//
// VOICE (CONTOUR + DYNAMICS): FOLD (the wavefolder's depth, up to 6 folds, p9), RELEASE (the Dynamics
//   Controller's decay, started by the gate's RISE, not its fall: the West Pest's pluck, p10), SUSTAIN
//   (the level held while the gate is up, p10), SHIFT + K3: RESONANCE (the dynamics' resonance, p10)
// OSC: WAVE (SINE, TRI, SAW, the three two-wave combinations, louder than one wave alone, PITCHED NOISE
//   (the three waves switched between at random, rapidly), RANDOM (a wave picked for each note), p8),
//   FINE (+/- 1.5 semitones, p8), GLIDE (p8), SHIFT: OCTAVE (the octave buttons, -2 .. +2)
// FM: FM (the FM knob: linear FM, in both directions, from the LFO normalled to the FM input, p6 / p8),
//   RATE, RANGE (LOW 41 s .. 5 Hz, HIGH 2 .. 500 Hz, p11; KEY, our own: the rate a ratio of the note,
//   1/4 .. 4, so the FM stays in tune), SHIFT: LFO WAVE (the triangle, or the square output, p11)
// TOOL (the Multi-Function Tool, p18-19, patched into the two mod inputs): MODE (DECAY envelope, LFO,
//   RANDOM voltage, KEY: the MIDI pitch out, the manual's own example of a fold mod patch, p5), TIME (the
//   decay 60 ms .. 4 s, p19; the LFO / RANDOM period 50 ms .. 20 s), > FOLD (the Fold Mod In knob, p9),
//   SHIFT: > RELEASE (the Release Mod In knob, bipolar here: the tool shortens or lengthens the decay)
// DYNAMICS: MODE (COMBO: filter and level together, as the West Pest's; LOWPASS and VCA after Buchla's
//   lopass gate that the manual names, p10, our addition), STRIKE (how much a soft key closes the strike),
//   VACTROL (how slow and lazy the gate's opto cell is: quick and modern to old and sluggish)
//
// Left out: the button keyboard, the 32-step sequencer / arpeggiator and its clock (the track's
// sequencer does all of it), MIDI channel / bend / retrigger / hold settings, the patch points (no
// cables: the normalled patch is the voice, with the tool's two mod destinations as knobs), the multi-
// tool's MIDI CC mode and its clock sync (TIME is free-running), the VOLUME knob (the track's level).
// The manual gives no curves: the fold law (a sine folder, a little asymmetric, 15% of the dry wave
// kept under it), the gate's opto cell (strike in 1.5-10 ms, falling slower the darker it gets), the
// cutoff's reach (20 Hz, LOWPASS 8 Hz, .. 20 kHz on the cell's light; the level its light^1.5), the two-
// pole resonant filter, the release range (15 ms .. 9 s), the FM reach (to through-zero and past it) and the
// glide range are our choices. The AMP page multiplies after the gate: the factory sounds keep it open
// (SUSTAIN 1, a long RELEASE) so the Dynamics Controller's own decay is what's heard.
//
// State: ph[0] the oscillator; os the oversampling. ex[0] the dynamics envelope, ex[1] the opto cell's
// light (0..1), ex[2] the gliding pitch, ex[3] the LFO's phase, ex[4] the tool's output (0..1), ex[5] its
// phase (LFO / RANDOM), ex[6] the RANDOM target, ex[7] / ex[8] the filter's two states, ex[9] the
// folder's DC follower, ex[10] the strike's height (velocity), ex[11] the TOOL decay envelope, ex[12]
// the fold gain at the last block's end (0: none yet).
// exi[0] the strike is due (set at the note), exi[1] the voice has a pitch (glide source), exi[2] the
// note's RANDOM wave, exi[3] the PITCHED NOISE's wave now, exi[4] 0x5745 while the scratch is WPST's (a
// voice that last played another instrument starts clean), exi[5] the noise's quarter-cycle.
#pragma once

// one of the oscillator's waves: 0 SINE, 1 TRI, 2 SAW, 3 SIN+TRI, 4 SIN+SAW, 5 TRI+SAW (all lined up with
// the sine). The combinations are two waves at 0.7 each: louder than one, as the manual warns (p8).
static inline float WpstWave(int w, float ph, float dt) {
  switch (w) {
    case 0: return Sin1(ph);
    case 1: return ShapeTri(ph);
    case 2: return ShapeSaw(ph, dt);
    case 3: return 0.7f * (Sin1(ph) + ShapeTri(ph));
    case 4: return 0.7f * (Sin1(ph) + ShapeSaw(ph, dt));
    default: return 0.7f * (ShapeTri(ph) + ShapeSaw(ph, dt));
  }
}

// the fold gain for FOLD f (0..1): 0.15 (clean) .. 13 (six folds each way)
static inline float WpstFoldGain(float f) { return 0.15f + 12.85f * powf(Clamp01(f), 1.3f); }

static void WPSTNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)legato;
  if (iv.exi[4] != 0x5745) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 13; ++i) iv.ex[i] = 0;
    for (int i = 0; i < 8; ++i) iv.exi[i] = 0;
    iv.ex[3] = iv.Rnd();
    iv.ex[5] = iv.Rnd();
    iv.ex[6] = iv.Rnd();
    iv.exi[4] = 0x5745;
  }
  if (restart) {  // a slide keeps the gate's envelope going (no new rise)
    iv.exi[0] = 1;
    iv.ex[10] = vel;
    iv.ex[11] = 1;                       // the TOOL's decay starts again
    iv.exi[2] = (int)(iv.Rnd() * 5.999f); // RANDOM: this note's wave (one of the six geometric ones)
    iv.ph[0] = 0;                        // the pluck the same each time
  }
}

static void WPSTRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel;
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* OS = P.x[0];
  const float* FM = P.x[1];
  const float* TL = P.x[2];
  const float* DY = P.x[3];
  auto step = [](float u, int k) { return std::max(0, std::min(k - 1, (int)lrintf(Clamp01(u) * (k - 1)))); };
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  // GLIDE: an RC portamento, each voice from its own last note
  const float tgt = (float)note;
  if (!iv.exi[1]) { iv.ex[2] = tgt; iv.exi[1] = 1; }
  const float gk = OS[2];
  const float p0 = iv.ex[2];
  if (gk <= 0.01f) iv.ex[2] = tgt;
  else iv.ex[2] += (tgt - iv.ex[2]) * (1 - expf(-n * dtS / (0.003f * powf(600.0f, gk))));
  const float p1 = iv.ex[2];

  // the pitch: OCTAVE, FINE (+/- 1.5 st), the track's LFO
  const float oct = 12.0f * (step(OS[3], 5) - 2);
  const float fine = (OS[1] - 0.5f) * 3.0f;
  const float inA = std::min(NoteHz(p0 + oct + fine + pc) * dtS, 0.45f);
  const float inB = std::min(NoteHz(p1 + oct + fine + pc) * dtS, 0.45f);
  const float dIn = (inB - inA) / n;

  // the LFO (normalled to the FM input): LOW 41 s .. 5 Hz, HIGH 2 .. 500 Hz, KEY 1/4 .. 4 x the note
  const int range = step(FM[2], 3);
  float lhz;
  if (range == 0) lhz = 0.0244f * powf(5.0f / 0.0244f, FM[1]);
  else if (range == 1) lhz = 2.0f * powf(250.0f, FM[1]);
  else lhz = inB * kSR * 0.25f * powf(16.0f, FM[1]);
  const float linc = std::min(lhz * dtS, 0.45f);
  const bool lsq = FM[3] >= 0.5f;
  const float fmI = 2.0f * FM[0] * FM[0];                  // up to through-zero and past it

  // the TOOL: DECAY, LFO, RANDOM, KEY (0..1, like its 0-5 V)
  const int tmode = step(TL[0], 4);
  const float tT = TL[1];
  const float bt = n * dtS;
  if (iv.exi[0] && range == 2) iv.ex[3] = 0;               // KEY FM: in tune from the strike
  {
    float dec = 0.06f * powf(4.0f / 0.06f, tT);             // 60 ms .. 4 s (to -40 dB)
    iv.ex[11] *= expf(-4.6f * bt / dec);
    float per = 0.05f * powf(400.0f, tT);                   // 50 ms .. 20 s
    float& tp = iv.ex[5];
    tp += bt / per;
    if (tp >= 1) { tp -= floorf(tp); iv.ex[6] = iv.Rnd(); }
    float tv;
    switch (tmode) {
      case 0: tv = iv.ex[11]; break;
      case 1: tv = 1 - fabsf(2 * tp - 1); break;
      case 2: tv = iv.ex[4] + (iv.ex[6] - iv.ex[4]) * std::min(1.0f, bt * 60.0f); break;  // its steps, not clicks
      default: tv = Clamp01((p1 - 24.0f) / 72.0f);
    }
    iv.ex[4] = tv;
  }
  const float tool = iv.ex[4];

  // FOLD (with the tool on the Fold Mod In), smoothed across the block
  const float gF = WpstFoldGain(v[0] + TL[2] * tool);
  const float gF0 = iv.ex[12] > 0 ? iv.ex[12] : gF;
  iv.ex[12] = gF;
  const float dgF = (gF - gF0) / n;

  // the Dynamics Controller: the strike, the release (bipolar tool mod: x1/16 .. x16), the opto cell
  const int dmode = step(DY[0], 3);
  const float rmod = (TL[3] - 0.5f) * 2;
  const float relT = 0.015f * powf(600.0f, v[1]) * exp2f(4.0f * rmod * tool);
  const float kr = expf(-6.9f * dtS / std::max(0.005f, relT));
  const float sus = Clamp01(v[2]);
  if (iv.exi[0]) {
    iv.exi[0] = 0;
    float pk = 1 - DY[1] * (1 - Clamp01(iv.ex[10]));
    iv.ex[0] = std::max(iv.ex[0], pk);
    iv.ex[10] = pk;                                         // now the strike's height
  }
  const float vac = Clamp01(DY[2]);
  const float kA = dtS / (0.0015f + 0.0085f * vac);          // the cell lights in 1.5 .. 10 ms
  const float kD0 = dtS / (0.012f + 0.13f * vac);            // and darkens slower the darker it is
  const float res = Clamp01(v[3]);
  const float kq = 1.6f * (1 - 0.97f * res * (2 - res));     // 1.6 (a gate's soft knee) .. 0.05 (it rings)
  const float rin = 1.0f / (1 + 0.5f * res);                 // the resonance's peak held down a little
  const float fbot = dmode == 1 ? 8.0f : 20.0f;              // LOWPASS (no VCA) closes further down
  const float wsc = 3.14159265f * fbot / (kSR * os), span = log2f(20000.0f / fbot);
  const float wmax = 3.14159265f * 0.42f / os;
  const float dcc = 6.2831853f * 8.0f / (kSR * os);

  // the oscillator's wave this note
  const int wsel = step(OS[0], 8);
  const int wv = wsel == 7 ? iv.exi[2] : wsel;
  const bool pnoise = wsel == 6;

  float ph = iv.ph[0];
  float& e = iv.ex[0];
  float& lt = iv.ex[1];
  float& s1 = iv.ex[7];
  float& s2 = iv.ex[8];
  float& dc = iv.ex[9];
  float a1 = 1, a2 = 0, a3 = 0, gf = gF0;
  auto stage = [&](float x) {  // the folder and the gate's filter, at 1x or oversampled
    float u = gf * (x + 0.04f);
    float y = Sin1(u * 0.25f) * (gf < 1 ? 1.0f / Sin1(gf * 0.25f) : 1.0f);
    y = 0.85f * y + 0.15f * x;
    dc += dcc * (y - dc);
    y -= dc;
    if (dmode == 2) return y;                               // VCA: no filter
    y *= rin;
    float v1 = a1 * s1 + a2 * (y - s2);
    float v2 = s2 + a2 * s1 + a3 * (y - s2);
    s1 = 2 * v1 - s1;
    s2 = 2 * v2 - s2;
    return v2;
  };
  for (int i = 0; i < n; ++i) {
    // the dynamics envelope: down to SUSTAIN while the gate is up, to 0 after; the opto cell after it
    float tg = gate ? sus * iv.ex[10] : 0.0f;
    e = tg + (e - tg) * kr;
    if (e > lt) lt += (e - lt) * kA;
    else { float dk = 1 - lt; lt += (e - lt) * kD0 / (1 + 6 * dk * dk); }
    // the cutoff on the cell's light (20 Hz, LOWPASS 8 Hz .. 20 kHz), the filter's coefficients
    float w = std::min(wmax, wsc * exp2f(span * sqrtf(lt * sqrtf(lt))));
    float g = w * (15 - w * w) / (15 - 6 * w * w);
    a1 = 1.0f / (1 + g * (g + kq)); a2 = g * a1; a3 = g * a2;
    // the oscillator: linear FM from the LFO (through zero: the phase runs backwards)
    float& lp = iv.ex[3];
    lp += linc;
    if (lp >= 1) lp -= 1;
    float lo = lsq ? (lp < 0.5f ? 1.0f : -1.0f) : 1 - 4 * fabsf(lp - 0.5f);
    float d0 = inA + dIn * (i + 1);
    float d = std::max(-0.45f, std::min(0.45f, d0 * (1 + fmI * lo)));
    ph += d;
    ph -= floorf(ph);
    float ad = std::max(fabsf(d), 1e-5f);
    float x;
    if (pnoise) {  // a new wave, at random, each quarter cycle
      int q = (int)(ph * 4);
      if (q != iv.exi[5]) { iv.exi[5] = q; iv.exi[3] = (int)(iv.Rnd() * 2.999f); }
      x = WpstWave(iv.exi[3], ph, ad);
    } else x = WpstWave(wv, ph, ad);
    x += (iv.Rnd() - 0.5f) * 2e-4f;                          // a breath, so a ringing gate never quite sleeps
    gf = gF0 + dgF * (i + 1);
    float y = os > 1 ? iv.os.Run(x, os, stage) : stage(x);
    // the level: COMBO and VCA follow the cell's light, LOWPASS is the filter alone
    float amp = dmode == 1 ? 1.0f : lt * sqrtf(lt) * (0.75f + 0.25f * lt);
    y = FastTanh(y * amp * 1.1f) * 0.6f;                     // the output stage rounds what the resonance throws
    out[i] = y * (l0 + dl * (i + 1));
  }
  iv.ph[0] = ph;
}
