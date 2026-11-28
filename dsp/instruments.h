// FM-STEP 0.9.40: the eight instruments of tracks 1-8, written from scratch.
//
// Engines 0-23 are Plaits (the CLASSIC sounds). Engines 24-31 are these:
//   24 ADDITIVE     16 sine partials (organs, bells)
//   25 SUBTRACTIVE  2 band-limited oscillators -> resonant ladder with its own envelope
//   26 BASS         saw/square + sub -> ladder, accent and slide (303 / SH-101 style)
//   27 NOISE        white..brown noise -> tuned resonant band, body, snap, crush
//   28 GRANULAR     clouds of grains of its own oscillator
//   29 MONO SYNTH   3 oscillators, glide, osc 3 as modulator, drive (the track filter after it)
//   30 FM SYNTH     4 sine operators, 8 algorithms, ratio sets, feedback
//   31 WAVETABLE    8 band-limited waves morphed, warp, unison, sweep
// Each reads its VOICE knobs v1..v4 and OSCILLATOR knobs o1..o4 (0..1).
// Output is roughly -1..1 (like Plaits' int16 / 32768), the amplitude
// envelope already applied.
#pragma once

static const int kInstBase = 24, kInstCount = 8;
static inline bool IsInst(int engine) { return engine >= kInstBase && engine < kInstBase + kInstCount; }

// ------------------------------------------------------------------ tables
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
// band-limited oscillator: 0 saw, 1 square, 2 pulse 25 %, 3 triangle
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

// ------------------------------------------------------------------ voice state
struct Grain { float ph, inc, age, len, gain; };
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
  float Rnd() { rng ^= rng << 13; rng ^= rng >> 17; rng ^= rng << 5; return (rng >> 8) * (1.0f / 16777216.0f); }
};

struct InstParams {
  int kind = 0;       // 0..7
  float v[4], o[4];
  float a, d, s, r;   // the AMP page, seconds / level
  float pitch_c = 0;  // LFO to pitch, cents
  float v1_mod = 0;   // LFO to the VOICE K1 knob
};

static float g_inst_last[kTracks];  // the track's last played pitch (glide source)

// Called by NoteOn for an instrument voice. legato: another note of the track still held.
static void InstNoteOn(InstVoice& iv, int kind, int t, int note, float vel, bool legato, bool restart) {
  if (restart) { iv.t = 0; iv.fenv = 1; }  // a slide keeps the envelopes going
  iv.accent = vel > 0.85f;
  iv.rng = 0x9E3779B9u ^ (uint32_t)(note * 7919 + t * 104729 + (int)(vel * 1000));
  bool glide = (kind == 2 || kind == 4 || kind == 5) && legato;  // BASS, GRANULAR?, MONO glide when legato
  if (kind == 4) glide = false;
  if (glide) iv.cur = g_inst_last[t];
  else iv.cur = (float)note;
  if (restart) {
    for (int i = 0; i < 16; ++i) { iv.ph[i] = kind == 4 ? 0 : (kind == 0 ? 0 : iv.Rnd()); iv.penv[i] = 1; }
    if (kind == 6) for (int i = 0; i < 4; ++i) iv.ph[i] = 0;  // FM: clean attack
    iv.fb = 0;
    iv.body_ph = 0;
    iv.ngr = 0;
    iv.spawn = 1;
    iv.hold_n = 0;
  }
  g_inst_last[t] = (float)note;
}

