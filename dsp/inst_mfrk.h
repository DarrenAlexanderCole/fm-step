// FM-STEP: MFRK, kind 15, engine 39. After the Arturia MiniFreak (Instruments/minifreak_Manual_2_0_0_EN.pdf,
// firmware 2.0), written from its manual: one voice of it (the track's VOICES knob makes it polyphonic).
// Two digital oscillators, each one of a set of Types with three knobs (Wave, Timbre, Shape: what they do
// depends on the Type, p26), into the analog filter (an SEM-style 12 dB state variable, LP / BP / HP, p46-48),
// into the VCA. The AMP page is the MiniFreak's Envelope (the ADSR hard-wired to the VCA, p73); as on the
// MiniFreak it also drives the filter through ENV AMT (lvl here). The Cycling Envelope (p76) is a voice's
// second envelope / looping modulator with fixed destinations.
//
// VOICE (ANALOG FILTER): CUTOFF (20 Hz .. 20 kHz, p47), RESONANCE (self-oscillates at the top, p48), ENV AMT
//   (bipolar, detented at 0: the Envelope to the cutoff, p49), SHIFT + K3: VELO (velocity to the env amount,
//   the panel's Shift + Env/Velo, p49)
// OSC 1: WAVE, TIMBRE, SHAPE (per Type), SHIFT + K3: TYPE (10: BASICWAVES, SUPERWAVE, HARMO, KARPLUSSTR,
//   WAVESHAPER, TWO OP FM, FORMANT, CHORDS, NOISE, WAVETABLE)
// OSC 2: WAVE, TIMBRE, SHAPE, SHIFT + K3: TYPE (the same 10, and three of Osc 2's own, p40-45: FM/RM, which
//   Osc 1 modulates, and the processors MULTI FILTER and DESTROY, which take Osc 1 in: then VOL 1 is the
//   level into Osc 2 and VOL 2 the dry / wet, p41)
// MIX: VOL 1, VOL 2 (p26), TUNE 2 (Osc 2 +/- 24 semitones, resting on each), SHIFT + K3: GLIDE
// FILTER: TYPE (LP / BP / HP, p47), KBD TRACK (50 % = 1:1, p49), CYC ENV (the Cycling Envelope to the
//   cutoff, bipolar)
// CYC ENV: RISE, FALL, HOLD / SUS, SHIFT + K3: MODE (ENV: an ADSD, Fall the decay and release, Hold the
//   sustain level; RUN: loops on its own, keys don't restart it; LOOP: loops, each key restarts it, p77)
// CYC MOD: the Cycling Envelope to PITCH 1+2 (the MiniFreak's first matrix slot, p60), TIMBRE 1+2,
//   WAVE 1+2 (bipolar), SHIFT + K3: VCA (it opens and shuts the voice)
//
// The Types (manual p27-45; what each knob does is the manual's, the sound is our own writing):
//   BASICWAVES  Morph (square > saw > a double saw an octave up), Sym (pulse width / the saws' phasing), Sub
//   SUPERWAVE   Wave (saw, square, triangle, sine), Detune, Volume (the six copies against the centre one)
//   HARMO       Content (12 tables of 8 harmonics, more as it turns), Sculpting (each harmonic sine > tri), Chorus
//   KARPLUSSTR  Bow, Position (where it's struck), Decay: a struck / bowed string as 12 decaying harmonics
//   WAVESHAPER  Wave (triangle > ramp > rounded), Amount (wavefolding), Asym
//   TWO OP FM   Ratio (rests on 1/4 .. 16), Amount (index), Feedback (operator 2 into itself)
//   FORMANT     Interval (between the two formants), Formant (120 Hz .. 4.7 kHz), Shape (their width)
//   CHORDS      Interval (Oct, 5th, sus4, m, m7, m9, m11, 69, M9, M7, M), Inv/Trsp, Waveform (four waves,
//               then a wavetable above 50, p33)
//   NOISE       Type (particle > white > metallic), Rate (sample rate; the metallic pitch), Balance (+ sine >
//               triangle > square at the note)
//   WAVETABLE   Wave (scans 256 waves: WAVY's eight tables end to end), Timbre (a symmetrical pulse width:
//               the wave squeezed to the middle of the cycle), Shape (LP < off > HP, one pole)
//   FM/RM       Wave (Osc 2's wave, sine > pulse), FreqMod (Osc 1 to its phase), RingMod
//   MULTI FILTER Cutoff, Resonance, Mode (LP6, LP12/24/36, BP12/24/36, HP6, HP12/24/36, N12/24/36)
//   DESTROY     Fold, Decimate (follows the keys), Bitcrush
// Left out: VAnalog, Speech, Modal (Plaits models: FM-STEP's PLAITS family has them), Bass, SawX, Harm (Noise
// Engineering's), Audio In and the Sample / Granular types (they need sample memory), and Osc 2's Surgeon,
// Comb and Phaser (delay lines too long for a voice's scratch). Also the matrix (but for the fixed Cycling
// Envelope routes), the two LFOs (the track's LFO page), the vibrato, the FX, the arpeggiator / sequencer,
// paraphony / unison (the track's), Mod Quantize, the Cycling Envelope's stage shapes, stage orders, retrig
// sources and tempo sync. Chords may be played on Osc 1 and Wavetable on Osc 2 here (on the MiniFreak they
// are Osc 2's / Osc 1's only). The manual gives no curves: the knobs' ranges, the tables, the detune
// spread, the string's decay, the formant widths, the filter's drive and the envelope times are ours.
//
// State: ph[0..7] Osc 1's phases, ph[8..15] Osc 2's (each Type uses what it needs: SUPERWAVE's seven
// copies, CHORDS' five notes, NOISE's six metallic squares); t (KARPLUSSTR's strike decays from the note);
// os.dn the 4x downsampler. ex[0..9] Osc 1's scratch, ex[10..19] Osc 2's (FM feedback, FORMANT's grain
// envelope, NOISE / DESTROY's sample & hold, filters' states); ex[20..21] the DC blocker, ex[22..23] the
// analog filter (bp, lp), ex[24] its last g, ex[25..26] each oscillator's last increment, ex[27] the gliding
// pitch, ex[28] the Cycling Envelope's level, ex[29] its hold timer, ex[30..31] the two oscillators'
// last outputs (the 4x upsampling). exi[0] 0x4D46 while the scratch is MFRK's, exi[1] the Cycling Envelope's
// stage, exi[2] a key to restart it, exi[3] a note to start the glide for, exi[4] the voice has a pitch.
#pragma once

