// FM-STEP 0.18.5: BFRG, engine 46 (kind 22), a drum machine after the Erica Synths x Richie Hawtin
// Bullfrog Drums (Instruments/DRUMS_MANUAL_web_May26.pdf). Written from scratch from the manual's
// descriptions; no firmware, code or samples of the original are used. Percussive, like DRUM
// (InstPerc): every hit runs its own envelope to the end (the gate and the AMP page don't shape it)
// and sets iv.done when it has finished.
//
// The Bullfrog's seven voices are sample players (p4: "7 sample-based drum voices"), and its
// factory samples come in folders: A kick, B snare, C toms and low percussion, D claps and noisy
// percussion, E various sounds, F hi-hats, G cymbals (p5). We have no samples: each piece here is
// a SYNTHESISED STAND-IN for one folder, written as a "virtual sample": a sound fixed in time (its
// envelopes and oscillator phases are functions of the sample position ts, in seconds), so it can
// be played the way the Bullfrog plays a sample: from a START point, at a speed, forwards or in
// REVERSE, LOOPED. The piece (x33 = piece / 6, set by the sound; INSTRUMENT K2 steps through them):
//   0 KICK   a sine whose pitch falls (PUNCH: how far, how fast), rounded by a soft clip, a noise
//            CLICK. OSC: BODY (its length), PUNCH, CLICK
//   1 SNARE  two drum modes (182 Hz and x1.66, a little drop) and high-passed noise.
//            OSC: TONE (the drum against the wires), SNAP (the wires' length), CRACK (brightness,
//            the stick's crack)
//   2 TOM    a membrane's first three modes (x1, x1.594, x2.136 of 100 Hz, the higher ones dying
//            sooner), a falling BEND, a stick. OSC: BEND, LENGTH, MODES
//   3 CLAP   four bursts of band-passed noise and a tail. OSC: SPREAD (the bursts' spacing),
//            TAIL, TONE (the band)
//   4 METAL  folder E ("various") as a techno clank: a 520 Hz sine frequency-modulated by another
//            at RATIO, CLANG (the index, high at the strike), a ring-modulated overtone at x2.76.
//            OSC: RATIO, CLANG, LENGTH
//   5 HIHAT  six band-limited squares at our own inharmonic ratios against white noise (METAL),
//            a band and two high-passes (TONE). OSC: DECAY (closed .. open), METAL, TONE
//   6 CYMBAL the same metal an octave and more up, its wash, BELL partials that ring on, a stick.
//            OSC: BELL, LENGTH, WASH (noise .. metal)
// What the manual gives each voice (p15, "7 controls for detailed control over the sample"):
//   VOICE: K1 PITCH (the playback speed, +/-24 semitones), K2 DECAY (fully clockwise: no envelope,
//   the sample as it is; else a decay up to 6 s), K3 CUTOFF (the DJ filter: 12 o'clock open,
//   left low-pass, right high-pass), SHIFT + K3 RESONANCE.
//   OSCILLATOR layer 1 (o1..o4): the stand-in's own three knobs (ours), SHIFT + K3 DRIVE (p15).
//   Layer 2 PLAYBACK (x10..x13): START (p16: the start point, up to 90 % in, squared: fine near the top), LOOP POINT,
//   LOOP (OFF / ON, the LOOP button), SHIFT + K3 DIRECTION (FWD / REV: the manual reverses a sample
//   by putting START after END, p16-17).
// The note moves the speed too (C4 = as set): like a sample, a higher note is a shorter hit, and
// it moves the stand-in's filters with it. Looping follows p16-17: forward, the sample plays to the
// end and then loops between the LOOP POINT and the end; reversed, it plays from the end to the
// start and then loops between the LOOP POINT and the start (x11 shortens the loop either way). A
// loop runs until DECAY has faded it (DECAY OFF with LOOP on: 6 s, so every hit ends; and anything
// still sounding after 10 s, a long sample slowed right down, fades in half a second).
// Our choices: every frequency, time and range of the stand-ins; the order sample > DECAY > DJ
// filter > DRIVE (so DRIVE can bite a resonant filter); a 1 ms fade-in when the hit starts inside
// the sample and a 2 ms fade where a one-shot stops (the sample's own clicks are kept at loop
// jumps). Left out: PAN (FM-STEP's voice is mono: the track's PAN), the LEVEL knobs (the track's
// level), the END point, the sample browser and sampling, accent (the velocity reaches the voice).
//
// Voice state: iv.done, iv.os (DRIVE's oversampling), iv.Rnd() (the noise), and the scratch:
//   ex[0]  the playhead ts (sample seconds)     ex[1]  the DECAY envelope (real time)
//   ex[2]  a one-pole state (KICK click high-pass, TOM stick low-pass)
//   ex[3..4]  the piece's filter A states        ex[5..6]  filter B's
//   ex[7..8]  filter C's                         ex[9..10] the DJ filter's
//   exi[0] samples since the hit, exi[1] 1 once the playhead is placed, exi[2] loop passes
// No iv.ph[]: the oscillators' phases are worked out from ts each block (a sample's are fixed).
#pragma once

