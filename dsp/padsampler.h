// PADS (0.9.27): every pad its own sound. Original FM-STEP code (GPL-3.0-or-later).
// Included by fmstep_dsp.cc after mixtape.h.
//
// 128 slots = 8 banks x 16 pads. Each slot holds its own sound (int16
// stereo, 48 kHz, up to 20 s), loaded from a WAV on the card by a loader
// thread (never the audio thread), or recorded from the mix (SAMPLE IN).
// 16 pad voices play them with the pad's own trim, ADSR, mode, tune, level,
// pan and reverse.
//
// Commands:
//   PLOAD <slot> <start_s> <len_s> <path>   load part of a WAV (len 0 = to the end, max 20 s)
//   PCLR <slot>                             empty the slot
//   PSET <slot> <in> <out> <a_ms> <d_ms> <s> <r_ms> <mode> <pitch> <fine> <level> <pan> <rev> [<group> [<trim> [<voices> [<role>]]]]
//                                           0.16.1: voices 1 (MONO: a hit cuts the pad's last) .. 8 (POLY: they ring on);
//                                           role in its MUTE GROUP: 0 both, 1 MASTER (cuts, isn't cut), 2 RECEIVE (is cut, doesn't cut)
//                                           in / out 0..1 of the sound; mode 0 one-shot, 1 gate, 2 loop, 3 one-shot loop (0.9.48: a hit starts it looping, the next hit stops it)
//   PN <slot> <vel> · PO <slot>             play / let go
//   PTRK <t|-1>                             track t's notes play slots (note n = slot n)
//   PREC <slot> [<frames> [<start>]] · PRECSTOP <path>   record the mix onto a slot (SAMPLE IN); the stop writes it to path
//                                           start 0 now, 1 on the first hit, 2 on the next bar (0.16.2; stopped: when PLAY starts)
//   PX                                      all pad voices off
//   PFX <slot> ...                          0.9.46: the pad's effects (padfx.h)
// Replies:
//   PLOADED <slot> <frames> · PLOADERR <slot> <why> <path> · PRECDONE <slot> <frames> <path> · PRECLEN <frames>

#include <condition_variable>
#include <deque>
#include <thread>

#include "padfx.h"  // 0.9.46: MOD, DELAY, REVERB per pad and per sample track
#include "padchoke.h"  // 0.16.1: which voices a hit lets go

static const int kSlots = kPadSlots, kPadVoices = 16;  // 0.11.0: slot = track * 128 + bank * 16 + pad
static const long kPadMaxFrames = 300L * 48000;  // 0.9.48: 5 minutes (was 20 s); pages are only used as written

struct PadSet {
  float in = 0, out = 1, a = 0.0015f, d = 0, s = 1, r = 0.005f;
  int mode = 0;
  float pitch = 0, fine = 0, level = 1, pan = 0.5f;
  int rev = 0;
  float trim = 1;  // 0.15.3: a MIXTAPE take's make-up (it comes back at the level it was recorded)
  int group = 0;  // 0.9.43 MUTE GROUP: 0 off, 1-8: a pad cuts the others of its group on its track (0.11.0: across its 8 banks)
  int voices = 1;  // 0.16.1: 1 MONO; 2-8 POLY: hits ring on, the oldest let go past that many
  int role = 0;    // 0.16.1: in the MUTE GROUP: 0 both, 1 MASTER (cuts the others, isn't cut), 2 RECEIVE (is cut, doesn't cut)
};
static PadSet g_pset[kSlots];  // written by the command thread, read by audio (floats: a torn read is harmless)

struct PadBuf { int16_t* d = nullptr; long n = 0; };
static PadBuf g_pbuf[kSlots];                       // audio thread's view
static std::atomic<int16_t*> g_ppend_d[kSlots];     // loader -> audio
static std::atomic<long> g_ppend_n[kSlots];
static std::atomic<int> g_ppend[kSlots];            // 1 = a new buffer is waiting
static std::atomic<int16_t*> g_pgarbage[kSlots];    // (unused: see g_gring)
static std::atomic<int16_t*> g_gring[256];          // audio -> out thread: old buffers to free

struct PadVoice {
  bool on = false, held = false;
  int slot = -1, mode = 0;
  double pos = 0;
  float env = 0, rel = 0, vel = 1;
  long t = 0;
  unsigned age = 0;
  float semi = 0;      // 0.9.49 KEY: played up / down the keys
  bool keyed = false;  // (a keyed voice is chocked only by its own key)
  double s0 = -1, s1 = -1;  // 0.9.55: the IN / OUT it plays (trim moves reach it at the next hit / loop)
  double p0 = 0;            // 0.15.5: where it started (PN's seconds past IN, in frames)
  double pe = 0;            // 0.15.6: where it stops (frames past IN; 0: OUT): an RTS slice ends at the next
  float lvs = -1;           // 0.17.2: its level as heard, gliding to a pad_level lock (-1: not yet)
};
static PadVoice g_pv[kPadVoices];
static unsigned g_pv_age = 0;
// 0.13.1: where the watched pad's newest voice is (0..1 of its IN..OUT, as
// drawn), for the screen's playhead: the app used to guess it from a clock,
// which drifted on loops (they come round to just after the start) and keyed
// notes. -1: not sounding. PWATCH <slot> picks the pad (-1: none).
static std::atomic<int> g_pwatch{-1};
static std::atomic<float> g_ppos{-1.0f};

