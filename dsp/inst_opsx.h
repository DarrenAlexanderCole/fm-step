// FM-STEP OPSX (kind 21, engine 45): after the Korg opsix, "altered FM" (Instruments/opsix_OM_E3.pdf),
// written from scratch from its Owner's Manual: no Korg code, data or samples. One voice of it (the
// track's VOICES knob makes it polyphonic).
//
// What the manual says, and what OPSX keeps:
//  - Six operators, each an oscillator with an input and an output; the algorithm says who feeds whom,
//    the carriers are heard (pp. 7-8). All 40 preset algorithms of the Algorithm List (p. 80): 1-32 are
//    drawn as the DX7's, 33-40 are the opsix's own (read off the diagrams: 33 three into 2 into 1,
//    34 a six-stack whose loop runs from 4 back to 6, 35 two pairs, 36 four into two, 37 two 2-stacks
//    crossed into two carriers, 38 a pair into two carriers and a 2-op, 39 two into four, 40 a 2-stack
//    into four). The user algorithm (FM MATRIX, p. 72) is left out.
//  - ALG FB (p. 71): the loop each preset algorithm draws (6 into itself, 4 into 6 ...), one level.
//  - The OPERATOR MODES, what OPSX is about (pp. 8-10, 42-44). Each operator is one of:
//      FM        its phase is moved by its input (FB: self feedback; at 75 % a saw, past it noise, p. 42)
//      RING      its input multiplies its oscillator; DEPTH balances ring against the plain oscillator,
//                SHAPE rectifies the input (brighter) (p. 43)
//      FILTER    the operator becomes a filter: its input (and some of its own oscillator, OSCMIX) goes
//                through a resonant filter whose cutoff follows the operator's pitch, CUTOFF an offset in
//                semitones (+/- 50) (p. 43)
//      FILTER FM its own oscillator goes through the filter and its input swings the cutoff: an
//                "ultra high-speed wah" (p. 44)
//      WAVE FOLDER its input and oscillator are folded back at a threshold; GAIN folds more, BIAS
//                shifts the input (p. 44)
//    and the waveforms beyond sine (p. 81): we keep SIN, ADTV SAW3 (the first three harmonics of a saw),
//    a coarse sine after SIN 8BIT (LOFI: 4 bits, so it is heard), SAW into the filters, NOISE WHITE into
//    a band-pass (the manual's "Reso Noise").
//  - EFFECT mode, BYPASS / MUTE, FIXED frequency, the per-operator envelopes, key tracks, LFOs, the
//    main filter, the three effects, the mod matrix, the arpeggiator and the sequencer are left out.
//
// Our choices (where the manual is silent, or the knobs run out):
//  - Each operator's MODE and source are one stepped list (the kOx* enum below): FM, FM SAW3, FM LOFI,
//    RING, FILTER LP / BP / HP, FILTER NOISE (BP), FLT FM LP / BP, FOLD. Its AMOUNT knob is the mode's
//    main parameter: FB, DEPTH, CUTOFF, CUTOFF, GAIN. One EDGE knob (VOICE) is the second for all of
//    them: the filters' RESONANCE (Q 0.5 .. 14), the folder's BIAS, the ring's SHAPE.
//  - OSCMIX is not a knob: 1 for an operator nothing feeds, 0.4 for one with an input (it filters /
//    folds mostly what comes in, with some of its own voice under it).
//  - The envelopes: carriers follow the AMP page (lvl). Every other operator follows one MOD EG: the
//    AMP page's attack, then DECAY (VOICE K2, 20 ms .. 6 s; all the way up it holds) down to nothing,
//    the AMP page's release; higher ratios and keys decay quicker (the EG raised to the power
//    ratio^0.25 x 2^((key - C4) / 36), as a DX's rate scaling). The MOD EG also closes every FILTER /
//    FLT FM operator's cutoff, up to 30 semitones as it falls (a pluck), and opens it with a slow
//    attack (a swell).
//  - The filters are 12 dB state-variable (TPT), a cubic soft clip after them (a resonant peak
//    saturates); FILTER FM swings the cutoff 4 octaves per unit of input; FILTER NOISE gets back what
//    the narrow band takes from white noise. The folder is a sine fold (sin(pi/2 x)): smooth, and like
//    FM its harmonics reach about (pi/2 x + 1) times its input, so GAIN (1 .. 12) is capped per block
//    (each operator's reach estimated down the algorithm) to keep them under ~18 kHz: it aliases about
//    as much as FM. LOFI aliases on purpose (as the opsix's 8-bit sine is meant to be noisy).
//  - Velocity scales the modulators' levels (0.55 .. 1.1), as OPX8. A DC blocker on the output (BIAS
//    and SHAPE make DC). The six operators run sample by sample together (their chains interleave).
//
// VOICE: ALGORITHM (1-40), DECAY (the MOD EG; right: hold), EDGE (RESO / BIAS / SHAPE), SHIFT: ALG FB
// OP 1 .. OP 6: RATIO (rests on 0.50, 1 .. 31, as FM's DxRatio), LEVEL (0-99, -48 dB .. 0), AMOUNT
//   (by mode: FB / DEPTH / CUTOFF -50..+50 ST / GAIN), SHIFT: MODE
//
// Voice state: ph[0..5] the operators' phases; ex[0..5] / ex[6..11] each operator's last two outputs
// (FM self feedback, averaged as FM's); ex[12..17] / ex[18..23] each operator's filter states;
// ex[24..25] the DC blocker; fb / prev2 the ALG FB source's last two outputs; fenv / fstage the MOD EG
// (0 attack, 1 decay, 2 release); rng the noise. exi[0] = 0x0B5C while the scratch is OPSX's (a voice
// that last played another instrument starts clean). ex[26..47], exi[1..7]: not used. OPSXNoteOn resets
// all of it on a new note (restart; the phases start at 0, the opsix's PHASE SYNC, p. 71), none on a slide.
//
// Wiring: case 21 in InstRender: OPSXRender(iv, P, note, vel, l0, lvl, gate, out, n); OPSXNoteOn at the
// end of InstNoteOn (kind 21); this header included before InstNoteOn.
#pragma once

