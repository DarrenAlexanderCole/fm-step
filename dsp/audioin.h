// FM-STEP: audio inputs for SAMPLE IN (0.9.31, original code).
//
// Sources: 0 MIX (what FM-STEP plays, as before), 1 REAR IN (the 1/4" line
// inputs), 2 MIC (the built-in microphone; same converter, the app flips the
// "TRS Switch" / "Builtin Microphone Switch" controls), 3 USB-C (what a phone
// or computer plays into the MPC over USB).
//
// A capture thread per device (the codec's capture side, the USB gadget's
// capture side) runs only while the app asks for that source (INSRC with the
// SAMPLE IN screen open) and fills a ring. The audio thread pulls a block from
// the ring on its own clock (UsbResampler: 44.1 -> 48 kHz for USB, and it
// keeps the two clocks from drifting apart), applies the gain, meters it, and
// SAMPLE IN records it. MONITOR mixes it into what you hear.
//
// Commands: INSRC <0-3>  INGAIN <dB>  INMON <0..1>  INACT <0|1>
// Reports:  IL <peakL> <peakR> <src> <state>  (~12 a second while INACT 1)
//           INSTATE <src> <text>               (device opened / failed / waiting)
#pragma once
#include <sys/stat.h>

static const unsigned kInRing = 1 << 15;  // frames (~0.7 s at 48k), power of 2
struct InDev {
  float ring[kInRing * 2];
  std::atomic<unsigned> w{0};
  std::atomic<int> rate{0};       // device rate once open
  std::atomic<int> state{0};      // 0 closed, 1 open + data, 2 open, no data yet, -1 failed
  UsbResampler rs;
  unsigned r = 0;
};
static InDev* g_in_dev[4] = {nullptr, nullptr, nullptr, nullptr};  // [1] codec, [3] usb (2 shares 1)
static std::atomic<int> g_in_src{0};
static std::atomic<int> g_in_act{0};
static std::atomic<int> g_ana_reset{1};  // 0.9.47: SAMPLE IN analysis starts over (inanalyze.h)
static std::atomic<int> g_ana_mix{0};  // 0.9.51: the visualizer asks for the mix's KEY / BPM (ANAMIX 1 / 0)
static std::atomic<float> g_in_gain{1.0f};
static std::atomic<float> g_in_mon{0.0f};
static std::atomic<float> g_in_pk[2];
static std::atomic<long> g_in_xruns{0};  // 0.9.33: input data lost (the thread was late)
// 0.9.34: how the input is arriving (STATS), for the USB-C static hunt
static std::atomic<long> g_in_frames{0};   // frames the capture thread got
static std::atomic<long> g_in_gapf{0}, g_in_gaps{0};  // 0.9.35: holes (64..4096 frames of exact 0) and their frames
static long g_in_gaps_seen = 0, g_in_gapf_seen = 0, g_in_frames_seen = 0;
static std::atomic<long> g_in_under{0};    // the audio thread found the ring empty (re-primed, faded)
static std::atomic<long> g_in_jumps{0};    // the ring ran too full (jumped back to the target)
static std::atomic<int> g_in_fill_lo{1 << 30}, g_in_fill_hi{0};
static std::atomic<float> g_in_adj{1.0f};
static float g_in_mon_s = 0.0f;   // MONITOR, smoothed (no pop when SAMPLE IN opens)
static int g_in_ramp = 0;         // frames into the fade-in after the input (re)starts
static const int kInRamp = 960;   // 20 ms
// 0.9.48: coming back to SAMPLE IN (or changing the input) the engine starts
// clean: the rings are dropped, the resamplers re-prime, the monitor falls to
// silence, and nothing is passed on for kInSettle frames while the device
// opens and settles (0.9.47 played what was left in the ring from the last
// visit - a loud stutter from the phone that wasn't playing any more).
static std::atomic<int> g_in_flush{1};
// 0.9.49: SAMPLE IN's EQ (INEQ low mid high lowF midF highF, the instruments'
// 0..1 values): on what is recorded, metered and monitored, from any source
static std::atomic<float> g_ineq[6];
static std::atomic<int> g_ineq_dirty{1};
static Biquad g_ineq_l[3], g_ineq_r[3];
static bool g_ineq_on = false;
static void InEqUpdate() {  // audio thread
  if (!g_ineq_dirty.exchange(0, std::memory_order_acq_rel)) return;
  float v[6];
  for (int k = 0; k < 6; ++k) v[k] = g_ineq[k].load(std::memory_order_relaxed);
  const bool was = g_ineq_on;
  g_ineq_on = fabsf(v[0] - 0.5f) > 0.004f || fabsf(v[1] - 0.5f) > 0.004f || fabsf(v[2] - 0.5f) > 0.004f;
  const float lf = 40.0f * powf(10.0f, v[3]), mf = 200.0f * powf(25.0f, v[4]), hf = 2000.0f * powf(8.0f, v[5]);
  for (Biquad* b : {g_ineq_l, g_ineq_r}) {
    b[0].Set(0, lf, EqDb(v[0]), 0.707f);
    b[1].Set(1, mf, EqDb(v[1]), 0.9f);
    b[2].Set(2, hf, EqDb(v[2]), 0.707f);
    if (!was) for (int k = 0; k < 3; ++k) b[k].z1 = b[k].z2 = 0;
  }
}
static inline void InEq(float* l, float* r) {  // audio thread, per frame
  if (!g_ineq_on) return;
  *l = g_ineq_l[2].Run(g_ineq_l[1].Run(g_ineq_l[0].Run(*l)));
  *r = g_ineq_r[2].Run(g_ineq_r[1].Run(g_ineq_r[0].Run(*r)));
}
static long g_in_settle = 0;
static const long kInSettle = 48000 * 3 / 10;  // 0.3 s
// 0.9.34: the raw input (before the rate change), recorded with a pad, saved to
// FMSTEP/logs so a bad take can be checked against what the device delivered
static const long kInRawMax = 21L * 48000;  // (the first 21 s of a take are enough to check the device)
static int16_t* g_in_raw = nullptr;
static std::atomic<long> g_in_raw_n{0};
static std::atomic<int> g_in_raw_on{0};
static std::atomic<int> g_in_raw_rate{0};
static float g_in_l[kBlock], g_in_r[kBlock];  // the audio thread's current input block
static bool g_in_have = false;
static char g_in_info[4][192];

