// FM-STEP 0.17.0: IMPAC, engine 34 (kind 10), a drum machine after the Arturia DrumBrute Impact
// (Instruments/drumbrute-impact_Manual_1_0_EN.pdf, its instruments chapter 3), written from the
// manual's descriptions; no circuit or firmware is copied. Percussive, like DRUM (InstPerc): every
// hit runs its own envelopes to the end (the gate and the AMP page don't shape it) and sets iv.done
// when it has died away.
//
// The piece (x33, set by the sound, INSTRUMENT K2 steps through them) is one of the Impact's ten
// instruments: 0 KICK, 1 SNARE 1, 2 SNARE 2, 3 TOM HI, 4 TOM LO, 5 CYMBAL, 6 COWBELL, 7 CL HAT,
// 8 OP HAT, 9 FM DRUM (x33 = piece / 9).
// VOICE: K1, K2 the piece's panel knobs, K3 its COLOR switch (OFF, ON), SHIFT: DIST (the output
// distortion, 0 off).
//   KICK     PITCH, DECAY, COLOR DRIVE          SNARE 1  TONE/SNAP, DECAY, COLOR BODY
//   SNARE 2  TONE, DECAY, COLOR CLAP            TOM HI/LO PITCH, DECAY*, COLOR DECAY (longer)
//   CYMBAL   PITCH*, CYM DECAY, COLOR CYM TONE  COWBELL  PITCH*, DECAY*, TONE* (no Color, p31)
//   CL HAT   HATS TONE, DECAY*, COLOR CH DECAY  OP HAT   HATS TONE, OH DECAY, COLOR HARMONICS
//   FM DRUM  CARRIER PITCH, DECAY, COLOR PITCH ENV
// OSCILLATOR (one layer, the piece's insides; the manual is silent here, all ours), SHIFT: ACCENT:
//   KICK SWEEP, CLICK, DRIVE · SNARE 1 TUNE, SNAPPY, BODY · SNARE 2 RESONANCE, SWEEP, CLAP
//   TOMS SWEEP, SKIN, LONG · CYMBAL METAL, BRIGHT, TONE · COWBELL DETUNE, RESONANCE, RING
//   HATS METAL, RESONANCE, LONG / HARMONICS · FM DRUM MOD PITCH, FM AMOUNT, ENV DEPTH
// (* not on the Impact's panel: there the piece has no such knob.) A third knob of each layer is
// how far its COLOR goes. ACCENT: the Impact's accent (p29: "increases the decay time and/or timbre
// slightly"), on a velocity over 0.85 (iv.accent); the knob is how much it does.
// The note moves the piece's tuning (C4 = as set), so the drums play chromatically.
//
// Left out: the LEVEL knobs (the track's), the closed hat cutting the open one and the two hats /
// two toms / cymbal-cowbell sharing a circuit (each hit here is its own voice), the per-step Color
// track (a sound's COLOR is fixed; make a second sound), the individual outputs.
//
// Voice state: ph[0..7] (oscillator phases), iv.os (DIST's 4x), iv.done, and the scratch:
//   ex[0]  main amplitude envelope      ex[1]  second envelope (snap, skin, ring tail)
//   ex[2]  pitch / filter sweep          ex[3]  click / attack burst
//   ex[4..5]   filter A's states         ex[6..7]   filter B's
//   ex[8..9]   filter C's                ex[10] DIST's tone filter, ex[11] DIST's DC blocker in,
//   ex[12] DIST's DC blocker out         ex[13] skin noise low-pass
//   exi[0] samples since the hit
#pragma once

static const int kImpacPieces = 10;

// a zero-delay state variable filter (Zavalishin's), coefficients per block, states in ex[]
struct ImpSvf {
  float k = 1, a1 = 1, a2 = 0, a3 = 0;
  void Set(float hz, float q) {
    float g = GTan(hz, 20.0f, 1);
    k = 1.0f / q;
    a1 = 1.0f / (1 + g * (g + k)); a2 = g * a1; a3 = g * a2;
  }
  // returns band-pass; lp / hp out
  inline float Run(float x, float& s1, float& s2, float* lp, float* hp) const {
    float v3 = x - s2, v1 = a1 * s1 + a2 * v3, v2 = s2 + a2 * s1 + a3 * v3;
    s1 = 2 * v1 - s1; s2 = 2 * v2 - s2;
    if (lp) *lp = v2;
    if (hp) *hp = x - k * v1 - v2;
    return v1;
  }
};

