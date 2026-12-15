// FM-STEP: STRX, kind 23, engine 47. After the Erica Synths SYNTRX II (Instruments/998723.pdf), Erica's
// re-imagination of the EMS Synthi AKS, written from its user manual: one voice of it (the track's VOICES
// knob makes it polyphonic; the SYNTRX itself is monophonic, high note priority, p24).
//
// The SYNTRX is a patch matrix: 16 sources x 16 destinations, every pin at gain 1, 0.7 or 0.3 (p14-16).
// That can't be knobs, so here the sources keep their own panels (their LEVEL knobs feed the output, as
// a pin to CH 1 would) and eight of the matrix's routes are pins on two pages, each a depth 0..1.
//
// VOICE (FILTER, p8): LPF (20 Hz .. 20 kHz), RESONANCE (0-10; from 7 it sings a sine, p8), HPF (10 Hz ..
//   10 kHz, in series before it: both together are a band-pass, p8), SHIFT + K3: DRIFT (the Synthi AKS's
//   instability, which the SYNTRX II's "perfectly stable" oscillators lose: each voice's oscillators and
//   filter wander, slowly, apart)
// OSC 1 (p6): SHAPE (bipolar: the sine from inverted sharkfin through sine to sharkfin, and the pulse
//   from narrow through square to narrow), SINE (level), PULSE (level), SHIFT: OCTAVE (-3 .. +3)
// OSC 2 (p7): SHAPE (the pulse narrows and the saw spreads into a super saw), SAW, PULSE, SHIFT: TUNE (+/- 2
//   octaves from OSC 1, resting on the semitones)
// OSC 3 (p8): RATE (0.05 .. 500 Hz: an LFO into the audio range; it runs free, not on the keys), SHAPE
//   (triangle .. ramp), NOISE (the noise generator's level, p8), SHIFT: COLOUR (LOW .. white .. HIGH)
// TRAPEZOID (p10): ATTACK (6 .. 850 ms), ON (0 .. 1.5 s), DECAY (16 ms .. 2 s), SHIFT: OFF (14 ms .. 1.3 s;
//   past 9 on the dial the loop stops: ONE SHOT). Its four straight stages loop from the key on (on
//   through the release too, as the manual warns, p10); in ONE SHOT it holds ON as long as the key (or
//   the ON time, whichever is longer, so a short key still plays the whole shape, as the GATE button
//   does), then decays and stays down.
// PINS > PITCH: OSC 3 > PITCH (both main oscillators, +/- 24 st at the top: vibrato .. audio-rate FM),
//   OSC 2 > OSC 1 (OSC 2's saw into OSC 1's pitch, exponential as the hardware's: the wild cross-mod),
//   S&H > PITCH (+/- 12 st of the RANDOM's steps), SHIFT: TRAP > PITCH (up to +24 st on the trapezoid)
// PINS > TONE: TRAP > FILTER (up to +8 octaves on the LPF), OSC 3 > FILTER (+/- 4 octaves), RING > OUT (the
//   ring modulator's level: OSC 1's sine times OSC 2's saw, SOURCE B on OSC 2, p9), SHIFT: TRAP > VCA (the
//   ENVELOPE SIGNAL route: the trapezoid's VCA on the voice; 0 leaves the AMP page alone)
// The AMP page is the envelope the caller applies (lvl); TRAP > VCA shapes it further.
//
// Left out: the spring / reverb and delay (the track's sends), the sequencer and its stepped modulation, the
// joystick, the inputs and envelope follower, MIDI / CV / config specifics, the two output channels, their
// pans and tone controls, the SCOPE, patch memories and random patches. OSC 3's pulse output and the
// S&H's own RATE and FREE / GATE switch are folded together: the S&H here samples the noise at each of
// OSC 3's cycles (the manual's own example feeds OSC 3 to the S&H, p9). OSC 3's KEY FOL and audio output,
// OSC 2's SYNC and the filter CV switch (TRAP / OSC 3 move the LPF only) are left out. The manual gives no
// curves: the pins' reach, the sharkfin (a cubic), the super saw (three saws, up to 25 cents apart), the
// noise colours (one-pole tilts at 300 Hz / 3 kHz), the filter (a 4-pole ladder with half its input
// round the loop, so it thins a little as RESONANCE rises; key follow fixed at half, the KEYC setting at
// 5; no velocity on the cutoff) and DRIFT's depth (+/- 50 cents and half an octave at the top) are ours.
//
// State: ph[0] OSC 1, ph[1] OSC 2 (its saw and pulse), ph[3] / ph[4] the super saw's outer saws, ph[2] OSC 3
// (InstNoteOn starts them anywhere: free running); bl (s[4], y) the LPF ladder, os its oversampling;
// nz[0] / nz[1] the noise colour's low-passes; dr[0..1] this voice's small static mistuning (set at the
// note). ex[0] the trapezoid's level, ex[1] time in its stage, ex[2..4] DRIFT's wander (OSC 1, OSC 2,
// filter), ex[5..7] where each is heading, ex[8] the S&H's held value, ex[9] / ex[10] the HPF's states,
// ex[11] the time to DRIFT's next turn.
// exi[0] the trapezoid's stage (0 attack, 1 on, 2 decay, 3 off, 4 done: ONE SHOT), exi[4] 0x57A7 while the
// scratch is STRX's (a voice that last played another instrument starts clean).
#pragma once

