// FM-STEP 0.17.0 OPX8 (kind 14, engine 38): after the FM-X engine of the Yamaha MODX
// (Instruments/modx6_modx7_modx8_en_om_a0.pdf), written from scratch: no Yamaha code, data or samples.
//
// What the Owner's Manual says, and what OPX8 keeps: eight operators, each a carrier (heard) or a
// modulator (it modulates another's frequency), "8 Operators, 88 Algorithms" (p. 71), the carrier's
// waveform changes as its modulator's level rises and doesn't at level 0 (p. 38), each operator has
// a level (the control sliders, p. 13; "Carrier Level", p. 67), a form and a Coarse / Fine frequency
// ("Form/Freq", p. 69), and a filter after the operators in the part's common "Pitch/Filter"
// (pp. 66, 68). The MODX's other engine, AWM2, plays Yamaha's samples: out of scope, not modelled.
//
// Where the Owner's Manual is silent (the diagrams, the forms and the envelopes are in Yamaha's
// separate Reference Manual, which we don't follow), OPX8 does what an 8-operator FM engine in the
// DX / FM-X tradition does, and these are our own choices:
//  - 32 algorithms, not 88 (kOpxMod): stacks (8 / 6+2 / 5+3 / 4+4 ...), pairs, many-into-one,
//    trees and diamonds, one-into-many, additive. Arrows go from a higher operator to a lower one;
//    the feedback is always on OP 8.
//  - The spectral forms (FM-X's names; the OM only says "Form"; its 1 / 2 variants are left out),
//    made with closed-form sums, no tables:
//      SINE  a plain operator
//      ALL   every harmonic, falling a^(k-1) (sin / (1 - 2a cos + a^2)), peak 1
//      ODD   the odd harmonics only, falling a^k
//      RES   a band of harmonics around harmonic RES (1-16), falling a^|k| either side (a
//            resonance, a formant: sin(R th) * Poisson kernel). Only the centre is modulated, as a
//            sine operator at R times would be; the band rides on it.
//    SKIRT sets a (0.2 .. 0.95), capped per operator, per block, so its harmonics, each swung by
//    the modulators (Carson's rule, three times over), stay ~54 dB down by 20 kHz: a modulated
//    form aliases no more than a sine operator does (as FM: plain sines, nothing oversampled).
//    One FORM / SKIRT / RES for the operators TARGET picks (CARRIERS, MODULATORS, ALL, OP 1-8).
//  - The envelopes: carriers follow the AMP page (lvl); the modulators share one MOD EG (attack
//    from 0, decay to sustain, release with the AMP page's release). SCALING (rate / level scaling)
//    adds a decay to every operator, quicker for the higher ratios (sqrt) and the higher keys, as a
//    bell's or a piano's partials die away.
//  - An operator past 22 kHz fades out (16-22 kHz), and one at level 0 only turns (no cost).
//  - BRIGHT scales every modulator's level (+-9 dB, the index), and the velocity does a little.
//  - The filter: one knob (VOICE SHIFT): left a 12 dB low-pass closing (it tracks the keys by half
//    and the MOD EG opens it up to 1.5 octaves), the middle off, right a 12 dB high-pass opening.
//
// VOICE: ALGORITHM (1-32), FEEDBACK (0-7, OP 8 into itself), BRIGHT, SHIFT: FILTER
// OP 1+2 / 3+4 / 5+6 / 7+8: LEVEL (first op), LEVEL (second), RATIO (first), SHIFT: RATIO (second)
//   (RATIO rests on the coarse ratios 0.50, 1 .. 31, as FM's DxRatio, and glides between them)
// FORM: FORM (SINE, ALL, ODD, RES), SKIRT, RES (the harmonic, 1-16), SHIFT: TARGET
// MOD EG: ATTACK (0.5 ms-4 s), DECAY (5 ms-8 s), SUSTAIN, SHIFT: SCALING
//
// Voice state: ph[0..7] the operators' phases, ph[8..15] each operator's RES phase (R times its
// own), fb / prev2 OP 8's last two outputs (the feedback, averaged as FM's), fenv / fstage the
// MOD EG (0 attack, 1 decay / sustain, 2 release), sv1 / sv2 the filter, ex[0..7] each operator's
// SCALING gain (1 at the note). ex[8..47] and exi: not used. iv.t is not read here (InstRender
// advances it). OPX8NoteOn resets all of these on a new note (restart), none on a slide.
//
// Wiring (for whoever adds it): case 14 in InstRender: OPX8Render(iv, P, note, vel, l0, lvl, gate,
// out, n), with l0 the block's starting level as JUNE's; OPX8NoteOn at the end of InstNoteOn
// (kind 14); this header included before InstNoteOn.
#pragma once

