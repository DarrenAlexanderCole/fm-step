// FM-STEP: JP08, kind 24, engine 48. After the Roland JP-08 (the Boutique Jupiter-8, Instruments/JP-08_e02_w.pdf),
// written from its one-sheet manual and what the Jupiter-8's panel does: one voice of it (the track's VOICES
// knob makes it polyphonic). Nothing of Roland's firmware or circuits is copied.
//
// VOICE (VCF): CUTOFF (16 Hz .. 20 kHz), RES (the 24 dB sings at the top), ENV MOD (bipolar: right opens,
//   left is the envelope's polarity switch turned over: it closes, and ENV-1 runs upside down wherever it
//   goes), SHIFT + K3: SLOPE (-12 dB / -24 dB, the panel's SLOPE switch)
// VCO-1: RANGE (64' 32' 16' 8' 4' 2'), WAVE (SINE, TRI, SAW, PULSE, SQUARE, NOISE), CROSS MOD (VCO-2's wave
//   into VCO-1's frequency: "metallic sounds"), SHIFT: PULSE WIDTH (the PWM slider: with PWM on MAN the
//   width, on LFO / ENV-1 the depth; it moves both VCOs' PULSE)
// VCO-2: RANGE (LOW, 64' .. 2'), WAVE, TUNE (+/- 7 semitones, fine near the middle), SHIFT: SYNC (VCO-2
//   restarts with VCO-1, the manual's way round)
// VCO MOD: LFO MOD, ENV MOD (ENV-1, up to +3 octaves), FREQ MOD (which VCO they move: 1, 2, 1+2),
//   SHIFT: PWM (MAN, LFO, ENV-1)
// MIX + VCF: SOURCE MIX (left VCO-1, right VCO-2; both at 0.7 in the middle), HPF (the non-resonant high-pass,
//   off at 0), KEY FOLLOW (bipolar as the JP-08's slider: middle none, up the cutoff rises with the keys,
//   down it falls), SHIFT: VCF ENV (ENV-1, ENV-2: the AMP page)
// ENV-1: A, D, S, SHIFT: R (1 ms .. 5 s attack, 2 ms .. 10 s decay / release; the attack starts from where it is)
// LFO: RATE (0.1 .. 30 Hz), DELAY TIME (0 .. 3 s to full depth, from the key), VCF LFO MOD, SHIFT: WAVE (SINE,
//   TRI, SAW down, SQUARE, RANDOM, NOISE). The AMP page is ENV-2 into the VCA (lvl here).
//
// Left out: the arpeggiator, the step sequencer, the chorus / delay effects, DUAL (upper / lower) and
// SOLO / UNISON (the track's voices and UNISON), portamento, octave shift, the VCA's LFO MOD (tremolo:
// the track's LFO page) and the envelopes' KEY FOLLOW (ENV-2 is the AMP page's; no knob left for ENV-1's).
// The sheet gives no curves or ranges: every time and frequency range, the cross mod (linear FM through
// zero, VCO-2 held back a sample, index up to 6), the LOW range (VCO-2 off the keys, 0.1 .. 30 Hz by TUNE),
// the pulse widths (MAN 50 % .. 4 %), the SOURCE MIX law, the HPF corner (20 Hz .. 2 kHz, one pole),
// the two slopes (the 24 dB a ladder of four, a little of the input around the loop; the 12 dB a
// state-variable whose band is soft-limited, so it rings at the top but stays bounded), the small per-voice
// tuning offsets (+/- 2 cents a VCO) and the LFO restarting at each key (the Jupiter's runs free, one for
// all voices) are our choices.
//
// State: ph[0] VCO-1, ph[1] VCO-2, ph[2] the LFO; bl (s[4], y) the 24 dB; sv1 / sv2 the 12 dB; os the
// oversampling; dr[0..1] this voice's VCO offsets (set at the note). ex[0] ENV-1 level, ex[1] VCO-2 held
// back a sample (cross mod reads it; sync jumps are smoothed both sides), ex[2] the HPF's state, ex[3] the
// LFO's RANDOM step, ex[4] the LFO's NOISE value. exi[0] ENV-1 stage (0 attack, 1 decay / sustain), exi[4]
// 0x1A08 while the scratch is JP08's (a voice that last played another instrument starts clean).
#pragma once

