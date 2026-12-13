// FM-STEP 0.17.x: FARM (kind 13, engine 37), after Knobula's Drum Farm, its drum synthesiser
// (Instruments/DRUMFARM.pdf, firmware 1.1.1, pp. 11-20). Written from the manual only: no
// firmware, code or samples. A drum machine like DRUM: the sound (INSTRUMENT K2) is the model,
// x33 = model / 15. All 16 of the manual's models, here in kit order:
//    0 KICK TECHNO   909-style: PUNCH (the pitch bend), DRIVE (enveloped shaping); a click
//    1 KICK RUMBLE   a sine whose pitch noise modulates: NOISE, DRIVE (grows as it decays)
//    2 SNARE 909     two shell tones and 8-bit LFSR noise: TONE (modes, then cross-mod), NOISE
//    3 SNARE 808     two shell tones and white noise: TONE (lower > upper shell), NOISE
//    4 STUDIO SNARE  6 shell partials, 3 hit strengths: MORPH, SNARE (a compressed noise envelope)
//    5 BREAK SNARE   8 membrane modes (the manual's 2D mesh, as its modes), wires, a vinyl finish:
//                    INTENSITY (strike level and centre > rim), SNARE
//    6 SUPER CLAP    1-12 claps of filtered noise and a tail: QUANTITY, RANDOM, RESONANCE,
//                    SHIFT PRESENCE (the module's two SHIFT functions)
//    7 RIM SHOT      a resonant pair, more modes by TONE, CLICK (length and tone), a noise tail
//                    at long DECAY
//    8 HAT 808       six square oscillators (the 808's), the cowbell pair barely tuned: FILTER
//                    (at 0 only the cowbell pair), NOISE
//    9 SPECTRAL HAT  white noise through 12 band-passes from 5 cymbal spectra: CHARACTER,
//                    RESONANCE; each hit a little different
//   10 SHAKER        the double shaker, push then pull, DECAY the time between: TYPE (LARGE,
//                    EGG, CABASA), PUSH/PULL (the manual's Y accent, its doppler filter)
//   11 TOM TOM       two skins of 3 modes each: DEPTH (bottom tuning and bend), INTENSITY
//   12 HAND DRUM     6 modes from 9 hand drums: DRUM (blends them), POSITION (centre > edge)
//   13 SYNTH DRUM    a sine and its pitch envelope: PITCH DECAY, PITCH DEPTH
//   14 METAL BELL    6 modes from 5 metals (COWBELL, AGOGO, RIDE BELL, TUBULAR, TRIANGLE):
//                    BELL TYPE, COUPLING (FM between the modes)
//   15 BLOOP         an oscillator and its LFO: LFO RATE (to audio), DEPTH/WAVE (up ramp,
//                    square, down ramp zones)
// VOICE: PITCH, DECAY (each model's range, as the manual's), GAIN, SHIFT + K3: ACCENT (centre
// none, right boosts, left cuts an accented hit: velocity over 0.85), as the module's four.
// MODEL layer (o1..o4): X, Y, SQUASH (1.1.1's hold at full level; the manual gives it to the
// hats, TOM and SYNTH DRUM, here every model but CLAP has it), CLAP: RESONANCE, SHIFT PRESENCE.
// FX layer (x10..x12): TYPE, FX 1, FX 2: the module's effects that act on one voice, after GAIN
// and ACCENT: OFF, DISTORT (amount, EQ), FOLD (mix, threshold), CRUSH (bits, rate), RING (depth
// and wave, speed; synced to the hit), DIVE (depth, rate; it bends the model's own pitch),
// COMPRESS (ratio, release; triggered by the hit), DJ EQ (LP < centre > HP, resonance).
// Left out: REVERB, ECHO (the track's sends do those), FLANGER, MULTITUDE, OCTAVE WARP,
// CYMBALISER (delay lines / a second bank per voice), REVERSE (samples only), SIDE CHAIN (two
// outputs), EQ BANDPASS; the sampler, the players, CV and triggers.
// Every number the manual doesn't give (frequencies, ratios, the 5 cymbal and 9 hand-drum mode
// sets, decay ranges, the FX ranges) is our own choice.
//
// Every hit runs its own envelopes to the end, the gate and the AMP page aside (as DRUM), and
// sets iv.done when silent. The note moves the pitch (60 = as set). Noise is reseeded each hit,
// so (as the manual says of SPECTRAL HAT and KICK RUMBLE) no two hits are quite the same.
// State: iv.ph[0..7] oscillator / mode phases, iv.penv[0..11] mode envelopes (SPECTRAL HAT: each
// band's detune), iv.exi[0] samples since the hit, exi[1..2] CLAP's count / next clap, exi[3]
// SNARE 909's LFSR; iv.ex[0..23] filter states (SPECTRAL HAT: 12 band-passes), ex[24..29] model
// envelopes and odds, ex[40..41] the main envelopes, ex[42..43] CRUSH, ex[44..45] the FX filter,
// ex[46] RING's phase.
#pragma once

enum {
  kFarmTechno, kFarmRumble, kFarm909, kFarm808, kFarmStudio, kFarmBreak, kFarmClap, kFarmRim,
  kFarmHat808, kFarmSpecHat, kFarmShaker, kFarmTom, kFarmHand, kFarmSynth, kFarmBell, kFarmBloop,
  kFarmPieces
};
// PITCH: Hz at note 60 (the hats: a multiplier, +/- an octave); DECAY: seconds (to -60 dB; SHAKER:
// the time between the shakes; CLAP: FarmClapTimes). The same as cmd/fmstep/inst_farm.go.
static const float kFarmPitch[kFarmPieces][2] = {
  {30, 120}, {28, 120}, {100, 400}, {90, 360}, {120, 420}, {120, 420}, {500, 3000}, {250, 1500},
  {0.5f, 2}, {0.5f, 2}, {1500, 12000}, {50, 500}, {60, 800}, {40, 1200}, {150, 2400}, {40, 2000}};
static const float kFarmDecay[kFarmPieces][2] = {
  {0.1f, 3}, {0.15f, 5}, {0.05f, 1.5f}, {0.04f, 1}, {0.08f, 2}, {0.06f, 1.5f}, {0.08f, 5}, {0.03f, 0.3f},
  {0.015f, 1.5f}, {0.02f, 2.5f}, {0.04f, 0.5f}, {0.1f, 4}, {0.08f, 3}, {0.03f, 3}, {0.08f, 8}, {0.03f, 3}};