// kOpxMod[alg][op]: the operators (bits) op modulates. The screen's opxMod is the same table.
static const uint8_t kOpxMod[32][8] = {
  {0, 1, 2, 4, 8, 16, 32, 64}, {0, 1, 2, 4, 8, 16, 0, 64}, {0, 1, 2, 4, 8, 0, 32, 64}, {0, 1, 2, 4, 0, 16, 32, 64},
  {0, 1, 2, 4, 0, 16, 0, 64}, {0, 1, 2, 0, 8, 16, 0, 64}, {0, 1, 0, 4, 0, 16, 0, 64}, {0, 1, 2, 0, 8, 16, 0, 0},
  {0, 1, 0, 4, 0, 16, 0, 0}, {0, 1, 1, 1, 0, 16, 16, 16}, {0, 1, 1, 1, 1, 1, 1, 1}, {0, 1, 1, 2, 2, 4, 4, 8},
  {0, 1, 1, 2, 0, 16, 16, 32}, {0, 1, 1, 6, 0, 16, 16, 96}, {0, 1, 1, 6, 8, 8, 48, 64}, {0, 1, 2, 1, 8, 1, 32, 64},
  {0, 1, 2, 4, 8, 16, 1, 64}, {0, 0, 3, 4, 0, 0, 48, 64}, {0, 0, 0, 0, 15, 16, 32, 64}, {0, 0, 0, 0, 0, 31, 32, 64},
  {0, 0, 0, 0, 0, 0, 0, 127}, {0, 0, 0, 7, 0, 0, 0, 112}, {0, 1, 0, 4, 0, 16, 32, 0}, {0, 1, 1, 0, 8, 8, 0, 64},
  {0, 1, 2, 0, 8, 0, 32, 0}, {0, 1, 0, 4, 0, 0, 0, 0}, {0, 1, 0, 0, 0, 0, 0, 0}, {0, 1, 2, 4, 0, 0, 0, 0},
  {0, 1, 1, 1, 1, 0, 32, 0}, {0, 0, 3, 4, 8, 16, 32, 64}, {0, 1, 0, 4, 8, 16, 0, 64}, {0, 0, 0, 0, 0, 0, 0, 0},
};
// the carriers (bits): the operators heard
static const uint8_t kOpxCar[32] = {1, 65, 33, 17, 81, 73, 85, 201, 213, 17, 1, 1, 17, 17, 1, 1,
                                    1, 51, 15, 31, 127, 119, 149, 73, 169, 245, 253, 241, 161, 3, 69, 255};

static inline int OpxStep(float u, int n) { return std::max(0, std::min(n - 1, (int)lrintf(Clamp01(u) * (n - 1)))); }
// RES: the harmonic 1-16, resting on the whole numbers and gliding between (inharmonic on the way)
static inline void OpxSinCos(float ph, float& s, float& c) {  // Sin1(ph) and Sin1(ph + 1/4), one lookup's work
  ph -= floorf(ph);
  float x = ph * 4096.0f;
  int i = (int)x;
  float f = x - i;
  int j = (i + 1024) & 4095;
  s = g_sin[i] + f * (g_sin[i + 1] - g_sin[i]);
  c = g_sin[j] + f * (g_sin[j + 1] - g_sin[j]);
}
static inline float OpxRes(float x) {
  float s = Clamp01(x) * 15, r = roundf(s), f = s - r;
  return 1 + r + 4 * f * f * f;
}

static void OPX8NoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (!restart) return;  // a slide keeps the operators and the MOD EG going
  for (int k = 0; k < 16; ++k) iv.ph[k] = 0;  // a clean attack, every note the same (as FM)
  for (int k = 0; k < 8; ++k) iv.ex[k] = 1;   // SCALING starts over
  iv.fb = iv.prev2 = 0;
  iv.fenv = 0;
  iv.fstage = 0;
  iv.sv1 = iv.sv2 = 0;
}

