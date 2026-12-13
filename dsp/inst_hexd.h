// FM-STEP 0.17.0: HEXD (kind 12, engine 36), a drum machine after the Erica Synths x Hexinverter
// HexDrums (Instruments/HEX DRUMS.pdf, its user manual). Written from scratch from the manual's
// descriptions of each voice: no firmware, circuits or samples of the original are used.
//
// Like DRUM (kind 4), one kind whose factory sounds are the kit's pieces. x33 (set by the sound)
// picks the piece: 0 BD1, 1 BD2, 2 MACHINE, 3 SNARE, 4 CLAP, 5 RIM, 6 CL HAT, 7 OP HAT, 8 CRASH,
// 9 RIDE (x33 = piece / 9). Each piece runs its own envelopes to the end (the gate only matters
// where the manual has a sound that holds: MACHINE's NOISE DECAY fully up, CLAP's SUSTAIN past
// half); the AMP page is not used. The note shifts the piece's tuning (60 = as the knobs say).
//
//   BD1      (p6, the BD9): triangle-core VCO through a sine shaper or a square, the PITCH DECAY
//            envelope (its time and AMOUNT), DECAY, CLICK (the transient generator), SUB (a square
//            an octave down). VOICE: PITCH, PITCH DECAY, DECAY, SHIFT DRIVE · BD9: AMOUNT, CLICK,
//            SUB, SHIFT WAVE (SINE / SQUARE)
//   BD2      (p7, the 808's twin-T): a damped sine, DECAY, TONE (a low-pass). VOICE: PITCH, TONE,
//            DECAY, SHIFT DRIVE · TWIN-T (ours: the manual has no more): ACCENT (the trigger pulse's
//            spike and how hard it pushes the twin-T), BEND, BEND TIME (the start's small pitch fall)
//   MACHINE  (p8): MEMBRANE: two triangle VCOs (PITCH, DETUNE of VCO 2 up or down, each LEVEL), the
//            pitch envelope (PITCH DECAY, AMOUNT), MEMBRANE DECAY · SNAPPY: noise at NOISE PITCH
//            (a sample & hold clock), NOISE DECAY (fully up: it drones while the note is held),
//            NOISE LEVEL, CLICK. VOICE: PITCH, DETUNE, DECAY, SHIFT DRIVE
//   SNARE    (p9): SHELL: two bridged-T sines (one PITCH over two octaves, one fixed at 330 Hz,
//            TONE between them) falling a little in pitch as they ring · SNAPPY: noise through a
//            12 dB HP / BP (CUTOFF, RESONANCE MILD / MEDIUM / SELF-OSC) on its DECAY (ms .. 10 s);
//            SNAPPY blends the two. VOICE: SHELL PITCH, SNAPPY, DECAY, SHIFT TONE · SNAPPY: CUTOFF,
//            FILTER, RESONANCE, SHIFT DRIVE
//   CLAP     (p10): a clocked 15-bit LFSR (PITCH: white at the top, 8-bit bit streams down low),
//            the clap's bursts, a resonant band-pass (CUTOFF, FILTER bypass), the "reverb" tail
//            (REVERB DECAY; REVERB OFF / INT: before the filter / EXT: after it), SUSTAIN (the
//            VCAs' bias: 0 silent, half as built, full stays on while the note is held).
//            VOICE: PITCH, SUSTAIN, REVERB DECAY, SHIFT DRIVE · CLAP: CUTOFF, FILTER, REVERB,
//            SHIFT SPREAD (ours: the bursts' spacing)
//   RIM      (p11): three bridged-T sines (MODE HI, LOW; CLV uses one), PITCH moves the first over
//            two octaves, a state-variable filter (LP / BP / HP, CUTOFF, RESONANCE to self-
//            oscillation), MOD DECAY (the VCA's envelope) and FILTER MOD (an attenuverter of the
//            same envelope onto the cutoff). VOICE: PITCH, CUTOFF, MOD DECAY, SHIFT RESONANCE ·
//            RIM: MODE, FILTER, FILTER MOD, SHIFT DRIVE
//   CL / OP HAT (p12, after the 808): a metallic source (six squares at the 808's ratios, mixed
//            with white NOISE), the resonant band-pass (CUTOFF, FILTER bypass), DECAY. The manual
//            fixes the closed hat's decay and has no TUNE, NOISE or RESONANCE knob: those are ours.
//            The FADE / EXCLUSIVE / INDEPENDENT choke needs the two hats on one voice: left out.
//   CRASH / RIDE (p13): SAMPLES on the HexDrums (10 sets, SELECT). We use no samples: here they
//            are synthesised: six squares ring-modulated in pairs (METAL) against noise, a high-
//            pass (COLOUR), inharmonic sine partials (BELL), the stick's burst (STICK), PITCH as the
//            "playback rate" (everything scales), DECAY (the VCA). The RIDE's LOOP restarts the
//            "sample" (its first 0.22 s / PITCH) while the VCA decays: the manual's delay-like echo.
//            SELECT (the 10 sets) becomes the continuous COLOUR / METAL / BELL knobs.
// LEVEL knobs are the track's level. The master COMPRESSOR is a bus effect: left out (the track has
// GAIN + COMP); the MASTER DRIVE (an optical distortion) is folded into each piece as DRIVE.
// The manual gives no frequencies or times beyond "a few ms to 10 s" (SNARE) and "two octaves":
// every range here is our choice.
//
// Voice state: iv.ph[0..15] (oscillator phases: reset each hit), iv.Rnd() (seeded by InstNoteOn),
// iv.done. Scratch: ex[0..3] envelopes (E0 the VCA; E1..E3 the piece's others), ex[4..7] two TPT
// state-variable filters, ex[8] a one-pole low-pass, ex[9] a one-pole high-pass, ex[10] / ex[11]
// the sample & hold noise (value, clock phase), ex[12] the cymbals' low-pass, ex[13] the hats' 2nd high-pass;
// exi[0] samples since the hit, exi[1] the LFSR (CLAP), exi[2] the loop's sample position (RIDE).
#pragma once

