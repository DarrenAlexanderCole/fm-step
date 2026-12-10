// MIXTAPE (0.9.22): records what you hear to a WAV on the card, and plays a
// take back (LISTEN). The audio thread only copies samples into a ring; a
// writer thread does all the card work, so a slow card can't cause a dropout
// (the ring holds ~21 s; if the card stalls longer, the gap is counted).
//
//   MTREC <path>          start a take (16-bit stereo 48 kHz WAV)   -> MTSTART <path>
//   MTPAUSE <0|1>         pause / resume the take (nothing is written while paused)
//   MTSTOP                finish it                                 -> MTDONE <frames> <path>
//                         (MTFULL first when it stopped at 20 minutes; MTERR <why> <path> on failure)
//   MTPLAY <sec> <path>   play a take from <sec>                    -> MTP <frame> <total> ... MTPEND
//   MTPLAYSTOP · MTPPAUSE <0|1>   stop · pause / resume (the position is kept)
//   MTLOOP <a> <b> <loop>  (0.9.24) for the next MTPLAY: play only [a, b] seconds, looping when loop=1
//   MTGAIN <dB> · MTCOMP <0..3>   (0.9.24) the take's record level and compressor (OFF, GLUE, PUNCH, LIMIT)
//   MTMON <0|1>           (0.9.25) MONITOR: what you hear is the take's sound (level, pad, comp)
//   LEVELS <0|1>          per-track level reports for the mixer     -> LV <9 bytes hex>
//
// While recording: MTR <frames> <peakL> <peakR> <dropped> about 10 times a second.
// The WAV header is rewritten every second, so even a crash leaves a playable
// take. An overview (one level byte per 0.1 s) goes to <folder>/.peaks/<name>.pk.

#include <sys/stat.h>

static const long kMtMax = 20L * 60 * 48000;  // 20 minutes
static const uint32_t kMtRing = 1u << 20;     // frames (~21.8 s)
static int16_t g_mt_ring[kMtRing * 2];
static std::atomic<uint32_t> g_mt_w{0}, g_mt_r{0};
static std::atomic<int> g_mt_on{0};    // the audio thread copies while 1 (2 = paused)
static std::atomic<int> g_mt_busy{0};  // the writer thread is running
static std::atomic<uint32_t> g_mt_drop{0};
static std::atomic<long> g_mt_frames{0};
static std::atomic<float> g_mt_pk[2];
static uint32_t g_mt_rng = 0x2545F491;
static std::atomic<float> g_mt_gain{1.0f};
static std::atomic<int> g_mt_comp{0};
static float g_mt_env = 0;  // compressor envelope (audio thread)
static std::atomic<int> g_mt_mon{0};
static std::atomic<float> g_mt_lpk{0};  // 0.9.31: what is being recorded, for the live wave (MTL)
static std::atomic<float> g_mt_camt{0.5f};   // 0.9.26 comp AMOUNT: 0.5 as before, 1 = 12 dB lower threshold
static std::atomic<float> g_mt_gr{1.0f};     // lowest comp gain since the last report
static std::atomic<float> g_mt_senda{0.0f};  // 0.9.26 COMP + FX: the dry mix into RACK send A
// 0.9.27 TAPE FX: the take's own chain (never the mix bus). MTFX <i> <value>
enum { MF_COMP_ON, MF_THRESH, MF_RATIO, MF_ATK, MF_REL, MF_MAKEUP, MF_EQ_ON, MF_LOWCUT, MF_MID, MF_AIR,
       MF_DRIVE_ON, MF_DRIVE, MF_WIDTH_ON, MF_WIDTH,
       // 0.12.3: the 3-band EQ's LOW shelf (MID and AIR = HIGH are above), TAPE, SUPAGLU
       MF_LOW, MF_TAPE_ON, MF_TAPE_SAT, MF_TAPE_WOW, MF_TAPE_AGE, MF_GLUE, MF_COUNT };
