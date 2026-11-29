// PAD + TRACK EFFECTS (0.9.46). Original FM-STEP code (GPL-3.0-or-later).
// Included by padsampler.h.
//
// CHOP's effect pages: MOD (chorus, flanger, phaser, tremolo, vibrato), a
// tempo-synced ping-pong DELAY and a REVERB, for one pad (PAD) or for the
// whole sample track (TRACK). Each chain runs MOD -> DELAY -> REVERB; the
// AMOUNTs start at 0 (off), and a chain with every AMOUNT at 0 costs nothing.
//
// A pad borrows a unit from a pool of kPadFxUnits while it (or its tail)
// sounds; each sample track has its own unit. Units are only run while
// something goes in or their tail still rings.
//
// Command:
//   PFX <slot> <mtype> <mrate> <mdepth> <mamt> <ddiv> <dfb> <dtone> <damt> <rsize> <rtone> <ramt>
// Track effects are the sample track's T params tfx_* (lockable per step).

struct FxSet {
  int mtype = 0;  // 0 chorus, 1 flanger, 2 phaser, 3 tremolo, 4 vibrato
  float mrate = 0.3f, mdepth = 0.5f, mamt = 0;
  float ddiv = 4, dfb = 0.35f, dtone = 0.6f, damt = 0;
  float rsize = 0.5f, rtone = 0.6f, ramt = 0;
  bool On() const { return mamt > 1e-4f || damt > 1e-4f || ramt > 1e-4f; }
};
static FxSet g_pfx[128];  // per pad slot (command thread writes, audio reads; a torn float is harmless)

static inline float FxClip(float x) {  // soft clip for the delay's feedback (cheap, ~tanh below 1)
  x = std::max(-3.0f, std::min(3.0f, x));
  return x * (27.0f + x * x) / (27.0f + 9.0f * x * x);
}

struct FxUnit {
  static const int kModLen = 4096;   // 85 ms
  static const int kDlyLen = 96000;  // 2 s
  float ml[kModLen], mr[kModLen];
  int mw = 0;
  float mph = 0, mfbl = 0, mfbr = 0;
  float apl[4] = {0}, apr[4] = {0};
  float* dl = nullptr;
  float* dr = nullptr;
  int dw = 0;
  float dtime = 0.25f;
  OnePole dlp_l, dlp_r, dhp_l, dhp_r;
  bool dly_stale = false, rv_stale = false;
  bool dly_used = false, rv_used = false;  // what a Reset has to clear
  clouds::ReverbF32 rv;
  float rvbuf[16384];
  float in_l[kBlock], in_r[kBlock];
  int owner = -1;  // pad units: the slot using it
  bool need_reset = false;  // track units: STOP cleared the tails
  bool live = false;
  long quiet = 0;  // frames with nothing in and nothing ringing

  void Init() {
    memset(ml, 0, sizeof(ml)); memset(mr, 0, sizeof(mr));
    dl = (float*)calloc(kDlyLen, sizeof(float));
    dr = (float*)calloc(kDlyLen, sizeof(float));
    memset(rvbuf, 0, sizeof(rvbuf));
    rv.Init(rvbuf);
  }
  void Reset() {  // a new owner: no tails from the last one
    memset(ml, 0, sizeof(ml)); memset(mr, 0, sizeof(mr));
    memset(apl, 0, sizeof(apl)); memset(apr, 0, sizeof(apr));
    mfbl = mfbr = 0;
    if (dl && dly_used) { memset(dl, 0, kDlyLen * sizeof(float)); memset(dr, 0, kDlyLen * sizeof(float)); }
    if (rv_used) rv.Clear();
    dly_stale = rv_stale = dly_used = rv_used = false;
    quiet = 0;
  }
  static float Tap(const float* b, int len, int w, float d) {
    float pos = w - d;
    while (pos < 0) pos += len;
    int i = (int)pos;
    float f = pos - i;
    int j = i + 1 >= len ? 0 : i + 1;
    return b[i] + (b[j] - b[i]) * f;
  }
  static float Allpass(float x, float a, float& z) {
    float y = -a * x + z;
    z = x + a * y;
    return y;
  }