// kOpsxMod[alg][op]: the operators (bits) op feeds (its output into their inputs). 1-32 as the DX7's.
static const uint8_t kOpsxMod[40][6] = {
  {0, 1, 0, 4, 8, 16}, {0, 1, 0, 4, 8, 16}, {0, 1, 2, 0, 8, 16}, {0, 1, 2, 0, 8, 16},
  {0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 0, 16}, {0, 1, 0, 4, 4, 16}, {0, 1, 0, 4, 4, 16},
  {0, 1, 0, 4, 4, 16}, {0, 1, 2, 0, 8, 8}, {0, 1, 2, 0, 8, 8}, {0, 1, 0, 4, 4, 4},
  {0, 1, 0, 4, 4, 4}, {0, 1, 0, 4, 8, 8}, {0, 1, 0, 4, 8, 8}, {0, 1, 1, 4, 1, 16},
  {0, 1, 1, 4, 1, 16}, {0, 1, 1, 1, 8, 16}, {0, 1, 2, 0, 0, 24}, {0, 0, 3, 0, 8, 8},
  {0, 0, 3, 0, 0, 24}, {0, 1, 0, 0, 0, 28}, {0, 0, 2, 0, 0, 24}, {0, 0, 0, 0, 0, 28},
  {0, 0, 0, 0, 0, 24}, {0, 0, 2, 0, 8, 8}, {0, 0, 2, 0, 8, 8}, {0, 1, 0, 4, 8, 0},
  {0, 0, 0, 4, 0, 16}, {0, 0, 0, 4, 8, 0}, {0, 0, 0, 0, 0, 16}, {0, 0, 0, 0, 0, 0},
  {0, 1, 2, 4, 2, 2}, {0, 1, 2, 4, 8, 16}, {0, 1, 1, 0, 8, 16}, {0, 0, 3, 3, 3, 3},
  {0, 0, 3, 4, 3, 16}, {0, 0, 3, 3, 0, 16}, {0, 0, 0, 0, 15, 15}, {0, 0, 0, 0, 15, 16}};