static const int kStrxMagic = 0x57A7;

// the sharkfin: RC-like, a quick rise into a slow top, the same fall (half-wave antisymmetric), lined up
// with the sine (zero crossing at 0, peak at a quarter). rev: the inverted one (time-reversed).
static inline float STRXFin(float ph, bool rev) {
  float u = ph + 0.25f; u -= floorf(u);
  if (rev) u = 1 - u;
  if (u < 0.5f) { float x = 1 - 2 * u; return -1 + 2 * (1 - x * x * x); }
  float x = 1 - 2 * (u - 0.5f);
  return 1 - 2 * (1 - x * x * x);
}

// the trapezoid's times, as the manual gives them (p10)
static inline float STRXAtk(float x) { return 0.006f * powf(850.0f / 6.0f, Clamp01(x)); }
static inline float STRXOn(float x) { x = Clamp01(x); return 1.5f * x * x; }
static inline float STRXDec(float x) { return 0.016f * powf(125.0f, Clamp01(x)); }
static inline float STRXOff(float x) { return 0.014f * powf(1.3f / 0.014f, Clamp01(x / 0.9f)); }

static void STRXNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (iv.exi[4] != kStrxMagic) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 16; ++i) iv.ex[i] = 0;
    iv.exi[0] = 0;
    iv.exi[4] = kStrxMagic;
  }
  if (restart) {
    iv.exi[0] = 0;   // the trapezoid starts again from the key (its attack from where it is)
    iv.ex[1] = 0;
    iv.dr[0] = iv.Rnd() * 2 - 1;
    iv.dr[1] = iv.Rnd() * 2 - 1;
  }
}