static std::atomic<float> g_mtfx[MF_COUNT];
static std::atomic<int> g_mtfx_ver{1};
struct MtBiquad {
  float b0 = 1, b1 = 0, b2 = 0, a1 = 0, a2 = 0, z1[2] = {0, 0}, z2[2] = {0, 0};
  inline float Run(float x, int c) { float y = b0 * x + z1[c]; z1[c] = b1 * x - a1 * y + z2[c]; z2[c] = b2 * x - a2 * y; return y; }
  void Set(float b0_, float b1_, float b2_, float a0, float a1_, float a2_) { b0 = b0_ / a0; b1 = b1_ / a0; b2 = b2_ / a0; a1 = a1_ / a0; a2 = a2_ / a0; }
  void HP(float f) { float w = 6.2831853f * f / 48000.0f, c = cosf(w), al = sinf(w) / (2 * 0.7071f); Set((1 + c) / 2, -(1 + c), (1 + c) / 2, 1 + al, -2 * c, 1 - al); }
  void Peak(float f, float db, float q) { float A = powf(10, db / 40), w = 6.2831853f * f / 48000.0f, c = cosf(w), al = sinf(w) / (2 * q);
    Set(1 + al * A, -2 * c, 1 - al * A, 1 + al / A, -2 * c, 1 - al / A); }
  void HShelf(float f, float db) { float A = powf(10, db / 40), w = 6.2831853f * f / 48000.0f, c = cosf(w), s = sinf(w), al = s / 2 * sqrtf(2.0f), sa = 2 * sqrtf(A) * al;
    Set(A * ((A + 1) + (A - 1) * c + sa), -2 * A * ((A - 1) + (A + 1) * c), A * ((A + 1) + (A - 1) * c - sa), (A + 1) - (A - 1) * c + sa, 2 * ((A - 1) - (A + 1) * c), (A + 1) - (A - 1) * c - sa); }
};
static MtBiquad g_mt_hp, g_mt_mid, g_mt_air, g_mt_low;
// 0.12.6: TAPE is gone (its MTFX slots 15-18 are ignored). The EQ is the
// instruments' 3-band EQ (MTEQ, like SAMPLE IN's INEQ) and the end of the
// chain is a clean peak limiter at -1 dBFS (it only acts on peaks above it).
static SmoothEq3 g_mteq;
static std::atomic<float> g_mteq_v[6];
static std::atomic<int> g_mteq_dirty{1};
static UsbLim g_mtlim;
static std::atomic<float> g_mt_lgr{1.0f};  // lowest limiter gain since the last report
// 0.12.3 SUPAGLU: a bus glue compressor, OFF / LIGHT / MID / HEAVY (RMS detector, soft knee, stereo linked)
static float g_gl_env = 0, g_gl_thr = -10, g_gl_r = 2, g_gl_ca = 0, g_gl_cr = 0, g_gl_mk = 1;
static std::atomic<float> g_mt_ggr{1.0f};  // lowest SUPAGLU gain since the last report
static int g_mtfx_seen = 0;
static float g_mtc_ca, g_mtc_cr, g_mtc_thr, g_mtc_ratio, g_mtc_mk;
static void MtFxInit() {
  const float d[MF_COUNT] = {0, -14, 3, 10, 150, 3, 0, 30, 0, 0, 0, 0.3f, 0, 1, 0, 0, 0.35f, 0.2f, 0.3f, 0};  // 0.12.6: all off until told
  for (int i = 0; i < MF_COUNT; ++i) g_mtfx[i].store(d[i]);
  const float e[6] = {0.5f, 0.5f, 0.5f, 0.5740f, 0.5f, 0.5283f};  // the EQ flat
  for (int k = 0; k < 6; ++k) g_mteq_v[k].store(e[k]);
  g_mteq_dirty.store(1);
}
static void MtFxPrep() {  // audio thread, when MTFX changed
  g_mtfx_seen = g_mtfx_ver.load(std::memory_order_acquire);
  g_mt_hp.HP(std::max(20.0f, std::min(400.0f, g_mtfx[MF_LOWCUT].load())));
  g_mt_mid.Peak(1200.0f, std::max(-12.0f, std::min(12.0f, g_mtfx[MF_MID].load())), 0.8f);
  g_mt_air.HShelf(8000.0f, std::max(-12.0f, std::min(12.0f, g_mtfx[MF_AIR].load())));
  {  // 0.12.3: LOW shelf at 120 Hz (a high shelf's mirror: low = signal minus a high shelf's lift)
    float db = std::max(-12.0f, std::min(12.0f, g_mtfx[MF_LOW].load()));
    float A = powf(10, db / 40), w = 6.2831853f * 120.0f / 48000.0f, c = cosf(w), sn = sinf(w), al = sn / 2 * sqrtf(2.0f), sa = 2 * sqrtf(A) * al;
    g_mt_low.Set(A * ((A + 1) - (A - 1) * c + sa), 2 * A * ((A - 1) - (A + 1) * c), A * ((A + 1) - (A - 1) * c - sa),
                 (A + 1) + (A - 1) * c + sa, -2 * ((A - 1) + (A + 1) * c), (A + 1) + (A - 1) * c - sa);
  }
  {  // SUPAGLU presets: LIGHT, MID, HEAVY
    int m = std::max(0, std::min(3, (int)lrintf(g_mtfx[MF_GLUE].load())));
    static const float thr[4] = {0, -14, -18, -22}, rat[4] = {1, 1.5f, 2, 3}, atk[4] = {30, 30, 20, 10}, rel[4] = {300, 400, 250, 150}, mk[4] = {0, 1.5f, 3, 5};
    g_gl_thr = thr[m]; g_gl_r = rat[m];
    g_gl_ca = 1.0f - expf(-1.0f / (atk[m] * 0.001f * kSR));
    g_gl_cr = 1.0f - expf(-1.0f / (rel[m] * 0.001f * kSR));
    g_gl_mk = powf(10.0f, mk[m] / 20.0f);
  }
  g_mtc_thr = powf(10.0f, std::max(-40.0f, std::min(0.0f, g_mtfx[MF_THRESH].load())) / 20.0f);
  g_mtc_ratio = std::max(1.0f, std::min(20.0f, g_mtfx[MF_RATIO].load()));
  g_mtc_ca = 1.0f - expf(-1.0f / (std::max(0.1f, g_mtfx[MF_ATK].load()) * 0.001f * kSR));
  g_mtc_cr = 1.0f - expf(-1.0f / (std::max(5.0f, g_mtfx[MF_REL].load()) * 0.001f * kSR));
  g_mtc_mk = powf(10.0f, std::max(0.0f, std::min(18.0f, g_mtfx[MF_MAKEUP].load())) / 20.0f);
}
static char g_mt_path[512];

