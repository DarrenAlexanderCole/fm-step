// FM-STEP 0.9.40: the eight instruments of tracks 1-8, written from scratch.
//
// Engines 0-23 are Plaits (the CLASSIC sounds). Engines 24-31 are these:
//   24 NERD         0.14.4: the Nord Electro's organs: 9 drawbars, B3 / VOX / FARF / PIPE, click,
//                   percussion; vibrato / chorus, drive and rotary on the track (OrganFx)
//   25 99OB         0.14.4: an OB-X8 voice: 2 oscillators, X-MOD, sync, the OB filters, VINTAGE
//   26 BASS         saw/square + sub -> ladder, accent and slide (303 / SH-101 style)
//   27 NOISE        white..brown noise -> tuned resonant band, body, snap, crush
//   28 GRANULAR     clouds of grains of its own oscillator
//   29 MONO SYNTH   3 oscillators, glide, osc 3 as modulator, drive (the track filter after it)
//   30 FM           0.14.5: the DX7: 6 operators, its 32 algorithms, feedback, rate scaling
//   31 WAVY         0.14.5: after the 3rd Wave: 3 wavetable oscillators layered, the wave envelope, FM, sync
//   32 JUNE         0.16.8: after the Juno-60: DCO pulse / saw / sub / noise, HPF, a 24 dB VCF that
//                   self-oscillates, one delayed LFO, ENV / GATE, the stereo chorus I / II (JunoChorus)
// New instruments take the next number, whatever their family (REDUX or OGFM, internal/sound).
// Each reads its VOICE knobs v1..v4 and OSCILLATOR knobs o1..o4 (0..1).
// Output is roughly -1..1 (like Plaits' int16 / 32768), the amplitude
// envelope already applied.
#pragma once

static const int kInstBase = 24, kInstCount = 26;
static const int kJune = 8;  // 0.16.8
// 0.17.0: instruments that run their own envelope to the end, like DRUM (no chorus; the voice
// ends when it sets iv.done): see InstPerc
static inline bool InstPerc(int kind);
static inline bool IsInst(int engine) { return engine >= kInstBase && engine < kInstBase + kInstCount; }

// ------------------------------------------------------------------ tables
static void WyInit();
static float g_sin[4097];
static const int kWtLen = 1024, kWtWaves = 8, kWtMips = 6;
static float g_wt[kWtWaves][kWtMips][kWtLen + 1];

static inline float Sin1(float ph) {  // ph in cycles (any value)
  ph -= floorf(ph);
  float x = ph * 4096.0f;
  int i = (int)x;
  float f = x - i;
  return g_sin[i] + f * (g_sin[i + 1] - g_sin[i]);
}

static void InstInit() {
  for (int i = 0; i <= 4096; ++i) g_sin[i] = sinf(6.2831853f * i / 4096.0f);
  // wavetables: harmonic spectra, band-limited per mip level (256, 128 ... 8 harmonics)
  for (int w = 0; w < kWtWaves; ++w)
    for (int m = 0; m < kWtMips; ++m) {
      int hmax = 256 >> m;
      float* t = g_wt[w][m];
      for (int i = 0; i < kWtLen; ++i) t[i] = 0;
      float peak = 0;
      for (int k = 1; k <= hmax; ++k) {
        float a = 0;
        switch (w) {
          case 0: a = k == 1 ? 1 : 0; break;                                      // sine
          case 1: a = (k & 1) ? ((((k - 1) / 2) & 1) ? -1.0f : 1.0f) / (k * k) : 0; break;  // triangle
          case 2: a = 1.0f / k; break;                                            // saw
          case 3: a = (k & 1) ? 1.0f / k : 0; break;                              // square
          case 4: a = sinf(3.14159265f * k * 0.25f) / k; break;                   // pulse 25 %
          case 5: a = (expf(-(k - 3) * (k - 3) / 2.0f) + 0.7f * expf(-(k - 8) * (k - 8) / 3.0f) + 0.2f / k); break;  // vowel
          case 6: a = (k == 1 || k == 2 || k == 3 || k == 4 || k == 6 || k == 8) ? 1.0f / sqrtf((float)k) : 0; break;  // organ
          case 7: a = ((k - 1) % 4 == 0) ? 1.0f / sqrtf((float)k) : 0; break;     // glass
        }
        if (a == 0) continue;
        for (int i = 0; i < kWtLen; ++i) t[i] += a * g_sin[((long)k * i * 4) & 4095];
      }
      for (int i = 0; i < kWtLen; ++i) peak = std::max(peak, fabsf(t[i]));
      for (int i = 0; i < kWtLen; ++i) t[i] /= (peak > 0 ? peak : 1);
      t[kWtLen] = t[0];
    }
  WyInit();
}

static inline float WtRead(int w, int mip, float ph) {
  ph -= floorf(ph);
  float x = ph * kWtLen;
  int i = (int)x;
  float f = x - i;
  const float* t = g_wt[w][mip];
  return t[i] + f * (t[i + 1] - t[i]);
}

static inline float Blep(float t, float dt) {
  if (t < dt) { t /= dt; return t + t - t * t - 1.0f; }
  if (t > 1.0f - dt) { t = (t - 1.0f) / dt; return t * t + t + t + 1.0f; }
  return 0;
}
// band-limited oscillator: 0 saw, 1 square, 2 pulse 25 %, 3 triangle (0.9.40 sounds)
static inline float Osc(int wave, float ph, float dt) {
  switch (wave) {
    case 0: return 2 * ph - 1 - Blep(ph, dt);
    case 1: case 2: {
      float pw = wave == 1 ? 0.5f : 0.25f;
      float p2 = ph + 1 - pw; p2 -= floorf(p2);
      return (ph < pw ? 1.0f : -1.0f) + Blep(ph, dt) - Blep(p2, dt);
    }
    default: return 4 * fabsf(ph - 0.5f) - 1;
  }
}

// 0.9.41: one SHAPE knob, no steps. 0 sine -> .25 triangle -> .5 saw ->
// .75 square -> 1 a narrow pulse. Every shape is lined up with the sine (same
// zero crossing, same sign), so the crossfades in between are smooth.
static inline float ShapeSine(float ph) { return Sin1(ph); }
static inline float ShapeTri(float ph) { float q = ph + 0.25f; q -= floorf(q); return 1 - 4 * fabsf(q - 0.5f); }
static inline float ShapeSaw(float ph, float dt) { float q = ph + 0.5f; q -= floorf(q); return 2 * q - 1 - Blep(q, dt); }
static inline float ShapePulse(float ph, float dt, float pw) {
  float p2 = ph + 1 - pw; p2 -= floorf(p2);
  return (ph < pw ? 1.0f : -1.0f) + Blep(ph, dt) - Blep(p2, dt) - (2 * pw - 1);  // no DC as it narrows
}
static inline float OscShape(float shape, float ph, float dt) {
  float s = std::max(0.0f, std::min(1.0f, shape)) * 4.0f;
  if (s < 1) { float a = ShapeSine(ph); return a + (ShapeTri(ph) - a) * s; }
  if (s < 2) { float a = ShapeTri(ph); return a + (ShapeSaw(ph, dt) - a) * (s - 1); }
  if (s < 3) { float a = ShapeSaw(ph, dt); return a + (ShapePulse(ph, dt, 0.5f) - a) * (s - 2); }
  return ShapePulse(ph, dt, 0.5f - 0.42f * (s - 3));
}
// a tuning knob that moves smoothly but rests on the semitones (centre 0.5)
static inline float TuneSemis(float x, float range) {
  float st = (x - 0.5f) * 2.0f * range;
  float r = roundf(st), f = st - r;
  return r + 4.0f * f * f * f;
}
static inline float Clamp01(float x) { return std::max(0.0f, std::min(1.0f, x)); }
// 0.14.5 FM: an operator's RATIO knob rests on the DX7's coarse ratios (0.50, 1, 2 .. 31) and glides between
static inline float DxRatio(float x) {
  float s = Clamp01(x) * 31, r = roundf(s), f = s - r, st = r + 4 * f * f * f;
  int i = std::max(0, std::min(30, (int)floorf(st)));
  float a = i == 0 ? 0.5f : (float)i, b = (float)(i + 1);
  return a + (b - a) * (st - i);
}

// 0.14.5 WAVY: eight wavetables of 32 waves each (the WAVE knob's 64 positions glide between
// them), after the 3rd Wave's. Each wave is written as its harmonics (WyHarm; the screen's
// wavyHarm in cmd/fmstep is the same) and built band-limited per mip with an inverse FFT.
static const int kWyTables = 8, kWyWaves = 32, kWyLen = 1024, kWyMips = 6, kWyH = 256;
static float g_wy[kWyTables][kWyWaves][kWyMips][kWyLen + 1];

static inline uint32_t WyHash(uint32_t x) {  // (the same in wavyHash)
  x ^= 0x9E3779B9u; x ^= x << 13; x ^= x >> 17; x ^= x << 5; x ^= x << 13; x ^= x >> 17; x ^= x << 5;
  return x;
}
// harmonic k (1..) of wave x (0..1) of table tb: a cos + b sin
static void WyHarm(int tb, float x, int k, float& a, float& b) {
  const float PI = 3.14159265f;
  float kf = (float)k;
  a = b = 0;
  switch (tb) {
    case 0: {  // ANALOG: sine > triangle > saw > square > pulse 10 %
      auto sh = [&](int s, float& ca, float& cb) {
        ca = cb = 0;
        switch (s) {
          case 0: cb = k == 1 ? 1 : 0; break;
          case 1: cb = (k & 1) ? (((k - 1) / 2) & 1 ? -1.0f : 1.0f) * 8 / (PI * PI * kf * kf) : 0; break;
          case 2: cb = ((k & 1) ? 2.0f : -2.0f) / (PI * kf); break;
          default: {
            float w = s == 3 ? 0.5f : 0.1f;  // a pulse, high for w of the cycle, lined up with the square
            ca = sinf(2 * PI * kf * w) / (PI * kf) * 2;
            cb = (1 - cosf(2 * PI * kf * w)) / (PI * kf) * 2;
          }
        }
      };
      float s = x * 4; int i = std::min(3, (int)s); float f = s - i;
      float a0, b0, a1, b1; sh(i, a0, b0); sh(i + 1, a1, b1);
      a = a0 + (a1 - a0) * f; b = b0 + (b1 - b0) * f;
      break;
    }
    case 1: {  // RESO: a saw through a resonant peak that climbs the harmonics
      float hc = 1 + 46 * x, w = 1 + 0.12f * hc;
      b = (1 / kf) * (0.35f + 5 * expf(-(kf - hc) * (kf - hc) / (w * w)));
      break;
    }
    case 2: {  // VOCAL: A > E > I > O > U, two formants each (in harmonics of a low voice)
      static const float F[5][2] = {{7, 11}, {4, 19}, {3, 23}, {4.5f, 8}, {3, 6}};
      float s = x * 4; int i = std::min(3, (int)s); float f = s - i;
      float f1 = F[i][0] + (F[i + 1][0] - F[i][0]) * f, f2 = F[i][1] + (F[i + 1][1] - F[i][1]) * f;
      b = (expf(-(kf - f1) * (kf - f1) / 3) + 0.6f * expf(-(kf - f2) * (kf - f2) / 6) + 0.12f / kf) * ((k & 1) ? 1 : -1);
      break;
    }
    case 3: {  // ORGAN: registrations, from a flute to full (8', 4', 2 2/3', 2', 1 3/5', 1 1/3', 1')
      static const int H[7] = {1, 2, 3, 4, 5, 6, 8};
      for (int j = 0; j < 7; ++j)
        if (k == H[j]) b = Clamp01(x * 7.5f - j + 1) * (j == 0 ? 1.0f : 0.8f);
      break;
    }
    case 4: {  // GLASS: a sparse, bright band that moves up
      if (k == 1) b = 0.6f;
      else if ((k - 1) % 4 == 0) { float c = 5 + 60 * x; b = expf(-(kf - c) * (kf - c) / 120) / sqrtf(kf * 0.2f); }
      break;
    }
    case 5: {  // SYNC: a saw hard-synced at 1 .. 8 times its pitch (its harmonics, by a DFT)
      float r = 1 + 7 * x;
      const int N = 512;
      for (int i = 0; i < N; ++i) {
        float t = (i + 0.5f) / N, q = r * t; q -= floorf(q);
        float y = 2 * q - 1;
        a += y * Sin1(kf * t + 0.25f); b += y * Sin1(kf * t);  // (the table sine: quick at start)
      }
      a *= 2.0f / N; b *= 2.0f / N;
      break;
    }
    case 6: {  // PWM: a pulse from square to a needle (2 %)
      float w = 0.5f - 0.48f * x;
      a = sinf(2 * PI * kf * w) / (PI * kf) * 2;
      b = (1 - cosf(2 * PI * kf * w)) / (PI * kf) * 2;
      break;
    }
    default: {  // DIGITAL: eight spectra drawn at random (the same every time), one into the next
      float s = x * 7; int i = std::min(6, (int)s); float f = s - i;
      auto amp = [&](int j) {
        uint32_t h = WyHash((uint32_t)(j * 7919 + k * 104729));
        float u = (h >> 8) * (1.0f / 16777216.0f);
        float v = u * u * u / sqrtf(kf) * (k <= 48 ? 1.0f : 0.2f);
        return (h & 1) ? v : -v;
      };
      b = amp(i) + (amp(i + 1) - amp(i)) * f;
      break;
    }
  }
}