// a band-limited square, -1..1, phase advanced
static inline float ImpSquare(float& ph, float inc) {
  ph += inc; if (ph >= 1) ph -= 1;
  float p2 = ph + 0.5f; if (p2 >= 1) p2 -= 1;
  return (ph < 0.5f ? 1.0f : -1.0f) + Blep(ph, inc) - Blep(p2, inc);
}

static inline float ImpDecay(float sec) { return expf(-6.9f / (kSR * std::max(0.001f, sec))); }  // -60 dB in sec

static void IMPACNoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note; (void)vel; (void)legato; (void)restart;
  for (int i = 0; i < 8; ++i) iv.ph[i] = 0;
  for (int i = 0; i < 16; ++i) iv.ex[i] = 0;
  iv.ex[0] = iv.ex[1] = iv.ex[2] = iv.ex[3] = 1;
  iv.exi[0] = 0;
  iv.os = Os4{};
  iv.done = false;
}

static void IMPACRender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel; (void)l0; (void)lvl; (void)gate;
  if (iv.done) { for (int i = 0; i < n; ++i) out[i] = 0; return; }
  const float dt = 1.0f / kSR;
  const float* v = P.v;
  const float* L = P.x[0];
  const int piece = std::max(0, std::min(kImpacPieces - 1, (int)lrintf(Clamp01(P.x[3][3]) * (kImpacPieces - 1))));
  const float k1 = Clamp01(v[0] + P.v1_mod), k2 = Clamp01(v[1]);
  const bool color = v[2] >= 0.5f;
  const float acc = iv.accent ? Clamp01(L[3]) : 0.0f;               // ACCENT
  const float semis = (float)note - 60.0f + P.pitch_c * 0.01f;
  const float kp = exp2f(semis / 12.0f);
  float* e = iv.ex;
  float alive = 0;  // the loudest envelope at the block's end (for iv.done)

  switch (piece) {
  case 0: {  // KICK: a sine whose pitch falls from SWEEP, a click, COLOR: DRIVE (its own, p34)
    const float f0 = 38.0f * powf(3.0f, k1) * kp;                  // PITCH 38 .. 114 Hz at C4
    const float dec = 0.08f * powf(16.0f, k2) * (1 + 0.35f * acc);  // DECAY 80 ms .. 1.3 s
    const float sweep = L[0] * 30.0f + acc * 5.0f;                 // semitones at the hit
    const float ka = ImpDecay(dec), kpe = expf(-dt / 0.018f), kc = expf(-dt / 0.0012f);
    const float dg = color ? 2.0f + L[2] * 16.0f : 1.0f + acc * 0.8f, dn = 1.0f / FastTanh(dg);
    for (int i = 0; i < n; ++i) {
      float f = f0 * exp2f(sweep * e[2] * (1.0f / 12.0f));
      iv.ph[0] += std::min(f * dt, 0.45f); if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      float s = Sin1(iv.ph[0]);
      float a = e[0] * (2 - e[0]);                                 // a rounded knee at the top
      float y = s * a;
      y += L[1] * e[3] * (0.9f + 0.6f * (iv.Rnd() * 2 - 1)) * 0.8f;   // CLICK: the beater
      y = FastTanh(y * dg) * dn;
      e[0] *= ka; e[2] *= kpe; e[3] *= kc;
      out[i] = y * 0.9f;
    }
    alive = e[0];
    break;
  }
  case 1: {  // SNARE 1: two tuned tones and the snap (noise), TONE/SNAP between, COLOR: BODY
    const float body = color ? L[2] : 0.0f;
    const float ft = 140.0f * exp2f(L[0] * 1.4f - body * 0.35f) * kp;   // TUNE 140 .. 370 Hz; BODY lowers it
    const float tdec = 0.11f * (1 + 2.2f * body) * (1 + 0.2f * acc);
    const float sdec = 0.06f * powf(8.0f, k2) * (1 + 0.6f * body) * (1 + 0.25f * acc);  // DECAY: the snap
    const float tg = 1.15f * (1 - k1) + 0.1f, sg = 0.15f + 1.1f * k1;  // TONE / SNAP
    ImpSvf hp; hp.Set((1200.0f + L[1] * 5000.0f) * (1 - 0.3f * body), 0.7f);  // SNAPPY: the snap's low edge
    ImpSvf lp; lp.Set(9000.0f - 3000.0f * body + 3000.0f * acc, 0.6f);
    const float ka = ImpDecay(tdec), ka2 = ImpDecay(tdec * 0.6f), ks = ImpDecay(sdec), kpe = expf(-dt / 0.012f);
    for (int i = 0; i < n; ++i) {
      float f = ft * exp2f(e[2] * 0.25f);                          // a few semitones' drop
      iv.ph[0] += std::min(f * dt, 0.45f); if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += std::min(f * 1.78f * dt, 0.45f); if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      float tone = Sin1(iv.ph[0]) * e[0] + 0.6f * Sin1(iv.ph[1]) * e[3];
      float w = iv.Rnd() * 2 - 1, h, l;
      hp.Run(w, e[4], e[5], nullptr, &h);
      lp.Run(h, e[6], e[7], &l, nullptr);
      float snap = l * e[1] * (1 + 0.8f * e[2]);
      out[i] = FastTanh((tone * tg + snap * sg * 1.6f) * 1.1f) * 0.85f;
      e[0] *= ka; e[3] *= ka2; e[1] *= ks; e[2] *= kpe;
    }
    alive = std::max(e[0], e[1]);
    break;
  }
  case 2: {  // SNARE 2: noise through a resonant filter that sweeps down (TONE), COLOR: CLAP
    const bool clap = color;
    const float cl = L[2];
    const float fc = 500.0f * powf(14.0f, k1) * kp;                 // TONE: 500 Hz .. 7 kHz
    const float dec = 0.05f * powf(12.0f, k2) * (1 + 0.25f * acc) * (clap ? 1.2f : 1.0f);  // 50 .. 600 ms
    const float q = 0.7f + L[0] * L[0] * 9.0f;                      // RESONANCE
    const float sw = L[1] * 2.5f + acc * 0.5f;                     // SWEEP: octaves above, falling
    const float ff = (clap ? 1100.0f * powf(2.0f, (k1 - 0.5f) * 1.5f) * kp : fc) * exp2f(sw * e[2]);
    ImpSvf bp; bp.Set(ff, clap ? 1.6f + q * 0.3f : q);
    ImpSvf hp; hp.Set(clap ? 700.0f : 180.0f, 0.7f);
    const float ka = ImpDecay(dec), kpe = expf(-dt * n / 0.025f) , spc = 0.007f + cl * 0.008f;  // CLAP: 7 .. 15 ms apart
    for (int i = 0; i < n; ++i) {
      float tt = (iv.exi[0] + i) * dt;
      float w = iv.Rnd() * 2 - 1, l, h;
      float b = bp.Run(w, e[4], e[5], &l, nullptr);
      float y = clap ? b * 1.6f : b * (1.2f / sqrtf(q)) + l * 0.35f;
      hp.Run(y, e[6], e[7], nullptr, &h);
      float env = e[0];
      if (clap) {  // three quick claps, then the tail
        if (tt < 3 * spc) { float ph = fmodf(tt, spc); env = expf(-ph / 0.0025f) * (1.0f - 0.1f * (tt / spc)); }
        else env = e[0] * 0.75f;
      }
      out[i] = FastTanh(h * env * 1.4f) * 0.85f;
      e[0] *= ka;
    }
    e[2] *= kpe;
    alive = (clap && iv.exi[0] * dt < 3 * spc) ? 1.0f : e[0];
    break;
  }
  case 3: case 4: {  // TOM HI / LO: a sine that falls a little, the skin, COLOR: DECAY (longer)
    const bool lo = piece == 4;
    const float f0 = 90.0f * powf(3.2f, k1) * (lo ? 0.64f : 1.0f) * kp;  // PITCH (both toms, p30)
    const float dec = 0.12f * powf(5.0f, k2) * (lo ? 1.3f : 1.0f) * (color ? 1 + 3.0f * L[2] : 1.0f) * (1 + 0.2f * acc);
    const float sweep = L[0] * 9.0f + acc * 1.5f;
    const float ka = ImpDecay(dec), ks = ImpDecay(0.035f), kpe = expf(-dt / (0.04f + dec * 0.15f));
    for (int i = 0; i < n; ++i) {
      float f = f0 * exp2f(sweep * e[2] * (1.0f / 12.0f));
      iv.ph[0] += std::min(f * dt, 0.45f); if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      float s = Sin1(iv.ph[0]);
      float w = iv.Rnd() * 2 - 1;
      e[13] += 0.25f * (w - e[13]);
      float y = s * e[0] * (2 - e[0]) + L[1] * e[13] * e[1] * 1.6f;
      out[i] = FastTanh(y * 1.15f) * 0.88f;
      e[0] *= ka; e[1] *= ks; e[2] *= kpe;
    }
    alive = e[0];
    break;
  }
  case 5: case 7: case 8: {  // CYMBAL, CL HAT, OP HAT: six squares (METAL) and noise, high-passed
    const bool cym = piece == 5;
    // the 808's six (205.3, 304.4, 369.6, 522.7, 540, 800 Hz) for both; the hats an octave up and more
    static const float kR[6] = {1.0f, 1.4827f, 1.8003f, 2.5460f, 2.6303f, 3.8967f};
    const float base = (cym ? 205.3f * exp2f((k1 - 0.5f) * 2.0f) : 410.0f) * kp;  // CYMBAL: PITCH; hats: the note
    float dec;
    float harm;                                                    // the squares rung against each other
    if (cym) { dec = 0.3f * powf(10.0f, k2); harm = color ? L[2] : 0.0f; }               // CYM DECAY, CYM TONE
    else if (piece == 7) { dec = 0.025f * powf(4.0f, k2) * (color ? 1 + 2.5f * L[2] : 1.0f); harm = 0; }  // CH DECAY
    else { dec = 0.15f * powf(12.0f, k2); harm = color ? L[2] : 0.0f; }                  // OH DECAY, HARMONICS
    dec *= 1 + 0.2f * acc;
    const float metal = L[0];
    float hpf = cym ? 2000.0f * powf(4.5f, L[1]) : 3500.0f * powf(3.5f, k1);  // BRIGHT / HATS TONE
    hpf *= 1 + 0.15f * acc;
    const float q = cym ? 0.9f : 0.7f + L[1] * 3.0f;
    ImpSvf hp1; hp1.Set(hpf, q);
    ImpSvf bpA; bpA.Set(cym ? 3440.0f : 7100.0f, 1.2f);
    ImpSvf hp2; hp2.Set(hpf * 0.8f, 0.7f);
    const float ka = ImpDecay(dec), kc = ImpDecay(cym ? dec * 0.15f : dec * 0.5f);
    float inc[6];
    for (int k = 0; k < 6; ++k) inc[k] = std::min(0.45f, base * kR[k] * dt);
    for (int i = 0; i < n; ++i) {
      float sq[6];
      for (int k = 0; k < 6; ++k) sq[k] = ImpSquare(iv.ph[k], inc[k]);
      float sum = (sq[0] + sq[1] + sq[2] + sq[3] + sq[4] + sq[5]) * 0.2f;
      float x = sum;
      if (harm > 0.001f) {  // ring the pairs: the clang moves to the sums and differences
        float rm = (sq[0] * sq[3] + sq[1] * sq[5] + sq[2] * sq[4]) * 0.38f;
        x += (rm - x) * harm;
      }
      float w = iv.Rnd() * 2 - 1;
      x = w * 0.6f + (x - w * 0.6f) * metal;
      float h1, h2;
      float b = bpA.Run(x, e[4], e[5], nullptr, nullptr);
      hp1.Run(x + b * 0.8f, e[6], e[7], nullptr, &h1);
      hp2.Run(h1, e[8], e[9], nullptr, &h2);
      float env = cym ? e[0] * (0.75f + 0.25f * e[1]) : e[0];
      out[i] = FastTanh(h2 * env * 2.2f) * 0.8f;
      e[0] *= ka; e[1] *= kc;
    }
    alive = e[0];
    break;
  }
  case 6: {  // COWBELL: two squares a fifth-ish apart, a band-pass, a fast drop then a ring (no Color)
    const float f1 = 540.0f * exp2f((k1 - 0.5f) * 2.0f) * kp;      // PITCH: 540 Hz at the middle
    const float ratio = 1.2f + 0.6f * L[0];                        // DETUNE: 1.48 (the 808's) at .47
    const float dec = 0.08f * powf(8.0f, k2) * (1 + 0.2f * acc);    // DECAY: the ring
    ImpSvf bp; bp.Set(1000.0f * powf(4.0f, Clamp01(v[2])) * kp, 1.0f + L[1] * 6.0f);  // TONE, RESONANCE
    ImpSvf hp; hp.Set(400.0f * kp, 0.7f);
    const float ring = 0.15f + 0.6f * L[2];                         // RING: how much of it rings on
    const float ka = ImpDecay(0.025f), kr = ImpDecay(dec);
    const float i1 = std::min(0.45f, f1 * dt), i2 = std::min(0.45f, f1 * ratio * dt);
    for (int i = 0; i < n; ++i) {
      float s = ImpSquare(iv.ph[0], i1) + ImpSquare(iv.ph[1], i2);
      float h, b = bp.Run(s, e[4], e[5], nullptr, nullptr);
      hp.Run(b, e[6], e[7], nullptr, &h);
      float env = e[0] * (1 - ring) + e[1] * ring;
      out[i] = FastTanh(h * env * 1.5f) * 0.85f;
      e[0] *= ka; e[1] *= kr;
    }
    alive = std::max(e[0], e[1]);
    break;
  }
  default: {  // FM DRUM: a sine carrier, a sine modulator (MOD PITCH, FM AMOUNT), COLOR: PITCH ENV
    const float fc = 30.0f * exp2f(k1 * 6.5f) * kp;                 // CARRIER PITCH 30 Hz .. 2.7 kHz
    const float fm = 20.0f * exp2f(L[0] * 8.0f) * kp;              // MOD PITCH 20 Hz .. 5 kHz
    const float idx = L[1] * L[1] * 1.6f * (1 + 0.25f * acc);      // FM AMOUNT, in cycles of phase
    const float dec = 0.04f * powf(40.0f, k2) * (1 + 0.25f * acc); // DECAY 40 ms .. 1.6 s
    const float pe = color ? 6.0f + L[2] * 30.0f : 0.0f;           // PITCH ENV: semitones above, falling
    const float ka = ImpDecay(dec), kpe = expf(-dt / 0.035f);
    const float im = fm * dt;
    for (int i = 0; i < n; ++i) {
      float f = pe > 0 ? fc * exp2f(pe * e[2] * (1.0f / 12.0f)) : fc;
      iv.ph[0] += std::min(f * dt, 0.45f); if (iv.ph[0] >= 1) iv.ph[0] -= 1;
      iv.ph[1] += im; if (iv.ph[1] >= 1) iv.ph[1] -= 1;
      float m = Sin1(iv.ph[1]) * idx * (0.35f + 0.65f * e[0]);       // the modulator dies with the hit
      float y = Sin1(iv.ph[0] + m) * e[0] * (2 - e[0]);
      out[i] = y * 0.85f;
      e[0] *= ka; e[2] *= kpe;
    }
    alive = e[0];
    break;
  }
  }

  // DIST (SHIFT + K3): the output distortion (p10), here the piece's own; 0 is off (its button)
  const float dist = Clamp01(v[3]);
  if (dist > 0.01f) {
    const float g = 1.0f + 30.0f * dist * dist, bias = 0.3f * dist, tb = FastTanh(bias);
    const float mk = 1.0f / (FastTanh(g + bias) - tb);         // a full-scale hit stays about full scale
    const float ktone = 1 - expf(-6.2831853f * (14000.0f - 7000.0f * dist) * dt);
    const int os = g_os_now.load(std::memory_order_relaxed);
    auto shape = [&](float u) { float c = FastTanh(u * g + bias) - tb; return c + 0.25f * dist * (c * c * c - c); };
    for (int i = 0; i < n; ++i) {
      float x = out[i];
      float y = os > 1 ? iv.os.Run(x, os, shape) : shape(x);
      y *= mk;
      e[10] += ktone * (y - e[10]);                                // the circuit's top end
      float d = e[10] - e[11] + 0.995f * e[12];                    // and the bias's DC away
      e[11] = e[10]; e[12] = d;
      out[i] = std::max(-1.0f, std::min(1.0f, d * 0.75f));
    }
  }

  iv.exi[0] += n;
  if (iv.exi[0] > (int)(0.004f * kSR) && alive < 1e-4f) iv.done = true;
}
