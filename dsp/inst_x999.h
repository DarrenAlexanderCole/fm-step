// FM-STEP X999 (engine 35, kind 11): after the Jomox XBASE 999, written from scratch from its
// operating manual (Instruments/XBASE999_E.pdf, "Analogue Sound Engine" and "Sample Based
// Instruments", pp 25-42). No firmware, no circuits, no samples: the XBASE's 8-bit samples are
// stood in for by small synthesised sources, one for each of the manual's fixed samples
// (909 / 808 / CR7 / JMX, the table on p41).
//
// One instrument kind, ten pieces; the piece is x33 (set by the sound, as DRUM):
//   0 KICK      the analogue bass drum (pp 25-28): TUNE (the pitch envelope's depth, the 909's name),
//               PITCH, DECAY · SHIFT: ATTACK (the click mix) · ATTACK: PULSE, NOISE, GATE (0-15:
//               0.5-4.5 ms) · TONE: HARMONICS (sine > parabolic), EQ (0-7), COMPRESS · SHIFT: SCALE
//               (LIN / SEM)
//   1 SNARE     two oscillators and noise (pp 29-30): TUNE, SNAPPY, DECAY (the noise's) · SHIFT: DETUNE
//               · NOISE: NOISE TUNE (0 = off: the oscillators alone, rim / cowbell / tom), TONE DECAY,
//               BALANCE (the last two ours: the manual leaves them to the circuit)
//   2 LOW TOM / 3 HIGH TOM (pp 31-32): TUNE, BEND, DECAY · SHIFT: SKIN · SHELL: HARMONICS, SKIN TONE,
//               SKIN DECAY (the manual has only TUNE and DECAY; the rest is ours, after the 909's toms)
//   4 CL HAT / 5 OP HAT / 6 CLAP / 7 RIM / 8 CRASH / 9 RIDE: the sample voices (pp 33-42), each through
//               the XBASE's VCA envelope: TUNE (playback speed, 50 of 127 = as recorded), DECAY,
//               PEAK TIME · SHIFT: ATTACK (the lower, the quicker the rise; needs PEAK TIME > 0)
//               SAMPLE: SAMPLE (909 / 808 / CR7 / JMX), REVERSE, 8-BIT (how 8-bit the source is: ours)
//               The hats also: SOURCE (NOR / FIL / NOI) and FILTER: LP CUTOFF, HP CUTOFF, RESONANCE
//               (the HH filter: a band-pass made of the two, that never opens below about 1 kHz).
// Each hit runs its own envelope to the end (the gate doesn't cut it); the AMP page isn't used.
// The key shifts the piece's tuning (60 = as set). Left out: LEVEL, VELOCITY ON/OFF (FM-STEP's
// velocity and mixer do these), INIT, the open / closed hat choke (voices don't see each other),
// the LFOs, the stereo filter and the sequencer.
//
// Numbers from the manual: GATE 0.5-4.5 ms in 16 steps, EQ 0-7, hat TUNE 50 = original speed,
// the HH filter's ~1 kHz floor. Ours: every other range (frequencies, times), the sources that
// stand in for the samples, how COMPRESS shapes the decay (held up, then let go faster: "an
// expansion of dynamics"), HARMONICS' parabolic shape, the attack's pulse high-pass.
//
// Voice state: iv.ph[0..7] oscillator phases (the kick's VCO; the snare's two; six squares of
// the metal sources, and two pings), iv.rng / iv.Rnd() the noise, iv.done. ex[0..23] as kX*
// below; exi[0] the VCA stage.
#pragma once