// SAMPLE IN: record the mix onto a slot
static int16_t* g_prec = nullptr;                   // [kPadMaxFrames * 2]
static std::atomic<long> g_prec_n{0};
static std::atomic<int> g_prec_on{0};
static int g_prec_slot = -1;
static std::atomic<long> g_prec_max{kPadMaxFrames};
// 0.9.49: a take of a set length waits for the first hit (so the loop starts
// on the beat): a fast level against a slow one, with 3 ms kept from before it
static std::atomic<int> g_prec_wait{0};
static float g_prec_fast = 0, g_prec_slow = 0;
static const int kPreRoll = 144;
static int16_t g_prec_pre[kPreRoll * 2];
static int g_prec_pre_w = 0;
static long g_prec_waited = 0;  // 0.9.48: PREC <slot> <frames>: stops writing at exactly that length

enum { OP_PN = 200, OP_PO, OP_PX, OP_PNK, OP_PNKO, OP_PSTAMP };

// 0.15.5 PSTAMP <tag> <slot>: where the sound you hear is, for an RTS cut.
// The app's clock ran ahead of the sound (the output buffer, and the wait
// for the voice to start), so taps cut 20-40 ms after the hit. The audio
// thread takes the slot's newest voice (file seconds past IN, as PN takes
// them) or, slot -1, the SAMPLE IN take's length, less what is queued in the
// output buffer and not heard yet; the report thread prints
// PSTAMP <tag> <secs> (-1: not sounding).
// g_out_lat (fmstep_dsp.cc, 0.16.6 also SEQ RECORD): frames queued after the block being made (0 offline)
struct PadStamp { int tag; double secs; };
static PadStamp g_stamp[16];
static std::atomic<unsigned> g_stamp_w{0}, g_stamp_r{0};

// ---- loader thread
struct PadJob { int slot; double start, len; std::string path; };
// never destroyed: the loader thread waits on them until the process ends
static std::mutex& g_pjob_mu = *new std::mutex;
static std::condition_variable& g_pjob_cv = *new std::condition_variable;
static std::deque<PadJob>& g_pjobs = *new std::deque<PadJob>;

static void PadInstall(int slot, int16_t* d, long n) {  // any thread but audio
  g_ppend_n[slot].store(n);
  int16_t* old = g_ppend_d[slot].exchange(d);
  if (g_ppend[slot].exchange(1, std::memory_order_release) == 1 && old) free(old);  // a waiting one that never got used
}

static void PadLoaderMain() {
  for (;;) {
    PadJob j;
    {
      std::unique_lock<std::mutex> lk(g_pjob_mu);
      g_pjob_cv.wait(lk, [] { return !g_pjobs.empty(); });
      j = g_pjobs.front();
      g_pjobs.pop_front();
    }
    std::vector<float> lr;
    char err[96] = "";
    long want = j.len > 0 ? std::min(kPadMaxFrames, (long)(j.len * kSR)) : kPadMaxFrames;
    if (!ReadWav(j.path.c_str(), &lr, err, sizeof(err), j.start, want)) {
      printf("PLOADERR %d %s %s\n", j.slot, err, j.path.c_str());
      fflush(stdout);
      continue;
    }
    long n = (long)lr.size() / 2;
    int16_t* d = (int16_t*)malloc(n * 2 * sizeof(int16_t));
    if (!d) { printf("PLOADERR %d memory %s\n", j.slot, j.path.c_str()); fflush(stdout); continue; }
    for (long i = 0; i < n * 2; ++i) d[i] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, lr[i])) * 32767.0f);
    PadInstall(j.slot, d, n);
    printf("PLOADED %d %ld\n", j.slot, n);
    fflush(stdout);
  }
}

static void PadInit() {
  for (int i = 0; i < kSlots; ++i) { g_ppend_d[i].store(nullptr); g_ppend_n[i].store(0); g_ppend[i].store(0); g_pgarbage[i].store(nullptr); }
  for (auto& g : g_gring) g.store(nullptr);
  g_prec = (int16_t*)calloc(kPadMaxFrames * 2, sizeof(int16_t));
  PadFxInit();
  std::thread(PadLoaderMain).detach();
}

// ---- audio thread
static void PadSwapIn() {  // block start: take new buffers
  for (int i = 0; i < kSlots; ++i) {
    if (g_ppend[i].load(std::memory_order_acquire) != 1) continue;
    int16_t* d = g_ppend_d[i].exchange(nullptr);
    long n = g_ppend_n[i].load();
    g_ppend[i].store(0);
    for (auto& v : g_pv) if (v.on && v.slot == i) v.on = false;
    int16_t* old = g_pbuf[i].d;
    g_pbuf[i].d = d; g_pbuf[i].n = d ? n : 0;
    if (old) {  // never free on the audio thread: the out thread sweeps the ring
      for (auto& g : g_gring) { int16_t* e = nullptr; if (g.compare_exchange_strong(e, old)) { old = nullptr; break; } }
    }
  }
}

