// SAMPLE IN analysis (0.9.47, original FM-STEP code, GPL-3.0-or-later).
// Included by audioin.h's users after audioin.h.
//
// While SAMPLE IN is open, what comes in (or the MIX) is also written, mono
// and at 24 kHz, into a ring. A thread of its own (never the audio thread)
// works out from it, every ~80 ms:
//   - a spectrum: 32 bands, 40 Hz .. 12 kHz (what the input sounds like)
//   - the key: a 12-note chroma averaged over the last ~10 s, matched against
//     the Krumhansl-Kessler major and minor profiles (24 keys)
//   - the tempo: spectral flux onsets over the last ~8 s, autocorrelated,
//     70-180 BPM, leaning toward 85-160
// Report: INA <128 hex: 64 bands (0.9.49; 32 before) 0..255 = -78..0 dB> <key 0-11 major, 12-23 minor, -1 none>
//         <key confidence 0-100> <bpm x10, 0 none> <bpm confidence 0-100> <level dB>
// Command: INARESET (forget the key and tempo, e.g. a new song)

#include <complex>
#include <thread>

static const int kAnaSR = 24000;
static const unsigned kAnaRing = 1u << 18;  // ~10.9 s at 24 kHz
static float* g_ana_ring = nullptr;
static std::atomic<unsigned> g_ana_w{0};
static float g_ana_acc = 0;  // decimation: two 48 kHz frames -> one

static int g_ana_ph = 0;

// audio thread, per frame
static inline void InAnaPush(float l, float r) {
  if (!g_ana_ring) return;
  g_ana_acc += 0.5f * (l + r);
  if (++g_ana_ph < 2) return;
  const unsigned w = g_ana_w.load(std::memory_order_relaxed);
  g_ana_ring[w & (kAnaRing - 1)] = g_ana_acc * 0.5f;
  g_ana_w.store(w + 1, std::memory_order_release);
  g_ana_acc = 0;
  g_ana_ph = 0;
}

static void AnaFft(std::complex<float>* a, int n) {  // in place, radix 2
  for (int i = 1, j = 0; i < n; ++i) {
    int bit = n >> 1;
    for (; j & bit; bit >>= 1) j ^= bit;
    j ^= bit;
    if (i < j) std::swap(a[i], a[j]);
  }
  for (int len = 2; len <= n; len <<= 1) {
    const float ang = -6.2831853f / len;
    const std::complex<float> wl(cosf(ang), sinf(ang));
    for (int i = 0; i < n; i += len) {
      std::complex<float> w(1, 0);
      for (int k = 0; k < len / 2; ++k) {
        const std::complex<float> u = a[i + k], v = a[i + k + len / 2] * w;
        a[i + k] = u + v;
        a[i + k + len / 2] = u - v;
        w *= wl;
      }
    }
  }
}

struct InAna {
  static const int kHop = 512, kOnN = 1024;  // onsets: 21 ms hops
  static const int kEnv = 400;               // ~8.5 s of onset strength
  static const int kBig = 8192;              // spectrum + chroma: 0.34 s
  float prev_mag[kOnN / 2] = {0};
  float env[kEnv] = {0};
  int env_n = 0;
  unsigned rd = 0;
  double chroma[12] = {0};
  double chroma_w = 0;
  float bands[64] = {0};  // 0.9.49: 64 (was 32)
  int key = -1, key_conf = 0;
  float bpm = 0;
  int bpm_conf = 0;
  float level_db = -120;

  void Reset(unsigned w) {
    memset(prev_mag, 0, sizeof(prev_mag)); memset(env, 0, sizeof(env));
    env_n = 0; rd = w;
    for (auto& c : chroma) c = 0;
    chroma_w = 0; key = -1; key_conf = 0; bpm = 0; bpm_conf = 0;
  }

  static float At(unsigned i) { return g_ana_ring[i & (kAnaRing - 1)]; }