static void OPX8Render(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const float* v = P.v;
  const float* S = P.x[4];
  const float* E = P.x[5];
  const float pc = P.pitch_c * 0.01f;
  const int alg = OpxStep(v[0] + P.v1_mod, 32);
  const uint8_t* mod = kOpxMod[alg];
  const int car = kOpxCar[alg];
  const int fbs = OpxStep(v[1], 8);
  const float fbk = fbs ? 0.5f * powf(2.0f, (fbs - 7) * 0.9f) : 0.0f;  // 7: the edge of noise, as FM's
  const float msc = exp2f((v[2] - 0.5f) * 3.0f) * (0.55f + 0.55f * vel);  // BRIGHT, and the velocity
  // the MOD EG, at this block's start and end
  const float atk = 0.0005f * powf(8000.0f, E[0]), dec = 0.005f * powf(1600.0f, E[1]), sus = E[2];
  const float bt = n * dtS;
  const float e0 = iv.fenv;
  if (!gate) {
    iv.fstage = 2;
    iv.fenv *= expf(-6.9f * bt / std::max(0.01f, P.r));
  } else if (iv.fstage == 0) {
    iv.fenv += bt / atk;
    if (iv.fenv >= 1) { iv.fenv = 1; iv.fstage = 1; }
  } else {
    iv.fstage = 1;
    iv.fenv = sus + (iv.fenv - sus) * expf(-6.9f * bt / dec);
  }
  const float e1 = iv.fenv;
  // SCALING: an extra decay, quicker for the higher ratios and the higher keys
  const float sc = E[3] * E[3] * 5.0f, key = exp2f(((float)note - 60.0f) / 24.0f);
  // FORM: which operators, how
  const int form = OpxStep(S[0], 4), tgt = OpxStep(S[3], 11);
  const int smask = form == 0 ? 0 : tgt == 0 ? car : tgt == 1 ? (~car & 255) : tgt == 2 ? 255 : 1 << (tgt - 3);
  const float askirt = 0.2f + 0.75f * Clamp01(S[1]);
  const float R = OpxRes(S[2]);
  const float f0 = NoteHz((float)note + pc);
  float inc[8], fq[8], lv0[8], dlv[8], incR[8], sa[8], sa2[8], sn[8];
  for (int k = 0; k < 8; ++k) {
    const float* L = P.x[k >> 1];
    const float lk = L[k & 1], rk = L[2 + (k & 1)];
    const float ratio = DxRatio(rk), fk = f0 * ratio;
    fq[k] = fk;
    inc[k] = std::min(0.5f, fk * dtS);
    float lv = lk < 0.005f ? 0.0f : exp2f(-(1 - lk) * 8);           // 99 .. 0: 0 .. -48 dB, as FM's
    lv *= Clamp01((22000.0f - fk) * (1.0f / 6000.0f));             // an operator past the top fades out
    float a = lv, b = lv;
    if (!(car & (1 << k))) { a *= msc * e0; b *= msc * e1; }       // a modulator: BRIGHT and the MOD EG
    if (sc > 0.0001f) {  // ex[k]: this operator's SCALING gain (1 at the note), falling at lam per second
      const float lam = sc * sqrtf(ratio) * key;
      a *= iv.ex[k]; iv.ex[k] *= 1.0f / (1 + lam * bt); b *= iv.ex[k];
    }
    lv0[k] = a; dlv[k] = (b - a) / n;
    incR[k] = 0; sa[k] = 0; sa2[k] = 0; sn[k] = 1;
  }
  for (int k = 0; k < 8; ++k) {
    if (!(smask & (1 << k))) continue;
    // the skirt, capped so the form's harmonics, each swung by the modulators (harmonic h by h times
    // the index), stay ~66 dB down by 20 kHz. room: how many harmonics fit
    float beta = 0, fm = 0;                                          // the index into it, the modulators' top
    for (int j = k + 1; j < 8; ++j)
      if (mod[j] & (1 << k)) { beta += std::max(lv0[j], lv0[j] + dlv[j] * n); fm = std::max(fm, fq[j]); }
    if (k == 7 && fbk > 0) { beta += fbk * std::max(lv0[7], lv0[7] + dlv[7] * n); fm = std::max(fm, fq[7]); }
    beta *= 3 * 1.3f * 6.2831853f;                                   // radians, three times over (the tails)
    // (RES: only its centre is modulated, as a sine operator at R times: the band rides on it)
    const float kmax = form == 3 ? (20000.0f - beta * fm) / std::max(1.0f, fq[k]) : 20000.0f / std::max(1.0f, fq[k] + beta * fm);
    const float room = form == 1 ? kmax - 1 : form == 2 ? (kmax - 1) * 0.5f : kmax - R;
    const float a_ = room < 1 ? 0.0f : std::min(askirt, expf(-6.2f / room));
    sa[k] = a_; sa2[k] = 1 + a_ * a_;
    if (form == 1) sn[k] = 1 - a_ * a_;
    else if (form == 2) {
      float s = (1 - a_) / (2 * sqrtf(std::max(1e-6f, a_)));       // where sin / (1 - 2a cos 2th + a^2) peaks
      sn[k] = s < 1 ? 4 * sqrtf(a_) * (1 - a_) : (1 + a_) * (1 + a_);  // 1 / the peak
    } else {
      sn[k] = (1 - a_) * (1 - a_);
      incR[k] = inc[k] * R;
      const float fade = Clamp01((24000.0f - R * fq[k]) * (1.0f / 6000.0f));  // the centre past the top
      lv0[k] *= fade; dlv[k] *= fade;
    }
  }
  int ncar = __builtin_popcount(car);
  const float cg = 0.6f / powf((float)ncar, 0.6f);
  // the filter: left LP (keys by half, the MOD EG up to 1.5 octaves), right HP, the middle off
  const float fv = v[3];
  const int fmode = fv < 0.47f ? 1 : fv > 0.53f ? 2 : 0;
  float g = 0, h = 0;
  const float kq = 1.2f;
  if (fmode) {
    float hz;
    if (fmode == 1) hz = 50.0f * exp2f(fv / 0.47f * 8.6f + 0.5f * ((float)note - 60.0f) / 12.0f + 1.5f * e1);
    else hz = 20.0f * exp2f((fv - 0.53f) / 0.47f * 9.0f);
    g = GTan(hz, 15.0f, 1);
    h = 1.0f / (1 + g * (g + kq));
  }
  // the operators at a level of nothing only turn (a modulator at 0 changes nothing, p. 37)
  int act = 0;
  for (int k = 0; k < 8; ++k) if (lv0[k] > 0 || dlv[k] != 0) act |= 1 << k;
  const float dl = (lvl - l0) / n;
  float ph[16];
  for (int k = 0; k < 16; ++k) ph[k] = iv.ph[k];
  float fb1 = iv.fb, fb2 = iv.prev2, s1 = iv.sv1, s2 = iv.sv2;
  auto run = [&](auto F) {  // one loop per FORM (the switch out of the inner loop)
    constexpr int form_ = decltype(F)::value;
    for (int i = 0; i < n; ++i) {
      float modin[8] = {0, 0, 0, 0, 0, 0, 0, 0}, s = 0, o8 = 0;
      for (int k = 7; k >= 0; --k) {  // op 8 first, down to op 1
        if (!(act & (1 << k))) continue;
        float pm = modin[k] * 1.3f;
        if (k == 7) pm += 0.5f * (fb1 + fb2) * fbk;
        const float p = ph[k] + pm;
        float y;
        if (form_ == 0 || !(smask & (1 << k))) y = Sin1(p);
        else {
          const float a2 = 2 * sa[k];
          if (form_ == 1) { float sp, cp; OpxSinCos(p, sp, cp); y = sp * sn[k] / (sa2[k] - a2 * cp); }
          else if (form_ == 2) { float sp = Sin1(p); y = sp * sn[k] / (sa2[k] - a2 * (1 - 2 * sp * sp)); }
          else {
            y = Sin1(ph[8 + k] + pm) * sn[k] / (sa2[k] - a2 * Sin1(ph[k] + 0.25f));
            ph[8 + k] += incR[k]; if (ph[8 + k] >= 1) ph[8 + k] -= floorf(ph[8 + k]);
          }
        }
        y *= lv0[k] + dlv[k] * (i + 1);
        if (k == 7) o8 = y;
        for (unsigned m = mod[k]; m; m &= m - 1) modin[__builtin_ctz(m)] += y;
        if (car & (1 << k)) s += y;
        ph[k] += inc[k]; if (ph[k] >= 1) ph[k] -= 1;
      }
      fb2 = fb1; fb1 = o8;
      float x = s * cg;
      if (fmode) {
        float hp = (x - (kq + g) * s1 - s2) * h;
        float bp = g * hp + s1; s1 = g * hp + bp;
        float lp = g * bp + s2; s2 = g * bp + lp;
        x = fmode == 1 ? lp : hp;
      }
      out[i] = x * (l0 + dl * (i + 1));
    }
  };
  switch (form) {
    case 0: run(std::integral_constant<int, 0>{}); break;
    case 1: run(std::integral_constant<int, 1>{}); break;
    case 2: run(std::integral_constant<int, 2>{}); break;
    default: run(std::integral_constant<int, 3>{});
  }
  for (int k = 0; k < 8; ++k) if (!(act & (1 << k))) { ph[k] += inc[k] * n; ph[k] -= floorf(ph[k]); }
  for (int k = 0; k < 16; ++k) iv.ph[k] = ph[k];
  iv.fb = fb1; iv.prev2 = fb2; iv.sv1 = s1; iv.sv2 = s2;
}