static const uint8_t kOpsxCar[40] = {5, 5, 9, 9, 21, 21, 5, 5, 5, 9, 9, 5, 5, 5, 5, 1,
                                     1, 1, 25, 11, 27, 29, 27, 31, 31, 11, 11, 37, 23, 39, 31, 63,
                                     1, 1, 9, 3, 3, 19, 15, 15};
// ALG FB: from operator [0] into operator [1] (0-based; 4 and 6 and 34: a loop through several)
static const int8_t kOpsxFb[40][2] = {
  {5, 5}, {1, 1}, {5, 5}, {3, 5}, {5, 5}, {4, 5}, {5, 5}, {3, 3}, {1, 1}, {2, 2}, {5, 5}, {1, 1},
  {5, 5}, {5, 5}, {1, 1}, {5, 5}, {1, 1}, {2, 2}, {5, 5}, {2, 2}, {2, 2}, {5, 5}, {5, 5}, {5, 5},
  {5, 5}, {5, 5}, {2, 2}, {4, 4}, {5, 5}, {4, 4}, {5, 5}, {5, 5},
  {5, 5}, {3, 5}, {5, 5}, {5, 5}, {5, 5}, {5, 5}, {5, 5}, {5, 5}};

// the MODE list (one knob): the operator mode and its source
enum { kOxFM, kOxFMSaw3, kOxFMLofi, kOxRing, kOxFltLP, kOxFltBP, kOxFltHP, kOxFltNoise, kOxFfmLP, kOxFfmBP, kOxFold, kOxModes };

static inline int OpsxStep(float u, int n) { return std::max(0, std::min(n - 1, (int)lrintf(Clamp01(u) * (n - 1)))); }
static inline float OpsxExp2(float x) {  // 2^x for |x| < ~10, a cubic on the fraction (FILTER FM's cutoff)
  x = std::max(-12.0f, std::min(8.0f, x));
  float fl = floorf(x), f = x - fl;
  float p = 1 + f * (0.6960f + f * (0.2242f + f * 0.0790f));
  union { float f; int32_t i; } u{p};
  u.i += (int32_t)fl << 23;
  return u.f;
}

static void OPSXNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (iv.exi[0] != 0x0B5C) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 26; ++i) iv.ex[i] = 0;
    iv.exi[0] = 0x0B5C;
    restart = true;
  }
  if (!restart) return;  // a slide keeps the operators, the filters and the MOD EG going
  for (int k = 0; k < 6; ++k) iv.ph[k] = 0;
  for (int i = 0; i < 24; ++i) iv.ex[i] = 0;
  iv.fb = iv.prev2 = 0;
  iv.fenv = 0;
  iv.fstage = 0;
}

// one operator for one block: its state (copied in and out, so it lives in registers) and its settings
struct OpsxOp {
  float ph, inc, y1, y2, s1, s2;            // phase, the last two outputs (FB), the filter's states
  float lv, dlv;                            // level at the block's start, per sample
  float fbk, amt, g0, hh, gn, omix;         // FB, AMOUNT, the filter's g and 1 / (1 + g (g + k)), GAIN, OSCMIX
};
struct OpsxCommon { float kd, rect, bias; };