enum { kMfBasic, kMfSuper, kMfHarmo, kMfKarplus, kMfShaper, kMfFm, kMfFormant, kMfChords, kMfNoise, kMfWt,
       kMfFmRm, kMfMFilter, kMfDestroy };
static const int kMfTypes1 = 10, kMfTypes2 = 13;

// HARMO's tables: 8 harmonics each, fewer to more (Content glides from one to the next)
static const float kMfHarmoTab[12][8] = {
  {1, 0, 0, 0, 0, 0, 0, 0},           {1, 0.5f, 0, 0, 0, 0, 0, 0},           {1, 0, 0.33f, 0, 0, 0, 0, 0},
  {1, 0.6f, 0.3f, 0, 0, 0, 0, 0},     {1, 0, 0.5f, 0, 0.3f, 0, 0, 0},         {1, 0.7f, 0.5f, 0.35f, 0, 0, 0, 0},
  {0.6f, 1, 0.4f, 0.6f, 0.2f, 0, 0.3f, 0}, {1, 0, 0.6f, 0, 0.5f, 0, 0.4f, 0}, {1, 0.5f, 0.33f, 0.25f, 0.2f, 0.17f, 0.14f, 0.125f},
  {0.5f, 0.3f, 1, 0.2f, 0.6f, 0.1f, 0.4f, 0.3f}, {1, 0.8f, 0.8f, 0.7f, 0.7f, 0.6f, 0.6f, 0.5f}, {0.3f, 0.4f, 0.5f, 0.6f, 0.7f, 0.8f, 0.9f, 1}};
// CHORDS: the notes above the root (p33)
static const int kMfChordN[11] = {2, 2, 3, 3, 4, 5, 5, 5, 5, 4, 3};
static const int kMfChord[11][5] = {{0, 12}, {0, 7}, {0, 5, 7}, {0, 3, 7}, {0, 3, 7, 10}, {0, 3, 7, 10, 14},
                                    {0, 3, 10, 14, 17}, {0, 4, 7, 9, 14}, {0, 4, 7, 11, 14}, {0, 4, 7, 11}, {0, 4, 7}};
// TWO OP FM: the ratios Ratio rests on
static const float kMfRatio[17] = {0.25f, 0.5f, 0.75f, 1, 1.5f, 2, 2.5f, 3, 3.5f, 4, 5, 6, 7, 8, 10, 12, 16};
// SUPERWAVE: the copies' spread (fractions of the pitch at full Detune; uneven, so they don't beat together)
static const float kMfSpread[7] = {-0.110f, -0.063f, -0.0195f, 0, 0.0199f, 0.062f, 0.1075f};
// NOISE: the metallic squares' ratios
static const float kMfMetal[6] = {1, 1.4471f, 1.6170f, 1.9265f, 2.5028f, 2.6637f};