static inline void PadRelease(PadVoice& v, float sec) {
  if (v.rel > 0) return;
  v.rel = std::max(1e-6f, std::max(v.env, 0.001f) / (std::max(0.003f, sec) * kSR));
}

static void PadOn(int slot, float vel);
// 0.9.49 KEY: the pad's sound played at a pitch, several at once (chords)
static void PadOnKey(int slot, float vel, float semi) {
  if (slot < 0 || slot >= kSlots || !g_pbuf[slot].d || g_pbuf[slot].n < 64) return;
  for (auto& v : g_pv) if (v.on && v.slot == slot && (!v.keyed || v.semi == semi)) PadRelease(v, 0.005f);
  PadVoice* best = nullptr;
  for (auto& v : g_pv) if (!v.on) { best = &v; break; }
  if (!best) for (auto& v : g_pv) if (v.rel > 0 && (!best || v.env < best->env)) best = &v;
  if (!best) { best = &g_pv[0]; for (auto& v : g_pv) if (v.age < best->age) best = &v; }
  PadVoice& v = *best;
  v = PadVoice();
  v.on = v.held = true;
  v.slot = slot;
  v.mode = std::max(0, std::min(2, g_pset[slot].mode));  // (ONESHOT LOOP plays as LOOP while held)
  v.vel = std::max(0.05f, std::min(1.0f, vel));
  v.semi = std::max(-48.0f, std::min(48.0f, semi));
  v.keyed = true;
  v.age = ++g_pv_age;
}

static void PadOffKey(int slot, float semi) {
  for (auto& v : g_pv) if (v.on && v.keyed && v.slot == slot && v.semi == semi && v.held) {
    v.held = false;
    if (v.mode >= 1) PadRelease(v, g_pset[slot].r);
  }
}

static void PadOn(int slot, float vel) {
  if (slot < 0 || slot >= kSlots || !g_pbuf[slot].d || g_pbuf[slot].n < 64) return;
  if (g_pset[slot].mode == 3) {  // 0.9.48 ONESHOT LOOP: a hit on a looping pad stops it
    bool was = false;
    for (auto& v : g_pv) if (v.on && v.slot == slot && v.mode == 3 && v.held && v.rel == 0) { v.held = false; PadRelease(v, g_pset[slot].r); was = true; }
    if (was) return;
  }
  const PadSet& ps = g_pset[slot];
  // 0.16.1 (padchoke.h): MONO cuts the pad's last; its MUTE GROUP's others by their roles
  for (auto& v : g_pv)
    if (v.on && PadCuts(slot, ps.group, ps.role, ps.voices, v.slot, g_pset[v.slot].group, g_pset[v.slot].role))
      PadRelease(v, v.slot == slot ? 0.005f : 0.004f);
  if (ps.voices > 1) {  // POLY: they ring on; past its count the oldest goes
    int n = 0;
    PadVoice* old = nullptr;
    for (auto& v : g_pv)
      if (v.on && v.slot == slot && v.rel == 0 && !v.keyed) {
        ++n;
        if (!old || v.age < old->age) old = &v;
      }
    if (old && n >= ps.voices) PadRelease(*old, 0.005f);
  }
  PadVoice* best = nullptr;
  for (auto& v : g_pv) if (!v.on) { best = &v; break; }
  if (!best) for (auto& v : g_pv) if (v.rel > 0 && (!best || v.env < best->env)) best = &v;
  if (!best) { best = &g_pv[0]; for (auto& v : g_pv) if (v.age < best->age) best = &v; }
  PadVoice& v = *best;
  v = PadVoice();
  v.on = v.held = true;
  v.slot = slot;
  v.mode = std::max(0, std::min(3, g_pset[slot].mode));
  v.vel = std::max(0.05f, std::min(1.0f, vel));
  v.age = ++g_pv_age;
}

static void PadOff(int slot) {
  for (auto& v : g_pv) if (v.on && v.slot == slot && v.held && v.mode != 3 && !v.keyed) {  // ONESHOT LOOP: latched
    v.held = false;
    if (v.mode >= 1) PadRelease(v, g_pset[slot].r);
  }
}

static const float kPadGain = 0.5f;

static void PadRender(float (*tl)[kBlock], float (*tr)[kBlock], float** dl, float** dr);