  // l / r: kBlock frames, processed in place (dry + effect)
  void Process(const FxSet& f, float* l, float* r) {
    float in_pk = 0;
    for (size_t n = 0; n < kBlock; ++n) in_pk = std::max(in_pk, std::max(fabsf(l[n]), fabsf(r[n])));
    float wet_pk = 0;
    // ---- MOD
    if (f.mamt > 1e-4f) {
      const float hz = 0.05f * powf(200.0f, std::max(0.0f, std::min(1.0f, f.mrate)));  // 0.05 .. 10 Hz
      const float dph = hz / kSR;
      const float ph0 = mph, ph1 = mph + dph * kBlock;
      mph = ph1 - floorf(ph1);
      const float s0 = sinf(6.2831853f * ph0), s1 = sinf(6.2831853f * ph1);
      const float c0 = cosf(6.2831853f * ph0), c1 = cosf(6.2831853f * ph1);
      const float amt = std::min(1.0f, f.mamt), dep = std::max(0.0f, std::min(1.0f, f.mdepth));
      const int type = std::max(0, std::min(4, f.mtype));
      float a0l = 0, a1l = 0, a0r = 0, a1r = 0;
      if (type == 2) {  // phaser: the notches swept ~200 Hz .. 3.2 kHz, coefficients per block end
        auto coef = [](float m) { float fq = 200.0f * powf(16.0f, m); float t = tanf(3.14159265f * fq / kSR); return (1 - t) / (1 + t); };
        a0l = coef(0.5f + 0.5f * s0 * dep); a1l = coef(0.5f + 0.5f * s1 * dep);
        a0r = coef(0.5f + 0.5f * c0 * dep); a1r = coef(0.5f + 0.5f * c1 * dep);
      }
      for (size_t n = 0; n < kBlock; ++n) {
        const float u = (n + 1.0f) / kBlock;
        const float s = s0 + (s1 - s0) * u, c = c0 + (c1 - c0) * u;
        const float xl = l[n], xr = r[n];
        float yl = xl, yr = xr;
        switch (type) {
          case 0: {  // CHORUS: two swept taps per side
            ml[mw] = xl; mr[mw] = xr;
            const float base = 0.012f * kSR, d = (0.0005f + 0.0065f * dep) * kSR;
            const float wl = 0.5f * (Tap(ml, kModLen, mw, base + d * s) + Tap(ml, kModLen, mw, base * 1.4f - d * c));
            const float wr = 0.5f * (Tap(mr, kModLen, mw, base + d * c) + Tap(mr, kModLen, mw, base * 1.4f + d * s));
            yl = xl * (1 - 0.45f * amt) + wl * amt * 0.95f;
            yr = xr * (1 - 0.45f * amt) + wr * amt * 0.95f;
            break;
          }
          case 1: {  // FLANGER: a short swept tap with feedback
            ml[mw] = xl + mfbl * 0.65f; mr[mw] = xr + mfbr * 0.65f;
            const float base = 0.0008f * kSR, d = (0.0003f + 0.0045f * dep) * kSR;
            const float wl = Tap(ml, kModLen, mw, base + d * (0.5f + 0.5f * s));
            const float wr = Tap(mr, kModLen, mw, base + d * (0.5f + 0.5f * c));
            mfbl = FxClip(wl); mfbr = FxClip(wr);
            yl = xl * (1 - 0.5f * amt) + wl * amt * 0.7f;
            yr = xr * (1 - 0.5f * amt) + wr * amt * 0.7f;
            break;
          }
          case 2: {  // PHASER: four allpasses per side, a little feedback
            const float al = a0l + (a1l - a0l) * u, ar = a0r + (a1r - a0r) * u;
            float pl = xl + mfbl * 0.5f, pr = xr + mfbr * 0.5f;
            for (int k = 0; k < 4; ++k) { pl = Allpass(pl, al, apl[k]); pr = Allpass(pr, ar, apr[k]); }
            mfbl = std::max(-2.0f, std::min(2.0f, pl)); mfbr = std::max(-2.0f, std::min(2.0f, pr));
            yl = xl * (1 - amt) + (xl + pl) * 0.5f * amt;
            yr = xr * (1 - amt) + (xr + pr) * 0.5f * amt;
            break;
          }
          case 3: {  // TREMOLO: the level rises and falls (the sides apart as DEPTH goes up)
            const float gl = 1 - amt * dep * (0.5f - 0.5f * s);
            const float gr = 1 - amt * dep * (0.5f - 0.5f * (s * (1 - dep) + c * dep));
            yl = xl * gl; yr = xr * gr;
            break;
          }
          default: {  // VIBRATO: the pitch wobbles (the tap alone)
            ml[mw] = xl; mr[mw] = xr;
            const float base = 0.005f * kSR, d = (0.0002f + 0.0038f * dep) * kSR;
            const float wl = Tap(ml, kModLen, mw, base + d * s), wr = Tap(mr, kModLen, mw, base + d * s);
            yl = xl * (1 - amt) + wl * amt;
            yr = xr * (1 - amt) + wr * amt;
            break;
          }
        }
        if (++mw >= kModLen) mw = 0;
        wet_pk = std::max(wet_pk, std::max(fabsf(yl - xl), fabsf(yr - xr)));
        l[n] = yl; r[n] = yr;
      }
    } else {
      mfbl = mfbr = 0;
    }
    // ---- DELAY (in: after MOD)
    float dwl[kBlock] = {0}, dwr[kBlock] = {0};
    const bool dly_on = f.damt > 1e-4f && dl;
    if (dly_on) {
      if (dly_stale && dly_used) { memset(dl, 0, kDlyLen * sizeof(float)); memset(dr, 0, kDlyLen * sizeof(float)); }
      dly_stale = false;
      dly_used = true;
      const float target = std::max(0.01f, std::min(1.95f, DivSeconds(f.ddiv)));
      const float fb = std::max(0.0f, std::min(1.0f, f.dfb)) * 0.95f;
      const float lp_hz = 600 + f.dtone * f.dtone * 9000;
      for (size_t n = 0; n < kBlock; ++n) {
        dtime += (target - dtime) * 0.0005f;
        const float d = std::max(16.0f, std::min((float)kDlyLen - 4, dtime * kSR));
        const float yl = Tap(dl, kDlyLen, dw, d), yr = Tap(dr, kDlyLen, dw, d);
        const float fl = dlp_l.Lp(dhp_l.Hp(yl, 120), lp_hz), fr = dlp_r.Lp(dhp_r.Hp(yr, 120), lp_hz);
        const float in = 0.5f * (l[n] + r[n]);
        dl[dw] = FxClip(in + fb * fr);  // ping-pong: in to the left, left feeds right, right feeds left
        dr[dw] = FxClip(fb * fl);
        if (++dw >= kDlyLen) dw = 0;
        dwl[n] = fl * f.damt; dwr[n] = fr * f.damt;
        wet_pk = std::max(wet_pk, std::max(fabsf(fl), fabsf(fr)));
      }
    } else {
      dly_stale = true;
    }
    // ---- REVERB (in: after MOD, and the echoes)
    if (f.ramt > 1e-4f) {
      if (rv_stale && rv_used) rv.Clear();
      rv_stale = false;
      rv_used = true;
      clouds::FloatFrame fr[kBlock];
      for (size_t n = 0; n < kBlock; ++n) { fr[n].l = l[n] + dwl[n] * 0.5f; fr[n].r = r[n] + dwr[n] * 0.5f; }
      rv.set_amount(1.0f);
      rv.set_input_gain(0.3f);
      rv.set_time(0.5f + 0.48f * std::max(0.0f, std::min(1.0f, f.rsize)));
      rv.set_diffusion(0.7f);
      rv.set_lp(0.3f + 0.65f * std::max(0.0f, std::min(1.0f, f.rtone)));
      rv.Process(fr, kBlock);
      const float g = f.ramt * 1.6f;
      for (size_t n = 0; n < kBlock; ++n) {
        l[n] += fr[n].l * g; r[n] += fr[n].r * g;
        wet_pk = std::max(wet_pk, std::max(fabsf(fr[n].l), fabsf(fr[n].r)));
      }
    } else {
      rv_stale = true;
    }
    for (size_t n = 0; n < kBlock; ++n) { l[n] += dwl[n]; r[n] += dwr[n]; }
    if (in_pk < 1e-6f && wet_pk < 1e-5f) quiet += kBlock; else quiet = 0;
    live = quiet < (long)(2 * kSR);
  }
};