static const int kBfrgPieces = 7;

static inline int BfrgPiece(float x33) { return std::max(0, std::min(kBfrgPieces - 1, (int)lrintf(Clamp01(x33) * (kBfrgPieces - 1)))); }

// a zero-delay state variable filter, coefficients per block, its two states in ex[]
struct BfrgSvf {
  float k = 1, a1 = 1, a2 = 0, a3 = 0;
  void Set(float hz, float q) {
    float g = GTan(hz, 15.0f, 1);
    k = 1.0f / q;
    a1 = 1.0f / (1 + g * (g + k)); a2 = g * a1; a3 = g * a2;
  }
  inline float Run(float x, float& s1, float& s2, float& lp, float& hp) const {  // returns band-pass
    float v3 = x - s2, v1 = a1 * s1 + a2 * v3, v2 = s2 + a2 * s1 + a3 * v3;
    s1 = 2 * v1 - s1; s2 = 2 * v2 - s2;
    lp = v2; hp = x - k * v1 - v2;
    return v1;
  }
};

// the metal's six squares, ratios of our own (not the 808's)
static const float kBfrgMetal[6] = {1.0f, 1.335f, 1.871f, 2.413f, 2.977f, 3.522f};
static const float kBfrgBell[3] = {2.87f, 4.22f, 6.0f};  // the cymbal's bell partials, x its 425 Hz

// a band-limited square at phase p (0..1), |inc| per sample (either direction)
static inline float BfrgSquare(float p, float ainc) {
  float p2 = p + 0.5f; p2 -= floorf(p2);
  return (p < 0.5f ? 1.0f : -1.0f) + Blep(p, ainc) - Blep(p2, ainc);
}

// a pitch that falls: f(ts) = f0 (1 + K e^-ts/tau); its phase, in cycles
static inline double BfrgSweepPhase(float f0, float K, float tau, float ts) {
  return (double)f0 * ((double)ts + (double)K * tau * (1.0 - exp(-(double)ts / tau)));
}

static inline float BfrgX(float sec, float ts) { return expf(-6.9f * ts / sec); }  // -60 dB at sec

// each piece's knob ranges (also in cmd/fmstep/inst_bfrg.go)
static inline float BfrgKickT(const float* L) { return 0.18f * powf(8.0f, Clamp01(L[0])); }
static inline float BfrgSnareT(const float* L) { return 0.08f * powf(5.0f, Clamp01(L[1])); }
static inline float BfrgTomT(const float* L) { return 0.15f * powf(8.0f, Clamp01(L[1])); }
static inline float BfrgClapSp(const float* L) { return 0.0045f + 0.011f * Clamp01(L[0]); }
static inline float BfrgClapT(const float* L) { return 0.12f * powf(8.0f, Clamp01(L[1])); }
static inline float BfrgMetalT(const float* L) { return 0.08f * powf(16.0f, Clamp01(L[2])); }
static inline float BfrgHatT(const float* L) { return 0.035f * powf(25.0f, Clamp01(L[0])); }
static inline float BfrgCymT(const float* L) { return 0.6f * powf(8.0f, Clamp01(L[1])); }
static const float kBfrgClapAt[4] = {0.0f, 1.0f, 2.15f, 3.3f};  // the bursts, in SPREADs

