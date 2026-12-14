// FM-STEP: REV2, kind 18, engine 42. After the Sequential Prophet Rev2 (Instruments/Prophet-Rev2-Users-Guide-1.2.2.pdf),
// written from its manual: one voice of it (the track's VOICES knob makes it polyphonic).
//
// VOICE (LOW-PASS FILTER, p23-24): CUTOFF (20 Hz .. 20 kHz), RESONANCE (the 4-pole sings at the top, p23),
//   ENV AMOUNT (bipolar: right opens, left inverts the envelope, p23), SHIFT + K3: 4 POLE (off: the Curtis
//   filter's 2-pole, 12 dB, which never self-oscillates; on: 4-pole, 24 dB, p22)
// OSC 1: FREQ (+/- 2 octaves in semitones, p20), SHAPE (SAW > SAW+TRI > TRI > PULSE, the panel's four on the
//   thirds, crossfaded between), SHAPE MOD (the "pulse" width of whichever shape: 50 a square, p21),
//   SHIFT: SYNC (OSC 1 restarts with OSC 2, the master, p22)
// OSC 2: FREQ, SHAPE, SHAPE MOD, SHIFT: FINE TUNE (+/- 50 cents, p21)
// MIXER: OSC MIX (0 all OSC 1, 64 half each, 127 all OSC 2, p22), SUB OCTAVE (a square an octave under OSC 1),
//   NOISE (white), SHIFT: OSC SLOP (each oscillator its own slow random detune; at 0 they don't drift, p22)
// FILTER: KEY AMOUNT (64, half way: the filter tracks the keys 1:1, p24), VELOCITY (harder keys open it,
//   p24), AUDIO MOD (OSC 1's audio into the cutoff, p24), SHIFT: GLIDE (Fixed Rate: the time per octave, p59)
// FILT ENV: ATTACK, DECAY, SUSTAIN, SHIFT: RELEASE (p25-26; the attack starts from where it is).
//   The AMP page is the amplifier envelope (lvl here).
// MOD: AUX > OSC 1 (the auxiliary envelope, routed as the manual's own tip, p22: OSC 1's pitch, for the
//   synced sweep; bipolar, +/- 3 octaves), AUX DECAY (it starts at the top at each key and falls to 0),
//   LFO > SHAPE (a triangle LFO into both oscillators' SHAPE MOD, the manual's tip on p21), SHIFT: LFO RATE.
//
// Left out: the mod matrix, the arpeggiator, the sequencer, the effects, stacked / split layers (A / B),
// unison, pan spread, the envelopes' DELAY, the aux envelope's other destinations / repeat, three of the
// four LFOs (the track's LFO page does vibrato and filter wobble), Fixed Time and the "A" (legato) glide
// modes, per-oscillator glide, OSC KEY OFF, NOTE RESET (the oscillators run free). The manual gives no
// curves: the envelope times (1 ms .. 10 s), the reach of ENV AMOUNT (+/- 7 octaves), of VELOCITY
// (+/- 2 octaves about a medium key), of AUDIO MOD (4 octaves), SLOP's depth (about +/- 18 cents at the
// top, wandering under a hertz), what SHAPE MOD does to the saw (a second saw slid against it: at the
// ends an octave up) and the triangle (its peak slid), the glide's range and the LFO's (0.05-30 Hz) are
// our choices. The Curtis filter: the 4-pole is a ladder of four with a little of the input around the
// loop (some low end kept as resonance comes up), self-oscillating only at the very top; the 2-pole a
// state-variable with a soft-limited band, a high Q but never ringing on its own.
//
// State: ph[0] OSC 1, ph[1] OSC 2, ph[2] SUB, ph[3] the LFO (InstNoteOn starts it anywhere: free running);
// bl (s[4], y) the 4-pole; sv1 / sv2 the 2-pole; os the oversampling; dr[0..1] this voice's slop offsets
// (set at the note). ex[0] filter env level, ex[1] the gliding pitch, ex[2] aux env level, ex[3] OSC 1 held
// back a sample (its sync jumps smoothed both sides), ex[4] / ex[5] the slop's wander for OSC 1 / 2.
// exi[0] filter env stage (0 attack, 1 decay / sustain), exi[1] the voice has a pitch (glide source),
// exi[2] a note to start the glide for, exi[4] 0x2E72 while the scratch is REV2's (a voice that last
// played another instrument starts clean: scratch, filters).
#pragma once

