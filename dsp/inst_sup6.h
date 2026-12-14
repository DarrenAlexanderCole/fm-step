// FM-STEP: SUP6, kind 19, engine 43. After the UDO Super 6 (Instruments/66e4297ca75f0eb7e730884b_UDO_Super6_Manual.pdf),
// written from its manual: one voice of it. Its heart is the two DDS oscillators and what they do to each
// other (exponential cross mod, hard sync that turns the cross mod round, the super oscillator), into the
// high-pass and the 4-pole low-pass with its three DRIVE settings.
//
// VOICE (VCF): FREQ (20 Hz .. 20 kHz), RES (self-oscillates at the top, p42), ENV (ENV 1 into the cutoff;
//   ENV 1 in INV mode closes it instead, p49), SHIFT + K3: DRIVE (OFF clean; 1 subtle saturation with
//   resonance compensation; 2 a healthy dose of overdrive, p41)
// DDS 1: WAVE (SINE, SAW, SQUARE, TRI, NOISE, ALT: a digital wave, p29), RANGE (64' .. 2', p29), SUPER (OFF, 1/2,
//   ON: the centroid oscillator and its six sisters; at 1/2 half the depth and the phases restart at the key,
//   p61-62), SHIFT: ALT WAVE (eight digital waves of our own in place of the 32 loadable ones)
// DDS 2: WAVE (SINE, SAW, SQUARE, TRI, NOISE, PULSE, p32), RANGE (SUB, 32' .. 2'; SUB is the panel's LFO range
//   with SUB OSC: a square an octave under DDS 1 in place of DDS 2, p35), TUNE (+/- 10 semitones, p32),
//   SHIFT: MODE (NORM, SYNC: DDS 2 restarts with DDS 1, X-FADE: DDS 1 below the split point, DDS 2 above, over
//   two octaves, p33). DDS 2's phase restarts at every key (p32); DDS 1 runs free.
// X-MOD: MIX (DDS 1 .. DDS 2 / SUB, both full at 12 o'clock; in X-FADE the split point, C4 at 12 o'clock, p38-39),
//   CROSS MOD (DDS 2 frequency-modulates DDS 1, exponentially; with SYNC the other way round, DDS 1 into the
//   synced DDS 2, "similar to wave folding or phase modulation", p64), PITCH ENV (ENV 1 into DDS 2's pitch:
//   the DDS Modulator's ENV 1 fader with its switch on DDS 2, the sync sweep, p61), SHIFT: DRIFT (each
//   voice's oscillators, filter and envelope a little off, and a slow wander, p63)
// PW/SWM: PW/DETUNE (DDS 2's pulse width; with SUPER on, the sisters' spread too, p63), PWM/SWM (LFO 1 into
//   both), LFO RATE (0.05 .. 20 Hz; HF 20 Hz .. 20 kHz; HF TRK a ratio to the key, +/- 3 octaves on the
//   semitones, p58-59), SHIFT: LFO WAVE (TRI, SQUARE, RANDOM, SAW; HF and HF TRK a sine, for audio-rate PWM / SWM)
// VCF: HPF (OFF, FIX at 150 / 300 / 500 Hz, TRK: an octave under the low-pass, the band-pass, p41),
//   KEYTRACK (OFF, 1/2, ON, around C4, p43), DDS 2 (DDS 2 into the cutoff at audio rate, p42),
//   SHIFT: DYNAMICS (OFF, 1/2, ON: velocity into the ENV amount, p45; the track does the loudness)
// ENV 1: ATTACK, DECAY (1 ms .. 10 s each, p47-48), SUSTAIN, SHIFT: MODE (NORM, INV, LOOP: attack and decay
//   over and over between SUSTAIN and the top while the key is down, p49). Its RELEASE is the AMP page's.
//   The AMP page is ENV 2 on the VCA (lvl here).
//
// Left out: the binaural voice. Each Super 6 "super voice" is two voices, left and right, each its own
// oscillators (LR PHASE turns LFO 1 between them; the super oscillator's sisters spread across the field).
// FM-STEP's voices are mono, so here the sisters sum in the middle. A track effect could bring it back: two
// copies of the track's sum, one through a short modulated delay, LFO-shifted left against right. Also left
// out: DDS 2 as an LFO and the audio input, LFO 1's DELAY / ONCE / RESET (it runs free in each voice and
// starts where the voice left it) and its VCF / VCA / pitch faders (the track's LFO page), LFO 2, ENV 1's
// attack / decay HOLD and KEYTRACK, ENV 2 into the filter, the fixed VCA envelopes, PORTAMENTO, the bender,
// the arpeggiator, sequencer, chorus, delay, mod matrix, MPE and loading user waveforms. The manual
// gives no curves: the cross mod's reach (4 octaves), the pitch env's (4 octaves), the sisters' spread
// (+/- 1 semitone at ON), the filter's ranges and drive stages, the HPF steps and slope (12 dB), the ALT
// waves and DRIFT's amounts are our choices. The Super 6's DDS runs at a very high rate without band
// limiting; here the oscillators run at twice the rate while they cross-modulate or sync (whenever the
// engine isn't at 1x), band-limited where they can be (polyBLEP, the wave mips), and go straight on into
// the oversampled filter, whose 8-pole Butterworth brings it all down: the cross mod's sidebands fold back
// about 10-15 dB less than at 1x. CROSS MOD is exponential, as the manual says, but divided by its
// mean so DDS 1 stays on its key (and on a whole ratio the cross mod stays harmonic): our choice.
//
// State: ph[0] DDS 1's centroid, ph[1..6] its sisters, ph[7] DDS 2, ph[8] the sub (half DDS 1's rate, kept in
// lock), ph[9] LFO 1; sh LFO 1's RANDOM value; prev2 DDS 2 held back a step (its sync jumps smoothed both
// sides); dr[0..3] this voice's DRIFT (DDS 1, DDS 2, cutoff, envelope times; set at the key); sv1 / sv2 the
// HPF; bl the 4-pole; os its oversampling; fresh (a new key: DDS 2 / SUPER 1/2 / HF TRK restart).
// ex[0] ENV 1's level, ex[1] DRIFT's slow wander, ex[2] the DC follower after DRIVE 2. exi[0] ENV 1's
// stage (0 attack, 1 decay / sustain), exi[1] 0x5536 while the scratch is SUP6's (a voice that last played
// another instrument starts clean).
#pragma once