  void Onsets(unsigned w) {  // every new hop: spectral flux
    if (w - rd > kAnaRing / 2) rd = w - kOnN;  // fell behind: skip ahead
    static std::complex<float> buf[kOnN];
    while (w - rd >= (unsigned)kOnN) {
      for (int i = 0; i < kOnN; ++i) {
        const float h = 0.5f - 0.5f * cosf(6.2831853f * i / (kOnN - 1));
        buf[i] = std::complex<float>(At(rd + i) * h, 0);
      }
      AnaFft(buf, kOnN);
      float flux = 0;
      for (int k = 2; k < kOnN / 2; ++k) {  // log-compressed magnitude rise
        const float m = logf(1 + 100 * std::abs(buf[k]));
        flux += std::max(0.0f, m - prev_mag[k]);
        prev_mag[k] = m;
      }
      memmove(env, env + 1, sizeof(float) * (kEnv - 1));
      env[kEnv - 1] = flux;
      if (env_n < kEnv) ++env_n;
      rd += kHop;
    }
  }

  void Tempo() {
    if (env_n < 200) { bpm_conf = 0; return; }  // ~4 s before a guess
    const int n = env_n;
    const float* e = env + (kEnv - n);
    float mean = 0;
    for (int i = 0; i < n; ++i) mean += e[i];
    mean /= n;
    static float d[kEnv];
    for (int i = 0; i < n; ++i) d[i] = std::max(0.0f, e[i] - mean);
    const float hop_s = (float)kHop / kAnaSR;
    const int lag0 = (int)(60.0f / 180.0f / hop_s), lag1 = (int)(60.0f / 70.0f / hop_s) + 1;
    float best = 0, sum = 0;
    int bl = 0, cnt = 0;
    static float ac[256];
    for (int lag = lag0; lag <= lag1 && lag < 256; ++lag) {
      float s = 0;
      for (int i = lag; i < n; ++i) s += d[i] * d[i - lag];
      s /= (n - lag);
      // lean toward 85-160 BPM (log-gaussian around 120)
      const float b = 60.0f / (lag * hop_s);
      const float pr = expf(-0.5f * powf(log2f(b / 120.0f) / 0.6f, 2));
      ac[lag] = s;
      const float sc = s * (0.6f + 0.4f * pr);
      sum += s; ++cnt;
      if (sc > best) { best = sc; bl = lag; }
    }
    if (!bl || cnt == 0 || sum <= 0) { bpm_conf = 0; return; }
    float lag = (float)bl;  // parabolic refinement
    if (bl > lag0 && bl < lag1 && bl < 255) {
      const float y0 = ac[bl - 1], y1 = ac[bl], y2 = ac[bl + 1];
      const float den = y0 - 2 * y1 + y2;
      if (fabsf(den) > 1e-12f) lag += 0.5f * (y0 - y2) / den;
    }
    float b = 60.0f / (lag * hop_s);
    while (b < 80) b *= 2;
    while (b > 165) b /= 2;
    const float peak = ac[bl] / (sum / cnt);
    bpm = bpm > 0 && fabsf(b - bpm) < 2.5f ? bpm + (b - bpm) * 0.2f : b;  // settle
    bpm_conf = std::max(0, std::min(100, (int)((peak - 1.0f) * 60)));
  }