// one VCO wave: 0 SINE, 1 TRI, 2 SAW, 3 PULSE (width pw), 4 SQUARE, 5 NOISE. dt <= 0 gives the naive wave.
static inline float JP08Wave(int w, float p, float dt, float pw, InstVoice& iv) {
  switch (w) {
    case 0: return Sin1(p);
    case 1: return 1 - 4 * fabsf(p - 0.5f);
    case 2: return 2 * p - 1 - (dt > 0 ? Blep(p, dt) : 0);
    case 3: case 4: {
      float q = w == 4 ? 0.5f : pw;
      if (dt > 0) return ShapePulse(p, dt, q) * 0.9f;
      return ((p < q ? 1.0f : -1.0f) - (2 * q - 1)) * 0.9f;
    }
  }
  return (iv.Rnd() * 2 - 1) * 0.8f;
}

static inline int JP08Step(float u, int n) { return std::max(0, std::min(n - 1, (int)lrintf(Clamp01(u) * (n - 1)))); }

static void JP08NoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel;
  if (iv.exi[4] != 0x1A08) {  // the voice last played another instrument: its scratch and filters aren't ours
    for (int i = 0; i < 6; ++i) iv.ex[i] = 0;
    iv.exi[0] = 0;
    iv.bl = BassLadder();
    iv.sv1 = iv.sv2 = 0;
    iv.exi[4] = 0x1A08;
  }
  if (restart) {
    iv.exi[0] = 0;  // ENV-1 attacks from where it is
    iv.dr[0] = iv.Rnd() * 2 - 1;
    iv.dr[1] = iv.Rnd() * 2 - 1;
    if (!legato) { iv.ph[2] = 0; iv.ex[3] = iv.Rnd() * 2 - 1; }  // the LFO (and its DELAY) start at the key
  }
}