static const int kHexdPieces = 10;

static inline int HexdPiece(float x33) { return std::max(0, std::min(kHexdPieces - 1, (int)lrintf(Clamp01(x33) * (kHexdPieces - 1)))); }

static void HEXDNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato;
  if (!restart) return;
  for (int i = 0; i < 16; ++i) iv.ph[i] = 0;
  for (int i = 0; i < 48; ++i) iv.ex[i] = 0;
  for (int i = 0; i < 8; ++i) iv.exi[i] = 0;
  iv.ex[0] = iv.ex[1] = iv.ex[2] = iv.ex[3] = 1;  // every envelope starts at the top
  iv.ex[11] = 1;                                   // the S&H takes its first value at once
  iv.exi[1] = 0x4A5F;                              // the LFSR's seed (never zero)
  iv.done = false;
}

// a zero-delay state-variable filter (s: two states); lp / bp out, hp = x - k bp - lp
static inline void HxSvf(float* s, float x, float g, float k, float& lp, float& bp) {
  float a1 = 1.0f / (1.0f + g * (g + k)), a2 = g * a1, a3 = g * a2;
  float v3 = x - s[1];
  float v1 = a1 * s[0] + a2 * v3;
  float v2 = s[1] + a2 * s[0] + a3 * v3;
  s[0] = 2 * v1 - s[0];
  s[1] = 2 * v2 - s[1];
  lp = v2; bp = v1;
}
static inline float HxG(float hz) { return tanf(3.14159265f * std::max(10.0f, std::min(hz, 0.45f * kSR)) / kSR); }
static inline float HxK60(float sec) { return expf(-6.9f / (std::max(1e-4f, sec) * kSR)); }  // -60 dB in sec
static inline float HxKt(float tau) { return expf(-1.0f / (std::max(1e-5f, tau) * kSR)); }     // time constant
static inline float HxOnePole(float hz) { return 1 - expf(-6.2831853f * std::min(hz, 0.45f * kSR) / kSR); }
static inline int HxStep(float u, int n) { return std::max(0, std::min(n - 1, (int)lrintf(Clamp01(u) * (n - 1)))); }

