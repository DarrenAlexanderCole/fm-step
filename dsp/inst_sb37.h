// FM-STEP: SB37, kind 9, engine 33. After the Moog Subsequent 37 (Instruments/Subsequent_37_Manual_0.pdf),
// written from its manual: one voice of it (the track's VOICES knob makes it polyphonic, so the Sub 37's
// own DUO MODE, two keys on its two oscillators, is the track's job here and is left out).
//
// VOICE (FILTER): CUTOFF (20 Hz .. 20 kHz, p28), RESONANCE (0-10; above 7 it self-oscillates, p28),
//   EG AMOUNT (bipolar: right opens, left closes, p29), SHIFT + K3: MULTIDRIVE (between the filter and the
//   VCA: asymmetric warmth into hard clipping, p28)
// OSC 1: OCTAVE (16', 8', 4', 2'), WAVE (continuous: TRI > SAW > SQUARE > narrow PULSE, p25), LEVEL (the mixer's
//   0-10; past 5 it overdrives the filter, p27), SHIFT: KB RESET (the oscillators restart at the key, p26)
// OSC 2: OCTAVE, WAVE, LEVEL, SHIFT: HARD SYNC (OSC 2 restarts with OSC 1, p26)
// TUNE: FREQUENCY (OSC 2 +/- 7 semitones, p26), BEAT FREQ (OSC 2 +/- 3.5 Hz, a constant beat, p26), GLIDE
//   (time; OFF at 0), SHIFT: GLIDE TYPE (LCR: constant rate, LCT: constant time, EXP, each also LEGATO, p21)
// MIXER: SUB OSC (a square an octave under OSC 1, p27), NOISE (pink, p27), FDBK (the mixer's output back
//   into itself, p27)
// FILTER: SLOPE (6 / 12 / 18 / 24 dB: 1-4 poles of the ladder, p29), KB TRACK (0 .. 2:1, 1:1 at half,
//   around C3, p29), VEL AMT (soft keys get less of the EG, p32)
// FILT EG: ATTACK, DECAY, SUSTAIN, SHIFT: RELEASE (1 ms .. 10 s each, p30-31; the attack starts from
//   where the EG is, RESET off). The AMP page is the amplifier envelope (lvl here).
//
// Left out: DUO MODE / KB CTRL (the track's voices), the two MOD busses and LFOs (the track's LFO page),
// the EGs' DELAY / HOLD / LOOP / SYNC / LATCH, the arpeggiator and sequencer. The manual gives no curves:
// the octave reach of EG AMOUNT (+/- 8), the feedback loop (positive, through a soft clip and a 4 kHz
// pole), MultiDrive's shapes, the glide's time ranges and the noise colour filter are our choices.
//
// State: ph[0] OSC 1, ph[1] OSC 2, ph[2] SUB; bl (s[4], y) the ladder; os the oversampling; nz[0..2] the
// pink noise; dr[0..1] this voice's small tuning offsets (set at the note); fresh (KB RESET at the note).
// ex[0] filter EG level, ex[1] the gliding pitch, ex[2] the LCT glide rate (st/s), ex[3] OSC 2 held back a
// sample (its sync jumps smoothed both sides), ex[4] the feedback loop's pole, ex[5] its DC follower,
// ex[6] the MultiDrive DC blocker. exi[0] EG stage (0 attack, 1 decay / sustain), exi[1] the voice has
// a pitch (glide source), exi[2] a note to start the glide for, exi[3] that note was legato, exi[4] 0x5B37
// while the scratch is SB37's (a voice that last played another instrument starts clean).
#pragma once

// the WAVE knob: 0 triangle, 1/3 saw, 2/3 square, 1 a narrow pulse (OscShape's last three quarters)
static inline float SB37Wave(float w, float ph, float dt) { return OscShape(0.25f + 0.75f * w, ph, dt); }
static inline float SB37Naive(float w, float ph) {  // the same, not band-limited (for the sync jump)
  float s = 1 + 3 * Clamp01(w);
  float q = ph + 0.25f; q -= floorf(q);
  float tri = 1 - 4 * fabsf(q - 0.5f);
  q = ph + 0.5f; q -= floorf(q);
  float saw = 2 * q - 1;
  auto pul = [ph](float pw) { return (ph < pw ? 1.0f : -1.0f) - (2 * pw - 1); };
  if (s < 2) return tri + (saw - tri) * (s - 1);
  if (s < 3) return saw + (pul(0.5f) - saw) * (s - 2);
  return pul(0.5f - 0.42f * (s - 3));
}