static void STRXRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel;
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* O1 = P.x[0];
  const float* O2 = P.x[1];
  const float* O3 = P.x[2];
  const float* TR = P.x[3];
  const float* PP = P.x[4];
  const float* PT = P.x[5];
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  // DRIFT: three slow random walks (a new heading every ~0.2-0.6 s, eased towards)
  const float drift = Clamp01(v[3]);
  {
    iv.ex[11] -= n * dtS;
    if (iv.ex[11] <= 0) {
      iv.ex[11] = 0.2f + 0.4f * iv.Rnd();
      for (int c = 0; c < 3; ++c) iv.ex[5 + c] = iv.Rnd() * 2 - 1;
    }
    const float k = 1 - expf(-n * dtS / 0.35f);
    for (int c = 0; c < 3; ++c) iv.ex[2 + c] += (iv.ex[5 + c] - iv.ex[2 + c]) * k;
  }
  const float d2 = drift * drift;
  const float dr1 = d2 * 0.5f * iv.ex[2] + drift * 0.08f * iv.dr[0];
  const float dr2 = d2 * 0.5f * iv.ex[3] + drift * 0.08f * iv.dr[1];
  const float drf = drift * 0.5f * iv.ex[4];

  // the oscillators' resting pitches
  const int oct = std::max(0, std::min(6, (int)lrintf(Clamp01(O1[3]) * 6))) - 3;
  const float base = (float)note + pc;
  const float inc1b = NoteHz(base + 12.0f * oct + dr1) * dtS;
  const float inc2b = NoteHz(base + TuneSemis(O2[3], 24) + dr2) * dtS;
  const float det = 0.25f * Clamp01(O2[0]);                      // the super saw's spread, semitones
  const float rUp = exp2f(det / 12.0f), rDn = 1.0f / rUp;
  const float r3 = 0.05f * powf(10000.0f, Clamp01(O3[0])) * (1 + 0.2f * drift * iv.ex[4]) * dtS;
  const float pk3 = 0.5f + 0.49f * Clamp01(O3[1]);               // triangle .. ramp

  // the pins' depths
  const float pO3 = PP[0] * PP[0] * 24.0f, pFm = PP[1] * PP[1] * 36.0f, pSh = PP[2] * PP[2] * 12.0f, pTp = PP[3] * PP[3] * 24.0f;
  const float fTr = PT[0] * 8.0f, fO3 = PT[1] * PT[1] * 4.0f, ring = PT[2] * 1.2f, vca = Clamp01(PT[3]);
  const bool pitchMod = pO3 + pSh + pTp > 1e-4f, fm = pFm > 1e-4f;

  // the sources' levels and shapes
  const float s1 = (O1[0] - 0.5f) * 2, as1 = fabsf(s1);
  const bool rev = s1 < 0;
  const float pw1 = 0.5f - 0.45f * as1;
  const float lSin = O1[1], lPu1 = O1[2];
  const float sh2 = Clamp01(O2[0]), pw2 = 0.5f - 0.45f * sh2, lSaw = O2[1], lPu2 = O2[2];
  const bool spread = sh2 > 0.01f && lSaw > 0.001f;
  const float sw = 0.8f * sh2, snorm = 1.0f / (1 + 1.2f * sh2);
  const float lNz = O3[2] * 1.4f, col = Clamp01(O3[3]);

  // the trapezoid
  const float tA = STRXAtk(TR[0]), tOn = STRXOn(TR[1]), tD = STRXDec(TR[2]);
  const bool oneShot = TR[3] >= 0.9f;
  const float tOff = STRXOff(TR[3]);
  const float aInc = dtS / tA, dInc = dtS / tD;

  // the HPF: a 2-pole (Q .707) before the ladder, 10 Hz .. 10 kHz
  const float hg = tanf(3.14159265f * std::min(10.0f * powf(1000.0f, Clamp01(v[2])), 0.42f * kSR) / kSR);
  const float hk = 1.41421356f, ha1 = 1.0f / (1 + hg * (hg + hk)), ha2 = hg * ha1, ha3 = hg * ha2;
  const bool hpOn = v[2] > 0.002f;

  // the LPF ladder: cutoff, half key follow (about C4), DRIFT; the pins move it every 4 frames
  const float fcb = 20.0f * powf(1000.0f, Clamp01(v[0])) * exp2f(0.5f * ((float)note - 60.0f) / 12.0f + drf);
  const float res = Clamp01(v[1]);
  const float k = std::min(5.2f, 4.25f * res / 0.7f);  // 7 on the dial: just past where the ladder sings
  auto Gof = [os](float hz) { float g = GTan(hz, 8.0f, os); return g / (1 + g); };
  float G = 0;

  for (int i = 0; i < n; ++i) {
    // the trapezoid: ATTACK, ON, DECAY, OFF, straight lines, looping unless ONE SHOT
    float& e = iv.ex[0];
    float& tm = iv.ex[1];
    switch (iv.exi[0]) {
      case 0: e += aInc; if (e >= 1) { e = 1; iv.exi[0] = 1; tm = 0; } break;
      case 1: tm += dtS; if (tm >= tOn && !(oneShot && gate)) iv.exi[0] = 2; break;
      case 2: e -= dInc; if (e <= 0) { e = 0; iv.exi[0] = oneShot ? 4 : 3; tm = 0; } break;
      case 3: tm += dtS; if (oneShot) iv.exi[0] = 4; else if (tm >= tOff) iv.exi[0] = 0; break;
      default: break;
    }
    const float tr = e;

    // OSC 3 and the S&H it clocks (the noise, sampled at each cycle)
    iv.ph[2] += r3;
    if (iv.ph[2] >= 1) { iv.ph[2] -= floorf(iv.ph[2]); iv.ex[8] = iv.Rnd() * 2 - 1; }
    const float p3 = iv.ph[2];
    const float o3 = p3 < pk3 ? -1 + 2 * p3 / pk3 : 1 - 2 * (p3 - pk3) / (1 - pk3);

    // the noise, coloured
    const float wn = iv.Rnd() * 2 - 1;
    iv.nz[0] += 0.0385f * (wn - iv.nz[0]);
    iv.nz[1] += 0.325f * (wn - iv.nz[1]);
    float noise;
    if (col < 0.5f) { float lo = iv.nz[0] * 3.5f; noise = lo + (wn - lo) * (col * 2); }
    else { float hi = (wn - iv.nz[1]) * 1.3f; noise = wn + (hi - wn) * ((col - 0.5f) * 2); }

    // pitch: the pins into both main oscillators (OSC 2 > OSC 1 into OSC 1 only)
    float m = 1;
    if (pitchMod) m = exp2f((o3 * pO3 + iv.ex[8] * pSh + tr * pTp) * (1.0f / 12.0f));
    const float i2 = std::min(inc2b * m, 0.45f);
    // OSC 2: saw (spread into three), pulse
    iv.ph[1] += i2; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
    const float saw2 = 2 * iv.ph[1] - 1 - Blep(iv.ph[1], i2);
    float sawm = saw2;
    if (spread) {
      const float iu = std::min(i2 * rUp, 0.45f), id = i2 * rDn;
      iv.ph[3] += iu; if (iv.ph[3] >= 1) iv.ph[3] -= 1;
      iv.ph[4] += id; if (iv.ph[4] >= 1) iv.ph[4] -= 1;
      sawm = (saw2 + sw * (2 * iv.ph[3] - 1 - Blep(iv.ph[3], iu) + 2 * iv.ph[4] - 1 - Blep(iv.ph[4], id))) * snorm;
    }
    const float pu2 = lPu2 > 0.001f ? ShapePulse(iv.ph[1], i2, pw2) : 0.0f;
    // OSC 1: the shaped sine, the pulse; OSC 2's saw bends it (FM)
    float m1 = m;
    if (fm) m1 *= exp2f(saw2 * pFm * (1.0f / 12.0f));
    const float i1 = std::min(inc1b * m1, 0.45f);
    iv.ph[0] += i1; if (iv.ph[0] >= 1) iv.ph[0] -= floorf(iv.ph[0]);
    const float ph1 = iv.ph[0];
    float sn = Sin1(ph1);
    if (as1 > 0.002f) sn += (STRXFin(ph1, rev) - sn) * as1;
    const float pu1 = lPu1 > 0.001f ? ShapePulse(ph1, i1, pw1) : 0.0f;

    float mix = sn * lSin + pu1 * lPu1 + sawm * lSaw + pu2 * lPu2 + sn * saw2 * ring + noise * lNz;
    mix += (iv.Rnd() - 0.5f) * 1e-4f;  // a breath, so RESONANCE past 7 starts singing

    // HPF, then the LPF (the pins: TRAP and OSC 3 > FILTER)
    if (hpOn) {
      float v3 = mix - iv.ex[10];
      float v1 = ha1 * iv.ex[9] + ha2 * v3;
      float v2 = iv.ex[10] + ha2 * iv.ex[9] + ha3 * v3;
      iv.ex[9] = 2 * v1 - iv.ex[9];
      iv.ex[10] = 2 * v2 - iv.ex[10];
      mix = mix - hk * v1 - v2;
    }
    if ((i & 3) == 0) G = Gof(fcb * exp2f(tr * fTr + o3 * fO3));
    const float x = mix * 0.45f;
    float y = os > 1 ? iv.os.Run(x, os, [&](float u) { return iv.bl.ProcessOs(u, G, k, 0.5f); }) : iv.bl.Process(x, G, k, 0.5f);

    // the VCA: the AMP page, and the trapezoid's VCA as far as TRAP > VCA goes
    const float amp = (l0 + dl * (i + 1)) * (1 - vca + vca * tr);
    out[i] = y * 1.6f * amp;
  }
}
