// FM-STEP: NYMF, kind 17, engine 41. After the Dreadbox Nymphes (Instruments/NYMPHES MANUAL.pdf),
// written from its manual: one of its six analog voices. The Nymphes' play modes (POLY 6 voices,
// UNI A 6 on a key, UNI B 4, TRI, DUO, MONO; p8 / p16) are the track's VOICES and UNISON here; the
// CHORD slider (which needs those modes) is left out. The reverb (digital, after the voices, p17)
// is the track's reverb send. The HPF sits after the six voices' sum on the Nymphes (p3); it's a
// linear one-pole, so each voice running its own is the same sound.
//
// VOICE (FILTER): CUT (32.7 Hz .. 16.744 kHz, p12), RES (self-oscillates at the top, p12), EG (the
//   filter EG's amount: envelopes are unipolar, p12), SHIFT + K3: HPF (6 dB, not resonant, after the LP)
// OSC: WAVE (continuous: SAW > SQUARE > TRIANGLE, p11), LVL, SUB (a square an octave down, p11),
//   SHIFT: PW (only where there's square in the wave, p12)
// MIX: NOISE (white, p11), DTN (detune, p12: each voice is its own circuit, so each is off by its own
//   amount), GLD (fixed rate, not fixed time, and per voice, p12)
// MOD: OSC LFO (LFO 1 to pitch, p12), OSC EG (the filter EG up the pitch, unipolar, p12), CUT LFO
//   (LFO 1 to the cutoff, p12), SHIFT: TRACK (0 .. 1:1; at CUT 0, RES full, TRACK full the filter is the
//   note's pitch, p12: so 1:1 is around C1, 32.7 Hz)
// FILT EG: A, D, S, SHIFT: R (the filter / pitch EG, p13). The AMP page is the amplitude EG (lvl here).
// LFO 1 (one per voice, bipolar, p13): RATE, WAVE (TRI, SAW DOWN, SAW UP, SQUARE, S&H), RANGE (LOW,
//   HIGH, TRACK: the rate follows the key)
// LFO 1 AMP: DELAY (before its amplitude comes up), FADE (0: constant; up: it fades out sooner; full,
//   with DELAY 0, it runs one cycle: the one-shot LFO, p14), KEY SYNC (it restarts at the key)
//
// Left out: CHORD, LFO 2 and the MOD W / VELO / AFTER assignments (the track's LFO page and the
// velocity), the BPM rate (the track's LFO syncs), the glide's legato menu option (it always glides),
// the reverb. The manual gives no curves: the EG amounts' reach (8 octaves to the cutoff, 2 to the
// pitch), the LFO depths (an octave of pitch, 4 of cutoff), its ranges (LOW 0.03-10 Hz, HIGH 0.5-300
// Hz, TRACK 1/256 .. 1 x the note), the EG times (1 ms .. 10 s), the glide rate, the HPF's reach (to
// 2.5 kHz) and the filter's circuit are our choices. The filter: four one-pole stages (4x oversampled)
// with the resonance round them through a soft clip, its low end only part-compensated (so it thins as
// RES comes up), the input stage driven by the mixer (LVL + SUB + NOISE all up overdrive it) with a
// little asymmetry, and each voice's cutoff a touch off the others' (+/- 0.03 octave, so the filter
// still plays in tune): warm, and a little unruly driven.
// The level: louder as RES comes up (a resonant Nymphes stays loud), so the filter's song is heard.
//
// State: ph[0] the oscillator; bl (s[4], y) the filter; os the oversampling; fresh (KEY SYNC at the
// note). ex[0] filter EG level, ex[1] the gliding pitch, ex[2] LFO 1's phase, ex[3] its S&H value,
// ex[4] the HPF's state, ex[5] this voice's detune (-1..1, its own), ex[6] its cutoff offset
// (octaves), ex[7] the last LFO value (to smooth the S&H steps). exi[0] EG stage (0 attack, 1 decay /
// sustain), exi[1] the sub's flip-flop, exi[2] the voice has a pitch (glide source), exi[4] 0x4E59
// while the scratch is NYMF's (a voice that last played another instrument starts clean).
#pragma once

static inline float NymfExp2(float x) {  // 2^x, within 1e-4 (a cubic on the fraction)
  x = std::max(-30.0f, std::min(30.0f, x));
  float fi = floorf(x), f = x - fi;
  float p = 1.0f + f * (0.6951786f + f * (0.2261689f + f * 0.0786524f));
  union { float f; int32_t i; } u;
  u.i = ((int32_t)fi + 127) << 23;
  return p * u.f;
}
static inline float NymfSat(float x) {  // a soft clip: a cubic, flat from +/- 1.5 (no division: it runs 4x)
  x = std::max(-1.5f, std::min(1.5f, x));
  return x - 0.14814815f * x * x * x;
}
// the WAVE slider: 0 saw, .5 square (of width pw), 1 triangle, morphing between
static inline float NymfWave(float w, float ph, float dt, float pw) {
  if (w < 0.5f) {
    float s = ShapeSaw(ph, dt), f = w * 2;
    return f < 0.001f ? s : s + (ShapePulse(ph, dt, pw) - s) * f;
  }
  float t = ShapeTri(ph), f = (w - 0.5f) * 2;
  if (f > 0.999f) return t;
  float q = ShapePulse(ph, dt, pw);
  return q + (t - q) * f;
}