static inline float MtRand() {  // -0.5..0.5, audio thread only
  g_mt_rng ^= g_mt_rng << 13; g_mt_rng ^= g_mt_rng >> 17; g_mt_rng ^= g_mt_rng << 5;
  return (g_mt_rng >> 8) * (1.0f / 16777216.0f) - 0.5f;
}
static inline int16_t MtQ(float x) {  // to 16 bits with TPDF dither
  float v = x * 32767.0f + MtRand() + MtRand();
  v = v < -32768.0f ? -32768.0f : v > 32767.0f ? 32767.0f : v;
  return (int16_t)lrintf(v);
}

// audio thread: one frame of the mix (before MAIN VOLUME). Recording (or
// MONITOR) runs it through the take's level, pad and compressor; MONITOR
// also puts that sound in place of the mix you hear.
static inline void MixtapeWrite(float* pl, float* pr) {
  const bool rec = g_mt_on.load(std::memory_order_relaxed) == 1;
  const bool mon = g_mt_mon.load(std::memory_order_relaxed) != 0;
  if (!rec && !mon) return;
  float l = *pl, r = *pr;
  // record level and compressor (stereo linked), then a soft ceiling just under full scale
  float gn = g_mt_gain.load(std::memory_order_relaxed);
  l *= gn; r *= gn;
  if (g_mtfx_seen != g_mtfx_ver.load(std::memory_order_relaxed)) MtFxPrep();
  // the take's chain: EQ, COMP, DRIVE, WIDTH, SUPAGLU (each with its own switch), then the limiter
  if (g_mteq_dirty.exchange(0, std::memory_order_acq_rel)) {  // 0.12.6: the instruments' EQ
    float v[6];
    for (int k = 0; k < 6; ++k) v[k] = g_mteq_v[k].load(std::memory_order_relaxed);
    g_mteq.Target(v, v[3], v[4], v[5]);
  }
  if (g_mtfx[MF_EQ_ON].load(std::memory_order_relaxed) > 0.5f) g_mteq.Process(&l, &r, 1);
  if (g_mtfx[MF_COMP_ON].load(std::memory_order_relaxed) > 0.5f) {
    float pk = std::max(fabsf(l), fabsf(r));
    g_mt_env += (pk - g_mt_env) * (pk > g_mt_env ? g_mtc_ca : g_mtc_cr);
    float g = 1;
    if (g_mt_env > g_mtc_thr) g = powf(g_mt_env / g_mtc_thr, 1.0f / g_mtc_ratio - 1.0f);
    if (g < g_mt_gr.load(std::memory_order_relaxed)) g_mt_gr.store(g, std::memory_order_relaxed);
    l *= g * g_mtc_mk; r *= g * g_mtc_mk;
  }
  if (g_mtfx[MF_DRIVE_ON].load(std::memory_order_relaxed) > 0.5f) {
    float dr = 1.0f + 8.0f * g_mtfx[MF_DRIVE].load(std::memory_order_relaxed);
    float comp = 1.0f / tanhf(dr);
    l = tanhf(l * dr) * comp * 0.9f; r = tanhf(r * dr) * comp * 0.9f;
  }
  if (g_mtfx[MF_WIDTH_ON].load(std::memory_order_relaxed) > 0.5f) {
    float w = std::max(0.0f, std::min(2.0f, g_mtfx[MF_WIDTH].load(std::memory_order_relaxed)));
    float m = 0.5f * (l + r), sd = 0.5f * (l - r) * w;
    l = m + sd; r = m - sd;
  }
  if (g_mtfx[MF_GLUE].load(std::memory_order_relaxed) > 0.5f) {  // 0.12.3 SUPAGLU
    float sq = 0.5f * (l * l + r * r);
    g_gl_env += (sq - g_gl_env) * (sq > g_gl_env ? g_gl_ca : g_gl_cr);
    float lvl = 10.0f * log10f(g_gl_env + 1e-12f);  // RMS in dB
    float over = lvl - g_gl_thr, gr = 0;
    if (over > 3.0f) gr = (1.0f / g_gl_r - 1.0f) * over;
    else if (over > -3.0f) gr = (1.0f / g_gl_r - 1.0f) * (over + 3.0f) * (over + 3.0f) / 12.0f;  // 6 dB soft knee
    float g = powf(10.0f, gr / 20.0f);
    if (g < g_mt_ggr.load(std::memory_order_relaxed)) g_mt_ggr.store(g, std::memory_order_relaxed);
    g *= g_gl_mk;
    l *= g; r *= g;
  }
  {  // 0.12.6: a clean peak limiter at -1 dBFS (was a soft clipper from -0.9 dB, which coloured loud mixes)
    UsbLim& m = g_mtlim;
    const float ceil = 0.891f;
    m.dl[2 * m.pos] = l; m.dl[2 * m.pos + 1] = r;
    m.pk[m.pos] = std::max(fabsf(l), fabsf(r));
    m.pos = (m.pos + 1) % UsbLim::L;
    float mx = 0;
    for (int i = 0; i < UsbLim::L; ++i) mx = std::max(mx, m.pk[i]);
    const float target = mx > ceil ? ceil / mx : 1.0f;
    if (target < m.g) m.g += (target - m.g) * 0.25f;
    else m.g += (target - m.g) * 0.0004f;
    if (m.g < g_mt_lgr.load(std::memory_order_relaxed)) g_mt_lgr.store(m.g, std::memory_order_relaxed);
    l = std::max(-0.999f, std::min(0.999f, m.dl[2 * m.pos] * m.g));
    r = std::max(-0.999f, std::min(0.999f, m.dl[2 * m.pos + 1] * m.g));
  }
  if (mon) { *pl = l; *pr = r; }
  if (!rec) {  // 0.12.6: MONITOR meters what a take would get
    float al = fabsf(l), ar = fabsf(r);
    if (al > g_mt_pk[0].load(std::memory_order_relaxed)) g_mt_pk[0].store(al, std::memory_order_relaxed);
    if (ar > g_mt_pk[1].load(std::memory_order_relaxed)) g_mt_pk[1].store(ar, std::memory_order_relaxed);
    return;
  }
  uint32_t w = g_mt_w.load(std::memory_order_relaxed);
  if (w - g_mt_r.load(std::memory_order_acquire) >= kMtRing) { g_mt_drop.fetch_add(1, std::memory_order_relaxed); return; }
  uint32_t i = (w & (kMtRing - 1)) * 2;
  g_mt_ring[i] = MtQ(l);
  g_mt_ring[i + 1] = MtQ(r);
  g_mt_w.store(w + 1, std::memory_order_release);
  float al = fabsf(l), ar = fabsf(r);
  if (al > g_mt_pk[0].load(std::memory_order_relaxed)) g_mt_pk[0].store(al, std::memory_order_relaxed);
  if (ar > g_mt_pk[1].load(std::memory_order_relaxed)) g_mt_pk[1].store(ar, std::memory_order_relaxed);
  float am = std::max(al, ar);
  if (am > g_mt_lpk.load(std::memory_order_relaxed)) g_mt_lpk.store(am, std::memory_order_relaxed);
}