static int InDevIndex(int src) { return src == 2 ? 1 : src; }

// audio thread, once per block: the input block (silent when there is none).
// MIX (src 0) is filled from the mix itself in the sample loop.
static void InBlock() {
  g_in_have = false;
  InEqUpdate();
  if (g_in_flush.exchange(0, std::memory_order_acq_rel)) {
    for (InDev* d : g_in_dev) if (d) d->rs.started = false;
    g_in_ramp = 0;
    g_in_mon_s = 0.0f;
    g_in_settle = kInSettle;
  }
  const int src = g_in_src.load(std::memory_order_relaxed);
  if (!g_in_act.load(std::memory_order_relaxed) || src <= 0 || src > 3) return;
  InDev* d = g_in_dev[InDevIndex(src)];
  if (!d) return;
  const int rate = d->rate.load(std::memory_order_relaxed);
  if (rate <= 0 || d->state.load(std::memory_order_relaxed) <= 0) { d->rs.started = false; g_in_ramp = 0; return; }
  if (g_in_settle > 0) {  // 0.9.48: let the device settle; take nothing old
    g_in_settle -= (long)kBlock;
    d->rs.started = false;
    g_in_ramp = 0;
    return;
  }
  const double step = rate / 48000.0;
  if (fabs(d->rs.step - step) > 1e-9) { d->rs.Init(step, kBlock); }
  float tmp[kBlock * 2];
  const unsigned w = d->w.load(std::memory_order_acquire);
  const bool was = d->rs.started;
  int rc = d->rs.Pull(d->ring, kInRing, w, w - kInRing + 8, kBlock, tmp);
  if (rc < 0) {
    if (!was) return;  // still filling up
    // 0.9.34: ran dry. Until now the block was dropped: the recording lost
    // 12 frames (a splice, a click) and the monitor a block. Now: silence that
    // keeps time, then a re-prime to the target and a 20 ms fade back in.
    g_in_under++;
    d->rs.started = false;
    g_in_ramp = 0;
    for (size_t n = 0; n < kBlock; ++n) g_in_l[n] = g_in_r[n] = 0;
    g_in_have = true;
    return;
  }
  if (rc == 2) { g_in_jumps++; g_in_ramp = 0; }
  if (!was) g_in_ramp = 0;
  {
    const int fill = (int)(unsigned)(w - d->rs.ip);
    if (fill < g_in_fill_lo.load(std::memory_order_relaxed)) g_in_fill_lo.store(fill, std::memory_order_relaxed);
    if (fill > g_in_fill_hi.load(std::memory_order_relaxed)) g_in_fill_hi.store(fill, std::memory_order_relaxed);
    g_in_adj.store((float)d->rs.adj, std::memory_order_relaxed);
  }
  const float g = g_in_gain.load(std::memory_order_relaxed);
  float pl = 0, pr = 0;
  for (size_t n = 0; n < kBlock; ++n) {
    float f = 1.0f;
    if (g_in_ramp < kInRamp) { f = (float)g_in_ramp / kInRamp; f *= f; ++g_in_ramp; }
    g_in_l[n] = tmp[2 * n] * g * f;
    g_in_r[n] = tmp[2 * n + 1] * g * f;
    InEq(&g_in_l[n], &g_in_r[n]);  // 0.9.49
    pl = std::max(pl, fabsf(g_in_l[n]));
    pr = std::max(pr, fabsf(g_in_r[n]));
  }
  if (pl > g_in_pk[0].load(std::memory_order_relaxed)) g_in_pk[0].store(pl, std::memory_order_relaxed);
  if (pr > g_in_pk[1].load(std::memory_order_relaxed)) g_in_pk[1].store(pr, std::memory_order_relaxed);
  g_in_have = true;
}