struct MfOsc {
  int type = 0, b = 0;   // b: its first phase slot
  float* S = nullptr;    // its 10 scratch floats
  float w = 0, t = 0, s = 0;
  float k[24];           // per-Type constants for the block
  float a[16], q[16], c[16];
  int n = 0, wa = 0, wb = 0;
  bool fold = false;
};

static inline int MFRKStep(float u, int k) { return std::max(0, std::min(k - 1, (int)lrintf(Clamp01(u) * (k - 1)))); }
static inline float MFRKWrap(float p) { return p - floorf(p); }
static inline float MFRKFold(float x, const MfOsc& O) { return Sin1(0.25f * (x * O.k[2] + O.k[3])); }
// one of the 256 waves (WAVY's eight tables end to end), at a band-limited level
static inline float MFRKWtRead(float pos, int mip, float ph) {
  float fp = Clamp01(pos) * (kWyTables * kWyWaves - 1);
  int i0 = std::min(kWyTables * kWyWaves - 2, (int)fp), i1 = i0 + 1;
  float fw = fp - i0;
  float x = std::min(ph * kWyLen, kWyLen - 0.001f);
  int i = (int)x;
  float f = x - i;
  const float* t0 = g_wy[i0 >> 5][i0 & 31][mip];
  const float* t1 = g_wy[i1 >> 5][i1 & 31][mip];
  float a = t0[i] + f * (t0[i + 1] - t0[i]), b = t1[i] + f * (t1[i + 1] - t1[i]);
  return a + (b - a) * fw;
}
static inline int MFRKMip(float inc) {  // the level whose harmonics stay under Nyquist (256 >> m of them)
  int m = 0;
  float h = 512 * inc;
  while (h > 1 && m < kWyMips - 1) { h *= 0.5f; ++m; }
  return m;
}

