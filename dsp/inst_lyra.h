// FM-STEP: LYRA, kind 25, engine 49. After the SOMA Lyra-8 (Instruments/LYRA-8_manual_Eng_V2_1.pdf),
// written from its manual: the Lyra's eight voices come in four pairs, and one FM-STEP note plays one
// pair: voices A and B (B tuned by ear against A, p4: no tempered scale), their SHARP, the pair's
// sensor envelope, its MOD from a neighbouring pair, the HYPER LFO or the whole output (TOTAL FB),
// and the DISTORTION after it. The track's VOICES make the eight voices (four notes = four pairs).
//
// VOICE: SHARP (the pair's wave, sine-ish triangle > square, p4; it shapes what modulates too), MOD
//   (the modulation depth, p4: high settings bright, near the top the loop runs wild), DRIVE (the
//   DISTORTION, p6), SHIFT + K3: MIX (dry / distorted, p6)
// PAIR: TUNE B (voice B +/- an octave from A, untempered), BEAT (B a constant 0..8 Hz above, so the
//   pair breathes), RANGE (BASS: voices 1-2's lower range, MID: 3-6, HIGH: 7-8, twice as high, p4),
//   SHIFT: BLEND (A .. B)
// MOD: SOURCE (OFF: the centre position; PAIR: the next pair as FM source; LFO: the HYPER LFO; TOTAL FB:
//   the output after the distortion, p4 #6, #10), NEXT (the next pair's pitch, x0.25 .. x4 of A), STRUCT
//   (OPEN, or LOOP: this pair modulates the next one back, the 34>56 78>12 switch's closed loop, p4 #9)
// SENSOR (the pair's own envelope, p3): TOUCH (how slow it opens: a light touch is a slow attack; the
//   key's velocity is the pressure, which opens it only partly), HOLD (its floor: the pair never falls
//   below, p4 #8), BEND (the envelope pulls the pitch: flat as it opens and as it dies, p10 "the
//   envelope generators are part of the oscillators"), SHIFT: FAST (a fast fall, less sensitive keys,
//   HOLD needs to be higher, p3 #2)
// HYPER LFO (p5): FREQ A, FREQ B (0.05 .. 40 Hz), AND/OR (OR: the two squares added, with an analog
//   gradient; AND: high only while both are), SHIFT: LINK (A frequency-modulates B)
// ORGANISM: VIBRATO (each voice its own rate, p5 #11), DRIFT (each voice wanders, slowly), NOISE (the
//   Lyra's open, noisy circuit and its crosstalk: hiss, and the silent next pair bleeding in, p10)
//
// Modelled: the FM bends the voices' pitch (as an organ generator's CV would: it never runs backwards
// or stalls), its swing larger the lower the voice (p8: the lower range is the most sensitive; here
// sqrt(110 Hz / f), up to 2.5x); a voice's pull on the FM fades with its envelope (p2); the envelope is
// the VCA before the distortion, so soft touches distort less. The modulation loops (LOOP, TOTAL FB)
// close a sample late, the next pair's pull a sub-sample late.
// Invented / our choices: the curves (MOD 3 v^2 octaves of swing at 110 Hz, the LFO 2 v^2 octaves,
// SHARP's gain 1 + 30 v^3, DRIVE's 1 .. 61x with a little asymmetry), the next pair as one voice (its
// own drift and vibrato), BEAT, BLEND, BEND, DRIFT. Left
// out: the MOD DELAY (two cross-fed lines need memory a voice doesn't have: the track's DELAY send is
// its place, FEEDBACK past ~.87 self-oscillates there too), the delay's SELF / LFO modulation, the
// distortion acting on the sum of all voices (here each pair distorts on its own), EXT IN, the CV and
// HOLD GATE inputs, and the TUNE / PITCH knobs per voice (the keys play the pitch).
//
// State: ph[0] voice A, ph[1] voice B, ph[2] the next pair (at the oversampled rate); os the
// oversampling. ex[0] the sensor envelope, ex[1] / ex[2] the HYPER LFO's A / B phases, ex[3] its
// output (slewed), ex[4] the output fed back (TOTAL FB), ex[5] the pair's last sum (LOOP), ex[6] / ex[7]
// the DC blocker, ex[8..10] each voice's drift (A, B, next), ex[11..13] their vibrato phases,
// ex[14..16] their vibrato rates (this voice's own), ex[17] the softened highs, ex[18] the next
// pair's last value, ex[20] the key's pressure (velocity). exi[4] 0x4C59 while the scratch is LYRA's (a voice that last played another
// instrument starts clean).
#pragma once