// audio thread, per frame: MONITOR glides instead of jumping, and starts
// from silence each time the input comes on (0.9.48: up in ~0.25 s, down in
// ~40 ms)
static inline float InMonitorGain() {
  const float t = g_in_have ? g_in_mon.load(std::memory_order_relaxed) : 0.0f;
  g_in_mon_s += (t - g_in_mon_s) * (t > g_in_mon_s ? 0.0001f : 0.0005f);
  return g_in_mon_s;
}

// STATS: "in_rate=44100 in_under=0 in_jumps=0 in_fill=1900..2300 in_adj_ppm=12"
static void InStats(char* out, size_t sz, double secs) {
  const long fr = g_in_frames.load() - g_in_frames_seen;
  g_in_frames_seen += fr;
  const long gf = g_in_gapf.load() - g_in_gapf_seen, gn = g_in_gaps.load() - g_in_gaps_seen;
  g_in_gapf_seen += gf;
  g_in_gaps_seen += gn;
  const int lo = g_in_fill_lo.exchange(1 << 30), hi = g_in_fill_hi.exchange(0);
  snprintf(out, sz, "in_rate=%.0f in_under=%ld in_jumps=%ld in_fill=%d..%d in_adj_ppm=%.0f in_gaps=%ld in_gap_pct=%.1f",
           secs > 0 ? fr / secs : 0.0, g_in_under.load(), g_in_jumps.load(), lo == (1 << 30) ? 0 : lo, hi,
           (g_in_adj.load() - 1.0f) * 1e6f, gn, fr > 0 ? 100.0 * gf / fr : 0.0);
}

// command thread (PREC): start the raw take when recording from an input
static void InRawArm() {
  g_in_raw_on.store(0);
  g_in_raw_n.store(0);
  const int src = g_in_src.load();
  if (!g_in_raw || !g_in_act.load() || src <= 0 || src > 3) return;
  InDev* d = g_in_dev[InDevIndex(src)];
  if (!d) return;
  g_in_raw_rate.store(d->rate.load());
  g_in_raw_on.store(InDevIndex(src));
}

// command thread (PRECSTOP): the raw take, next to the logs
static void InRawSave(const char* wav_path) {
  g_in_raw_on.store(0);
  usleep(3000);
  const long n = g_in_raw_n.load(std::memory_order_acquire);
  const int rate = g_in_raw_rate.load();
  if (!g_in_raw || n < 64 || rate <= 0 || !wav_path[0]) return;
  const char* k = strstr(wav_path, "/samples/recorded/");
  if (!k) return;
  char dir[512], path[600];
  snprintf(dir, sizeof(dir), "%.*s/logs", (int)(k - wav_path), wav_path);
  mkdir(dir, 0755);
  const char* base = k + strlen("/samples/recorded/");
  snprintf(path, sizeof(path), "%s/%.*s raw %d.wav", dir, (int)(strlen(base) > 4 ? strlen(base) - 4 : strlen(base)), base, rate);
  FILE* f = fopen(path, "wb");
  if (!f) return;
  auto u32 = [&](uint32_t v) { fwrite(&v, 4, 1, f); };
  auto u16 = [&](uint16_t v) { fwrite(&v, 2, 1, f); };
  fwrite("RIFF", 1, 4, f); u32(36 + (uint32_t)n * 4); fwrite("WAVEfmt ", 1, 8, f);
  u32(16); u16(1); u16(2); u32(rate); u32(rate * 4); u16(4); u16(16);
  fwrite("data", 1, 4, f); u32((uint32_t)n * 4);
  fwrite(g_in_raw, 2, n * 2, f);
  fclose(f);
  printf("INRAW %ld %d %s\n", n, rate, path);
}