// one oscillator: SHAPE s (0 saw, 1/3 saw+tri, 2/3 tri, 1 pulse), SHAPE MOD w (0..1, .5 the plain wave).
// dt 0 gives the naive wave (Blep is 0 then), for the sync jump.
static inline float REV2Saw(float p, float dt) { return 2 * p - 1 - Blep(p, dt); }
static inline float REV2One(int i, float w, float p, float dt) {
  switch (i) {
    case 0: case 1: {  // SAW: a second saw slid against the first (an octave up at the ends)
      float o = fabsf(w - 0.5f) * 0.96f;
      float q = p + o; q -= floorf(q);
      float saw = o > 0.002f ? (REV2Saw(p, dt) + REV2Saw(q, dt)) * 0.5f * (1 + o) : REV2Saw(p, dt);
      if (i == 0) return saw;
      float pk = 0.1f + 0.8f * w;   // SAW+TRI: the triangle beside it, its peak slid too
      float tri = p < pk ? -1 + 2 * p / pk : 1 - 2 * (p - pk) / (1 - pk);
      return 0.62f * (saw + tri);
    }
    case 2: {          // TRI: its peak slides (towards a ramp either way)
      float pk = 0.1f + 0.8f * w;
      return p < pk ? -1 + 2 * p / pk : 1 - 2 * (p - pk) / (1 - pk);
    }
  }
  return 0.78f * ShapePulse(p, dt, 0.01f + 0.98f * w);  // PULSE: 50 a square, thin at the ends
}
static inline float REV2Wave(float s, float w, float p, float dt) {
  float x = Clamp01(s) * 3;
  int i = std::min(2, (int)x);
  float f = x - i;
  if (f < 0.05f) return REV2One(i, w, p, dt);           // the panel's four shapes have a little room
  if (f > 0.95f) return REV2One(i + 1, w, p, dt);
  f = (f - 0.05f) / 0.9f;
  return REV2One(i, w, p, dt) * (1 - f) + REV2One(i + 1, w, p, dt) * f;
}

static void REV2NoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (iv.exi[4] != 0x2E72) {  // the voice last played another instrument: its scratch and filters aren't ours
    for (int i = 0; i < 6; ++i) iv.ex[i] = 0;
    iv.exi[0] = iv.exi[1] = 0;
    iv.bl = BassLadder();
    iv.sv1 = iv.sv2 = 0;
    iv.exi[4] = 0x2E72;
  }
  iv.exi[2] = 1;              // the glide starts at the first render (GLIDE is a knob)
  if (restart) {
    iv.exi[0] = 0;            // the filter env attacks from where it is
    iv.ex[2] = 1;             // the aux env starts at the top
    iv.dr[0] = iv.Rnd() * 2 - 1;
    iv.dr[1] = iv.Rnd() * 2 - 1;
  }
}