// one sample of operator o in mode M, its input x; i: the sample in the block (for the level)
template <int M>
static inline __attribute__((always_inline)) float OpsxSample(OpsxOp& o, const OpsxCommon& c, float x, int i, InstVoice& iv) {
  float y;
  const float p = o.ph;
  if constexpr (M <= kOxFMLofi) {
    const float q = p + x * 1.3f + 0.5f * (o.y1 + o.y2) * o.fbk;
    if constexpr (M == kOxFM) y = Sin1(q);
    else if constexpr (M == kOxFMSaw3) {  // ADTV SAW3: the first three harmonics of a saw
      y = 0.62f * (Sin1(q) + 0.5f * Sin1(2 * q) + 0.3333f * Sin1(3 * q));
    } else y = rintf(Sin1(q) * 7.5f) * (1.0f / 7.5f);  // LOFI: 4 bits
    o.y2 = o.y1; o.y1 = y;
  } else if constexpr (M == kOxRing) {
    const float r = x + c.rect * (fabsf(x) - x);  // SHAPE: rectified halfway .. fully
    y = Sin1(p) * ((1 - o.amt) + o.amt * r);
  } else if constexpr (M <= kOxFfmBP) {
    float u, g = o.g0, h = o.hh;
    if constexpr (M == kOxFltNoise) u = (iv.Rnd() * 2 - 1) * o.gn * o.omix + x;  // gn: the noise's makeup
    else if constexpr (M <= kOxFltHP) u = Osc(0, p, o.inc) * o.omix + x;
    else {  // FILTER FM: its own saw through the filter, the input swings the cutoff, 4 octaves a unit
      u = Osc(0, p, o.inc);
      g = std::min(8.0f, g * OpsxExp2(x * 4.0f));
      h = 1.0f / (1 + g * (g + c.kd));
    }
    const float hp = (u - (c.kd + g) * o.s1 - o.s2) * h;
    const float bp = g * hp + o.s1; o.s1 = g * hp + bp;
    const float lp = g * bp + o.s2; o.s2 = g * bp + lp;
    // x2: what the filter took away, back; a resonant peak saturates (a cubic, 1 at 1.5). BP: unity at its peak
    float z = (M == kOxFltNoise ? 1.0f : 2.0f) * ((M == kOxFltLP || M == kOxFfmLP) ? lp : M == kOxFltHP ? hp : bp * c.kd);
    z = std::max(-1.5f, std::min(1.5f, z));
    y = z - 0.148148f * z * z * z;
  } else {  // FOLD: a sine fold of (its oscillator + its input), GAIN, BIAS
    y = Sin1(0.25f * (o.gn * (Sin1(p) * o.omix + x) + c.bias));
  }
  float q = p + o.inc; if (q >= 1) q -= 1; o.ph = q;
  return y * (o.lv + o.dlv * (i + 1));
}
#define OPSX_MODES(m, DO) \
  switch (m) { \
    case kOxFM: DO(kOxFM); break; case kOxFMSaw3: DO(kOxFMSaw3); break; case kOxFMLofi: DO(kOxFMLofi); break; \
    case kOxRing: DO(kOxRing); break; case kOxFltLP: DO(kOxFltLP); break; case kOxFltBP: DO(kOxFltBP); break; \
    case kOxFltHP: DO(kOxFltHP); break; case kOxFltNoise: DO(kOxFltNoise); break; case kOxFfmLP: DO(kOxFfmLP); break; \
    case kOxFfmBP: DO(kOxFfmBP); break; default: DO(kOxFold); }