// audio thread, MIX source: meter the mix (what SAMPLE IN records)
static inline void InMeterMix(float l, float r) {
  if (!g_in_act.load(std::memory_order_relaxed) || g_in_src.load(std::memory_order_relaxed) != 0) return;
  l = fabsf(l); r = fabsf(r);
  if (l > g_in_pk[0].load(std::memory_order_relaxed)) g_in_pk[0].store(l, std::memory_order_relaxed);
  if (r > g_in_pk[1].load(std::memory_order_relaxed)) g_in_pk[1].store(r, std::memory_order_relaxed);
}

static int InParse(const char* op, const char* a) {
  if (!strcmp(op, "INSRC")) {
    int s = 0;
    sscanf(a, "%d", &s);
    s = std::max(0, std::min(3, s));
    if (s != g_in_src.exchange(s)) { g_ana_reset.store(1); g_in_flush.store(1); }  // 0.9.47: another source, another song
    return 0;
  }
  if (!strcmp(op, "INARESET")) { g_ana_reset.store(1); return 0; }
  if (!strcmp(op, "INACT")) {
    int s = 0;
    sscanf(a, "%d", &s);
    if (s && !g_in_act.load()) { g_in_under.store(0); g_in_jumps.store(0); g_in_flush.store(1); }
    if (!s) g_in_flush.store(1);
    g_in_act.store(s != 0);
    return 0;
  }
  if (!strcmp(op, "INGAIN")) { float db = 0; sscanf(a, "%f", &db); db = std::max(-24.0f, std::min(36.0f, db)); g_in_gain.store(powf(10.0f, db / 20.0f)); return 0; }
  if (!strcmp(op, "ANAMIX")) {  // 0.9.51: the visualizer's KEY / BPM (inanalyze.h)
    int on = 0;
    sscanf(a, "%d", &on);
    if (on != g_ana_mix.exchange(on ? 1 : 0)) g_ana_reset.store(1);
    return 0;
  }
  if (!strcmp(op, "INEQ")) {  // 0.9.49: low mid high gains; low, mid, high freqs
    float v[6] = {0.5f, 0.5f, 0.5f, 0.5740f, 0.5f, 0.5283f};
    sscanf(a, "%f %f %f %f %f %f", &v[0], &v[1], &v[2], &v[3], &v[4], &v[5]);
    for (int k = 0; k < 6; ++k) g_ineq[k].store(std::max(0.0f, std::min(1.0f, v[k])));
    g_ineq_dirty.store(1);
    return 0;
  }
  if (!strcmp(op, "INMON")) { float m = 0; sscanf(a, "%f", &m); g_in_mon.store(std::max(0.0f, std::min(1.0f, m))); return 0; }
  return -1;
}

// out thread: the meter. tick = 4 ms
static void InReport(int tick) {
  if (!g_in_act.load() || tick % 20) return;
  const int src = g_in_src.load();
  int st = 1;
  if (src > 0) { InDev* d = g_in_dev[InDevIndex(src)]; st = d ? d->state.load() : -1; }
  // 0.9.35: 5th field, the share of the last ~80 ms that came in as holes (0..100)
  static long fr0 = 0, gf0 = 0;
  const long fr = g_in_frames.load(), gf = g_in_gapf.load();
  const double gp = fr > fr0 ? 100.0 * (gf - gf0) / (fr - fr0) : 0.0;
  fr0 = fr; gf0 = gf;
  printf("IL %.4f %.4f %d %d %.1f\n", g_in_pk[0].exchange(0), g_in_pk[1].exchange(0), src, st, std::min(100.0, gp));
}