static inline float LyraSat(float x) {  // a cubic soft clip, flat from +/- 1.5 (1.0 there)
  x = std::max(-1.5f, std::min(1.5f, x));
  return x - 0.14814815f * x * x * x;
}
static inline float LyraExp2(float x) {  // 2^x, within 1e-4 (a cubic on the fraction)
  x = std::max(-20.0f, std::min(20.0f, x));
  float fi = floorf(x), f = x - fi;
  float p = 1.0f + f * (0.6951786f + f * (0.2261689f + f * 0.0786524f));
  union { float f; int32_t i; } u;
  u.i = ((int32_t)fi + 127) << 23;
  return p * u.f;
}
// a voice: the triangle bent sine-ish (organ-tone-like), then SHARP's gain g pushes it into a square;
// gn = 1 / LyraSat(min(g, 1.5)) keeps its peak at 1
static inline float LyraWave(float ph, float g, float gn) {
  float t = ShapeTri(ph);
  float s = t * (1.5f - 0.5f * t * t);
  return LyraSat(g * s) * gn;
}

static void LYRANoteOn(InstVoice& iv, int note, float vel, bool legato, bool restart) {
  (void)note;
  if (iv.exi[4] != 0x4C59) {  // the voice last played another instrument: its scratch isn't ours
    for (int i = 0; i < 24; ++i) iv.ex[i] = 0;
    iv.exi[0] = iv.exi[1] = 0;
    // this voice's own vibrato generators (p5: eight of them, each its own rate)
    uint32_t h = WyHash((uint32_t)(uintptr_t)&iv);
    for (int k = 0; k < 3; ++k) {
      iv.ex[14 + k] = 4.4f + 2.2f * ((h >> (k * 10)) & 0x3FF) / 1023.0f;
      iv.ex[11 + k] = ((h >> (k * 7 + 3)) & 0xFF) / 255.0f;
    }
    iv.exi[4] = 0x4C59;
  }
  iv.ex[20] = Clamp01(vel);
  if (restart && !legato) { iv.ex[1] = 0; iv.ex[2] = 0; }  // the HYPER LFO starts with the touch
}

