// 0.14.7: the tracks' voices over the MPC's cores.
//
// The MPC Sample has four Cortex-A55s at 1.8 GHz; every interrupt lands on cpu0,
// and until now one thread rendered every voice on one core (12 voices took
// 4-5 ms of the 5 ms period). Now each block's voices are cut into jobs, one per
// track that has voices (a track's voices add into its own buffer, so two
// tracks never touch the same memory), and the audio thread and two helpers
// take jobs until none are left. The audio thread sits on cpu1, the helpers on
// cpu2 and cpu3, all at the audio priority; cpu0 keeps the interrupts and the
// screen.
//
// A block is only 12 frames (250 us), 20 to a period, so the hand-off has to
// be quick: between blocks the helpers spin for a while (they are only ever
// apart for the few tens of microseconds of the serial mix), and they sleep on
// a futex once a period is done. A helper that is late finds the jobs gone and
// waits for the next block; the audio thread only waits for jobs that have been
// taken, never for a helper to wake up. Every voice keeps its own random stream
// (SynthVoice::rng), so the sound is the same sample for sample whichever core
// renders it, and the same as with PAR 0 (everything on the audio thread).

#ifdef __linux__
#include <linux/futex.h>
#include <sys/syscall.h>
#endif

static const int kHelpers = 2;
static std::atomic<int> g_par{1};                // PAR 0 / 1 (the engine's own command)
static std::atomic<int> g_par_helpers{0};        // helpers running
static std::atomic<uint32_t> g_par_gen{0};       // a new block's jobs (the helpers' futex word)
static std::atomic<uint64_t> g_par_slot{0};      // gen << 32 | jobs << 16 | next job
static std::atomic<int> g_par_done{0};           // jobs finished this block
static std::atomic<int> g_par_sleepers{0};
static std::atomic<long> g_par_jobs_helped{0};   // jobs the helpers took (stats)
static std::atomic<long> g_par_jobs_total{0};
static int g_par_prio = 45;                      // the audio thread's (kPrioAudio, set by ParStart)
static struct { TrackBlock* tb; float drift_amt, softness; int order[kTracks]; } g_par_job;

static inline long ParNowUs() { timespec t; clock_gettime(CLOCK_MONOTONIC, &t); return t.tv_sec * 1000000L + t.tv_nsec / 1000; }

static inline void ParPause() {
#if defined(__aarch64__)
  asm volatile("yield" ::: "memory");
#endif
}

// take jobs of block gen until there are none
static int ParTake(uint32_t gen) {
  int took = 0;
  uint64_t s = g_par_slot.load(std::memory_order_acquire);
  for (;;) {
    if ((uint32_t)(s >> 32) != gen) break;
    int n = (int)((s >> 16) & 0xffff), next = (int)(s & 0xffff);
    if (next >= n) break;
    if (!g_par_slot.compare_exchange_weak(s, s + 1, std::memory_order_acq_rel, std::memory_order_acquire)) continue;
    RenderTrackVoices(g_par_job.order[next], g_par_job.tb, g_par_job.drift_amt, g_par_job.softness);
    g_par_done.fetch_add(1, std::memory_order_release);
    ++took;
    s = g_par_slot.load(std::memory_order_acquire);
  }
  return took;
}

static void ParWait(uint32_t seen) {
#ifdef __linux__
  g_par_sleepers.fetch_add(1);
  if (g_par_gen.load() == seen)
    syscall(SYS_futex, reinterpret_cast<uint32_t*>(&g_par_gen), FUTEX_WAIT_PRIVATE, seen, nullptr, nullptr, 0);
  g_par_sleepers.fetch_sub(1);
#else
  (void)seen;
  usleep(50);
#endif
}

static void ParWake() {
#ifdef __linux__
  if (g_par_sleepers.load() > 0)
    syscall(SYS_futex, reinterpret_cast<uint32_t*>(&g_par_gen), FUTEX_WAKE_PRIVATE, kHelpers, nullptr, nullptr, 0);
#endif
}

static void ParPin(int cpu) {
#ifdef __linux__
  // musl counts the cores this thread may run on, and a helper starts out with
  // the audio thread's (cpu1 only): count once, from the audio thread's first
  // call, before anything is pinned (0.14.7 counted 1 in the helpers, so they
  // stayed on cpu1 and never took a job)
  static const long cpus = sysconf(_SC_NPROCESSORS_ONLN);
  if (cpus < 4) return;
  cpu_set_t set;
  CPU_ZERO(&set);
  CPU_SET(cpu, &set);
  sched_setaffinity(0, sizeof(set), &set);
#else
  (void)cpu;
#endif
}

static void* ParHelper(void* arg) {
  const int id = (int)(intptr_t)arg;
  sched_param sp; sp.sched_priority = g_par_prio;
  pthread_setschedparam(pthread_self(), SCHED_FIFO, &sp);
  ParPin(2 + id);
  uint32_t seen = g_par_gen.load();
  for (;;) {
    // spin for the next block (300 us: longer than the gap between two blocks
    // of a period), then sleep until the next period wakes us
    long until = ParNowUs() + 300;
    uint32_t g;
    int k = 0;
    while ((g = g_par_gen.load(std::memory_order_acquire)) == seen) {
      ParPause();
      if ((++k & 63) == 0 && ParNowUs() > until) { ParWait(seen); until = ParNowUs() + 300; }
    }
    seen = g;
    if (int n = ParTake(g)) g_par_jobs_helped.fetch_add(n, std::memory_order_relaxed);
  }
  return nullptr;
}

static void ParStart(int prio) {
  if (g_par_helpers.load()) return;
  g_par_prio = prio;
  pthread_attr_t sa;
  pthread_attr_init(&sa);
  pthread_attr_setstacksize(&sa, 8u << 20);
  for (int i = 0; i < kHelpers; ++i) {
    pthread_t th;
    if (pthread_create(&th, &sa, ParHelper, (void*)(intptr_t)i) == 0) {
      pthread_detach(th);
      g_par_helpers.fetch_add(1);
    }
  }
}

// one block's voices: as jobs over the cores, or all here
static void VoicesBlock(TrackBlock* tb, float drift_amt, float softness) {
  int cnt[kTracks] = {0};
  for (auto& v : g_voices)
    if (v.note >= 0 && v.track >= 0 && v.track < kTracks) ++cnt[v.track];
  int n = 0;
  for (int t = 0; t < kTracks; ++t)
    if (cnt[t] > 0 || (tb[t].inst && tb[t].ip.kind == 0)) g_par_job.order[n++] = t;
  if (n < 2 || !g_par.load(std::memory_order_relaxed) || !g_par_helpers.load(std::memory_order_relaxed)) {
    for (int i = 0; i < n; ++i) RenderTrackVoices(g_par_job.order[i], tb, drift_amt, softness);
    return;
  }
  // the busiest tracks first, so the last job to finish is a small one
  std::stable_sort(g_par_job.order, g_par_job.order + n, [&](int a, int b) { return cnt[a] > cnt[b]; });
  g_par_job.tb = tb;
  g_par_job.drift_amt = drift_amt;
  g_par_job.softness = softness;
  g_par_done.store(0, std::memory_order_relaxed);
  const uint32_t gen = g_par_gen.load(std::memory_order_relaxed) + 1;
  g_par_slot.store((uint64_t)gen << 32 | (uint64_t)n << 16, std::memory_order_release);
  g_par_gen.store(gen, std::memory_order_release);
  ParWake();
  ParTake(gen);
  while (g_par_done.load(std::memory_order_acquire) < n) ParPause();
  g_par_jobs_total.fetch_add(n, std::memory_order_relaxed);
}
