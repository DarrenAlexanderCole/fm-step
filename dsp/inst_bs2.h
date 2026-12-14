// FM-STEP: BS2, kind 16, engine 40. After the Novation Bass Station II (Instruments/
// bass_station_ii_user_guide_4.14_v3_en.pdf), written from its user guide: one voice of it (the track's
// VOICES knob plays it polyphonically, which covers the guide's PARAPHONIC mode, p14, and more).
//
// VOICE (FILTER): FREQUENCY (20 Hz .. 20 kHz), RESONANCE (the Classic filter self-oscillates at the top,
//   the Acid one squelches and thins), MOD ENV (bipolar and straight, +/- 8 octaves at full: p17), SHIFT + K3:
//   DISTORTION (the Effects section: after the filter, before the VCA, so it doesn't change as the note
//   fades, p18)
// OSC 1: RANGE (16', 8', 4', 2', p14), WAVE (SINE, TRI, SAW, PULSE), PULSE WIDTH (5 .. 95 %, p14; for both
//   oscillators' pulse), SHIFT: PW MOD (left of centre the Mod Env, right of it LFO 2, p14)
// OSC 2: PITCH (+/- 2 octaves on the semitones: the guide's RANGE and COARSE in one, from OSC 1's range),
//   FINE (+/- 100 cents, p14), WAVE, SHIFT: SYNC 1-2 (OSC 1 restarts OSC 2, p14)
// MIXER: OSC 1, OSC 2, SUB (p15), SHIFT: SUB WAVE (-1 or -2 octaves under OSC 1 x SINE, NARROW PULSE,
//   SQUARE: p14; the sub is locked to OSC 1's own cycles)
// RING: RING 1*2 (OSC 1 times OSC 2, p10), NOISE (white, p15), GLIDE (portamento time; OFF at 0, p18),
//   SHIFT: ENV PITCH (the Mod Env on the oscillators' pitch, bipolar, +/- 8 octaves, p14)
// FILTER: TYPE (CLASSIC LP / BP / HP at 12 or 24 dB, or ACID: the 4-pole diode ladder, p15-16),
//   OVERDRIVE (before the filter, p17), OSC FILT MOD (OSC 2 sweeps the cutoff at audio rate, p18),
//   SHIFT: TRACKING (keyboard to cutoff; full by default, as the guide's F-0, p17)
// MOD ENV: ATTACK, DECAY, SUSTAIN (the guide's times: attack instant .. 5 s, 250 ms at half; decay 150 ms
//   at half, p17), SHIFT: RELEASE (its own; at 0 it follows the AMP page's RELEASE, as with the guide's
//   AMP+MOD ENV select). The AMP page is the Amp Env (lvl here).
//
// The two filters: CLASSIC is a state-variable filter (two of them in series for 24 dB, the second a
// fixed Butterworth half), round, its resonance a clean singing peak that self-oscillates. ACID is a
// diode ladder: four coupled stages (each one loads the one before it, unlike the Moog-style transistor
// ladder of THUD / SB37), solved implicitly with each diode pair's tanh as a conductance; its feedback
// eats the low end as RESONANCE rises and the peak goes rubbery and squelchy: the "early '80s" filter.
// Both run, with OVERDRIVE before and DISTORTION after, at the engine's 1x / 2x / 4x rate (Os4).
//
// Left out: the arpeggiator / sequencer / AFX mode, the two LFOs' own knobs (the track's LFO page is LFO 1
// to pitch and LFO 2 to FREQUENCY), the external input, triggering modes (the track decides when a note
// restarts; glide is always on when GLIDE is up, as the guide's MULTI), envelope looping / fixed sustain,
// glide divergence, oscillator error, the sub's own detune, velocity / aftertouch routings.
// The guide gives no curves for these, our choices: the cutoff's range, the diode ladder's model and its
// resonance range, the overdrive / distortion shapes, the narrow pulse sub (25 %), LFO 2 for PW MOD (a
// fixed 0.8 Hz triangle, its phase free per note), the glide's range (2 ms .. 5 s), the env-pitch rule
// (with SYNC on, ENV PITCH moves OSC 2 only: the follower sweeps, the leader holds), a little velocity on
// the Mod Env's depth.
//
// State: ph[0] OSC 1, ph[1] OSC 2; os the oversampling. ex[0] the Mod Env, ex[1] the gliding pitch,
// ex[2] OSC 2 held back a sample (its sync jumps smoothed both sides), ex[3..6] the diode ladder's four
// integrator states, ex[7..11] its last stage outputs and input (the diodes' conductances), ex[12..13] / ex[14..15]
// the two state-variable filters, ex[16] the DC blocker, ex[17] LFO 2's phase. exi[0] the Mod Env's stage
// (0 attack, 1 decay / sustain), exi[1] the voice has a pitch (glide source), exi[2] a glide to start,
// exi[3] OSC 1's cycle count (the sub's phase), exi[4] 0xB52 while the scratch is BS2's.
#pragma once