static void MtHeader(FILE* f, uint32_t frames) {
  unsigned char hd[44] = {0};
  unsigned data = frames * 4;
  auto put32 = [&](int o, unsigned x) { for (int i = 0; i < 4; ++i) hd[o + i] = (x >> (8 * i)) & 255; };
  memcpy(hd, "RIFF", 4); put32(4, 36 + data); memcpy(hd + 8, "WAVEfmt ", 8);
  put32(16, 16); hd[20] = 1; hd[22] = 2; put32(24, 48000); put32(28, 48000 * 4); hd[32] = 4; hd[34] = 16;
  memcpy(hd + 36, "data", 4); put32(40, data);
  fseek(f, 0, SEEK_SET);
  fwrite(hd, 1, 44, f);
}

static std::string MtPeaksPath(const char* wav) {
  std::string p(wav);
  size_t sl = p.rfind('/');
  std::string dir = sl == std::string::npos ? "." : p.substr(0, sl);
  std::string name = sl == std::string::npos ? p : p.substr(sl + 1);
  if (name.size() > 4 && !strcasecmp(name.c_str() + name.size() - 4, ".wav")) name.resize(name.size() - 4);
  mkdir((dir + "/.peaks").c_str(), 0755);
  return dir + "/.peaks/" + name + ".pk";
}