// in-place complex FFT, n a power of 2 (inverse: sign +1)
static void WyFFT(float* re, float* im, int n, float sign) {
  for (int i = 1, j = 0; i < n; ++i) {
    int bit = n >> 1;
    for (; j & bit; bit >>= 1) j ^= bit;
    j ^= bit;
    if (i < j) { std::swap(re[i], re[j]); std::swap(im[i], im[j]); }
  }
  for (int len = 2; len <= n; len <<= 1) {
    float ang = sign * 2 * 3.14159265358979f / len;
    float wr = cosf(ang), wi = sinf(ang);
    for (int i = 0; i < n; i += len) {
      float cr = 1, ci = 0;
      for (int j = 0; j < len / 2; ++j) {
        float ur = re[i + j], ui = im[i + j];
        float vr = re[i + j + len / 2] * cr - im[i + j + len / 2] * ci;
        float vi = re[i + j + len / 2] * ci + im[i + j + len / 2] * cr;
        re[i + j] = ur + vr; im[i + j] = ui + vi;
        re[i + j + len / 2] = ur - vr; im[i + j + len / 2] = ui - vi;
        float t = cr * wr - ci * wi; ci = cr * wi + ci * wr; cr = t;
      }
    }
  }
}

static void WyInit() {
  static float A[kWyH + 1], B[kWyH + 1], re[kWyLen], im[kWyLen];
  for (int tb = 0; tb < kWyTables; ++tb)
    for (int w = 0; w < kWyWaves; ++w) {
      float x = (float)w / (kWyWaves - 1);
      for (int k = 1; k <= kWyH; ++k) WyHarm(tb, x, k, A[k], B[k]);
      float peak = 0;
      for (int m = 0; m < kWyMips; ++m) {
        int hmax = kWyH >> m;
        for (int i = 0; i < kWyLen; ++i) re[i] = im[i] = 0;
        for (int k = 1; k <= hmax; ++k) {  // x(t) = sum a cos + b sin = Re sum (a - ib) e^(i k t)
          re[k] = A[k]; im[k] = -B[k];
        }
        WyFFT(re, im, kWyLen, 1);
        float* t = g_wy[tb][w][m];
        for (int i = 0; i < kWyLen; ++i) t[i] = re[i];
        if (m == 0) for (int i = 0; i < kWyLen; ++i) peak = std::max(peak, fabsf(t[i]));
        float g = 1.0f / (peak > 1e-6f ? peak : 1);
        for (int i = 0; i < kWyLen; ++i) t[i] *= g;
        t[kWyLen] = t[0];
      }
    }
}

static inline float WyRead(int tb, float pos, int mip, float ph) {  // pos 0..1 across the table
  float fp = Clamp01(pos) * (kWyWaves - 1);
  int w = std::min(kWyWaves - 2, (int)fp);
  float fw = fp - w;
  float x = ph * kWyLen;
  int i = (int)x;
  float f = x - i;
  const float* t0 = g_wy[tb][w][mip];
  const float* t1 = g_wy[tb][w + 1][mip];
  float a = t0[i] + f * (t0[i + 1] - t0[i]), b = t1[i] + f * (t1[i + 1] - t1[i]);
  return a + (b - a) * fw;
}

static inline float FastTanh(float x) {  // Pade 7/6, within 2e-6 of tanh up to |x| 5
  x = std::max(-5.0f, std::min(5.0f, x));
  float x2 = x * x;
  return x * (135135.0f + x2 * (17325.0f + x2 * (378.0f + x2))) / (135135.0f + x2 * (62370.0f + x2 * (3150.0f + x2 * 28.0f)));
}

// 0.14.0: a 4-pole ladder for THUD and MOD26. comp: how much of the input goes
// round the feedback. THUD (0.95) keeps its low end as RESONANCE comes up and
// loud VCO levels overload the input tanh, like the Minitaur; MOD26 (0) thins
// out like the 2600's 4012 and sings a sine at the top.
struct BassLadder {
  float s[4] = {0, 0, 0, 0}, y = 0;
  float Process(float x, float G, float k, float comp = 0.95f) {
    float u = tanhf(x * (1 + k * comp) - k * tanhf(y));
    float v = u;
    for (int i = 0; i < 4; ++i) {
      float d = (v - s[i]) * G;
      float lp = d + s[i];
      s[i] = lp + d;
      v = lp;
    }
    y = v;
    return v;
  }
  // 0.15.0: the same at 4x (G for 4x the rate), with the quick tanh
  float ProcessOs(float x, float G, float k, float comp = 0.95f) {
    float u = FastTanh(x * (1 + k * comp) - k * FastTanh(y));
    float v = u;
    for (int i = 0; i < 4; ++i) {
      float d = (v - s[i]) * G;
      float lp = d + s[i];
      s[i] = lp + d;
      v = lp;
    }
    y = v;
    return v;
  }
};

// 0.15.0 (B): the analog stages 4x oversampled. A filter that is driven or
// resonant, and the tanh stages around it, make harmonics far above the top of
// the audio; at 48 kHz those fold back down as inharmonic fizz (worst at high
// RESONANCE, hard drive, high notes). Run at 192 kHz instead: the input
// is stepped up by straight lines (the oscillators are already band-limited),
// the stages run four times a sample, and an 8-pole Butterworth at 19 kHz takes
// the result back down. OS 0 (the engine's command) gives the old 1x path, the
// same sample for sample as 0.14.9, to compare.
//
// 4x costs about twice the voice work of 1x, so it is governed (OS 1, the
// default): 4x while the period renders in under 3 of its 5 ms, 2x above
// that, 1x above it again, and back up a step after two quiet seconds. The
// change lands between blocks and the filters keep their state, so it is not
// heard as a click; only the fizz comes and goes. OS 2 / OS 4 hold a rate.
static const int kOs = 4;                  // the most
static std::atomic<int> g_inst_os{1};      // 0: 1x, 1: governed, 2 / 4: held there
static std::atomic<int> g_os_now{kOs};     // the rate the voices render at now (1, 2, 4)

static inline float GTan(float hz, float lo, int os) {  // a zero-delay filter's g, at os times the rate
  return tanf(3.14159265f * std::max(lo, std::min(hz, 0.42f * kSR)) / (kSR * os));
}

struct OsCoef { float b0, b1, b2, a1, a2; };
static OsCoef g_osc[2][4];  // the 8-pole Butterworth at 2x [0] and 4x [1] (OsInit, at the start)

static void OsInit() {
  const float q[4] = {0.50980f, 0.60134f, 0.89998f, 2.56292f};
  for (int r = 0; r < 2; ++r) {
    const float w = 6.2831853f * 19000.0f / (kSR * (2 << r)), cw = cosf(w), sw = sinf(w);
    for (int i = 0; i < 4; ++i) {
      float al = sw / (2 * q[i]), a0 = 1 + al;
      g_osc[r][i] = {(1 - cw) * 0.5f / a0, (1 - cw) / a0, (1 - cw) * 0.5f / a0, -2 * cw / a0, (1 - al) / a0};
    }
  }
}

struct OsDown {  // the 8-pole Butterworth (four biquads, transposed form 2)
  float z[4][2] = {};
  float Process(float x, const OsCoef* c) {
    for (int i = 0; i < 4; ++i) {
      float y = c[i].b0 * x + z[i][0];
      z[i][0] = c[i].b1 * x - c[i].a1 * y + z[i][1];
      z[i][1] = c[i].b2 * x - c[i].a2 * y;
      x = y;
    }
    return x;
  }
};

struct Os4 {
  float xp = 0;
  OsDown dn;
  // f(x) is the stage at r (2 or 4) times the rate; returns one sample at the 1x rate
  template <class F> float Run(float x, int r, F f) {
    const OsCoef* c = g_osc[r == 4];
    const float d = (x - xp) / r;
    float y = 0;
    for (int j = 1; j <= r; ++j) y = dn.Process(f(xp + d * j), c);
    xp = x;
    return y;
  }
};

// ------------------------------------------------------------------ voice state
struct Grain { float ph, inc, age, len, gain, wsh, wx; int wa; bool rev; };
struct InstVoice {
  float ph[16] = {};    // partial / operator / unison phases
  float penv[16] = {};  // per-partial level (additive)
  float t = 0;       // seconds since note on
  float cur = 60;    // current pitch (notes), for glide
  float fenv = 0;    // filter / sweep envelope 0..1
  float lvl0 = 0;    // last block's amplitude (interpolated inside a block)
  float fb = 0;      // FM feedback memory
  float nz[7] = {};     // noise colour filter states
  float bp_lo = 0, bp_bd = 0, hp = 0;  // noise band filter / highpass
  float hold = 0; int hold_n = 0;      // crush
  float body_ph = 0;
  float spawn = 0;   // granular spawn accumulator
  Grain gr[12] = {};
  int ngr = 0;
  Ladder lad;
  uint32_t rng = 1;
  float sub_ph = 0;
  bool accent = false;
  BassLadder bl;          // 0.14.0 BASS
  Os4 os;                 // 0.15.0: the filter's 4x oversampling
  int fstage = 0;         // BASS filter EG: 0 attack, 1 decay / sustain
  float drift2 = 0;       // BASS: VCO 2's own slow wander, cents
  float sh = 0, shclk = 0;  // MOD26: sample & hold value, its clock's phase
  bool done = false;      // DRUM: its own envelope has finished (the voice can go)
  bool fresh = false;     // a new note (BASS NOTE SYNC)
  float sv1 = 0, sv2 = 0;  // FBOX: the 12 dB filter's states
  float prev2 = 0;        // FBOX: VCO 2 held back a sample (its sync jumps are smoothed both sides)
  float dr[4] = {};       // FBOX: each VCO's drift, semitones; 99OB: VINTAGE's offsets (set at the note)
  float onset[9] = {};    // NERD: samples until each drawbar's contact closes (the click)
  float pdet[9] = {};     // NERD PIPE: each rank's tuning, cents
  float perc = 0, clk = 0;  // NERD: the percussion's envelope, the click burst
  bool perc_leg = false;  // NERD: another key was down at the note (single-triggered percussion)
  float ex[48] = {};      // 0.17.0: scratch state for the instruments in their own headers (inst_*.h)
  int exi[8] = {};
  float Rnd() { rng ^= rng << 13; rng ^= rng >> 17; rng ^= rng << 5; return (rng >> 8) * (1.0f / 16777216.0f); }
};


struct InstParams {
  int kind = 0;       // 0..kInstCount-1
  float v[4];         // VOICE knobs
  float x[6][4];      // 0.9.41 OSCILLATOR layers (osc / operator / layer 1-6, 0.14.5): x[0] = o1..o4
  float a, d, s, r;   // the AMP page, seconds / level
  float pitch_c = 0;  // LFO to pitch, cents
  float v1_mod = 0;   // LFO to the VOICE K1 knob
  float jlfo0 = 0, jlfo1 = 0, jlfo_amp = 1;  // 0.16.8 JUNE: its LFO at the block's start and end, the DELAY's fade-in
};

// WIRE:include (generated: wire.py)
#include "inst_sb37.h"
#include "inst_impac.h"
#include "inst_x999.h"
#include "inst_hexd.h"
#include "inst_farm.h"
#include "inst_opx8.h"
#include "inst_mfrk.h"
#include "inst_bs2.h"
#include "inst_nymf.h"
#include "inst_rev2.h"
#include "inst_sup6.h"
#include "inst_wpst.h"
#include "inst_opsx.h"
#include "inst_bfrg.h"
#include "inst_strx.h"
#include "inst_jp08.h"
#include "inst_lyra.h"
// WIRE:include end
static float g_inst_last[kTracks];  // the track's last played pitch (glide source)
static double g_inst_time = 0;      // 0.14.4: seconds since start (NERD's tonewheels turn all the time)
static float g_june_ph[kTracks];    // 0.16.8 JUNE: the track's one LFO (a triangle), its phase
static double g_june_t0[kTracks];   // when the track's last non-legato key went down (the LFO DELAY)