static const float kBS2Oct[4] = {-12, 0, 12, 24};  // 16', 8', 4', 2'

static inline int BS2Step(float u, int k) { return std::max(0, std::min(k - 1, (int)lrintf(Clamp01(u) * (k - 1)))); }

// the oscillator's WAVE (0 sine, 1 triangle, 2 saw, 3 pulse), band-limited; and not (for the sync jump)
static inline float BS2Wave(int w, float ph, float dt, float pw) {
  switch (w) {
    case 0: return Sin1(ph);
    case 1: return ShapeTri(ph);
    case 2: return ShapeSaw(ph, dt);
    default: return ShapePulse(ph, dt, pw);
  }
}
static inline float BS2Naive(int w, float ph, float pw) {
  switch (w) {
    case 0: return Sin1(ph);
    case 1: return ShapeTri(ph);
    case 2: { float q = ph + 0.5f; q -= floorf(q); return 2 * q - 1; }
    default: return (ph < pw ? 1.0f : -1.0f) - (2 * pw - 1);
  }
}
// the Mod Env's times, through the guide's points (attack: 1 ms, 250 ms at half, 5.5 s; decay / release:
// 2 ms, 150 ms at half, 10 s)
static inline float BS2AtkT(float v) { v = Clamp01(v); return expf(-6.908f + 13.475f * v - 4.862f * v * v); }
static inline float BS2DecT(float v) { v = Clamp01(v); return expf(-6.215f + 8.754f * v - 0.236f * v * v); }
// a diode pair's tanh(a) / a (Pade, then 1 / |a| where tanh is flat)
static inline float BS2Cond(float a) { float a2 = a * a; return a2 < 9 ? (27 + a2) / (27 + 9 * a2) : 1.0f / sqrtf(a2); }

static void BS2NoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (iv.exi[4] != 0xB52) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 18; ++i) iv.ex[i] = 0;
    iv.exi[0] = iv.exi[1] = iv.exi[3] = 0;
    iv.exi[4] = 0xB52;
  }
  // another instrument in its own header may have used the scratch since: keep it sane
  for (int i = 0; i < 18; ++i) if (!(fabsf(iv.ex[i]) < 50.0f)) iv.ex[i] = 0;
  if (!(iv.ex[1] > 0 && iv.ex[1] < 140)) iv.exi[1] = 0;
  iv.exi[2] = 1;  // the glide starts at the first render (GLIDE is a knob)
  if (restart) {
    iv.exi[0] = 0;  // the Mod Env attacks from where it is
    iv.ex[0] = std::max(0.0f, std::min(1.0f, iv.ex[0]));
    iv.ex[17] = iv.Rnd();
  }
}