// 0.9.28: each pad voice plays through its sample track (8 + slot / 128 since 0.11.0): the
// track's level (and the fader FX volume), pan and the two sends.
// 0.9.46: a pad with effects plays through its FX unit first, and the
// track's own effects (MOD, DELAY, REVERB) then take the whole bank.
// 0.15.1: rml (null with the room off) takes what the tracks send to the room
static void PadRenderTracks(float* pl, float* pr, float* dly, float* sbl, float* sbr, float* sp, float vol2, float* rml, float* rmr, float room_amt) {
  PadSwapIn();
  g_pfu_resets = 0;
  const int nb = kTracks - kSynthTracks;
  float tl[nb][kBlock], tr[nb][kBlock];
  bool used[nb] = {false};
  auto use = [&](int b) { if (!used[b]) { memset(tl[b], 0, sizeof(tl[b])); memset(tr[b], 0, sizeof(tr[b])); used[b] = true; } };
  for (auto* u : g_pfu) if (u->owner >= 0) { memset(u->in_l, 0, sizeof(u->in_l)); memset(u->in_r, 0, sizeof(u->in_r)); }
  float* vdl[kPadVoices];
  float* vdr[kPadVoices];
  for (int k = 0; k < kPadVoices; ++k) {
    PadVoice& v = g_pv[k];
    vdl[k] = vdr[k] = nullptr;
    if (!v.on) continue;
    const int bt = v.slot / 128;
    use(bt);
    vdl[k] = tl[bt]; vdr[k] = tr[bt];
    if (g_pfx[v.slot].On()) {
      if (FxUnit* u = PadFxFor(v.slot)) { vdl[k] = u->in_l; vdr[k] = u->in_r; }
    }
  }
  PadRender(tl, tr, vdl, vdr);
  for (auto* u : g_pfu) {  // the pads' effects (and their tails)
    if (u->owner < 0) continue;
    if (!g_pfx[u->owner].On() || !u->live) { u->owner = -1; continue; }  // AMOUNTs at 0, or the tail has died
    const int bt = u->owner / 128;
    u->Process(g_pfx[u->owner], u->in_l, u->in_r);
    use(bt);
    for (size_t n = 0; n < kBlock; ++n) { tl[bt][n] += u->in_l[n]; tr[bt][n] += u->in_r[n]; }
  }
  for (int b = 0; b < nb; ++b) {  // the tracks' effects
    const int t = kSynthTracks + b;
    FxUnit* u = g_tfu[b];
    const FxSet f = TrackFx(t);
    if (!f.On()) { u->live = false; continue; }
    if (!used[b] && !u->live) continue;
    if (u->need_reset) { u->Reset(); u->need_reset = false; }
    use(b);
    u->Process(f, tl[b], tr[b]);
  }
  for (int b = 0; b < nb; ++b) {
    if (!used[b]) continue;
    int t = kSynthTracks + b;
    float lv0, lv1;  // 0.9.55: the LEVEL glides (it ripped from the fader)
    LevelGlide(t, TP(t, T_LEVEL), &lv0, &lv1);
    const float lk = 1.0f / 0.8f * vol2 * (kPadGain / kBusGain);
    float level = lv1 * lk;
    const float level0 = lv0 * lk;
    float pan = std::max(0.0f, std::min(1.0f, TP(t, T_PAN)));
    {  // 0.9.55: and the pan
      static float ps[kTracks];
      static bool pinit[kTracks];
      if (!pinit[t]) { pinit[t] = true; ps[t] = pan; }
      const float d = pan - ps[t];
      ps[t] = fabsf(d) < 1e-6f ? pan : ps[t] + d * 0.05f;
      pan = ps[t];
    }
    float gl = 1.4142136f * cosf(pan * 1.5707963f), gr = 1.4142136f * sinf(pan * 1.5707963f);
    float ds = TP(t, T_DELAY_SEND), rs = TP(t, T_REVERB_SEND);
    float pk = 0;
    RoomPlace rpl{0, 1, 1};
    if (rml) rpl = RoomPlaceFor(t, TP(t, T_ROOM_POS), room_amt);
    for (size_t n = 0; n < kBlock; ++n) {
      const float lvn = level0 == level ? level : level0 + (level - level0) * (float)(n + 1) / kBlock;
      float l = tl[b][n] * lvn * gl, r = tr[b][n] * lvn * gr;
      if (rml) {  // 0.15.1 the room
        rml[n] += l * rpl.send; rmr[n] += r * rpl.send;
        float dl = l * rpl.direct, dr = r * rpl.direct;
        if (rpl.dark_a < 1) { dl = g_room_dark[t][0] += rpl.dark_a * (dl - g_room_dark[t][0]); dr = g_room_dark[t][1] += rpl.dark_a * (dr - g_room_dark[t][1]); }
        pl[n] += dl; pr[n] += dr;
      } else {
        pl[n] += l; pr[n] += r;
      }
      dly[n] += 0.5f * (l + r) * ds;
      sbl[n] += l * rs; sbr[n] += r * rs;
      sp[n] += 0.5f * (l + r);  // 0.9.29: the fader SPACE ECHO takes the pads too
      pk = std::max(pk, std::max(fabsf(l), fabsf(r)));
    }
    LevelPeak(t, pk * kBusGain);
  }
}