// the Type's constants for this block (inc: its increment at the block's end)
static void MFRKPrep(InstVoice& iv, MfOsc& O, float inc, int note) {
  const float w = O.w, t = O.t, s = O.s;
  float* k = O.k;
  O.fold = false;
  switch (O.type) {
    case kMfBasic:
      k[0] = 0.5f + (t - 0.5f) * 0.9f;  // pulse width
      k[1] = 0.5f + (t - 0.5f) * 0.9f;  // the second saw's phase
      k[2] = w; k[3] = s;
      break;
    case kMfSuper: {
      O.wa = MFRKStep(w, 4);
      float d = 0.03f + 0.97f * t * t;
      for (int j = 0; j < 7; ++j) k[j] = 1 + kMfSpread[j] * d * 0.55f;
      k[7] = 1 - 0.55f * s;  // the centre
      k[8] = 0.5f * s;       // each copy
      break;
    }
    case kMfHarmo: {
      float cpos = w * 11;
      int i = std::min(10, (int)cpos);
      float f = cpos - i, sum = 0, sq = 0;
      for (int h = 0; h < 8; ++h) {
        float a = kMfHarmoTab[i][h] + (kMfHarmoTab[i + 1][h] - kMfHarmoTab[i][h]) * f;
        float kh = (float)(h + 1);
        a *= Clamp01((0.47f - kh * inc) / 0.07f);           // the harmonics over the top fade out
        float sc = t * Clamp01((0.45f - 3 * kh * inc) / 0.1f);  // a triangle only where its overtones fit
        sum += a; sq += a * a;
        O.a[h] = a * (1 - sc); O.q[h] = a * sc;
      }
      float g = 0.9f / std::max(0.3f, 0.45f * sum + 0.55f * sqrtf(sq));
      for (int h = 0; h < 8; ++h) { O.a[h] *= g; O.q[h] *= g; }
      k[0] = s * 0.8f;  // chorus copy level
      k[1] = 1 / (1 + 0.5f * s);
      break;
    }
    case kMfKarplus: {
      const float t0 = iv.t, f0 = inc * kSR;
      const float pos = 0.03f + 0.47f * t;
      const float T1 = 0.08f * powf(250.0f, s);
      const float r = 6.9f / T1;
      O.S[0] += 0.3f * (iv.Rnd() - O.S[0]);  // the bow's unsteadiness
      const float bow = w * w * (1 - expf(-t0 / 0.06f)) * (0.8f + 0.4f * O.S[0]);
      O.n = 0;
      for (int h = 0; h < 12; ++h) {
        float kh = (float)(h + 1);
        if (kh * inc > 0.45f) break;
        float rk = r * (1 + 0.35f * h) * (1 + f0 * kh / 12000.0f);
        float A = fabsf(Sin1(0.5f * kh * pos)) / powf(kh, 0.8f);
        O.a[h] = A * expf(-rk * t0) * (1 - 0.6f * w);  // the strike
        O.q[h] = expf(-rk / kSR);
        O.c[h] = bow * 0.7f / kh;                         // the bow
        if (O.a[h] + O.c[h] > 1e-4f) O.n = h + 1;  // (the rest have died away)
      }
      k[0] = expf(-150 * t0) * (1 - 0.7f * w);  // the strike's noise burst
      k[1] = expf(-150 / kSR);
      k[2] = 0.1f + 0.8f * (1 - pos);           // its brightness
      k[3] = w * 0.04f;                         // the bow's hiss
      break;
    }
    case kMfShaper: {
      float r = 0.5f - 0.45f * std::min(1.0f, 2 * w);
      k[0] = std::max(2 * inc, std::min(r, 0.5f));
      k[1] = std::max(0.0f, w - 0.5f) * 10;  // roundness
      k[2] = 1 + 7 * t;                        // fold gain
      k[3] = s * 1.2f;                         // asymmetry
      O.fold = true;
      break;
    }
    case kMfFm: {
      float st = w * 16, r0 = roundf(st), fr = st - r0;
      st = r0 + 4 * fr * fr * fr;  // rests on each ratio
      int i = std::max(0, std::min(15, (int)floorf(st)));
      float ratio = kMfRatio[i] + (kMfRatio[i + 1] - kMfRatio[i]) * Clamp01(st - i);
      float f0 = inc * kSR, fm = ratio * f0;
      float I = 5 * t * t;
      I = std::min(I, std::max(0.0f, (18000 - f0) / fm - 1));
      k[0] = ratio; k[1] = I * 0.15915f; k[2] = s * s * 1.6f * 0.15915f;
      break;
    }
    case kMfFormant: {
      float f0 = std::max(1.0f, inc * kSR);
      float F1 = 120 * exp2f(t * 5.3f), F2 = F1 * (1 + 3 * w);
      float bw = 40 * exp2f(s * 5);
      k[0] = F1 / f0; k[1] = F2 / f0;
      k[2] = 0.7f * Clamp01((16000 - F2) / 3000);
      k[3] = expf(-3.14159f * bw / kSR);
      break;
    }
    case kMfChords: {
      int ci = MFRKStep(w, 11), n = kMfChordN[ci];
      int nt[5];
      for (int j = 0; j < n; ++j) nt[j] = kMfChord[ci][j];
      int inv = (int)lrintf((t - 0.5f) * 3 * n);
      for (int v = 0; v < abs(inv); ++v) {
        if (inv > 0) { int lo = nt[0]; for (int j = 0; j < n - 1; ++j) nt[j] = nt[j + 1]; nt[n - 1] = lo + 12; }
        else { int hi = nt[n - 1]; for (int j = n - 1; j > 0; --j) nt[j] = nt[j - 1]; nt[0] = hi - 12; }
      }
      O.n = n;
      float hi = 0;
      for (int j = 0; j < n; ++j) {
        O.a[j] = exp2f(nt[j] / 12.0f);
        O.c[j] = inc * O.a[j] < 0.45f ? 1.0f : 0.0f;
        hi = std::max(hi, inc * O.a[j]);
      }
      k[0] = 0.85f / sqrtf((float)n);
      if (s < 0.5f) { float x = s * 6; O.wa = std::min(2, (int)x); k[1] = x - O.wa; O.wb = -1; }
      else {
        O.wb = MFRKMip(hi); k[1] = (s - 0.5f) * 2;
        for (int j = 0; j < n; ++j) O.c[j] *= Clamp01((0.5f - inc * O.a[j] * (kWyH >> O.wb)) * 8);  // too high even with 8 harmonics
      }
      break;
    }
    case kMfNoise: {
      float u = 1 - t;
      k[0] = 1 + u * u * u * 300;  // samples per held value
      float fm = 150 * exp2f(5.5f * t) / kSR;
      for (int j = 0; j < 6; ++j) O.a[j] = std::min(0.45f, fm * kMfMetal[j]);
      k[1] = w; k[2] = s;
      break;
    }
    case kMfWt: {
      float sq = std::min(1.0f, std::max(1 - 0.9f * t, inc * 17.8f));  // squeezed no further than 8 harmonics fit
      k[0] = 1 / sq;
      O.wa = MFRKMip(inc / sq);
      k[1] = w;
      k[2] = 0; k[3] = 0;
      if (s < 0.45f) k[2] = 1 - expf(-6.2831853f * 80 * powf(250.0f, s / 0.45f) / kSR);
      else if (s > 0.55f) k[3] = 1 - expf(-6.2831853f * 20 * powf(250.0f, (s - 0.55f) / 0.45f) / kSR);
      break;
    }
    case kMfFmRm:
      k[0] = t * t * std::min(2.0f, 0.03f / std::max(inc, 1e-5f));
      k[1] = s;
      break;
    case kMfMFilter: {
      int m = MFRKStep(s, 14);
      // 0 LP6, 1-3 LP12/24/36, 4-6 BP, 7 HP6, 8-10 HP, 11-13 notch
      static const int kTy[14] = {0, 0, 0, 0, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3};
      static const int kSt[14] = {0, 1, 2, 3, 1, 2, 3, 0, 1, 2, 3, 1, 2, 3};
      O.wa = kTy[m]; O.n = kSt[m];
      float g = GTan(20 * powf(1000.0f, w), 10, 1);
      k[0] = g;
      k[1] = 1 - 0.97f * t;  // the last stage's damping
      k[2] = g / (1 + g);
      break;
    }
    case kMfDestroy: {
      k[0] = 1 + 10 * w;
      k[1] = std::min(1.0f, w * 8);
      k[2] = t < 0.005f ? 1.0f : std::min(1.0f, inc * exp2f(7 * (1 - t)) * 2);  // follows the keys
      k[3] = s < 0.005f ? 0.0f : exp2f(12 - 11 * s);
      break;
    }
  }
  (void)note;
}