static void* MtWriter(void*) {
  std::string path(g_mt_path);
  FILE* f = fopen(path.c_str(), "wb");
  if (!f) {
    g_mt_on.store(0);
    printf("MTERR open %s\n", path.c_str());
    fflush(stdout);
    g_mt_busy.store(0);
    return nullptr;
  }
  setvbuf(f, nullptr, _IOFBF, 1 << 16);
  MtHeader(f, 0);
  static unsigned char ov[kMtMax / 4800 + 2];
  long ov_n = 0, ov_acc = 0;
  float ov_pk = 0;
  long frames = 0, last_hdr = 0, last_sync = 0;
  bool err = false, full = false;
  for (;;) {
    uint32_t w = g_mt_w.load(std::memory_order_acquire), r = g_mt_r.load(std::memory_order_relaxed);
    long n = (long)(w - r);
    if (n == 0) {
      if (g_mt_on.load() == 0) break;
      usleep(20000);
      continue;
    }
    n = std::min(n, 8192L);
    n = std::min(n, kMtMax - frames);
    uint32_t i0 = r & (kMtRing - 1);
    long a = std::min<long>(n, kMtRing - i0);
    if (fwrite(g_mt_ring + 2 * i0, 4, a, f) != (size_t)a || (n > a && fwrite(g_mt_ring, 4, n - a, f) != (size_t)(n - a))) {
      err = true;
      g_mt_on.store(0);
      break;
    }
    for (long k = 0; k < n; ++k) {  // the overview: one level per 0.1 s
      uint32_t j = ((r + k) & (kMtRing - 1)) * 2;
      float m = (abs(g_mt_ring[j]) + abs(g_mt_ring[j + 1])) * (0.5f / 32768.0f);
      if (m > ov_pk) ov_pk = m;
      if (++ov_acc == 4800) { ov[ov_n++] = (unsigned char)LevelByte(ov_pk); ov_acc = 0; ov_pk = 0; }
    }
    g_mt_r.store(r + (uint32_t)n, std::memory_order_release);
    frames += n;
    g_mt_frames.store(frames);
    if (frames >= kMtMax) { full = true; g_mt_on.store(0); break; }
    if (frames - last_hdr >= 48000) {  // keep the header true: a crash still leaves a good take
      fflush(f);
      MtHeader(f, (uint32_t)frames);
      fseek(f, 0, SEEK_END);
      fflush(f);
      last_hdr = frames;
    }
    if (frames - last_sync >= 48000L * 10) { fsync(fileno(f)); last_sync = frames; }
  }
  if (ov_acc > 0) ov[ov_n++] = (unsigned char)LevelByte(ov_pk);
  fflush(f);
  MtHeader(f, (uint32_t)frames);
  fflush(f);
  fsync(fileno(f));
  if (fclose(f) != 0) err = true;
  if (FILE* p = fopen(MtPeaksPath(path.c_str()).c_str(), "wb")) { fwrite(ov, 1, ov_n, p); fclose(p); }
  g_mt_r.store(g_mt_w.load());
  if (full) printf("MTFULL\n");
  if (err) printf("MTERR write %s\n", path.c_str());
  printf("MTDONE %ld %s\n", frames, path.c_str());
  fflush(stdout);
  g_mt_busy.store(0);
  return nullptr;
}

// ---- LISTEN: a take streamed from the card

static const uint32_t kMpRing = 1u << 17;  // ~2.7 s
static int16_t g_mp_ring[kMpRing * 2];
static uint32_t g_mp_fp[kMpRing];  // 0.9.25: the file frame of each ring frame (true position across loops)
static std::atomic<uint32_t> g_mp_w{0}, g_mp_r{0};
static std::atomic<int> g_mp_on{0}, g_mp_busy{0}, g_mp_eof{0}, g_mp_ended{0}, g_mp_pause{0};
static std::atomic<long> g_mp_pos{0}, g_mp_total{0};
static char g_mp_path[512];
static double g_mp_from = 0;
static double g_mp_la = 0, g_mp_lb = 0;  // MTLOOP: the part to play (seconds; lb <= la = all)
static int g_mp_loop = 0;
static std::atomic<int> g_mp_lchg{0};
static float g_mp_g = 0;