static const int kSup6Magic = 0x5536;

// 2^x, quick (within 1e-4 relative; x in -16..16)
static inline float Sup6Exp2(float x) {
  x = std::max(-16.0f, std::min(16.0f, x));
  float xi = floorf(x), f = x - xi;
  float p = 1.0f + f * (0.69520f + f * (0.22606f + f * 0.07880f));
  union { float f; int32_t i; } u;
  u.i = ((int32_t)xi + 127) << 23;
  return p * u.f;
}
// a zero-delay filter's g/(1+g) at hz, os times the rate (tan by Pade: good to 1.3 rad)
static inline float Sup6G(float hz, int os) {
  float x = 3.14159265f * std::max(15.0f, std::min(hz, 0.42f * kSR)) / (kSR * os);
  float x2 = x * x;
  float g = x * (15.0f - x2) / (15.0f - 6.0f * x2);
  return g / (1 + g);
}
// a soft clip, tanh-like (Pade 3/2, exactly 1 from |x| 3): the filter's stages, cheaper than FastTanh at 4x
static inline float Sup6Sat(float x) {
  x = std::max(-3.0f, std::min(3.0f, x));
  float x2 = x * x;
  return x * (27.0f + x2) / (27.0f + 9.0f * x2);
}
// the ALT waves: places in WAVY's tables (g_wy): VOX A, VOX O, RESO, ORGAN, GLASS, SYNC, DIGI 1, DIGI 2
static const int kSup6Alt[8][2] = {{2, 0}, {2, 24}, {1, 16}, {3, 31}, {4, 20}, {5, 20}, {7, 5}, {7, 26}};
static inline float Sup6Alt(int a, int mip, float ph) {
  const float* t = g_wy[kSup6Alt[a][0]][kSup6Alt[a][1]][mip];
  float x = ph * kWyLen;
  int i = (int)x;
  float f = x - i;
  return t[i] + f * (t[i + 1] - t[i]);
}
// DDS 1's wave (0 SINE, 1 SAW, 2 SQUARE, 3 TRI, 5 ALT; NOISE is done by the caller)
static inline float Sup6W1(int w, int alt, int mip, float ph, float dt) {
  switch (w) {
    case 0: return Sin1(ph);
    case 1: return ShapeSaw(ph, dt);
    case 2: return ShapePulse(ph, dt, 0.5f);
    case 3: return ShapeTri(ph);
    default: return Sup6Alt(alt, mip, ph);
  }
}
// DDS 2's wave (0 SINE, 1 SAW, 2 SQUARE, 3 TRI, 5 PULSE; NOISE by the caller), band-limited and not (the sync jump)
static inline float Sup6W2(int w, float ph, float dt, float pw) {
  switch (w) {
    case 0: return Sin1(ph);
    case 1: return ShapeSaw(ph, dt);
    case 2: return ShapePulse(ph, dt, 0.5f);
    case 3: return ShapeTri(ph);
    default: return ShapePulse(ph, dt, pw);
  }
}
static inline float Sup6N2(int w, float ph, float pw) {
  float q;
  switch (w) {
    case 0: return Sin1(ph);
    case 1: q = ph + 0.5f; q -= floorf(q); return 2 * q - 1;
    case 2: return ph < 0.5f ? 1.0f : -1.0f;
    case 3: return ShapeTri(ph);
    case 4: return 0;
    default: return (ph < pw ? 1.0f : -1.0f) - (2 * pw - 1);
  }
}
// exponential FM raises the carrier's average pitch: the mean of 2^(d y) over the modulator's wave (w as
// DDS 2's; 6 the sub's square), so dividing by it keeps DDS 1 on its key and the cross mod harmonic
static inline float Sup6FmMean(int w, float d, float pw) {
  const float L = d * 0.69314718f;
  switch (w) {
    case 0: {  // sine: I0(L)
      float q = 0.25f * L * L, t = 1, s = 1;
      for (int k = 1; k < 9; ++k) { t *= q / (float)(k * k); s += t; }
      return s;
    }
    case 1: case 3: case 4: return L > 1e-4f ? 0.5f * (Sup6Exp2(d) - Sup6Exp2(-d)) / L : 1.0f;  // uniform
    case 5: return pw * Sup6Exp2(d * (2 - 2 * pw)) + (1 - pw) * Sup6Exp2(-d * 2 * pw);       // the pulse
    default: return 0.5f * (Sup6Exp2(d) + Sup6Exp2(-d));                                       // square
  }
}