static void JP08Render(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel;
  const float dtS = 1.0f / kSR;
  const float bt = n * dtS;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* O1 = P.x[0];
  const float* O2 = P.x[1];
  const float* VM = P.x[2];
  const float* MX = P.x[3];
  const float* E1 = P.x[4];
  const float* LF = P.x[5];
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  // the LFO (a value per block), faded in over DELAY TIME from the key
  const float lhz = 0.1f * powf(300.0f, Clamp01(LF[0]));
  const int lw = JP08Step(LF[3], 6);
  const float ph0 = iv.ph[2];
  iv.ph[2] += lhz * bt;
  const bool lwrap = iv.ph[2] >= 1;
  iv.ph[2] -= floorf(iv.ph[2]);
  if (lwrap) iv.ex[3] = iv.Rnd() * 2 - 1;
  iv.ex[4] = iv.Rnd() * 2 - 1;
  float lfo;
  {
    float p = 0.5f * (ph0 + (lwrap ? iv.ph[2] + 1 : iv.ph[2]));
    p -= floorf(p);
    switch (lw) {
      case 0: lfo = Sin1(p); break;
      case 1: lfo = 1 - 4 * fabsf(p - 0.5f); break;
      case 2: lfo = 1 - 2 * p; break;
      case 3: lfo = p < 0.5f ? 1.0f : -1.0f; break;
      case 4: lfo = iv.ex[3]; break;
      default: lfo = iv.ex[4];
    }
  }
  const float dly = 3.0f * LF[1] * LF[1];
  lfo *= dly < 0.005f ? 1.0f : Clamp01(iv.t / dly);

  // ENV-1 (ADSR; the attack aims past the top), its polarity from ENV MOD's side
  const float atk = 0.001f * powf(5000.0f, E1[0]), dec = 0.002f * powf(5000.0f, E1[1]);
  const float sus = E1[2], rel = 0.002f * powf(5000.0f, E1[3]);
  const float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec), kr = expf(-6.9f * dtS / rel);
  const float e0 = iv.ex[0];
  for (int i = 0; i < n; ++i) {
    float& e = iv.ex[0];
    if (!gate) e *= kr;
    else if (iv.exi[0] == 0) { e += (1.25f - e) * ka; if (e >= 1) { e = 1; iv.exi[0] = 1; } }
    else e = sus + (e - sus) * kd;
  }
  const float e1 = iv.ex[0];
  const float em = (v[2] - 0.5f) * 2;          // ENV MOD, -1..1
  const bool inv = em < 0;
  const float pe0 = inv ? 1 - e0 : e0, pe1 = inv ? 1 - e1 : e1;  // ENV-1 through its polarity switch

  // VCO MOD: LFO and ENV-1 into VCO-1, VCO-2 or both; the pulse width
  const int fdst = JP08Step(VM[2], 3);
  const float lmod = 12.0f * VM[0] * VM[0] * lfo;
  const float emA = 36.0f * VM[1] * VM[1];
  const float m0 = lmod + emA * pe0, m1 = lmod + emA * pe1;
  const int pwm = JP08Step(VM[3], 3);
  float pw;
  switch (pwm) {
    case 1: pw = 0.5f - 0.46f * Clamp01(O1[3] * (0.5f + 0.5f * lfo)); break;     // LFO
    case 2: pw = 0.5f - 0.46f * Clamp01(O1[3] * 0.5f * (pe0 + pe1)); break;      // ENV-1
    default: pw = 0.5f - 0.46f * Clamp01(O1[3]);                                 // MAN
  }

  // the VCOs' pitches at the block's two ends
  static const float kRng[6] = {-36, -24, -12, 0, 12, 24};
  const int w1 = JP08Step(O1[1], 6), w2 = JP08Step(O2[1], 6);
  const float r1 = kRng[JP08Step(O1[0], 6)];
  const int r2i = JP08Step(O2[0], 7);
  const bool low = r2i == 0;
  const float tu = (Clamp01(O2[2]) - 0.5f) * 2, tune = 7.0f * tu * fabsf(tu);
  const float b1 = (float)note + pc + r1 + 0.02f * iv.dr[0];
  const float b2 = (float)note + pc + (low ? 0 : kRng[r2i - 1]) + tune + 0.02f * iv.dr[1];
  auto inc = [&](float p) { return std::min(NoteHz(p) * dtS, 0.45f); };
  const bool m1on = fdst != 1, m2on = fdst != 0;
  const float a1 = inc(b1 + (m1on ? m0 : 0)), z1 = inc(b1 + (m1on ? m1 : 0));
  float a2, z2;
  if (low) {  // LOW: VCO-2 off the keys, a slow wave for CROSS MOD (TUNE sets it, 0.1 .. 30 Hz)
    const float hz = 0.1f * powf(300.0f, Clamp01(O2[2])) * exp2f((m2on ? lmod : 0) / 12.0f);
    a2 = z2 = std::min(hz * dtS, 0.45f);
  } else { a2 = inc(b2 + (m2on ? m0 : 0)); z2 = inc(b2 + (m2on ? m1 : 0)); }
  const float da1 = (z1 - a1) / n, da2 = (z2 - a2) / n;
  const float xm = 6.0f * O1[2] * O1[2];       // CROSS MOD: the index (linear FM, through zero)
  const bool sync = O2[3] >= 0.5f && !low;
  const float mix = Clamp01(MX[0]);
  const float g1 = std::min(1.0f, 1.4f * (1 - mix)), g2 = std::min(1.0f, 1.4f * mix);  // 0.7 each in the middle

  // the HPF (one pole, not resonant)
  const float hpHz = 20.0f * powf(100.0f, Clamp01(MX[1]));
  const float hg = GTan(hpHz, 10.0f, 1), hga = hg / (1 + hg);
  const bool hpOn = MX[1] > 0.004f;

  // the VCF: CUTOFF, KEY FOLLOW (around C4), ENV MOD (ENV-1 or ENV-2), LFO MOD
  const bool four = v[3] >= 0.5f;
  const bool env2 = MX[3] >= 0.5f;
  const float eo = 8.0f * em * em * (inv ? -1.0f : 1.0f);  // octaves at full; left: down
  const float f0e = env2 ? l0 : e0, f1e = env2 ? lvl : e1;
  const float kf = (Clamp01(MX[2]) - 0.5f) * 2;
  const float fcb = 16.0f * exp2f(10.3f * Clamp01(v[0]) + kf * ((float)note - 60.0f) / 12.0f + 4.0f * LF[2] * LF[2] * lfo);
  const float gc0 = GTan(fcb * exp2f(eo * f0e), 12.0f, os), gc1 = GTan(fcb * exp2f(eo * f1e), 12.0f, os);
  const float dg = (gc1 - gc0) / n;
  const float res = Clamp01(v[1]);
  const float k4 = 4.4f * powf(res, 1.2f);     // past ~4 the ladder sings
  const float kq = std::max(0.02f, 2.0f - 2.0f * powf(res, 0.7f));
  const float mk = 1.0f + 0.32f * k4;          // the ladder's level as resonance thins the low end

  auto stage = [&](float x, float g) {
    if (four) return iv.bl.ProcessOs(x, g / (1 + g), k4, 0.4f) * mk;
    float h = 1.0f / (1 + g * (g + kq));
    float hp = (x - (kq + g) * iv.sv1 - iv.sv2) * h;
    float bp = g * hp + iv.sv1;
    bp = 1.4f * FastTanh(bp * (1.0f / 1.4f));
    iv.sv1 = g * hp + bp;
    float lp = g * bp + iv.sv2;
    iv.sv2 = g * bp + lp;
    return lp;
  };

  float f1 = a1, f2 = a2;
  for (int i = 0; i < n; ++i) {
    f1 += da1; f2 += da2;
    const float bo = iv.ex[1];                 // VCO-2, a sample back
    // VCO-1, its frequency moved by VCO-2 (CROSS MOD); it may run backwards for a moment
    float fi = f1;
    if (xm > 0.0005f) fi = std::max(-0.45f, std::min(0.45f, f1 * (1 + xm * bo)));
    iv.ph[0] += fi;
    bool wrap = false;
    float frac = 0;
    if (iv.ph[0] >= 1) { iv.ph[0] -= 1; wrap = true; frac = fi > 0 ? std::min(1.0f, iv.ph[0] / fi) : 0; }
    else if (iv.ph[0] < 0) iv.ph[0] += 1;
    const float a = JP08Wave(w1, iv.ph[0], fi > 0 ? fi : 0, pw, iv);
    // VCO-2, restarted by VCO-1 (SYNC): the jump smoothed over the sample either side
    float p2old = iv.ph[1];
    iv.ph[1] += f2;
    float jump = 0;
    if (sync && wrap) {
      float pr = p2old + f2 * (1 - frac); pr -= floorf(pr);
      jump = JP08Wave(w2, 0, 0, pw, iv) - JP08Wave(w2, pr, 0, pw, iv);
      if (w2 == 5) jump = 0;
      iv.ph[1] = f2 * frac;
    }
    if (iv.ph[1] >= 1) iv.ph[1] -= 1;
    float b = JP08Wave(w2, iv.ph[1], low ? 0 : f2, pw, iv);
    float bout = bo;
    if (jump != 0) { bout += 0.5f * jump * frac * frac; b -= 0.5f * jump * (1 - frac) * (1 - frac); }
    iv.ex[1] = b;
    float x = (a * g1 + (low ? 0 : bout * g2)) * 0.5f + (iv.Rnd() - 0.5f) * 1e-4f;  // LOW: heard only as CROSS MOD
    if (hpOn) { float vv = (x - iv.ex[2]) * hga; float lp = vv + iv.ex[2]; iv.ex[2] = lp + vv; x -= lp; }
    const float g = gc0 + dg * (i + 1);
    float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return stage(u, g); }) : stage(x, g);
    out[i] = 0.75f * FastTanh(y * 1.1f) * (l0 + dl * (i + 1));
  }
}