static void NYMFNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (iv.exi[4] != 0x4E59) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 8; ++i) iv.ex[i] = 0;
    iv.exi[0] = iv.exi[1] = iv.exi[2] = 0;
    iv.ex[2] = iv.Rnd();
    // this voice's own circuit: its detune and its cutoff, from where it sits (the same every time)
    uint32_t h = WyHash((uint32_t)(uintptr_t)&iv);
    iv.ex[5] = ((h & 0xFFFF) / 32767.5f) - 1.0f;
    iv.ex[6] = (((h >> 16) & 0xFFFF) / 65535.0f - 0.5f) * 0.06f;  // +/- 0.03 octave (the filter still plays in tune, p12)
    iv.exi[4] = 0x4E59;
  }
  if (restart) iv.exi[0] = 0;  // the filter EG attacks from where it is
}

static void NYMFRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel;
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* OS = P.x[0];
  const float* MX = P.x[1];
  const float* MD = P.x[2];
  const float* EG = P.x[3];
  const float* L1 = P.x[4];
  const float* LA = P.x[5];
  auto step = [](float u, int k) { return std::max(0, std::min(k - 1, (int)lrintf(Clamp01(u) * (k - 1)))); };
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  // LFO 1: KEY SYNC restarts it at the key
  const int lwave = step(L1[1], 5), range = step(L1[2], 3);
  const bool ksync = LA[2] >= 0.5f;
  if (iv.fresh) {
    iv.fresh = false;
    if (ksync) { iv.ex[2] = 0; iv.ex[3] = iv.Rnd() * 2 - 1; }
  }

  // GLD: a fixed rate (semitones a second), each voice from its own last note
  const float tgt = (float)note;
  if (!iv.exi[2]) { iv.ex[1] = tgt; iv.exi[2] = 1; }
  const float gk = MX[2];
  const float p0 = iv.ex[1];
  if (gk <= 0.01f) iv.ex[1] = tgt;
  else {
    float r = 2000.0f * powf(1.0f / 2000.0f, gk) * n * dtS;  // 2000 st/s .. 1 st/s
    iv.ex[1] += std::max(-r, std::min(r, tgt - iv.ex[1]));
  }
  const float p1 = iv.ex[1];

  // the filter EG (1 ms .. 10 s; the attack aims past the top, as an analog one does)
  const float atk = 0.001f * powf(10000.0f, EG[0]), dec = 0.001f * powf(10000.0f, EG[1]);
  const float sus = EG[2], rel = 0.001f * powf(10000.0f, EG[3]);
  const float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec), kr = expf(-6.9f * dtS / rel);
  const float e0 = iv.ex[0];
  for (int i = 0; i < n; ++i) {
    float& e = iv.ex[0];
    if (!gate) e *= kr;
    else if (iv.exi[0] == 0) { e += (1.25f - e) * ka; if (e >= 1) { e = 1; iv.exi[0] = 1; } }
    else e = sus + (e - sus) * kd;
  }
  const float e1 = iv.ex[0];

  // LFO 1's rate, and its amplitude: DELAY (silent for half of it, then coming up), FADE
  float lhz;
  switch (range) {
    case 0: lhz = 0.03f * powf(333.0f, L1[0]); break;               // LOW: 0.03 .. 10 Hz
    case 1: lhz = 0.5f * powf(600.0f, L1[0]); break;                // HIGH: 0.5 .. 300 Hz
    default: lhz = NoteHz(p1) * exp2f(8.0f * (L1[0] - 1.0f));       // TRACK: 1/256 .. 1 x the note
  }
  lhz = std::min(lhz, 2000.0f);
  const float linc = lhz * dtS;
  auto lamp = [&](float t) {
    float d = 5.0f * LA[0] * LA[0], a = 1;
    if (d > 0.005f) a = Clamp01((t - 0.5f * d) / (0.5f * d));
    float fd = LA[1];
    if (fd > 0.005f) {
      float per = 1.0f / std::max(lhz, 0.01f);
      float L = per + 20.0f * (1 - fd) * (1 - fd);                 // full: one cycle; low: ~20 s
      float D = 0.02f * per + 0.5f * (L - per);                    // how long the fade-out takes
      float u = t - (d > 0.005f ? d : 0);
      a *= Clamp01((L - u) / D);
    }
    return a;
  };
  const float la0 = lamp(iv.t), la1 = lamp(iv.t + n * dtS), dla = (la1 - la0) / n;

  // amounts
  const float vib = 12.0f * MD[0] * MD[0];                          // OSC LFO: up to an octave either way
  const float peg = 24.0f * MD[1] * MD[1];                          // OSC EG: up to 2 octaves up
  const float clfo = 4.0f * MD[2] * MD[2];                          // CUT LFO: up to 4 octaves either way
  const float feg = 8.0f * v[2] * v[2];                             // EG: up to 8 octaves up
  const float dtn = 0.45f * MX[1] * MX[1] * iv.ex[5];               // DTN: this voice off by up to 45 cents
  // the oscillator: its pitch (semitones) at the block's ends, before the LFO
  const float pa = p0 + pc + dtn + peg * e0, pb = p1 + pc + dtn + peg * e1, dp = (pb - pa) / n;
  const float wv = Clamp01(OS[0]), lv = OS[1], sb = OS[2] * 0.85f;
  const float pw = 0.5f - 0.45f * Clamp01(OS[3]);
  const float nz = MX[0] * 0.8f;
  // the cutoff (octaves over 32.7 Hz) at the block's ends, before the LFO; TRACK around C1 (24)
  const float trk = MD[3];
  const float ca = 9.0f * Clamp01(v[0]) + iv.ex[6] + trk * (p0 - 24.0f) / 12.0f + feg * e0;
  const float cb = 9.0f * Clamp01(v[0]) + iv.ex[6] + trk * (p1 - 24.0f) / 12.0f + feg * e1, dc = (cb - ca) / n;
  const float res = Clamp01(v[1]);
  const float k = 5.6f * res * (0.6f + 0.4f * res);                 // past ~.85 it sings on its own
  const float comp = 0.35f;                                         // the low end only part-held as RES comes up
  const float gin = 0.85f + 0.5f * k * comp;
  const float mk = 0.68f * (1 + 1.5f * res * res * res);           // the resonance (and its song) held up
  // HPF: off at 0, else 15 Hz .. 2.5 kHz
  const float hpf = v[3];
  const float ha = hpf > 0.01f ? 1 - expf(-6.2831853f * 15.0f * powf(170.0f, hpf) * dtS) : 0;
  const float wmax = 3.14159265f * 0.42f / os;                      // the cutoff's top (0.42 of the rate)
  const float wsc = 3.14159265f * 32.7f / (kSR * os);

  auto stage = [&](float x, float G) {  // the filter, at 1x or oversampled
    BassLadder& L = iv.bl;
    float u = NymfSat(x * gin + 0.06f - k * NymfSat(L.y)) - 0.05997f;
    float vv = u;
    for (int j = 0; j < 4; ++j) {
      float d = (vv - L.s[j]) * G;
      float lp = d + L.s[j];
      L.s[j] = lp + d;
      vv = lp;
    }
    L.y = vv;
    return vv;
  };

  float ph = iv.ph[0];
  for (int i = 0; i < n; ++i) {
    // LFO 1
    float& lp = iv.ex[2];
    lp += linc;
    if (lp >= 1) { lp -= floorf(lp); iv.ex[3] = iv.Rnd() * 2 - 1; }
    float lo;
    switch (lwave) {
      case 0: lo = lp < 0.25f ? 4 * lp : (lp < 0.75f ? 2 - 4 * lp : 4 * lp - 4); break;  // TRI (from 0 up)
      case 1: lo = 1 - 2 * lp; break;                                                     // SAW DOWN
      case 2: lo = 2 * lp - 1; break;                                                     // SAW UP
      case 3: lo = lp < 0.5f ? 1.0f : -1.0f; break;                                       // SQUARE
      default: lo = iv.ex[3];                                                             // S&H
    }
    if (lwave >= 3) { iv.ex[7] += 0.08f * (lo - iv.ex[7]); lo = iv.ex[7]; }              // its steps, not clicks
    else iv.ex[7] = lo;
    lo *= la0 + dla * (i + 1);
    // the oscillator, the sub (a flip-flop off its wrap: a square an octave down), noise
    float d = std::min(NoteHz(60.0f) * NymfExp2((pa + dp * (i + 1) + vib * lo - 60.0f) / 12.0f) * dtS, 0.45f);
    ph += d;
    if (ph >= 1) { ph -= 1; iv.exi[1] ^= 1; }
    float sp = 0.5f * (ph + iv.exi[1]);
    float x = NymfWave(wv, ph, d, pw) * lv;
    if (sb > 0.001f) x += ShapePulse(sp, 0.5f * d, 0.5f) * sb;
    float wn = iv.Rnd() * 2 - 1;
    x = (x + wn * nz) * 0.75f + wn * 1e-4f;                        // NOISE, and a breath so a lone RES rings
    // the cutoff
    float w = std::min(wmax, wsc * NymfExp2(ca + dc * (i + 1) + clfo * lo));
    float tn = w * (15 - w * w);                                   // tan(w) = tn / (15 - 6 w^2); G = g / (1 + g)
    float G = tn / (15 - 6 * w * w + tn);
    float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return stage(u, G); }) : stage(x, G);
    // HPF (6 dB, after the LP), the VCA
    if (ha > 0) { iv.ex[4] += ha * (y - iv.ex[4]); y -= iv.ex[4]; }
    out[i] = y * mk * (l0 + dl * (i + 1));
  }
  iv.ph[0] = ph;
}