static void* MpReader(void*) {
  FILE* f = fopen(g_mp_path, "rb");
  long data_at = -1, data_sz = 0;
  int ch = 0, bits = 0;
  unsigned rate = 0;
  if (f) {
    unsigned char h[12];
    if (fread(h, 1, 12, f) == 12 && !memcmp(h, "RIFF", 4) && !memcmp(h + 8, "WAVE", 4)) {
      for (;;) {
        unsigned char c8[8];
        if (fread(c8, 1, 8, f) != 8) break;
        unsigned sz = c8[4] | c8[5] << 8 | c8[6] << 16 | (unsigned)c8[7] << 24;
        if (!memcmp(c8, "fmt ", 4)) {
          unsigned char b[16];
          if (sz < 16 || fread(b, 1, 16, f) != 16) break;
          ch = b[2] | b[3] << 8; rate = b[4] | b[5] << 8 | b[6] << 16 | (unsigned)b[7] << 24; bits = b[14] | b[15] << 8;
          fseek(f, sz - 16 + (sz & 1), SEEK_CUR);
        } else if (!memcmp(c8, "data", 4)) {
          data_at = ftell(f);
          fseek(f, 0, SEEK_END);
          data_sz = std::min<long>(sz ? sz : 0x7fffffff, ftell(f) - data_at);  // a crashed take: trust the file size
          break;
        } else fseek(f, sz + (sz & 1), SEEK_CUR);
      }
    }
  }
  if (!f || data_at < 0 || bits != 16 || ch < 1 || ch > 2 || rate != 48000) {
    if (f) fclose(f);
    g_mp_on.store(0);
    printf("MTERR play %s\n", g_mp_path);
    fflush(stdout);
    g_mp_busy.store(0);
    return nullptr;
  }
  long total = data_sz / (2 * ch);
  long start = std::max(0L, std::min(total, (long)(g_mp_from * 48000)));
  g_mp_total.store(total);
  g_mp_pos.store(start);
  fseek(f, data_at + start * 2 * ch, SEEK_SET);
  long la = 0, lb = total;
  if (g_mp_lb > g_mp_la) {
    la = std::max(0L, std::min(total, (long)(g_mp_la * 48000)));
    lb = std::max(la + 1, std::min(total, (long)(g_mp_lb * 48000)));
  }
  long cur = start;
  if (cur >= lb) cur = la;
  if (cur != start) { start = cur; g_mp_pos.store(start); fseek(f, data_at + start * 2 * ch, SEEK_SET); }
  long left = lb - start;
  static int16_t buf[8192 * 2];
  long fpos = start;  // the file frame the reader is at
  while (g_mp_on.load() && (left > 0 || g_mp_loop)) {
    if (g_mp_lchg.exchange(0)) {  // 0.9.25: IN / OUT / LOOP moved while listening: no restart, the reader follows
      if (g_mp_lb > g_mp_la) {
        la = std::max(0L, std::min(total, (long)(g_mp_la * 48000)));
        lb = std::max(la + 1, std::min(total, (long)(g_mp_lb * 48000)));
      } else { la = 0; lb = total; }
      if (fpos >= lb || fpos < la) { fpos = la; fseek(f, data_at + la * 2 * ch, SEEK_SET); }
      left = lb - fpos;
    }
    if (left <= 0) {  // the loop: back to its start
      fseek(f, data_at + la * 2 * ch, SEEK_SET);
      fpos = la;
      left = lb - la;
    }
    uint32_t w = g_mp_w.load(std::memory_order_relaxed);
    long space = (long)kMpRing - (long)(w - g_mp_r.load(std::memory_order_acquire));
    // 0.9.25: with IN / OUT / LOOP in play, read only ~0.2 s ahead so a moved marker is heard at once
    long ahead = (long)kMpRing - space;
    long target = g_mp_lb > g_mp_la ? 9600 : (long)kMpRing - 4096;
    if (space < 4096 || ahead > target) { usleep(4000); continue; }
    long n = std::min({space, g_mp_lb > g_mp_la ? 2048L : 8192L, left});
    long got = (long)fread(buf, 2 * ch, n, f);
    if (got <= 0) break;
    for (long k = 0; k < got; ++k) {
      uint32_t j = ((w + k) & (kMpRing - 1)) * 2;
      g_mp_ring[j] = buf[k * ch];
      g_mp_ring[j + 1] = buf[k * ch + (ch - 1)];
      g_mp_fp[(w + k) & (kMpRing - 1)] = (uint32_t)(fpos + k);
    }
    g_mp_w.store(w + (uint32_t)got, std::memory_order_release);
    left -= got;
    fpos += got;
  }
  fclose(f);
  g_mp_eof.store(1);
  g_mp_busy.store(0);
  return nullptr;
}