// each model's level, so the factory sounds sit together at GAIN 0 dB
static const float kFarmLevel[kFarmPieces] = {
  0.62f, 0.8f, 0.85f, 0.9f, 0.7f, 1.1f, 1.4f, 0.75f, 1.15f, 0.9f, 1.0f, 0.85f, 0.77f, 0.85f, 1.0f, 0.75f};

// SPECTRAL HAT: 5 cymbals, 12 bands each (Hz, gain): HAT, CRASH, RIDE, CHINA, SPLASH
static const float kFarmSpecF[5][12] = {
  {3120, 3870, 4610, 5390, 6250, 7040, 7930, 8800, 9950, 11300, 12800, 14600},
  {1480, 2210, 2950, 3720, 4510, 5530, 6640, 7710, 8960, 10400, 12100, 14200},
  {820, 1360, 2470, 3110, 3890, 4630, 5410, 6420, 7560, 8870, 10300, 12000},
  {610, 960, 1340, 1790, 2280, 2900, 3580, 4430, 5350, 6480, 7800, 9300},
  {5200, 5900, 6700, 7500, 8300, 9200, 10200, 11300, 12500, 13700, 15000, 16400}};
static const float kFarmSpecG[5][12] = {
  {.5f, .6f, .7f, .8f, .9f, 1, 1, .95f, .9f, .8f, .7f, .6f},
  {.6f, .7f, .8f, .85f, .9f, .95f, 1, .95f, .9f, .8f, .7f, .6f},
  {.9f, .8f, .6f, .7f, .7f, .8f, .8f, .75f, .7f, .6f, .5f, .4f},
  {.7f, .85f, 1, 1, .95f, .9f, .85f, .8f, .7f, .6f, .5f, .4f},
  {.6f, .7f, .8f, .9f, 1, 1, 1, .9f, .85f, .8f, .7f, .6f}};
// METAL BELL: 5 metals, 6 modes: ratio, level, decay (x DECAY)
static const float kFarmBellR[5][6] = {
  {1, 1.482f, 2.0f, 2.964f, 3.52f, 4.45f}, {1, 2.76f, 5.40f, 8.93f, 13.34f, 18.64f},
  {1, 1.59f, 2.14f, 2.83f, 3.51f, 4.27f}, {1, 1.653f, 2.469f, 3.449f, 4.592f, 5.898f},
  {1, 2.01f, 3.03f, 4.27f, 5.36f, 6.71f}};
static const float kFarmBellA[5][6] = {
  {1, .85f, .3f, .3f, .18f, .12f}, {1, .45f, .25f, .12f, .06f, .03f}, {1, .7f, .6f, .5f, .4f, .35f},
  {.6f, 1, .8f, .55f, .35f, .2f}, {.5f, .6f, .7f, .8f, .7f, .6f}};
static const float kFarmBellD[5][6] = {
  {1, .8f, .5f, .45f, .3f, .25f}, {1, .6f, .4f, .3f, .2f, .15f}, {1, .9f, .8f, .7f, .6f, .5f},
  {1, .9f, .75f, .6f, .45f, .35f}, {1, 1, .95f, .9f, .85f, .8f}};
// HAND DRUM: 9 drums, 6 modes: CONGA, BONGO, DJEMBE, TABLA, DOUMBEK, TIMBALE, CAJON, UDU, FRAME;
// and each drum's decay, click and pitch drop (semitones)
static const float kFarmHandR[9][6] = {
  {1, 1.52f, 2.04f, 2.30f, 2.67f, 3.18f}, {1, 1.61f, 2.18f, 2.45f, 2.96f, 3.52f},
  {1, 1.594f, 2.136f, 2.296f, 2.653f, 2.918f}, {1, 2, 3, 4, 5, 6},
  {1, 1.65f, 2.26f, 2.71f, 3.32f, 4.05f}, {1, 1.47f, 1.98f, 2.43f, 2.97f, 3.61f},
  {1, 1.71f, 2.42f, 3.63f, 4.80f, 6.10f}, {1, 1.26f, 2.03f, 2.52f, 3.11f, 4.07f},
  {1, 1.594f, 2.136f, 2.653f, 3.156f, 3.501f}};
static const float kFarmHandK[9][3] = {
  {1, .4f, .5f}, {.7f, .6f, .8f}, {1.1f, .5f, .3f}, {1.6f, .3f, .2f}, {.9f, .7f, .2f},
  {1.4f, .8f, .1f}, {.5f, 1, 0}, {1.2f, .2f, 3}, {.8f, .5f, .4f}};
static const float kFarmHandC[6] = {1, .25f, .15f, .6f, .1f, .3f};   // struck at the centre
static const float kFarmHandE[6] = {.5f, .9f, .8f, .3f, .7f, .5f};   // at the edge
static const float kFarmHandD[6] = {1, .7f, .55f, .6f, .45f, .4f};

static uint32_t g_farm_hits = 0;  // reseeds the noise each hit

static inline float FarmMap(float v, float lo, float hi) { return lo * powf(hi / lo, Clamp01(v)); }
static inline float FarmK(float t60) { return expf(-6.9078f / (std::max(t60, 1e-4f) * kSR)); }  // a sample's decay
// CLAP's DECAY: the tail first, then the claps themselves and their spread (the stadium)
static inline void FarmClapTimes(float d, float& tail, float& clap, float& spread) {
  d = Clamp01(d);
  if (d < 0.5f) { tail = 0.08f * powf(15.0f, d * 2); clap = 0.035f; spread = 1; }
  else { float u = (d - 0.5f) * 2; tail = 1.2f * powf(5.0f / 1.2f, u); clap = 0.035f * (1 + 5 * u); spread = 1 + 5 * u * u; }
}