static void LYRARender(InstVoice& iv, const InstParams& P, int note, float vel, float l0, float lvl, bool gate, float* out, int n) {
  (void)vel;
  const float dtS = 1.0f / kSR;
  const int os = g_os_now.load(std::memory_order_relaxed);
  const float* v = P.v;
  const float* PR = P.x[0];
  const float* MD = P.x[1];
  const float* SE = P.x[2];
  const float* LF = P.x[3];
  const float* OR = P.x[4];
  auto step = [](float u, int k) { return std::max(0, std::min(k - 1, (int)lrintf(Clamp01(u) * (k - 1)))); };
  const float pc = P.pitch_c * 0.01f;
  const float dl = (lvl - l0) / n;

  const float sharp = Clamp01(v[0]), mod = Clamp01(v[1]), drive = Clamp01(v[2]), dmix = Clamp01(v[3]);
  const float tuneB = (Clamp01(PR[0]) * 2 - 1) * 12;              // B: +/- an octave, untempered
  const float beat = 8.0f * PR[1] * PR[1];                         // B this many Hz above
  const float range = 12.0f * (step(PR[2], 3) - 1);                // BASS / MID / HIGH
  const float blend = Clamp01(PR[3]);
  const int src = step(MD[0], 4);                                  // OFF, PAIR, LFO, TOTAL FB
  const float nextR = exp2f(4 * Clamp01(MD[1]) - 2);               // the next pair: x0.25 .. x4
  const bool loop = MD[2] >= 0.5f && src == 1;
  const bool fast = SE[3] >= 0.5f;

  // the sensor envelope (p3): the key's pressure opens it (part way for a soft key), at TOUCH's pace;
  // let go, it falls (slowly, or fast with FAST); HOLD is its floor (FAST needs more of it)
  const float pr = iv.ex[20];
  const float T = fast ? 0.2f + 0.8f * pr * sqrtf(pr) : 0.35f + 0.65f * pr;
  const float H = fast ? Clamp01(1.4f * SE[1] - 0.4f) : Clamp01(SE[1]);
  const float touch = 0.003f * powf(1000.0f, Clamp01(SE[0]));     // 3 ms .. 3 s
  const float fall = fast ? 0.12f : 2.5f;
  const float e0 = iv.ex[0];
  {
    float tau = gate ? touch : (iv.ex[0] < H ? touch : fall);
    float k = 1 - expf(-2.3f * n * dtS / tau);
    iv.ex[0] += ((gate ? T : 0.0f) - iv.ex[0]) * k;
  }
  const float e1 = iv.ex[0], de = (e1 - e0) / n;
  const float effM = std::max(H, 0.5f * (e0 + e1));               // the block's envelope, with the floor

  // the voices' pitch: the key, the range, BEND (flat as the envelope is down), vibrato, drift
  const float vib = 0.35f * OR[0] * OR[0];                         // semitones
  const float dr = 0.6f * OR[1] * OR[1];
  const float bendSt = -5.0f * SE[2] * SE[2] * (1 - std::min(1.0f, effM / T));
  float pv[3];
  for (int k = 0; k < 3; ++k) {
    float& ph = iv.ex[11 + k];
    ph += iv.ex[14 + k] * n * dtS;
    if (ph >= 1) ph -= 1;
    float& d = iv.ex[8 + k];
    d = d * 0.9997f + (iv.Rnd() - 0.5f) * 0.033f;
    pv[k] = vib * Sin1(ph) + dr * d;
  }
  const float base = (float)note + pc + range + bendSt;
  const float nyq = 0.45f * kSR;
  const float hzA = std::min(nyq, NoteHz(base + pv[0]));
  const float hzB = std::min(nyq, NoteHz(base + tuneB + pv[1]) + beat);
  const float hzN = std::min(nyq, NoteHz(base + pv[2]) * nextR);
  const float breath = 1 + 0.12f * OR[1] * iv.ex[8];             // the drift breathes in the level too

  // SHARP: the envelope sharpens it a little too (p10: the envelope is a waveshaper as well); the gain
  // is held down where the square's edges would fold back past the rate
  const float gS = 1 + 30 * sharp * sharp * sharp * (0.75f + 0.25f * effM);
  auto gcap = [&](float hz) { return std::max(1.0f, std::min(gS, 0.07f * os * kSR / std::max(hz, 1.0f))); };
  const float gA = gcap(hzA), gB = gcap(hzB), gN = gcap(hzN);
  const float nA = 1 / LyraSat(std::min(gA, 1.5f)), nB = 1 / LyraSat(std::min(gB, 1.5f)), nN = 1 / LyraSat(std::min(gN, 1.5f));
  const float ga = sqrtf(1 - blend), gb = sqrtf(blend);

  // MOD, in octaves of swing; the lower a voice, the more it feels it (p8)
  const float Dk = 3.0f * mod * mod;
  auto sens = [](float hz) { return std::min(2.5f, sqrtf(110.0f / std::max(hz, 1.0f))); };
  const float octP = Dk * sens(hzA), octN = loop ? 0.7f * Dk * sens(hzN) : 0.0f;
  const float lfoOct = 2.0f * mod * mod;
  // the HYPER LFO
  const float fA = 0.05f * powf(800.0f, Clamp01(LF[0])), fB = 0.05f * powf(800.0f, Clamp01(LF[1]));
  const bool andMode = LF[2] >= 0.5f, link = LF[3] >= 0.5f;
  const float slew = 1 - expf(-6.2831853f * (andMode ? 300.0f : 40.0f) * dtS);  // OR's analog gradient

  // the distortion
  const float pre = 1 + 60 * drive * drive, bias = 0.3f * drive, tb = FastTanh(bias);
  const float wg = 0.3f;
  const bool dist = drive > 0.002f && dmix > 0.002f;
  const float nz = 0.08f * OR[2] * OR[2], bleed = 0.35f * OR[2];
  const float dto = dtS / os;
  const float mxd = 0.45f;

  float pa = iv.ph[0], pb = iv.ph[1], pn = iv.ph[2];
  float fbm = iv.ex[4], pairM = iv.ex[5], wn = iv.ex[18];
  float e = e0;
  for (int i = 0; i < n; ++i) {
    e += de;
    const float eff = std::max(H, e);
    // the HYPER LFO (at the rate)
    float lf = 1;
    {
      float& la = iv.ex[1];
      float& lb = iv.ex[2];
      la += fA * dtS; if (la >= 1) la -= 1;
      float triA = 1 - 4 * fabsf(la - 0.5f);
      lb += fB * (link ? 1 + 0.7f * triA : 1.0f) * dtS; if (lb >= 1) lb -= floorf(lb);
      float sa = la < 0.5f ? 1.0f : -1.0f, sb = lb < 0.5f ? 1.0f : -1.0f;
      float raw = andMode ? (sa > 0 && sb > 0 ? 1.0f : -1.0f) : 0.5f * (sa + sb);
      iv.ex[3] += (raw - iv.ex[3]) * slew;
      if (src == 2) lf = LyraExp2(lfoOct * iv.ex[3]);
    }
    const float dA = hzA * lf * dto, dB = hzB * lf * dto, dN = hzN * dto;
    const float oP = octP * (src == 1 ? eff : 3.0f);     // the next pair's pull fades with its envelope
    const float oN = octN * eff;
    const float ee = eff;
    // TOTAL FB: the output, taken once a sample (the loop's own small delay)
    const float fmT = src == 3 ? LyraExp2(oP * std::max(-0.5f, std::min(0.5f, fbm))) : 1.0f;
    // LOOP: this pair moves the next one back (taken once a sample too)
    const float dNm = oN != 0 ? std::min(mxd, dN * LyraExp2(oN * pairM)) : dN;
    auto voice = [&](float u) {
      // the next pair moves A and B by where it was a sub-sample ago (so the two run side by side)
      float fm = src == 1 ? LyraExp2(oP * wn) : fmT;
      pn += dNm;
      if (pn >= 1) pn -= 1;
      wn = LyraWave(pn, gN, nN);
      pa +=std::min(mxd, dA * fm); if (pa >= 1) pa -= 1;
      pb += std::min(mxd, dB * fm); if (pb >= 1) pb -= 1;
      float pair = LyraWave(pa, gA, nA) * ga + LyraWave(pb, gB, nB) * gb;
      pairM = pair * 0.7f;
      // the envelope is the voice's VCA, before the distortion; the noise and the bleed are there always
      float x = pair * 0.33f * ee + u + bleed * 0.05f * wn;
      if (dist) {
        float w = (FastTanh(pre * x + bias) - tb) * wg;
        x += (w - x) * dmix;
      }
      fbm = x;
      return x;
    };
    const float w = (iv.Rnd() * 2 - 1) * nz;
    float y = os > 1 ? iv.os.Run(w, os, voice) : voice(w);
    // the DC (the distortion's asymmetry), the highs a little softer (p2: tuned for the stage)
    float hp = y - iv.ex[6] + 0.9984f * iv.ex[7];
    iv.ex[6] = y; iv.ex[7] = hp;
    iv.ex[17] += 0.62f * (hp - iv.ex[17]);
    out[i] = iv.ex[17] * breath * (l0 + dl * (i + 1));
  }
  iv.ph[0] = pa; iv.ph[1] = pb; iv.ph[2] = pn;
  iv.ex[4] = fbm; iv.ex[5] = pairM; iv.ex[18] = wn;
}