static void HEXDRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel; (void)l0; (void)lvl;
  const float dt = 1.0f / kSR;
  const float* v = P.v;
  const float* L = P.x[0];
  const float* M = P.x[1];
  const int piece = HexdPiece(P.x[3][3]);
  const float semis = (float)note - 60.0f + P.pitch_c * 0.01f;
  const float sm = exp2f(semis / 12.0f);
  const float v1 = Clamp01(v[0] + P.v1_mod);
  float* E = iv.ex;
  int& s = iv.exi[0];
  // DRIVE (the master drive, per piece): tanh, its peak held at 1 (quiet parts come up)
  const float drv = (piece == 3 || piece == 5) ? L[3] : v[3];  // SNARE, RIM: the layer's SHIFT knob; the rest VOICE SHIFT
  const float dg = 1 + drv * drv * 14, dn = 1.0f / FastTanh(dg);
  auto Drive = [&](float x) { return drv < 0.002f ? x : FastTanh(x * dg) * dn; };
  float live = 0;  // the loudest envelope at the block's end (iv.done)

  switch (piece) {
  case 0: {  // ------------------------------------------------ BD1 (the BD9)
    const float f0 = 25.0f * powf(16.0f, v1) * sm;              // PITCH: 25 .. 400 Hz
    const float kp = HxKt(0.004f * powf(100.0f, v[1]));         // PITCH DECAY: 4 .. 400 ms
    const float kd = HxK60(0.04f * powf(100.0f, v[2]));         // DECAY: 40 ms .. 4 s
    const float kc = HxKt(0.0012f);
    const float amt = L[0] * 48.0f;                              // AMOUNT: up to four octaves
    const bool sq = L[3] >= 0.5f;
    for (int i = 0; i < n; ++i, ++s) {
      float w = iv.Rnd() * 2 - 1;
      float f = std::min(f0 * exp2f(amt * E[1] * (1.0f / 12)), 0.45f * kSR);
      float d = f * dt;
      iv.ph[0] += d; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += d * 0.5f; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      float core = sq ? 0.8f * ShapePulse(iv.ph[0], d, 0.5f) : Sin1(0.25f * ShapeTri(iv.ph[0]));  // the sine shaper
      float sub = ShapePulse(iv.ph[1], d * 0.5f, 0.5f);
      float click = L[1] * E[2] * (1.0f + 0.6f * w) * 1.3f;      // the transient generator
      float att = std::min(1.0f, s * (1.0f / 16));
      out[i] = Drive((core * 0.85f + sub * L[2] * 0.55f) * E[0] * att + click) * 0.82f;
      E[0] *= kd; E[1] *= kp; E[2] *= kc;
    }
    live = std::max(E[0], E[2]);
    break;
  }
  case 1: {  // ------------------------------------------------ BD2 (the 808's twin-T)
    const float f0 = 20.0f * powf(12.5f, v1) * sm;               // PITCH: 20 .. 250 Hz
    const float lp = HxOnePole(60.0f * powf(250.0f, v[1]));      // TONE: 60 Hz .. 15 kHz
    const float kd = HxK60(0.04f * powf(75.0f, v[2]));           // DECAY: 40 ms .. 3 s
    const float kb = HxKt(0.004f * powf(25.0f, L[2]));           // BEND TIME: 4 .. 100 ms
    const float ks = HxKt(0.0005f);
    const float ag = 1 + L[0] * 2.5f, an = 1.0f / FastTanh(ag);  // ACCENT pushes the twin-T
    for (int i = 0; i < n; ++i, ++s) {
      float f = f0 * (1 + L[1] * E[1]);                          // BEND: up to an octave above, falling
      iv.ph[0] += f * dt; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      float body = FastTanh(Sin1(iv.ph[0]) * ag) * an;
      float x = body * E[0] + L[0] * E[2] * 1.2f;                // the trigger pulse's spike
      E[8] += lp * (x - E[8]);
      out[i] = Drive(E[8]) * 0.9f;
      E[0] *= kd; E[1] *= kb; E[2] *= ks;
    }
    live = std::max(E[0], E[2]);
    break;
  }
  case 2: {  // ------------------------------------------------ MACHINE
    const float fb = 40.0f * powf(25.0f, v1) * sm;               // PITCH: 40 Hz .. 1 kHz
    const float ratio = exp2f(TuneSemis(v[1], 36) / 12.0f);      // DETUNE: VCO 2, three octaves either way
    const float kd = HxK60(0.02f * powf(200.0f, v[2]));          // MEMBRANE DECAY: 20 ms .. 4 s
    const float kp = HxKt(0.005f * powf(200.0f, L[3]));          // PITCH DECAY: 5 ms .. 1 s
    const float amt = L[2] * 36.0f;                              // AMOUNT
    const float rate = 300.0f * powf(160.0f, M[0]) * dt;         // NOISE PITCH: the S&H clock, 300 Hz .. 48 kHz
    const bool drone = M[1] >= 0.97f;                            // NOISE DECAY fully up: it drones
    const float kn = drone ? (gate ? 1.0f : HxK60(0.3f)) : HxK60(0.005f * powf(600.0f, M[1] / 0.97f));
    const float kc = HxKt(0.0015f);
    const float hp = HxOnePole(250.0f);
    for (int i = 0; i < n; ++i, ++s) {
      float w = iv.Rnd() * 2 - 1;
      float f1 = std::min(fb * exp2f(amt * E[1] * (1.0f / 12)), 0.45f * kSR);
      float f2 = std::min(f1 * ratio, 0.45f * kSR);
      iv.ph[0] += f1 * dt; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += f2 * dt; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      float memb = (ShapeTri(iv.ph[0]) * L[0] + ShapeTri(iv.ph[1]) * L[1]) * 0.75f * E[0];
      E[11] += rate; if (E[11] >= 1) { E[11] -= floorf(E[11]); E[10] = w; }
      E[9] += hp * (E[10] - E[9]);
      float noise = (E[10] - E[9]) * M[2] * E[2] * 0.8f;
      float click = M[3] * E[3] * w * 1.2f;                      // the snappy's noisy click
      out[i] = Drive(memb + noise + click) * 0.9f;
      E[0] *= kd; E[1] *= kp; E[2] *= kn; E[3] *= kc;
    }
    live = std::max(E[0] * std::max(L[0], L[1]), std::max(E[2] * M[2], E[3]));
    if (drone && gate) live = 1;
    break;
  }
  case 3: {  // ------------------------------------------------ SNARE
    const float f1 = 75.0f * powf(4.0f, v1) * sm, f2 = 330.0f * sm;  // SHELL PITCH: 75 .. 300 Hz; the fixed one
    const float tone = v[3], mix = v[1];
    const float k1 = HxK60(0.45f), k2 = HxK60(0.3f), kf = HxKt(0.015f);
    const float kn = HxK60(0.003f * powf(3333.0f, v[2]));        // DECAY: 3 ms .. 10 s
    const float g = HxG(300.0f * powf(40.0f, L[0]));             // CUTOFF: 300 Hz .. 12 kHz
    const bool bpm = L[1] >= 0.5f;
    const int res = HxStep(L[2], 3);
    static const float kK[3] = {1.4f, 0.45f, 0.04f}, kG[3] = {1.1f, 0.75f, 0.32f};
    const float k = kK[res];
    for (int i = 0; i < n; ++i, ++s) {
      float w = iv.Rnd() * 2 - 1;
      float bend = 1 + 0.07f * E[3];                             // the bridged-T's fall in pitch
      iv.ph[0] += f1 * bend * dt; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += f2 * bend * dt; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      float shell = Sin1(iv.ph[0]) * E[0] * (1 - tone) + Sin1(iv.ph[1]) * E[1] * tone;
      float lp, bp;
      HxSvf(E + 4, w, g, k, lp, bp);
      float sn = bpm ? bp * (res == 2 ? 1.0f : k) * 1.6f : (w - k * bp - lp);
      sn = FastTanh(sn * kG[res] * 1.2f);
      out[i] = Drive(shell * (1 - mix) * 1.1f + sn * E[2] * mix) * 0.85f;
      E[0] *= k1; E[1] *= k2; E[2] *= kn; E[3] *= kf;
    }
    live = std::max(std::max(E[0], E[1]) * (1 - mix), E[2] * mix);
    break;
  }
  case 4: {  // ------------------------------------------------ CLAP
    const float rate = std::min(1.0f, 400.0f * powf(120.0f, v1) * sm * dt);  // PITCH: the LFSR's clock, 400 Hz .. 48 kHz
    const float b = (v[1] - 0.5f) * 2;                           // SUSTAIN: the VCAs' bias
    const float kr = HxK60(0.05f * powf(40.0f, v[2]));           // REVERB DECAY: 50 ms .. 2 s
    const float g = HxG(300.0f * powf(27.0f, L[0]));             // CUTOFF: 300 Hz .. 8 kHz
    const bool filt = L[1] >= 0.5f;
    const int rev = HxStep(L[2], 3);                             // OFF, INT (before the filter), EXT (after)
    const int sp = (int)(0.006f * powf(3.0f, L[3]) * kSR);       // SPREAD: 6 .. 18 ms between the bursts
    const float kb = HxKt(sp * dt * 0.33f), kl = HxKt(0.012f);
    const float kh = gate ? 1.0f : HxK60(0.08f);
    for (int i = 0; i < n; ++i, ++s) {
      E[11] += rate;
      if (E[11] >= 1) {
        E[11] -= floorf(E[11]);
        int l = iv.exi[1], bit = (l ^ (l >> 1)) & 1;
        iv.exi[1] = (l >> 1) | (bit << 14);
        E[10] = (iv.exi[1] & 1) ? 1.0f : -1.0f;
      }
      float x = E[10];
      if (s > 0 && s <= 3 * sp && s % sp == 0) E[0] = 1;         // four bursts, the last one rings a little longer
      float lp, bp;
      HxSvf(E + 4, x, g, 0.35f, lp, bp);
      float fx = filt ? bp * 0.35f * 2.6f : x * 0.6f;
      float neg = std::min(b, 0.0f), floor_ = std::max(b, 0.0f) * E[3];
      float gm = Clamp01(E[0] + neg + floor_);
      float gr = rev ? Clamp01(E[2] + neg + floor_) : 0.0f;
      float rs = rev == 1 ? x * 0.6f : fx;
      out[i] = Drive(fx * gm + rs * gr * 0.4f) * 0.9f;
      E[0] *= s >= 3 * sp ? kl : kb; E[2] *= kr; E[3] *= kh;
    }
    live = std::max(std::max(E[0], rev ? E[2] : 0.0f), std::max(b, 0.0f) * E[3]);
    if (s <= 3 * sp) live = 1;
    if (b <= -1) live = 0;
    break;
  }
  case 5: {  // ------------------------------------------------ RIM
    const int mode = HxStep(L[0], 3);                            // HI, LOW, CLV
    float fa, f2, f3;
    if (mode == 0) { fa = 230.0f * powf(4.0f, v1); f2 = 1667.0f; f3 = 3100.0f; }
    else if (mode == 1) { fa = 70.0f * powf(4.0f, v1); f2 = 420.0f; f3 = 780.0f; }
    else { fa = 1250.0f * powf(4.0f, v1); f2 = f3 = 0; }
    fa = std::min(fa * sm, 0.4f * kSR); f2 = std::min(f2 * sm, 0.4f * kSR); f3 = std::min(f3 * sm, 0.4f * kSR);
    const float kd = HxK60(0.005f * powf(300.0f, v[2]));         // MOD DECAY: 5 ms .. 1.5 s
    const float ko = HxKt(0.02f);
    const float k = 2.0f * powf(0.008f, v[3]);                   // RESONANCE: up to self-oscillation
    const int ft = HxStep(L[1], 3);                              // LP, BP, HP
    const float fm = (L[2] - 0.5f) * 2 * 6;                      // FILTER MOD: +/- 6 octaves of the envelope
    const float g = HxG(100.0f * powf(120.0f, v[1]) * exp2f(fm * E[0]));  // CUTOFF: 100 Hz .. 12 kHz (a block at a time)
    const float comp = 0.4f + 0.6f * std::min(1.0f, k);
    for (int i = 0; i < n; ++i, ++s) {
      iv.ph[0] += fa * dt; if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      float x = Sin1(iv.ph[0]);
      if (mode < 2) {
        iv.ph[1] += f2 * dt; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
        iv.ph[2] += f3 * dt; if (iv.ph[2] >= 1) iv.ph[2] -= 1;
        x += (Sin1(iv.ph[1]) * 0.6f + Sin1(iv.ph[2]) * 0.35f) * E[1];
      }
      x = FastTanh(x * 1.8f);                                    // the rimshot's bite
      float lp, bp;
      HxSvf(E + 4, x, g, k, lp, bp);
      float y = ft == 0 ? lp : ft == 1 ? bp * std::max(k, 0.25f) * 1.6f : x - k * bp - lp;
      out[i] = Drive(FastTanh(y * comp) * E[0]) * 0.95f;
      E[0] *= kd; E[1] *= ko;
    }
    live = E[0];
    break;
  }
  case 6: case 7: {  // ----------------------------------------- CL HAT, OP HAT (after the 808)
    static const float kR[6] = {1.0f, 1.4827f, 1.8003f, 2.5461f, 2.6303f, 3.8968f};
    const float base = 205.3f * exp2f((v1 - 0.5f) * 2) * sm;     // TUNE (ours): an octave either way
    const float g = HxG(2000.0f * powf(7.0f, v[1]));             // CUTOFF: 2 .. 14 kHz
    const float k = 1.6f * powf(0.08f, L[2]);                    // RESONANCE (ours)
    const bool filt = L[0] >= 0.5f;
    const float kd = HxK60(piece == 6 ? 0.01f * powf(40.0f, v[2]) : 0.03f * powf(166.0f, v[2]));  // CH 10-400 ms, OH 30 ms-5 s
    const float hp = HxOnePole(1500.0f);                         // the 808's high-pass after the band (12 dB)
    const float nz = L[1];
    for (int i = 0; i < n; ++i, ++s) {
      float w = iv.Rnd() * 2 - 1, metal = 0;
      for (int j = 0; j < 6; ++j) {
        float d = std::min(base * kR[j] * dt, 0.45f);
        iv.ph[j] += d; if (iv.ph[j] >= 1) iv.ph[j] -= 1;
        metal += ShapePulse(iv.ph[j], d, 0.5f);
      }
      float x = metal * 0.25f * (1 - nz) + w * nz;
      float lp, bp;
      HxSvf(E + 4, x, g, k, lp, bp);
      float y = filt ? bp * k * 2.2f : x * 0.7f;
      E[9] += hp * (y - E[9]); y -= E[9];
      E[13] += hp * (y - E[13]); y -= E[13];
      out[i] = Drive(y * E[0]) * 1.1f;
      E[0] *= kd;
    }
    live = E[0];
    break;
  }
  default: {  // ---------------------------------------------- CRASH, RIDE (synthesised; samples on the HexDrums)
    const bool ride = piece == 9;
    static const float kRc[6] = {1.0f, 1.3826f, 1.7231f, 2.2617f, 2.6964f, 3.4385f};
    static const float kRr[6] = {1.0f, 1.4142f, 1.8611f, 2.3125f, 2.9483f, 3.5791f};
    static const float kB[4] = {1.0f, 2.08f, 2.76f, 3.52f};
    const float* R = ride ? kRr : kRc;
    const float pf = std::max(0.25f, std::min(4.0f, exp2f((v1 - 0.5f) * 2) * sm));  // PITCH: the "playback rate"
    const float base = (ride ? 470.0f : 330.0f) * pf, bell = (ride ? 620.0f : 520.0f) * pf;
    const float g = HxG((1500.0f * powf(5.0f, v[1])) * pf);      // COLOUR: the high-pass, 1.5 .. 7.5 kHz
    const float lp = HxOnePole(4000.0f * powf(4.0f, v[1]) * pf);
    const float kd = HxK60(0.15f * powf(40.0f, v[2]));           // DECAY: 150 ms .. 6 s
    const float ks = HxKt(0.008f), kbl = HxKt(ride ? 0.6f : 0.25f), kn = HxKt(ride ? 0.9f : 1.4f);
    const float nrate = std::min(1.0f, pf);                      // the noise slows with the rate below 1
    const bool loop = ride && L[3] >= 0.5f;
    const int lpN = (int)(0.22f / pf * kSR);
    const float metal = L[0], bl = L[1], stick = L[2];
    for (int i = 0; i < n; ++i, ++s) {
      int& pos = iv.exi[2];
      if (loop && pos >= lpN) {                                  // the loop: the "sample" starts again
        pos = 0; E[1] = E[2] = E[3] = 1;
        for (int j = 0; j < 10; ++j) iv.ph[j] = 0;
      }
      float w = iv.Rnd() * 2 - 1;
      float m[6];
      for (int j = 0; j < 6; ++j) {
        float d = std::min(base * R[j] * dt, 0.45f);
        iv.ph[j] += d; if (iv.ph[j] >= 1) iv.ph[j] -= 1;
        m[j] = ShapePulse(iv.ph[j], d, 0.5f);
      }
      float ring = (m[0] * m[1] + m[2] * m[3] + m[4] * m[5]) * 0.33f;
      E[11] += nrate; if (E[11] >= 1) { E[11] -= floorf(E[11]); E[10] = w; }
      float x = ring * metal + E[10] * (1 - metal);
      float flp, fbp;
      HxSvf(E + 4, x, g, 1.0f, flp, fbp);
      float hpo = x - fbp - flp;
      E[12] += lp * (hpo - E[12]);
      float bsum = 0;
      for (int j = 0; j < 4; ++j) {
        float d = bell * kB[j] * dt;
        iv.ph[6 + j] += d; if (iv.ph[6 + j] >= 1) iv.ph[6 + j] -= 1;
        bsum += Sin1(iv.ph[6 + j]) * (j == 0 ? 0.5f : 0.3f);
      }
      float att = std::min(1.0f, pos * (1.0f / (0.003f * kSR)));
      float smp = E[12] * 1.6f * E[3] * att + bsum * bl * E[2] * 0.8f + w * stick * E[1] * 0.9f;
      out[i] = Drive(smp * E[0]) * 0.62f;
      E[0] *= kd; E[1] *= ks; E[2] *= kbl; E[3] *= kn;
      ++pos;
    }
    live = E[0];
    break;
  }
  }
  // the output stage: clean to 0.9, then a soft knee that never passes 1.2 (extreme knobs)
  for (int i = 0; i < n; ++i) {
    float y = out[i], m = fabsf(y);
    if (m > 0.9f) out[i] = copysignf(0.9f + 0.3f * FastTanh((m - 0.9f) * (1.0f / 0.3f)), y);
  }
  if (live < 1e-4f && s > 48) iv.done = true;
}