static const int kPadFxUnits = 12;
static FxUnit* g_pfu[kPadFxUnits];
static FxUnit* g_tfu[8];  // one per sample track

static void PadFxInit() {
  for (auto& u : g_pfu) { u = new FxUnit(); u->Init(); }
  for (auto& u : g_tfu) { u = new FxUnit(); u->Init(); }
}

// the unit a pad plays through (audio thread); nullptr: none free, play dry.
// At most 3 units change hands per block (a Reset can clear 768 KB).
static int g_pfu_resets = 0;
static FxUnit* PadFxFor(int slot) {
  for (auto* u : g_pfu) if (u->owner == slot) return u;
  if (g_pfu_resets >= 3) return nullptr;
  FxUnit* best = nullptr;
  for (auto* u : g_pfu) if (u->owner < 0 || !u->live) { best = u; break; }
  if (!best) for (auto* u : g_pfu) if (u->quiet > 0 && (!best || u->quiet > best->quiet)) best = u;  // the quietest tail
  if (!best) return nullptr;
  ++g_pfu_resets;
  best->Reset();
  best->owner = slot;
  best->live = true;
  memset(best->in_l, 0, sizeof(best->in_l)); memset(best->in_r, 0, sizeof(best->in_r));
  return best;
}

static FxSet TrackFx(int t) {
  FxSet f;
  f.mtype = (int)lrintf(TP(t, T_TFX_MTYPE));
  f.mrate = TP(t, T_TFX_MRATE); f.mdepth = TP(t, T_TFX_MDEPTH); f.mamt = TP(t, T_TFX_MAMT);
  f.ddiv = TP(t, T_TFX_DDIV); f.dfb = TP(t, T_TFX_DFB); f.dtone = TP(t, T_TFX_DTONE); f.damt = TP(t, T_TFX_DAMT);
  f.rsize = TP(t, T_TFX_RSIZE); f.rtone = TP(t, T_TFX_RTONE); f.ramt = TP(t, T_TFX_RAMT);
  return f;
}

static int PfxParse(const char* a) {
  int s, mt;
  float v[10];
  if (sscanf(a, "%d %d %f %f %f %f %f %f %f %f %f %f", &s, &mt, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7], &v[8], &v[9]) == 12 && s >= 0 && s < 128) {
    auto c = [](float x) { return std::max(0.0f, std::min(1.0f, x)); };
    FxSet& f = g_pfx[s];
    f.mtype = std::max(0, std::min(4, mt));
    f.mrate = c(v[0]); f.mdepth = c(v[1]); f.mamt = c(v[2]);
    f.ddiv = std::max(0.0f, std::min((float)(kNumDivs - 1), v[3])); f.dfb = c(v[4]); f.dtone = c(v[5]); f.damt = c(v[6]);
    f.rsize = c(v[7]); f.rtone = c(v[8]); f.ramt = c(v[9]);
  }
  return 0;
}