static void SUP6NoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (iv.exi[1] != kSup6Magic) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 3; ++i) iv.ex[i] = 0;
    iv.exi[0] = 0;
    iv.exi[1] = kSup6Magic;
    iv.sh = 0; iv.prev2 = 0; iv.sv1 = iv.sv2 = 0;
  }
  if (restart) {
    iv.exi[0] = 0;  // ENV 1 attacks from where it is
    for (int i = 0; i < 4; ++i) iv.dr[i] = iv.Rnd() * 2 - 1;
    iv.ph[7] = 0; iv.prev2 = 0;              // DDS 2 restarts at every key (p32)
    iv.ph[8] = 0.5f * iv.ph[0];              // the sub stays locked to DDS 1 (which runs free)
  }
}

static void SUP6Render(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* D1 = P.x[0];
  const float* D2 = P.x[1];
  const float* XM = P.x[2];
  const float* PW = P.x[3];
  const float* VF = P.x[4];
  const float* E1 = P.x[5];
  auto step = [](float u, int k) { return std::max(0, std::min(k - 1, (int)lrintf(Clamp01(u) * (k - 1)))); };
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  const int w1 = step(D1[0], 6), super = step(D1[2], 3), alt = step(D1[3], 8);
  const int w2 = step(D2[0], 6), r2 = step(D2[1], 6), mode = step(D2[3], 3);
  const bool sub = r2 == 0, sync = mode == 1 && !sub, xfade = mode == 2;
  const int lw = step(PW[3], 6), hpf = step(VF[0], 5), kt = step(VF[1], 3), dyn = step(VF[3], 3);
  const int emode = step(E1[3], 3);
  const float drift = Clamp01(XM[3]);

  // a new key: SUPER 1/2 restarts DDS 1 and its sisters, HF TRK restarts LFO 1
  if (iv.fresh) {
    iv.fresh = false;
    if (super == 1) { for (int i = 0; i < 7; ++i) iv.ph[i] = 0; iv.ph[8] = 0; }
    if (lw == 5) iv.ph[9] = 0;
  }

  // DRIFT: a slow wander on top of this voice's offsets
  iv.ex[1] += (iv.Rnd() - 0.5f) * 0.05f - iv.ex[1] * 0.002f;
  const float wnd = iv.ex[1] * drift * 0.5f;

  // pitches (semitones from the key)
  const float base = (float)note + pc;
  const float st1 = (float)(step(D1[1], 6) - 3) * 12 + iv.dr[0] * drift * drift * 0.8f + wnd;
  const float st2 = (float)(r2 - 3) * 12 + TuneSemis(D2[2], 10) + iv.dr[1] * drift * drift * 0.8f - 0.7f * wnd;
  // CROSS MOD (octaves of exponential FM), PITCH ENV (semitones, up; down in INV)
  const float xm = Clamp01(XM[1]), dep = 4.0f * xm * xm;
  const float pe = Clamp01(XM[2]), pest = 48.0f * pe * pe * (emode == 1 ? -1.0f : 1.0f);

  // the oscillators at 2x while they cross-modulate or sync (whenever the engine isn't at 1x), else 1x
  const int orate = os > 1 && (dep > 0 || sync) ? 2 : 1;
  const float odt = dtS / orate;
  const float f1 = NoteHz(base + st1), f2 = NoteHz(base + st2);
  const float i1 = f1 * odt, i2 = f2 * odt;

  // the super oscillator: the sisters' spread (semitones at full detune), their offsets and level
  static const float kSis[6] = {-1.0f, -0.62f, -0.27f, 0.25f, 0.6f, 1.0f};
  const float sspread = super == 2 ? 1.0f : 0.5f;
  const float sg = super ? 0.7f : 0.0f, snorm = 1.0f / (1 + 6 * sg * 0.32f);

  // the ALT wave's mip, for the highest the cross mod takes it
  int mip = 0;
  if (w1 == 5) {
    float hmax = 0.45f / std::max(1e-6f, i1 * Sup6Exp2(dep) * (super ? 1.06f : 1.0f));
    while (mip < kWyMips - 1 && (kWyH >> mip) > hmax) ++mip;
  }

  // the mixer: MIX, or X-FADE's split (C1 .. C7, C4 at 12 o'clock, two octaves wide)
  float ga, gb;
  if (xfade) {
    float t = Clamp01(((float)note - (24.0f + 72.0f * Clamp01(XM[0])) + 12.0f) / 24.0f);
    ga = cosf(1.5707963f * t); gb = sinf(1.5707963f * t);
  } else {
    float m = Clamp01(XM[0]);
    ga = std::min(1.0f, 2 * (1 - m)); gb = std::min(1.0f, 2 * m);
  }

  // LFO 1
  const float lr = Clamp01(PW[2]);
  float linc;
  if (lw < 4) linc = 0.05f * powf(400.0f, lr) * dtS;                 // 0.05 .. 20 Hz
  else if (lw == 4) linc = 20.0f * powf(1000.0f, lr) * dtS;          // HF 20 Hz .. 20 kHz
  else linc = NoteHz(base + TuneSemis(lr, 36)) * dtS;                // HF TRK
  linc = std::min(linc, 0.45f);
  const float pwk = Clamp01(PW[0]), pwmk = Clamp01(PW[1]);

  // ENV 1 (1 ms .. 10 s; its release the AMP page's), DRIFT stretches it
  const float ts = Sup6Exp2(iv.dr[3] * drift * 0.6f);
  const float atk = 0.001f * powf(10000.0f, Clamp01(E1[0])) * ts, dec = 0.001f * powf(10000.0f, Clamp01(E1[1])) * ts;
  const float sus = Clamp01(E1[2]), rel = std::max(0.001f, P.r) * ts;
  const float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec), kr = expf(-6.9f * dtS / rel);
  const float lthr = sus + 0.01f * (1 - sus) + 1e-4f;
  const float esg = emode == 1 ? -1.0f : 1.0f;

  // the low-pass: FREQ, KEYTRACK, ENV (DYNAMICS), DRIFT, DDS 2 at audio rate
  const float fbase = 20.0f * powf(1000.0f, Clamp01(v[0] + P.v1_mod))
                    * Sup6Exp2(0.5f * kt * (base - 60.0f) / 12.0f + iv.dr[2] * drift * 0.7f);
  const float ev = Clamp01(v[2]);
  const float vs = dyn == 0 ? 1.0f : dyn == 1 ? 1 - 0.5f * (1 - vel) : vel;
  const float eoct = 9.0f * ev * sqrtf(ev) * vs * esg;
  const float dfm = 4.0f * VF[2] * VF[2];
  const float res = Clamp01(v[1]);
  const float k = 4.25f * res;
  const int drv = step(v[3], 3);
  static const float kPre[3] = {0.55f, 1.0f, 3.2f}, kComp[3] = {0.0f, 0.75f, 0.4f};
  const float pin = kPre[drv] * (1 + kComp[drv] * k);  // the input level, and what goes round the feedback
  // the HPF: a fixed corner, or an octave under the low-pass (TRK)
  static const float kHp[5] = {0, 150, 300, 500, 0};

  auto stage = [&](float x, float G) {  // the 4-pole and DRIVE, at 1x or oversampled
    BassLadder& L = iv.bl;
    float u = Sup6Sat(x * pin - k * Sup6Sat(L.y));
    float vv = u;
    for (int j = 0; j < 4; ++j) {
      float d = (vv - L.s[j]) * G;
      float lp = d + L.s[j];
      L.s[j] = lp + d;
      vv = lp;
    }
    L.y = vv;
    switch (drv) {
      case 0: return vv * 2.6f;
      case 1: return Sup6Sat(vv * 1.5f) * 1.05f;
      default: return (Sup6Sat(vv * 2.6f + 0.2f) - 0.19766f) * 0.8f;
    }
  };

  // the HPF (12 dB, ahead of the low-pass, p40), at the oscillators' rate
  auto hpass = [&](float x, float gg) {
    float h = 1.0f / (1 + gg * (gg + 1.41421356f));
    float hp = (x - (1.41421356f + gg) * iv.sv1 - iv.sv2) * h;
    float bp = gg * hp + iv.sv1;
    iv.sv1 = gg * hp + bp;
    float lp = gg * bp + iv.sv2;
    iv.sv2 = gg * bp + lp;
    return hp;
  };
  auto gplain = [](float G) { return G / (1 - G); };   // back from g/(1+g) to g
  const float hpg0 = hpf >= 1 && hpf <= 3 ? gplain(Sup6G(kHp[hpf], orate)) : 0;
  const bool perS = lw >= 4 && pwmk > 0;                // HF PWM / SWM moves every sample; LF once a block
  const OsCoef* dc = g_osc[os == 4];
  const int spr = std::max(1, os / orate);              // the filter's steps for each of the oscillators'

  float sinc[6] = {}, fmc = 1, pw = 0.5f;
  for (int i = 0; i < n; ++i) {
    // LFO 1: TRI (bipolar), SQUARE and SAW (positive, p58), RANDOM (bipolar, a new value each cycle), HF sine
    iv.ph[9] += linc;
    if (iv.ph[9] >= 1) { iv.ph[9] -= 1; iv.sh = iv.Rnd() * 2 - 1; }
    float lfo;
    switch (lw) {
      case 0: lfo = ShapeTri(iv.ph[9]); break;
      case 1: lfo = iv.ph[9] < 0.5f ? 1.0f : 0.0f; break;
      case 2: lfo = iv.sh; break;
      case 3: lfo = iv.ph[9]; break;
      default: lfo = Sin1(iv.ph[9]);
    }
    // ENV 1
    float& e = iv.ex[0];
    if (!gate) e *= kr;
    else if (iv.exi[0] == 0) { e += (1.25f - e) * ka; if (e >= 1) { e = 1; iv.exi[0] = 1; } }
    else { e = sus + (e - sus) * kd; if (emode == 2 && e < lthr) iv.exi[0] = 0; }
    // PW (50 % .. 5 %) and the sisters' detune, both moved by LFO 1
    if (i == 0 || perS) {
      const float pwm = Clamp01(pwk + pwmk * lfo);
      pw = 0.5f - 0.45f * pwm;
      const float sdet = pwm * pwm * sspread;
      if (super) for (int s = 0; s < 6; ++s) sinc[s] = i1 * Sup6Exp2(kSis[s] * sdet / 12.0f);
      fmc = dep > 0 && !sync ? 1.0f / Sup6FmMean(sub ? 6 : w2, dep, pw) : 1.0f;
    }
    const float j2 = pest != 0 ? i2 * Sup6Exp2(pest * e / 12.0f) : i2;
    const float envo = eoct * e;
    const float hpg = hpf == 4 ? gplain(Sup6G(0.5f * fbase * Sup6Exp2(envo), orate)) : hpg0;

    float xs[2], y2m = 0;
    for (int r = 0; r < orate; ++r) {
      float a, b, y2;
      if (!sync) {
        // DDS 2 (or the sub) first: it modulates DDS 1
        if (sub) y2 = iv.ph[8] < 0.5f ? 1.0f : -1.0f;
        else {
          float d2 = std::min(j2, 0.45f);
          y2 = w2 == 4 ? iv.Rnd() * 2 - 1 : Sup6W2(w2, iv.ph[7], d2, pw);
          iv.ph[7] += d2; if (iv.ph[7] >= 1) iv.ph[7] -= 1;
        }
        float fm = dep > 0 ? Sup6Exp2(dep * y2) * fmc : 1.0f;
        float d1 = std::min(i1 * fm, 0.45f);
        if (w1 == 4) a = iv.Rnd() * 2 - 1;
        else {
          a = Sup6W1(w1, alt, mip, iv.ph[0], d1);
          if (super) {
            float ss = 0;
            for (int s = 0; s < 6; ++s) {
              float ds = std::min(sinc[s] * fm, 0.45f);
              ss += Sup6W1(w1, alt, mip, iv.ph[1 + s], ds);
              iv.ph[1 + s] += ds; if (iv.ph[1 + s] >= 1) iv.ph[1 + s] -= 1;
            }
            a = (a + sg * ss) * snorm;
          }
        }
        iv.ph[0] += d1; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
        if (sub) {
          float ds = 0.5f * d1;
          y2 = ShapePulse(iv.ph[8], ds, 0.5f);
          iv.ph[8] += ds; if (iv.ph[8] >= 1) iv.ph[8] -= 1;
        }
        b = y2;
      } else {
        // SYNC: DDS 1 sets the pitch; it frequency-modulates DDS 2, which restarts as DDS 1 comes round
        float d1 = std::min(i1, 0.45f);
        float y1c = w1 == 4 ? iv.Rnd() * 2 - 1 : Sup6W1(w1, alt, mip, iv.ph[0], d1);
        a = y1c;
        if (super && w1 != 4) {
          float ss = 0;
          for (int s = 0; s < 6; ++s) {
            float ds = std::min(sinc[s], 0.45f);
            ss += Sup6W1(w1, alt, mip, iv.ph[1 + s], ds);
            iv.ph[1 + s] += ds; if (iv.ph[1 + s] >= 1) iv.ph[1 + s] -= 1;
          }
          a = (a + sg * ss) * snorm;
        }
        iv.ph[0] += d1;
        bool wrap = iv.ph[0] >= 1;
        if (wrap) iv.ph[0] -= 1;
        float d2 = std::min(j2 * (dep > 0 ? Sup6Exp2(dep * y1c) : 1.0f), 0.45f);
        float p2old = iv.ph[7];
        iv.ph[7] += d2;
        float jump = 0, frac = 0;
        if (wrap) {
          frac = iv.ph[0] / d1;
          float pr = p2old + d2 * (1 - frac); pr -= floorf(pr);
          jump = Sup6N2(w2, 0, pw) - Sup6N2(w2, pr, pw);
          iv.ph[7] = d2 * frac;
        }
        if (iv.ph[7] >= 1) iv.ph[7] -= floorf(iv.ph[7]);
        y2 = w2 == 4 ? iv.Rnd() * 2 - 1 : Sup6W2(w2, iv.ph[7], d2, pw);
        float bo = iv.prev2;
        if (jump != 0) { bo += 0.5f * jump * frac * frac; y2 -= 0.5f * jump * (1 - frac) * (1 - frac); }
        iv.prev2 = y2;
        b = bo;
      }
      y2m = b;
      float x = (a * ga + b * gb) * 0.5f + (iv.Rnd() - 0.5f) * 1e-4f;  // a breath, so RES at the top starts singing
      xs[r] = hpf ? hpass(x, hpg) : x;
    }
    // the low-pass, its cutoff every sample (ENV 1 can loop at audio rates; DDS 2 modulates it). The
    // oscillators' steps are stepped up to the filter's rate by straight lines; one 8-pole Butterworth
    // takes it all back down (Os4's way, with the oscillators at 1x or 2x).
    const float G = Sup6G(fbase * Sup6Exp2(envo + dfm * y2m), os);
    float y = 0;
    if (os == 1) y = stage(xs[0], G);
    else {
      float xp = iv.os.xp;
      for (int r = 0; r < orate; ++r) {
        float d = (xs[r] - xp) * ((float)orate / os);
        for (int j = 1; j <= spr; ++j) y = iv.os.dn.Process(stage(xp + d * j, G), dc);
        xp = xs[r];
      }
      iv.os.xp = xp;
    }
    if (drv == 2) { iv.ex[2] += 0.0015f * (y - iv.ex[2]); y -= iv.ex[2]; }
    out[i] = y * 0.5f * (l0 + dl * (i + 1));
  }
}
