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
static std::atomic<float> g_in_gain{1.0f};
static std::atomic<float> g_in_mon{0.0f};
static std::atomic<float> g_in_pk[2];
static std::atomic<long> g_in_xruns{0};  // 0.9.33: input data lost (the thread was late)
static float g_in_l[kBlock], g_in_r[kBlock];  // the audio thread's current input block
static bool g_in_have = false;
static char g_in_info[4][192];

static int InDevIndex(int src) { return src == 2 ? 1 : src; }

// audio thread, once per block: the input block (silent when there is none).
// MIX (src 0) is filled from the mix itself in the sample loop.
static void InBlock() {
  g_in_have = false;
  const int src = g_in_src.load(std::memory_order_relaxed);
  if (!g_in_act.load(std::memory_order_relaxed) || src <= 0 || src > 3) return;
  InDev* d = g_in_dev[InDevIndex(src)];
  if (!d) return;
  const int rate = d->rate.load(std::memory_order_relaxed);
  if (rate <= 0 || d->state.load(std::memory_order_relaxed) <= 0) { d->rs.started = false; return; }
  const double step = rate / 48000.0;
  if (fabs(d->rs.step - step) > 1e-9) { d->rs.Init(step, kBlock); }
  float tmp[kBlock * 2];
  const unsigned w = d->w.load(std::memory_order_acquire);
  int rc = d->rs.Pull(d->ring, kInRing, w, w - kInRing + 8, kBlock, tmp);
  if (rc < 0) return;
  const float g = g_in_gain.load(std::memory_order_relaxed);
  float pl = 0, pr = 0;
  for (size_t n = 0; n < kBlock; ++n) {
    g_in_l[n] = tmp[2 * n] * g;
    g_in_r[n] = tmp[2 * n + 1] * g;
    pl = std::max(pl, fabsf(g_in_l[n]));
    pr = std::max(pr, fabsf(g_in_r[n]));
  }
  if (pl > g_in_pk[0].load(std::memory_order_relaxed)) g_in_pk[0].store(pl, std::memory_order_relaxed);
  if (pr > g_in_pk[1].load(std::memory_order_relaxed)) g_in_pk[1].store(pr, std::memory_order_relaxed);
  g_in_have = true;
}

// audio thread, MIX source: meter the mix (what SAMPLE IN records)
static inline void InMeterMix(float l, float r) {
  if (!g_in_act.load(std::memory_order_relaxed) || g_in_src.load(std::memory_order_relaxed) != 0) return;
  l = fabsf(l); r = fabsf(r);
  if (l > g_in_pk[0].load(std::memory_order_relaxed)) g_in_pk[0].store(l, std::memory_order_relaxed);
  if (r > g_in_pk[1].load(std::memory_order_relaxed)) g_in_pk[1].store(r, std::memory_order_relaxed);
}

static int InParse(const char* op, const char* a) {
  if (!strcmp(op, "INSRC")) { int s = 0; sscanf(a, "%d", &s); g_in_src.store(std::max(0, std::min(3, s))); return 0; }
  if (!strcmp(op, "INACT")) { int s = 0; sscanf(a, "%d", &s); g_in_act.store(s != 0); return 0; }
  if (!strcmp(op, "INGAIN")) { float db = 0; sscanf(a, "%f", &db); db = std::max(-24.0f, std::min(36.0f, db)); g_in_gain.store(powf(10.0f, db / 20.0f)); return 0; }
  if (!strcmp(op, "INMON")) { float m = 0; sscanf(a, "%f", &m); g_in_mon.store(std::max(0.0f, std::min(1.0f, m))); return 0; }
  return -1;
}

// out thread: the meter. tick = 4 ms
static void InReport(int tick) {
  if (!g_in_act.load() || tick % 20) return;
  const int src = g_in_src.load();
  int st = 1;
  if (src > 0) { InDev* d = g_in_dev[InDevIndex(src)]; st = d ? d->state.load() : -1; }
  printf("IL %.4f %.4f %d %d\n", g_in_pk[0].exchange(0), g_in_pk[1].exchange(0), src, st);
}