static void PadRender(float (*tl)[kBlock], float (*tr)[kBlock], float** dl, float** dr) {
  (void)tl; (void)tr;
  const int watch = g_pwatch.load(std::memory_order_relaxed);
  float wpos = -1.0f;
  unsigned wage = 0;
  for (int k = 0; k < kPadVoices; ++k) {
    PadVoice& v = g_pv[k];
    if (!v.on) continue;
    const PadBuf& b = g_pbuf[v.slot];
    const PadSet& p = g_pset[v.slot];
    if (!b.d) { v.on = false; continue; }
    float* l = dl[k];
    float* r = dr[k];
    if (!l) continue;
    const double n0 = std::max(0.0, std::min(1.0, (double)p.in)) * (b.n - 2);
    const double n1 = std::max(n0 + 32, std::min(1.0, (double)p.out) * (b.n - 1));
    // 0.9.55: a sounding voice keeps the IN / OUT it started with: K1 / K3
    // turned while it played moved it inside the sample (a click per step)
    if (v.s1 < 0 || v.s1 > b.n - 1) { v.s0 = n0; v.s1 = n1; }
    double s0 = v.s0, s1 = v.s1;
    double span = s1 - s0;
    double rate = pow(2.0, (p.pitch + p.fine * 0.01 + v.semi) / 12.0);
    // 0.9.49: a looping pad crossfades its end into its start (no click at the seam)
    double xf = std::min(240.0, span / 8);
    auto at = [&](double pp, float* ol, float* orr) {
      double x = p.rev ? s1 - 1 - pp : s0 + pp;
      long i0 = std::max(0L, std::min(b.n - 2, (long)x));
      float f = (float)(x - i0);
      const int16_t* q = b.d + i0 * 2;
      *ol = (q[0] + (q[2] - q[0]) * f) * (1.0f / 32768.0f);
      *orr = (q[1] + (q[3] - q[1]) * f) * (1.0f / 32768.0f);
    };
    float pl = cosf(p.pan * 1.5707963f) * 1.4142136f, pr = sinf(p.pan * 1.5707963f) * 1.4142136f;
    // 0.17.2: a pad_level lock on its track's step, for this pad, takes over its LEVEL; it glides
    // there (about 2 ms) so a ride recorded step by step doesn't click
    float plv = p.level;
    {
      const Track& vt = g_trk[8 + v.slot / 128];
      if (vt.lock_on[T_PAD_LEVEL]) {
        const float e = vt.lock[T_PAD_LEVEL];
        const int ps = (int)floorf(e);
        if (ps == v.slot % 128) plv = std::max(0.0f, std::min(1.5f, (e - ps) * (1.5f / 0.999f)));
      }
    }
    v.lvs = v.lvs < 0 ? plv : v.lvs + (plv - v.lvs) * 0.2f;
    float lv = v.lvs * p.trim * v.vel;
    // 0.9.55: a trimmed start (mid-wave, usually) fades in over 1.5 ms (0.5 before)
    float A = std::max(p.in > 0.0005f ? 0.0015f : 0.0005f, p.a) * kSR, D = p.d * kSR;
    for (size_t n = 0; n < kBlock; ++n) {
      if (v.pos >= span - 1) {
        if ((v.mode == 2 || v.mode == 3) && v.held && v.rel == 0) {
          v.pos = v.pos - (span - 1) + xf;
          if (v.s0 != n0 || v.s1 != n1) {  // the loop comes round: the new trim from here
            v.s0 = s0 = n0; v.s1 = s1 = n1;
            span = s1 - s0;
            xf = std::min(240.0, span / 8);
            v.pos = std::min(v.pos, std::max(0.0, span - 2));
          }
        }
        else { v.on = false; break; }
      }
      if (v.rel == 0 && v.mode == 0 && p.r > 0.006f && (span - v.pos) / rate <= p.r * kSR) PadRelease(v, p.r);
      if (v.rel == 0 && v.pe > 0 && v.pos >= v.pe - 0.003 * kSR * rate) PadRelease(v, 0.003f);  // 0.15.6: gone by the slice's end
      if (v.rel > 0) { v.env -= v.rel; if (v.env <= 0) { v.on = false; break; } }
      else {
        float tt = (float)v.t;
        v.env = tt < A ? tt / A : (tt < A + D ? 1.0f - (1.0f - p.s) * (tt - A) / std::max(1.0f, D) : p.s);
      }
      ++v.t;
      float sl, sr;
      at(v.pos, &sl, &sr);
      const bool looping = (v.mode == 2 || v.mode == 3) && v.held && v.rel == 0;
      if (looping && xf >= 8 && v.pos > span - 1 - xf) {  // the seam: fade the start in under the end
        const double u = (v.pos - (span - 1 - xf)) / xf;
        float bl, br;
        at(v.pos - (span - 1 - xf), &bl, &br);
        const float ga = (float)sqrt(1 - u), gb = (float)sqrt(u);
        sl = sl * ga + bl * gb;
        sr = sr * ga + br * gb;
      }
      float tail = (float)std::min(1.0, (span - v.pos) / (0.003 * kSR));
      float g = v.env * lv * (v.mode >= 2 ? 1.0f : tail);
      l[n] += sl * g * pl;
      r[n] += sr * g * pr;
      v.pos += rate;
    }
    if (v.on && v.slot == watch && v.age >= wage && span > 1) {  // 0.13.1
      wage = v.age;
      const float f = (float)std::max(0.0, std::min(1.0, v.pos / span));
      wpos = f;  // 0.15.4: progress, as the UI's clock; TRIM turns it round for REVERSE (it was turned twice)
    }
  }
  if (watch >= 0) g_ppos.store(wpos, std::memory_order_relaxed);
}