  void Spectrum(unsigned w) {
    static std::complex<float> buf[kBig];
    double pw = 0;
    for (int i = 0; i < kBig; ++i) {
      const float x = At(w - kBig + i);
      pw += x * x;
      const float h = 0.5f - 0.5f * cosf(6.2831853f * i / (kBig - 1));
      buf[i] = std::complex<float>(x * h, 0);
    }
    level_db = 10.0f * log10f((float)(pw / kBig) + 1e-12f);
    AnaFft(buf, kBig);
    const float binhz = (float)kAnaSR / kBig;
    // 64 bands, log-spaced 40 Hz .. 12 kHz (each the max bin, in dB)
    for (int b = 0; b < 64; ++b) {
      const float f0 = 40.0f * powf(300.0f, b / 64.0f), f1 = 40.0f * powf(300.0f, (b + 1) / 64.0f);
      int k0 = std::max(1, (int)(f0 / binhz)), k1 = std::max(k0 + 1, (int)(f1 / binhz));
      float m = 0;
      for (int k = k0; k < k1 && k < kBig / 2; ++k) m = std::max(m, std::abs(buf[k]));
      const float db = 20.0f * log10f(m / (kBig * 0.25f) + 1e-9f);
      bands[b] = bands[b] * 0.5f + db * 0.5f;
    }
    if (level_db < -55) return;  // too quiet to say anything about the key
    // chroma: 55 Hz .. 2 kHz, each bin to its nearest note, weighted by magnitude
    double c[12] = {0}, tot = 0;
    for (int k = (int)(55 / binhz); k < (int)(2000 / binhz); ++k) {
      const float f = k * binhz;
      const float m = std::abs(buf[k]);
      const float midi = 69 + 12 * log2f(f / 440.0f);
      const int pc = ((int)lrintf(midi) % 12 + 12) % 12;
      const float off = fabsf(midi - lrintf(midi));  // trust bins near a note more
      const double v = (double)m * m * (1 - off);
      c[pc] += v; tot += v;
    }
    if (tot <= 0) return;
    const double decay = 0.985;  // ~10 s memory at ~12 updates a second
    for (int i = 0; i < 12; ++i) chroma[i] = chroma[i] * decay + c[i] / tot;
    chroma_w = chroma_w * decay + 1;
    Key();
  }

  void Key() {
    static const double maj[12] = {6.35, 2.23, 3.48, 2.33, 4.38, 4.09, 2.52, 5.19, 2.39, 3.66, 2.29, 2.88};
    static const double mnr[12] = {6.33, 2.68, 3.52, 5.38, 2.60, 3.53, 2.54, 4.75, 3.98, 2.69, 3.34, 3.17};
    if (chroma_w < 25) { key = -1; key_conf = 0; return; }  // ~2 s first
    auto corr = [&](const double* prof, int root) {
      double mx = 0, my = 0;
      for (int i = 0; i < 12; ++i) { mx += chroma[(i + root) % 12]; my += prof[i]; }
      mx /= 12; my /= 12;
      double sxy = 0, sxx = 0, syy = 0;
      for (int i = 0; i < 12; ++i) {
        const double x = chroma[(i + root) % 12] - mx, y = prof[i] - my;
        sxy += x * y; sxx += x * x; syy += y * y;
      }
      return sxx > 0 && syy > 0 ? sxy / sqrt(sxx * syy) : 0.0;
    };
    double best = -2, second = -2;
    int bk = -1;
    for (int r = 0; r < 12; ++r) {
      for (int m = 0; m < 2; ++m) {
        const double v = corr(m ? mnr : maj, r);
        if (v > best) { second = best; best = v; bk = r + 12 * m; }
        else if (v > second) second = v;
      }
    }
    key = bk;
    key_conf = std::max(0, std::min(100, (int)(best * 60 + (best - second) * 400)));
  }
};

static void InAnaThread() {
  InAna an;
  bool was = false;
  int tick = 0;
  for (;;) {  // runs until the process ends
    usleep(20000);
    const bool act = g_in_act.load() || g_ana_mix.load();
    const unsigned w = g_ana_w.load(std::memory_order_acquire);
    if (!act) { was = false; continue; }
    if (!was || g_ana_reset.exchange(0)) { an.Reset(w); was = true; tick = 0; continue; }
    an.Onsets(w);
    if (++tick % 2) continue;  // ~40 ms (0.9.49: was 80)
    if (w < (unsigned)InAna::kBig) continue;
    an.Spectrum(w);
    if (tick % 12 == 0) an.Tempo();
    char hex[129];
    for (int b = 0; b < 64; ++b) {
      const int v = std::max(0, std::min(255, (int)lrintf((an.bands[b] + 78.0f) / 78.0f * 255.0f)));
      snprintf(hex + 2 * b, 3, "%02x", v);
    }
    printf("INA %s %d %d %d %d %.1f\n", hex, an.key, an.key_conf, (int)lrintf(an.bpm * 10), an.bpm_conf, an.level_db);
    fflush(stdout);
  }
}

static void InAnaInit() {
  g_ana_ring = (float*)calloc(kAnaRing, sizeof(float));
  std::thread(InAnaThread).detach();
}