static void REV2Render(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  const float dtS = 1.0f / kSR;
  const float bt = n * dtS;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* O1 = P.x[0];
  const float* O2 = P.x[1];
  const float* MX = P.x[2];
  const float* FI = P.x[3];
  const float* FE = P.x[4];
  const float* MD = P.x[5];
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  // GLIDE (Fixed Rate: the knob is the time per octave; OFF at 0), from this voice's last pitch
  const float gk = FI[3];
  const float gT = 0.003f * powf(1000.0f, gk);         // 3 ms .. 3 s an octave
  const float tgt = (float)note;
  if (iv.exi[2]) {
    iv.exi[2] = 0;
    if (gk <= 0.01f || !iv.exi[1]) iv.ex[1] = tgt;
    iv.exi[1] = 1;
  }
  const float p0 = iv.ex[1];
  if (gk <= 0.01f) iv.ex[1] = tgt;
  else { float r = 12.0f / gT * bt, df = tgt - iv.ex[1]; iv.ex[1] += std::max(-r, std::min(r, df)); }
  const float p1 = iv.ex[1];

  // OSC SLOP: a fixed offset per note and a slow wander per oscillator (the Rev2's own don't drift)
  const float sl = MX[3];
  iv.ex[4] = iv.ex[4] * 0.9995f + (iv.Rnd() - 0.5f) * 0.11f;
  iv.ex[5] = iv.ex[5] * 0.9995f + (iv.Rnd() - 0.5f) * 0.11f;
  const float slop1 = sl * (0.10f * iv.dr[0] + 0.08f * iv.ex[4]);   // semitones
  const float slop2 = sl * (0.10f * iv.dr[1] + 0.08f * iv.ex[5]);

  // the aux env (an AD, at the key from the top) into OSC 1's pitch
  const float ae = (MD[0] - 0.5f) * 2, aamt = 36.0f * ae * fabsf(ae);
  const float adec = 0.005f * powf(1000.0f, MD[1]);   // 5 ms .. 5 s
  const float ax0 = iv.ex[2];
  iv.ex[2] *= expf(-6.9f * bt / adec);
  const float ax1 = iv.ex[2];

  // the LFO: a triangle into both SHAPE MODs
  const float lhz = 0.05f * powf(600.0f, MD[3]);
  iv.ph[3] += lhz * bt;
  iv.ph[3] -= floorf(iv.ph[3]);
  const float lfo = 1 - 4 * fabsf(iv.ph[3] - 0.5f);
  const float lm = 0.45f * MD[2] * lfo;
  const float w1 = Clamp01(O1[2] + lm), w2 = Clamp01(O2[2] + lm);
  const float s1 = O1[1], s2 = O2[1];

  // the oscillators' pitches at the block's two ends
  const float st1 = roundf((Clamp01(O1[0]) - 0.5f) * 48), st2 = roundf((Clamp01(O2[0]) - 0.5f) * 48);
  const float fine = (O2[3] - 0.5f);                   // +/- 50 cents
  auto inc = [&](float p) { return std::min(NoteHz(p) * dtS, 0.45f); };
  const float a1 = inc(p0 + st1 + pc + slop1 + aamt * ax0), b1 = inc(p1 + st1 + pc + slop1 + aamt * ax1);
  const float a2 = inc(p0 + st2 + fine + pc + slop2), b2 = inc(p1 + st2 + fine + pc + slop2);
  const float da1 = (b1 - a1) / n, da2 = (b2 - a2) / n;
  const bool sync = O1[3] >= 0.5f;
  const float mix = MX[0], lsub = MX[1] * 0.8f, lnz = MX[2] * 0.9f;

  // the filter env (ADSR, 1 ms .. 10 s; the attack aims past the top)
  const float atk = 0.001f * powf(10000.0f, FE[0]), dec = 0.001f * powf(10000.0f, FE[1]);
  const float sus = FE[2], rel = 0.001f * powf(10000.0f, FE[3]);
  const float ka = 1 - expf(-1.6f * dtS / atk), kd = expf(-6.9f * dtS / dec), kr = expf(-6.9f * dtS / rel);
  const float e0 = iv.ex[0];
  for (int i = 0; i < n; ++i) {
    float& e = iv.ex[0];
    if (!gate) e *= kr;
    else if (iv.exi[0] == 0) { e += (1.25f - e) * ka; if (e >= 1) { e = 1; iv.exi[0] = 1; } }
    else e = sus + (e - sus) * kd;
  }
  const float e1 = iv.ex[0];

  // the cutoff: CUTOFF, KEY AMOUNT (around C4, on the gliding pitch), VELOCITY, ENV AMOUNT
  const bool four = v[3] >= 0.5f;
  const float ea = (v[2] - 0.5f) * 2, eoct = 7.0f * ea * sqrtf(fabsf(ea));
  const float voct = FI[1] * 4.0f * (vel - 0.5f);
  const float fcb = 20.0f * powf(1000.0f, Clamp01(v[0])) * exp2f(2.0f * FI[0] * (0.5f * (p0 + p1) - 60.0f) / 12.0f + voct);
  const float gmax = GTan(1e9f, 15.0f, os);
  const float g0 = GTan(fcb * exp2f(eoct * e0), 15.0f, os), g1 = GTan(fcb * exp2f(eoct * e1), 15.0f, os);
  const float dg = (g1 - g0) / n;
  const float am = 4.0f * FI[2] * FI[2];               // AUDIO MOD, octaves at full swing
  const float res = Clamp01(v[1]);
  const float k4 = 4.3f * powf(res, 1.3f);             // past 4 (the top few percent) it sings
  const float kq = 2.0f - 1.92f * powf(res, 0.75f);    // the 2-pole: Q up to 12, no further
  const float c4 = 1.0f / (1 + 0.18f * k4);            // the 4-pole's level as resonance thins it

  auto stage = [&](float x, float g) {  // the Curtis filter, at 1x or oversampled
    if (four) {
      BassLadder& L = iv.bl;
      const float G = g / (1 + g);
      float u = FastTanh(x * (1 + k4 * 0.45f) - k4 * L.y);
      float vv = u;
      for (int j = 0; j < 4; ++j) {
        float d = (vv - L.s[j]) * G;
        float lp = d + L.s[j];
        L.s[j] = lp + d;
        vv = lp;
      }
      L.y = vv;
      return vv * 1.5f * c4 * (1 + 0.25f * k4);
    }
    float h = 1.0f / (1 + g * (g + kq));
    float hp = (x - (kq + g) * iv.sv1 - iv.sv2) * h;
    float bp = g * hp + iv.sv1;
    bp = 1.3f * FastTanh(bp * (1.0f / 1.3f));
    iv.sv1 = g * hp + bp;
    float lp = g * bp + iv.sv2;
    iv.sv2 = g * bp + lp;
    return lp * 1.2f;
  };

  float f1 = a1, f2 = a2;
  for (int i = 0; i < n; ++i) {
    f1 += da1; f2 += da2;
    // OSC 2, the master
    iv.ph[1] += f2;
    bool wrap2 = iv.ph[1] >= 1;
    if (wrap2) iv.ph[1] -= 1;
    // OSC 1, hard-synced to OSC 2 (the jump smoothed over the sample either side), and the sub
    float p1old = iv.ph[0];
    iv.ph[0] += f1;
    float jump = 0, frac = 0;
    if (sync && wrap2) {
      frac = std::min(1.0f, iv.ph[1] / f2);
      float pr = p1old + f1 * (1 - frac); pr -= floorf(pr);
      jump = REV2Wave(s1, w1, 0, 0) - REV2Wave(s1, w1, pr, 0);
      iv.ph[0] = f1 * frac;
    }
    if (iv.ph[0] >= 1) iv.ph[0] -= 1;
    iv.ph[2] += 0.5f * f1;
    if (iv.ph[2] >= 1) iv.ph[2] -= 1;
    float a = REV2Wave(s1, w1, iv.ph[0], f1);
    float ao = iv.ex[3];
    if (jump != 0) { ao += 0.5f * jump * frac * frac; a -= 0.5f * jump * (1 - frac) * (1 - frac); }
    iv.ex[3] = a;
    float b = REV2Wave(s2, w2, iv.ph[1], f2);
    float m = ao * (1 - mix) + b * mix;
    if (lsub > 0.0005f) m += ShapePulse(iv.ph[2], 0.5f * f1, 0.5f) * lsub;
    m += (iv.Rnd() * 2 - 1) * lnz;
    m = m * 0.5f + (iv.Rnd() - 0.5f) * 1e-4f;          // a breath, so a 4-pole at the top starts singing
    float g = g0 + dg * (i + 1);
    if (am > 0.001f) g = std::min(gmax, g * exp2f(am * ao));
    float y = os > 1 ? iv.os.Run(m, os, [&](float u) { return stage(u, g); }) : stage(m, g);
    out[i] = FastTanh(y * 0.8f) * (l0 + dl * (i + 1));
  }
}