enum {
  kXT = 0,       // seconds since the hit (our own clock)
  kXEnvA = 1,    // KICK amp (before COMPRESS) · SNARE noise · TOM body · sample VCA
  kXEnvB = 2,    // SNARE oscillator 1 · TOM skin
  kXPf = 3,      // KICK: the pitch envelope's fast part · SNARE: oscillator 2
  kXPs = 4,      // KICK: its slow part
  kXHp = 5,      // KICK: the attack pulse's high-pass
  kXLp = 6,      // KICK: EQ · TOM: the skin's colour · sample: the noise-only source's hold
  kXS1 = 7,      // 7, 8: state-variable filter 1 (the sample's band)
  kXS2 = 9,      // 9, 10: filter 2 (its high-pass) · SNARE: its noise colour
  kXS3 = 11,     // 11, 12: the hat's LP (FIL / NOI)
  kXS4 = 13,     // 13, 14: the hat's HP
  kXCrH = 15,    // 8-BIT: the held value, its clock
  kXCrC = 16,
  kXDrift = 17,  // this hit's small tolerance (the manual: the bass drum's VCO "has little tolerances")
  kXBurst = 18,  // 18..21: the JMX hand clap's four burst times
  kXSEnv = 22,   // the sample's own contour at the end of the last block (interpolated)
  kXPEnv = 23,   // the pings' contour, the same
};

static inline float X999Step(float x, int n) { return (float)std::max(0, std::min(n - 1, (int)lrintf(Clamp01(x) * (n - 1)))); }

// a zero-delay state-variable filter (stable at any setting): g = tan(pi fc / fs), k = 1 / Q
struct X999Svf {
  float a1, a2, a3, k;
  void Set(float hz, float q) {
    float g = tanf(3.14159265f * std::min(hz, 0.45f * kSR) / kSR);
    k = 1.0f / q;
    a1 = 1.0f / (1.0f + g * (g + k)); a2 = g * a1; a3 = g * a2;
  }
  // returns lp, bp, hp
  inline void Run(float x, float* s, float& lp, float& bp, float& hp) const {
    float v3 = x - s[1];
    float v1 = a1 * s[0] + a2 * v3;
    float v2 = s[1] + a2 * s[0] + a3 * v3;
    s[0] = 2 * v1 - s[0]; s[1] = 2 * v2 - s[1];
    lp = v2; bp = v1; hp = x - k * v1 - v2;
  }
};