// a zero-delay state-variable filter (stable at any frequency): coefficients, one sample
struct FarmSvf { float a1, a2, a3, k; };
static inline FarmSvf FarmSvfSet(float hz, float q) {
  float g = tanf(3.14159265f * std::max(10.0f, std::min(hz, 0.45f * kSR)) / kSR), k = 1.0f / q;
  float a1 = 1.0f / (1 + g * (g + k));
  return {a1, g * a1, g * g * a1, k};
}
static inline float FarmSvfRun(const FarmSvf& c, float x, float& s1, float& s2, float* lp = nullptr) {
  float v3 = x - s2, v1 = c.a1 * s1 + c.a2 * v3, v2 = s2 + c.a2 * s1 + c.a3 * v3;
  s1 = 2 * v1 - s1; s2 = 2 * v2 - s2;
  if (lp) *lp = v2;
  return v1;  // band-pass (peak 1/k)
}

static void FARMNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (!restart) return;
  for (float& e : iv.ex) e = 0;
  for (int& e : iv.exi) e = 0;
  for (int i = 0; i < 16; ++i) { iv.ph[i] = 0; iv.penv[i] = 1; }
  iv.rng ^= (++g_farm_hits) * 0x9E3779B1u;
  if (!iv.rng) iv.rng = 1;
  iv.done = false;
}