// audio thread: add the take being listened to (fades in and out over ~10 ms)
static inline void MixtapePlay(float* l, float* r) {
  int on = g_mp_on.load(std::memory_order_relaxed);
  if (!on && g_mp_g <= 0) return;
  bool hold = g_mp_pause.load(std::memory_order_relaxed) != 0;
  if (hold && g_mp_g <= 0) return;  // paused: keep the place
  uint32_t rd = g_mp_r.load(std::memory_order_relaxed);
  if (rd == g_mp_w.load(std::memory_order_acquire)) {
    if (on && g_mp_eof.load()) { g_mp_on.store(0); g_mp_ended.store(1); }
    g_mp_g = 0;
    return;
  }
  g_mp_g += ((on && !hold ? 1.0f : 0.0f) - g_mp_g) * 0.01f;
  if ((!on || hold) && g_mp_g < 0.001f) g_mp_g = 0;
  uint32_t j = (rd & (kMpRing - 1)) * 2;
  *l += g_mp_ring[j] * (g_mp_g / 32768.0f);
  *r += g_mp_ring[j + 1] * (g_mp_g / 32768.0f);
  g_mp_pos.store(g_mp_fp[rd & (kMpRing - 1)] + 1, std::memory_order_relaxed);
  g_mp_r.store(rd + 1, std::memory_order_release);
}

static void MpStop() {
  g_mp_on.store(0);
  for (int k = 0; k < 200 && g_mp_busy.load(); ++k) usleep(2000);
  usleep(15000);  // let the fade finish
}

// ---- mixer levels: block peaks per track (and the mix), for the dots

static std::atomic<int> g_lv_on{0};
static std::atomic<float> g_lv[kTracks + 1];  // tracks, then the mix
static inline void LevelPeak(int i, float v) {
  if (v > g_lv[i].load(std::memory_order_relaxed)) g_lv[i].store(v, std::memory_order_relaxed);
}

// out thread: reports. tick = 4 ms
static void MixtapeReport(int tick) {
  if (tick % 25 == 0) {
    if (g_mt_busy.load())
      printf("MTR %ld %.3f %.3f %u\n", g_mt_frames.load(), g_mt_pk[0].exchange(0), g_mt_pk[1].exchange(0), g_mt_drop.load());
    else if (g_mt_mon.load())  // 0.12.6: the meter while monitoring
      printf("MTM %.3f %.3f %.3f\n", g_mt_pk[0].exchange(0), g_mt_pk[1].exchange(0), g_mt_lgr.exchange(1.0f));
    if (g_mt_busy.load()) printf("MTLG %.3f\n", g_mt_lgr.exchange(1.0f));
    if (g_mp_on.load()) printf("MTP %ld %ld\n", g_mp_pos.load(), g_mp_total.load());
    if (g_mt_on.load() || g_mt_mon.load()) printf("MTG %.3f\nMTGG %.3f\n", g_mt_gr.exchange(1.0f), g_mt_ggr.exchange(1.0f));
  }
  if (g_mp_ended.exchange(0)) printf("MTPEND\n");
  // 0.9.31: the live wave while recording shows what goes to the card (MONITOR
  // only changes what you hear), ~30 a second like LV
  if (tick % 8 == 0 && g_mt_on.load() == 1) printf("MTL %.4f\n", g_mt_lpk.exchange(0));
  if (g_lv_on.load() && tick % 8 == 0) {
    char hex[2 * (kTracks + 1) + 1];
    for (int i = 0; i < kTracks + 1; ++i) {
      float p = g_lv[i].exchange(0);
      int v = p <= 1e-6f ? 0 : (int)lrintf((20.0f * log10f(p) + 60.0f) * (255.0f / 60.0f));
      v = v < 0 ? 0 : v > 255 ? 255 : v;
      snprintf(hex + 2 * i, 3, "%02x", v);
    }
    printf("LV %s\n", hex);
  }
}

static std::string RestOfLine(const char* a) {
  while (*a == ' ') ++a;
  std::string s(a);
  while (!s.empty() && (s.back() == '\n' || s.back() == '\r' || s.back() == ' ')) s.pop_back();
  return s;
}