static inline float MFRKSvf(float x, float g, float R, float* st, float& bp, float& lp) {
  float hp = (x - (2 * R + g) * st[0] - st[1]) / (1 + 2 * R * g + g * g);
  float v1 = g * hp; bp = v1 + st[0]; st[0] = bp + v1;
  float v2 = g * bp; lp = v2 + st[1]; st[1] = lp + v2;
  return hp;
}

// one sample of an oscillator (in: Osc 1, for Osc 2's FM/RM and processors)
static inline float MFRKTick(InstVoice& iv, MfOsc& O, float inc, float in) {
  float* ph = iv.ph + O.b;
  const float* k = O.k;
  switch (O.type) {
    case kMfBasic: {
      float& p = ph[0];
      p += inc; if (p >= 1) p -= 1;
      ph[1] += 0.5f * inc; if (ph[1] >= 1) ph[1] -= 1;
      float saw = 2 * p - 1 - Blep(p, inc), m = k[2], x;
      if (m < 0.5f) { float sq = ShapePulse(p, inc, k[0]); x = sq + (saw - sq) * (m * 2); }
      else {
        float q = MFRKWrap(p + k[1]), mm = (m - 0.5f) * 2;
        x = (saw + mm * (2 * q - 1 - Blep(q, inc))) / (1 + 0.35f * mm);
      }
      return x * (1 - 0.25f * k[3]) + k[3] * 0.85f * Sin1(ph[1]);
    }
    case kMfSuper: {
      float y = 0;
      for (int j = 0; j < 7; ++j) {
        float d = inc * k[j];
        float& q = ph[j];
        q += d; if (q >= 1) q -= 1;
        float v;
        switch (O.wa) {
          case 0: v = 2 * q - 1 - Blep(q, d); break;
          case 1: v = ShapePulse(q, d, 0.5f); break;
          case 2: v = ShapeTri(q); break;
          default: v = Sin1(q);
        }
        y += v * (j == 3 ? k[7] : k[8]);
      }
      return y;
    }
    case kMfHarmo: {
      auto harm = [&](float p) {
        float s1 = Sin1(p), c2 = 2 * Sin1(p + 0.25f), sm = 0, sk = s1, y = 0;
        for (int h = 0; h < 8; ++h) {
          y += O.a[h] * sk;
          if (O.q[h] != 0) y += O.q[h] * ShapeTri((h + 1) * p);
          float sn = c2 * sk - sm; sm = sk; sk = sn;
        }
        return y;
      };
      ph[0] += inc; if (ph[0] >= 1) ph[0] -= 1;
      float y = harm(ph[0]);
      if (k[0] > 0.001f) {
        ph[1] += inc * 1.0042f; if (ph[1] >= 1) ph[1] -= 1;
        y += k[0] * harm(ph[1]);
      }
      return y * k[1];
    }
    case kMfKarplus: {
      ph[0] += inc; if (ph[0] >= 1) ph[0] -= 1;
      float s1 = Sin1(ph[0]), c2 = 2 * Sin1(ph[0] + 0.25f), sm = 0, sk = s1, y = 0;
      for (int h = 0; h < O.n; ++h) {
        y += (O.a[h] + O.c[h]) * sk;
        O.a[h] *= O.q[h];
        float sn = c2 * sk - sm; sm = sk; sk = sn;
      }
      float nz = iv.Rnd() * 2 - 1;
      O.S[1] += k[2] * (nz * O.k[0] - O.S[1]);
      O.k[0] *= k[1];
      return y * 0.75f + O.S[1] * 0.8f + nz * k[3];
    }
    case kMfShaper: {
      float& p = ph[0];
      p += inc; if (p >= 1) p -= 1;
      float r = k[0];
      float y = p < r ? -1 + 2 * p / r : 1 - 2 * (p - r) / (1 - r);
      return y * (1 + k[1]) / (1 + k[1] * fabsf(y));
    }
    case kMfFm: {
      ph[0] += inc; if (ph[0] >= 1) ph[0] -= 1;
      ph[1] = MFRKWrap(ph[1] + inc * k[0]);
      float op2 = Sin1(ph[1] + k[2] * (O.S[0] + O.S[1]) * 0.5f);
      O.S[1] = O.S[0]; O.S[0] = op2;
      return Sin1(ph[0] + k[1] * op2);
    }
    case kMfFormant: {
      float& p = ph[0];
      p += inc;
      if (p >= 1) { p -= 1; O.S[0] = 1; }
      O.S[0] *= k[3];
      float x = 2 * p - 1, x2 = x * x, x4 = x2 * x2;
      return O.S[0] * (1 - x4 * x4) * (Sin1(p * k[0]) + k[2] * Sin1(p * k[1])) * 0.8f;
    }
    case kMfChords: {
      float y = 0;
      for (int j = 0; j < O.n; ++j) {
        float d = inc * O.a[j];
        float& q = ph[j];
        q = MFRKWrap(q + d);
        if (O.c[j] == 0) continue;
        float v;
        if (O.wb < 0) {
          auto wv = [&](int i) {
            switch (i) {
              case 0: return 2 * q - 1 - Blep(q, d);
              case 1: return ShapePulse(q, d, 0.5f);
              case 2: return ShapeTri(q);
              default: return Sin1(q);
            }
          };
          float a = wv(O.wa);
          v = k[1] > 0.001f ? a + (wv(O.wa + 1) - a) * k[1] : a;
        } else v = MFRKWtRead(0.875f + 0.125f * k[1], O.wb, q);  // the DIGITAL table
        y += v * O.c[j];
      }
      return y * k[0];
    }
    case kMfNoise: {
      float* S = O.S;
      if ((S[1] -= 1) <= 0) {
        S[1] += k[0];
        S[0] = iv.Rnd() * 2 - 1;
        S[2] = iv.Rnd() < 0.2f ? (iv.Rnd() * 2 - 1) * 1.6f : 0.0f;
      }
      float tw = k[1], nz;
      if (tw < 0.5f) nz = S[2] + (S[0] - S[2]) * (tw * 2);
      else {
        float m = 0;
        for (int j = 0; j < 6; ++j) {
          float& q = ph[1 + j];
          q += O.a[j]; if (q >= 1) q -= 1;
          m += ShapePulse(q, O.a[j], 0.5f);
        }
        nz = S[0] + (m * 0.3f - S[0]) * (tw * 2 - 1);
      }
      ph[0] += inc; if (ph[0] >= 1) ph[0] -= 1;
      float b = k[2], tone = 0;
      if (b > 0.001f) {
        float x = b * 3;
        if (x < 1) tone = Sin1(ph[0]) * x;
        else if (x < 2) { float a = Sin1(ph[0]); tone = a + (ShapeTri(ph[0]) - a) * (x - 1); }
        else { float a = ShapeTri(ph[0]); tone = a + (ShapePulse(ph[0], inc, 0.5f) - a) * (x - 2); }
      }
      return nz * 0.6f + tone * 0.75f;
    }
    case kMfWt: {
      float& p = ph[0];
      p += inc; if (p >= 1) p -= 1;
      float q = std::max(-0.5f, std::min(0.5f, (p - 0.5f) * k[0])) + 0.5f;
      float y = MFRKWtRead(k[1], O.wa, q);
      if (k[2] > 0) { O.S[0] += k[2] * (y - O.S[0]); y = O.S[0]; }
      else if (k[3] > 0) { O.S[0] += k[3] * (y - O.S[0]); y -= O.S[0]; }
      return y;
    }
    case kMfFmRm: {
      float& p = ph[0];
      p += inc; if (p >= 1) p -= 1;
      float y = OscShape(O.w, MFRKWrap(p + k[0] * in), inc);
      return y * (1 - k[1] + k[1] * 1.5f * in);
    }
    case kMfMFilter: {
      float* S = O.S;
      if (O.n == 0) {  // 6 dB: one pole, no resonance
        S[0] += k[2] * (in - S[0]);
        return O.wa == 0 ? S[0] : in - S[0];
      }
      float x = in, y = 0, bp, lp;
      for (int j = 0; j < O.n; ++j) {
        float R = j == O.n - 1 ? k[1] : 0.7071f;
        float hp = MFRKSvf(x, k[0], R, S + 2 * j, bp, lp);
        switch (O.wa) {
          case 0: y = lp; break;
          case 1: y = bp * 2 * R; break;
          case 2: y = hp; break;
          default: y = x - 2 * R * bp;
        }
        x = y;
      }
      return y;
    }
    case kMfDestroy: {
      float x = in;
      if (k[1] > 0) x += (Sin1(0.25f * x * k[0]) - x) * k[1];
      if (k[2] < 1) {
        O.S[1] += k[2];
        if (O.S[1] >= 1) { O.S[1] -= floorf(O.S[1]); O.S[0] = x; }
        x = O.S[0];
      }
      if (k[3] > 0) x = roundf(x * k[3]) / k[3];
      return x;
    }
  }
  return 0;
}