static void BS2Render(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* O1 = P.x[0];
  const float* O2 = P.x[1];
  const float* MX = P.x[2];
  const float* RG = P.x[3];
  const float* FI = P.x[4];
  const float* EG = P.x[5];
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  // GLIDE: the pitch slides from the voice's last one (exponential, as a portamento's RC)
  const float gk = RG[2];
  const float gT = 0.002f * powf(2500.0f, gk);
  const float tgt = (float)note;
  if (iv.exi[2]) {
    iv.exi[2] = 0;
    if (gk <= 0.01f || !iv.exi[1]) iv.ex[1] = tgt;
    iv.exi[1] = 1;
  }
  const float p0 = iv.ex[1];
  if (gk <= 0.01f) iv.ex[1] = tgt;
  else iv.ex[1] += (tgt - iv.ex[1]) * (1 - expf(-n * dtS * 3.0f / gT));
  const float p1 = iv.ex[1];

  // the Mod Env (ADSR; the attack aims past the top, as an analog one does)
  const float atk = BS2AtkT(EG[0]), dec = BS2DecT(EG[1]), sus = Clamp01(EG[2]);
  const float rel = EG[3] > 0.005f ? BS2DecT(EG[3]) : std::max(0.002f, P.r);
  const float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec), kr = expf(-6.9f * dtS / rel);
  const float e0 = iv.ex[0];
  {
    float& e = iv.ex[0];
    for (int i = 0; i < n; ++i) {
      if (!gate) e *= kr;
      else if (iv.exi[0] == 0) { e += (1.25f - e) * ka; if (e >= 1) { e = 1; iv.exi[0] = 1; } }
      else e = sus + (e - sus) * kd;
    }
  }
  const float e1 = iv.ex[0];

  // the oscillators' pitches at the block's two ends (ENV PITCH: +/- 8 octaves, finer near the middle)
  const float oc = kBS2Oct[BS2Step(O1[0], 4)];
  const float ep = (RG[3] - 0.5f) * 2, epSt = 96.0f * ep * fabsf(ep);
  const bool sync = O2[3] >= 0.5f;
  const float e1p = sync ? 0.0f : epSt;  // with SYNC, the leader holds
  const float off2 = TuneSemis(O2[0], 24) + (O2[1] - 0.5f) * 2;
  auto inc = [&](float p) { return std::max(1e-5f, std::min(NoteHz(p) * dtS, 0.45f)); };
  const float a1 = inc(p0 + oc + pc + e1p * e0), b1 = inc(p1 + oc + pc + e1p * e1);
  const float a2 = inc(p0 + oc + off2 + pc + epSt * e0), b2 = inc(p1 + oc + off2 + pc + epSt * e1);
  const float da1 = (b1 - a1) / n, da2 = (b2 - a2) / n;
  const int w1 = BS2Step(O1[1], 4), w2 = BS2Step(O2[2], 4);
  // PULSE WIDTH 5 .. 95 %, PW MOD: the Mod Env left of centre, LFO 2 right of it
  const float pwm = (O1[3] - 0.5f) * 2;
  float lfo;
  {
    iv.ex[17] += 0.8f * n * dtS;
    iv.ex[17] -= floorf(iv.ex[17]);
    lfo = 1 - 4 * fabsf(iv.ex[17] - 0.5f);
  }
  const float pwmod = pwm < 0 ? -pwm * e1 * 0.9f : pwm * lfo * 0.45f;
  const float pw = std::max(0.05f, std::min(0.95f, 0.05f + 0.9f * Clamp01(O1[2]) - pwmod));
  // the mixer
  const float l1 = MX[0], l2 = MX[1], ls = MX[2], lr = RG[0] * 1.3f, ln = RG[1] * 0.8f;
  const int sw = BS2Step(MX[3], 6), sdiv = sw < 3 ? 2 : 4, swave = sw % 3;

  // the filter: FREQUENCY, TRACKING (around C3, on the gliding pitch), MOD ENV (velocity scaled a little)
  const float res = Clamp01(v[1]);
  const int type = BS2Step(FI[0], 7);  // 0-5 CLASSIC LP12, LP24, BP12, BP24, HP12, HP24; 6 ACID
  const bool acid = type == 6;
  const float fm = (v[2] - 0.5f) * 2;
  const float eoct = 8.0f * fm * (0.75f + 0.25f * vel);  // straight, as the guide counts it (p17)
  const float trk = Clamp01(FI[3]);  // 1: full tracking (the guide's F-0, its default)
  float fcb = 20.0f * powf(1000.0f, Clamp01(v[0])) * exp2f(trk * (0.5f * (p0 + p1) + oc - 48.0f) / 12.0f);
  // the diode ladder's peak sits at 0.69 of its stages' corner, and with little feedback its slope starts far
  // under it: line both up with CUTOFF (the peak at FREQUENCY at the top of RESONANCE)
  if (acid) fcb *= 1.45f + 1.4f * (1 - res) * (1 - res);
  const float g0 = GTan(fcb * exp2f(eoct * e0), 12.0f, os), g1 = GTan(fcb * exp2f(eoct * e1), 12.0f, os);
  const float dg = (g1 - g0) / n;
  const float gmax = GTan(1e9f, 12.0f, os);
  const float ofm = FI[2] * FI[2] * 4.0f;  // OSC FILT MOD: up to +/- 4 octaves
  // CLASSIC: damping (1 / 2Q); 24 dB: the resonant half and a Butterworth half
  const bool c24 = (type & 1) == 1;
  const int shape = type >> 1;  // 0 LP, 1 BP, 2 HP
  const float rr = powf(1 - res, 1.6f);
  const float sing = 0.03f * std::max(0.0f, res - 0.9f) * 10;  // the last tenth: past zero damping, it sings
  const float Ra = (c24 ? 0.383f : 0.8f) * rr + 0.003f - sing, Rb = 0.924f;
  const float bpg = 2 * (c24 ? 0.383f : 0.8f) * (1 + 1.5f * res);  // the band-pass: about unity, a little up with RES
  const float lpc = 1.0f / (1 + 0.5f * res * res);                 // the low-pass's peak, kept in hand
  // ACID: the ladder's feedback (it starts to sing near 17: just at the top), the low end it loses
  const float k = 18.0f * res * sqrtf(res);
  const float acomp = 1 + 0.35f * k;
  // OVERDRIVE (before the filter) and DISTORTION (after it)
  const float od = Clamp01(FI[1]);
  const float opre = 1 + 5 * od + 12 * od * od, omk = 1.0f / (1 + 1.6f * od);
  const float ds = Clamp01(v[3]);
  const float dpre = 1 + 30 * ds * ds, dbias = 0.3f * ds, dtb = FastTanh(dbias), dhard = ds * ds * ds;
  const float dmk = 1.0f / (1 + 2.2f * ds);

  const float otb = FastTanh(0.1f * od), omk2 = omk * (1 + 0.6f * od);
  float* sA = &iv.ex[12];
  float* sB = &iv.ex[14];
  float* s = &iv.ex[3];   // the diode ladder's integrators
  float* yy = &iv.ex[7];  // its stage outputs (yy[4]: the last input to the diodes, u)
  // ACID's tridiagonal solve, its parts that hang on the conductances and g: set once a sample (the
  // conductances from the last sample's stage outputs), so the oversampled steps are only multiply-adds
  float cp1 = 0, cp2 = 0, cp3 = 0, i1 = 0, i2 = 0, i3 = 0, i4 = 0, tl2 = 0, tl3 = 0, tl4 = 0, qq1 = 0, qq2 = 0, qq3 = 0, qq4 = 0, iu = 0;
  auto acidSetup = [&](float g) {
    const float h = 0.5f * g;
    const float c0 = BS2Cond(yy[4]);
    const float c1 = BS2Cond(yy[0] - yy[1]), c2 = BS2Cond(yy[1] - yy[2]), c3 = BS2Cond(yy[2] - yy[3]), c4 = BS2Cond(yy[3]);
    tl2 = -h * c1; tl3 = -h * c2; tl4 = -h * c3;
    i1 = 1.0f / (1 + g * c1);
    cp1 = -g * c1 * i1; qq1 = g * c0 * i1;
    i2 = 1.0f / (1 + h * (c1 + c2) - tl2 * cp1);
    cp2 = -h * c2 * i2; qq2 = -tl2 * qq1 * i2;
    i3 = 1.0f / (1 + h * (c2 + c3) - tl3 * cp2);
    cp3 = -h * c3 * i3; qq3 = -tl3 * qq2 * i3;
    i4 = 1.0f / (1 + h * (c3 + c4) - tl4 * cp3);
    qq4 = -tl4 * qq3 * i4;
    iu = 1.0f / (1 + k * qq4);
  };
  auto svf = [](float x, float g, float R, float den, float* st, float& lp, float& bp, float& hp) {
    hp = (x - (2 * R + g) * st[0] - st[1]) * den;
    bp = g * hp + st[0];
    st[0] = g * hp + bp;
    lp = g * bp + st[1];
    st[1] = g * bp + lp;
  };
  auto stage = [&](float x, float g, float denA, float denB) {
    // OVERDRIVE: a soft, slightly lopsided preamp
    if (od > 0.001f) x = (FastTanh(x * opre + 0.1f * od) - otb) * omk2;
    float y;
    if (acid) {
      // the diode ladder: y1' = w(T(u) - T(y1-y2)), y2..4' = w/2(T(y_{i-1}-y_i) - T(y_i-y_{i+1})), u = x - k y4,
      // trapezoidal, each T as a conductance (tanh(a) / a), one tridiagonal solve with u left free
      x *= 0.3f;  // the diodes' working level (OVERDRIVE pushes it into their curve)
      const float pp1 = s[0] * i1;
      const float pp2 = (s[1] - tl2 * pp1) * i2;
      const float pp3 = (s[2] - tl3 * pp2) * i3;
      const float pp4 = (s[3] - tl4 * pp3) * i4;
      const float u = (x - k * pp4) * iu;
      const float y4 = pp4 + qq4 * u;
      const float y3 = pp3 + qq3 * u - cp3 * y4;
      const float y2 = pp2 + qq2 * u - cp2 * y3;
      const float y1 = pp1 + qq1 * u - cp1 * y2;
      s[0] = 2 * y1 - s[0]; s[1] = 2 * y2 - s[1]; s[2] = 2 * y3 - s[2]; s[3] = 2 * y4 - s[3];
      yy[0] = y1; yy[1] = y2; yy[2] = y3; yy[3] = y4; yy[4] = u;
      y = y4 * (1.6f / 0.3f) * acomp;
    } else {
      float lp, bp, hp;
      svf(x * 0.5f, g, Ra, denA, sA, lp, bp, hp);
      sA[0] = 12.0f * FastTanh(sA[0] * (1.0f / 12));  // the resonant integrator saturates: a self-oscillation holds its size
      float o = shape == 0 ? lp * lpc : shape == 1 ? bp * bpg : hp * lpc;
      if (c24) {
        svf(o, g, Rb, denB, sB, lp, bp, hp);
        o = shape == 0 ? lp : shape == 1 ? bp * (2 * Rb) : hp;
      }
      y = o * 2.3f;
    }
    if (ds > 0.001f) {
      // DISTORTION: from warmth into a hard, buzzy clip (it bounds a screaming resonance too)
      float z = y * dpre;
      float soft = FastTanh(z + dbias) - dtb;
      float hc = std::max(-1.0f, std::min(1.0f, z));
      y = (soft + (hc - soft) * dhard) * dmk * (1 + 1.2f * ds);
    } else {
      y = 2.0f * FastTanh(0.5f * y);  // the filter's output stage: a screaming resonance stays in bounds
    }
    return y;
  };

  float s1 = a1, s2 = a2;
  const float pw2 = pw;
  for (int i = 0; i < n; ++i) {
    s1 += da1; s2 += da2;
    // OSC 1, and its cycles for the sub
    iv.ph[0] += s1;
    bool wrap = iv.ph[0] >= 1;
    if (wrap) { iv.ph[0] -= 1; iv.exi[3] = (iv.exi[3] + 1) & 3; }
    // OSC 2, hard-synced to OSC 1: the jump smoothed over the sample either side (the pulse's own rising
    // edge at the restart is already in its shape)
    float p2old = iv.ph[1];
    iv.ph[1] += s2;
    float jpre = 0, jpost = 0, frac = 0;
    if (sync && wrap) {
      frac = std::min(1.0f, iv.ph[0] / s1);
      float pr = p2old + s2 * (1 - frac); pr -= floorf(pr);
      float j = BS2Naive(w2, 0, pw2) - BS2Naive(w2, pr, pw2);
      jpre = j;
      jpost = w2 == 3 ? j - 2 : j;
      iv.ph[1] = s2 * frac;
    }
    if (iv.ph[1] >= 1) iv.ph[1] -= 1;
    float b = BS2Wave(w2, iv.ph[1], s2, pw2);
    float bo = iv.ex[2];
    if (jpre != 0 || jpost != 0) { bo += 0.5f * jpre * frac * frac; b -= 0.5f * jpost * (1 - frac) * (1 - frac); }
    iv.ex[2] = b;
    float a = BS2Wave(w1, iv.ph[0], s1, pw);
    // the sub: an octave or two under OSC 1, from its own cycles
    const float sd = 1.0f / sdiv;
    float sp = ((iv.exi[3] & (sdiv - 1)) + iv.ph[0]) * sd;
    float sub = swave == 0 ? Sin1(sp) : ShapePulse(sp, s1 * sd, swave == 1 ? 0.25f : 0.5f);
    float m = a * l1 + bo * l2 + sub * ls + a * bo * lr;
    if (ln > 0.0001f) m += (iv.Rnd() * 2 - 1) * ln;
    m = m * 0.6f + (iv.Rnd() - 0.5f) * 1e-4f;  // a breath, so a lone resonance starts singing
    // the cutoff, and OSC FILT MOD on it at audio rate
    float g = g0 + dg * (i + 1);
    if (ofm > 0.0001f) g = std::min(gmax, g * exp2f(ofm * bo));
    float denA = 0, denB = 0;
    if (acid) acidSetup(g);
    else { denA = 1.0f / (1 + 2 * Ra * g + g * g); if (c24) denB = 1.0f / (1 + 2 * Rb * g + g * g); }
    float y = os > 1 ? iv.os.Run(m, os, [&](float u) { return stage(u, g, denA, denB); }) : stage(m, g, denA, denB);
    iv.ex[16] += 0.0015f * (y - iv.ex[16]);  // the drive's lopsidedness leaves DC: off with it
    out[i] = (y - iv.ex[16]) * 0.54f * (l0 + dl * (i + 1));
  }
}