// Called by NoteOn for an instrument voice. legato: another note of the track still held.
static void InstNoteOn(InstVoice& iv, int kind, int t, int note, float vel, bool legato, bool restart) {
  if (restart) {  // a slide keeps the envelopes going
    iv.t = 0;
    if (kind != 1 && kind != 2 && kind != 3 && kind != 7) iv.fenv = 1;  // 99OB, BASS, FBOX, WAVY: the filter EG attacks from where it is
    iv.fstage = 0;
    iv.fresh = true;
    iv.done = false;
  }
  iv.accent = vel > 0.85f;
  iv.rng = 0x9E3779B9u ^ (uint32_t)(note * 7919 + t * 104729 + (int)(vel * 1000));
  bool glide = (kind == 2 || kind == 5) && legato;  // BASS, MONO glide when legato
  if (glide) iv.cur = g_inst_last[t];
  else iv.cur = (float)note;
  if (restart) {
    // BASS: the VCOs run free (NOTE SYNC resets them in InstRender)
    if (kind != 2) for (int i = 0; i < 16; ++i) { iv.ph[i] = kind == 4 ? 0 : (kind == 0 ? 0 : iv.Rnd()); iv.penv[i] = 1; }
    if (kind == 4) { iv.fenv = 0; for (int i = 0; i < 7; ++i) iv.nz[i] = 0; iv.bp_lo = iv.bp_bd = iv.hp = 0; }  // DRUM: every hit the same
    if (kind == 6 || kind == 7) { for (int i = 0; i < 6; ++i) iv.ph[i] = 0; iv.prev2 = 0; }  // FM, WAVY: clean attack
    if (kind == 3) for (int i = 0; i < 3; ++i) iv.dr[i] = (iv.Rnd() - 0.5f) * 0.08f;  // FBOX: +/- 4 cents
    if (kind == 1) for (int i = 0; i < 4; ++i) iv.dr[i] = iv.Rnd() * 2 - 1;  // 99OB: this voice's calibration
    if (kind == 0) iv.perc_leg = legato;
    if (kind == kJune) { iv.sub_ph = 0; iv.sv1 = 0; }
    iv.fb = 0;
    iv.body_ph = 0;
    iv.ngr = 0;
    iv.spawn = 1;
    iv.hold_n = 0;
  }
// WIRE:noteon (generated: wire.py)
  switch (kind) {
    case 9: SB37NoteOn(iv, note, vel, legato, restart); break;
    case 10: IMPACNoteOn(iv, note, vel, legato, restart); break;
    case 11: X999NoteOn(iv, note, vel, legato, restart); break;
    case 12: HEXDNoteOn(iv, note, vel, legato, restart); break;
    case 13: FARMNoteOn(iv, note, vel, legato, restart); break;
    case 14: OPX8NoteOn(iv, note, vel, legato, restart); break;
    case 15: MFRKNoteOn(iv, note, vel, legato, restart); break;
    case 16: BS2NoteOn(iv, note, vel, legato, restart); break;
    case 17: NYMFNoteOn(iv, note, vel, legato, restart); break;
    case 18: REV2NoteOn(iv, note, vel, legato, restart); break;
    case 19: SUP6NoteOn(iv, note, vel, legato, restart); break;
    case 20: WPSTNoteOn(iv, note, vel, legato, restart); break;
    case 21: OPSXNoteOn(iv, note, vel, legato, restart); break;
    case 22: BFRGNoteOn(iv, note, vel, legato, restart); break;
    case 23: STRXNoteOn(iv, note, vel, legato, restart); break;
    case 24: JP08NoteOn(iv, note, vel, legato, restart); break;
    case 25: LYRANoteOn(iv, note, vel, legato, restart); break;
  }
// WIRE:noteon end
  if (kind == kJune && !legato) g_june_t0[t] = g_inst_time;  // the DELAY works only non-legato (manual p19)
  g_inst_last[t] = (float)note;
}