// the length of the piece's "sample", seconds (where it has died to -60 dB)
static float BfrgLen(int piece, const float* L) {
  switch (piece) {
    case 0: return BfrgKickT(L) + 0.02f;
    case 1: return std::max(BfrgSnareT(L), 0.17f) + 0.02f;
    case 2: return BfrgTomT(L) + 0.02f;
    case 3: return BfrgClapSp(L) * kBfrgClapAt[3] + BfrgClapT(L);
    case 4: return BfrgMetalT(L);
    case 5: return BfrgHatT(L) + 0.01f;
    default: return BfrgCymT(L);
  }
}

// the sample at position ts: its envelopes and its base phase (cycles)
struct BfrgAt { float env[4]; double phi; };

static void BfrgEval(int piece, const float* L, float ts, BfrgAt& a) {
  ts = std::max(0.0f, ts);
  a.env[0] = a.env[1] = a.env[2] = a.env[3] = 0; a.phi = 0;
  switch (piece) {
    case 0: {  // KICK
      const float K = 1.5f + 9.0f * Clamp01(L[1]), tau = 0.014f + 0.01f * Clamp01(L[1]);
      float e = BfrgX(BfrgKickT(L), ts);
      a.env[0] = e * (2 - e);                       // a rounded knee at the top: the punch holds
      a.env[1] = expf(-ts / 0.0012f);               // the click
      a.phi = BfrgSweepPhase(46.0f, K, tau, ts);
      break;
    }
    case 1:  // SNARE
      a.env[0] = BfrgX(0.17f, ts); a.env[1] = BfrgX(0.09f, ts);
      a.env[2] = BfrgX(BfrgSnareT(L), ts); a.env[3] = expf(-ts / 0.0025f);
      a.phi = BfrgSweepPhase(182.0f, 0.5f, 0.01f, ts);
      break;
    case 2: {  // TOM
      const float T = BfrgTomT(L);
      float e = BfrgX(T, ts);
      a.env[0] = e * (2 - e); a.env[1] = BfrgX(0.55f * T, ts); a.env[2] = BfrgX(0.35f * T, ts);
      a.env[3] = expf(-ts / 0.003f);
      a.phi = BfrgSweepPhase(100.0f, 1.6f * Clamp01(L[0]), 0.07f, ts);
      break;
    }
    case 3: {  // CLAP: the last burst that has started, then the tail
      const float sp = BfrgClapSp(L);
      float b = 0;
      for (int k = 3; k >= 0; --k) {
        float t0 = kBfrgClapAt[k] * sp;
        if (ts >= t0) { b = expf(-(ts - t0) / 0.0026f) * (1.0f - 0.08f * k); break; }
      }
      float t3 = kBfrgClapAt[3] * sp;
      float tail = ts >= t3 ? 0.6f * BfrgX(BfrgClapT(L), ts - t3) : 0.0f;
      a.env[0] = std::max(b, tail);
      break;
    }
    case 4: {  // METAL
      const float T = BfrgMetalT(L), cl = Clamp01(L[1]);
      a.env[0] = BfrgX(T, ts);
      a.env[1] = (0.05f + 0.75f * cl) * expf(-ts / 0.05f) + 0.12f * cl;  // the FM index, cycles
      a.env[2] = BfrgX(0.35f * T, ts);
      a.phi = BfrgSweepPhase(520.0f, 0.12f, 0.008f, ts);
      break;
    }
    case 5:  // HIHAT
      a.env[0] = 0.8f * BfrgX(BfrgHatT(L), ts) + 0.25f * expf(-ts / 0.004f);
      a.phi = 311.0 * ts;
      break;
    default: {  // CYMBAL
      const float T = BfrgCymT(L);
      a.env[0] = BfrgX(T, ts) * (0.7f + 0.3f * expf(-ts / 0.05f));
      a.env[1] = BfrgX(0.7f * T, ts) * Clamp01(L[0]);
      a.env[2] = expf(-ts / 0.006f);
      a.phi = 425.0 * ts;
      break;
    }
  }
}

static void BFRGNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato; (void)restart;
  for (int i = 0; i < 11; ++i) iv.ex[i] = 0;
  iv.ex[1] = 1;  // DECAY starts at the top
  iv.exi[0] = iv.exi[1] = iv.exi[2] = 0;
  iv.os = Os4{};
  iv.done = false;
}