static void FARMRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel; (void)l0; (void)lvl; (void)gate;
  if (iv.done) { for (int i = 0; i < n; ++i) out[i] = 0; return; }
  const float dt = 1.0f / kSR;
  const int piece = std::max(0, std::min(kFarmPieces - 1, (int)lrintf(Clamp01(P.x[3][3]) * (kFarmPieces - 1))));
  const float* v = P.v;
  const float* L = P.x[0];
  const float* F = P.x[1];
  const int s0 = iv.exi[0];
  const float t0 = s0 * dt;
  const bool first = s0 == 0;
  float* ex = iv.ex;
  // FX (DIVE bends the model's own pitch)
  const int fx = std::max(0, std::min(7, (int)lrintf(Clamp01(F[0]) * 7)));
  const float f1 = Clamp01(F[1]), f2 = Clamp01(F[2]);
  float dive = fx == 5 ? -36.0f * f1 * (1 - expf(-t0 / FarmMap(f2, 0.02f, 2.0f))) : 0.0f;
  const float semis = (float)note - 60.0f + P.pitch_c * 0.01f + dive;
  const float tr = exp2f(semis / 12.0f);
  const float pv = FarmMap(v[0], kFarmPitch[piece][0], kFarmPitch[piece][1]);
  const float T60 = FarmMap(v[1], kFarmDecay[piece][0], kFarmDecay[piece][1]);
  const float X = Clamp01(L[0]), Y = Clamp01(L[1]), Z = Clamp01(L[2]), W = Clamp01(L[3]);
  const float hold = piece == kFarmClap ? 0.0f : Z * Z * std::min(0.3f, 0.5f * T60);  // SQUASH
  const float nyq = 0.45f * kSR;
  float live = 0;        // the loudest envelope at the block's end
  bool can_end = true;   // (SHAKER, CLAP: not before the last shake / clap)
  auto noise = [&]() { return iv.Rnd() * 2 - 1; };

  switch (piece) {
  case kFarmTechno: {  // ------------------------------------------- KICK TECHNO
    // PUNCH: the pitch drops from up to 3 octaves; DRIVE: shaping that follows the envelope
    float& e = ex[40]; float& ep = ex[41];
    if (first) { e = 1; ep = 1; }
    const float kd = FarmK(T60), kp = expf(-dt / 0.009f), f0 = pv * tr, punch = X * 36.0f, g0 = 1 + 14 * Y * Y;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float f = f0 * exp2f(punch * ep * (1.0f / 12));
      iv.ph[0] += std::min(f, nyq) * dt; iv.ph[0] -= floorf(iv.ph[0]);
      float s = Sin1(iv.ph[0]);
      float g = 1 + (g0 - 1) * e;
      float y = FastTanh(g * s * e) / FastTanh(g);
      // the click: a short pulse and a breath of noise
      float c = (t < 0.0012f ? 0.5f : 0.0f) + noise() * std::max(0.0f, 1 - t / 0.004f) * 0.3f;
      ex[2] += 0.45f * (c - ex[2]);
      out[i] = y + ex[2] * (0.4f + 0.6f * X);
      ep *= kp;
      if (t >= hold) e *= kd;
    }
    live = e;
    break;
  }
  case kFarmRumble: {  // ------------------------------------------- KICK RUMBLE
    // NOISE: low noise modulates the pitch; DRIVE: tanh, normalised, so it swells as it decays
    float& e = ex[40]; float& ep = ex[41];
    if (first) { e = 1; ep = 1; }
    const float kd = FarmK(T60), kp = expf(-dt / 0.03f), f0 = pv * tr, g0 = 1 + 40 * Y * Y;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      ex[0] += 0.02f * (noise() - ex[0]);
      ex[1] += 0.02f * (ex[0] - ex[1]);
      float f = f0 * exp2f(18.0f * ep * (1.0f / 12)) * (1 + X * 14.0f * ex[1]);
      iv.ph[0] += std::max(0.0f, std::min(f, nyq)) * dt; iv.ph[0] -= floorf(iv.ph[0]);
      float s = Sin1(iv.ph[0]);
      float g = 1 + (g0 - 1) * (0.3f + 0.7f * e);
      out[i] = FastTanh(g * s * e) / FastTanh(g);
      ep *= kp;
      if (t >= hold) e *= kd;
    }
    live = e * g0;
    break;
  }
  case kFarm909: {  // ---------------------------------------------- SNARE 909
    // TONE: the second shell mode climbs and comes up, past 60 % the first modulates it;
    // NOISE: drum > 8-bit digital noise. DECAY: the noise, and below 40 % the shell's damping.
    float& en = ex[40];
    if (first) { en = 1; iv.penv[0] = iv.penv[1] = 1; iv.exi[3] = 0x5A3C; iv.ph[0] = iv.ph[1] = 0.25f; }
    const float st60 = v[1] < 0.4f ? 0.08f + 0.25f * (v[1] / 0.4f) : 0.33f;
    const float k1 = FarmK(st60), k2 = FarmK(st60 * 0.7f), kn = FarmK(T60);
    const float xr = std::min(X, 0.6f) / 0.6f, r2 = 1.6f + 0.7f * xr, a2 = 0.35f + 0.5f * xr;
    const float xm = X > 0.6f ? (X - 0.6f) / 0.4f * 1.5f : 0.0f;
    const float bend = 1 + 0.12f * expf(-t0 / 0.018f), f1h = pv * tr * bend;
    const FarmSvf hp = FarmSvfSet(2000.0f * sqrtf(tr), 0.7f);
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      iv.ph[0] += std::min(f1h, nyq) * dt; iv.ph[0] -= floorf(iv.ph[0]);
      iv.ph[1] += std::min(f1h * r2, nyq) * dt; iv.ph[1] -= floorf(iv.ph[1]);
      float o1 = Sin1(iv.ph[0]) * iv.penv[0];
      float o2 = Sin1(iv.ph[1] + xm * o1) * iv.penv[1] * a2;
      // the 909's noise: a shift register, read 8 bits at a time
      uint32_t r = (uint32_t)iv.exi[3];
      r = (r >> 1) ^ (-(int32_t)(r & 1u) & 0xB400u);
      iv.exi[3] = (int)r;
      float nz = (float)(r & 255u) * (1.0f / 127.5f) - 1;
      float lpn;
      float bp = FarmSvfRun(hp, nz, ex[0], ex[1], &lpn);
      float hn = nz - hp.k * bp - lpn;
      ex[2] += 0.6f * (hn - ex[2]);
      out[i] = (o1 + o2) * 0.6f * (1 - 0.45f * Y) + ex[2] * en * Y * 0.9f;
      if (t >= hold) { iv.penv[0] *= k1; iv.penv[1] *= k2; en *= kn; }
    }
    live = std::max(iv.penv[0], en * Y);
    break;
  }
  case kFarm808: {  // ---------------------------------------------- SNARE 808
    // TONE: the lower > the upper shell; NOISE: shells > white noise; DECAY: the noise
    float& en = ex[40];
    if (first) { en = 1; iv.ph[0] = iv.ph[1] = 0.25f; }
    const float k1 = FarmK(0.22f), k2 = FarmK(0.16f), kn = FarmK(T60);
    const float fa = pv * tr, fb = fa * 1.83f;
    const FarmSvf hp = FarmSvfSet(1200.0f * pv / 180.0f * tr, 0.7f);
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      iv.ph[0] += std::min(fa, nyq) * dt; iv.ph[0] -= floorf(iv.ph[0]);
      iv.ph[1] += std::min(fb, nyq) * dt; iv.ph[1] -= floorf(iv.ph[1]);
      float sh = Sin1(iv.ph[0]) * iv.penv[0] * (1 - X) + Sin1(iv.ph[1]) * iv.penv[1] * X;
      float w = noise(), lpn;
      float bp = FarmSvfRun(hp, w, ex[0], ex[1], &lpn);
      float hn = w - hp.k * bp - lpn;
      out[i] = sh * 0.75f * (1 - 0.6f * Y) + hn * en * Y * 0.7f;
      if (t >= hold) { iv.penv[0] *= k1; iv.penv[1] *= k2; en *= kn; }
    }
    live = std::max(iv.penv[0], en * Y);
    break;
  }
  case kFarmStudio: {  // ------------------------------------------- STUDIO SNARE
    // 6 shell partials; MORPH: soft > medium > hard (more upper partials, a pitch bump, more
    // stick); SNARE: noise with a squashed (compressed) envelope: it holds, then falls
    static const float kR[6] = {1, 1.78f, 2.22f, 2.59f, 3.19f, 3.73f};
    static const float kA[3][6] = {{1, .35f, .2f, .1f, .05f, .03f}, {1, .6f, .45f, .3f, .2f, .12f}, {.9f, .8f, .7f, .55f, .4f, .3f}};
    static const float kD[6] = {1, .7f, .6f, .5f, .4f, .35f};
    static const float kBump[3] = {0, 0.5f, 1.5f}, kStick[3] = {.3f, .6f, 1};
    float& rn = ex[40];
    if (first) rn = 2.5f;
    int a = X < 0.5f ? 0 : 1; float fr = X * 2 - a;
    float amp[6], dph[6], kd[6];
    const float bump = exp2f((kBump[a] + (kBump[a + 1] - kBump[a]) * fr) * expf(-t0 / 0.015f) / 12.0f);
    const float stick = kStick[a] + (kStick[a + 1] - kStick[a]) * fr;
    for (int k = 0; k < 6; ++k) {
      float f = pv * tr * bump * kR[k];
      amp[k] = f < nyq ? kA[a][k] + (kA[a + 1][k] - kA[a][k]) * fr : 0;
      dph[k] = std::min(f, nyq) * dt;
      kd[k] = FarmK(T60 * kD[k]);
    }
    const float kn = FarmK(T60 * 0.8f);
    const FarmSvf bp = FarmSvfSet(3500.0f * sqrtf(tr), 0.6f), hp = FarmSvfSet(1200.0f, 0.7f);
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float d = 0;
      for (int k = 0; k < 6; ++k) {
        iv.ph[k] += dph[k]; iv.ph[k] -= floorf(iv.ph[k]);
        d += amp[k] * iv.penv[k] * Sin1(iv.ph[k]);
      }
      float w = noise(), lpn;
      float b = FarmSvfRun(bp, w, ex[0], ex[1]) * bp.k;
      float hb = FarmSvfRun(hp, w, ex[2], ex[3], &lpn);
      float hn = w - hp.k * hb - lpn;
      float en = std::min(1.0f, rn);
      float atk = t < 0.004f ? w * (1 - t / 0.004f) * stick : 0.0f;
      out[i] = d * 0.32f + Y * (0.7f * b + 0.4f * hn) * en * 0.8f + atk * 0.4f;
      if (t >= hold) { for (int k = 0; k < 6; ++k) iv.penv[k] *= kd[k]; rn *= kn; }
    }
    live = std::max(iv.penv[0], std::min(1.0f, rn) * Y);
    break;
  }
  case kFarmBreak: {  // -------------------------------------------- BREAK SNARE
    // the membrane's first 8 modes (Bessel ratios). INTENSITY: struck harder (more drive, the
    // tension rises at the peak) and further out (the upper modes); SNARE: drum > wires.
    // The vinyl: a gentle top cut, low cut and saturation.
    static const float kR[8] = {1, 1.594f, 2.136f, 2.296f, 2.653f, 2.918f, 3.156f, 3.501f};
    static const float kC[8] = {1, .2f, .1f, .55f, .1f, .08f, .3f, .05f};
    static const float kE[8] = {.7f, .8f, .7f, .4f, .6f, .5f, .35f, .4f};
    static const float kD[8] = {1, .8f, .7f, .75f, .6f, .55f, .5f, .45f};
    float& en = ex[40];
    if (first) en = 1;
    const float tens = 1 + 0.06f * X * expf(-t0 / 0.02f);
    float amp[8], dph[8], kd[8];
    for (int k = 0; k < 8; ++k) {
      float f = pv * tr * tens * kR[k];
      amp[k] = f < nyq ? kC[k] + (kE[k] - kC[k]) * X : 0;
      dph[k] = std::min(f, nyq) * dt;
      kd[k] = FarmK(T60 * kD[k]);
    }
    const float kn = FarmK(T60 * 0.9f), drive = 1 + 2.5f * X;
    const FarmSvf bp = FarmSvfSet(4200.0f * sqrtf(tr), 0.7f);
    const float lpa = 1 - expf(-6.2831853f * 8000.0f * dt), hpa = 1 - expf(-6.2831853f * 50.0f * dt);
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float d = 0;
      for (int k = 0; k < 8; ++k) {
        iv.ph[k] += dph[k]; iv.ph[k] -= floorf(iv.ph[k]);
        d += amp[k] * iv.penv[k] * Sin1(iv.ph[k]);
      }
      d = FastTanh(d * 0.4f * drive) / FastTanh(drive * 0.6f);
      float s = FarmSvfRun(bp, noise(), ex[0], ex[1]) * bp.k * en;
      float y = d * (1 - 0.6f * Y) + s * Y * 1.3f;
      ex[2] += lpa * (y - ex[2]);                        // the vinyl
      ex[3] += hpa * (ex[2] - ex[3]);
      out[i] = FastTanh(1.3f * (ex[2] - ex[3])) * 0.85f;
      if (t >= hold) { for (int k = 0; k < 8; ++k) iv.penv[k] *= kd[k]; en *= kn; }
    }
    live = std::max(iv.penv[0], en * Y);
    break;
  }
  case kFarmClap: {  // --------------------------------------------- SUPER CLAP
    // QUANTITY claps (4 is the 909's), ~10 ms apart, each a burst of band-passed noise, then
    // the tail. RANDOM: their timing and each one's filter; RESONANCE: the filter's Q;
    // PRESENCE: a brighter transient. DECAY: FarmClapTimes.
    const int nc = 1 + (int)lrintf(X * 11);
    float tail, clapT, spread;
    FarmClapTimes(v[1], tail, clapT, spread);
    const float q = 0.8f + Z * Z * 14, kc = FarmK(clapT), kt = FarmK(tail), qn = sqrtf(q) * 0.9f;
    if (first) { ex[3] = 1; iv.exi[1] = 0; iv.exi[2] = 0; }
    FarmSvf c = FarmSvfSet(pv * tr * ex[3], q);
    for (int i = 0; i < n; ++i) {
      int s = s0 + i;
      if (iv.exi[1] < nc && s >= iv.exi[2]) {  // the next clap
        ex[0] = 1;
        ex[6] = 1 - Y * 0.5f * iv.Rnd();
        ex[3] = exp2f(Y * (iv.Rnd() - 0.5f) * 1.2f);
        c = FarmSvfSet(pv * tr * ex[3], q);
        float sp = 0.0105f * spread * (1 + Y * (iv.Rnd() * 2 - 1) * 0.8f);
        iv.exi[2] = s + (int)(std::max(0.002f, sp) * kSR);
        if (++iv.exi[1] == nc) ex[4] = 1;  // the tail starts at the last
      }
      float w = noise();
      float b = FarmSvfRun(c, w, ex[1], ex[2]) * c.k * qn;
      ex[5] += 0.3f * (w - ex[5]);
      out[i] = b * (ex[0] * ex[6] + 0.45f * ex[4]) + W * (w - ex[5]) * ex[0] * 0.7f;
      ex[0] *= kc; ex[4] *= kt;
    }
    live = std::max(ex[0], ex[4]);
    can_end = iv.exi[1] >= nc;
    break;
  }
  case kFarmRim: {  // ---------------------------------------------- RIM SHOT
    // a resonant pair (1 : 3.66); TONE: three more modes; CLICK: the stick, longer and darker
    // to the right; DECAY stretches it, and past 70 % a noise tail comes in
    static const float kR[5] = {1, 3.66f, 2.31f, 5.12f, 6.73f}, kD[5] = {1, .7f, .6f, .5f, .4f};
    const float kA[5] = {1, .6f, X * .7f, X * .5f, X * .35f};
    float& et = ex[41];
    if (first) { et = 1; for (int k = 0; k < 5; ++k) iv.ph[k] = 0.25f; }
    float amp[5], dph[5], kd[5];
    for (int k = 0; k < 5; ++k) {
      float f = pv * tr * kR[k];
      amp[k] = f < nyq ? kA[k] : 0; dph[k] = std::min(f, nyq) * dt; kd[k] = FarmK(T60 * kD[k]);
    }
    const float cl = 0.0002f * powf(20.0f, Y), cla = 1 - expf(-6.2831853f * 14000.0f * powf(0.15f, Y) * dt);
    const float ta = v[1] > 0.7f ? (v[1] - 0.7f) / 0.3f : 0.0f, kt = FarmK(0.1f + ta * 0.8f);
    const FarmSvf bp = FarmSvfSet(pv * tr * 3, 1.5f);
    float ce = 0;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float m = 0;
      for (int k = 0; k < 5; ++k) {
        iv.ph[k] += dph[k]; iv.ph[k] -= floorf(iv.ph[k]);
        m += amp[k] * iv.penv[k] * Sin1(iv.ph[k]);
      }
      float w = noise();
      ce = t < cl ? 1 - t / cl : 0.0f;
      ex[2] += cla * (w - ex[2]);
      float tail = ta > 0 ? FarmSvfRun(bp, w, ex[0], ex[1]) * bp.k * et * ta * 0.5f : 0.0f;
      out[i] = FastTanh(1.6f * m) * 0.7f + ex[2] * ce * 1.4f + tail;
      if (t >= hold) { for (int k = 0; k < 5; ++k) iv.penv[k] *= kd[k]; et *= kt; }
    }
    live = std::max(std::max(iv.penv[0], iv.penv[1]), std::max(et * ta, ce));
    break;
  }
  case kFarmHat808: {  // ------------------------------------------- HAT 808
    // the 808's six square oscillators; PITCH moves four, the cowbell pair (540, 800) only a
    // semitone (its trimmer). FILTER: the band-pass; near 0 the four fade, leaving the cowbell
    // pair. NOISE: the oscillators > white noise.
    static const float kF[6] = {205.3f, 304.4f, 369.6f, 522.7f, 540.0f, 800.0f};
    float& e = ex[40];
    if (first) e = 1;
    float dph[6];
    for (int k = 0; k < 6; ++k) dph[k] = std::min(kF[k] * (k < 4 ? pv : powf(pv, 0.08f)) * tr, nyq) * dt;
    const float g4 = Clamp01(X / 0.15f), fc = 1500.0f * powf(8.0f, X) * tr;
    const FarmSvf bp = FarmSvfSet(fc, 1.4f), hp = FarmSvfSet(fc * 0.6f, 0.7f);
    const float kd = FarmK(T60);
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float sq = 0;
      for (int k = 0; k < 6; ++k) {
        iv.ph[k] += dph[k]; if (iv.ph[k] >= 1) iv.ph[k] -= 1;
        sq += ShapePulse(iv.ph[k], dph[k], 0.5f) * (k < 4 ? g4 : 1.0f);
      }
      sq *= 0.22f;
      float x = sq + (noise() * 0.8f - sq) * Y;
      float b = FarmSvfRun(bp, x, ex[0], ex[1]) * bp.k, lp;
      float hb = FarmSvfRun(hp, b, ex[2], ex[3], &lp);
      out[i] = (b - hp.k * hb - lp) * e * 2.2f;
      if (t >= hold) e *= kd;
    }
    live = e;
    break;
  }
  case kFarmSpecHat: {  // ------------------------------------------ SPECTRAL HAT
    // white noise through 12 band-passes. CHARACTER: between the 5 cymbals; RESONANCE: their Q
    // (ringing, less noise); DECAY: the length, the upper bands going first. Each band a hair
    // off each hit.
    float& elo = ex[40]; float& ehi = ex[41];
    if (first) { elo = ehi = 1; for (int k = 0; k < 12; ++k) iv.penv[k] = 1 + (iv.Rnd() - 0.5f) * 0.04f; }
    const float xf = X * 4; const int a = std::min(3, (int)xf); const float fr = xf - a;
    const float q = 1.5f + Y * Y * 60, comp = 0.3f * powf(q / 1.5f, 0.45f);
    FarmSvf c[12]; float g[12];
    for (int k = 0; k < 12; ++k) {
      float f = (kFarmSpecF[a][k] + (kFarmSpecF[a + 1][k] - kFarmSpecF[a][k]) * fr) * pv * tr * iv.penv[k];
      g[k] = f < nyq ? (kFarmSpecG[a][k] + (kFarmSpecG[a + 1][k] - kFarmSpecG[a][k]) * fr) : 0.0f;
      c[k] = FarmSvfSet(f, q);
    }
    const float klo = FarmK(T60), khi = FarmK(T60 * 0.45f), raw = (1 - Y) * 0.25f;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float w = noise(), slo = 0, shi = 0;
      for (int k = 0; k < 6; ++k) slo += FarmSvfRun(c[k], w, ex[2 * k], ex[2 * k + 1]) * c[k].k * g[k];
      for (int k = 6; k < 12; ++k) shi += FarmSvfRun(c[k], w, ex[2 * k], ex[2 * k + 1]) * c[k].k * g[k];
      out[i] = (slo * elo + (shi + raw * w) * ehi) * comp;
      if (t >= hold) { elo *= klo; ehi *= khi; }
    }
    live = elo;
    break;
  }
  case kFarmShaker: {  // ------------------------------------------- DOUBLE SHAKER
    // a push, then a pull DECAY later. TYPE: LARGE (sparse beads, by the envelope) > EGG (fine,
    // snappier) > CABASA (noise through its ridges). PUSH/PULL: left lowers the push's filter,
    // right the pull's (the doppler of the swing).
    const float gap = T60, len = gap * 0.9f, atk = len * 0.3f;
    const bool pull = t0 >= gap;
    const float ts0 = pull ? t0 - gap : t0;
    const float dop = (Y - 0.5f) * 2, fc = pv * tr * (pull ? exp2f(-std::max(0.0f, dop)) : exp2f(std::min(0.0f, dop)));
    const float wl = std::max(0.0f, 1 - 2 * X), we = 1 - fabsf(2 * X - 1), wc = std::max(0.0f, 2 * X - 1);
    const FarmSvf cl = FarmSvfSet(fc * 0.8f, 3), ce = FarmSvfSet(fc * 1.3f, 0.9f), chp = FarmSvfSet(fc * 1.6f, 0.7f);
    const float kd = expf(-5.76f / (std::max(len - atk, 0.005f) * kSR));  // -50 dB by the shake's end
    float& e = ex[40];
    for (int i = 0; i < n; ++i) {
      float ts = ts0 + i * dt;
      if (!pull && t0 + i * dt >= gap) ts = t0 + i * dt - gap;  // the pull starts inside this block
      if (ts < atk) e = std::max(e, ts / atk);
      else if (ts >= atk + hold) e *= kd;
      float w = noise(), y = 0;
      if (wl > 0) {
        float imp = iv.Rnd() < 0.03f + 0.3f * e ? noise() * 2.5f : 0.0f;
        y += wl * FarmSvfRun(cl, imp, ex[0], ex[1]) * cl.k * 1.2f * e;
      }
      if (we > 0) y += we * FarmSvfRun(ce, w, ex[2], ex[3]) * ce.k * e * e * 1.1f;
      if (wc > 0) {
        iv.ph[0] += std::min(260.0f * tr, nyq) * dt; iv.ph[0] -= floorf(iv.ph[0]);
        float r = 1 - iv.ph[0]; r *= r; r *= r;
        float lp, b = FarmSvfRun(chp, w * r, ex[4], ex[5], &lp);
        y += wc * (w * r - chp.k * b - lp) * e * 1.6f;
      }
      out[i] = y;
    }
    live = e;
    can_end = t0 >= gap + atk;
    break;
  }
  case kFarmTom: {  // ---------------------------------------------- TOM TOM
    // two skins, 3 modes each. DEPTH: the bottom skin tuned up to a fifth from the top, and a
    // deeper bend; INTENSITY: the top skin louder, the stick harder
    static const float kR[3] = {1, 1.59f, 2.14f}, kD[3] = {1, .6f, .4f};
    static const float kT[3] = {1, .35f, .18f}, kB[3] = {.7f, .2f, .08f};
    const float bend = X * 12 * expf(-t0 / 0.06f), ft = pv * tr * exp2f(bend / 12), fb = pv * tr * (1 + 0.5f * X) * exp2f(bend / 24);
    const float top = 0.4f + 0.6f * Y;
    float amp[6], dph[6], kd[6];
    for (int k = 0; k < 3; ++k) {
      float a = ft * kR[k], b = fb * kR[k];
      amp[k] = a < nyq ? kT[k] * top : 0; dph[k] = std::min(a, nyq) * dt; kd[k] = FarmK(T60 * kD[k]);
      amp[k + 3] = b < nyq ? kB[k] : 0; dph[k + 3] = std::min(b, nyq) * dt; kd[k + 3] = FarmK(T60 * 1.2f * kD[k]);
    }
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float d = 0;
      for (int k = 0; k < 6; ++k) {
        iv.ph[k] += dph[k]; iv.ph[k] -= floorf(iv.ph[k]);
        d += amp[k] * iv.penv[k] * Sin1(iv.ph[k]);
      }
      float c = t < 0.0015f ? noise() * (1 - t / 0.0015f) * Y : 0.0f;
      ex[2] += 0.5f * (c - ex[2]);
      out[i] = d * 0.5f + ex[2] * 0.8f;
      if (t >= hold) for (int k = 0; k < 6; ++k) iv.penv[k] *= kd[k];
    }
    live = std::max(iv.penv[0] * top, iv.penv[3]);
    break;
  }
  case kFarmHand: {  // --------------------------------------------- HAND DRUM
    // 6 modes blended across 9 drums (DRUM); POSITION: centre (the low, round modes) > edge
    // (the slap: the upper modes, a brighter, shorter hit)
    const float xf = X * 8; const int a = std::min(7, (int)xf); const float fr = xf - a;
    auto lk = [&](int j) { return kFarmHandK[a][j] + (kFarmHandK[a + 1][j] - kFarmHandK[a][j]) * fr; };
    const float gdec = lk(0), click = lk(1), drop = lk(2);
    const float f0 = pv * tr * exp2f(drop * expf(-t0 / 0.03f) / 12);
    float amp[6], dph[6], kd[6];
    for (int k = 0; k < 6; ++k) {
      float r = kFarmHandR[a][k] + (kFarmHandR[a + 1][k] - kFarmHandR[a][k]) * fr, f = f0 * r;
      amp[k] = f < nyq ? kFarmHandC[k] + (kFarmHandE[k] - kFarmHandC[k]) * Y : 0;
      dph[k] = std::min(f, nyq) * dt;
      kd[k] = FarmK(T60 * gdec * (1 - 0.4f * Y) * (a == 3 && fr < 0.5f ? 1.0f : kFarmHandD[k]));
    }
    const float cl = 0.0015f - 0.0007f * Y, cla = 0.15f + 0.6f * Y;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float d = 0;
      for (int k = 0; k < 6; ++k) {
        iv.ph[k] += dph[k]; iv.ph[k] -= floorf(iv.ph[k]);
        d += amp[k] * iv.penv[k] * Sin1(iv.ph[k]);
      }
      float c = t < cl ? noise() * (1 - t / cl) : 0.0f;
      ex[2] += cla * (c - ex[2]);
      out[i] = d * 0.45f + ex[2] * click * (0.3f + 0.7f * Y);
      if (t >= hold) for (int k = 0; k < 6; ++k) iv.penv[k] *= kd[k];
    }
    live = std::max(iv.penv[0], iv.penv[1]);
    break;
  }
  case kFarmSynth: {  // -------------------------------------------- SYNTH DRUM
    // a sine and its pitch envelope: PITCH DECAY (2 ms - 1.5 s), PITCH DEPTH (up to 5 octaves)
    float& e = ex[40]; float& ep = ex[41];
    if (first) { e = 1; ep = 1; }
    const float kd = FarmK(T60), kp = expf(-dt / (0.002f * powf(750.0f, X))), depth = Y * Y * 60, f0 = pv * tr;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      float f = f0 * exp2f(depth * ep * (1.0f / 12));
      iv.ph[0] += std::min(f, nyq) * dt; iv.ph[0] -= floorf(iv.ph[0]);
      out[i] = Sin1(iv.ph[0]) * e;
      ep *= kp;
      if (t >= hold) e *= kd;
    }
    live = e;
    break;
  }
  case kFarmBell: {  // --------------------------------------------- METAL BELL
    // 6 modes. BELL TYPE: COWBELL > AGOGO > RIDE BELL > TUBULAR > TRIANGLE; COUPLING: the first
    // mode frequency-modulates the others (more inharmonic)
    const float xf = X * 4; const int a = std::min(3, (int)xf); const float fr = xf - a;
    float amp[6], dph[6], kd[6];
    for (int k = 0; k < 6; ++k) {
      float r = kFarmBellR[a][k] * powf(kFarmBellR[a + 1][k] / kFarmBellR[a][k], fr), f = pv * tr * r;
      amp[k] = f < nyq ? kFarmBellA[a][k] + (kFarmBellA[a + 1][k] - kFarmBellA[a][k]) * fr : 0;
      dph[k] = std::min(f, nyq) * dt;
      kd[k] = FarmK(T60 * (kFarmBellD[a][k] + (kFarmBellD[a + 1][k] - kFarmBellD[a][k]) * fr));
    }
    const float ix = Y * Y * 2.5f;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      for (int k = 0; k < 6; ++k) { iv.ph[k] += dph[k]; iv.ph[k] -= floorf(iv.ph[k]); }
      float m0 = Sin1(iv.ph[0]) * iv.penv[0];
      float y = amp[0] * m0;
      for (int k = 1; k < 6; ++k) y += amp[k] * iv.penv[k] * Sin1(iv.ph[k] + ix * m0);
      float c = t < 0.0015f ? noise() * (1 - t / 0.0015f) : 0.0f;
      ex[2] += 0.7f * (c - ex[2]);
      out[i] = y * 0.3f + (c - ex[2]) * 0.4f;
      if (t >= hold) for (int k = 0; k < 6; ++k) iv.penv[k] *= kd[k];
    }
    live = 0;
    for (int k = 0; k < 6; ++k) live = std::max(live, iv.penv[k] * amp[k]);
    break;
  }
  case kFarmBloop: {  // -------------------------------------------- BLOOP
    // an oscillator, its pitch moved by an LFO (from the hit): LFO RATE 0.5 Hz - 2 kHz;
    // DEPTH/WAVE: three zones, UP RAMP, SQUARE, DOWN RAMP, the depth (to 2 octaves) rising in each
    float& e = ex[40]; float& ea = ex[41];
    if (first) { e = 1; ea = 0; }
    const float kd = FarmK(T60), lr = 0.5f * powf(4000.0f, X), f0 = pv * tr;
    const float z = Y * 2.999f; const int zone = (int)z; const float depth = (z - zone) * 24;
    for (int i = 0; i < n; ++i) {
      float t = t0 + i * dt;
      iv.ph[1] += std::min(lr, nyq) * dt; iv.ph[1] -= floorf(iv.ph[1]);
      float p = iv.ph[1];
      float lfo = zone == 0 ? 2 * p - 1 : zone == 1 ? (p < 0.5f ? 1.0f : -1.0f) : 1 - 2 * p;
      float f = f0 * exp2f(depth * lfo * (1.0f / 12));
      iv.ph[0] += std::min(f, nyq) * dt; iv.ph[0] -= floorf(iv.ph[0]);
      ea = std::min(1.0f, ea + 1.0f / (0.001f * kSR));
      out[i] = (Sin1(iv.ph[0]) + 0.12f * Sin1(2 * iv.ph[0])) * e * ea;
      if (t >= hold) e *= kd;
    }
    live = e;
    break;
  }
  }

  // SQUASH's saturation, GAIN, ACCENT, then the FX
  const float sat = piece == kFarmClap ? 0.0f : Z * 0.5f;
  const float acc = iv.accent ? exp2f((Clamp01(v[3]) - 0.5f) * 4) : 1.0f;  // +/- 12 dB
  const float gain = 2 * Clamp01(v[2]) * Clamp01(v[2]) * acc * kFarmLevel[piece];
  FarmSvf fc{};
  float fxa = 0, fxb = 0;
  switch (fx) {
    case 1: fc = FarmSvfSet(200.0f * powf(25.0f, f2), 2); fxa = 1 + 60 * f1 * f1; break;      // DISTORT: gain, the EQ
    case 2: fxa = 1 - 0.95f * f2; break;                                                      // FOLD: the threshold
    case 3: fxa = exp2f(1 + 14 * f1); fxb = 1000.0f * powf(48.0f, f2) * dt; break;           // CRUSH: steps, rate
    case 4: fxa = fabsf(f1 - 0.5f) * 2; fxb = powf(4000.0f, f2) * dt; break;                 // RING: depth, speed
    case 6: fxa = 0.97f * f1; fxb = FarmK(FarmMap(f2, 0.005f, 1.0f)); break;                  // COMPRESS
    case 7: {                                                                                 // DJ EQ
      float c = f1 - 0.5f;
      fxa = fabsf(c) < 0.02f ? 0.0f : (c < 0 ? -1.0f : 1.0f);
      float hz = c < 0 ? 20000.0f * powf(200.0f, c * 2) : 20.0f * powf(400.0f, c * 2);
      const float q = 0.7f + 7.3f * f2 * f2;
      fc = FarmSvfSet(hz, q);
      fxb = 1 / (1 + 0.25f * (q - 0.7f));  // the resonance not much louder
      break;
    }
  }
  if (first && fx == 6) ex[44] = 1;  // COMPRESS: the cut starts at the hit
  for (int i = 0; i < n; ++i) {
    float y = out[i];
    if (sat > 0) y += sat * (FastTanh(1.5f * y) - y);
    y *= gain;
    switch (fx) {
      case 1: { float b = FarmSvfRun(fc, y, ex[44], ex[45]) * fc.k; y = std::max(-1.0f, std::min(1.0f, (y + 1.5f * b) * fxa)) * 0.7f; break; }
      case 2: { float u = y / fxa, q = (u + 1) * 0.25f; float fo = 1 - 4 * fabsf(q - floorf(q) - 0.5f);
                y += f1 * (fo * sqrtf(fxa) - y); break; }
      case 3: {
        ex[43] += fxb;
        if (ex[43] >= 1 || (first && i == 0)) { ex[43] -= floorf(ex[43]); ex[42] = y; }
        y = roundf(ex[42] * fxa) / fxa;
        break;
      }
      case 4: {
        float p = ex[46];
        float m = f1 < 0.5f ? (p < 0.5f ? 1.0f : -1.0f) : 1 - 2 * p;
        ex[46] += fxb; ex[46] -= floorf(ex[46]);
        y *= 1 - fxa + fxa * m;
        break;
      }
      case 6: y *= 1 - fxa * ex[44]; ex[44] *= fxb; break;
      case 7: if (fxa != 0) { float lp, b = FarmSvfRun(fc, y, ex[44], ex[45], &lp); y = (fxa < 0 ? lp : y - fc.k * b - lp) * fxb; } break;
    }
    out[i] = y;
  }

  iv.exi[0] = s0 + n;
  const float tn = (s0 + n) * dt;
  if ((can_end && tn > hold + 0.003f && live < 1e-4f) || tn > 20.0f) iv.done = true;
}