// command thread. Returns 0 (handled) or -1 (not a MIXTAPE command).
static int MixtapeParse(const char* op, const char* a) {
  if (!strcmp(op, "MTREC")) {
    std::string path = RestOfLine(a);
    if (g_mt_busy.load() || path.empty() || path.size() >= sizeof(g_mt_path)) {
      printf("MTERR busy %s\n", path.c_str());
      fflush(stdout);
      return 0;
    }
    if (g_mp_on.load() || g_mp_busy.load()) MpStop();
    snprintf(g_mt_path, sizeof(g_mt_path), "%s", path.c_str());
    g_mt_w.store(0); g_mt_r.store(0); g_mt_drop.store(0); g_mt_frames.store(0);
    g_mt_pk[0].store(0); g_mt_pk[1].store(0);
    g_mt_busy.store(1);
    g_mt_on.store(1);
    pthread_t th;
    pthread_attr_t at;
    pthread_attr_init(&at);
    pthread_attr_setdetachstate(&at, PTHREAD_CREATE_DETACHED);
    pthread_attr_setstacksize(&at, 8u << 20);  // 0.14.0: as glibc, also on musl
    if (pthread_create(&th, &at, MtWriter, nullptr) != 0) {
      g_mt_on.store(0); g_mt_busy.store(0);
      printf("MTERR thread %s\n", path.c_str());
    } else printf("MTSTART %s\n", path.c_str());
    pthread_attr_destroy(&at);
    fflush(stdout);
    return 0;
  }
  if (!strcmp(op, "MTSTOP")) { g_mt_on.store(0); return 0; }
  if (!strcmp(op, "MTPAUSE")) {
    int pz = 0;
    sscanf(a, "%d", &pz);
    int cur = g_mt_on.load();
    if (cur != 0) g_mt_on.compare_exchange_strong(cur, pz ? 2 : 1);
    return 0;
  }
  if (!strcmp(op, "MTPPAUSE")) { int pz = 0; sscanf(a, "%d", &pz); g_mp_pause.store(pz != 0); return 0; }
  if (!strcmp(op, "MTPLAY")) {
    float from = 0;
    char* end = nullptr;
    from = strtof(a, &end);
    std::string path = RestOfLine(end ? end : a);
    if (g_mt_busy.load() || path.empty() || path.size() >= sizeof(g_mp_path)) {
      printf("MTERR busy %s\n", path.c_str());
      fflush(stdout);
      return 0;
    }
    if (g_mp_on.load() || g_mp_busy.load()) MpStop();
    snprintf(g_mp_path, sizeof(g_mp_path), "%s", path.c_str());
    g_mp_from = std::max(0.0f, from);
    g_mp_w.store(0); g_mp_r.store(0); g_mp_eof.store(0); g_mp_ended.store(0); g_mp_pause.store(0);
    g_mp_busy.store(1);
    g_mp_on.store(1);
    pthread_t th;
    pthread_attr_t at;
    pthread_attr_init(&at);
    pthread_attr_setdetachstate(&at, PTHREAD_CREATE_DETACHED);
    pthread_attr_setstacksize(&at, 8u << 20);  // 0.14.0: as glibc, also on musl
    if (pthread_create(&th, &at, MpReader, nullptr) != 0) { g_mp_on.store(0); g_mp_busy.store(0); }
    pthread_attr_destroy(&at);
    return 0;
  }
  if (!strcmp(op, "MTPLAYSTOP")) { g_mp_on.store(0); return 0; }
  if (!strcmp(op, "MTLOOP")) {
    double la = 0, lb = 0; int lp = 0;
    sscanf(a, "%lf %lf %d", &la, &lb, &lp);
    g_mp_la = la; g_mp_lb = lb; g_mp_loop = lp != 0 && lb > la;
    g_mp_lchg.store(1);
    return 0;
  }
  if (!strcmp(op, "MTGAIN")) { float db = 0; sscanf(a, "%f", &db); g_mt_gain.store(powf(10.0f, std::max(-60.0f, std::min(24.0f, db)) / 20.0f)); return 0; }
  if (!strcmp(op, "MTEQ")) {  // 0.12.6: low mid high gains; low, mid, high freqs (the instruments' 0..1)
    float v[6] = {0.5f, 0.5f, 0.5f, 0.5740f, 0.5f, 0.5283f};
    sscanf(a, "%f %f %f %f %f %f", &v[0], &v[1], &v[2], &v[3], &v[4], &v[5]);
    for (int k = 0; k < 6; ++k) g_mteq_v[k].store(std::max(0.0f, std::min(1.0f, v[k])));
    g_mteq_dirty.store(1);
    return 0;
  }
  if (!strcmp(op, "MTMON")) { int m = 0; sscanf(a, "%d", &m); g_mt_mon.store(m != 0); return 0; }
  if (!strcmp(op, "MTFX")) {
    int i = -1; float v = 0;
    if (sscanf(a, "%d %f", &i, &v) == 2 && i >= 0 && i < MF_COUNT) { g_mtfx[i].store(v); g_mtfx_ver.fetch_add(1); }
    return 0;
  }
  if (!strcmp(op, "MTCAMT")) { float v = 0.5f; sscanf(a, "%f", &v); g_mt_camt.store(std::max(0.0f, std::min(1.0f, v))); return 0; }
  if (!strcmp(op, "MTSENDA")) { float v = 0; sscanf(a, "%f", &v); g_mt_senda.store(std::max(0.0f, std::min(1.0f, v))); return 0; }
  if (!strcmp(op, "MTCOMP")) { int m = 0; sscanf(a, "%d", &m); g_mt_comp.store(std::max(0, std::min(3, m))); return 0; }
  if (!strcmp(op, "LEVELS")) { int on = 0; sscanf(a, "%d", &on); g_lv_on.store(on != 0); return 0; }
  return -1;
}