// Render n frames of one instrument voice into out (mono). lvl: the amplitude
// envelope at the end of this block.
static void InstRender(InstVoice& iv, const InstParams& P, int note, float vel, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const float* v = P.v;
  const float* o = P.x[0];
  float v1 = Clamp01(v[0] + P.v1_mod);
  float l0 = iv.lvl0, dl = (lvl - l0) / n;
  iv.lvl0 = lvl;
  float pc = P.pitch_c * 0.01f;
  const int os = g_os_now.load(std::memory_order_relaxed);  // 0.15.0: the filters at 1x, 2x or 4x
  using Q1 = std::false_type;  // a stage at the 1x rate, with tanhf (as before 0.15.0)
  using Q4 = std::true_type;   // oversampled, with FastTanh
  switch (P.kind) {
  case 0: {  // ---------------------------------------------------- NERD
    // 0.14.4: the Nord Electro 7's organs (Instruments/Nord Electro_7_User_Manual.pdf).
    // VOICE: MODEL (B3, VOX, FARF, PIPE), DRIVE, ROTARY (OFF, SLOW, FAST), SHIFT: VIB/CHORUS
    // BARS 1-3: 16', 5 1/3', 8', SHIFT: CLICK  · BARS 4-6: 4', 2 2/3', 2', SHIFT: TONE
    // BARS 7-9: 1 3/5', 1 1/3', 1', SHIFT: SWELL · PERC: LEVEL, DECAY, HARMONIC (2ND / 3RD), SHIFT: POLY
    // The drawbars rest on 0..8. The tonewheels turn all the time: a partial starts at the phase the
    // wheel is at (g_inst_time), so the same pitch from two keys adds up as on the organ. Vibrato /
    // chorus, drive and the rotary are the track's (OrganFx, after the voices).
    int model = std::max(0, std::min(3, (int)lrintf(Clamp01(v[0]) * 3)));
    const float* L1 = P.x[0];
    const float* L2 = P.x[1];
    const float* L3 = P.x[2];
    const float* K = P.x[3];
    float bars[9] = {L1[0], L1[1], L1[2], L2[0], L2[1], L2[2], L3[0], L3[1], L3[2]};
    float click = L1[3], tone = L2[3];
    float plev = K[0] * K[0], pdec = 0.05f * powf(8.0f, K[1]);       // PERC: level, decay 50 ms .. .4 s (time constant)
    int pidx = K[2] >= 0.5f ? 4 : 3;                                 // the 3rd harmonic (2 2/3') or the 2nd (4')
    bool b3 = model == 0, pipe = model == 3;
    // the footages, in semitones from 8' (tempered: the tonewheels / dividers) and, for PIPE, pure ratios
    static const float kSemi[9] = {-12, 19 - 12, 0, 12, 19, 24, 28, 31, 36};
    static const float kRatio[9] = {0.5f, 1.5f, 1, 2, 3, 4, 5, 6, 8};
    float base = (float)note + pc;
    if (iv.fresh) {  // a new key: the contacts, the percussion, the wheels' phases
      iv.fresh = false;
      for (int k = 0; k < 9; ++k) {
        float semi = kSemi[k];
        if (b3) { float m = (float)note + semi; while (m > 102) m -= 12; while (m < 24) m += 12; semi = m - note; }  // foldback
        float hz = pipe ? NoteHz((float)note) * kRatio[k] : NoteHz((float)note + semi);
        double cyc = (double)hz * g_inst_time;
        iv.ph[k] = (float)(cyc - floor(cyc));
        iv.onset[k] = iv.Rnd() * click * 0.0045f * kSR;              // each contact closes at its own moment
        iv.pdet[k] = (iv.Rnd() - 0.5f) * 3.0f;                       // PIPE: each rank a little off (cents)
      }
      iv.clk = click;
      bool poly = K[3] >= 0.5f;
      iv.perc = (b3 && plev > 0.0001f && (poly || !iv.perc_leg)) ? 1.0f : 0.0f;  // single-triggered, as on the B3
      iv.fstage = 0;
    }
    if (!gate && iv.fstage == 0) { iv.fstage = 1; iv.clk = std::max(iv.clk, click * 0.6f); }  // the contacts open
    float lv[9], inc[9], tot = 0;
    int mips[9];
    for (int k = 0; k < 9; ++k) {
      int step = (int)lrintf(Clamp01(bars[k]) * 8);                  // drawbar 0..8, 3 dB a step
      lv[k] = step ? powf(10.0f, -(8 - step) * 3.0f / 20.0f) : 0;
      if (k == 8 && b3 && plev > 0.0001f) lv[k] = 0;                 // percussion takes the 1' drawbar's key contact
      tot += lv[k];
      float semi = kSemi[k];
      if (b3) { float m = (float)note + semi; while (m > 102) m -= 12; while (m < 24) m += 12; semi = m - note; }
      float hz = pipe ? NoteHz(base + iv.pdet[k] * 0.01f) * kRatio[k] : NoteHz(base + semi);
      inc[k] = std::min(hz * dtS, 0.45f);
      float hmax = 0.45f / std::max(1e-6f, inc[k]);
      int m = 0;
      while (m < kWtMips - 1 && (256 >> m) > hmax) ++m;
      mips[k] = m;
    }
    float pl = plev * 1.1f;
    float pd = expf(-dtS / pdec);
    // energy robbing: more drawbars, a little less each (the tonewheel organ's squeeze)
    float norm = 0.24f / sqrtf(std::max(1.0f, tot * 0.6f)) / (0.35f + 0.65f * vel);  // (organs don't play loud or soft)
    float leak = b3 ? 0.0035f : 0;                                   // B3: the wheels next door, faint
    float tk = 1 - expf(-6.2831853f * (1500.0f * powf(12.0f, tone)) / kSR);  // B3: the preamp's tone
    float ck = expf(-dtS / 0.003f), cbk = 1 - expf(-6.2831853f * 2500.0f / kSR);
    float thin = 1 - expf(-6.2831853f * 260.0f / kSR);               // FARF: thin (a gentle low cut)
    for (int i = 0; i < n; ++i) {
      float s = 0;
      for (int k = 0; k < 9; ++k) {
        float a = lv[k] + leak;
        if (k == pidx && iv.perc > 1e-5f) a += iv.perc * pl;
        float p = iv.ph[k];
        iv.ph[k] += inc[k]; if (iv.ph[k] >= 1) iv.ph[k] -= 1;
        if (a <= 0) continue;
        if (iv.onset[k] > 0) { iv.onset[k] -= 1; continue; }
        float w;
        switch (model) {
          case 0: w = Sin1(p); break;
          case 1: { float tr = WtRead(1, mips[k], p), sq = WtRead(3, mips[k], p); w = tr + (sq - tr) * tone * 0.8f; break; }  // VOX: flute .. reed
          case 2: { float sw = WtRead(2, mips[k], p), pu = WtRead(4, mips[k], p); w = (sw + (pu - sw) * tone) * 1.6f; break; }  // FARF: buzz
          default: w = Sin1(p) + tone * (0.35f * Sin1(2 * p) + 0.14f * Sin1(3 * p)); break;  // PIPE: a principal
        }
        s += a * w;
      }
      iv.perc *= pd;
      s *= norm;
      if (iv.clk > 1e-4f) {  // the key click: a burst of contact noise (PIPE: the chiff, softer, airier)
        float nz = iv.Rnd() * 2 - 1;
        iv.nz[0] += cbk * (nz - iv.nz[0]);
        s += (nz - iv.nz[0]) * iv.clk * (pipe ? 0.05f : 0.12f);
        iv.clk *= pipe ? expf(-dtS / 0.02f) : ck;
      }
      if (b3) { iv.hp += tk * (s - iv.hp); s = iv.hp; }
      else if (model == 2) { iv.bp_lo += thin * (s - iv.bp_lo); s -= iv.bp_lo * 0.85f; }
      out[i] = s * (l0 + dl * (i + 1));
    }
    break;
  }
  case 1: {  // ---------------------------------------------------- 99OB
    // 0.14.4: the Oberheim OB-X8 (Instruments/OB-X8-Users-Guide-1.0.pdf): one of its voices.
    // VOICE: FREQ, RES (none of the filters self-oscillates), MOD (the filter envelope's amount), SHIFT: TYPE
    //   (X 2-POLE: the OB-X's SEM, Xa 2-POLE and Xa 4-POLE: the CEM3320, HP, BP, NOTCH: the SEM modes)
    // OSC 1: WAVE (TRI, SAW, PULSE, SAW+PULSE as the two switches), PULSE WIDTH (both oscillators, as the
    //   panel knob: square .. gone), LEVEL, SHIFT: X-MOD (OSC 2's saw into OSC 1's pitch)
    // OSC 2: PITCH, WAVE, LEVEL, SHIFT: SYNC (OSC 2 hard-synced to OSC 1)
    // CONTROL: DETUNE (OSC 2), VINTAGE (each voice its own calibration, and wander), NOISE, SHIFT: F-ENV > OSC 2
    // FILTER EG: ATTACK, DECAY, SUSTAIN, SHIFT: RELEASE. The AMP page is the volume envelope.
    const float* A = P.x[0];
    const float* B = P.x[1];
    const float* C = P.x[2];
    const float* E = P.x[3];
    float vin = C[1];
    iv.drift2 = iv.drift2 * 0.9992f + (iv.Rnd() - 0.5f) * 0.06f;   // a slow wander
    float wob = vin * iv.drift2 * 0.04f;                            // semitones
    // the filter envelope (CEM3310: the attack aims past the top), its times a little off with VINTAGE
    float tsc = 1 + vin * 0.5f * iv.dr[3];
    float atk = 0.0005f * powf(8000.0f, E[0]) * tsc;               // 0.5 ms .. 4 s
    float dec = 0.005f * powf(1200.0f, E[1]) * tsc;                // 5 ms .. 6 s
    float rel = 0.005f * powf(1200.0f, E[3]) * tsc;
    float sus = E[2];
    float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec), kr = expf(-6.9f * dtS / rel);
    float eg0 = iv.fenv;
    for (int i = 0; i < n; ++i) {
      if (!gate) iv.fenv *= kr;
      else if (iv.fstage == 0) { iv.fenv += (1.25f - iv.fenv) * ka; if (iv.fenv >= 1) { iv.fenv = 1; iv.fstage = 1; } }
      else iv.fenv = sus + (iv.fenv - sus) * kd;
    }
    float eg1 = iv.fenv, egm = 0.5f * (eg0 + eg1);
    float mod = v[2] * v[2] * 7.0f * (0.8f + 0.4f * vel);         // MOD: up to +7 octaves (positive, as on the panel)
    // the oscillators
    float base = (float)note + pc + wob;
    float d1 = NoteHz(base + vin * iv.dr[0] * 0.12f) * dtS;
    float o2 = TuneSemis(B[0], 24) + (C[0] - 0.5f) * 0.5f + vin * iv.dr[1] * 0.12f;  // PITCH, DETUNE +/- 25 c
    if (C[3] >= 0.5f) o2 += v[2] * egm * 36.0f;                    // F-ENV > OSC 2, by the same MOD knob
    float d2 = std::min(NoteHz(base + o2) * dtS, 0.45f);
    int w1 = std::max(0, std::min(3, (int)lrintf(Clamp01(A[0]) * 3)));
    int w2 = std::max(0, std::min(3, (int)lrintf(Clamp01(B[1]) * 3)));
    float pw = 0.5f + 0.47f * Clamp01(A[1]);
    float xm = A[3] * A[3] * 24.0f;
    bool sync = B[3] >= 0.5f;
    float l1 = A[2], l2 = B[2], lnz = C[2];
    auto naive = [](int w, float p, float pw) {
      float sw = 2 * p - 1, pu = (p < pw ? 1.0f : -1.0f) - (2 * pw - 1);
      switch (w) {
        case 0: { float q = p + 0.25f; q -= floorf(q); return 1 - 4 * fabsf(q - 0.5f); }
        case 1: return sw;
        case 2: return pu;
      }
      return 0.65f * (sw + pu);
    };
    auto wave = [](int w, float p, float dt, float pw) {
      switch (w) {
        case 0: return ShapeTri(p);
        case 1: return 2 * p - 1 - Blep(p, dt);
        case 2: return ShapePulse(p, dt, pw);
      }
      return 0.65f * (2 * p - 1 - Blep(p, dt) + ShapePulse(p, dt, pw));
    };
    // the filter: 20 Hz .. 20 kHz, half keyboard tracking around C3, VINTAGE moves each voice's a little
    int type = std::max(0, std::min(5, (int)lrintf(Clamp01(v[3]) * 5)));
    float res = v[1];
    float fcb = 20.0f * powf(1000.0f, v1) * powf(2.0f, 0.5f * ((float)note - 48.0f) / 12.0f + vin * iv.dr[2] * 0.5f);
    auto Gq = [os](float hz) { return GTan(hz, 15.0f, os); };
    float g0 = Gq(fcb * powf(2.0f, mod * eg0)), g1 = Gq(fcb * powf(2.0f, mod * eg1)), dg = (g1 - g0) / n;
    float kq = type == 1 ? 2.0f - 1.86f * powf(res, 0.7f) : 2.0f - 1.8f * powf(res, 0.8f);  // never rings on its own
    float lim = type == 1 ? 0.9f : 1.6f;                           // Xa 2-POLE: the CEM's grit; X: the SEM's round top
    float kl = res * 3.7f;                                         // Xa 4-POLE: under 4, it never sings
    for (int i = 0; i < n; ++i) {
      float saw2 = 2 * iv.ph[1] - 1;
      float f1 = xm > 0.001f ? std::min(d1 * exp2f(xm * saw2 * (1.0f / 12.0f)), 0.45f) : d1;
      iv.ph[0] += f1;
      bool wrap = iv.ph[0] >= 1;
      if (wrap) iv.ph[0] -= 1;
      float p2old = iv.ph[1];
      iv.ph[1] += d2;
      float jump = 0, frac = 0;
      if (sync && wrap) {
        frac = iv.ph[0] / f1;
        float pr = p2old + d2 * (1 - frac); pr -= floorf(pr);
        jump = naive(w2, 0, pw) - naive(w2, pr, pw);
        iv.ph[1] = d2 * frac;
      }
      if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      float b = wave(w2, iv.ph[1], d2, pw);
      float b_out = iv.prev2;
      if (jump != 0) { b_out += 0.5f * jump * frac * frac; b -= 0.5f * jump * (1 - frac) * (1 - frac); }
      iv.prev2 = b;
      float a = wave(w1, iv.ph[0], f1, pw);
      float x = (a * l1 + b_out * l2 * 0.9f + (iv.Rnd() * 2 - 1) * lnz * 0.7f) * 0.5f;
      float g = g0 + dg * (i + 1);
      auto stage = [&](float x, auto q) {  // the filter and the output stage (0.15.0: at 1x or 4x)
        constexpr bool f = decltype(q)::value;
        auto T = [](float u) { return f ? FastTanh(u) : tanhf(u); };
        float y;
        if (type == 2) {
          y = (f ? iv.bl.ProcessOs(x * 0.8f, g / (1 + g), kl, 0.55f) : iv.bl.Process(x * 0.8f, g / (1 + g), kl, 0.55f)) * 1.85f;
        } else {
          if (type == 1) x = T(x * 1.5f) * 0.75f;
          float h = 1.0f / (1 + g * (g + kq));
          float hp = (x - (kq + g) * iv.sv1 - iv.sv2) * h;
          float bp = g * hp + iv.sv1;
          bp = lim * T(bp * (1.0f / lim));
          iv.sv1 = g * hp + bp;
          float lp = g * bp + iv.sv2;
          iv.sv2 = g * bp + lp;
          switch (type) {
            case 3: y = hp; break;
            case 4: y = bp * (0.9f + kq * 0.7f); break;
            case 5: y = lp + hp; break;
            default: y = lp;
          }
          y *= 1.4f;
        }
        return T(y * 1.1f);
      };
      float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return stage(u, Q4{}); }) : stage(x, Q1{});
      out[i] = y * (l0 + dl * (i + 1));
    }
    break;
  }
  case 2: {  // ---------------------------------------------------- BASS
    // 0.14.0: a fat Moog bass, after the Minitaur.
    // VOICE: CUTOFF, EG AMOUNT (- / +), RESONANCE, SHIFT: KEY TRACK (0-200 %)
    // VCO 1 + 2: WAVE 1, WAVE 2 (saw .. square), VCO 2 FREQ (+/- 1 oct), SHIFT: BEAT (+/- 50 c)
    // MIX: VCO 1 LEVEL, VCO 2 LEVEL (past ~2/3 they overload the filter), GLIDE, SHIFT: NOTE SYNC
    // FILTER EG: ATTACK, DECAY (also its release), SUSTAIN, SHIFT: VELOCITY
    const float* M = P.x[1];
    const float* E = P.x[2];
    if (iv.fresh) {
      iv.fresh = false;
      if (M[3] > 0.5f) { iv.ph[0] = iv.ph[1] = 0; }  // NOTE SYNC: every note starts the same
    }
    // GLIDE (legato notes): a constant rate, 5 ms .. 2 s an octave
    if (M[2] < 0.01f) iv.cur = (float)note;
    else {
      float step = 12.0f / (0.005f * powf(400.0f, M[2])) * n * dtS;
      float d = (float)note - iv.cur;
      iv.cur = fabsf(d) <= step ? (float)note : iv.cur + (d > 0 ? step : -step);
    }
    // filter EG (analog: the attack aims past the top; release on DECAY's time)
    float atk = 0.0005f * powf(8000.0f, E[0]);                     // 0.5 ms .. 4 s
    float dec = 0.005f * powf(1200.0f, E[1]);                      // 5 ms .. 6 s
    float sus = E[2];
    float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec);
    float eg0 = iv.fenv;
    for (int i = 0; i < n; ++i) {
      if (!gate) iv.fenv *= kd;
      else if (iv.fstage == 0) { iv.fenv += (1.25f - iv.fenv) * ka; if (iv.fenv >= 1) { iv.fenv = 1; iv.fstage = 1; } }
      else iv.fenv = sus + (iv.fenv - sus) * kd;
    }
    float eg1 = iv.fenv;
    // cutoff 20 Hz .. 20 kHz; EG AMOUNT +/- 8 octaves (fine near the middle)
    float bi = (v[1] - 0.5f) * 2, amt = bi * fabsf(bi) * 8.0f;
    float vs = E[3];
    amt *= 1 - vs + vs * 1.6f * vel;                               // VELOCITY: harder notes open it more
    float kt = powf(2.0f, v[3] * 2.0f * (iv.cur - 48.0f) / 12.0f);  // KEY TRACK, around C3
    float fcb = 20.0f * powf(1000.0f, v1) * kt;                    // (v1: CUTOFF with the LFO's VOICE K1)
    auto Gof = [os](float hz) {
      float g = GTan(hz, 15.0f, os);
      return g / (1 + g);
    };
    float G0 = Gof(fcb * powf(2.0f, amt * eg0)), G1 = Gof(fcb * powf(2.0f, amt * eg1)), dG = (G1 - G0) / n;
    float k = v[2] * 4.15f;                                        // RESONANCE, to self-oscillation
    // VCOs: WAVE saw (falling, so it sums with the square) .. square
    iv.drift2 = iv.drift2 * 0.999f + (iv.Rnd() - 0.5f) * 0.08f;
    float f = NoteHz(iv.cur + pc), d1 = f * dtS;
    float d2 = NoteHz(iv.cur + pc + TuneSemis(o[2], 12) + (o[3] - 0.5f) + iv.drift2 * 0.01f) * dtS;
    float w1 = Clamp01(o[0]), w2 = Clamp01(o[1]);
    float l1 = M[0], l2 = M[1];
    for (int i = 0; i < n; ++i) {
      float a = -Osc(0, iv.ph[0], d1), b = -Osc(0, iv.ph[1], d2);
      if (w1 > 0.001f) a += (Osc(1, iv.ph[0], d1) - a) * w1;
      if (w2 > 0.001f) b += (Osc(1, iv.ph[1], d2) - b) * w2;
      iv.ph[0] += d1; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += d2; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      const float G = G0 + dG * (i + 1), x = (a * l1 + b * l2) * 0.6f;
      float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return iv.bl.ProcessOs(u, G, k); }) : iv.bl.Process(x, G, k);
      out[i] = y * 1.4f * (l0 + dl * (i + 1));
    }
    break;
  }
  case 3: {  // ---------------------------------------------------- FBOX
    // 0.14.2: the Analogue Solutions Fusebox (Instruments/fusebox-manual.pdf).
    // VOICE: FREQ, RES, MODE (LP > NOTCH > HP > BP, the 12 dB multimode), SHIFT: VEL > FREQ
    // VCO 1: WAVE (saw > square > narrow), XMOD (VCO 2's square into its pitch), LEVEL, SHIFT: OCT
    // VCO 2: TUNE (wide), WAVE, LEVEL, SHIFT: SYNC (VCO 2 hard-synced to VCO 1)
    // VCO 3: TUNE (wide), SUB (a square an octave under VCO 3), NOISE, SHIFT: VCO 3 > FREQ
    //   (VCO 3 is not in the mixer, as on the panel: you hear it through SUB and the filter)
    // EG 1: ATTACK, DECAY (also its release, one knob as on the panel), AMOUNT (- / +), SHIFT: SUSTAIN
    const float* A = P.x[0];
    const float* B = P.x[1];
    const float* C = P.x[2];
    const float* E = P.x[3];
    // EG 1 (analog: the attack aims past the top; release on DECAY's time)
    float atk = 0.0005f * powf(8000.0f, E[0]);                     // 0.5 ms .. 4 s
    float dec = 0.005f * powf(1200.0f, E[1]);                      // 5 ms .. 6 s
    float sus = E[3];
    float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec);
    float eg0 = iv.fenv;
    for (int i = 0; i < n; ++i) {
      if (!gate) iv.fenv *= kd;
      else if (iv.fstage == 0) { iv.fenv += (1.25f - iv.fenv) * ka; if (iv.fenv >= 1) { iv.fenv = 1; iv.fstage = 1; } }
      else iv.fenv = sus + (iv.fenv - sus) * kd;
    }
    float eg1 = iv.fenv;
    float bi = (E[2] - 0.5f) * 2, amt = bi * fabsf(bi) * 8.0f;     // AMOUNT +/- 8 octaves, centre off
    // FREQ 20 Hz .. 20 kHz, half keyboard tracking around C3, VELOCITY up to +4 octaves
    float fcb = 20.0f * powf(1000.0f, v1) * powf(2.0f, 0.5f * ((float)note - 48.0f) / 12.0f)
              * powf(2.0f, v[3] * 4.0f * (vel - 0.5f));
    float res = v[1];
    float kq = 2.0f * powf(1 - res, 1.6f) - 0.15f * powf(res, 12.0f);  // damping: past ~.91 RES rings on its own
    // MODE: 0 LP, 1/3 NOTCH, 2/3 HP, 1 BP, crossfading
    float m = Clamp01(v[2]) * 3.0f, wl, wh, wb;
    if (m < 1) { wl = 1; wh = m; wb = 0; }                         // LP .. LP + HP (the notch)
    else if (m < 2) { wl = 2 - m; wh = 1; wb = 0; }                // .. HP
    else { wl = 0; wh = 3 - m; wb = m - 2; }                       // .. BP
    float vfm = C[3] * C[3] * 5.0f;                                // VCO 3 > FREQ: up to +/- 5 octaves
    // VCOs, each with its own slight drift (true analogue, not DCOs)
    float base = (float)note + pc;
    float d1 = NoteHz(base + (A[3] >= 0.5f ? 12.0f : 0.0f) + iv.dr[0]) * dtS;
    float d2 = NoteHz(base + TuneSemis(B[0], 60) + iv.dr[1]) * dtS;
    float d3 = NoteHz(base + TuneSemis(C[0], 60) + iv.dr[2]) * dtS;
    float xm = A[1] * A[1] * 24.0f;                                // XMOD: semitones of VCO 2's square
    bool sync = B[3] >= 0.5f;
    float w1 = Clamp01(A[0]), w2 = Clamp01(B[1]);
    float l1 = A[2], l2 = B[2], lsub = C[1], lnz = C[2];
    auto naive = [](float w, float p) {                            // WAVE without band-limiting (sync jumps)
      float pw = w < 0.5f ? 0.5f : 0.5f - 0.8f * (w - 0.5f);
      float sw = 2 * p - 1, pu = (p < pw ? 1.0f : -1.0f) - (2 * pw - 1);
      return w < 0.5f ? sw + (pu - sw) * w * 2 : pu;
    };
    auto wave = [](float w, float p, float dt) {                   // saw > square > 10 % pulse
      float pw = w < 0.5f ? 0.5f : 0.5f - 0.8f * (w - 0.5f);
      float sw = 2 * p - 1 - Blep(p, dt);
      float p2 = p + 1 - pw; p2 -= floorf(p2);
      float pu = (p < pw ? 1.0f : -1.0f) + Blep(p, dt) - Blep(p2, dt) - (2 * pw - 1);
      return w < 0.5f ? sw + (pu - sw) * w * 2 : pu;
    };
    auto Gq = [os](float hz) { return GTan(hz, 15.0f, os); };
    float g0 = Gq(fcb * powf(2.0f, amt * eg0)), g1 = Gq(fcb * powf(2.0f, amt * eg1)), dg = (g1 - g0) / n;
    for (int i = 0; i < n; ++i) {
      // VCO 2 first (it drives VCO 1's XMOD); with SYNC it restarts as VCO 1 comes round
      float sq2 = iv.ph[1] < 0.5f ? 1.0f : -1.0f;
      float f1 = xm > 0.001f ? d1 * exp2f(xm * sq2 * (1.0f / 12.0f)) : d1;
      f1 = std::min(f1, 0.45f);
      iv.ph[0] += f1;
      bool wrap = iv.ph[0] >= 1;
      if (wrap) iv.ph[0] -= 1;
      float p2old = iv.ph[1];
      iv.ph[1] += d2;
      float jump = 0, frac = 0;
      if (sync && wrap) {
        frac = iv.ph[0] / f1;                                      // how far into this sample VCO 1 came round
        float pr = p2old + d2 * (1 - frac); pr -= floorf(pr);
        jump = naive(w2, 0) - naive(w2, pr);
        iv.ph[1] = d2 * frac;
      }
      if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      float b = wave(w2, iv.ph[1], d2);
      // the sync jump, band-limited: half before it (the sample held back), half after
      float b_out = iv.prev2;
      if (jump != 0) { b_out += 0.5f * jump * frac * frac; b -= 0.5f * jump * (1 - frac) * (1 - frac); }
      iv.prev2 = b;
      float a = wave(w1, iv.ph[0], f1);
      // VCO 3 and its SUB (a square an octave down, from VCO 3's own phase)
      iv.ph[2] += d3; if (iv.ph[2] >= 1) { iv.ph[2] -= 1; iv.sub_ph = iv.sub_ph > 0.5f ? 0.0f : 1.0f; }
      float sp = (iv.ph[2] + iv.sub_ph) * 0.5f;
      float sp2 = sp + 0.5f; sp2 -= floorf(sp2);
      float sub = (sp < 0.5f ? 1.0f : -1.0f) + Blep(sp, d3 * 0.5f) - Blep(sp2, d3 * 0.5f);
      float noise = iv.Rnd() * 2 - 1;
      float x = (a * l1 + b_out * l2 + sub * lsub + noise * (lnz * 0.8f + 0.0005f)) * 0.5f;  // (a hiss floor, to start the ring)
      // 12 dB state-variable filter (zero-delay), soft-limited band for the analogue ring
      float g = g0 + dg * (i + 1);
      if (vfm > 0.001f) {
        float tri = 1 - 4 * fabsf(iv.ph[2] - 0.5f);
        g = Gq(fcb * powf(2.0f, amt * (eg0 + (eg1 - eg0) * (i + 1) / n) + vfm * tri));
      }
      auto stage = [&](float x, auto q) {  // the hot mixer, the filter, the output stage (0.15.0: at 1x or 4x)
        constexpr bool f = decltype(q)::value;
        auto T = [](float u) { return f ? FastTanh(u) : tanhf(u); };
        x = T(x * 1.3f);                                           // the mixer runs into the filter hot
        float h = 1.0f / (1 + g * (g + kq));
        float hp = (x - (kq + g) * iv.sv1 - iv.sv2) * h;
        float bp = g * hp + iv.sv1;
        bp = 1.5f * T(bp * (1.0f / 1.5f));
        iv.sv1 = g * hp + bp;
        float lp = g * bp + iv.sv2;
        iv.sv2 = g * bp + lp;
        float y = lp * wl + hp * wh * 0.75f + bp * wb * (1.2f + kq * 0.8f);  // (about level, mode to mode)
        return T(y * 1.1f);                                        // (the output stage rounds the peaks)
      };
      float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return stage(u, Q4{}); }) : stage(x, Q1{});
      out[i] = y * (l0 + dl * (i + 1));
    }
    break;
  }
  case 4: {  // ---------------------------------------------------- DRUM
    // 0.14.0, after the Pulsar-23's synthesis modules (Instruments/PULSAR-manual-ENG.pdf).
    // The piece (x33, set by the sound: 0 KICK, 1 SNARE, 2 HAT, 3 TOM, 4 SHAKER, 5 CYMBAL) picks the model:
    //   BD  (KICK, TOM): a triangle through DRIVE (tri > sine > square), the PITCH jump, noise into the pitch
    //   SD  (SNARE): its own spectral noise (TUNE) against pink (MIX), CLAP, a band-pass whose Q is the body, WIRES
    //   HHT (HAT, SHAKER, CYMBAL): spectral noise (TUNE), WARP, a resonant high-pass, METAL (six squares)
    // VOICE: TUNE, K2 (BD: PITCH · SD: BODY · HHT: WARP), DECAY, SHIFT: ATTACK. Every hit runs its own
    // attack / release to the end (the gate doesn't cut it); the AMP page isn't used.
    int part = std::max(0, std::min(5, (int)lrintf(P.x[3][3] * 5)));
    float semis = (float)note - 60.0f + pc;
    float atk = 0.0005f * powf(400.0f, v[3]);                      // 0.5 .. 200 ms
    float dec = 0.01f * powf(300.0f, v[2]);                        // 10 ms .. 3 s
    float ka = n * dtS / atk, kd = expf(-6.9f * dtS / dec);
    const float* L = P.x[0];
    for (int i = 0; i < n; ++i) {
      // the envelope (the Pulsar's AR): a straight attack, an exponential release
      if (iv.fstage == 0) { iv.fenv += ka / n; if (iv.fenv >= 1) { iv.fenv = 1; iv.fstage = 1; } }
      else iv.fenv *= kd;
      float e = iv.fenv;
      float tt = iv.t + i * dtS;
      float w = iv.Rnd() * 2 - 1;
      float y = 0;
      if (part == 0 || part == 3) {  // BD: KICK / TOM
        bool tom = part == 3;
        float f0 = (tom ? 60.0f * powf(6.6f, v1) : 30.0f * powf(4.0f, v1)) * exp2f(semis / 12.0f);
        float pj = v[1];                                           // PITCH: depth and length of the jump
        float jump = pj * (tom ? 24.0f : 40.0f) * expf(-tt / (0.004f + pj * pj * 0.06f));
        float drop = -L[3] * 7.0f * (1 - expf(-tt / 0.25f));       // SHIFT: DROP (the hip-hop fall)
        float f = f0 * exp2f((jump + drop) / 12.0f);
        if (!tom) f *= 1 + L[1] * 0.6f * w;                         // NOISE > PITCH (linear, volt-hertz)
        iv.ph[0] += f * dtS; if (iv.ph[0] >= 1) iv.ph[0] -= floorf(iv.ph[0]);
        float tri = 1 - 4 * fabsf(iv.ph[0] - 0.5f);
        float d = L[0];                                            // DRIVE: triangle > sine > square
        float sine = Sin1(0.25f * tri);                            // (tri as a quarter-cycle: a clean sine)
        float o = d < 0.5f ? tri + (sine - tri) * d * 2 : tanhf(sine * (1 + (d - 0.5f) * 22)) / tanhf(1 + (d - 0.5f) * 22);
        float click = L[2] * w * expf(-tt / 0.0015f);              // CLICK: the beater
        float skin = 0;
        if (tom) {                                                 // TOM: NOISE is the skin
          iv.nz[0] += 0.3f * (w - iv.nz[0]);
          skin = L[1] * iv.nz[0] * expf(-tt / (0.02f + dec * 0.15f)) * 1.5f;
        }
        y = (o + click + skin) * e;
      } else if (part == 1) {  // SD: SNARE / CLAP
        // spectral noise: white through a band set by TUNE, against pink (MIX)
        float ft = 200.0f * powf(20.0f, v1) * exp2f(semis / 12.0f);
        float F = 2 * sinf(3.14159265f * std::min(ft, 0.4f * kSR) / kSR);
        iv.nz[1] += F * iv.nz[2]; float hi = w - iv.nz[1] - 1.0f * iv.nz[2]; iv.nz[2] += F * hi;
        iv.nz[3] = 0.99765f * iv.nz[3] + w * 0.0990460f;
        iv.nz[4] = 0.96300f * iv.nz[4] + w * 0.2965164f;
        float pink = (iv.nz[3] + iv.nz[4] + w * 0.1848f) * 0.6f;
        float src = pink + (iv.nz[2] * 1.4f - pink) * L[0];        // MIX
        // CLAP splits the attack: three quick bursts before the body
        float ce = 1;
        if (L[1] > 0.001f && tt < 0.03f) {
          float ph = fmodf(tt, 0.0095f) / 0.0095f;
          ce = 1 - L[1] + L[1] * expf(-ph * 6.0f) * 1.6f;
        }
        // band-pass (BPF FR); its Q (BODY) rings at the drum's body near self-oscillation
        float fb = 120.0f * powf(60.0f, L[2]) * exp2f(semis / 12.0f);
        float Fb = 2 * sinf(3.14159265f * std::min(fb, 0.4f * kSR) / kSR);
        float Q = 1.0f / (0.7f + v[1] * v[1] * 60.0f);
        float x = src * ce + (tt < 0.001f ? 2.0f : 0.0f) * v[1];  // a kick of the shell to start the body ringing
        iv.bp_lo += Fb * iv.bp_bd; float h2 = x - iv.bp_lo - Q * iv.bp_bd; iv.bp_bd += Fb * h2;
        iv.bp_bd = std::max(-6.0f, std::min(6.0f, iv.bp_bd));
        // SHIFT: WIRES: the noise's high end (above the band), on the same envelope, brightest at the start
        iv.hp += 0.35f * (src - iv.hp);
        float wires = L[3] * (src - iv.hp) * (0.6f + 0.8f * expf(-tt / 0.02f));
        y = (iv.bp_bd * (0.6f + 0.6f * Q * 4) + wires * 1.6f) * e;
      } else {  // HHT: HAT / SHAKER / CYMBAL
        // spectral noise: TUNE sets the rate the noise is held at (low: grainy, high: fine)
        float rate = 1500.0f * powf(30.0f, v1) * exp2f(semis / 12.0f);
        iv.shclk += rate * dtS;
        if (iv.shclk >= 1) { iv.shclk -= floorf(iv.shclk); iv.nz[5] = w; }
        float nsrc = iv.nz[5];
        if (v[1] > 0.001f) nsrc = Sin1(nsrc * (0.25f + v[1] * 3.0f)) * (1 - v[1] * 0.3f) + nsrc * 0.3f * (1 - v[1]);  // WARP
        float metal = 0;
        if (L[2] > 0.001f) {  // METAL: six squares at the 808's ratios
          static const float kR[6] = {1.0f, 1.4823f, 1.8002f, 2.5459f, 2.6300f, 3.8961f};
          float mb = 205.3f * powf(4.0f, v1) * exp2f(semis / 12.0f) * dtS;
          for (int k = 0; k < 6; ++k) {
            iv.ph[k] += mb * kR[k]; if (iv.ph[k] >= 1) iv.ph[k] -= 1;
            metal += iv.ph[k] < 0.5f ? 1.0f : -1.0f;
          }
          metal *= 0.22f;
        }
        float x = nsrc + (metal - nsrc) * L[2];
        // resonant high-pass (HPF FR, HPF Q): state variable
        float fh = 800.0f * powf(18.0f, L[0]);
        float Fh = 2 * sinf(3.14159265f * std::min(fh, 0.4f * kSR) / kSR);
        float Qh = 1.0f / (0.7f + L[1] * L[1] * 25.0f);
        iv.bp_lo += Fh * iv.bp_bd; float hh = x - iv.bp_lo - Qh * iv.bp_bd; iv.bp_bd += Fh * hh;
        iv.bp_bd = std::max(-6.0f, std::min(6.0f, iv.bp_bd));
        y = (hh + iv.bp_bd * L[1] * 0.5f) * 0.7f * e;
      }
      out[i] = y * 0.9f;
    }
    if (iv.fstage == 1 && iv.fenv < 1e-4f) iv.done = true;
    break;
  }
  case 5: {  // ---------------------------------------------------- MOD26
    // 0.14.0: the ARP 2600's prewired voice (Instruments/Arp2600ServiceManual.pdf).
    // VOICE: CUTOFF, RESONANCE, S&H (the clock's random steps into pitch and cutoff), SHIFT: ENV > FILTER
    // VCO 1: TUNE, CROSS-MOD (VCO 2 sine > its pitch), LEVEL (square), SHIFT: GLIDE (the lag processor)
    // VCO 2: TUNE, PULSE WIDTH, LEVEL (pulse), SHIFT: NOISE > PWM
    // VCO 3: TUNE, SHAPE (saw .. narrow pulse), LEVEL, SHIFT: FINE
    // MOD: RING MOD (VCO 1 saw x VCO 2 sine), NOISE, COLOUR, SHIFT: CLOCK RATE
    const float* A = P.x[0];
    const float* B = P.x[1];
    const float* C = P.x[2];
    const float* M = P.x[3];
    // lag processor: an RC glide, .05 ms .. .5 s (legato notes)
    float lag = 0.00005f * powf(10000.0f, A[3]);
    iv.cur += ((float)note - iv.cur) * (1 - expf(-n * dtS / lag));
    // internal clock 0.3 .. 30 Hz -> S&H of the noise
    float rate = 0.3f * powf(100.0f, M[3]);
    float shd = v[2] * v[2];                                       // S&H depth: pitch +/- 12 st, cutoff +/- 3 oct
    float base = iv.cur + pc;
    float t1 = TuneSemis(A[0], 24), t2 = TuneSemis(B[0], 24), t3 = TuneSemis(C[0], 24) + (C[3] - 0.5f) * 0.6f;
    float cross = A[1] * A[1] * 24.0f;                              // semitones of VCO 2 sine into VCO 1
    float pw2 = 0.5f - 0.45f * B[1], npwm = B[3] * 0.4f;
    float w3 = Clamp01(C[1]);
    float rm = M[0], nl = M[1];
    float nk = 1 - expf(-6.2831853f * (60.0f * powf(300.0f, M[2])) / kSR);  // COLOUR: 60 Hz rumble .. 18 kHz white
    float l1 = A[2], l2 = B[2], l3 = C[2];
    // the filter: 10 Hz .. 10 kHz, the keyboard prewired at 1 V/oct; the ADSR (the AMP page) and S&H on top
    float k = v[1] * 4.3f;
    float egamt = v[3] * 6.0f;
    float fcb = 10.0f * powf(1000.0f, v1) * powf(2.0f, (iv.cur - 60.0f) / 12.0f);
    auto Gof = [os](float hz) {
      float g = GTan(hz, 8.0f, os);
      return g / (1 + g);
    };
    // the clock steps the S&H at block rate (12 frames, 0.25 ms)
    iv.shclk += rate * n * dtS;
    if (iv.shclk >= 1) { iv.shclk -= floorf(iv.shclk); iv.sh = iv.Rnd() * 2 - 1; }
    float shp = iv.sh * shd * 12.0f;
    float f1b = NoteHz(base + t1 + shp) * dtS, f2 = NoteHz(base + t2 + shp) * dtS, f3 = NoteHz(base + t3 + shp) * dtS;
    float G0 = Gof(fcb * powf(2.0f, egamt * l0 + iv.sh * shd * 3.0f));
    for (int i = 0; i < n; ++i) {
      float w = iv.Rnd() * 2 - 1;
      iv.nz[0] += nk * (w - iv.nz[0]);
      float noise = iv.nz[0] * (1.0f + 2.5f * (1 - M[2]));         // (the darker the louder, as the 4022)
      float s2 = Sin1(iv.ph[1]);
      float f1 = cross > 0.001f ? f1b * exp2f(cross * s2 * (1.0f / 12.0f)) : f1b;
      float saw1 = Osc(0, iv.ph[0], f1), sq1 = Osc(1, iv.ph[0], f1);
      float pw = std::max(0.05f, std::min(0.95f, pw2 + npwm * noise));
      float pu2 = ShapePulse(iv.ph[1], f2, pw);
      float o3 = Osc(0, iv.ph[2], f3);
      if (w3 > 0.001f) o3 += (ShapePulse(iv.ph[2], f3, 0.5f - 0.42f * w3) - o3) * std::min(1.0f, w3 * 3);
      iv.ph[0] += f1; if (iv.ph[0] >= 1) iv.ph[0] -= 1; else if (iv.ph[0] < 0) iv.ph[0] += 1;
      iv.ph[1] += f2; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      iv.ph[2] += f3; if (iv.ph[2] >= 1) iv.ph[2] -= 1;
      float mix = sq1 * l1 + pu2 * l2 + o3 * l3 + saw1 * s2 * rm * 1.4f + noise * nl;
      float env = l0 + dl * (i + 1);
      if ((i & 3) == 3) G0 = Gof(fcb * powf(2.0f, egamt * env + iv.sh * shd * 3.0f));  // every 4 frames
      float y = os > 1 ? iv.os.Run(mix * 0.45f, os, [&](float u) { return iv.bl.ProcessOs(u, G0, k, 0.0f); }) : iv.bl.Process(mix * 0.45f, G0, k, 0.0f);
      out[i] = y * 2.4f * env;
    }
    break;
  }
  case 6: {  // ---------------------------------------------------- FM
    // 0.14.5: the Yamaha DX7 (Instruments/Yamaha DX7 Operating Manual.pdf): six operators, its 32 algorithms.
    // VOICE: ALGORITHM (1-32), FEEDBACK (0-7), VEL > BRIGHT (velocity into the modulators' levels),
    //   SHIFT: RATE SCALING (higher notes, quicker operator envelopes, as the DX's)
    // OP 1-6: RATIO (rests on the DX's coarse ratios: 0.50, 1 .. 31), LEVEL (0-99, about 0.5 dB a step at the
    //   top), DECAY (its envelope; all the way up: it holds), SHIFT: DETUNE (-7 .. +7)
    // kDxMod[alg][op]: the operators (bits) op modulates; every arrow goes from a higher operator to a lower.
    static const uint8_t kDxMod[32][6] = {
      {0, 1, 0, 4, 8, 16}, {0, 1, 0, 4, 8, 16}, {0, 1, 2, 0, 8, 16}, {0, 1, 2, 0, 8, 16},
      {0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 4, 16}, {0, 1, 0, 4, 4, 16},
      {0, 1, 0, 4, 4, 16}, {0, 1, 2, 0, 8, 8}, {0, 1, 2, 0, 8, 8}, {0, 1, 0, 4, 4, 4},
      {0, 1, 0, 4, 4, 4}, {0, 1, 0, 4, 8, 8}, {0, 1, 0, 4, 8, 8}, {0, 1, 1, 4, 1, 16},
      {0, 1, 1, 4, 1, 16}, {0, 1, 1, 1, 8, 16}, {0, 1, 2, 0, 0, 24}, {0, 0, 3, 0, 8, 8},
      {0, 0, 3, 0, 0, 24}, {0, 1, 0, 0, 0, 28}, {0, 0, 2, 0, 0, 24}, {0, 0, 0, 0, 0, 28},
      {0, 0, 0, 0, 0, 24}, {0, 0, 2, 0, 8, 8}, {0, 0, 2, 0, 8, 8}, {0, 1, 0, 4, 8, 0},
      {0, 0, 0, 4, 0, 16}, {0, 0, 0, 4, 8, 0}, {0, 0, 0, 0, 0, 16}, {0, 0, 0, 0, 0, 0}};
    static const uint8_t kDxCar[32] = {5, 5, 9, 9, 21, 21, 5, 5, 5, 9, 9, 5, 5, 5, 5, 1,
                                       1, 1, 25, 11, 27, 29, 27, 31, 31, 11, 11, 37, 23, 39, 31, 63};
    // feedback: from operator kDxFb[alg][0] into kDxFb[alg][1] (4 and 6: a loop through two operators)
    static const int8_t kDxFb[32][2] = {
      {5, 5}, {1, 1}, {5, 5}, {3, 5}, {5, 5}, {4, 5}, {5, 5}, {3, 3}, {1, 1}, {2, 2}, {5, 5}, {1, 1},
      {5, 5}, {5, 5}, {1, 1}, {5, 5}, {1, 1}, {2, 2}, {5, 5}, {2, 2}, {2, 2}, {5, 5}, {5, 5}, {5, 5},
      {5, 5}, {5, 5}, {2, 2}, {4, 4}, {5, 5}, {4, 4}, {5, 5}, {5, 5}};
    int alg = std::max(0, std::min(31, (int)lrintf(v1 * 31)));
    int fbs = std::max(0, std::min(7, (int)lrintf(Clamp01(v[1]) * 7)));
    float fbk = fbs ? 0.5f * powf(2.0f, (fbs - 7) * 0.9f) : 0.0f;  // 7: the edge of noise, as the DX's
    float velb = v[2];
    float rs = v[3];
    float f0 = NoteHz((float)note + pc);
    float tt = iv.t, t1 = iv.t + n * dtS;
    float inc[6], lv0[6], lv1[6];
    int car = kDxCar[alg];
    for (int k = 0; k < 6; ++k) {
      const float* L = P.x[k];
      inc[k] = f0 * DxRatio(L[0]) * powf(2.0f, roundf((L[3] - 0.5f) * 14) * 1.4f / 1200.0f) * dtS;
      float lv = L[1] < 0.005f ? 0.0f : exp2f(-(1 - L[1]) * 8);  // 99 .. 0: 0 .. -48 dB
      if (!(car & (1 << k))) lv *= std::max(0.0f, 1 - velb + velb * vel * 1.5f);
      float dec = 0.03f * powf(100.0f, L[2]) * exp2f(-rs * 1.2f * ((float)note - 60.0f) / 12.0f);
      bool hold = L[2] > 0.97f;
      lv0[k] = hold ? lv : lv * expf(-tt / dec);
      lv1[k] = hold ? lv : lv * expf(-t1 / dec);
    }
    int ncar = __builtin_popcount(car);
    float cg = 0.6f / powf((float)ncar, 0.6f);
    int fsrc = kDxFb[alg][0], fdst = kDxFb[alg][1];
    for (int i = 0; i < n; ++i) {
      float fr = (i + 1) / (float)n;
      float o_[6], modin[6] = {0, 0, 0, 0, 0, 0};
      for (int k = 5; k >= 0; --k) {  // op 6 first, down to op 1
        float pm = modin[k] * 1.3f;
        if (k == fdst) pm += 0.5f * (iv.fb + iv.prev2) * fbk;
        o_[k] = Sin1(iv.ph[k] + pm) * (lv0[k] + (lv1[k] - lv0[k]) * fr);
        for (int j = 0; j < k; ++j) if (kDxMod[alg][k] & (1 << j)) modin[j] += o_[k];
        iv.ph[k] += inc[k]; if (iv.ph[k] >= 1) iv.ph[k] -= floorf(iv.ph[k]);
      }
      iv.prev2 = iv.fb; iv.fb = o_[fsrc];
      float s = 0;
      for (int k = 0; k < 6; ++k) if (car & (1 << k)) s += o_[k];
      out[i] = s * cg * (l0 + dl * (i + 1));
    }
    break;
  }
  case 7: {  // ---------------------------------------------------- WAVY
    // 0.14.5: after the Groove Synthesis 3rd Wave (Instruments/3rd-Wave_24K_Keyboard_User-Manual_v1_9.pdf):
    // three wavetable oscillators layered, each its own table and place in it, swept by the wave envelope.
    // VOICE: CUTOFF, RESONANCE, EG AMOUNT (- / +), SHIFT: TYPE (LP 24 DB, LP 12 DB, BP, HP)
    // OSC 1 / 2 / 3: TABLE, WAVE (its place in the table, 0-63, the envelope's start), LEVEL, SHIFT: PITCH
    // WAVE ENV: DEPTH (- / +, how far it sweeps), TIME, MODE (SWEEP, LOOP, PING-PONG, STEPS), SHIFT: SPREAD
    //   (the three oscillators' envelopes drift apart: each a little slower and later than the one before)
    // MOD: FM (linear: OSC 2 into OSC 1, OSC 3 into OSC 2), DETUNE (OSC 2 up, OSC 3 down), SATURATION
    //   (into the filter), SHIFT: SYNC (OSC 1 to OSC 2, as the 3rd Wave's)
    // FILTER EG: ATTACK, DECAY, SUSTAIN, SHIFT: RELEASE. The AMP page is the volume envelope.
    const float* W = P.x[3];
    const float* M = P.x[4];
    const float* E = P.x[5];
    // the filter envelope
    float atk = 0.0005f * powf(8000.0f, E[0]), dec = 0.005f * powf(1200.0f, E[1]), rel = 0.005f * powf(1200.0f, E[3]);
    float sus = E[2];
    float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec), kr = expf(-6.9f * dtS / rel);
    float eg0 = iv.fenv;
    for (int i = 0; i < n; ++i) {
      if (!gate) iv.fenv *= kr;
      else if (iv.fstage == 0) { iv.fenv += (1.25f - iv.fenv) * ka; if (iv.fenv >= 1) { iv.fenv = 1; iv.fstage = 1; } }
      else iv.fenv = sus + (iv.fenv - sus) * kd;
    }
    float eg1 = iv.fenv;
    // the wave envelope: where each oscillator is in its table, at the start and the end of this block
    float depth = (W[0] - 0.5f) * 2;
    float T = 0.05f * powf(200.0f, W[1]);                          // 50 ms .. 10 s
    int mode = std::max(0, std::min(3, (int)lrintf(Clamp01(W[2]) * 3)));
    float spread = W[3];
    auto wenv = [&](int o, float t) {
      float Ti = T * (1 + spread * o * 0.6f), u = t / Ti + (mode ? spread * o * 0.33f : 0);
      switch (mode) {
        case 0: { float e = std::min(1.0f, u); return 1 - (1 - e) * (1 - e); }
        case 1: return u - floorf(u);
        case 2: { float q = u - floorf(u); return 1 - fabsf(2 * q - 1); }
      }
      float q = u - floorf(u);
      return floorf(q * 6) / 5;
    };
    float base = (float)note + pc;
    float det = M[1] * 0.25f;                                      // semitones: OSC 2 up, OSC 3 down
    float fm = M[0] * M[0] * 2.5f, sat = M[2];
    bool sync = M[3] >= 0.5f;
    int tb[3]; float pos0[3], pos1[3], d[3], lev[3]; int mip[3];
    for (int o = 0; o < 3; ++o) {
      const float* O = P.x[o];
      tb[o] = std::max(0, std::min(kWyTables - 1, (int)lrintf(Clamp01(O[0]) * (kWyTables - 1))));
      pos0[o] = Clamp01(O[1] + depth * wenv(o, iv.t));
      pos1[o] = Clamp01(O[1] + depth * wenv(o, iv.t + n * dtS));
      lev[o] = O[2];
      d[o] = std::min(0.45f, NoteHz(base + TuneSemis(O[3], 24) + (o == 1 ? det : o == 2 ? -det : 0)) * dtS);
      float hmax = 0.45f / std::max(1e-6f, d[o] * (1 + fm));
      int m = 0;
      while (m < kWyMips - 1 && (kWyH >> m) > hmax) ++m;
      mip[o] = m;
    }
    // the filter: 20 Hz .. 20 kHz, half keyboard tracking around C3; EG AMOUNT +/- 8 octaves
    int type = std::max(0, std::min(3, (int)lrintf(Clamp01(v[3]) * 3)));
    float bi = (v[2] - 0.5f) * 2, amt = bi * fabsf(bi) * 8.0f * (0.75f + 0.5f * vel);
    float fcb = 20.0f * powf(1000.0f, v1) * powf(2.0f, 0.5f * ((float)note - 48.0f) / 12.0f);
    auto Gq = [os](float hz) { return GTan(hz, 15.0f, os); };
    float g0 = Gq(fcb * powf(2.0f, amt * eg0)), g1 = Gq(fcb * powf(2.0f, amt * eg1)), dg = (g1 - g0) / n;
    float res = v[1];
    float kq = 2.0f - 1.97f * res, kl = res * 4.1f;                // the 24 dB rings at the top, as the 3rd Wave's
    float drive = 1 + 6 * sat * sat, dn = 1.0f / (0.6f + 0.4f * sqrtf(drive));
    for (int i = 0; i < n; ++i) {
      float fr = (i + 1) / (float)n;
      // OSC 3, then 2 (OSC 3 into its phase), then 1 (OSC 2 into its phase; with SYNC it starts again
      // as OSC 2 comes round)
      float y3 = WyRead(tb[2], pos0[2] + (pos1[2] - pos0[2]) * fr, mip[2], iv.ph[2]);
      iv.ph[2] += d[2]; if (iv.ph[2] >= 1) iv.ph[2] -= 1;
      float p2 = iv.ph[1] + fm * 0.3f * y3; p2 -= floorf(p2);
      float y2 = WyRead(tb[1], pos0[1] + (pos1[1] - pos0[1]) * fr, mip[1], p2);
      iv.ph[1] += d[1];
      bool wrap = iv.ph[1] >= 1;
      if (wrap) iv.ph[1] -= 1;
      float ps1 = pos0[0] + (pos1[0] - pos0[0]) * fr;
      float p1 = iv.ph[0] + fm * 0.3f * y2; p1 -= floorf(p1);
      float y1 = WyRead(tb[0], ps1, mip[0], p1);
      iv.ph[0] += d[0]; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      float y1o = iv.prev2;                                        // OSC 1 held back a sample (its sync jumps, smoothed both sides)
      if (sync && wrap) {
        float frac = iv.ph[1] / d[1];
        float old = WyRead(tb[0], ps1, mip[0], iv.ph[0]);
        iv.ph[0] = d[0] * frac;
        float jump = WyRead(tb[0], ps1, mip[0], iv.ph[0]) - old;
        y1o += 0.5f * jump * frac * frac;
        y1 -= 0.5f * jump * (1 - frac) * (1 - frac);
      }
      iv.prev2 = y1;
      float x = (y1o * lev[0] + y2 * lev[1] + y3 * lev[2]) * 0.75f;
      float g = g0 + dg * (i + 1);
      auto stage = [&](float x, auto q) {  // the drive, the filter, the output stage (0.15.0: at 1x or 4x)
        constexpr bool f = decltype(q)::value;
        auto T = [](float u) { return f ? FastTanh(u) : tanhf(u); };
        x = T(x * drive) * dn;                                     // levels past 100 together, or SATURATION, drive the filter
        float y;
        if (type == 0) {
          y = (f ? iv.bl.ProcessOs(x * 0.8f, g / (1 + g), kl, 0.6f) : iv.bl.Process(x * 0.8f, g / (1 + g), kl, 0.6f)) * 2.2f;
        } else {
          float h = 1.0f / (1 + g * (g + kq));
          float hp = (x - (kq + g) * iv.sv1 - iv.sv2) * h;
          float bp = g * hp + iv.sv1;
          bp = 1.5f * T(bp * (1.0f / 1.5f));
          iv.sv1 = g * hp + bp;
          float lp = g * bp + iv.sv2;
          iv.sv2 = g * bp + lp;
          y = (type == 1 ? lp : type == 2 ? bp * (0.9f + kq * 0.6f) : hp) * 1.3f;
        }
        return T(y * 1.1f);
      };
      float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return stage(u, Q4{}); }) : stage(x, Q1{});
      out[i] = y * (l0 + dl * (i + 1));
    }
    break;
  }
  case kJune: {  // ------------------------------------------------- JUNE
    // 0.16.8: the Roland Juno-60 (Instruments/JUNO-60_OM.pdf, its '83 manual), one of its six voices.
    // VOICE (VCF): FREQ, RES (up to self-oscillation, p16), ENV, SHIFT + K3: CHORUS (OFF, I, II: JunoChorus)
    // DCO: WAVE (the PULSE and SAW buttons: OFF, PULSE, SAW, BOTH), SUB (a square an octave down), NOISE,
    //   SHIFT: OCTAVE (the transpose switch, stored in the patch: DOWN, NORMAL, UP; there's no range switch)
    // PWM: PWM (MAN: 50 % at the bottom, narrower up; LFO / ENV: the depth), MODE (LFO, MAN, ENV), LFO (vibrato)
    // LFO: RATE (0.3-20 Hz), DELAY (0-2 s, after a non-legato key), VCF LFO (growl, wah)
    // VCF + VCA: HPF (4 positions, 0 passes all), KYBD (0-100 %), POLARITY (N, I), SHIFT: VCA (ENV, GATE)
    // The one ENV (p18: "applied to the VCF and the VCA") is the AMP page: lvl here. The DCO doesn't
    // drift and has no portamento (p14). The manual gives no slope or frequencies: the 24 dB ladder,
    // the cutoff and HPF corners are our choices.
    const float* D = P.x[0];
    const float* W = P.x[1];
    const float* L = P.x[2];
    const float* F = P.x[3];
    auto step = [](float u, int n) { return std::max(0, std::min(n - 1, (int)lrintf(Clamp01(u) * (n - 1)))); };
    const int wave = step(D[0], 4), oct = step(D[3], 3) - 1, pmode = step(W[1], 3), hpf = step(F[0], 4);
    const bool pulse = wave == 1 || wave == 3, saw = wave >= 2, inv = F[2] >= 0.5f, gatev = F[3] >= 0.5f;
    const float sub = D[1], noise = D[2];
    // the LFO, the track's (computed once a block, before the voices), faded in by DELAY
    const float la0 = P.jlfo0 * P.jlfo_amp, la1 = P.jlfo1 * P.jlfo_amp, lam = 0.5f * (la0 + la1);
    const float e0 = l0, e1 = lvl, em = 0.5f * (e0 + e1);
    // the DCO: pitch, the pulse width
    float vib = 12.0f * W[2] * W[2] * lam;                         // LFO: up to an octave either way at 10
    float base = (float)note + 12.0f * oct + pc + vib;
    float d = std::min(NoteHz(base) * dtS, 0.45f);
    float pwm = W[0], pdep;
    switch (pmode) {
      case 0: pdep = pwm * (0.5f + 0.5f * lam); break;            // LFO
      case 2: pdep = pwm * em; break;                             // ENV
      default: pdep = pwm;                                        // MAN
    }
    float pw = 0.5f - 0.45f * Clamp01(pdep);
    // the HPF (not voltage controlled, p16): four corners, one pole
    static const float kHpf[4] = {0, 180, 450, 1100};
    const float ha = hpf ? 1 - expf(-6.2831853f * kHpf[hpf] * dtS) : 0;
    // the VCF: FREQ 12 Hz .. 24 kHz, KYBD around C4, ENV up to 9 octaves (POLARITY I: down), LFO up to 4
    const float env_o = (inv ? -9.0f : 9.0f) * v[2];
    const float lfo_o = 4.0f * L[2] * L[2];
    float fcb = 12.0f * powf(2.0f, 11.0f * v1 + F[1] * ((float)note - 60.0f) / 12.0f);
    auto Gq = [os](float hz) { float g = GTan(hz, 15.0f, os); return g / (1 + g); };
    float g0 = Gq(fcb * powf(2.0f, env_o * e0 + lfo_o * la0)), g1 = Gq(fcb * powf(2.0f, env_o * e1 + lfo_o * la1));
    float dg = (g1 - g0) / n;
    const float k = 4.6f * v[1];                                   // past 4 it sings on its own
    const float sub_d = 0.5f * d;
    // a real Juno's filter at RES 10 is ringing before the key goes down (only the VCA closes it).
    // A voice starts at rest, so at the note it's set ringing first: 25 ms at 400 Hz, pushed harder
    if (iv.fresh) {
      iv.fresh = false;
      if (k > 4.0f) {
        float gw = GTan(400.0f, 15.0f, 1);
        gw /= 1 + gw;
        for (int j = 0; j < 1200; ++j) iv.bl.Process(j == 0 ? 0.5f : 0.0f, gw, 6.0f, 0.6f);
      }
    }
    float kick = 0;
    for (int i = 0; i < n; ++i) {
      iv.ph[0] += d;
      if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.sub_ph += sub_d;
      if (iv.sub_ph >= 1) iv.sub_ph -= 1;
      float x = 0;
      if (pulse) x += ShapePulse(iv.ph[0], d, pw) * 0.5f;
      if (saw) x += (2 * iv.ph[0] - 1 - Blep(iv.ph[0], d)) * 0.5f;
      if (sub > 0.001f) x += ShapePulse(iv.sub_ph, sub_d, 0.5f) * 0.5f * sub;
      x += (iv.Rnd() * 2 - 1) * 0.5f * noise;
      x += (iv.Rnd() - 0.5f) * 1e-4f + kick;                       // a breath, so a lone RES 10 keeps ringing
      kick = 0;
      if (hpf) { iv.bp_lo += ha * (x - iv.bp_lo); x -= iv.bp_lo; }
      float g = g0 + dg * (i + 1);
      float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return iv.bl.ProcessOs(u * 0.9f, g, k, 0.6f); })
                       : iv.bl.Process(x * 0.9f, g, k, 0.6f);
      y = FastTanh(y * (1.3f + 0.12f * k));
      // the VCA: the ENV, or GATE (on / off, a click's worth of smoothing)
      float amp;
      if (gatev) { iv.sv1 += ((gate ? 1.0f : 0.0f) - iv.sv1) * 0.02f; amp = iv.sv1; }
      else amp = l0 + dl * (i + 1);
      out[i] = y * amp;
    }
    break;
  }