// the sources that stand in for the sample voices' 8-bit samples (p41's table)
struct X999Smp {
  float len, tau;          // the sample's length and its own decay (s, at the recorded speed)
  float metal, mf; int set;  // six squares (or two): level, base Hz, ratio set
  float noise;             // white
  float bp, bq, hp;        // a band (Hz, Q; 0 none), then a 12 dB high-pass (Hz; 0 none)
  float p1, p2, ptau, pamt;  // two pings (Hz), their decay and level (rims, the ride's bell)
  int burst;               // 0 decay · 1 clap (3 bursts + tail) · 2 hand clap (4 loose bursts) ·
                           // 3 tambourine (3 shakes) · 4 guiro (a scrape) · 5 two-stage (cowbell)
  float sp, gain;          // burst spacing (s), output gain
};
static const float kX999Ratios[3][6] = {
  {1.0f, 1.4827f, 1.8003f, 2.5461f, 2.6303f, 3.8966f},  // 808: 205.3, 304.4, 369.6, 522.7, 540, 800 Hz
  {1.0f, 1.3420f, 1.7680f, 2.2350f, 2.8130f, 3.4410f},  // ours: a brighter inharmonic set
  {1.0f, 1.4815f, 0, 0, 0, 0},                          // a cowbell's pair (540 / 800 Hz)
};
// [group][sample]: group 0 HAT (the open hat; the closed one is shorter), 1 CLAP, 2 RIM, 3 CRASH, 4 RIDE
// sample: 909, 808, CR7, JMX (p41: CLAP: 909, 808, metallic cym, hand clap · RIM: 909, 808, cowbell,
// rimshot · CRASH: 909, 808 cym, tambourine, crash · RIDE: 909, 808 cowbell, guiro, ride; HAT: p36)
static const X999Smp kX999Smp[5][4] = {
  {{1.1f, 0.28f, 0.55f, 410, 1, 0.7f, 0, 1, 7000, 0, 0, 1, 0, 0, 0, 1.6f},
   {0.9f, 0.25f, 1.0f, 205.3f, 0, 0.1f, 8000, 1.2f, 6500, 0, 0, 1, 0, 0, 0, 4.0f},
   {0.6f, 0.15f, 0, 0, 0, 1.0f, 9500, 2.5f, 5000, 0, 0, 1, 0, 0, 0, 3.0f},
   {1.3f, 0.35f, 0.35f, 520, 1, 0.8f, 0, 1, 4500, 0, 0, 1, 0, 0, 0, 1.5f}},
  {{0.45f, 0.065f, 0, 0, 0, 1.0f, 1150, 2.2f, 600, 0, 0, 1, 0, 1, 0.0095f, 3.0f},
   {0.55f, 0.10f, 0, 0, 0, 1.0f, 1000, 1.8f, 500, 0, 0, 1, 0, 1, 0.011f, 3.0f},
   {1.4f, 0.35f, 1.0f, 330, 1, 0.2f, 7000, 0.9f, 5000, 0, 0, 1, 0, 0, 0, 1.8f},
   {0.5f, 0.08f, 0, 0, 0, 1.0f, 1400, 1.3f, 700, 0, 0, 1, 0, 2, 0.01f, 2.8f}},
  {{0.08f, 0.006f, 0, 0, 0, 0.35f, 0, 1, 3000, 480, 1650, 0.009f, 1.2f, 0, 0, 1.0f},
   {0.07f, 0.004f, 0, 0, 0, 0.15f, 0, 1, 4000, 455, 1667, 0.007f, 1.3f, 0, 0, 1.0f},
   {0.4f, 0.09f, 1.0f, 560, 2, 0, 2600, 1.5f, 0, 0, 0, 1, 0, 5, 0, 2.4f},
   {0.12f, 0.01f, 0, 0, 0, 0.6f, 3500, 1.0f, 1500, 380, 1250, 0.012f, 1.0f, 0, 0, 1.2f}},
  {{1.8f, 0.55f, 0.6f, 450, 1, 0.8f, 0, 1, 4500, 0, 0, 1, 0, 0, 0, 1.4f},
   {2.0f, 0.6f, 1.0f, 205.3f, 0, 0.05f, 5500, 0.8f, 3000, 0, 0, 1, 0, 0, 0, 1.6f},
   {0.4f, 0.07f, 0.8f, 1350, 1, 0.5f, 0, 1, 6500, 0, 0, 1, 0, 3, 0, 1.6f},
   {2.4f, 0.8f, 0.4f, 380, 1, 1.0f, 6000, 0.7f, 2500, 0, 0, 1, 0, 0, 0, 1.4f}},
  {{2.2f, 0.7f, 1.0f, 600, 1, 0.25f, 0, 1, 5000, 3200, 4900, 0.25f, 0.25f, 0, 0, 1.3f},
   {0.5f, 0.09f, 1.0f, 540, 2, 0, 2640, 1.8f, 0, 0, 0, 1, 0, 5, 0, 2.4f},
   {0.35f, 0.1f, 0, 0, 0, 1.0f, 3200, 1.5f, 1500, 0, 0, 1, 0, 4, 0, 2.6f},
   {2.6f, 1.0f, 0.8f, 520, 1, 0.45f, 0, 1, 3500, 2900, 4400, 0.4f, 0.2f, 0, 0, 1.3f}},
};

// the sample's own contour at playback time ts (s, at the recorded speed)
static inline float X999Contour(const X999Smp& S, const InstVoice& iv, float ts) {
  if (ts < 0 || ts >= S.len) return 0;
  float s;
  switch (S.burst) {
    case 1: {  // clap: three quick bursts, the tail rising out of the third
      int k = (int)(ts / S.sp);
      s = k < 3 ? expf(-(ts - k * S.sp) / 0.0035f) : 0;
      if (ts > 2 * S.sp) s += 0.85f * expf(-(ts - 2 * S.sp) / S.tau);
      break;
    }
    case 2: {  // hand clap: four loosely timed bursts (the times drawn at the hit)
      s = 0;
      for (int k = 0; k < 4; ++k) { float d = ts - iv.ex[kXBurst + k]; if (d >= 0) s = std::max(s, expf(-d / 0.004f) * (k == 3 ? 1.0f : 0.8f)); }
      float d3 = ts - iv.ex[kXBurst + 3];
      if (d3 > 0) s += 0.8f * expf(-d3 / S.tau);
      break;
    }
    case 3: {  // tambourine: three shakes
      static const float o[3] = {0, 0.03f, 0.065f}, a[3] = {1, 0.7f, 0.5f};
      s = 0;
      for (int k = 0; k < 3; ++k) if (ts >= o[k]) s += a[k] * expf(-(ts - o[k]) / S.tau);
      break;
    }
    case 4: {  // guiro: a scrape, 55 ridges a second
      float r = ts * 55.0f; r -= floorf(r);
      s = expf(-r / 55.0f / 0.003f) * std::min(1.0f, ts / 0.04f);
      break;
    }
    case 5: s = 0.65f * expf(-ts / 0.012f) + 0.35f * expf(-ts / S.tau); break;  // cowbell: a strike, then the ring
    default: s = expf(-ts / S.tau);
  }
  return s;
}