static void OPSXRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  if (n > 64) {  // (the engine's blocks are 12) longer ones in halves
    const int h = n / 2;
    const float lm = l0 + (lvl - l0) * h / n;
    OPSXRender(iv, P, note, vel, l0, lm, gate, out, h);
    OPSXRender(iv, P, note, vel, lm, lvl, gate, out + h, n - h);
    return;
  }
  const float dtS = 1.0f / kSR;
  const float* v = P.v;
  const float pc = P.pitch_c * 0.01f;
  const int alg = OpsxStep(v[0] + P.v1_mod, 40);
  const uint8_t* mod = kOpsxMod[alg];
  const int car = kOpsxCar[alg];
  const int fsrc = kOpsxFb[alg][0], fdst = kOpsxFb[alg][1];
  const float edge = Clamp01(v[2]);
  const float afb = 0.45f * Clamp01(v[3]) * sqrtf(Clamp01(v[3]));  // ALG FB (into the loop's input)
  const float msc = 0.55f + 0.55f * vel;                            // velocity into the modulators
  // the MOD EG, at this block's start and end
  const float bt = n * dtS;
  const float atk = std::max(0.001f, P.a);
  const bool hold = v[1] > 0.97f;
  const float e0 = iv.fenv;
  if (!gate) {
    iv.fstage = 2;
    iv.fenv *= expf(-6.9f * bt / std::max(0.01f, P.r));
  } else if (iv.fstage == 0) {
    iv.fenv += bt / atk;
    if (iv.fenv >= 1) { iv.fenv = 1; iv.fstage = 1; }
  } else {
    iv.fstage = 1;
    if (!hold) iv.fenv *= expf(-6.9f * bt / (0.02f * powf(300.0f, Clamp01(v[1]))));  // 20 ms .. 6 s
    else iv.fenv += (1 - iv.fenv) * 0.05f;
  }
  const float e1 = iv.fenv;
  const float keyf = exp2f(((float)note - 60.0f) / 36.0f);
  const float f0 = NoteHz((float)note + pc);
  // the filters' damping (EDGE: resonance), the folder's bias, the ring's rectifier
  OpsxCommon C;
  C.kd = 2.0f * exp2f(-4.84f * edge);  // Q 0.5 .. 14
  C.bias = edge * 0.5f;
  C.rect = edge;
  int fed = 0;  // operators with an input
  for (int k = 0; k < 6; ++k) fed |= mod[k];
  if (afb > 0) fed |= 1 << fdst;

  OpsxOp op[6];
  int md[6];
  float fq[6], bw[6];  // bw: about how high each operator's harmonics reach (Hz), for FOLD's cap
  for (int k = 5; k >= 0; --k) {  // op 6 first: an operator's inputs are all above it
    const float* L = P.x[k];
    OpsxOp& o = op[k];
    const int m = md[k] = OpsxStep(L[3], kOxModes);
    const float ratio = DxRatio(L[0]), fk = f0 * ratio;
    fq[k] = fk;
    o.ph = iv.ph[k]; o.y1 = iv.ex[k]; o.y2 = iv.ex[6 + k]; o.s1 = iv.ex[12 + k]; o.s2 = iv.ex[18 + k];
    o.inc = std::min(0.45f, fk * dtS);
    o.amt = Clamp01(L[2]);
    float lv = L[1] < 0.005f ? 0.0f : exp2f(-(1 - L[1]) * 8);  // 99 .. 0: 0 .. -48 dB, as FM's
    if (m <= kOxRing || m == kOxFold) lv *= Clamp01((22000.0f - fk) * (1.0f / 6000.0f));  // past the top: fades
    float a = lv, b = lv;
    if (!(car & (1 << k)) && lv > 0) {  // a modulator: the MOD EG (quicker for high ratios and keys), the velocity
      const float sc = std::max(0.5f, std::min(3.0f, sqrtf(sqrtf(ratio)) * keyf));
      a *= msc * (e0 > 1e-6f ? exp2f(sc * log2f(e0)) : 0.0f);
      b *= msc * (e1 > 1e-6f ? exp2f(sc * log2f(e1)) : 0.0f);
    }
    o.lv = a; o.dlv = (b - a) / n;
    o.omix = (fed & (1 << k)) ? 0.4f : 1.0f;
    o.fbk = o.g0 = o.hh = o.gn = 0;
    // its inputs: how loud, how high
    float xin = 0, btop = 0, bsum = 0;
    for (int j = k + 1; j < 6; ++j)
      if (mod[j] & (1 << k)) {
        const float lj = std::max(op[j].lv, op[j].lv + op[j].dlv * n);
        if (lj <= 0) continue;
        xin += lj; btop = std::max(btop, bw[j]); bsum += (6.2832f * 1.3f * lj + 1) * bw[j];
      }
    if (m <= kOxFMLofi) {
      o.fbk = o.amt < 0.01f ? 0.0f : 0.42f * (o.amt / 0.75f) * (o.amt / 0.75f);  // 75 %: a saw (p. 42)
      bw[k] = (fk + bsum) * (1 + 24 * o.fbk) * (m == kOxFM ? 1 : 3);
    } else if (m <= kOxRing) {
      bw[k] = fk + btop;
    } else if (m <= kOxFfmBP) {
      // CUTOFF: +/- 50 semitones from the operator's pitch; the MOD EG closes it up to 30 as it falls
      const float semis = (o.amt - 0.5f) * 100.0f + 30.0f * (e1 - 1.0f);
      const float hz = std::max(20.0f, std::min(20000.0f, fk * exp2f(semis * (1.0f / 12.0f))));
      o.g0 = GTan(hz, 20.0f, 1);
      o.hh = 1.0f / (1 + o.g0 * (o.g0 + C.kd));
      bw[k] = m == kOxFltHP ? 20000.0f : std::min(20000.0f, std::max(btop, 3 * hz));
      if (m == kOxFltNoise) o.gn = std::min(30.0f, 0.5f * sqrtf(24000.0f / (C.kd * hz)));  // the band's share of white noise, back
    } else {
      // FOLD: GAIN 1 .. 12, capped: (pi/2 gain x + 1) times the input's top under ~18 kHz
      xin += o.omix;
      const float ftop = std::max(fk, btop);
      const float g = 1 + 11 * o.amt * o.amt;
      const float gmax = (18000.0f / std::max(20.0f, ftop) - 1) / (1.5708f * std::max(0.2f, xin));
      o.gn = std::max(0.3f, std::min(g, gmax));
      bw[k] = (1.5708f * o.gn * xin + 1) * ftop;
    }
    if (o.lv <= 0 && o.dlv == 0) bw[k] = 0;
  }
  static const float kCg[7] = {0.6f, 0.6f, 0.396f, 0.311f, 0.262f, 0.228f, 0.204f};  // 0.6 / carriers^0.6
  const float cg = kCg[__builtin_popcount(car)];
  const float dl = (lvl - l0) / n;
  float fb1 = iv.fb, fb2 = iv.prev2, dcx = iv.ex[24], dcy = iv.ex[25];
  // sample by sample, op 6 down to op 1, all six at once (their chains interleave: an operator
  // with feedback depends on its last sample, so one operator over the block at a time is slower)
  float sum[64];
  for (int i = 0; i < n; ++i) {
    float in[6] = {0, 0, 0, 0, 0, 0}, s = 0, osrc = 0;
    in[fdst] += afb * 0.5f * (fb1 + fb2);  // ALG FB: the loop the algorithm draws
    for (int k = 5; k >= 0; --k) {
      OpsxOp& o = op[k];
      float y = 0;
      if (o.lv <= 0 && o.dlv == 0) { o.ph += o.inc; if (o.ph >= 1) o.ph -= 1; continue; }  // silent: only turns
#define OPSX_ONE(M) y = OpsxSample<M>(o, C, in[k], i, iv)
      OPSX_MODES(md[k], OPSX_ONE)
#undef OPSX_ONE
      if (k == fsrc) osrc = y;
      for (unsigned t = mod[k]; t; t &= t - 1) in[__builtin_ctz(t)] += y;
      if (car & (1 << k)) s += y;
    }
    fb2 = fb1; fb1 = osrc;
    sum[i] = s;
  }
  for (int i = 0; i < n; ++i) {
    const float x = sum[i] * cg;
    dcy = x - dcx + 0.999f * dcy; dcx = x;  // DC blocker (~8 Hz)
    out[i] = dcy * (l0 + dl * (i + 1));
  }
  bool ok = std::isfinite(dcy) && std::isfinite(fb1);
  for (int k = 0; k < 6; ++k) ok = ok && std::isfinite(op[k].s1) && std::isfinite(op[k].s2) && std::isfinite(op[k].y1);
  if (!ok) {  // never: but a voice that broke starts clean
    for (int k = 0; k < 6; ++k) op[k].y1 = op[k].y2 = op[k].s1 = op[k].s2 = 0;
    fb1 = fb2 = dcx = dcy = 0;
    for (int i = 0; i < n; ++i) out[i] = 0;
  }
  for (int k = 0; k < 6; ++k) {
    const OpsxOp& o = op[k];
    iv.ph[k] = o.ph - floorf(o.ph); iv.ex[k] = o.y1; iv.ex[6 + k] = o.y2; iv.ex[12 + k] = o.s1; iv.ex[18 + k] = o.s2;
  }
  iv.fb = fb1; iv.prev2 = fb2; iv.ex[24] = dcx; iv.ex[25] = dcy;
}
#undef OPSX_MODES