// SAMPLE IN: the mix, frame by frame (audio thread)
static void InRawArm();                  // audioin.h (0.9.34)
static void InRawSave(const char* path);  // audioin.h (0.9.34)

static inline void PadRecWrite(float l, float r) {
  if (!g_prec_on.load(std::memory_order_relaxed)) return;
  const int wait = g_prec_wait.load(std::memory_order_relaxed);
  if (wait == 2 && g_bar_edge) {  // 0.16.2 BAR: from the frame the next bar starts (sampler.h)
    g_prec_wait.store(0, std::memory_order_relaxed);
  } else if (wait == 2 && g_bar_playing) {
    return;  // the bar line is coming
  } else if (wait) {  // HIT; 0.16.5: BAR with the sequencer stopped too (sampling another machine), until PLAY
    const float x = std::max(fabsf(l), fabsf(r));
    g_prec_fast = std::max(x, g_prec_fast * 0.999f);         // ~20 ms fall
    g_prec_slow += (g_prec_fast - g_prec_slow) * 0.00005f;  // ~0.4 s
    g_prec_pre[2 * g_prec_pre_w] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, l)) * 32767.0f);
    g_prec_pre[2 * g_prec_pre_w + 1] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, r)) * 32767.0f);
    g_prec_pre_w = (g_prec_pre_w + 1) % kPreRoll;
    ++g_prec_waited;
    const bool hit = g_prec_waited > kPreRoll && x > 0.02f && g_prec_fast > 2.5f * g_prec_slow + 0.01f;
    if (!hit) return;
    for (int k = 0; k < kPreRoll; ++k) {  // what came just before the hit
      const int j = (g_prec_pre_w + k) % kPreRoll;
      g_prec[2 * k] = g_prec_pre[2 * j];
      g_prec[2 * k + 1] = g_prec_pre[2 * j + 1];
    }
    g_prec_n.store(kPreRoll, std::memory_order_release);
    g_prec_wait.store(0, std::memory_order_relaxed);
    return;
  }
  long n = g_prec_n.load(std::memory_order_relaxed);
  if (n >= g_prec_max.load(std::memory_order_relaxed)) return;
  g_prec[2 * n] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, l)) * 32767.0f);
  g_prec[2 * n + 1] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, r)) * 32767.0f);
  g_prec_n.store(n + 1, std::memory_order_release);
}

static bool PadHandle(const Cmd& c) {
  switch (c.op) {
    case OP_PN:
      PadOn(c.i[0], c.f[0]);
      if (c.f[1] > 0 || c.f[2] > c.f[1])
        for (auto& v : g_pv)
          if (v.on && v.slot == c.i[0] && v.age == g_pv_age) {  // the voice just started
            v.pos = v.p0 = (double)c.f[1] * kSR;
            if (c.f[2] > c.f[1]) v.pe = (double)c.f[2] * kSR, v.mode = 0;  // a slice: once through, to its end
          }
      return true;
    case OP_PSTAMP: {
      const unsigned w = g_stamp_w.load(std::memory_order_relaxed);
      if (w - g_stamp_r.load(std::memory_order_acquire) >= 16) return true;  // nobody reading
      const int slot = c.i[1], lat = g_out_lat.load(std::memory_order_relaxed);
      double secs = -1;
      if (slot < 0) {
        if (g_prec_on.load(std::memory_order_relaxed) && !g_prec_wait.load(std::memory_order_relaxed))
          secs = std::max(0L, g_prec_n.load(std::memory_order_relaxed) - lat) / (double)kSR;
      } else if (slot < kSlots) {
        const PadVoice* nv = nullptr;
        for (const auto& v : g_pv)
          if (v.on && v.slot == slot && !v.keyed && (!nv || v.age > nv->age)) nv = &v;
        if (nv) {
          const PadSet& p = g_pset[slot];
          const double rate = pow(2.0, (p.pitch + p.fine * 0.01) / 12.0);
          // just retriggered: what you hear is still the voice before (from the new start on)
          secs = std::max(nv->p0, nv->pos - lat * rate) / kSR;
        }
      }
      g_stamp[w % 16] = {c.i[0], secs};
      g_stamp_w.store(w + 1, std::memory_order_release);
      return true;
    }
    case OP_PO: PadOff(c.i[0]); return true;
    case OP_PNK: PadOnKey(c.i[0], c.f[0], c.f[1]); return true;
    case OP_PNKO: PadOffKey(c.i[0], c.f[1]); return true;
    case OP_PX:  // STOP: silence, the effects' tails too (0.9.46)
      for (auto& v : g_pv) v.on = false;
      for (auto* u : g_pfu) u->owner = -1;  // PadFxFor resets a unit before it is used again
      for (auto* u : g_tfu) { u->live = false; u->need_reset = true; }
      return true;
  }
  return false;
}