static void MFRKNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (iv.exi[0] != 0x4D46) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 48; ++i) iv.ex[i] = 0;
    for (int i = 1; i < 8; ++i) iv.exi[i] = 0;
    iv.exi[0] = 0x4D46;
  }
  iv.exi[3] = 1;  // the glide starts at the first render
  if (restart) {
    iv.exi[2] = 1;            // the Cycling Envelope restarts (ENV, LOOP)
    iv.ex[1] = iv.ex[11] = 0; // FM feedback
    iv.ex[0] = iv.ex[10] = 0; // KARPLUSSTR's bow, FORMANT's grain
    iv.ex[25] = iv.ex[26] = 0;
  }
}

static void MFRKRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* O1p = P.x[0];
  const float* O2p = P.x[1];
  const float* MX = P.x[2];
  const float* FI = P.x[3];
  const float* CE = P.x[4];
  const float* CM = P.x[5];
  const float pc = P.pitch_c * 0.01f;
  const float bt = n * dtS;
  const float dl = (lvl - l0) / n;
  auto bip = [](float x) { float e = (x - 0.5f) * 2; return e * fabsf(e); };  // bipolar, fine near the detent

  // ---- the Cycling Envelope (once a block)
  const int cmode = MFRKStep(CE[3], 3);  // 0 ENV, 1 RUN, 2 LOOP
  const float rT = 0.001f * powf(10000.0f, CE[0]), fT = 0.001f * powf(10000.0f, CE[1]);
  const float hs = CE[2], hT = hs <= 0.005f ? 0.0f : 0.001f * powf(10000.0f, hs);
  float& cv = iv.ex[28];
  int& cst = iv.exi[1];
  if (iv.exi[2]) { iv.exi[2] = 0; if (cmode != 1) { cst = 0; iv.ex[29] = 0; } }
  if (cmode == 0) {
    if (!gate) cst = 3;
    switch (cst) {
      case 0: cv += bt / rT; if (cv >= 1) { cv = 1; cst = 1; } break;
      case 1: cv -= bt / fT; if (cv <= hs) { cv = hs; cst = 2; } break;
      case 2: cv = hs; break;
      default: cv = std::max(0.0f, cv - bt / fT);
    }
  } else {
    if (cst == 3) cst = 2;
    switch (cst) {
      case 0: cv += bt / rT; if (cv >= 1) { cv = 1; cst = 1; iv.ex[29] = 0; } break;
      case 1: iv.ex[29] += bt; if (iv.ex[29] >= hT) cst = 2; break;
      default: cv -= bt / fT; if (cv <= 0) { cv = 0; cst = 0; }
    }
  }
  const float cyc = cv;

  // ---- glide
  const float gk = MX[3];
  const float gT = 0.002f * powf(1000.0f, gk);
  if (iv.exi[3]) {
    iv.exi[3] = 0;
    if (!(gk > 0.01f && iv.exi[4])) iv.ex[27] = (float)note;
    iv.exi[4] = 1;
  }
  if (gk <= 0.01f) iv.ex[27] = (float)note;
  else iv.ex[27] += ((float)note - iv.ex[27]) * (1 - expf(-bt * 3 / gT));
  const float gp = iv.ex[27];

  // ---- the oscillators' pitches and Types
  const float p1 = gp + pc + 24 * bip(CM[0]) * cyc;
  const float p2 = p1 + TuneSemis(MX[2], 24);
  const float inc1 = std::min(NoteHz(p1) * dtS, 0.45f), inc2 = std::min(NoteHz(p2) * dtS, 0.45f);
  const float i1a = iv.ex[25] > 0 ? iv.ex[25] : inc1, i2a = iv.ex[26] > 0 ? iv.ex[26] : inc2;
  iv.ex[25] = inc1; iv.ex[26] = inc2;
  const float d1 = (inc1 - i1a) / n, d2 = (inc2 - i2a) / n;
  const float cT = bip(CM[1]) * cyc, cW = bip(CM[2]) * cyc;
  MfOsc O1, O2;
  O1.type = MFRKStep(O1p[3], kMfTypes1); O1.b = 0; O1.S = iv.ex;
  O2.type = MFRKStep(O2p[3], kMfTypes2); O2.b = 8; O2.S = iv.ex + 10;
  O1.w = Clamp01(O1p[0] + cW); O1.t = Clamp01(O1p[1] + cT); O1.s = O1p[2];
  O2.w = Clamp01(O2p[0] + cW); O2.t = Clamp01(O2p[1] + cT); O2.s = O2p[2];
  MFRKPrep(iv, O1, inc1, note);
  MFRKPrep(iv, O2, inc2, note);
  const bool proc = O2.type >= kMfMFilter;  // Osc 2 processes Osc 1
  const bool o2in = O2.type >= kMfFmRm;     // Osc 2 takes Osc 1 in
  const bool f1 = O1.fold && !o2in, f2 = O2.fold;
  const float vol1 = MX[0], vol2 = MX[1];
  const float G1 = proc ? 1.0f : vol1, G2 = proc ? 0.0f : vol2;

  // ---- the analog filter: CUTOFF, the Envelope (velocity scaled), KBD TRACK, the Cycling Envelope
  const int ftype = MFRKStep(FI[0], 3);
  const float eoct = 8 * bip(v[2]) * (1 - Clamp01(v[3]) * (1 - vel));
  const float base = 20 * powf(1000.0f, Clamp01(v[0]));
  const float koct = 2 * FI[1] * (gp - 60) / 12 + 7 * bip(FI[2]) * cyc;
  auto Gf = [&](float env) {
    float oc = std::max(-12.0f, std::min(12.0f, eoct * env + koct));
    return GTan(base * exp2f(oc), 10, os);
  };
  const float g1 = Gf(lvl), g0 = iv.ex[24] > 0 ? iv.ex[24] : g1;
  iv.ex[24] = g1;
  const float dg = (g1 - g0) / n;
  const float R = 1.0f - 1.035f * Clamp01(v[1]);
  const float vca = CM[3];
  const float vg = 1 - vca * (1 - cyc);
  float* fs = iv.ex + 22;

  float nb = 0;
  auto stage = [&](float u1, float u2, float g) {  // the oscillators' folds, the mix, the filter (at os x)
    if (f1) u1 = MFRKFold(u1, O1);
    if (f2) u2 = MFRKFold(u2, O2);
    float x = FastTanh((u1 * G1 + u2 * G2) * 0.7f + nb);
    float Re = R + 0.15f * fs[0] * fs[0];  // the damping grows with the level: it sings, but no louder
    float hp = (x - (2 * Re + g) * fs[0] - fs[1]) / (1 + 2 * Re * g + g * g);
    float v1 = g * hp, bp = v1 + fs[0]; fs[0] = bp + v1;
    float v2 = g * bp, lp = v2 + fs[1]; fs[1] = lp + v2;
    float y = ftype == 0 ? lp : ftype == 1 ? bp * 1.4f : hp;
    return FastTanh(y * 0.9f);
  };

  const OsCoef* oc = g_osc[os == 4];
  float xp1 = iv.ex[30], xp2 = iv.ex[31];
  for (int i = 0; i < n; ++i) {
    const float a = i1a + d1 * (i + 1), b = i2a + d2 * (i + 1);
    float o1 = MFRKTick(iv, O1, a, 0);
    if (O1.fold && o2in) o1 = MFRKFold(o1, O1);
    float x1, x2;
    if (proc) {
      float sig = o1 * vol1 * 1.4f;
      x1 = sig + (MFRKTick(iv, O2, b, sig) - sig) * vol2;
      x2 = 0;
    } else {
      x1 = o1;
      x2 = MFRKTick(iv, O2, b, o1);
    }
    nb = (iv.Rnd() - 0.5f) * 2e-4f;  // a breath, so the filter at the top starts singing
    const float g = g0 + dg * (i + 1);
    float y;
    if (os > 1) {
      const float r1 = (x1 - xp1) / os, r2 = (x2 - xp2) / os;
      y = 0;
      for (int j = 1; j <= os; ++j) y = iv.os.dn.Process(stage(xp1 + r1 * j, xp2 + r2 * j, g), oc);
    } else y = stage(x1, x2, g);
    xp1 = x1; xp2 = x2;
    // the DC the folds' asymmetry leaves
    float dc = y - iv.ex[20] + 0.9992f * iv.ex[21];
    iv.ex[20] = y; iv.ex[21] = dc;
    out[i] = dc * 0.8f * vg * (l0 + dl * (i + 1));
  }
  iv.ex[30] = xp1; iv.ex[31] = xp2;
}