static void SB37NoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel;
  if (iv.exi[4] != 0x5B37) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 7; ++i) iv.ex[i] = 0;
    iv.exi[0] = iv.exi[1] = 0;
    iv.exi[4] = 0x5B37;
  }
  iv.exi[2] = 1;              // the glide starts at the first render (GLIDE is a knob)
  iv.exi[3] = legato ? 1 : 0;
  if (restart) {
    iv.exi[0] = 0;            // the filter EG attacks from where it is (RESET off, p31)
    iv.dr[0] = iv.Rnd() * 2 - 1;
    iv.dr[1] = iv.Rnd() * 2 - 1;
  }
}

static void SB37Render(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* O1 = P.x[0];
  const float* O2 = P.x[1];
  const float* TU = P.x[2];
  const float* MX = P.x[3];
  const float* FI = P.x[4];
  const float* EG = P.x[5];
  auto step = [](float u, int k) { return std::max(0, std::min(k - 1, (int)lrintf(Clamp01(u) * (k - 1)))); };
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  // KB RESET: the oscillators start together at a new note
  if (iv.fresh) {
    iv.fresh = false;
    if (O1[3] >= 0.5f) { iv.ph[0] = iv.ph[1] = iv.ph[2] = 0; iv.ex[3] = 0; }
  }

  // GLIDE: LCR (a rate: the knob is the time per octave), LCT (a time, whatever the interval), EXP
  const float gk = TU[2];
  const int gtype = step(TU[3], 6);
  const bool gleg = gtype >= 3;
  const float gT = 0.002f * powf(2500.0f, gk);        // 2 ms .. 5 s
  const float tgt = (float)note;
  if (iv.exi[2]) {
    iv.exi[2] = 0;
    bool glide = gk > 0.01f && iv.exi[1] && (!gleg || iv.exi[3]);
    if (!glide) iv.ex[1] = tgt;
    iv.ex[2] = fabsf(tgt - iv.ex[1]) / gT;
    iv.exi[1] = 1;
  }
  const float p0 = iv.ex[1];
  {
    float bt = n * dtS, df = tgt - iv.ex[1];
    if (gk <= 0.01f) iv.ex[1] = tgt;
    else switch (gtype % 3) {
      case 0: { float r = 12.0f / gT * bt; iv.ex[1] += std::max(-r, std::min(r, df)); break; }
      case 1: { float r = iv.ex[2] * bt; iv.ex[1] += std::max(-r, std::min(r, df)); break; }
      default: iv.ex[1] += df * (1 - expf(-bt * 3.0f / gT));
    }
  }
  const float p1 = iv.ex[1];

  // the oscillators' pitches at the block's two ends
  static const float kOct[4] = {-12, 0, 12, 24};      // 16', 8', 4', 2'
  const float oc1 = kOct[step(O1[0], 4)], oc2 = kOct[step(O2[0], 4)];
  const float fr2 = (TU[0] - 0.5f) * 14.0f;          // FREQUENCY +/- 7 semitones
  const float beat = (TU[1] - 0.5f) * 7.0f;          // BEAT +/- 3.5 Hz
  auto inc1 = [&](float p) { return std::min(NoteHz(p + oc1 + pc + iv.dr[0] * 0.015f) * dtS, 0.45f); };
  auto inc2 = [&](float p) { return std::max(0.0f, std::min((NoteHz(p + oc2 + fr2 + pc + iv.dr[1] * 0.015f) + beat) * dtS, 0.45f)); };
  const float a1 = inc1(p0), b1 = inc1(p1), a2 = inc2(p0), b2 = inc2(p1);
  const float da1 = (b1 - a1) / n, da2 = (b2 - a2) / n;
  const float w1 = O1[1], w2 = O2[1];
  const bool sync = O2[3] >= 0.5f;
  // the mixer: 5 is unity (0.5 here), 10 twice it, which the filter's input stage overdrives
  const float l1 = O1[2], l2 = O2[2], ls = MX[0], ln = MX[1] * 2.2f;
  const float gfb = 1.35f * MX[2] * sqrtf(MX[2]);

  // the filter EG (ADSR, 1 ms .. 10 s; the attack aims past the top, as an analog one does)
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

  // the filter: CUTOFF, KB TRACK (around C3, on the gliding pitch), EG AMOUNT (velocity scaled)
  const int poles = step(FI[0], 4) + 1;
  const float ea = (v[2] - 0.5f) * 2;
  const float vamt = 1 - FI[2] * (1 - vel);
  const float eoct = 8.0f * ea * sqrtf(fabsf(ea)) * vamt;
  const float fcb = 20.0f * powf(1000.0f, Clamp01(v[0])) * exp2f(2.0f * FI[1] * (0.5f * (p0 + p1) + oc1 - 48.0f) / 12.0f);
  auto Gq = [os](float hz) { float g = GTan(hz, 15.0f, os); return g / (1 + g); };
  const float g0 = Gq(fcb * exp2f(eoct * e0)), g1 = Gq(fcb * exp2f(eoct * e1)), dg = (g1 - g0) / n;
  const float res = Clamp01(v[1]);
  const float k = std::min(5.2f, 4.0f * res / 0.7f);  // 7 on the knob: 4, where the ladder sings
  const float tapg = poles == 4 ? 1.0f : 1.0f + 0.12f * k;  // the lower taps hear less of the peak
  // MultiDrive: a tube-like asymmetric curve, into hard clipping as it turns up
  const float md = Clamp01(v[3]);
  const float pre = 1 + 22 * md * md, bias = 0.35f * md, tb = FastTanh(bias), hard = md * md;
  const float mk = 1.0f / (1 + 1.6f * md);

  auto stage = [&](float x, float G) {  // the ladder and MultiDrive, at 1x or oversampled
    BassLadder& L = iv.bl;
    float u = FastTanh(x * (1 + k * 0.5f) - k * FastTanh(L.y));
    float vv = u, tap = u;
    for (int j = 0; j < 4; ++j) {
      float d = (vv - L.s[j]) * G;
      float lp = d + L.s[j];
      L.s[j] = lp + d;
      vv = lp;
      if (j == poles - 1) tap = lp;
    }
    L.y = vv;
    float y = tap * 1.35f * tapg;
    float z = y * pre;
    float soft = FastTanh(z + bias) - tb;
    float hc = std::max(-1.0f, std::min(1.0f, z));
    return (soft + (hc - soft) * hard) * mk;
  };

  float s1 = a1, s2 = a2;
  for (int i = 0; i < n; ++i) {
    s1 += da1; s2 += da2;
    // OSC 1 and the sub (a square an octave down, from OSC 1's own pitch)
    iv.ph[0] += s1;
    bool wrap = iv.ph[0] >= 1;
    if (wrap) iv.ph[0] -= 1;
    iv.ph[2] += 0.5f * s1;
    if (iv.ph[2] >= 1) iv.ph[2] -= 1;
    // OSC 2, hard-synced to OSC 1 (99OB's way: the jump smoothed over the sample either side)
    float p2old = iv.ph[1];
    iv.ph[1] += s2;
    float jump = 0, frac = 0;
    if (sync && wrap) {
      frac = iv.ph[0] / s1;
      float pr = p2old + s2 * (1 - frac); pr -= floorf(pr);
      jump = SB37Naive(w2, 0) - SB37Naive(w2, pr);
      iv.ph[1] = s2 * frac;
    }
    if (iv.ph[1] >= 1) iv.ph[1] -= 1;
    float b = SB37Wave(w2, iv.ph[1], s2);
    float bo = iv.ex[3];
    if (jump != 0) { bo += 0.5f * jump * frac * frac; b -= 0.5f * jump * (1 - frac) * (1 - frac); }
    iv.ex[3] = b;
    float a = SB37Wave(w1, iv.ph[0], s1);
    float sub = ShapePulse(iv.ph[2], 0.5f * s1, 0.5f);
    // pink noise (a three-pole fit), white in
    float wn = iv.Rnd() * 2 - 1;
    iv.nz[0] = 0.99765f * iv.nz[0] + wn * 0.0990460f;
    iv.nz[1] = 0.96300f * iv.nz[1] + wn * 0.2965164f;
    iv.nz[2] = 0.57000f * iv.nz[2] + wn * 1.0526913f;
    float pink = (iv.nz[0] + iv.nz[1] + iv.nz[2] + wn * 0.1848f) * 0.25f;
    float m = a * l1 + bo * l2 + sub * ls + pink * ln;
    // FDBK: the mixer's output back into it, through a soft clip, a DC follower and a 4 kHz pole
    if (gfb > 0.0005f) {
      m += gfb * iv.ex[4];
      float h = FastTanh(m);
      iv.ex[5] += 0.004f * (h - iv.ex[5]);
      iv.ex[4] += 0.41f * ((h - iv.ex[5]) - iv.ex[4]);
    }
    m = m * 0.55f + (iv.Rnd() - 0.5f) * 1e-4f;           // a breath, so RESONANCE past 7 starts singing
    float g = g0 + dg * (i + 1);
    float y = os > 1 ? iv.os.Run(m, os, [&](float u) { return stage(u, g); }) : stage(m, g);
    iv.ex[6] += 0.0015f * (y - iv.ex[6]);                 // MultiDrive's asymmetry leaves DC: off with it
    out[i] = (y - iv.ex[6]) * 0.7f * (l0 + dl * (i + 1));
  }
}