// command thread. -1: not ours · 0: done here · 1: queued for the audio thread
static int PadParse(const char* op, const char* a, Cmd* c) {
  if (!strcmp(op, "PN")) {  // PN <slot> <vel> [<seconds past IN> [<seconds past IN it stops>]] (0.11.4: start inside the sound, RTS retrigger; 0.15.6: stop)
    c->op = OP_PN; c->f[1] = c->f[2] = 0;
    return sscanf(a, "%d %f %f %f", &c->i[0], &c->f[0], &c->f[1], &c->f[2]) >= 2;
  }
  if (!strcmp(op, "PSTAMP")) { c->op = OP_PSTAMP; return sscanf(a, "%d %d", &c->i[0], &c->i[1]) == 2; }  // 0.15.5
  if (!strcmp(op, "PO")) { c->op = OP_PO; return sscanf(a, "%d", &c->i[0]) == 1; }
  if (!strcmp(op, "PNK")) { c->op = OP_PNK; return sscanf(a, "%d %f %f", &c->i[0], &c->f[0], &c->f[1]) == 3; }  // 0.9.49 KEY
  if (!strcmp(op, "PNKO")) { c->op = OP_PNKO; return sscanf(a, "%d %f", &c->i[0], &c->f[1]) == 2; }
  if (!strcmp(op, "PX")) { c->op = OP_PX; return 1; }
  if (!strcmp(op, "PFX")) return PfxParse(a);  // 0.9.46
  if (!strcmp(op, "PSOLO")) {  // 0.9.29: PSOLO <slot> <0|1>
    int s2 = -1, m = 0;
    if (sscanf(a, "%d %d", &s2, &m) == 2 && s2 >= 0 && s2 < kSlots) {
      const bool was = g_psolo[s2].exchange(m != 0);  // 0.11.0: a flag per slot, a count per track
      if (was != (m != 0)) g_psolo_n[s2 / 128].fetch_add(m ? 1 : -1);
    }
    return 0;
  }
  if (!strcmp(op, "PMUTECLR")) {  // 0.11.0: PMUTECLR <sample track 0-7>: its 128 pads unmuted
    int b = -1;
    if (sscanf(a, "%d", &b) == 1 && b >= 0 && b < 8) for (int i = 0; i < 128; ++i) g_pmute[b * 128 + i].store(0);
    return 0;
  }
  if (!strcmp(op, "PSOLOCLR")) {  // 0.11.0: every solo off
    for (int i = 0; i < kSlots; ++i) g_psolo[i].store(0);
    for (auto& n : g_psolo_n) n.store(0);
    return 0;
  }
  if (!strcmp(op, "PWATCH")) { int s2 = -1; sscanf(a, "%d", &s2); g_pwatch.store(s2 >= 0 && s2 < kSlots ? s2 : -1); g_ppos.store(-1.0f); return 0; }  // 0.13.1
  if (!strcmp(op, "PMUTE")) { int s2 = -1, m = 0; if (sscanf(a, "%d %d", &s2, &m) == 2 && s2 >= 0 && s2 < kSlots) g_pmute[s2].store(m != 0); return 0; }
  if (!strcmp(op, "PSET")) {
    int s, mode, rev, grp = 0, vo = 1, ro = 0;
    float in, out, at, dt, su, rt, pi, fi, lv, pn, tr = 1;
    if (sscanf(a, "%d %f %f %f %f %f %f %d %f %f %f %f %d %d %f %d %d", &s, &in, &out, &at, &dt, &su, &rt, &mode, &pi, &fi, &lv, &pn, &rev, &grp, &tr, &vo, &ro) >= 13 && s >= 0 && s < kSlots) {
      PadSet& p = g_pset[s];
      p.in = std::max(0.0f, std::min(0.999f, in)); p.out = std::max(p.in + 0.001f, std::min(1.0f, out));
      p.a = std::max(0.0005f, std::min(4.0f, at * 0.001f)); p.d = std::max(0.0f, std::min(8.0f, dt * 0.001f));
      p.s = std::max(0.0f, std::min(1.0f, su)); p.r = std::max(0.003f, std::min(8.0f, rt * 0.001f));
      p.mode = std::max(0, std::min(3, mode)); p.pitch = std::max(-24.0f, std::min(24.0f, pi)); p.fine = std::max(-100.0f, std::min(100.0f, fi));
      p.level = std::max(0.0f, std::min(2.0f, lv)); p.pan = std::max(0.0f, std::min(1.0f, pn)); p.rev = rev != 0;
      p.group = std::max(0, std::min(8, grp));
      p.trim = std::max(0.0f, std::min(16.0f, tr));
      p.voices = std::max(1, std::min(8, vo));
      p.role = std::max(0, std::min(2, ro));
    }
    return 0;
  }
  if (!strcmp(op, "PLOAD")) {
    PadJob j;
    char path[512];
    if (sscanf(a, "%d %lf %lf %511[^\n]", &j.slot, &j.start, &j.len, path) == 4 && j.slot >= 0 && j.slot < kSlots) {
      j.path = path;
      { std::lock_guard<std::mutex> lk(g_pjob_mu); g_pjobs.push_back(j); }
      g_pjob_cv.notify_one();
    }
    return 0;
  }
  if (!strcmp(op, "PCLR")) { int s; if (sscanf(a, "%d", &s) == 1 && s >= 0 && s < kSlots) PadInstall(s, nullptr, 0); return 0; }
  if (!strcmp(op, "PKEYS")) {  // 0.9.52: PKEYS <track> <slot | -1>: the pad a sample track plays as keys
    int t = -1, sl = -1;
    if (sscanf(a, "%d %d", &t, &sl) == 2 && t >= 0 && t < kTracks) g_keyslot[t].store(sl >= 0 && sl < kSlots ? sl + 1 : 0);
    return 0;
  }
  if (!strcmp(op, "PTRK")) { int t = -1; sscanf(a, "%d", &t); g_pad_track.store(t >= 0 && t < kTracks ? t : -1); return 0; }
  if (!strcmp(op, "PREC")) {
    int s = -1, trig = 0;
    long fr = 0;
    if (sscanf(a, "%d %ld %d", &s, &fr, &trig) >= 1 && s >= 0 && s < kSlots) {
      g_prec_max.store(fr > 0 ? std::min(fr, kPadMaxFrames) : kPadMaxFrames);
      g_prec_fast = g_prec_slow = 0; g_prec_pre_w = 0; g_prec_waited = 0;
      memset(g_prec_pre, 0, sizeof(g_prec_pre));
      g_prec_wait.store(trig == 2 ? 2 : trig ? 1 : 0);  // 0.9.49: PREC slot frames 1: start on the first hit; 0.16.2: 2: on the next bar
      g_prec_slot = s; g_prec_n.store(0); InRawArm(); g_prec_on.store(1);
    }
    return 0;
  }
  if (!strcmp(op, "PRECSTOP")) {
    char path[512] = "";
    sscanf(a, " %511[^\n]", path);
    // 0.9.34: only the first stop counts (the app asked again on every redraw
    // at the 20 s limit, and each ask wrote the file and said PRECDONE again)
    if (!g_prec_on.exchange(0)) return 0;
    usleep(12000);  // the audio thread's last frames
    long n = g_prec_n.load(std::memory_order_acquire);
    if (g_prec_slot < 0 || n < 64) { printf("PRECDONE %d 0 -\n", g_prec_slot); fflush(stdout); return 0; }
    int16_t* d = (int16_t*)malloc(n * 2 * sizeof(int16_t));
    if (d) {
      memcpy(d, g_prec, n * 2 * sizeof(int16_t));
      PadInstall(g_prec_slot, d, n);
    }
    // and to the card, so the kit can find it again. 0.9.48: from a copy, on
    // a thread of its own: 5 minutes is 57 MB, and the command thread (notes,
    // knobs) must not wait for the card. PRECDONE comes once the file is whole.
    const int slot = g_prec_slot;
    std::string ps(path);
    int16_t* w = path[0] ? (int16_t*)malloc(n * 2 * sizeof(int16_t)) : nullptr;
    if (w) memcpy(w, g_prec, n * 2 * sizeof(int16_t));
    InRawSave(path);
    std::thread([w, n, slot, ps] {
      bool ok = false;
      if (w) {
        if (FILE* f = fopen(ps.c_str(), "wb")) {
          MtHeader(f, (uint32_t)n);
          ok = fwrite(w, 2, n * 2, f) == (size_t)(n * 2);
          MtHeader(f, (uint32_t)n);
          ok = (fclose(f) == 0) && ok;
        }
        free(w);
      }
      printf("PRECDONE %d %ld %s\n", slot, n, ok ? ps.c_str() : "-");
      fflush(stdout);
    }).detach();
    return 0;
  }
  return -1;
}

// out thread: how far SAMPLE IN has got
static void PadReport(int tick) {
  for (auto& g : g_gring) if (int16_t* p = g.exchange(nullptr)) free(p);
  if (tick % 25 == 0 && g_prec_on.load()) { printf("PRECLEN %ld %d\n", g_prec_n.load(), g_prec_wait.load()); }
  for (unsigned r = g_stamp_r.load(std::memory_order_relaxed); r != g_stamp_w.load(std::memory_order_acquire); ++r) {  // 0.15.5
    const PadStamp& st = g_stamp[r % 16];
    printf("PSTAMP %d %.5f\n", st.tag, st.secs);
    g_stamp_r.store(r + 1, std::memory_order_release);
  }
}