// WIRE:render (generated: wire.py)
  case 9: SB37Render(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 10: IMPACRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 11: X999Render(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 12: HEXDRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 13: FARMRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 14: OPX8Render(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 15: MFRKRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 16: BS2Render(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 17: NYMFRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 18: REV2Render(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 19: SUP6Render(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 20: WPSTRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 21: OPSXRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 22: BFRGRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 23: STRXRender(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 24: JP08Render(iv, P, note, vel, l0, lvl, gate, out, n); break;
  case 25: LYRARender(iv, P, note, vel, l0, lvl, gate, out, n); break;
// WIRE:render end
  }
  iv.t += n * dtS;
  (void)gate;
}

// 0.14.4 NERD: what the Nord does to the whole organ, not key by key: the vibrato / chorus
// scanner, the drive (the rotary's preamp), the rotary speaker (horn and drum, each its own
// speed and inertia), SWELL. On the track's sum of NERD voices, before the track's own chain.
struct OrganFx {
  float vib[256] = {}; int vw = 0; float vph = 0;     // the scanner's delay line, its phase
  float hd[1024] = {}, dd[1024] = {}; int rw = 0;     // horn / drum delay lines
  float hth = 0, dth = 0, hsp = 0, dsp = 0;           // rotor angles (turns) and speeds (Hz; all zero: .bss)
  float xs1 = 0, xs2 = 0;                             // the crossover (800 Hz)
  float mix = 0, lp = 0, dlp = 0, wet = 0;
  Os4 os;                                             // 0.15.0: the drive's 4x
};
static OrganFx g_orgfx[kTracks];

static inline float DelayRead(const float* b, int len, int w, float d) {  // d samples back (linear)
  float rp = (float)w - d;
  while (rp < 0) rp += len;
  int i0 = (int)rp;
  float f = rp - i0;
  int i1 = i0 + 1; if (i1 >= len) i1 -= len;
  return b[i0] + (b[i1] - b[i0]) * f;
}

// 0.17.0: which instruments run their own envelope to the end (DRUM, and the drum machines after it)
static inline bool InstPerc(int kind) { return kind == 4 || kind == 10 || kind == 11 || kind == 12 || kind == 13 || kind == 22; }

// 0.16.8 JUNE's chorus, on the track after its EQ (stereo: the manual says to use both outputs, p24).
// The manual gives only OFF / I / II and "II is stronger than I"; the rates (I 0.5 Hz, II 0.83 Hz),
// the triangle and the sweep of a few milliseconds are as measured on Juno-60s, the BBD's top end
// rolled off. The two sides sweep the other way round each other.
struct JunoChorus {
  float b[1024] = {}; int w = 0;
  float ph = 0, mix = 0, rate = 0.5f, dep = 0.0015f, wl = 0, wr = 0;
};
static JunoChorus g_juchor[kTracks];

static inline void JunoChorusRun(JunoChorus& c, float x, int mode, float* l, float* r) {
  if (mode > 0) { c.rate = mode == 2 ? 0.83f : 0.5f; c.dep = mode == 2 ? 0.00185f : 0.0015f; }
  c.mix += ((mode > 0 ? 1.0f : 0.0f) - c.mix) * 0.002f;
  c.ph += c.rate / kSR;
  if (c.ph >= 1) c.ph -= 1;
  float tri = 1 - 4 * fabsf(c.ph - 0.5f);
  c.b[c.w] = x;
  float a = DelayRead(c.b, 1024, c.w, (0.0035f + c.dep * tri) * kSR);
  float bb = DelayRead(c.b, 1024, c.w, (0.0035f - c.dep * tri) * kSR);
  c.w = (c.w + 1) & 1023;
  c.wl += 0.6f * (a - c.wl);   // about 7 kHz
  c.wr += 0.6f * (bb - c.wr);
  *l = x + c.mix * 0.5f * (c.wl - x);
  *r = x + c.mix * 0.5f * (c.wr - x);
}

static void OrganFxProcess(OrganFx& fx, const InstParams& P, float* buf, int n) {
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  // VIB/CHORUS: OFF, V1, C1, V2, C2, V3, C3 (the scanner turns at about 6.9 Hz)
  int vc = std::max(0, std::min(6, (int)lrintf(Clamp01(P.v[3]) * 6)));
  static const float kVibDepth[4] = {0, 0.000093f, 0.000186f, 0.000325f};  // seconds either way
  float vdep = kVibDepth[(vc + 1) / 2] * kSR;
  bool chorus = vc > 0 && (vc & 1) == 0;
  float wt = vc > 0 ? 1.0f : 0.0f;
  // DRIVE: the tube preamp, asymmetric
  float drv = P.v[1];
  float pre = 1 + 28 * drv * drv, bias = 0.25f * drv, tb = tanhf(bias);
  float mk = 1.0f / (1 + 3.2f * drv * drv);
  float dk = 1 - expf(-6.2831853f * (16000.0f - 10000.0f * drv) / kSR);  // the cabinet's top end, darker driven
  // ROTARY: OFF, SLOW, FAST. The horn gets up to speed in about a second, the drum takes several.
  int rot = std::max(0, std::min(2, (int)lrintf(Clamp01(P.v[2]) * 2)));
  float hT = rot == 2 ? 6.75f : 0.83f, dT = rot == 2 ? 5.9f : 0.67f;
  float hk = 1 - expf(-n * dtS / (hT > fx.hsp ? 0.7f : 0.9f)), dkk = 1 - expf(-n * dtS / (dT > fx.dsp ? 3.5f : 4.5f));
  fx.hsp += (hT - fx.hsp) * hk;
  fx.dsp += (dT - fx.dsp) * dkk;
  float mixT = rot > 0 ? 1.0f : 0.0f;
  // SWELL (BARS 7-9 SHIFT): never quite silent, and darker as it closes, as the organ's pedal
  float sw = Clamp01(P.x[2][3]);
  float swg = 0.3f + 0.7f * sw;
  float swk = 1 - expf(-6.2831853f * (2500.0f * powf(7.0f, sw)) / kSR);
  float gx = tanf(3.14159265f * 800.0f / kSR), hx = 1.0f / (1 + gx * (gx + 1.41421356f));
  for (int i = 0; i < n; ++i) {
    float x = buf[i];
    // the scanner
    fx.vib[fx.vw] = x;
    fx.vph += 6.86f * dtS; if (fx.vph >= 1) fx.vph -= 1;
    fx.wet += (wt - fx.wet) * 0.002f;
    if (fx.wet > 1e-4f) {
      float d = 48.0f + vdep * (1 + Sin1(fx.vph));
      float y = DelayRead(fx.vib, 256, fx.vw, d);
      x += ((chorus ? 0.5f * (x + y) : y) - x) * fx.wet;
    }
    if (++fx.vw >= 256) fx.vw = 0;
    // drive
    if (drv > 0.001f) {  // 0.15.0: the tube at 4x (its asymmetry makes every harmonic, the even ones too)
      if (os > 1) x = fx.os.Run(x, os, [&](float u) { return (FastTanh(u * pre + bias) - tb) * mk; });
      else x = (tanhf(x * pre + bias) - tb) * mk;
      fx.dlp += dk * (x - fx.dlp); x = fx.dlp;
    }
    // the rotary
    fx.mix += (mixT - fx.mix) * 0.0005f;
    float y = x;
    if (fx.mix > 1e-4f) {
      // crossover: the drum takes the lows, the horn the rest
      float hp = (x - (1.41421356f + gx) * fx.xs1 - fx.xs2) * hx;
      float bp = gx * hp + fx.xs1; fx.xs1 = gx * hp + bp;
      float lo = gx * bp + fx.xs2; fx.xs2 = gx * bp + lo;
      float hi = x - lo;
      fx.hd[fx.rw] = hi; fx.dd[fx.rw] = lo;
      fx.hth += fx.hsp * dtS; if (fx.hth >= 1) fx.hth -= 1;
      fx.dth += fx.dsp * dtS; if (fx.dth >= 1) fx.dth -= 1;
      float hs = Sin1(fx.hth), hc = Sin1(fx.hth + 0.25f);
      float ds = Sin1(fx.dth), dc = Sin1(fx.dth + 0.25f);
      // the horn: Doppler (its mouth comes and goes, 0.45 ms either way), louder and brighter facing
      // the mic, and the cabinet's reflection of its back
      float h = DelayRead(fx.hd, 1024, fx.rw, (1.3f + 0.45f * hs) * 0.001f * kSR) * (0.62f + 0.38f * hc)
              + DelayRead(fx.hd, 1024, fx.rw, (2.4f - 0.45f * hs) * 0.001f * kSR) * (0.3f - 0.18f * hc);
      float d = DelayRead(fx.dd, 1024, fx.rw, (1.0f + 0.15f * ds) * 0.001f * kSR) * (0.8f + 0.2f * dc);
      if (++fx.rw >= 1024) fx.rw = 0;
      y = x + ((h + d) * 1.05f - x) * fx.mix;
    }
    fx.lp += swk * (y - fx.lp);
    buf[i] = fx.lp * swg;
  }
}