static void BFRGRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel; (void)l0; (void)lvl; (void)gate;
  if (iv.done) { for (int i = 0; i < n; ++i) out[i] = 0; return; }
  const float dt = 1.0f / kSR;
  const float* v = P.v;
  const float* L = P.x[0];
  const float* B = P.x[1];
  float* e = iv.ex;
  const int piece = BfrgPiece(P.x[3][3]);

  // PITCH and the note: the playback speed
  const float semis = (Clamp01(v[0] + P.v1_mod) - 0.5f) * 48.0f + (float)(note - 60) + P.pitch_c * 0.01f;
  const float speed = std::max(1.0f / 16, std::min(16.0f, exp2f(semis * (1.0f / 12))));

  // the playhead: START, LOOP POINT, LOOP, DIRECTION
  const float len = BfrgLen(piece, L);
  const float S = Clamp01(B[0]) * Clamp01(B[0]) * 0.9f * len, E = len;  // START: finer near the top
  const bool loop = B[2] >= 0.5f, rev = B[3] >= 0.5f;
  const float minLoop = 0.004f;
  const float lpF = std::max(S, std::min(E - minLoop, S + Clamp01(B[1]) * (E - S)));
  const float lpR = std::min(E, std::max(S + minLoop, E - Clamp01(B[1]) * (E - S)));
  if (!iv.exi[1]) { e[0] = rev ? E : S; iv.exi[1] = 1; }
  float ts0 = e[0];
  bool end = false;
  if (!rev && ts0 >= E) {
    if (loop) { ts0 = lpF + fmodf(ts0 - E, std::max(1e-4f, E - lpF)); ++iv.exi[2]; }
    else end = true;
  } else if (rev && ts0 <= S) {
    if (loop) { ts0 = lpR - fmodf(S - ts0, std::max(1e-4f, lpR - S)); ++iv.exi[2]; }
    else end = true;
  }
  if (end) { for (int i = 0; i < n; ++i) out[i] = 0; iv.done = true; return; }
  const float ts1 = ts0 + (rev ? -1.0f : 1.0f) * speed * n * dt;
  e[0] = ts1;

  // DECAY (real time): fully clockwise none (6 s if it loops)
  const float dk = Clamp01(v[1]);
  float Td = dk >= 0.97f ? (loop ? 6.0f : 1e9f) : 0.02f * powf(300.0f, dk / 0.97f);
  if (iv.exi[0] > (int)(10 * kSR)) Td = std::min(Td, 0.5f);  // a sample slowed right down: faded after 10 s
  const float d0 = e[1], d1 = d0 * expf(-6.9f * n * dt / Td);
  e[1] = d1;
  // the fade where a one-shot stops (2 ms of real time), and in when it starts inside the sample
  auto fadeAt = [&](float ts) {
    if (loop) return 1.0f;
    float dist = rev ? ts - S : E - ts;
    return Clamp01(dist / (0.002f * speed));
  };
  const float f0 = fadeAt(ts0), f1 = fadeAt(ts1);
  const bool fadeIn = rev || S > 0;

  BfrgAt A0, A1;
  BfrgEval(piece, L, ts0, A0);
  BfrgEval(piece, L, ts1, A1);
  const float inv = 1.0f / n;
  float de[4];
  for (int k = 0; k < 4; ++k) de[k] = (A1.env[k] - A0.env[k]) * inv;
  const double dphi = (A1.phi - A0.phi) * inv;
  // a partial at ratio r: its phase now, its step a sample, and a fade as it nears Nyquist
  auto part = [&](float r, float& p, float& inc, float& g) {
    double q = A0.phi * r;
    p = (float)(q - floor(q));
    inc = (float)(dphi * r);
    g = Clamp01((0.45f - fabsf(inc)) * 10.0f);
  };
  const float sp = std::min(speed, 8.0f);  // the stand-in's filters move with the speed
  float env[4] = {A0.env[0], A0.env[1], A0.env[2], A0.env[3]};

  switch (piece) {
  case 0: {  // KICK
    float p, inc, g; part(1.0f, p, inc, g);
    const float click = Clamp01(L[2]) * 0.9f, kn = 1.0f / FastTanh(2.2f);
    const float chp = 1 - expf(-6.2831853f * std::min(15000.0f, 900.0f * sp) * dt);
    for (int i = 0; i < n; ++i) {
      for (int k = 0; k < 2; ++k) env[k] += de[k];
      p += inc; p -= floorf(p);
      float body = FastTanh(2.2f * Sin1(p)) * kn;
      float w = iv.Rnd() * 2 - 1;
      e[2] += chp * (w - e[2]);
      out[i] = body * env[0] * 0.92f * g + (w - e[2]) * env[1] * click;
    }
    break;
  }
  case 1: {  // SNARE
    float p1, i1, g1, p2, i2, g2;
    part(1.0f, p1, i1, g1); part(1.66f, p2, i2, g2);
    const float tone = Clamp01(L[0]), crack = Clamp01(L[2]);
    BfrgSvf hp; hp.Set((1200.0f + 3800.0f * crack) * sp, 0.8f);
    BfrgSvf lp; lp.Set(11000.0f * sp, 0.7f);
    const float tg = 0.25f + 0.9f * tone, ng = (1.0f - 0.55f * tone) * 1.3f;
    for (int i = 0; i < n; ++i) {
      for (int k = 0; k < 4; ++k) env[k] += de[k];
      p1 += i1; p1 -= floorf(p1); p2 += i2; p2 -= floorf(p2);
      float body = Sin1(p1) * env[0] * g1 + 0.5f * Sin1(p2) * env[1] * g2;
      float w = iv.Rnd() * 2 - 1, l, h;
      hp.Run(w, e[3], e[4], l, h);
      float h2;
      lp.Run(h, e[5], e[6], h2, l);
      float y = body * tg + h2 * env[2] * ng + w * env[3] * crack * 0.6f;
      out[i] = FastTanh(1.2f * y) * 0.8f;
    }
    break;
  }
  case 2: {  // TOM
    float p[3], in[3], g[3];
    static const float kR[3] = {1.0f, 1.594f, 2.136f};
    for (int k = 0; k < 3; ++k) part(kR[k], p[k], in[k], g[k]);
    const float modes = Clamp01(L[2]);
    const float slp = 1 - expf(-6.2831853f * std::min(15000.0f, 2000.0f * sp) * dt);
    for (int i = 0; i < n; ++i) {
      for (int k = 0; k < 4; ++k) env[k] += de[k];
      for (int k = 0; k < 3; ++k) { p[k] += in[k]; p[k] -= floorf(p[k]); }
      float y = Sin1(p[0]) * env[0] * g[0] + modes * (0.55f * Sin1(p[1]) * env[1] * g[1] + 0.4f * Sin1(p[2]) * env[2] * g[2]);
      float w = iv.Rnd() * 2 - 1;
      e[2] += slp * (w - e[2]);
      y += e[2] * env[3] * 0.9f;
      out[i] = FastTanh(1.1f * y) * 0.9f;
    }
    break;
  }
  case 3: {  // CLAP
    BfrgSvf bp; bp.Set(800.0f * powf(4.0f, Clamp01(L[2])) * sp, 1.8f);
    BfrgSvf hp; hp.Set(300.0f * sp, 0.7f);
    for (int i = 0; i < n; ++i) {
      env[0] += de[0];
      float w = iv.Rnd() * 2 - 1, l, h;
      float b = bp.Run(w, e[3], e[4], l, h);
      hp.Run(b, e[5], e[6], l, h);
      out[i] = FastTanh(h * env[0] * 2.4f) * 0.9f;
    }
    break;
  }
  case 4: {  // METAL
    const float R = 1.17f + 2.9f * Clamp01(L[0]);
    float pc, ic, gc, pm, im, gm, pr, ir, gr;
    part(1.0f, pc, ic, gc); part(R, pm, im, gm); part(2.76f, pr, ir, gr);
    const float ik = 1.0f / std::max(1.0f, speed);  // fewer sidebands as it goes up
    for (int i = 0; i < n; ++i) {
      for (int k = 0; k < 3; ++k) env[k] += de[k];
      pc += ic; pc -= floorf(pc); pm += im; pm -= floorf(pm); pr += ir; pr -= floorf(pr);
      float m = Sin1(pm) * gm;
      float y = Sin1(pc + m * env[1] * ik) * env[0] * gc * 0.8f + 0.4f * Sin1(pr) * m * env[2] * gr;
      out[i] = FastTanh(1.2f * y) * 0.85f;
    }
    break;
  }
  default: {  // HIHAT, CYMBAL: the metal and noise
    const bool cym = piece == 6;
    float p[6], in[6], g[6], ai[6];
    for (int k = 0; k < 6; ++k) { part(kBfrgMetal[k], p[k], in[k], g[k]); ai[k] = std::max(1e-4f, fabsf(in[k])); }
    float bp_[3], bi[3], bg[3];
    if (cym) for (int k = 0; k < 3; ++k) part(kBfrgBell[k], bp_[k], bi[k], bg[k]);
    const float metal = Clamp01(cym ? L[2] : L[1]);
    BfrgSvf band; band.Set((cym ? 6200.0f : 8500.0f) * sp, cym ? 1.0f : 1.4f);
    const float hpf = (cym ? 3200.0f : 4000.0f * powf(2.75f, Clamp01(L[2]))) * sp;
    BfrgSvf hp1; hp1.Set(hpf, 0.8f);
    BfrgSvf hp2; hp2.Set(hpf * 0.8f, 0.7f);
    const float wn = 1.0f - (cym ? 0.75f : 0.8f) * metal, mg = metal * (cym ? 1.2f : 1.4f) / 6.0f;
    for (int i = 0; i < n; ++i) {
      for (int k = 0; k < 3; ++k) env[k] += de[k];
      float sum = 0;
      for (int k = 0; k < 6; ++k) {
        p[k] += in[k]; p[k] -= floorf(p[k]);
        sum += BfrgSquare(p[k], ai[k]) * g[k];
      }
      float w = iv.Rnd() * 2 - 1, l, h1, h2;
      float x = w * wn + sum * mg;
      float b = band.Run(x, e[3], e[4], l, h1);
      hp1.Run(x + b * 0.7f, e[5], e[6], l, h1);
      hp2.Run(h1, e[7], e[8], l, h2);
      if (!cym) { out[i] = FastTanh(2.4f * h2 * env[0]) * 0.8f; continue; }
      float bell = 0;
      for (int k = 0; k < 3; ++k) { bp_[k] += bi[k]; bp_[k] -= floorf(bp_[k]); bell += Sin1(bp_[k]) * bg[k]; }
      out[i] = FastTanh(2.0f * h2 * env[0]) * 0.6f + bell * env[1] * 0.12f + FastTanh(h1 * env[2]) * 0.3f;
    }
    break;
  }
  }

  // DECAY, the fades
  const float dd = (d1 - d0) * inv, df = (f1 - f0) * inv;
  float dcy = d0, fd = f0;
  for (int i = 0; i < n; ++i) {
    dcy += dd; fd += df;
    float gin = fadeIn ? std::min(1.0f, (iv.exi[0] + i + 1) * (1.0f / 48)) : 1.0f;
    out[i] *= dcy * fd * gin;
  }

  // CUTOFF (the DJ filter: left low-pass, right high-pass, the middle open) and RESONANCE
  const float cut = Clamp01(v[2]);
  if (cut < 0.47f || cut > 0.53f) {
    const float r = Clamp01(v[3]);
    BfrgSvf dj;
    const bool lpm = cut < 0.5f;
    const float t = lpm ? (0.47f - cut) / 0.47f : (cut - 0.53f) / 0.47f;
    dj.Set(lpm ? 20000.0f * powf(70.0f / 20000.0f, t) : 25.0f * powf(320.0f, t), 0.6f + 11.0f * r * r);
    for (int i = 0; i < n; ++i) {
      float l, h;
      dj.Run(out[i], e[9], e[10], l, h);
      out[i] = lpm ? l : h;
    }
  }

  // DRIVE (SHIFT + K3 on the first layer): 0 is clean
  const float drv = Clamp01(L[3]);
  if (drv > 0.01f) {
    const float gd = 1.0f + 20.0f * drv * drv, mk = 1.0f / FastTanh(gd);
    const int os = g_os_now.load(std::memory_order_relaxed);
    auto shape = [&](float u) { return FastTanh(u * gd); };
    for (int i = 0; i < n; ++i) out[i] = (os > 1 ? iv.os.Run(out[i], os, shape) : shape(out[i])) * mk * 0.8f;
  }
  for (int i = 0; i < n; ++i) out[i] = std::max(-1.0f, std::min(1.0f, out[i]));

  iv.exi[0] += n;
  if (d1 < 1e-4f) iv.done = true;
}