// Render n frames of one instrument voice into out (mono). lvl: the amplitude
// envelope at the end of this block.
static void InstRender(InstVoice& iv, const InstParams& P, int note, float vel, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const float* v = P.v;
  const float* o = P.o;
  float v1 = std::max(0.0f, std::min(1.0f, v[0] + P.v1_mod));
  // glide toward the target note
  float glide_s = 0;
  if (P.kind == 2) glide_s = 0.005f + v[1] * v[1] * 0.4f;          // BASS: SLIDE
  if (P.kind == 5) glide_s = 0.002f + v1 * v1 * 1.0f;              // MONO: GLIDE (K1)
  float l0 = iv.lvl0, dl = (lvl - l0) / n;
  iv.lvl0 = lvl;
  float pc = P.pitch_c * 0.01f;
  switch (P.kind) {
  case 0: {  // ---------------------------------------------------- ADDITIVE
    int np = 4 + (int)lrintf(o[0] * 12);                 // o1 PARTIALS 4..16
    float tilt = 2.4f - 2.2f * v1;                       // K1 BRIGHT
    float wodd = std::min(1.0f, 2 * (1 - v[1])), wev = std::min(1.0f, 2 * v[1]);  // K2 ODD/EVEN
    float pdec = v[2] * v[2] * 14.0f;                    // K3 PARTIAL DECAY (per second, top partial)
    float B = v[3] * v[3] * 0.003f;                      // SHIFT+K1 STRETCH (bell inharmonicity)
    float spread = o[1] * 12.0f;                         // o2 SPREAD, cents
    float sub = o[2];                                    // o3 SUB
    float f0 = NoteHz((float)note + pc);
    float amp[16], inc[16], norm = 0;
    for (int k = 0; k < np; ++k) {
      float kk = (float)(k + 1);
      float a = powf(kk, -tilt) * ((k & 1) ? wev : wodd);
      if (k == 0) a = 1;
      iv.penv[k] *= expf(-pdec * (k / 15.0f) * n * dtS);
      a *= iv.penv[k];
      float f = f0 * kk * sqrtf(1 + B * kk * kk) * powf(2.0f, ((k & 1) ? 1 : -1) * spread * (k > 0) / 1200.0f);
      if (f > 0.45f * kSR) a = 0;
      amp[k] = a; inc[k] = f * dtS; norm += a;
    }
    norm = 0.75f / std::max(1.0f, norm * 0.8f);
    float sinc = f0 * 0.5f * dtS;
    for (int i = 0; i < n; ++i) {
      float s = 0;
      for (int k = 0; k < np; ++k) {
        s += amp[k] * Sin1(iv.ph[k]);
        iv.ph[k] += inc[k]; if (iv.ph[k] >= 1) iv.ph[k] -= 1;
      }
      s = s * norm + sub * 0.6f * Sin1(iv.sub_ph);
      iv.sub_ph += sinc; if (iv.sub_ph >= 1) iv.sub_ph -= 1;
      out[i] = s * 1.3f * (l0 + dl * (i + 1));
    }
    break;
  }
  case 1: {  // ---------------------------------------------------- SUBTRACTIVE
    int wave = std::max(0, std::min(3, (int)lrintf(o[0] * 3)));   // o1 WAVE
    float det = o[1] * 40.0f;                                      // o2 DETUNE cents
    float mix = o[2];                                              // o3 OSC 2 MIX
    float oct2 = o[3] < 0.33f ? -12.0f : (o[3] > 0.66f ? 12.0f : 0.0f);  // SHIFT: OSC 2 OCTAVE
    float f1 = NoteHz((float)note + pc), f2 = NoteHz((float)note + pc + oct2 + det * 0.01f);
    // filter: cutoff K1, resonance K2, envelope amount K3, key track SHIFT+K3
    float dec = P.d * 0.8f + 0.02f;
    iv.fenv *= expf(-n * dtS / dec);
    float kt = powf(f1 / 261.6f, v[3]);
    float fc = 30.0f * powf(600.0f, v1) * kt * powf(2.0f, v[2] * 7.0f * iv.fenv);
    iv.lad.SetCutoff(std::min(fc, 18000.0f));
    float res = v[1] * 0.95f;
    float d1 = f1 * dtS, d2 = f2 * dtS;
    for (int i = 0; i < n; ++i) {
      float s = Osc(wave, iv.ph[0], d1) * (1 - 0.5f * mix) + Osc(wave, iv.ph[1], d2) * mix * 0.8f;
      iv.ph[0] += d1; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += d2; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      out[i] = iv.lad.Process(s * 0.5f, res, 0.1f) * 1.6f * (l0 + dl * (i + 1));
    }
    break;
  }
  case 2: {  // ---------------------------------------------------- BASS
    int wave = o[0] > 0.5f ? 1 : 0;                                // o1 WAVE: SAW / SQUARE
    float acc = iv.accent ? v1 : 0;                                // K1 ACCENT
    float snap = v[2];                                             // K3 SNAP: envelope depth, quicker decay
    float dec = 0.06f + (1 - snap) * 0.7f;
    if (iv.accent) dec *= 0.6f;
    iv.fenv *= expf(-n * dtS / dec);
    float g = 1 - expf(-n * dtS / glide_s);
    iv.cur += ((float)note - iv.cur) * g;
    float f = NoteHz(iv.cur + pc), d1 = f * dtS;
    float fc = 40.0f * powf(250.0f, o[1]) * powf(2.0f, (snap * 5.0f + acc * 2.5f) * iv.fenv);  // o2 CUTOFF
    iv.lad.SetCutoff(std::min(fc, 16000.0f));
    float res = o[2] * 0.97f;                                      // o3 RESONANCE
    float drive = v[3];                                            // SHIFT+K3 DRIVE
    float subl = o[3];                                             // SHIFT+K1 on OSC: SUB
    float gain = 1 + acc * 0.6f;
    for (int i = 0; i < n; ++i) {
      float s = Osc(wave, iv.ph[0], d1);
      s += subl * (iv.sub_ph < 0.5f ? 0.7f : -0.7f);
      iv.ph[0] += d1; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.sub_ph += d1 * 0.5f; if (iv.sub_ph >= 1) iv.sub_ph -= 1;
      float y = iv.lad.Process(s * 0.45f, res, drive);
      out[i] = y * 1.5f * gain * (l0 + dl * (i + 1));
    }
    break;
  }
  case 3: {  // ---------------------------------------------------- NOISE
    float col = v1;                                                // K1 COLOUR white -> pink -> brown
    float fc = NoteHz((float)note) * powf(2.0f, (v[1] - 0.5f) * 8.0f);  // K2 PITCH around the note
    fc = std::max(30.0f, std::min(fc, 0.4f * kSR));
    float snap = v[2];                                             // K3 SNAP
    float crush = v[3];                                            // SHIFT+K1 CRUSH
    float q = 0.7f + o[0] * o[0] * 30.0f;                          // o1 RESONANCE
    float body = o[1];                                             // o2 BODY
    float hpc = 20.0f * powf(400.0f, o[2]);                        // o3 HIGHPASS
    float tau = 0.015f + (1 - snap) * (1 - snap) * 1.5f;
    float F = 2 * sinf(3.14159265f * fc / kSR), Q = 1.0f / q;
    float hk = 1 - expf(-6.2831853f * hpc / kSR);
    int hold = 1 + (int)(crush * crush * 30);
    float bodyf = NoteHz((float)note - 12);
    for (int i = 0; i < n; ++i) {
      float w = iv.Rnd() * 2 - 1;
      // pink (Paul Kellet's economy filter), brown (leaky integrator)
      iv.nz[0] = 0.99765f * iv.nz[0] + w * 0.0990460f;
      iv.nz[1] = 0.96300f * iv.nz[1] + w * 0.2965164f;
      iv.nz[2] = 0.57000f * iv.nz[2] + w * 1.0526913f;
      float pink = (iv.nz[0] + iv.nz[1] + iv.nz[2] + w * 0.1848f) * 0.22f;
      iv.nz[3] = iv.nz[3] * 0.985f + w * 0.12f;
      float s = col < 0.5f ? w + (pink - w) * col * 2 : pink + (iv.nz[3] * 1.6f - pink) * (col - 0.5f) * 2;
      // resonant band (state variable): more RESONANCE = more of the band
      iv.bp_lo += F * iv.bp_bd;
      float hi = s - iv.bp_lo - Q * iv.bp_bd;
      iv.bp_bd += F * hi;
      iv.bp_bd = std::max(-8.0f, std::min(8.0f, iv.bp_bd));
      float y = s * (1 - o[0]) * 0.6f + iv.bp_bd * o[0] * (0.25f + 0.5f / q) * 1.4f;
      iv.hp += hk * (y - iv.hp);
      y -= iv.hp;
      float tt = iv.t + i * dtS;
      float e = snap > 0.01f ? expf(-tt / tau) : 1.0f;
      if (body > 0) {
        float bf = bodyf * (1 + 1.5f * expf(-tt / 0.02f));
        iv.body_ph += bf * dtS; if (iv.body_ph >= 1) iv.body_ph -= 1;
        y += body * 1.2f * Sin1(iv.body_ph) * expf(-tt / (tau * 1.5f + 0.03f));
      }
      if (hold > 1) { if (iv.hold_n-- <= 0) { iv.hold = y; iv.hold_n = hold; } y = iv.hold; }
      out[i] = y * e * 1.6f * (l0 + dl * (i + 1));
    }
    break;
  }
  case 4: {  // ---------------------------------------------------- GRANULAR
    float size = 0.008f * powf(40.0f, v1);                         // K1 SIZE 8..320 ms
    float dens = 3.0f * powf(50.0f, v[1]);                         // K2 DENSITY 3..150 / s
    float spray = v[2];                                            // K3 SPRAY
    float scat = v[3] * 12.0f;                                     // SHIFT+K3 PITCH SCATTER, semitones
    float src = o[0] * 3.0f;                                       // o1 SOURCE sine..tri..saw..vowel
    float octs = o[1];                                             // o2 OCTAVES
    float det = o[2] * 25.0f;                                      // o3 DETUNE cents
    int wa = std::min(2, (int)src), wb = wa + 1;
    float wx = src - wa;
    static const int kSrcW[4] = {0, 1, 2, 5};
    float f0 = NoteHz((float)note + pc);
    float overlap = std::max(1.0f, dens * size);
    float norm = 0.9f / sqrtf(overlap);
    for (int i = 0; i < n; ++i) {
      iv.spawn += dens * dtS * (1 + spray * (iv.Rnd() - 0.5f) * 1.6f);
      if (iv.spawn >= 1 && iv.ngr < 12) {
        iv.spawn -= 1;
        Grain& g = iv.gr[iv.ngr++];
        float semis = (iv.Rnd() * 2 - 1) * scat + (iv.Rnd() < octs * 0.5f ? 12.0f : 0.0f) + (iv.Rnd() * 2 - 1) * det * 0.01f;
        g.inc = f0 * powf(2.0f, semis / 12.0f) * dtS;
        g.ph = iv.Rnd();
        g.len = size * (1 + spray * (iv.Rnd() - 0.5f)) * kSR;
        g.age = 0;
        g.gain = 0.6f + 0.4f * iv.Rnd();
      } else if (iv.spawn >= 1) iv.spawn = 0.99f;
      float s = 0;
      for (int k = 0; k < iv.ngr;) {
        Grain& g = iv.gr[k];
        float w = Sin1(0.5f * g.age / g.len);      // half-sine window
        float mip = g.inc * kSR > 2000 ? 3 : (g.inc * kSR > 500 ? 2 : 1);
        float a = WtRead(kSrcW[wa], (int)mip, g.ph), b = WtRead(kSrcW[wb], (int)mip, g.ph);
        s += (a + (b - a) * wx) * w * w * g.gain;
        g.ph += g.inc; if (g.ph >= 1) g.ph -= 1;
        if (++g.age >= g.len) { g = iv.gr[--iv.ngr]; continue; }
        ++k;
      }
      out[i] = s * norm * 1.25f * (l0 + dl * (i + 1));
    }
    break;
  }
  case 5: {  // ---------------------------------------------------- MONO SYNTH
    float det = o[0] * 30.0f;                                      // o1 DETUNE (osc 2), cents
    float oct3 = (float)(-24 + 12 * std::max(0, std::min(3, (int)lrintf(o[1] * 3))));  // o2 OSC 3 OCTAVE -2..+1
    float mix3 = o[2];                                             // o3 OSC 3 MIX
    float xmod = v[1];                                             // K2 OSC 3 MOD: osc 3 bends osc 1 + 2
    float drive = 1 + v[2] * 6;                                    // K3 DRIVE
    float g = 1 - expf(-n * dtS / glide_s);
    iv.cur += ((float)note - iv.cur) * g;
    float base = iv.cur + pc;
    float f1 = NoteHz(base), f2 = NoteHz(base + det * 0.01f), f3 = NoteHz(base + oct3);
    float d3 = f3 * dtS;
    for (int i = 0; i < n; ++i) {
      float m3 = Osc(3, iv.ph[2], d3);
      float fm = 1 + xmod * xmod * 0.5f * m3;
      float d1 = f1 * dtS * fm, d2 = f2 * dtS * fm;
      float s = Osc(0, iv.ph[0], d1) * 0.5f + Osc(1, iv.ph[1], d2) * 0.4f;
      s = s * (1 - mix3 * 0.6f) + m3 * mix3 * 0.6f;
      iv.ph[0] += d1; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += d2; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      iv.ph[2] += d3; if (iv.ph[2] >= 1) iv.ph[2] -= 1;
      out[i] = tanhf(s * drive) / sqrtf(drive) * 0.8f * (l0 + dl * (i + 1));
    }
    break;
  }
  case 6: {  // ---------------------------------------------------- FM SYNTH
    static const float kRatios[8][4] = {
      {1, 1, 1, 1}, {1, 2, 2, 2}, {1, 2, 3, 4}, {1, 1, 2, 3.5f},
      {1, 3, 5, 7}, {1, 0.5f, 1, 2}, {1, 1.414f, 2.828f, 3.5f}, {1, 7, 3, 14}};
    // algorithm: which ops modulate which (bits: target op), carriers mask
    static const int kMod[8][4] = {  // kMod[alg][op] = op index it modulates (-1: carrier / none)
      {-1, 0, 1, 2}, {-1, 0, 0, 2}, {-1, 0, 1, 1}, {-1, -1, 1, 2},
      {-1, 0, -1, 2}, {-1, 0, 0, 0}, {-1, -1, -1, 0}, {-1, -1, -1, -1}};
    static const int kCar[8] = {1, 1, 1, 3, 5, 7, 7, 15};  // bit i: op i is heard
    int alg = std::max(0, std::min(7, (int)lrintf(v1 * 7)));        // K1 ALGORITHM
    int rs = std::max(0, std::min(7, (int)lrintf(v[1] * 7)));       // K2 RATIO set
    float index = v[2] * v[2] * 9.0f;                               // K3 INDEX
    float fbk = v[3] * 0.9f;                                        // SHIFT+K3 FEEDBACK
    float mdec = 0.03f * powf(100.0f, o[0]);                        // o1 MOD DECAY (top = held)
    float velb = o[1];                                              // o2 VEL > BRIGHT
    float det = o[2] * 12.0f;                                       // o3 DETUNE cents
    float tt = iv.t;
    float menv = o[0] > 0.97f ? 1.0f : expf(-tt / mdec);
    float I = index * menv * (1 - velb + velb * vel * 1.4f);
    float f0 = NoteHz((float)note + pc);
    float inc[4];
    for (int k = 0; k < 4; ++k) inc[k] = f0 * kRatios[rs][k] * (k == 0 ? 1.0f : powf(2.0f, (k & 1 ? det : -det) / 1200.0f)) * dtS;
    int ncar = __builtin_popcount(kCar[alg]);
    float cg = 0.8f / sqrtf((float)ncar);
    for (int i = 0; i < n; ++i) {
      float o_[4], modin[4] = {0, 0, 0, 0};
      // op 4 (index 3) first, down to op 1
      for (int k = 3; k >= 0; --k) {
        float pm = modin[k] * I * 0.159f;
        if (k == 3) pm += iv.fb * fbk;
        o_[k] = Sin1(iv.ph[k] + pm);
        int tgt = kMod[alg][k];
        if (tgt >= 0) modin[tgt] += o_[k];
        iv.ph[k] += inc[k]; if (iv.ph[k] >= 1) iv.ph[k] -= 1;
      }
      iv.fb = 0.5f * (iv.fb + o_[3]);
      float s = 0;
      for (int k = 0; k < 4; ++k) if (kCar[alg] & (1 << k)) s += o_[k];
      out[i] = s * cg * (l0 + dl * (i + 1));
    }
    break;
  }
  case 7: {  // ---------------------------------------------------- WAVETABLE
    float dec = P.d * 1.5f + 0.05f;
    iv.fenv *= expf(-n * dtS / dec);
    float pos = std::max(0.0f, std::min(1.0f, v1 + v[3] * iv.fenv));  // K1 POSITION + SHIFT+K1 SWEEP
    float warp = v[1];                                             // K2 WARP
    int uni = 1 + (int)lrintf(v[2] * 3);                           // K3 UNISON 1..4
    float spread = 4 + o[0] * 30.0f;                               // o1 SPREAD cents
    float sub = o[1];                                              // o2 SUB
    float bright = o[2];                                           // o3 TONE
    float fpos = pos * (kWtWaves - 1);
    int wa = std::min(kWtWaves - 2, (int)fpos);
    float wx = fpos - wa;
    float f0 = NoteHz((float)note + pc);
    float hmax = 0.45f * kSR / f0;
    int mip = 0;
    while (mip < kWtMips - 1 && (256 >> mip) > hmax) ++mip;
    float incs[4];
    for (int u = 0; u < uni; ++u) {
      float c = uni == 1 ? 0 : spread * (2.0f * u / (uni - 1) - 1);
      incs[u] = f0 * powf(2.0f, c / 1200.0f) * dtS;
    }
    float wk = 0.5f - warp * 0.45f;
    float ug = 0.8f / sqrtf((float)uni);
    float lpk = 1 - expf(-6.2831853f * (800.0f * powf(25.0f, bright)) / kSR);
    for (int i = 0; i < n; ++i) {
      float s = 0;
      for (int u = 0; u < uni; ++u) {
        float p = iv.ph[u];
        float pw = p < wk ? p * 0.5f / wk : 0.5f + (p - wk) * 0.5f / (1 - wk);
        float a = WtRead(wa, mip, pw), b = WtRead(wa + 1, mip, pw);
        s += a + (b - a) * wx;
        iv.ph[u] += incs[u]; if (iv.ph[u] >= 1) iv.ph[u] -= 1;
      }
      s *= ug;
      s += sub * 0.6f * Sin1(iv.sub_ph);
      iv.sub_ph += incs[0] * 0.5f; if (iv.sub_ph >= 1) iv.sub_ph -= 1;
      iv.hp += lpk * (s - iv.hp);  // (the tone low-pass state)
      out[i] = (bright > 0.98f ? s : iv.hp) * 0.95f * (l0 + dl * (i + 1));
    }
    break;
  }
  }
  iv.t += n * dtS;
  (void)gate;
}