static void X999NoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (!restart) return;
  for (int i = 0; i < 48; ++i) iv.ex[i] = 0;
  for (int i = 0; i < 8; ++i) { iv.exi[i] = 0; iv.ph[i] = 0; }
  iv.done = false;
  iv.ex[kXDrift] = 1.0f + (iv.Rnd() - 0.5f) * 0.006f;  // +/- 0.3 %
  float b = 0;
  for (int k = 0; k < 4; ++k) { iv.ex[kXBurst + k] = b; b += 0.006f + iv.Rnd() * 0.008f; }
  iv.ex[kXSEnv] = -1;  // not yet computed
}

static void X999Render(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel; (void)l0; (void)lvl; (void)gate;
  const float dt = 1.0f / kSR;
  const float* v = P.v;
  const float v1 = Clamp01(v[0] + P.v1_mod);
  const int piece = (int)X999Step(P.x[3][3], 10);
  const float semis = (float)note - 60.0f + P.pitch_c * 0.01f;
  const float kt = exp2f(semis / 12.0f);
  float* ex = iv.ex;
  float t = ex[kXT];
  bool alive = true;

  if (piece == 0) {  // ------------------------------------------------ KICK
    const float* A = P.x[0];
    const float* T = P.x[1];
    bool sem = T[3] >= 0.5f;
    float pk = Clamp01(v[1]);
    if (sem) pk = roundf(pk * 60) / 60;                               // SCALE SEM: 60 semitones
    float f0 = 20.0f * powf(32.0f, pk) * kt * ex[kXDrift];            // PITCH: 20 Hz .. 640 Hz
    float tune = powf(v1, 1.3f);                                      // TUNE: the pitch envelope's depth
    float t60 = 0.06f * powf(100.0f, Clamp01(v[2]));                  // DECAY: 60 ms .. 6 s (to -60 dB)
    float c = Clamp01(T[2]);                                          // COMPRESS
    float kd = expf(-6.9f * (1 + 3 * c) * dt / t60), q = 1.0f / (1 + 9 * c);
    float G = 0.0005f + 0.004f * X999Step(A[2], 16) / 15.0f;          // GATE 0.5 .. 4.5 ms
    float att = v[3] * 1.6f, pa = A[0], na = A[1];
    float h = Clamp01(T[0]);
    int eq = (int)X999Step(T[1], 8);
    float keq = eq ? 1 - expf(-6.2831853f * 9000.0f * powf(0.62f, (float)(eq - 1)) * dt) : 1;
    const float kc = 1 - expf(-dt / 0.0012f), kf = expf(-dt / 0.0025f), ks = expf(-dt / 0.03f);
    const float khp = 1 - expf(-6.2831853f * 250.0f * dt);
    if (t == 0) ex[kXEnvA] = 1;
    for (int i = 0; i < n; ++i, t += dt) {
      bool g = t < G;
      // the pitch envelope: a capacitor charged while the attack's gate is high, then let go
      if (g) { ex[kXPf] += (1 - ex[kXPf]) * kc; ex[kXPs] += (1 - ex[kXPs]) * kc; }
      else { ex[kXPf] *= kf; ex[kXPs] *= ks; }
      float f = f0 * (1 + tune * (5.0f * ex[kXPf] + 2.0f * ex[kXPs]));
      iv.ph[0] += f * dt; iv.ph[0] -= floorf(iv.ph[0]);
      float s = Sin1(iv.ph[0]);
      float tri = ShapeTri(iv.ph[0]);
      float body = s + h * (tri * fabsf(tri) * 1.25f - s);            // HARMONICS: sine > parabolic
      float e0 = ex[kXEnvA];
      ex[kXEnvA] *= kd;
      float e = e0 / (e0 + q * (1 - e0));                             // COMPRESS: held up, then let go
      // ATTACK: a pulse (high-passed: a click at each edge) and noise, both as long as the gate
      float tail = g ? 1.0f : expf(-(t - G) / 0.0003f);
      float pulse = g ? 1.0f : 0.0f;
      ex[kXHp] += khp * (pulse - ex[kXHp]);
      float click = att * (pa * (pulse - ex[kXHp]) * 0.9f + na * (iv.Rnd() * 2 - 1) * 0.7f * tail);
      float y = body * e + click;
      ex[kXLp] += keq * (y - ex[kXLp]);                               // EQ: a flat low-pass
      out[i] = FastTanh(ex[kXLp] * 1.25f) * 0.8f;
    }
    if (t > G + 0.005f && ex[kXEnvA] / (ex[kXEnvA] + q * (1 - ex[kXEnvA])) < 1e-4f) alive = false;

  } else if (piece == 1) {  // ----------------------------------------- SNARE
    const float* L = P.x[0];
    float f1 = 130.0f * powf(3.0f, v1) * kt * ex[kXDrift];            // TUNE: 130 .. 390 Hz
    float d = Clamp01(v[3]);                                          // DETUNE: the two apart
    float fa = f1 * (1 - 0.12f * d), fb = f1 * 1.65f * (1 + 0.2f * d);
    float snap = v[1] * 1.4f;
    float tn = 0.05f * powf(30.0f, Clamp01(v[2]));                    // DECAY (the noise): 50 ms .. 1.5 s
    float ttone = 0.06f + 0.6f * L[1] * L[1];                         // TONE DECAY: 60 .. 660 ms
    float kn = expf(-6.9f * dt / tn), ka = expf(-6.9f * dt / ttone), kb = expf(-6.9f * dt / (ttone * 0.6f));
    float bal = Clamp01(L[2]);
    float nt = Clamp01(L[0]);                                         // NOISE TUNE: 0 off
    X999Svf col; col.Set(1200.0f * powf(13.0f, nt), 0.8f);
    const float khp = 1 - expf(-6.2831853f * 400.0f * dt);
    if (t == 0) { ex[kXEnvA] = ex[kXEnvB] = ex[kXPf] = 1; }
    for (int i = 0; i < n; ++i, t += dt) {
      float blip = 1 + 0.25f * expf(-t / 0.004f);
      iv.ph[0] += fa * blip * dt; iv.ph[0] -= floorf(iv.ph[0]);
      iv.ph[1] += fb * blip * dt; iv.ph[1] -= floorf(iv.ph[1]);
      float oa = 0.75f * Sin1(iv.ph[0]) + 0.25f * ShapeTri(iv.ph[0]);
      float ob = 0.75f * Sin1(iv.ph[1]) + 0.25f * ShapeTri(iv.ph[1]);
      float tone = (oa * ex[kXEnvB] * (1.2f - bal) + ob * ex[kXPf] * (0.2f + bal)) * 0.75f;
      ex[kXEnvB] *= ka; ex[kXPf] *= kb;
      float nz = 0;
      if (nt > 0.005f) {
        float lp, bp, hp;
        col.Run(iv.Rnd() * 2 - 1, &ex[kXS2], lp, bp, hp);
        ex[kXHp] += khp * (lp - ex[kXHp]);
        nz = (lp - ex[kXHp]) * snap * ex[kXEnvA] * std::min(1.0f, nt * 20);
      }
      ex[kXEnvA] *= kn;
      out[i] = FastTanh((tone + nz) * 1.5f) * 0.85f;
    }
    if (ex[kXEnvA] < 1e-4f && ex[kXEnvB] < 1e-4f && ex[kXPf] < 1e-4f) alive = false;

  } else if (piece <= 3) {  // ----------------------------------------- LOW / HIGH TOM
    const float* L = P.x[0];
    bool hi = piece == 3;
    float f0 = (hi ? 95.0f : 55.0f) * powf(5.66f, v1) * kt * ex[kXDrift];  // TUNE: 55 .. 311 / 95 .. 538 Hz
    float bend = Clamp01(v[1]);                                       // BEND: up to an octave, falling
    float t60 = 0.08f * powf(25.0f, Clamp01(v[2]));                   // DECAY: 80 ms .. 2 s
    float skin = v[3] * 0.9f;
    float h = Clamp01(L[0]);
    float ksk = 1 - expf(-6.2831853f * 600.0f * powf(16.0f, Clamp01(L[1])) * dt);  // SKIN TONE: 600 Hz .. 9.6 kHz
    float tsk = 0.01f + 0.25f * L[2] * L[2];                          // SKIN DECAY: 10 .. 260 ms
    float kd = expf(-6.9f * dt / t60), kk = expf(-6.9f * dt / tsk);
    if (t == 0) { ex[kXEnvA] = ex[kXEnvB] = 1; }
    for (int i = 0; i < n; ++i, t += dt) {
      float f = f0 * (1 + bend * expf(-t / 0.05f) + 0.3f * bend * expf(-t / 0.004f));
      iv.ph[0] += f * dt; iv.ph[0] -= floorf(iv.ph[0]);
      float s = Sin1(iv.ph[0]);
      float tri = ShapeTri(iv.ph[0]);
      float body = s + h * (tri * fabsf(tri) * 1.25f - s);
      ex[kXLp] += ksk * ((iv.Rnd() * 2 - 1) - ex[kXLp]);
      float y = body * ex[kXEnvA] + skin * ex[kXLp] * ex[kXEnvB] * 1.6f;
      ex[kXEnvA] *= kd; ex[kXEnvB] *= kk;
      out[i] = FastTanh(y * 1.1f) * 0.85f;
    }
    if (ex[kXEnvA] < 1e-4f && ex[kXEnvB] < 1e-4f) alive = false;

  } else {  // ---------------------------------------------------------- the sample voices
    const float* L = P.x[0];
    const float* F = P.x[1];
    bool hat = piece <= 5;
    int group = hat ? 0 : piece - 5;
    int smp = (int)X999Step(L[0], 4);
    X999Smp S = kX999Smp[group][smp];
    if (piece == 4) { S.len *= 0.15f; S.tau *= 0.12f; }               // the closed hat: the open one, cut short
    int src = hat ? (int)X999Step(L[1], 3) : 0;                       // NOR, FIL, NOI
    bool rev = (hat ? L[2] : L[1]) >= 0.5f;
    float bits = Clamp01(hat ? L[3] : L[2]);
    float speed = exp2f(3.5f * (v1 - 50.0f / 127.0f)) * kt * ex[kXDrift];  // TUNE: 50 = as recorded
    float t60 = 0.01f * powf(400.0f, Clamp01(v[1]));                  // DECAY: 10 ms .. 4 s
    float pkt = 2.0f * v[2] * v[2];                                   // PEAK TIME: 0 .. 2 s
    float atk = Clamp01(v[3]);
    float ta = 0.001f + 0.5f * atk * atk;                             // ATTACK: how slowly it rises in the peak time
    float kd = expf(-6.9f * dt / t60), ka = 1 - expf(-dt / ta);
    // the source's filters (at the playback speed: a faster sample is brighter)
    X999Svf b1, b2;
    if (S.bp > 0) b1.Set(S.bp * speed, S.bq);
    if (S.hp > 0) b2.Set(S.hp * speed, 0.707f);
    // the HH filter: LP and HP make a band; it never opens below about 1 kHz (p38)
    X999Svf hl, hh;
    float rq = 0.6f + 6.0f * F[2] * F[2];
    if (src > 0) { hl.Set(2000.0f * powf(8.0f, Clamp01(F[0])), rq); hh.Set(1000.0f * powf(11.0f, Clamp01(F[1])), rq); }
    float inc[6];
    int nm = S.set == 2 ? 2 : 6;
    for (int k = 0; k < 6; ++k) inc[k] = S.mf * kX999Ratios[S.set][k] * speed * dt;
    float p1 = S.p1 * speed * dt, p2 = S.p2 * speed * dt;
    // the contour at the block's start and end, in playback time (reversed: from the sample's end)
    float tsb = (t + n * dt) * speed;
    auto contour = [&](float ts) { return X999Contour(S, iv, rev ? S.len - ts : ts) * std::min(1.0f, (S.len - ts) / 0.002f); };
    auto pingc = [&](float ts) { float u = rev ? S.len - ts : ts; return (u >= 0 && ts < S.len) ? expf(-u / S.ptau) : 0.0f; };
    float c0 = ex[kXSEnv] < 0 ? contour(t * speed) : ex[kXSEnv], c1 = contour(tsb);
    float q0 = S.pamt > 0 ? pingc(t * speed) : 0, q1 = S.pamt > 0 ? pingc(tsb) : 0;
    if (ex[kXSEnv] < 0) { ex[kXEnvA] = atk > 0.004f ? 0.0f : 1.0f; iv.exi[0] = 0; }
    ex[kXSEnv] = c1;
    float crate = bits > 0.004f ? 1.0f / (1.0f + 3.0f * bits) : 1.0f;
    float qstep = bits > 0.004f ? exp2f(-(8.0f - 3.0f * bits)) : 0;
    for (int i = 0; i < n; ++i, t += dt) {
      float fr = (i + 1) / (float)n;
      float cs = c0 + (c1 - c0) * fr;
      float w = iv.Rnd() * 2 - 1;
      float x;
      if (src == 2) x = w * 0.8f;                                     // NOI: white noise, not the sample
      else {
        float m = 0;
        if (S.metal > 0) for (int k = 0; k < nm; ++k) { iv.ph[k] += inc[k]; iv.ph[k] -= floorf(iv.ph[k]); m += iv.ph[k] < 0.5f ? 1.0f : -1.0f; }
        x = S.metal * m * (nm == 2 ? 0.5f : 0.22f) + S.noise * w;
        float lp, bp, hp;
        if (S.bp > 0) { b1.Run(x, &ex[kXS1], lp, bp, hp); x = bp * (1.0f / S.bq + 0.3f); }
        if (S.hp > 0) { b2.Run(x, &ex[kXS2], lp, bp, hp); x = hp; }
        x *= cs;
        if (S.pamt > 0) {
          iv.ph[6] += p1; iv.ph[6] -= floorf(iv.ph[6]);
          iv.ph[7] += p2; iv.ph[7] -= floorf(iv.ph[7]);
          x += S.pamt * (Sin1(iv.ph[6]) + 0.7f * Sin1(iv.ph[7])) * (q0 + (q1 - q0) * fr) * 0.6f;
        }
        x *= S.gain;
        if (qstep > 0) {                                              // 8-BIT: the sample's own grain, before the VCA
          ex[kXCrC] += crate;
          if (ex[kXCrC] >= 1) { ex[kXCrC] -= 1; ex[kXCrH] = roundf(Clamp01(x * 0.5f + 0.5f) / qstep) * qstep * 2 - 1; }
          x = ex[kXCrH];
        }
      }
      if (src > 0) {                                                  // FIL / NOI: through the HH filter
        float lp, bp, hp, lp2, bp2, hp2;
        hl.Run(x, &ex[kXS3], lp, bp, hp);
        hh.Run(lp, &ex[kXS4], lp2, bp2, hp2);
        x = hp2 * 1.4f;
      }
      // the VCA envelope (p33): during PEAK TIME it rises (ATTACK: how slowly), then DECAY
      if (iv.exi[0] == 0) { ex[kXEnvA] += (1 - ex[kXEnvA]) * ka; if (t >= pkt) iv.exi[0] = 1; }
      else ex[kXEnvA] *= kd;
      out[i] = FastTanh(x * ex[kXEnvA] * 0.9f) * 0.9f;
    }
    if (iv.exi[0] == 1 && ex[kXEnvA] < 1e-4f) alive = false;
    if (src != 2 && t * speed >= S.len) alive = false;               // the sample has played out
  }
  ex[kXT] = t;
  if (!alive) iv.done = true;
}
