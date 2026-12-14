// fmstep-dsp: FM-STEP's sound engine and sequencer process (0.7).
//
//   8 tracks, each with its own sound:  pooled Plaits voices (Mutable
//   Instruments, MIT) -> per-track sub oscillator, drive ladder and wobble
//   -> shared BBD chorus, dub tape delay, Clouds reverb (MIT), space echo,
//   stutter, tape/master chain, DJ filters -> ALSA hw (raw ioctls).
//   A 16-pattern x 8-track x 32-step sequencer runs inside the audio thread,
//   so timing never depends on the UI.
//
// Commands on stdin (one per line; see Parse() for the full list):
//   P name v               global param, or a track param of the UI track
//   T track name v         track param          U track    select UI track
//   N note vel [track]     note on              O note [track]   note off
//   S pat trk step on note vel gate micro       set a step
//   L pat trk step name v  parameter lock       LX pat trk step  clear locks
//   LEN pat len | CLR pat [trk] | PAT p | CHAIN p.. | PLAY | STOP | M trk 0/1
//   R note vel | r note    live-record a note (UI track) | TL name v  record knob
//   A all notes off | C clear echoes | Q quit
// stdout: READY, STATS, POS pat step, REC/RECG/RECL (recorded data), SPEC (visualizer), ERR.
// The club layer (tracks, sub, filter, wobble, delays, tape, sequencer) is
// original FM-STEP code.

#include <fcntl.h>
#include <pthread.h>
#include <sched.h>
#include <sound/asound.h>
#include <poll.h>
#include <sys/ioctl.h>
#include <unistd.h>

#include <algorithm>
#include <atomic>
#include <cerrno>
#include <cmath>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <ctime>

#include "plaits/dsp/voice.h"
#include "clouds/dsp/frame.h"
#include "reverb_f32.h"
#include "usb_resampler.h"
#include "scope.h"  // Clouds reverb with float storage (0.7.2)

using clouds::FloatFrame;

static const float kSR = 48000.0f;
static const int kMaxVoices = 32;  // 0.14.9: was 12; the voices render over three cores
static const int kTracks = 16;  // 0.9.28: 1-8 synths, 9-16 sample tracks (pad banks A-H)
static const int kSynthTracks = 8;
static const int kPatterns = 128;  // 0.9.48: banks A-H
static const int kSteps = 64;
static const int kLocks = 4;
static const size_t kBlock = plaits::kBlockSize;  // 12 frames

// ------------------------------------------------------------------ params

enum TParam {  // per track, lockable per step
  T_ENGINE, T_HARMONICS, T_TIMBRE, T_MORPH, T_DECAY, T_LPG_COLOUR,
  T_ATTACK, T_DECAY2, T_SUSTAIN, T_RELEASE,
  T_SUB_LEVEL, T_SUB_OCT, T_CUTOFF, T_RESONANCE, T_DRIVE,
  T_WOBBLE_DIV, T_WOBBLE_DEPTH, T_DELAY_SEND, T_REVERB_SEND,
  T_LEVEL, T_VOICES, T_PAN,
  T_EQ_LOW, T_EQ_MID, T_EQ_HIGH, T_EQ_MID_FREQ,
  T_EQ_LOW_FREQ, T_EQ_HIGH_FREQ,  // 0.9.13: SHIFT+K1 / SHIFT+K3 on the EQ page
  T_V1, T_V2, T_V3, T_V4, T_O1, T_O2, T_O3, T_O4, T_LFO_SHAPE, T_LFO_TARGET,  // 0.9.40 instruments, LFO
  T_X10, T_X11, T_X12, T_X13, T_X20, T_X21, T_X22, T_X23, T_X30, T_X31, T_X32, T_X33,  // 0.9.41 osc layers 2-4
  T_GAIN, T_COMP, T_COMP_ATK, T_COMP_REL,  // 0.9.41 GAIN + COMP (the start of the track's chain)
  // 0.9.46 sample tracks: the TRACK effects of CHOP (padfx.h): MOD, DELAY, REVERB
  T_TFX_MTYPE, T_TFX_MRATE, T_TFX_MDEPTH, T_TFX_MAMT, T_TFX_DDIV, T_TFX_DFB, T_TFX_DTONE, T_TFX_DAMT,
  T_TFX_RSIZE, T_TFX_RTONE, T_TFX_RAMT,
  T_TFX_FHP, T_TFX_FLP, T_TFX_FRES,  // 0.9.49 FILTER: high pass, low pass, depth
  T_X40, T_X41, T_X42, T_X43, T_X50, T_X51, T_X52, T_X53,  // 0.14.5 osc layers 5-6 (FM's operators 5, 6; WAVY)
  T_UNISON, T_UNI_SPREAD,  // 0.14.9 UNISON: voices per note (1-4), their detune
  T_SPEAKER, T_ROOM_POS,  // 0.15.1 one room (room.h): the track's speaker, where it stands
  T_PAD_LEVEL,  // 0.17.2 a pad's LEVEL ridden with SEQ RECORD: lock only, pad (0-127 in the track) + level / 1.5 * 0.999
  T_COUNT
};
static const char* kTNames[T_COUNT] = {
  "engine", "harmonics", "timbre", "morph", "decay", "lpg_colour",
  "attack", "decay2", "sustain", "release",
  "sub_level", "sub_oct", "cutoff", "resonance", "drive",
  "wobble_div", "wobble_depth", "delay_send", "reverb_send",
  "level", "voices", "pan",
  "eq_low", "eq_mid", "eq_high", "eq_mid_freq",
  "eq_low_freq", "eq_high_freq",
  "v1", "v2", "v3", "v4", "o1", "o2", "o3", "o4", "lfo_shape", "lfo_target",
  "x10", "x11", "x12", "x13", "x20", "x21", "x22", "x23", "x30", "x31", "x32", "x33",
  "gain", "comp", "comp_attack", "comp_release",
  "tfx_mtype", "tfx_mrate", "tfx_mdepth", "tfx_mamt", "tfx_ddiv", "tfx_dfb", "tfx_dtone", "tfx_damt",
  "tfx_rsize", "tfx_rtone", "tfx_ramt",
  "tfx_fhp", "tfx_flp", "tfx_fres",
  "x40", "x41", "x42", "x43", "x50", "x51", "x52", "x53",
  "unison", "uni_spread",
  "speaker", "room_pos",
  "pad_level",
};
static const float kTDefault[T_COUNT] = {
  8, 0.3f, 0.5f, 0.4f, 0.5f, 0.5f,
  0.1f, 0.4f, 0.8f, 0.35f,
  0.0f, 1, 0.75f, 0.2f, 0.2f,
  4, 0.0f, 0.0f, 0.15f,
  0.8f, 4, 0.5f,
  0.5f, 0.5f, 0.5f, 0.5f,
  0.5740f, 0.5283f,  // 150 Hz and 6 kHz, as before
  0.5f, 0.5f, 0.5f, 0.0f, 0.5f, 0.3f, 0.3f, 0.0f, 0, 0,
  0.5f, 0.5f, 0.0f, 0.5f, 0.5f, 0.5f, 0.0f, 0.5f, 0.5f, 0.5f, 0.0f, 0.5f,
  0, 0, 0.3f, 0.3f,
  0, 0.3f, 0.5f, 0, 4, 0.35f, 0.6f, 0,
  0.5f, 0.6f, 0,
  0, 1, 0,  // 0.9.49 FILTER off
  0.5f, 0.5f, 0.0f, 0.5f, 0.5f, 0.5f, 0.0f, 0.5f,
  1, 0.3f,
  0, 0.35f,  // DIRECT, a little way back
  0,  // pad_level: only its locks count
};

enum GParam {  // global
  G_DELAY_DIV, G_DELAY_FEEDBACK, G_DELAY_TONE, G_REVERB_SIZE, G_REVERB_TONE,
  G_TEMPO, G_MASTER, G_THROW, G_FADER_CUTOFF,
  G_DRIFT, G_CHORUS, G_SOFTNESS, G_TAPE_DRIVE, G_TAPE_AGE, G_HISS, G_CRACKLE, G_GLUE,
  G_FX_LP, G_FX_HP, G_FX_PAN, G_FX_VOL, G_FX_STUTTER, G_FX_SPACE,
  G_SWING, G_REC_QUANT, G_FX_SLICER, G_FX_WASH, G_USB_LEVEL,
  G_SEND_A_FX, G_SEND_B_FX, G_SPACE_AMT,  // RACK: what send A / B feed (0.9.26: index/5: dub delay, reverb, space echo, chorus, phaser, crush)
  G_RCH_RATE, G_RCH_DEPTH, G_RPH_RATE, G_RPH_FB, G_RCR_BITS, G_RCR_RATE,  // 0.9.26 rack chorus / phaser / crush
  G_MC_ON, G_MC_THRESH, G_MC_RATIO, G_MC_ATTACK, G_MC_RELEASE, G_MC_MAKEUP, G_LIM_ON, G_LIM_CEIL, G_LIM_RELEASE,  // 0.9.27 master
  G_DELAY_AMT, G_REVERB_AMT, G_WARMTH_AMT, G_TAPE_AMT,  // 0.9.42: how much of each reaches the master (the app starts them at 0)
  G_BUS_LEVEL,  // 0.9.41 MASTER LEVEL: the whole bus, before the comp / limiter (and what SAMPLE IN from MIX takes)
  // 0.9.55: the fader effects' second settings (DATA in the EFFECTS view); the defaults are the sound before
  G_FX_LP_RES, G_FX_HP_RES, G_FX_DLY_REP, G_FX_DLY_DIV, G_FX_RV_SIZE, G_FX_SLICE_RATE, G_FX_STUT_LEN,
  G_ROOM_AMT, G_ROOM_SIZE,  // 0.15.1 one room: how much reaches the mix (0 = none, as before), its size
  G_COUNT
};
static const char* kGNames[G_COUNT] = {
  "delay_div", "delay_feedback", "delay_tone", "reverb_size", "reverb_tone",
  "tempo", "master", "throw", "fader_cutoff",
  "drift", "chorus", "softness", "tape_drive", "tape_age", "hiss", "crackle", "glue",
  "fx_lp", "fx_hp", "fx_pan", "fx_vol", "fx_stutter", "fx_space",
  "swing", "rec_quant", "fx_slicer", "fx_wash", "usb_level",
  "rack_a", "rack_b", "space_amt",
  "rack_chorus_rate", "rack_chorus_depth", "rack_phaser_rate", "rack_phaser_fb", "rack_crush_bits", "rack_crush_rate",
  "mc_on", "mc_thresh", "mc_ratio", "mc_attack", "mc_release", "mc_makeup", "lim_on", "lim_ceiling", "lim_release",
  "delay_amt", "reverb_amt", "warmth_amt", "tape_amt",
  "bus_level",
  "fx_lp_res", "fx_hp_res", "fx_dly_rep", "fx_dly_div", "fx_rv_size", "fx_slice_rate", "fx_stut_len",
  "room_amt", "room_size",
};
static const float kGDefault[G_COUNT] = {
  5, 0.45f, 0.5f, 0.5f, 0.5f,
  120, 0.0f, 0, 1.0f,
  0.35f, 0.3f, 0.35f, 0.4f, 0.25f, 0.15f, 0.0f, 0.5f,
  1.0f, 0.0f, 0.5f, 1.0f, 0.0f, 0.0f,
  0.0f, 1.0f, 0.0f, 0.0f, 0.625f,
  0, 0.2f, 0.55f,  // A = dub delay, B = reverb (as before 0.9.25)
  0.35f, 0.6f, 0.3f, 0.5f, 0.4f, 0.4f,
  0, 0.6f, 0.12f, 0.3f, 0.2f, 0.2f, 0, 0.95f, 0.15f,
  1, 1, 1, 1,  // full (as before 0.9.42) unless the app says otherwise
  0.8f,  // 0 dB (-24..+6)
  0, 0, 0.5f, 2, 0, 0, 0,  // resonance as before, repeats x1, dotted 1/8, reverb as set, slicer / stutter by the fader
  0, 0.4f,  // no room
};

static std::atomic<float> g_gp[G_COUNT];
static std::atomic<float> g_tp[kTracks][T_COUNT];
static std::atomic<int> g_ui_track{0};

static void DefaultParams() {
  for (int i = 0; i < G_COUNT; ++i) g_gp[i].store(kGDefault[i]);
  for (int t = 0; t < kTracks; ++t)
    for (int i = 0; i < T_COUNT; ++i) g_tp[t][i].store(kTDefault[i]);
}

static inline float G(GParam p) { return g_gp[p].load(std::memory_order_relaxed); }
static int FindT(const char* n) { for (int i = 0; i < T_COUNT; ++i) if (!strcmp(n, kTNames[i])) return i; return -1; }
static int FindG(const char* n) { for (int i = 0; i < G_COUNT; ++i) if (!strcmp(n, kGNames[i])) return i; return -1; }

// Musical divisions in beats, shortest first.
static const float kDivBeats[] = {0.125f, 1.0f / 6, 0.25f, 1.0f / 3, 0.5f, 0.75f, 2.0f / 3, 1.0f, 1.5f, 2.0f, 4.0f};
static const int kNumDivs = sizeof(kDivBeats) / sizeof(kDivBeats[0]);
static float Bpm() { return std::max(40.0f, std::min(240.0f, G(G_TEMPO))); }
static float DivSeconds(float idx) {
  int i = std::max(0, std::min(kNumDivs - 1, (int)lrintf(idx)));
  return kDivBeats[i] * 60.0f / Bpm();
}

// ------------------------------------------------------------------ queues

enum Op {
  OP_NOTE_ON, OP_NOTE_OFF, OP_ALL_OFF, OP_CLEAR_FX, OP_STEP, OP_LOCK, OP_LOCK_CLEAR,
  OP_LEN, OP_CLR, OP_PAT, OP_CHAIN, OP_PLAY, OP_STOP, OP_MUTE,
  OP_REC_ON, OP_REC_OFF, OP_REC_LOCK, OP_KILL,
  OP_NR_ON, OP_NR_OFF, OP_NR_STOP,  // 0.9.48 NOTE REPEAT
  OP_STEP_EXT,                      // 0.9.49 SX
  OP_SONG_SET, OP_SONG_LEN, OP_SONG_ON,  // 0.9.57 SONG
};
struct Cmd { int op; int i[10]; float f[4]; };

template <typename T, unsigned kSize>
class Ring {  // single producer, single consumer
 public:
  bool Push(const T& c) {
    unsigned h = head_.load(std::memory_order_relaxed);
    unsigned n = (h + 1) % kSize;
    if (n == tail_.load(std::memory_order_acquire)) return false;
    buf_[h] = c;
    head_.store(n, std::memory_order_release);
    return true;
  }
  bool Pop(T* c) {
    unsigned t = tail_.load(std::memory_order_relaxed);
    if (t == head_.load(std::memory_order_acquire)) return false;
    *c = buf_[t];
    tail_.store((t + 1) % kSize, std::memory_order_release);
    return true;
  }
 private:
  T buf_[kSize];
  std::atomic<unsigned> head_{0}, tail_{0};
};
static Ring<Cmd, 1024> g_cmds;

// Replies from the audio thread (recorded data) to the stdout thread.
struct Rep { char kind; int pat, trk, step, a; float x, y; };
static Ring<Rep, 256> g_reps;
static std::atomic<int> g_pos{-1};  // pat*64+step of the playing step, -1 stopped
static std::atomic<int> g_song_pos{-1};  // 0.9.57: section*100 + repeat playing, -1 not in a song
static std::atomic<int> g_song_end{0};   // 0.9.57: the song came to its end (reported once)
static Scope g_scope;               // visualizer tap (mix before MAIN VOLUME)
static std::atomic<bool> g_spec_on{false};  // "SPEC 1": stream band levels
static std::atomic<int> g_spec_track{-1};   // "SPEC 1 t": analyse track t (post EQ, with its sub); -1 = the mix

// ------------------------------------------------------------------ voices

static bool Percussive(int engine) { return engine >= 19 && engine < 24; }  // string, modal, drums (24+: the instruments)

struct Env {
  enum { IDLE, ATTACK, DECAY, SUSTAIN, RELEASE } stage = IDLE;
  float v = 0;
  float Process(float a, float d, float s, float r) {
    switch (stage) {
      case ATTACK: v += 1.0f / (a * kSR / kBlock); if (v >= 1) { v = 1; stage = DECAY; } break;
      case DECAY: v = s + (v - s) * expf(-6.9f / (d * kSR / kBlock)); if (v - s < 1e-4f) { v = s; stage = SUSTAIN; } break;
      case SUSTAIN: v = s; break;
      case RELEASE: v *= expf(-6.9f / (r * kSR / kBlock)); if (v < 1e-5f) { v = 0; stage = IDLE; } break;
      default: break;
    }
    return v;
  }
};

// Gain staging (tuned by measurement with FMSTEP_METER; FMSTEP_TUNE overrides offline).
// 0.7.1: 8 tracks summed overdrove every stage of the 0.6 single-sound
// staging (tape input peaked at 6x, glue -3 dB constant). Now each stage has
// headroom: drums hit the track filter below 1, the mix bus peaks ~0.4, tape
// input ~0.8; tape + glue cost < 1 dB of crest factor (demo 5 measurements).
static float kTrackGain = 0.5f, kPercGain = 1.1f, kBusGain = 0.3f, kTapeK = 2.0f;
static float kGlueThr = -15.0f, kGlueAtk = 0.0007f, kGlueRel = 0.00007f, kGlueBoost = 0.0f, kOutGain = 1.5f;

// Final safety limiter: linear up to 0.7, then a smooth knee towards 1.0.
static inline float SafeClip(float x) {
  float a = fabsf(x);
  if (a <= 0.7f) return x;
  float o = a - 0.7f;
  return copysignf(0.7f + o / (1.0f + o * 3.333f), x);
}

// 0.9.33: the USB copy's limiter. SafeClip squashed everything over -3 dBFS,
// and at a healthy USB LEVEL the mix lived there: the iPhone heard crunch.
// This looks 1 ms ahead, turns the gain down before a peak arrives (ceiling
// -1 dBFS) and lets it back up over ~50 ms: clean, no clipping.
struct UsbLim {
  static const int L = 48;
  float dl[L * 2] = {0};
  float pk[L] = {0};
  int pos = 0;
  float g = 1;
};
static UsbLim g_ulim;
static std::atomic<float> g_usb_gr{1.0f};  // lowest gain since the last STATS line
static inline void UsbLimit(float l, float r, float* ol, float* orr) {
  UsbLim& m = g_ulim;
  const float ceil = 0.891f;  // -1 dBFS
  m.dl[2 * m.pos] = l;
  m.dl[2 * m.pos + 1] = r;
  m.pk[m.pos] = std::max(fabsf(l), fabsf(r));
  m.pos = (m.pos + 1) % UsbLim::L;
  float mx = 0;
  for (int i = 0; i < UsbLim::L; ++i) mx = std::max(mx, m.pk[i]);
  const float target = mx > ceil ? ceil / mx : 1.0f;
  if (target < m.g) m.g += (target - m.g) * 0.25f;  // down within ~16 samples, before the peak leaves the line
  else m.g += (target - m.g) * 0.0004f;             // back up over ~50 ms
  if (m.g < g_usb_gr.load(std::memory_order_relaxed)) g_usb_gr.store(m.g, std::memory_order_relaxed);
  *ol = std::max(-0.999f, std::min(0.999f, m.dl[2 * m.pos] * m.g));
  *orr = std::max(-0.999f, std::min(0.999f, m.dl[2 * m.pos + 1] * m.g));
}

// Per-second meters for offline analysis (FMSTEP_METER).
struct SecMeter { float dly, rvin, tape, out, hf; };
static SecMeter g_sec[120];
static long g_frames = 0;
static inline SecMeter& Sec() { return g_sec[std::min(119L, g_frames / 48000)]; }

static uint32_t g_rng = 0x9E3779B9u;
static inline float Rand01() {  // xorshift32
  g_rng ^= g_rng << 13; g_rng ^= g_rng >> 17; g_rng ^= g_rng << 5;
  return (g_rng >> 8) * (1.0f / 16777216.0f);
}

struct Ladder {  // 4-pole TPT ladder, tanh-saturated feedback; coefficient set per block
  float s[4] = {0, 0, 0, 0};
  float y_prev = 0, G = 0.5f;
  void SetCutoff(float hz) { float g = tanf(3.14159265f * std::min(hz, 0.42f * kSR) / kSR); G = g / (1 + g); }
  float Process(float x, float res, float drive) {
    float k = res * 3.8f;
    float u = tanhf(x * (1 + drive * 4) - k * tanhf(y_prev));
    float y = u;
    for (int i = 0; i < 4; ++i) {
      float v = (y - s[i]) * G;
      float lp = v + s[i];
      s[i] = lp + v;
      y = lp;
    }
    y_prev = y;
    return y * (1 + k * 0.3f) / (1 + drive);  // resonance/drive gain compensation
  }
};

static float NoteHz(float n) { return 440.0f * powf(2.0f, (n - 69.0f) / 12.0f); }
#include "instruments.h"

struct SynthVoice {
  plaits::Voice voice;
  char ram[32768];
  int note = -1;
  int track = 0;
  float vel = 0;
  bool gate = false;
  unsigned age = 0;    // allocation order; also the identity stamp for note-offs
  float drift = 0;     // slow random pitch wander (analog oscillator feel)
  float detune = 0;    // per-note fixed offset, cents
  float lp = 0;        // velocity-tracking tone filter state
  int perc_hold = 0;   // blocks of trigger high for percussive engines
  int low = 0;         // blocks of trigger low before a retrigger (clean edge)
  int tail = 0;        // blocks left before a percussive voice counts as free
  int quiet = 0;       // consecutive near-silent blocks (frees finished drum hits)
  uint32_t rng = 1;    // 0.14.7: the voice's own random stream (the drift), so voices can render on any core
  int uni = 0;         // 0.14.9: which of its note's UNISON voices (0 .. n-1)
  float uni_c = 0;     // its detune in cents
  float uni_g = 1;     // and its share of the level (1 / sqrt n)
  Env env;
  plaits::Voice::Frame frames[plaits::kMaxBlockSize];
  InstVoice iv;          // 0.9.40: the instrument engines' state
  float fbuf[plaits::kMaxBlockSize];

  void Init() {
    stmlib::BufferAllocator alloc(ram, sizeof(ram));
    voice.Init(&alloc);
  }
  bool Free() const { return note < 0 || (env.stage == Env::IDLE && tail <= 0 && !gate); }
};

static SynthVoice g_voices[kMaxVoices];
static unsigned g_age = 0;

static float TimeParam(float n, float lo, float hi) { return lo * powf(hi / lo, std::max(0.0f, std::min(1.0f, n))); }

// ------------------------------------------------------------------ filters


// BBD-style stereo chorus (two modulated short delays in quadrature).
// 0.9.26 RACK send effects: what a send can feed besides delay / reverb /
// space echo. Wet only (the send is the dry).
struct SendFx {
  // chorus: three modulated taps per side
  static const int kLen = 4096;
  float bl[kLen] = {0}, br[kLen] = {0};
  int w = 0;
  float ph = 0, pph = 0;
  // phaser: 6 first-order allpasses per side
  float apl[6] = {0}, apr[6] = {0}, fbl = 0, fbr = 0;
  // crush: sample-and-hold
  float hl = 0, hr = 0, hold = 0, lpl = 0, lpr = 0;
  static float Tap(const float* buf, int w, float d) {
    float pos = w - d;
    while (pos < 0) pos += kLen;
    int i = (int)pos;
    float f = pos - i;
    return buf[i] + (buf[(i + 1) % kLen] - buf[i]) * f;
  }
  static float Allpass(float x, float a, float& z) {  // y = -a x + z; z = x + a y
    float y = -a * x + z;
    z = x + a * y;
    return y;
  }
  void Chorus(float xl, float xr, float rate, float depth, float* l, float* r) {
    bl[w] = xl; br[w] = xr;
    ph += (0.08f + 2.4f * rate * rate) / kSR;
    if (ph >= 1) ph -= 1;
    float base = 0.012f * kSR, dep = (0.0008f + 0.0055f * depth) * kSR;
    float ol = 0, orr = 0;
    for (int k = 0; k < 3; ++k) {
      float p = 6.2831853f * (ph + k / 3.0f);
      ol += Tap(bl, w, base + dep * sinf(p));
      orr += Tap(br, w, base + dep * cosf(p + 0.4f));
    }
    w = (w + 1) % kLen;
    *l = ol * 0.45f; *r = orr * 0.45f;
  }
  void Phaser(float xl, float xr, float rate, float fb, float* l, float* r) {
    pph += (0.04f + 1.6f * rate * rate) / kSR;
    if (pph >= 1) pph -= 1;
    float m1 = 0.5f + 0.5f * sinf(6.2831853f * pph), m2 = 0.5f + 0.5f * cosf(6.2831853f * pph);
    auto coef = [](float m) {  // sweep the notches ~200 Hz .. 3.2 kHz
      float f = 200.0f * powf(16.0f, m);
      float t = tanf(3.14159265f * f / kSR);
      return (1 - t) / (1 + t);
    };
    float a1 = coef(m1), a2 = coef(m2), g = 0.85f * fb;
    float yl = xl + fbl * g, yr = xr + fbr * g;
    for (int k = 0; k < 6; ++k) { yl = Allpass(yl, a1, apl[k]); yr = Allpass(yr, a2, apr[k]); }
    fbl = std::max(-2.0f, std::min(2.0f, yl)); fbr = std::max(-2.0f, std::min(2.0f, yr));
    *l = (xl + yl) * 0.5f; *r = (xr + yr) * 0.5f;
  }
  void Crush(float xl, float xr, float bits, float rate, float* l, float* r) {
    float hz = 22000.0f * powf(1.0f / 22.0f, rate);  // 22 kHz .. 1 kHz
    hold += hz / kSR;
    if (hold >= 1) {
      hold -= 1;
      float q = powf(2.0f, 12.0f - 9.0f * bits);  // 12 .. 3 bits
      hl = roundf(xl * q) / q; hr = roundf(xr * q) / q;
    }
    lpl += (hl - lpl) * 0.6f; lpr += (hr - lpr) * 0.6f;  // take the edge off the aliasing
    *l = lpl; *r = lpr;
  }
  void Process(int fx, float xl, float xr, const float* p, float* l, float* r) {
    if (fx == 3) Chorus(xl, xr, p[0], p[1], l, r);
    else if (fx == 4) Phaser(xl, xr, p[2], p[3], l, r);
    else Crush(xl, xr, p[4], p[5], l, r);
  }
};

struct Chorus {
  static const int kLen = 2048;
  float bl[kLen] = {0}, br[kLen] = {0};
  int w = 0;
  float ph = 0;
  static float Tap(const float* buf, int w, float d) {
    float pos = w - d;
    while (pos < 0) pos += kLen;
    int i = (int)pos;
    float f = pos - i;
    return buf[i] + (buf[(i + 1) % kLen] - buf[i]) * f;
  }
  void Process(float xl, float xr, float amt, float* l, float* r) {
    bl[w] = xl; br[w] = xr;
    ph += 0.55f / kSR;
    if (ph >= 1) ph -= 1;
    float m1 = sinf(6.2831853f * ph), m2 = cosf(6.2831853f * ph);
    float base = 0.0065f * kSR, dep = 0.0022f * kSR;
    float a = Tap(bl, w, base + dep * m1), b = Tap(br, w, base + dep * m2);
    w = (w + 1) % kLen;
    float wet = amt * 0.7f;
    *l = xl * (1 - wet * 0.5f) + a * wet;
    *r = xr * (1 - wet * 0.5f) + b * wet;
  }
};


// ------------------------------------------------------------------ tracks

// RBJ biquad (transposed direct form II), for the per-track 3-band EQ.
struct Biquad {
  float b0 = 1, b1 = 0, b2 = 0, a1 = 0, a2 = 0, z1 = 0, z2 = 0;
  float Run(float x) { float y = b0 * x + z1; z1 = b1 * x - a1 * y + z2; z2 = b2 * x - a2 * y; return y; }
  void Set(int type, float hz, float db, float q) {  // 0 low shelf, 1 peak, 2 high shelf
    float A = powf(10.0f, db / 40.0f), w = 6.2831853f * hz / kSR, c = cosf(w), sn = sinf(w);
    float al = sn / (2 * q), sq = 2 * sqrtf(A) * al, a0;
    if (type == 1) {
      b0 = 1 + al * A; b1 = -2 * c; b2 = 1 - al * A; a0 = 1 + al / A; a1 = -2 * c; a2 = 1 - al / A;
    } else if (type == 0) {
      b0 = A * ((A + 1) - (A - 1) * c + sq); b1 = 2 * A * ((A - 1) - (A + 1) * c); b2 = A * ((A + 1) - (A - 1) * c - sq);
      a0 = (A + 1) + (A - 1) * c + sq; a1 = -2 * ((A - 1) + (A + 1) * c); a2 = (A + 1) + (A - 1) * c - sq;
    } else {
      b0 = A * ((A + 1) + (A - 1) * c + sq); b1 = -2 * A * ((A - 1) + (A + 1) * c); b2 = A * ((A + 1) + (A - 1) * c - sq);
      a0 = (A + 1) - (A - 1) * c + sq; a1 = 2 * ((A - 1) - (A + 1) * c); a2 = (A + 1) - (A - 1) * c - sq;
    }
    b0 /= a0; b1 /= a0; b2 /= a0; a1 /= a0; a2 /= a0;
  }
};

// EQ knob -> gain: centre flat, left half cuts down to -36 dB (DJ-style kill),
// right half boosts up to +18 dB. Mirrored in the UI's dbShow().
static float EqDb(float v) { return v < 0.5f ? (v - 0.5f) * 72.0f : (v - 0.5f) * 36.0f; }

struct Track {
  Biquad eq[3];
  float eq_set[6] = {-1, -1, -1, -1, -1, -1};  // values the EQ coefficients were computed for
  bool eq_on = false;
  Ladder ladder;
  float lfo_phase = 0;
  float lfo01 = 1, lfo_bi = 1, lfo_sh = 0;  // 0.9.40: the LFO this block
  bool retrig = false;
  float cut_smooth = 0.75f;
  float sub_phase = 0, sub_freq = 0, sub_amp = 0, sub_eq = 1;  // sub_eq: low EQ applied to the sub
  int held_low = -1;
  bool muted = false;
  float lock[T_COUNT];
  bool lock_on[T_COUNT];
  float buf[kBlock];
  long skip_k = -1;  // absolute step whose notes were already played live while recording
  int skip_note[8] = {-1, -1, -1, -1, -1, -1, -1, -1};  // 0.13.7: every note played live onto it (was one)
  int skip_n = 0;
  float comp_env = 0, comp_g = 1;  // 0.9.41 GAIN + COMP
};
static Track g_trk[kTracks];

// Effective track parameter: the step's lock if one is active, else the knob value.
static inline float TP(int t, int p) {
  return g_trk[t].lock_on[p] ? g_trk[t].lock[p] : g_tp[t][p].load(std::memory_order_relaxed);
}

static void UpdateHeldLow(int t) {
  int lo = -1;
  for (auto& v : g_voices)
    if (v.track == t && v.gate && v.note >= 0 && (lo < 0 || v.note < lo)) lo = v.note;
  g_trk[t].held_low = lo;
}

// Returns the voice index used (the voice's age is its note-off stamp).
// FLUX part 2: one track can play slices instead of its synth (sampler.h)
static std::atomic<int> g_chop_track{-1};
static std::atomic<int> g_chop_motion{0};
static std::atomic<float> g_chop_drift{0.0f};
static void SliceOn(int i, float vel, float lag_ms, int mode);
static void SliceOff(int i);
// PADS (0.9.27, padsampler.h): one track's notes play pad slots (note n = slot n)
static std::atomic<int> g_pad_track{-1};
static std::atomic<uint8_t> g_pmute[1024];  // 0.9.28 PMUTE: pads muted in the sequence (0.11.0: 128 per sample track)
static std::atomic<uint8_t> g_psolo[1024];   // 0.9.29 PSOLO: soloed pads (0.11.0: a flag per slot)
static std::atomic<int> g_psolo_n[8];        // soloed pads per sample track (any: only those play)
// 0.11.0: a sample track holds 8 banks of 16 pads. Its notes 36-51 are bank A
// (as before), 128 + pad (144-255) the pads of banks B-H, 52-127 the keys.
static inline int NotePad(int note) {
  if (note >= 36 && note < 52) return note - 36;
  if (note >= 128 && note < 256) return note - 128;
  return -1;
}
static inline bool PadSilenced(int t, int pad) {  // muted, or another pad of the track soloed
  if (pad < 0) return false;
  const int s = (t - kSynthTracks) * 128 + pad;
  if (g_pmute[s].load(std::memory_order_relaxed)) return true;
  return g_psolo_n[t - kSynthTracks].load(std::memory_order_relaxed) > 0 && !g_psolo[s].load(std::memory_order_relaxed);
}
static void PadOn(int slot, float vel);
static void PadOff(int slot);

// 0.9.52 KEY: a sample track can play one of its pads up and down the keys.
// Its notes 52-127 are that pad at (note - 64) semitones (PKEYS t slot).
static std::atomic<int> g_keyslot[kTracks];  // the slot + 1 (0: none)
static void PadOnKey(int slot, float vel, float semi);  // padsampler.h
static void PadOffKey(int slot, float semi);
static const int kKeyNote0 = 52, kKeyRoot = 64;
static inline int KeyedCode(int slot, int semi) { return -100000 - slot * 256 - (semi + 64); }

static int VoiceOn(int t, int note, float vel, int k, int uni, float uni_c, bool legato, unsigned age);

static int NoteOn(int t, int note, float vel) {
  if (t >= kSynthTracks && note >= kKeyNote0 && note < 128) {  // 0.11.0: 128 and up are pads of banks B-H
    const int slot = g_keyslot[t].load(std::memory_order_relaxed) - 1;
    if (slot < 0) return -99999;  // (no pad keyed: a harmless pad off later)
    PadOnKey(slot, vel, (float)(note - kKeyRoot));
    return KeyedCode(slot, note - kKeyRoot);
  }
  if (t >= kSynthTracks) {  // a sample track: one of its 128 pads (NotePad)
    const int pad = NotePad(note);
    if (pad < 0) return -99999;
    const int slot = (t - kSynthTracks) * 128 + pad;
    PadOn(slot, vel);
    return -1000 - slot;
  }
  if (t == g_pad_track.load(std::memory_order_relaxed)) { PadOn(note, vel); return -1000 - note; }
  if (t == g_chop_track.load(std::memory_order_relaxed)) {
    SliceOn(note - 36, vel, g_chop_drift.load(std::memory_order_relaxed) * 28.0f * (0.55f + 0.45f * Rand01()),
            g_chop_motion.load(std::memory_order_relaxed));
    return -100 - (note - 36);
  }
  // 0.14.9 UNISON: n voices per note, detuned around it by up to SPREAD x 30
  // cents (the outer ones), sharing one note-off stamp. VOICES counts notes.
  bool legato = false;  // 0.9.40: another note of this track still held (glide, mono legato)
  for (auto& o : g_voices)
    if (o.track == t && o.gate && o.note >= 0) legato = true;
  const int uni = std::max(1, std::min(4, (int)lrintf(TP(t, T_UNISON))));
  const float spread = std::max(0.0f, std::min(1.0f, TP(t, T_UNI_SPREAD))) * 30.0f;
  int lead = -1;
  for (int k = 0; k < uni; ++k) {
    const float c = uni > 1 ? spread * (2.0f * k / (uni - 1) - 1.0f) : 0.0f;
    const int i = VoiceOn(t, note, vel, k, uni, c, legato, lead < 0 ? 0u : g_voices[lead].age);
    if (lead < 0) lead = i;
  }
  return lead;
}

static int VoiceOn(int t, int note, float vel, int k, int uni, float uni_c, bool legato, unsigned age) {
  int limit = std::max(1, std::min(kMaxVoices, (int)lrintf(TP(t, T_VOICES)) * uni));
  int pick = -1, used = 0;
  for (int i = 0; i < kMaxVoices; ++i) {
    SynthVoice& v = g_voices[i];
    if (v.Free() || v.track != t) continue;
    ++used;
    if (v.note == note && v.uni == k && v.age != age) pick = i;  // same note: retrigger that voice
  }
  if (pick < 0 && used >= limit) {  // track at its polyphony: steal its oldest (released first)
    for (int pass = 0; pass < 2 && pick < 0; ++pass)
      for (int i = 0; i < kMaxVoices; ++i) {
        SynthVoice& v = g_voices[i];
        if (v.Free() || v.track != t || (pass == 0 && v.gate) || (age && v.age == age)) continue;
        if (pick < 0 || v.age < g_voices[pick].age) pick = i;
      }
  }
  if (pick < 0) for (int i = 0; i < kMaxVoices; ++i) if (g_voices[i].Free()) { pick = i; break; }
  if (pick < 0)
    for (int pass = 0; pass < 2 && pick < 0; ++pass)
      for (int i = 0; i < kMaxVoices; ++i) {
        if ((pass == 0 && g_voices[i].gate) || (age && g_voices[i].age == age)) continue;
        if (pick < 0 || g_voices[i].age < g_voices[pick].age) pick = i;
      }
  SynthVoice& v = g_voices[pick];
  bool was_busy = !v.Free();
  int old_track = v.track;
  v.low = was_busy ? 1 : 0;
  if (v.track != t) v.lp = 0;
  v.note = note;
  v.track = t;
  v.vel = vel;
  v.gate = true;
  v.age = age ? age : ++g_age;
  v.uni = k;
  v.uni_c = uni_c;
  v.uni_g = 1.0f / sqrtf((float)uni);
  if (!was_busy) v.env.v = 0;
  v.env.stage = Env::ATTACK;
  v.perc_hold = 4;
  v.tail = (int)(4.0f * kSR / kBlock);
  v.quiet = 0;
  v.detune = (Rand01() - 0.5f) * 2.0f;  // scaled by the drift amount at render
  v.rng = (uint32_t)(Rand01() * 16777216.0f) * 2654435761u | 1u;
  g_trk[t].retrig = true;
  {
    int eng = (int)lrintf(TP(t, T_ENGINE));
    if (IsInst(eng)) {
      int kind = eng - kInstBase;
      bool keep = legato && was_busy && (kind == 2 || kind == 5);  // BASS / MONO slide into the note
      InstNoteOn(v.iv, kind, t, note, vel, legato, !keep);
      if (keep) v.env.stage = Env::DECAY;  // THUD / MOD26 (0.14.0): a held note glides in, no new attack
      v.iv.lvl0 = was_busy ? v.env.v : 0.0f;
    }
  }
  UpdateHeldLow(t);
  if (old_track != t) UpdateHeldLow(old_track);
  return pick;
}

static void NoteOff(int t, int note) {
  if (t >= kSynthTracks && note >= kKeyNote0 && note < 128) {  // 0.11.0: 128 and up are pads of banks B-H
    const int slot = g_keyslot[t].load(std::memory_order_relaxed) - 1;
    if (slot >= 0) PadOffKey(slot, (float)(note - kKeyRoot));
    return;
  }
  if (t >= kSynthTracks) { if (const int pad = NotePad(note); pad >= 0) PadOff((t - kSynthTracks) * 128 + pad); return; }
  if (t == g_pad_track.load(std::memory_order_relaxed)) { PadOff(note); return; }
  if (t == g_chop_track.load(std::memory_order_relaxed)) { SliceOff(note - 36); return; }
  for (auto& v : g_voices)
    if (v.track == t && v.note == note && v.gate) { v.gate = false; v.env.stage = Env::RELEASE; }
  UpdateHeldLow(t);
}

static void VoiceOff(int idx, unsigned stamp) {
  if (idx <= -100000) { const int c = -100000 - idx; PadOffKey(c / 256, (float)(c % 256 - 64)); return; }  // 0.9.52 a keyed pad
  if (idx <= -1000) { PadOff(-1000 - idx); return; }  // a sequenced pad ends
  if (idx <= -100) { SliceOff(-100 - idx); return; }  // a sequenced slice ends
  if (idx < 0 || idx >= kMaxVoices) return;
  if (g_voices[idx].age != stamp) return;
  for (auto& v : g_voices)  // 0.14.9: its UNISON voices share the stamp
    if (v.age == stamp && v.gate) { v.gate = false; v.env.stage = Env::RELEASE; }
  UpdateHeldLow(g_voices[idx].track);
}

static void AllOff() {
  for (auto& v : g_voices) if (v.gate) { v.gate = false; v.env.stage = Env::RELEASE; }
  for (int t = 0; t < kTracks; ++t) g_trk[t].held_low = -1;
}

// ------------------------------------------------------------------ sequencer

static const int kExt = 6;  // 0.9.49: more notes on a step (chords, more pads on a sample track)
struct Step {
  bool on = false;
  uint8_t xc = 0, xn[kExt] = {}, xv[kExt] = {};  // extra notes: count, note, velocity (0..255)
  int note = 60;
  float vel = 0.8f, gate = 0.5f, micro = 0;  // gate in steps, micro in steps (-0.45..0.45)
  int lp[kLocks] = {-1, -1, -1, -1};
  float lv[kLocks] = {0, 0, 0, 0};
};
struct Pattern { int len = 16; Step s[kTracks][kSteps]; };
static Pattern* g_pat;  // [kPatterns]

enum { EV_POS, EV_STEP, EV_OFF };
struct Ev { bool used; double t; int kind, track, pat, step, voice; long k; unsigned stamp; };
static const int kMaxEv = 512;
static Ev g_ev[kMaxEv];

struct Seq {
  bool playing = false;
  double pos = 0;   // in 1/16 steps since PLAY
  long next_k = 0;  // next absolute step to schedule
  int enq_pat = 0, enq_step = 0;
  int cur_pat = 0, cur_step = 0;
  long cur_k = 0;
  int sel_pat = 0, queued = -1;
  int chain[16], chain_len = 0, chain_idx = 0;
  // 0.9.57 SONG: sections of (pattern, repeats), played in order; stops at the end
  static const int kSongMax = 64;
  int song_pat[kSongMax], song_reps[kSongMax], song_len = 0;
  bool song_on = false;
  int song_start = 0, song_idx = 0, song_rep = 0, enq_sec = -1;
  long song_end_k = -1;
  struct Held { bool on; int pat, step; double start; } rec[256];  // 0.11.0: sample pads reach 255
};
static Seq g_seq;

static void PushEv(const Ev& e) {
  for (auto& x : g_ev) if (!x.used) { x = e; x.used = true; return; }
}

static float SwingOffset(int step) {
  return (step & 1) ? std::max(0.0f, std::min(1.0f, G(G_SWING))) * 0.42f : 0.0f;  // up to ~71% swing
}

static void Enqueue(long k) {
  int p = g_seq.enq_pat, s = g_seq.enq_step;
  PushEv({true, (double)k, EV_POS, g_seq.enq_sec, p, s, 0, k, 0});  // (track: the song section*100+repeat, 0.9.57)
  for (int t = 0; t < kTracks; ++t) {
    double when = k + SwingOffset(s) + g_pat[p].s[t][s].micro;
    PushEv({true, std::max(when, g_seq.pos), EV_STEP, t, p, s, 0, k, 0});
  }
  if (++g_seq.enq_step >= g_pat[p].len) {
    g_seq.enq_step = 0;
    if (g_seq.queued >= 0) { g_seq.enq_pat = g_seq.queued; g_seq.queued = -1; g_seq.enq_sec = -1; }
    else if (g_seq.song_on && g_seq.song_len > 0) {  // 0.9.57 SONG: the next repeat / section
      if (++g_seq.song_rep >= g_seq.song_reps[g_seq.song_idx]) {
        g_seq.song_rep = 0;
        if (++g_seq.song_idx >= g_seq.song_len) {  // the end: stop when this step is done
          g_seq.song_idx = g_seq.song_len - 1;
          g_seq.song_end_k = k + 1;
        }
      }
      g_seq.enq_pat = g_seq.song_pat[g_seq.song_idx];
      g_seq.enq_sec = g_seq.song_idx * 100 + g_seq.song_rep;
    } else if (g_seq.chain_len > 0) {
      g_seq.chain_idx = (g_seq.chain_idx + 1) % g_seq.chain_len;
      g_seq.enq_pat = g_seq.chain[g_seq.chain_idx];
    }
  }
}

static void ClearLocks(int t) { memset(g_trk[t].lock_on, 0, sizeof(g_trk[t].lock_on)); }

static bool g_trace = false;  // offline: print every trigger (timing tests)

static void FireNote(const Ev& e, int note, float vel) {
  const Step& st = g_pat[e.pat].s[e.track][e.step];
  int v = NoteOn(e.track, note, vel);
  if (g_trace) printf("TRIG t=%.4fs track=%d pat=%d step=%d note=%d\n", g_seq.pos * 15.0 / Bpm(), e.track, e.pat, e.step, note);
  if (v <= -100) {  // a slice (chop track) or a pad: its off is a release
    PushEv({true, e.t + std::max(0.05f, st.gate), EV_OFF, e.track, 0, 0, v, 0, 0});
    return;
  }
  PushEv({true, e.t + std::max(0.05f, st.gate), EV_OFF, e.track, 0, 0, v, 0, g_voices[v].age});
}

static void FireStep(const Ev& e) {
  Track& tr = g_trk[e.track];
  const Step& st = g_pat[e.pat].s[e.track][e.step];
  ClearLocks(e.track);
  for (int i = 0; i < kLocks; ++i)
    if (st.lp[i] >= 0 && st.lp[i] < T_COUNT) { tr.lock[st.lp[i]] = st.lv[i]; tr.lock_on[st.lp[i]] = true; }
  int skip[8], ns = 0;
  if (tr.skip_k == e.k) {
    for (int i = 0; i < tr.skip_n; ++i) skip[ns++] = tr.skip_note[i];
    tr.skip_k = -1;
    tr.skip_n = 0;
  }
  auto skipped = [&](int n) { for (int i = 0; i < ns; ++i) if (skip[i] == n) return true; return false; };
  if (!st.on || tr.muted) return;
  bool first = true;
  if (e.track >= kSynthTracks && PadSilenced(e.track, NotePad(st.note))) first = false;
  if (first && !skipped(st.note)) FireNote(e, st.note, st.vel);
  for (int x = 0; x < st.xc && x < kExt; ++x) {  // 0.9.49: the step's other notes
    const int n = st.xn[x];
    if (e.track >= kSynthTracks && PadSilenced(e.track, NotePad(n))) continue;
    if (!skipped(n)) FireNote(e, n, st.xv[x] / 255.0f);
  }
}

static void SeqStop() {
  if (!g_seq.playing) return;
  g_seq.playing = false;
  for (auto& e : g_ev) {
    if (e.used && e.kind == EV_OFF) VoiceOff(e.voice, e.stamp);
    e.used = false;
  }
  for (int t = 0; t < kTracks; ++t) { ClearLocks(t); g_trk[t].skip_k = -1; g_trk[t].skip_n = 0; }
  for (auto& h : g_seq.rec) h.on = false;
  g_pos.store(-1);
  g_song_pos.store(-1);
  g_seq.song_end_k = -1;
}

static void SeqPlay() {
  SeqStop();
  g_seq.playing = true;
  g_seq.pos = 0;
  g_seq.next_k = 0;
  g_seq.chain_idx = 0;
  g_seq.enq_pat = g_seq.chain_len > 0 ? g_seq.chain[0] : g_seq.sel_pat;
  g_seq.enq_sec = -1;
  g_seq.song_end_k = -1;
  if (g_seq.song_on && g_seq.song_len > 0) {  // 0.9.57: from the section asked for
    g_seq.song_idx = std::max(0, std::min(g_seq.song_len - 1, g_seq.song_start));
    g_seq.song_rep = 0;
    g_seq.enq_pat = g_seq.song_pat[g_seq.song_idx];
    g_seq.enq_sec = g_seq.song_idx * 100;
  }
  g_seq.enq_step = 0;
  g_seq.queued = -1;
  g_seq.cur_pat = g_seq.enq_pat;
  g_seq.cur_step = 0;
  g_seq.cur_k = 0;
}

// Advance by one audio block, firing everything due before its end.
static void SeqBlock() {
  if (!g_seq.playing) return;
  double steps_per_sample = Bpm() * 4.0 / 60.0 / kSR;
  double end = g_seq.pos + steps_per_sample * kBlock;
  while (g_seq.next_k <= end + 1.0 && (g_seq.song_end_k < 0 || g_seq.next_k < g_seq.song_end_k)) Enqueue(g_seq.next_k++);  // schedule one step ahead (0.9.57: not past a song's end)
  for (int kind = EV_OFF; kind >= EV_POS; --kind)  // offs, then steps, then playhead
    for (auto& e : g_ev) {
      if (!e.used || e.kind != kind || e.t >= end) continue;
      e.used = false;
      if (kind == EV_OFF) VoiceOff(e.voice, e.stamp);
      else if (kind == EV_STEP) FireStep(e);
      else { g_seq.cur_pat = e.pat; g_seq.cur_step = e.step; g_seq.cur_k = e.k; g_pos.store(e.pat * 64 + e.step); g_song_pos.store(e.track); }
    }
  g_seq.pos = end;
  if (g_seq.song_end_k >= 0 && g_seq.pos >= (double)g_seq.song_end_k) {  // 0.9.57: the song is over
    SeqStop();
    g_song_end.store(1);
  }
}

static void SetLock(Step& st, int p, float v, int* slot_out) {
  int slot = -1;
  for (int i = 0; i < kLocks; ++i) if (st.lp[i] == p) slot = i;
  if (slot < 0) for (int i = 0; i < kLocks; ++i) if (st.lp[i] < 0) { slot = i; break; }
  if (slot < 0) slot = kLocks - 1;
  st.lp[slot] = p;
  st.lv[slot] = v;
  if (slot_out) *slot_out = slot;
}

#include "recplace.h"  // 0.16.6: RecPlace
static std::atomic<int> g_out_lat{0};  // frames queued after the block being made (0 offline; PSTAMP, RecNoteOn)

// Live recording: put the note on the nearest step (or keep its timing when
// quantise is off). The note itself is played live by the caller, unless
// this returns false (0.13.7): the hit landed just after a step that already
// plays this very note and has just played it, so it is already sounding.
// Playing it again too would be a flam (and a pad re-triggered under itself).
//
// 0.16.6: the note goes where it was played, not where the sequencer is when
// the command arrives: age_ms is how long ago the pad was hit (the app read
// it up to a frame late, 20-80 ms), and the output buffer (g_out_lat) is
// still to be heard, so a hit on the beat you heard came in half a step
// late and rounded to either side ("clumping"). The step one before the
// playing one is a candidate too, for a hit that came in after its step.
static bool RecNoteOn(int t, int note, float vel, double age_ms = 0) {
  if (!g_seq.playing || note < 0 || note > 255) return true;
  int p = g_seq.cur_pat, s = g_seq.cur_step;
  int len = g_pat[p].len;
  const double per_s = Bpm() * 4.0 / 60.0;  // steps a second
  const double back = (std::max(0.0, std::min(250.0, age_ms)) / 1000.0 + g_out_lat.load(std::memory_order_relaxed) / (double)kSR) * per_s;
  const double at = g_seq.pos - back;  // where the hit was, as heard
  const RecSpot spot = RecPlace(at, g_seq.cur_k, s, len, [](int x) { return (double)SwingOffset(x); });
  const int step = spot.step;
  const bool next = spot.ahead;  // still to fire
  double micro = at - spot.t;
  if (G(G_REC_QUANT) > 0.5f) micro = 0;
  micro = std::max(-0.45, std::min(0.45, micro));
  Step& st = g_pat[p].s[t][step];
  bool had = st.on && st.note == note;
  for (int x = 0; st.on && x < st.xc && x < kExt; ++x) if (st.xn[x] == note) had = true;
  bool play = true;
  if (next) {  // already scheduled: don't play it twice (0.13.7: every note hit onto it, not just the last)
    Track& tr = g_trk[t];
    if (tr.skip_k != g_seq.cur_k + 1) { tr.skip_k = g_seq.cur_k + 1; tr.skip_n = 0; }
    bool in = false;
    for (int i = 0; i < tr.skip_n; ++i) if (tr.skip_note[i] == note) in = true;
    if (!in && tr.skip_n < 8) tr.skip_note[tr.skip_n++] = note;
  } else if (had && !g_trk[t].muted) {
    const double secs = (at - spot.t) / per_s;
    if (fabs(secs) < 0.09) play = false;  // the step played it as the pad was hit: it is sounding
  }
  if (g_trace) printf("RECHIT track=%d note=%d step=%d next=%d had=%d play=%d\n", t, note, step, (int)next, (int)had, (int)play);
  g_seq.rec[note] = {true, p, step, g_seq.pos};
  // 0.9.49: a step that already plays another note gets this one too (a
  // chord, or another pad on a sample track) instead of losing what was there
  if (st.on && st.note != note) {
    int have = -1;
    for (int x = 0; x < st.xc; ++x) if (st.xn[x] == note) have = x;
    if (have < 0 && st.xc < kExt) have = st.xc++;
    if (have >= 0) {
      st.xn[have] = (uint8_t)note;
      st.xv[have] = (uint8_t)lrintf(std::max(0.0f, std::min(1.0f, vel)) * 255.0f);
      g_reps.Push({'X', p, t, step, note, vel, 0});
    }
    return play;
  }
  const bool was = st.on;
  st.on = true;
  st.note = note;
  st.vel = vel;
  if (!was) { st.gate = 0.5f; st.micro = (float)micro; st.xc = 0; }
  g_reps.Push({'R', p, t, step, note, vel, was ? st.micro : (float)micro});
  return play;
}

static void RecNoteOff(int t, int note) {
  if (note < 0 || note > 255) return;
  Seq::Held& h = g_seq.rec[note];
  if (!h.on) return;
  h.on = false;
  float gate = std::max(0.1f, std::min(16.0f, (float)(g_seq.pos - h.start)));
  g_pat[h.pat].s[t][h.step].gate = gate;
  g_reps.Push({'G', h.pat, t, h.step, note, gate, 0});
}

static void RecLock(int t, int p, float v) {
  if (!g_seq.playing) { g_tp[t][p].store(v); return; }
  int slot = 0;
  SetLock(g_pat[g_seq.cur_pat].s[t][g_seq.cur_step], p, v, &slot);
  g_trk[t].lock[p] = v;
  g_trk[t].lock_on[p] = true;
  g_reps.Push({'L', g_seq.cur_pat, t, g_seq.cur_step, p, v, (float)slot});
}

// ------------------------------------------------------------------ note repeat
// 0.9.48 NOTE REPEAT: while held, a pad repeats at the picked rate. On the
// sequencer's grid when it plays (and recorded like a played note with
// SEQ RECORD), on its own clock from the first hit when it doesn't.
//   NRR <steps>                rate in 1/16 steps (4 = 1/4, 2/3 = 1/16T ...)
//   NRON <t> <note> <vel> <rec>   a pad goes down (plays now)
//   NROFF <t> <note>           it comes up
//   NRSTOP                     NOTE REPEAT let go: all stop
struct NrHeld { bool on; int t, note; float vel; bool rec; double next, off; bool sounding; };
static NrHeld g_nr[16];
static std::atomic<float> g_nr_rate{1.0f};
static double g_nr_free = 0;  // the clock when the sequencer is stopped, in steps

static void NrFire(NrHeld& h, double now) {
  NoteOn(h.t, h.note, h.vel);
  if (g_trace) printf("NRTRIG step=%.3f track=%d note=%d playing=%d\n", now, h.t, h.note, (int)g_seq.playing);
  if (h.rec && g_seq.playing) RecNoteOn(h.t, h.note, h.vel);
  h.sounding = true;
  h.off = now + std::max(0.08, g_nr_rate.load(std::memory_order_relaxed) * 0.5);
}

static void NrRelease(NrHeld& h) {
  if (!h.sounding) return;
  h.sounding = false;
  NoteOff(h.t, h.note);
  if (h.rec) RecNoteOff(h.t, h.note);
}

static double NrNow() { return g_seq.playing ? g_seq.pos : g_nr_free; }

static void NrOn(int t, int note, float vel, bool rec) {
  if (t < 0 || t >= kTracks) return;
  NrHeld* slot = nullptr;
  for (auto& h : g_nr) if (h.on && h.t == t && h.note == note) slot = &h;
  if (!slot) for (auto& h : g_nr) if (!h.on) { slot = &h; break; }
  if (!slot) return;
  bool any = false;
  for (auto& h : g_nr) any = any || h.on;
  if (!any && !g_seq.playing) g_nr_free = 0;
  NrRelease(*slot);
  const double now = NrNow(), rate = std::max(0.125f, g_nr_rate.load(std::memory_order_relaxed));
  *slot = {true, t, note, vel, rec, 0, 0, false};
  NrFire(*slot, now);
  // the next hits: on the grid while the sequencer plays, else one rate on
  slot->next = g_seq.playing ? (floor(now / rate + 1e-6) + 1) * rate : now + rate;
}

static void NrOff(int t, int note) {
  for (auto& h : g_nr) if (h.on && h.t == t && h.note == note) { NrRelease(h); h.on = false; }
}

static void NrStop() { for (auto& h : g_nr) if (h.on) { NrRelease(h); h.on = false; } }

static void NrBlock() {
  bool any = false;
  for (auto& h : g_nr) any = any || h.on;
  const double end = NrNow() + Bpm() * 4.0 / 60.0 / kSR * kBlock;
  if (!g_seq.playing) g_nr_free = end;
  if (!any) return;
  const double rate = std::max(0.125f, g_nr_rate.load(std::memory_order_relaxed));
  for (auto& h : g_nr) {
    if (!h.on) continue;
    if (h.sounding && h.off < end) NrRelease(h);
    if (h.next < end) {
      NrRelease(h);
      NrFire(h, h.next);
      h.next += rate;
      if (h.next < end) h.next = end;  // fell behind (a stop and play): no burst
    }
  }
}

// ------------------------------------------------------------------ fx
struct OnePole {
  float z = 0;
  float Lp(float x, float hz) { float a = 1 - expf(-2 * 3.14159265f * hz / kSR); z += a * (x - z); return z; }
  float Hp(float x, float hz) { return x - Lp(x, hz); }
};

struct DubDelay {  // stereo ping-pong tape delay, feedback can exceed 100%
  static const int kLen = 96000;  // 2 s
  float l[kLen], r[kLen];
  int w = 0;
  float time_smooth = 0.25f;
  float wow_phase = 0;
  OnePole hp_l, hp_r, lp_l, lp_r;
  void Clear() { memset(l, 0, sizeof(l)); memset(r, 0, sizeof(r)); }
  float Read(const float* b, float delay) {
    float pos = w - delay;
    while (pos < 0) pos += kLen;
    int i = (int)pos;
    float f = pos - i;
    return b[i] + (b[(i + 1) % kLen] - b[i]) * f;
  }
  void Process(float in, float target_s, float fb, float tone, float* out_l, float* out_r) {
    time_smooth += (target_s - time_smooth) * 0.00005f;  // slow glide = tape-speed bend
    wow_phase += 0.45f / kSR;
    if (wow_phase > 1) wow_phase -= 1;
    float d = time_smooth * kSR * (1 + 0.0015f * sinf(6.2831853f * wow_phase));
    d = std::max(16.0f, std::min((float)kLen - 4, d));
    float yl = Read(l, d), yr = Read(r, d);
    float lp_hz = 600 + tone * tone * 9000;
    float fl = lp_l.Lp(hp_l.Hp(yl, 120), lp_hz);
    float fr = lp_r.Lp(hp_r.Hp(yr, 120), lp_hz);
    // ping-pong: input to left, left feeds right, right feeds left
    Sec().dly = std::max(Sec().dly, fabsf(in + fb * fr));
    l[w] = tanhf(in + fb * fr);
    r[w] = tanhf(fb * fl);
    w = (w + 1) % kLen;
    *out_l = yl;
    *out_r = yr;
  }
};

// Antiderivative-antialiased tanh: smooth saturation without digital fizz.
struct AdaaTanh {
  float x1 = 0;
  static float F(float x) { float a = fabsf(x); return a > 15 ? a - 0.6931472f : logf(coshf(x)); }
  float Process(float x) {
    float d = x - x1;
    float y = fabsf(d) < 1e-4f ? tanhf(0.5f * (x + x1)) : (F(x) - F(x1)) / d;
    x1 = x;
    return y;
  }
};

// Tape + mastering character: glue compressor -> pre-emphasis -> asymmetric
// saturation (ADAA) -> de-emphasis -> head bump -> HF loss -> wow & flutter
// -> hiss and crackle. Everything at "0" is (nearly) transparent.
struct Tape {
  float drive = 0.4f, age = 0.3f, hiss = 0.15f, crackle = 0, glue = 0.5f;
  AdaaTanh sat[2];
  OnePole pre[2], de[2], dc[2], hf1[2], hf2[2], hiss_bp[2];
  float bump_lp[2] = {0, 0}, bump_bp[2] = {0, 0};
  float env = 0;
  // wow & flutter delay
  static const int kLen = 1024;
  float wbuf[2][kLen] = {{0}};
  int w = 0;
  float wow_ph = 0, flut_ph = 0, wander = 0;
  float pink[2][3] = {{0}};
  float crk = 0, crk_lp[2] = {0, 0};
  float m_gr = 0, m_gr_sum = 0, m_sat = 0; long m_n = 0;  // meters (offline analysis)
  void Reset() {  // forget the audio inside the tape (hard stop)
    memset(wbuf, 0, sizeof(wbuf));
    for (int ch = 0; ch < 2; ++ch) {
      sat[ch] = AdaaTanh();
      pre[ch].z = de[ch].z = dc[ch].z = hf1[ch].z = hf2[ch].z = hiss_bp[ch].z = 0;
      bump_lp[ch] = bump_bp[ch] = 0;
    }
    env = 0;
  }
  void Set(float d, float a, float h, float c, float g) { drive = d; age = a; hiss = h; crackle = c; glue = g; }
  float Pink(int ch) {  // Paul Kellet's economy pink filter
    float wn = Rand01() * 2 - 1;
    float* b = pink[ch];
    b[0] = 0.99765f * b[0] + wn * 0.0990460f;
    b[1] = 0.96300f * b[1] + wn * 0.2965164f;
    b[2] = 0.57000f * b[2] + wn * 1.0526913f;
    return (b[0] + b[1] + b[2] + wn * 0.1848f) * 0.2f;
  }
  void Process(float* l, float* r) {
    // 1. glue: stereo-linked RMS compressor, ~2:1 above -16 dBFS
    float lvl = 0.5f * (*l * *l + *r * *r);
    float coef = lvl > env ? kGlueAtk : kGlueRel;
    env += coef * (lvl - env);
    float db = 10.0f * log10f(env + 1e-9f);
    float over = db - kGlueThr;
    float gr_db = over > 0 ? -over * 0.5f * glue : 0;
    float gc = powf(10.0f, (gr_db + kGlueBoost * glue) / 20.0f);
    m_gr = std::min(m_gr, gr_db); m_gr_sum += gr_db; ++m_n;
    float io[2] = {*l * gc, *r * gc};
    // wow (slow) + flutter (fast) + random wander, deeper with age
    wow_ph += 0.55f / kSR; if (wow_ph >= 1) wow_ph -= 1;
    flut_ph += 6.8f / kSR; if (flut_ph >= 1) flut_ph -= 1;
    wander = wander * 0.9998f + (Rand01() - 0.5f) * 0.004f;
    float mod_s = age * (0.0009f * sinf(6.2831853f * wow_ph) + 0.00003f * sinf(6.2831853f * flut_ph) + 0.004f * wander);
    float delay = (0.003f + mod_s) * kSR;
    float hf_hz = 20000.0f - age * 13000.0f;
    float k = 1.0f + drive * kTapeK;  // input gain into the tape
    for (int ch = 0; ch < 2; ++ch) {
      float x = io[ch];
      // pre-emphasis (+highs), saturate, de-emphasis: highs compress gently
      float pe = x + 0.25f * pre[ch].Hp(x, 3500);  // gentle pre-emphasis (0.7.2: was 0.6 @ 2.5k, crunched hats)
      float bias = 0.08f * drive;  // asymmetry -> warm even harmonics
      m_sat = std::max(m_sat, fabsf(pe * k + bias));
      Sec().tape = std::max(Sec().tape, fabsf(pe * k + bias));
      float y = sat[ch].Process(pe * k + bias) / k * (1.0f + 0.15f * drive);
      y = dc[ch].Hp(y, 12);
      float lpd = de[ch].Lp(y, 3500);
      y = lpd + (y - lpd) / 1.25f;
      // head bump: +2 dB around 70 Hz (resonant low shelf feel)
      float f = 2.0f * sinf(3.14159265f * 70.0f / kSR);
      bump_lp[ch] += f * bump_bp[ch];
      float hp = y - bump_lp[ch] - 0.7f * bump_bp[ch];
      bump_bp[ch] += f * hp;
      y += 0.26f * bump_bp[ch];
      // HF loss with age
      y = hf2[ch].Lp(hf1[ch].Lp(y, hf_hz), hf_hz * 1.3f);
      // wow & flutter
      wbuf[ch][w] = y;
      float pos = w - delay;
      while (pos < 0) pos += kLen;
      int i = (int)pos;
      float fr = pos - i;
      y = wbuf[ch][i] + (wbuf[ch][(i + 1) % kLen] - wbuf[ch][i]) * fr;
      // hiss: shaped pink noise around 1-8 kHz, about -66 dBFS at 0.5
      float hn = hiss_bp[ch].Hp(Pink(ch), 400) * hiss * hiss * 0.004f;
      y += hn;
      io[ch] = y;
    }
    w = (w + 1) % kLen;
    // crackle: sparse dust clicks, random stereo position
    if (crackle > 0 && Rand01() < crackle * crackle * 6.0f / kSR) crk = (Rand01() * 0.5f + 0.5f) * 0.035f * (Rand01() < 0.5f ? -1 : 1);
    float pan = Rand01();
    crk_lp[0] += 0.5f * (crk * pan - crk_lp[0]);
    crk_lp[1] += 0.5f * (crk * (1 - pan) - crk_lp[1]);
    crk *= 0.6f;
    float makeup = (1.0f + 0.7f * glue + 0.4f * drive) * kOutGain;  // keep loudness equal so warmth is a fair A/B
    *l = io[0] * makeup + crk_lp[0];
    *r = io[1] * makeup + crk_lp[1];
  }
};

// ---- performance fader effects (original FM-STEP code) --------------------

// Zero-delay-feedback state-variable filter (Simper), per channel.
struct Svf {
  float ic1 = 0, ic2 = 0;
  static float G(float hz) { return tanf(3.14159265f * std::min(hz, 0.45f * kSR) / kSR); }
  void Run(float x, float g, float q, float* lp, float* hp) {
    float k = 1.0f / q;
    float a1 = 1 / (1 + g * (g + k)), a2 = g * a1, a3 = g * a2;
    float v3 = x - ic2;
    float v1 = a1 * ic1 + a2 * v3;
    float v2 = ic2 + a2 * ic1 + a3 * v3;
    ic1 = 2 * v1 - ic1;
    ic2 = 2 * v2 - ic2;
    *lp = v2;
    *hp = x - k * v1 - v2;
  }
};

// SmoothEq3 (0.9.54): the 3-band EQ (low shelf, mid bell, high shelf) as
// trapezoidal state-variable filters (Simper), the form that stays clean
// while its settings move. Gains and frequencies glide to the knob (a few
// ms) instead of jumping per block, and the EQ keeps running until it has
// glided back to flat, so turning it on, off or through the centre never
// clicks. (The biquads before tore on full-range audio while a knob turned.)
struct SmoothEq3 {
  struct Band {
    float ic1 = 0, ic2 = 0;
    float g = 0, k = 1, m0 = 1, m1 = 0, m2 = 0;
    float Run(float v0) {
      const float a1 = 1 / (1 + g * (g + k)), a2 = g * a1, a3 = g * a2;
      const float v3 = v0 - ic2;
      const float v1 = a1 * ic1 + a2 * v3;
      const float v2 = ic2 + a2 * ic1 + a3 * v3;
      ic1 = 2 * v1 - ic1;
      ic2 = 2 * v2 - ic2;
      return m0 * v0 + m1 * v1 + m2 * v2;
    }
  };
  Band l[3], r[3];
  float db[3] = {0, 0, 0}, lhz[3] = {0, 0, 0};  // current (gliding) gain and log2 frequency
  float tdb[3] = {0, 0, 0}, tlhz[3] = {0, 0, 0};
  bool primed = false, running = false, settled = false;
  bool guard = false;  // 0.9.56: the headroom guard only where the signal goes straight to a file (SAMPLE IN)
  // v: the 0..1 knobs: low, mid, high gains, then low, mid, high frequencies
  void Target(const float* gains, float lowf, float midf, float highf) {
    for (int b = 0; b < 3; ++b) tdb[b] = EqDb(gains[b]);
    tlhz[0] = log2f(40.0f * powf(10.0f, lowf));
    tlhz[1] = log2f(200.0f * powf(25.0f, midf));
    tlhz[2] = log2f(2000.0f * powf(8.0f, highf));
    if (!primed) { for (int b = 0; b < 3; ++b) { lhz[b] = tlhz[b]; db[b] = tdb[b]; } primed = true; }  // 0.9.56: a new owner starts at the setting
    settled = false;
  }
  bool Boosting() const { for (int b = 0; b < 3; ++b) if (db[b] > 0.5f) return true; return false; }
  // the guard after a boost: untouched up to 0.7 (-3 dB), then a soft knee to
  // 1.0 instead of the hard edge at full scale further down the chain
  static inline float Guard(float x) {
    const float a = fabsf(x);
    if (a <= 0.7f) return x;
    const float u = std::min(3.0f, (a - 0.7f) / 0.3f);
    const float y = 0.7f + 0.3f * (u * (27.0f + u * u) / (27.0f + 9.0f * u * u));
    return x < 0 ? -y : y;
  }
  bool Flat() const {
    for (int b = 0; b < 3; ++b) if (fabsf(db[b]) > 0.01f || fabsf(tdb[b]) > 0.01f) return false;
    return true;
  }
  void Rest() { for (int b = 0; b < 3; ++b) { l[b].ic1 = l[b].ic2 = r[b].ic1 = r[b].ic2 = 0; db[b] = 0; } running = settled = false; }
  void Reset() { Rest(); primed = false; }  // a new owner (pad FX unit)
  static void Coefs(Band& o, int type, float hz, float gdb) {
    const float A = powf(10.0f, gdb / 40.0f);
    const float t = tanf(3.14159265f * std::min(hz, 0.45f * kSR) / kSR);
    if (type == 1) {  // bell, Q 0.9 (wider as it cuts deep, so a kill stays smooth)
      o.g = t; o.k = 1.0f / (0.9f * A); o.m0 = 1; o.m1 = o.k * (A * A - 1); o.m2 = 0;
    } else if (type == 0) {  // low shelf, Q 0.707
      o.g = t / sqrtf(A); o.k = 1.41421356f; o.m0 = 1; o.m1 = o.k * (A - 1); o.m2 = A * A - 1;
    } else {  // high shelf
      o.g = t * sqrtf(A); o.k = 1.41421356f; o.m0 = A * A; o.m1 = o.k * (1 - A) * A; o.m2 = 1 - A * A;
    }
  }
  // one block (n frames, in place); false when flat and resting (nothing done)
  bool Process(float* L, float* R, int n) {
    if (Flat()) {
      if (running) Rest();
      return false;
    }
    if (!running) { for (int b = 0; b < 3; ++b) { l[b].ic1 = l[b].ic2 = r[b].ic1 = r[b].ic2 = 0; } running = true; settled = false; }
    // glide (~3 ms); once there, the coefficients stay as they are
    const float a = n >= 12 ? 1.0f - expf(-(float)n / (0.003f * kSR)) : 0.0069f * n;
    bool done = true;
    for (int b = 0; b < 3 && !settled; ++b) {
      db[b] += (tdb[b] - db[b]) * a;
      lhz[b] += (tlhz[b] - lhz[b]) * a;
      if (fabsf(tdb[b] - db[b]) < 0.005f) db[b] = tdb[b];
      if (fabsf(tlhz[b] - lhz[b]) < 0.0005f) lhz[b] = tlhz[b];
      if (db[b] != tdb[b] || lhz[b] != tlhz[b]) done = false;
      const float hz = exp2f(lhz[b]);
      Coefs(l[b], b, hz, db[b]);
      r[b].g = l[b].g; r[b].k = l[b].k; r[b].m0 = l[b].m0; r[b].m1 = l[b].m1; r[b].m2 = l[b].m2;
    }
    if (!settled && done) settled = true;
    if (guard && Boosting()) {
      for (int i = 0; i < n; ++i) {
        L[i] = Guard(l[2].Run(l[1].Run(l[0].Run(L[i]))));
        R[i] = Guard(r[2].Run(r[1].Run(r[0].Run(R[i]))));
      }
    } else {
      for (int i = 0; i < n; ++i) {
        L[i] = l[2].Run(l[1].Run(l[0].Run(L[i])));
        R[i] = r[2].Run(r[1].Run(r[0].Run(R[i])));
      }
    }
    return true;
  }
};

// Space echo: three tape heads (1:2:3 like a classic spring/tape echo unit),
// saturating feedback through a band-passed, wobbling tape loop, plus a
// small spring-style diffuser. The fader sets send and feedback together:
// all the way up runs away into self-oscillation.
struct SpaceEcho {
  static const int kLen = 144000;  // 3 s
  float buf[kLen];
  int w = 0;
  float wob = 0, wander = 0;
  OnePole hp, lp;
  float ap[4][512];
  int apw[4] = {0, 0, 0, 0};
  float fb_state = 0;
  void Clear() { memset(buf, 0, sizeof(buf)); memset(ap, 0, sizeof(ap)); }
  float Head(float d) {
    float pos = w - d;
    while (pos < 0) pos += kLen;
    int i = (int)pos;
    float f = pos - i;
    return buf[i] + (buf[(i + 1) % kLen] - buf[i]) * f;
  }
  float Diffuse(float x) {
    static const int len[4] = {142, 211, 331, 467};
    for (int k = 0; k < 4; ++k) {
      int r = (apw[k] - len[k] + 512) % 512;
      float d = ap[k][r];
      float v = x + 0.6f * d;
      ap[k][apw[k]] = v;
      apw[k] = (apw[k] + 1) % 512;
      x = d - 0.6f * v;
    }
    return x;
  }
  bool idle = true;
  float fade = 0;  // 0.9.49: comes back in over ~10 ms
  float tail = 0;  // 0.9.52: how loud the echoes still are
  void Process(float in, float amount, float beat_s, float* l, float* r) {
    // 0.9.52: rest only once the echoes have died away (it popped on the
    // way out: the last repeats were cut off mid-swing)
    if (amount < 0.002f && fb_state < 1e-5f && tail < 1e-4f) {
      buf[w] = 0; w = (w + 1) % kLen; *l = *r = 0;
      if (!idle) { idle = true; fade = 0; }
      return;
    }
    if (idle) {  // 0.9.49: it popped when first moved: the filters and the spring kept the last tail's state
      idle = false;
      hp.z = lp.z = 0;
      memset(ap, 0, sizeof(ap));
      fb_state = 0;
    }
    if (fade < 1) fade = std::min(1.0f, fade + 1.0f / 480.0f);
    wob += 0.7f / kSR; if (wob >= 1) wob -= 1;
    wander = wander * 0.9997f + (Rand01() - 0.5f) * 0.003f;
    float base = 0.375f * beat_s * kSR * (1 + 0.002f * sinf(6.2831853f * wob) + 0.01f * wander);  // dotted 1/16
    base = std::min(base, kLen / 3.2f);
    float h1 = Head(base), h2 = Head(2 * base), h3 = Head(3 * base);
    float send = powf(amount, 0.7f);
    float fb = amount * 1.08f;
    float loop = lp.Lp(hp.Hp(0.45f * h2 + 0.55f * h3, 180), 3200);
    fb_state = fabsf(loop);
    buf[w] = tanhf(in * send * 1.4f + fb * loop);
    w = (w + 1) % kLen;
    float spring = Diffuse(h1 + h2 + h3) * 0.35f;
    *l = (0.8f * h1 + 0.5f * h2 + 0.2f * h3 + spring) * fade;
    *r = (0.2f * h1 + 0.5f * h2 + 0.8f * h3 + spring) * fade;
    tail = std::max(std::max(fabsf(*l), fabsf(*r)), tail * 0.9995f);
  }
};

// Stutter / beat repeat: capture the slice just played and loop it.
// Fader zones pick the slice: 1/4, 1/8, 1/16, 1/32 (higher = faster).
// Stutter / beat repeat: capture the slice just played and loop it.
// Fader zones pick the slice: 1/4, 1/8, 1/16, 1/32 (higher = faster).
// 0.7.3: two loop slots; a new slice fades in while the old one fades out
// (3 ms), and switching off crossfades back to the dry signal, so moving
// the fader through the zones no longer pops.
struct Stutter {
  static const int kHist = 96000;  // 2 s of history
  float hist[2][kHist];
  float loop[2][2][kHist];  // [slot][channel]
  int w = 0, len[2] = {0, 0}, pos[2] = {0, 0}, cur = 0, zone = -1;
  float g[2] = {0, 0};
  float mix = 0;
  void Clear() { memset(hist, 0, sizeof(hist)); }
  void Capture(int slot, int z, float beat_s) {
    float beats = 1.0f / (1 << z);  // 1/4 .. 1/32 note
    int n = std::max(64, std::min(kHist - 1, (int)(beats * beat_s * kSR)));
    for (int i = 0; i < n; ++i) {
      int src = (w - n + i + kHist) % kHist;
      loop[slot][0][i] = hist[0][src];
      loop[slot][1][i] = hist[1][src];
    }
    len[slot] = n;
    pos[slot] = 0;
  }
  void Process(float* l, float* r, float amount, float beat_s, int fixed = 0) {
    hist[0][w] = *l; hist[1][w] = *r;
    w = (w + 1) % kHist;
    int z = amount < 0.06f ? -1 : amount < 0.3f ? 0 : amount < 0.55f ? 1 : amount < 0.8f ? 2 : 3;
    if (fixed > 0 && z >= 0) z = std::min(3, fixed - 1);  // 0.9.55 LENGTH: 1/4 .. 1/32 whatever the fader
    if (z != zone) {
      if (z >= 0) { cur ^= 1; Capture(cur, z, beat_s); }
      zone = z;
    }
    const float step = 1.0f / 144.0f;  // 3 ms slot crossfade
    for (int k = 0; k < 2; ++k) {
      float t = k == cur ? 1.0f : 0.0f;
      g[k] += std::max(-step, std::min(step, t - g[k]));
    }
    float target = zone >= 0 ? 1.0f : 0.0f;
    mix += (target - mix) * 0.004f;
    if (mix < 1e-4f && zone < 0) return;
    float sl = 0, sr = 0;
    for (int k = 0; k < 2; ++k) {
      if (g[k] <= 0 || len[k] <= 0) continue;
      int n = len[k], p = pos[k];
      int fade = std::min(240, n / 4);  // short fades at the loop seam
      float e = g[k];
      if (p < fade) e *= p / (float)fade;
      else if (p > n - fade) e *= (n - p) / (float)fade;
      sl += loop[k][0][p] * e;
      sr += loop[k][1][p] * e;
      pos[k] = (p + 1) % n;
    }
    *l = *l * (1 - mix) + sl * mix;
    *r = *r * (1 - mix) + sr * mix;
  }
};

// Slicer (trance gate) locked to the sequencer grid: the fader sets depth
// first, then speed (1/8, 1/16, 1/32). The gate is smoothed (~1 ms) so it
// chops without clicks.
struct Slicer {
  float g = 1, amt = 0;
  float Gain(double steps, float amount, int fixed = 0) {
    amt += (amount - amt) * 0.002f;
    if (amt < 0.02f && g > 0.999f) { g = 1; return 1; }
    float rate = amt < 0.4f ? 2.0f : amt < 0.75f ? 1.0f : 0.5f;  // steps per slice
    if (fixed > 0) rate = 8.0f / (float)(1 << std::min(4, fixed));  // 0.9.55 RATE: 1/4 1/8 1/16 1/32
    double ph = steps / rate;
    ph -= floor(ph);
    float depth = std::min(1.0f, amt * 3.0f);
    float target = ph < 0.5 ? 1.0f : 1.0f - depth;
    g += (target - g) * 0.03f;
    return g;
  }
};

static Svf g_djf[2], g_djh[2];
static Slicer g_slicer;
static double g_clock = 0;  // 1/16 steps, follows the sequencer while it plays
static float g_wash = 0;
// FaderDelay (0.9.54): the fader's DELAY (was the SPACE ECHO, which stays a
// RACK send): a clean ping-pong at a dotted 1/8 of the tempo. The fader
// sets how much goes in and how long it repeats (feedback 25..75%, never
// running away); the repeats are a little darker and thinner each time.
struct FaderDelay {
  static const int kLen = 96000;  // 2 s
  float bl[kLen], br[kLen];
  int w = 0;
  float tsm = 0, tail = 0;
  float hl = 0, hr = 0, ll = 0, lr = 0;  // feedback filters (one-pole HP 140 Hz, LP 5.5 kHz)
  bool idle = true;
  void Clear() { memset(bl, 0, sizeof(bl)); memset(br, 0, sizeof(br)); tail = 0; idle = true; }
  float Tap(const float* b, float d) const {
    float pos = w - d;
    while (pos < 0) pos += kLen;
    int i = (int)pos;
    float f = pos - i;
    int j = i + 1 >= kLen ? 0 : i + 1;
    return b[i] + (b[j] - b[i]) * f;
  }
  void Process(float in, float amount, float beat_s, float* l, float* r, float rep = 0.5f, float beats = 0.75f) {
    const float target = std::min(beats * beat_s * kSR, (float)kLen - 4);
    if (amount < 0.002f && tail < 1e-4f) {
      bl[w] = br[w] = 0; w = (w + 1) % kLen; *l = *r = 0;
      if (!idle) { idle = true; hl = hr = ll = lr = 0; }
      return;
    }
    if (idle) { idle = false; tsm = target; }
    tsm += (target - tsm) * 0.0002f;  // a tempo change glides
    const float dl = Tap(bl, tsm), dr = Tap(br, tsm);
    static const float ah = 1 - expf(-2 * 3.14159265f * 140.0f / kSR), al = 1 - expf(-2 * 3.14159265f * 5500.0f / kSR);
    hl += ah * (dl - hl); hr += ah * (dr - hr);
    ll += al * ((dl - hl) - ll); lr += al * ((dr - hr) - lr);
    const float fb = std::min(0.92f, (0.25f + 0.5f * std::min(1.0f, amount)) * (0.4f + 1.2f * rep));  // 0.9.55 REPEATS (DATA)
    bl[w] = FaderClip(in * amount + fb * lr);  // ping-pong: in on the left, each side feeds the other
    br[w] = FaderClip(fb * ll);
    w = (w + 1) % kLen;
    tail = std::max(tail * 0.9997f, fabsf(dl) + fabsf(dr));
    *l = dl; *r = dr;
  }
  static float FaderClip(float x) {  // only for safety: transparent at normal levels
    x = std::max(-3.0f, std::min(3.0f, x));
    return x * (27.0f + x * x) / (27.0f + 9.0f * x * x);
  }
};
static FaderDelay* g_fdly;
// 0.9.55 TIME (SHIFT + DATA): 1/16, 1/8, dotted 1/8, 1/4, dotted 1/4, 1/2
static inline float DlyBeats(int i) {
  static const float b[6] = {0.25f, 0.5f, 0.75f, 1.0f, 1.5f, 2.0f};
  return b[std::max(0, std::min(5, i))];
}
static SpaceEcho* g_space;
static Stutter* g_stutter;
static float g_lp_wet = 0;  // 0.15.3: the DJ low pass in (1) or out (0, fully open)
static float g_fx_lp = 1, g_fx_hp = 0, g_fx_pan = 0.5f, g_fx_vol = 1, g_fx_space = 0;

static Chorus* g_chorus;
static SendFx* g_sfx[2];
static Tape* g_tapep = nullptr;
#define g_tape (*g_tapep)
static DubDelay* g_delay;
static clouds::ReverbF32 g_reverb;
static float g_reverb_buf[16384];
static float g_master_smooth = 0;
static float g_bus_s = 1.0f;  // 0.9.41 MASTER LEVEL (smoothed)
static float g_throw_smooth = 0;
static float g_pan_s[kTracks];


static float m_lad[kTracks], m_bus = 0, m_out = 0; static long m_hot = 0, m_tot = 0;

static float* g_usb_dst = nullptr;  // where RenderBlock puts the USB copy (audio thread)
static std::atomic<float> g_usb_peak{0};      // 0.9.30: loudest sample sent to USB since the last report
static std::atomic<float> g_usb_peak_10s{0};  // ... since the last STATS line
static float g_usb_smooth = 0.5f;
static int g_kill = 0;  // 0 run, 1 fading out, 2 silent: clear, 3 fading in
static float g_kill_g = 1;
static void KillAll();

// 0.9.55: a track's LEVEL glides (~4 ms, and sample by sample inside a
// block): set from the fader (VOLUME on a track, the mixer) it stepped every
// block and ripped. Returns the level at the start and end of this block.
static float g_lvl_s[kTracks];
static bool g_lvl_init[kTracks];
static inline void LevelGlide(int t, float target, float* l0, float* l1) {
  if (!g_lvl_init[t]) { g_lvl_init[t] = true; g_lvl_s[t] = target; }
  *l0 = g_lvl_s[t];
  const float d = target - g_lvl_s[t];
  g_lvl_s[t] = fabsf(d) < 1e-6f ? target : g_lvl_s[t] + d * 0.06f;
  *l1 = g_lvl_s[t];
}

#include "sampler.h"  // FLUX part 2: tape, GRAB, slices, scrub
#include "mixtape.h"  // 0.9.22: MIXTAPE recorder, LISTEN, mixer levels
#include "room.h"        // 0.15.1: speakers and the shared room
#include "padsampler.h"  // 0.9.27: every pad its own sound
#include "audioin.h"     // 0.9.31: SAMPLE IN from the rear inputs, the mic, USB-C
#include "inanalyze.h"   // 0.9.47: SAMPLE IN: spectrum, key, tempo

// ---- RACK MASTER (0.9.27): a bus compressor and a limiter at the very end
struct MasterParams { bool mc, lim; float thr, ratio, ca, cr, mk, ceil, lr; };
static float g_mc_env = 0, g_lim_g = 1;
static std::atomic<float> g_mc_gr{1.0f}, g_lim_gr{1.0f};
static MasterParams MasterPrep() {
  MasterParams m;
  m.mc = G(G_MC_ON) > 0.5f;
  m.lim = G(G_LIM_ON) > 0.5f;
  m.thr = -30.0f + 30.0f * G(G_MC_THRESH);                    // dB
  m.ratio = 1.5f + 8.5f * G(G_MC_RATIO);
  m.ca = expf(-1.0f / ((1.0f + 99.0f * G(G_MC_ATTACK)) * 0.001f * kSR));
  m.cr = expf(-1.0f / ((30.0f + 970.0f * G(G_MC_RELEASE)) * 0.001f * kSR));
  m.mk = powf(10.0f, 12.0f * G(G_MC_MAKEUP) / 20.0f);
  m.ceil = powf(10.0f, (-6.0f + 6.0f * G(G_LIM_CEIL)) / 20.0f);
  m.lr = 1.0f / ((10.0f + 490.0f * G(G_LIM_RELEASE)) * 0.001f * kSR);
  return m;
}
static inline void MasterDyn(float* l, float* r, const MasterParams& m) {
  if (m.mc) {
    float pk = std::max(fabsf(*l), fabsf(*r));
    g_mc_env = pk > g_mc_env ? m.ca * g_mc_env + (1 - m.ca) * pk : m.cr * g_mc_env + (1 - m.cr) * pk;
    float db = 20.0f * log10f(std::max(1e-6f, g_mc_env)) - m.thr;
    float red = 0;  // 6 dB soft knee
    if (db > 3) red = db * (1 - 1 / m.ratio);
    else if (db > -3) red = (db + 3) * (db + 3) / 12.0f * (1 - 1 / m.ratio);
    float g = powf(10.0f, -red / 20.0f);
    if (g < g_mc_gr.load(std::memory_order_relaxed)) g_mc_gr.store(g, std::memory_order_relaxed);
    *l *= g * m.mk; *r *= g * m.mk;
  } else g_mc_env = 0;
  if (m.lim) {
    float pk = std::max(fabsf(*l), fabsf(*r));
    float want = pk > m.ceil ? m.ceil / pk : 1.0f;
    if (want < g_lim_g) g_lim_g = want; else g_lim_g = std::min(1.0f, g_lim_g + m.lr);
    if (g_lim_g < g_lim_gr.load(std::memory_order_relaxed)) g_lim_gr.store(g_lim_g, std::memory_order_relaxed);
    *l = std::max(-m.ceil, std::min(m.ceil, *l * g_lim_g));
    *r = std::max(-m.ceil, std::min(m.ceil, *r * g_lim_g));
  } else g_lim_g = 1;
}
static void MasterReport(int tick) {
  if (tick % 25 != 0 || (G(G_MC_ON) < 0.5f && G(G_LIM_ON) < 0.5f)) return;
  printf("MGR %.3f %.3f\n", g_mc_gr.exchange(1.0f), g_lim_gr.exchange(1.0f));
}

// 0.9.41 GAIN + COMP: the start of a track's chain (before the filter): up
// to +24 dB of gain, a compressor that brings its own make-up, and a soft
// ceiling, so a bass can be made loud and stay even. Both at 0: nothing runs.
static void TrackGainComp(int t, Track& tr) {
  const float gain = TP(t, T_GAIN), comp = TP(t, T_COMP);
  if (gain < 0.001f && comp < 0.001f) { tr.comp_env = 0; tr.comp_g = 1; return; }
  const float g_in = powf(10.0f, 24.0f * gain / 20.0f);
  float* b = tr.buf;
  float pk = 0;
  for (size_t n = 0; n < kBlock; ++n) { b[n] *= g_in; pk = std::max(pk, fabsf(b[n])); }
  float target = 1;
  if (comp >= 0.001f) {
    const float atk = 0.0005f * powf(60.0f, TP(t, T_COMP_ATK)), rel = 0.03f * powf(20.0f, TP(t, T_COMP_REL));
    const float bt = (float)kBlock / kSR;
    tr.comp_env += (pk - tr.comp_env) * (1 - expf(-bt / (pk > tr.comp_env ? atk : rel)));
    const float thr_db = -6.0f - 24.0f * comp, ratio = 1.5f + 8.5f * comp;
    const float env_db = 20.0f * log10f(std::max(1e-6f, tr.comp_env));
    const float over = std::max(0.0f, env_db - thr_db);
    const float makeup = -thr_db * (1 - 1 / ratio);  // a peak at 0 dB stays there; everything under it comes up
    target = powf(10.0f, (makeup - over * (1 - 1 / ratio)) / 20.0f);
  }
  const float g0 = tr.comp_g, dg = (target - g0) / kBlock;
  for (size_t n = 0; n < kBlock; ++n) {
    float x = b[n] * (g0 + dg * (n + 1));
    b[n] = fabsf(x) < 0.7f ? x : (x > 0 ? 1 : -1) * (0.7f + 0.3f * tanhf((fabsf(x) - 0.7f) / 0.3f));  // soft ceiling at 1
  }
  tr.comp_g = target;
}

struct TrackBlock { plaits::Patch patch; float a, d, s, r; bool perc; bool inst; InstParams ip; float pitch_c; };

// 0.14.7: one voice's block into its track's buffer. Touches only the voice and
// g_trk[v.track].buf, so the tracks can render on different cores.
static inline float VRand(SynthVoice& v) {  // xorshift32, the voice's own
  v.rng ^= v.rng << 13; v.rng ^= v.rng >> 17; v.rng ^= v.rng << 5;
  return (v.rng >> 8) * (1.0f / 16777216.0f);
}

static void RenderVoice(SynthVoice& v, TrackBlock& b, float drift_amt, float softness) {
  if (b.perc) { if (v.tail > 0) --v.tail; } else v.tail = 0;
  float lvl = v.env.Process(b.a, b.d, b.s, b.r);
  if (v.Free()) return;
  if (b.inst) {  // 0.9.40: the instruments
    v.drift = v.drift * 0.9995f + (VRand(v) - 0.5f) * 0.02f;
    InstParams ip = b.ip;
    ip.pitch_c += drift_amt * (v.detune * 6.0f + v.drift * 25.0f) + v.uni_c;
    InstRender(v.iv, ip, v.note, v.vel, lvl, v.gate, v.fbuf, kBlock);
    if (b.perc && v.iv.done) v.tail = 0;  // 0.14.0 DRUM: its own envelope ran out: the voice can go
    float g = (0.35f + 0.65f * v.vel) * v.uni_g;
    float fc = 20000.0f * powf(0.12f + 0.88f * v.vel * v.vel, softness * 1.6f);
    float ka = 1.0f - expf(-6.2831853f * fc / kSR);
    float* buf = g_trk[v.track].buf;
    for (size_t n = 0; n < kBlock; ++n) {
      float x = v.fbuf[n];
      if (!(x == x)) x = 0;  // never pass a NaN on
      v.lp += ka * (x * g - v.lp);
      buf[n] += v.lp;
    }
    return;
  }
  plaits::Modulations m = {};
  m.trigger_patched = true;
  bool high = b.perc ? v.perc_hold > 0 : v.gate;
  if (v.low > 0) { high = false; --v.low; }
  else if (v.perc_hold > 0) --v.perc_hold;
  m.trigger = high ? 1.0f : 0.0f;
  m.level_patched = !b.perc;
  m.level = lvl;
  v.drift = v.drift * 0.9995f + (VRand(v) - 0.5f) * 0.02f;
  float cents = drift_amt * (v.detune * 6.0f + v.drift * 25.0f) + v.uni_c;
  plaits::Patch patch = b.patch;
  patch.note = (float)v.note + (cents + b.pitch_c) * 0.01f;
  v.voice.Render(patch, m, v.frames, kBlock);
  float g = (b.perc ? kPercGain : 1.0f) * (0.35f + 0.65f * v.vel) * v.uni_g / 32768.0f;
  // softness: harder hits are brighter, soft hits darker (like a real instrument)
  float fc = 20000.0f * powf(0.12f + 0.88f * v.vel * v.vel, softness * 1.6f);
  float ka = 1.0f - expf(-6.2831853f * fc / kSR);
  float* buf = g_trk[v.track].buf;
  int peak = 0;
  for (size_t n = 0; n < kBlock; ++n) {
    v.lp += ka * (v.frames[n].out * g - v.lp);
    buf[n] += v.lp;
    peak = std::max(peak, abs((int)v.frames[n].out));
  }
  // a finished drum hit stops rendering (saves CPU, frees the voice)
  if (b.perc && !v.gate && v.perc_hold == 0) {
    v.quiet = peak < 4 ? v.quiet + 1 : 0;
    if (v.quiet > 200) v.tail = 0;
  }
}

// 0.14.7: a track's voices, then (NERD) its organ effects: one job for a core
static void RenderTrackVoices(int t, TrackBlock* tb, float drift_amt, float softness) {
  for (auto& v : g_voices)
    if (v.note >= 0 && v.track == t) RenderVoice(v, tb[t], drift_amt, softness);
  if (tb[t].inst && tb[t].ip.kind == 0) OrganFxProcess(g_orgfx[t], tb[t].ip, g_trk[t].buf, kBlock);
}

#include "parallel.h"  // 0.14.7: the tracks' voices over the cores

// Render one Plaits block (12 frames) of the full chain into out (stereo).
static void RenderBlock(float* out) {
  float sc_l = 0, sc_r = 0;  // visualizer peaks this block
  const int spec_t = g_spec_track.load(std::memory_order_relaxed);
  float g_scope_tr[kBlock] = {0};  // the analysed track, this block
  SeqBlock();
  NrBlock();  // 0.9.48 NOTE REPEAT
  TrackBlock tb[kTracks];
  for (int t = 0; t < kTracks; ++t) {
    int engine = std::max(0, std::min(kInstBase + kInstCount - 1, (int)lrintf(TP(t, T_ENGINE))));
    tb[t].perc = Percussive(engine) || (IsInst(engine) && InstPerc(engine - kInstBase));  // 0.14.0: DRUM too (no chorus, lives to its end)
    tb[t].inst = IsInst(engine);
    // 0.9.40 LFO (was the WOBBLE, cutoff only, sine): shape, target. Phase
    // and sine as before, so the old sounds stay the same.
    Track& tr = g_trk[t];
    if (tr.retrig) { tr.lfo_phase = 0.25f; tr.retrig = false; }  // start at the top (open)
    {
      float lfo_hz = 1.0f / DivSeconds(TP(t, T_WOBBLE_DIV));
      tr.lfo_phase += lfo_hz * kBlock / kSR;
      // 0.9.41: SHAPE is smooth: 0 sine, .25 triangle, .5 saw, .75 square, 1 S&H, crossfaded
      const float shp = std::max(0.0f, std::min(4.0f, TP(t, T_LFO_SHAPE) * 4.0f));
      const int s0 = std::min(3, (int)shp);
      const float sx = shp - s0;
      if (tr.lfo_phase >= 1) {
        tr.lfo_phase -= 1;
        if (shp > 3.0f) tr.lfo_sh = Rand01() * 2 - 1;  // (only S&H draws: the old sounds' random stream stays the same)
      }
      const float ph = tr.lfo_phase;
      auto lshape = [&](int k) -> float {
        switch (k) {
          case 1: { float q = ph + 0.25f; q -= floorf(q); return 1 - 4 * fabsf(q - 0.5f); }  // triangle, top at the same place as the sine
          case 2: { float q = ph + 0.75f; q -= floorf(q); return 1 - 2 * q; }                // saw down, starts at the top
          case 3: return ph < 0.5f ? 1.0f : -1.0f;                                           // square
          case 4: return tr.lfo_sh;                                                          // sample & hold
        }
        return sinf(6.2831853f * ph);
      };
      float bi = lshape(s0);
      if (sx > 1e-4f) bi += (lshape(s0 + 1) - bi) * sx;
      tr.lfo01 = 0.5f + 0.5f * bi;
      tr.lfo_bi = bi;
    }
    const float ldepth = TP(t, T_WOBBLE_DEPTH);
    const int ltarget = (int)lrintf(TP(t, T_LFO_TARGET));  // 0 CUTOFF, 1 PITCH, 2 VOICE K1, 3 LEVEL, 4 PAN
    tb[t].pitch_c = ltarget == 1 ? ldepth * 200.0f * tr.lfo_bi : 0.0f;
    if (tb[t].inst) {
      InstParams& ip = tb[t].ip;
      ip.kind = engine - kInstBase;
      ip.v[0] = TP(t, T_V1); ip.v[1] = TP(t, T_V2); ip.v[2] = TP(t, T_V3); ip.v[3] = TP(t, T_V4);
      ip.x[0][0] = TP(t, T_O1); ip.x[0][1] = TP(t, T_O2); ip.x[0][2] = TP(t, T_O3); ip.x[0][3] = TP(t, T_O4);
      for (int l = 1; l < 4; ++l) for (int k = 0; k < 4; ++k) ip.x[l][k] = TP(t, T_X10 + (l - 1) * 4 + k);
      for (int l = 4; l < 6; ++l) for (int k = 0; k < 4; ++k) ip.x[l][k] = TP(t, T_X40 + (l - 4) * 4 + k);
      ip.pitch_c = tb[t].pitch_c;
      ip.v1_mod = ltarget == 2 ? ldepth * 0.5f * tr.lfo_bi : 0.0f;
      if (ip.kind == kJune) {  // 0.16.8 JUNE: the track's one LFO, a triangle, 0.3-20 Hz; DELAY fades it in
        float hz = 0.3f * powf(20.0f / 0.3f, Clamp01(ip.x[2][0]));
        float& ph = g_june_ph[t];
        ip.jlfo0 = 1 - 4 * fabsf(ph - 0.5f);
        ph += hz * kBlock / kSR;
        ph -= floorf(ph);
        ip.jlfo1 = 1 - 4 * fabsf(ph - 0.5f);
        float dly = 2.0f * Clamp01(ip.x[2][1]);
        float since = (float)(g_inst_time - g_june_t0[t]);
        ip.jlfo_amp = dly < 0.01f ? 1.0f : std::max(0.0f, std::min(1.0f, (since - 0.5f * dly) / (0.5f * dly)));
      }
    }
    plaits::Patch& p = tb[t].patch;
    p = plaits::Patch();
    p.harmonics = TP(t, T_HARMONICS);
    p.timbre = TP(t, T_TIMBRE);
    if (ltarget == 2) p.timbre = std::max(0.0f, std::min(1.0f, p.timbre + ldepth * 0.5f * tr.lfo_bi));
    p.morph = TP(t, T_MORPH);
    p.engine = std::min(engine, 23);
    p.decay = TP(t, T_DECAY);
    p.lpg_colour = TP(t, T_LPG_COLOUR);
    tb[t].a = TimeParam(TP(t, T_ATTACK), 0.001f, 4.0f);
    tb[t].d = TimeParam(TP(t, T_DECAY2), 0.01f, 6.0f);
    tb[t].s = TP(t, T_SUSTAIN);
    tb[t].r = TimeParam(TP(t, T_RELEASE), 0.01f, 6.0f);
    tb[t].ip.a = tb[t].a; tb[t].ip.d = tb[t].d; tb[t].ip.s = tb[t].s; tb[t].ip.r = tb[t].r;
    memset(g_trk[t].buf, 0, sizeof(g_trk[t].buf));
  }

  const float warmth = G(G_WARMTH_AMT);  // 0.9.42: WARMTH AMOUNT scales drift, softness and chorus
  float drift_amt = warmth >= 0.9999f ? G(G_DRIFT) : G(G_DRIFT) * warmth;
  float softness = warmth >= 0.9999f ? G(G_SOFTNESS) : G(G_SOFTNESS) * warmth;
  // 0.14.7: each track's voices (and NERD's organ effects) as one job; the jobs
  // run on this core and the helpers' (parallel.h), or here alone
  VoicesBlock(tb, drift_amt, softness);
  g_inst_time += (double)kBlock / kSR;

  // shared busses for this block
  float chl[kBlock] = {0}, chr[kBlock] = {0};  // melodic tracks -> chorus
  float pl[kBlock] = {0}, pr[kBlock] = {0};    // drum tracks (no chorus)
  float sub_bus[kBlock] = {0}, dly_in[kBlock] = {0}, sp_in[kBlock] = {0};
  float sbl[kBlock] = {0}, sbr[kBlock] = {0};  // 0.9.25: send B (A stays in dly_in, mono, as before)
  float rml[kBlock] = {0}, rmr[kBlock] = {0};  // 0.15.1: into the room
  const float room_amt = G(G_ROOM_AMT);
  const bool room_on = room_amt > 1e-4f;
  FloatFrame rv[kBlock];
  for (size_t n = 0; n < kBlock; ++n) rv[n].l = rv[n].r = 0;

  float cut_scale = G(G_FADER_CUTOFF);
  float fx_vol_t = G(G_FX_VOL);
  float vol_start = g_fx_vol;
  g_fx_vol += (fx_vol_t - g_fx_vol) * 0.035f;
  float vol2 = g_fx_vol * g_fx_vol;
  (void)vol_start;
  g_throw_smooth += ((G(G_THROW) > 0.5f ? 1.0f : 0.0f) - g_throw_smooth) * 0.035f;
  int ui = g_ui_track.load(std::memory_order_relaxed);

  for (int t = 0; t < kTracks; ++t) {
    Track& tr = g_trk[t];
    // the LFO (computed above, before the voices): CUTOFF / LEVEL / PAN here
    const int ltarget = (int)lrintf(TP(t, T_LFO_TARGET));
    float lfo01 = ltarget == 0 ? tr.lfo01 : 1.0f;
    float depth = TP(t, T_WOBBLE_DEPTH);
    tr.cut_smooth += (TP(t, T_CUTOFF) * cut_scale - tr.cut_smooth) * 0.024f;
    tr.ladder.SetCutoff(25.0f * powf(720.0f, tr.cut_smooth) * powf(2.0f, -depth * 6.0f * (1.0f - lfo01)));
    float res = TP(t, T_RESONANCE), drive = TP(t, T_DRIVE);
    float lv0, lv1;
    if (t < kSynthTracks) LevelGlide(t, TP(t, T_LEVEL), &lv0, &lv1);
    else lv0 = lv1 = TP(t, T_LEVEL);  // (sample tracks glide in PadsMix)
    float level = lv1 * kTrackGain * vol2;
    if (ltarget == 3) level *= 1.0f - depth * (1.0f - tr.lfo01);  // tremolo
    const float level0 = lv0 == lv1 ? level : (lv1 > 0 ? level * lv0 / lv1 : lv0 * kTrackGain * vol2);  // where the block starts
    float dsend = TP(t, T_DELAY_SEND);
    if (t == ui) dsend = std::max(dsend, g_throw_smooth);
    float rsend = TP(t, T_REVERB_SEND);
    // 3-band EQ: low shelf 40-400 Hz, mid peak 200 Hz-5 kHz, high shelf 2-16 kHz
    float ev[6] = {TP(t, T_EQ_LOW), TP(t, T_EQ_MID), TP(t, T_EQ_HIGH), TP(t, T_EQ_MID_FREQ),
                   TP(t, T_EQ_LOW_FREQ), TP(t, T_EQ_HIGH_FREQ)};
    if (memcmp(ev, tr.eq_set, sizeof(ev)) != 0) {
      tr.eq[0].Set(0, 40.0f * powf(10.0f, ev[4]), EqDb(ev[0]), 0.707f);
      tr.eq[1].Set(1, 200.0f * powf(25.0f, ev[3]), EqDb(ev[1]), 0.9f);
      tr.eq[2].Set(2, 2000.0f * powf(8.0f, ev[5]), EqDb(ev[2]), 0.707f);
      bool on = fabsf(ev[0] - 0.5f) > 0.004f || fabsf(ev[1] - 0.5f) > 0.004f || fabsf(ev[2] - 0.5f) > 0.004f;
      if (on && !tr.eq_on) for (auto& q : tr.eq) q.z1 = q.z2 = 0;
      tr.eq_on = on;
      memcpy(tr.eq_set, ev, sizeof(ev));
    }
    {
      float pan_t = TP(t, T_PAN);
      if (ltarget == 4) pan_t = std::max(0.0f, std::min(1.0f, pan_t + depth * 0.5f * tr.lfo_bi));
      g_pan_s[t] += (pan_t - g_pan_s[t]) * 0.05f;
    }
    float gl = 1.4142136f * cosf(g_pan_s[t] * 1.5707963f), gr = 1.4142136f * sinf(g_pan_s[t] * 1.5707963f);

    // sub oscillator follows the track's lowest held note
    float sub_level = TP(t, T_SUB_LEVEL);
    const float sub_lvl = lv1 / 0.8f;  // the default LEVEL (0.8) keeps the old balance
    bool sub = sub_level > 0.001f || tr.sub_amp > 1e-5f;
    int sub_oct = TP(t, T_SUB_OCT) > 1.5f ? 2 : 1;
    float sub_target = tr.held_low >= 0 ? NoteHz((float)tr.held_low - 12.0f * sub_oct) : tr.sub_freq;
    float sub_amp_target = tr.held_low >= 0 ? sub_level : 0.0f;
    // the low EQ band acts on the sub too, so a low kill really kills
    float sub_eq_t = tr.eq_on ? powf(10.0f, EqDb(ev[0]) / 20.0f) : 1.0f;
    const bool scoped = t == spec_t;

    bool silent = true;
    for (size_t n = 0; n < kBlock; ++n) if (tr.buf[n] != 0) { silent = false; break; }
    if (silent && !sub && fabsf(tr.ladder.y_prev) < 1e-6f) continue;
    float* bl = tb[t].perc ? pl : chl;
    float* br = tb[t].perc ? pr : chr;
    float lpk = 0;  // this track's peak this block (mixer dots)
    TrackGainComp(t, tr);
    if (t < kSynthTracks) g_spk[t].Set(std::max(0, std::min(kSpeakers - 1, (int)lrintf(TP(t, T_SPEAKER)))));
    const bool spk = t < kSynthTracks && g_spk[t].type > 0;
    const int jmode = tb[t].inst && tb[t].ip.kind == kJune ? std::max(0, std::min(2, (int)lrintf(Clamp01(TP(t, T_V4)) * 2))) : 0;
    const bool jch = jmode > 0 || g_juchor[t].mix > 1e-4f;
    RoomPlace rpl{0, 1, 1};
    if (room_on) rpl = RoomPlaceFor(t, TP(t, T_ROOM_POS), room_amt);
    for (size_t n = 0; n < kBlock; ++n) {
      const float lvn = level0 == level ? level : level0 + (level - level0) * (float)(n + 1) / kBlock;
      m_lad[t] = std::max(m_lad[t], fabsf(tr.buf[n] * lvn * (1 + drive * 4)));
      float y = tr.ladder.Process(tr.buf[n] * lvn, res, drive);
      if (tr.eq_on) y = tr.eq[2].Run(tr.eq[1].Run(tr.eq[0].Run(y)));
      float wide = 0;
      if (spk) y = g_spk[t].Process(y, &wide);  // 0.15.1 the speaker
      float yl = y, yr = y;
      if (jch) JunoChorusRun(g_juchor[t], y, jmode, &yl, &yr);  // 0.16.8 JUNE's chorus
      lpk = std::max(lpk, fabsf(y) * std::max(gl, gr));
      if (room_on) {  // 0.15.1 where it stands: far is quieter and darker, and more of the room
        rml[n] += yl * gl * (1 - wide) * rpl.send;
        rmr[n] += yr * gr * (1 + wide) * rpl.send;
        float d = y * rpl.direct;
        if (rpl.dark_a < 1) d = g_room_dark[t][0] += rpl.dark_a * (d - g_room_dark[t][0]);
        bl[n] += (d + (yl - y) * rpl.direct) * gl * (1 - wide);
        br[n] += (d + (yr - y) * rpl.direct) * gr * (1 + wide);
      } else {
        bl[n] += yl * gl * (1 - wide);
        br[n] += yr * gr * (1 + wide);
      }
      dly_in[n] += y * dsend;
      sbl[n] += y * rsend * gl;
      sbr[n] += y * rsend * gr;
      sp_in[n] += y;
      if (sub) {
        tr.sub_freq += (sub_target - tr.sub_freq) * 0.002f;
        tr.sub_amp += (sub_amp_target - tr.sub_amp) * (sub_amp_target > tr.sub_amp ? 0.01f : 0.0008f);
        tr.sub_phase += tr.sub_freq / kSR;
        if (tr.sub_phase >= 1) tr.sub_phase -= 1;
        tr.sub_eq += (sub_eq_t - tr.sub_eq) * 0.003f;
        // 0.9.24: the sub follows the track's LEVEL too (it used to ignore the mixer fader)
        float sv = tanhf(1.6f * sinf(6.2831853f * tr.sub_phase)) * 0.8f * tr.sub_amp * vol2 * tr.sub_eq * sub_lvl;
        sub_bus[n] += sv;
        lpk = std::max(lpk, fabsf(sv));
        if (scoped) g_scope_tr[n] += sv;
      }
      if (scoped) g_scope_tr[n] += y;
    }
    LevelPeak(t, lpk * kBusGain);
  }
  // 0.9.28: the pads play through their sample track (level, pan, sends)
  PadRenderTracks(pl, pr, dly_in, sbl, sbr, sp_in, vol2, room_on ? rml : nullptr, rmr, room_amt);

  float dly_s = DivSeconds(G(G_DELAY_DIV));
  float fb = G(G_DELAY_FEEDBACK) * 1.15f;
  float tone = G(G_DELAY_TONE);
  float master_target = G(G_MASTER);
  float chorus_amt = warmth >= 0.9999f ? G(G_CHORUS) : G(G_CHORUS) * warmth;
  const float dly_amt = G(G_DELAY_AMT), rev_amt = G(G_REVERB_AMT), tape_amt = G(G_TAPE_AMT);
  float beat_s = 60.0f / Bpm();
  float fx_lp_t = G(G_FX_LP), fx_hp_t = G(G_FX_HP), fx_pan_t = G(G_FX_PAN);
  float fx_space_t = G(G_FX_SPACE), fx_stutter = G(G_FX_STUTTER), fx_slicer = G(G_FX_SLICER), fx_wash = G(G_FX_WASH);
  const int slice_rate = (int)lrintf(G(G_FX_SLICE_RATE)), stut_len = (int)lrintf(G(G_FX_STUT_LEN));  // 0.9.55
  const float dly_rep = G(G_FX_DLY_REP), dly_beats = DlyBeats((int)lrintf(G(G_FX_DLY_DIV)));
  double sps = Bpm() * 4.0 / 60.0 / kSR;  // steps per sample
  if (g_seq.playing) g_clock = g_seq.pos - sps * kBlock;
  g_fx_pan += (fx_pan_t - g_fx_pan) * 0.035f;
  float pan_l = 1.4142136f * cosf(g_fx_pan * 1.5707963f);
  float pan_r = 1.4142136f * sinf(g_fx_pan * 1.5707963f);

  // RACK routing (0.9.25): send A (the old dub send) and send B (the old
  // reverb send) each feed the effect picked for them.
  const int fxA = std::max(0, std::min(5, (int)lrintf(G(G_SEND_A_FX) * 5))), fxB = std::max(0, std::min(5, (int)lrintf(G(G_SEND_B_FX) * 5)));  // index / 5
  const float rp[6] = {G(G_RCH_RATE), G(G_RCH_DEPTH), G(G_RPH_RATE), G(G_RPH_FB), G(G_RCR_BITS), G(G_RCR_RATE)};
  float xfl[kBlock] = {0}, xfr[kBlock] = {0};  // chorus / phaser / crush returns
  static float s_throw[kBlock] = {0};          // MIXTAPE COMP + FX: last block's dry mix, into send A
  const float senda = g_mt_senda.load(std::memory_order_relaxed);
  if (senda > 0) for (size_t n = 0; n < kBlock; ++n) dly_in[n] += s_throw[n] * senda * 1.4142f;
  const float space_amt = G(G_SPACE_AMT);
  const bool space_sent = fxA == 2 || fxB == 2;
  for (size_t n = 0; n < kBlock; ++n) {
    float al = dly_in[n] * 0.7071f, ar = al;  // send A as stereo
    float din = 0, spn = 0;
    if (fxA == 0) din += dly_in[n]; else if (fxA == 1) { rv[n].l += al; rv[n].r += ar; } else if (fxA == 2) spn += dly_in[n];
    else { float a, b; g_sfx[0]->Process(fxA, al, ar, rp, &a, &b); xfl[n] += a; xfr[n] += b; }
    if (fxB == 0) din += 0.5f * (sbl[n] + sbr[n]); else if (fxB == 1) { rv[n].l += sbl[n]; rv[n].r += sbr[n]; } else if (fxB == 2) spn += 0.5f * (sbl[n] + sbr[n]);
    else { float a, b; g_sfx[1]->Process(fxB, sbl[n], sbr[n], rp, &a, &b); xfl[n] += a; xfr[n] += b; }
    dly_in[n] = din;
    sbl[n] = spn;  // reused: what goes to the space echo by send
  }
  g_room->SetSize(G(G_ROOM_SIZE));
  for (size_t n = 0; n < kBlock; ++n) {
    float cl, cr;
    g_chorus->Process(chl[n], chr[n], chorus_amt, &cl, &cr);  // stereo width, BBD-style
    // performance pan (constant power, unity at centre); sub stays centred
    cl = cl + pl[n] + sub_bus[n];
    cr = cr + pr[n] + sub_bus[n];
    s_throw[n] = 0.5f * (cl + cr);
    float dl, dr;
    g_delay->Process(dly_in[n], dly_s, fb, tone, &dl, &dr);
    if (dly_amt < 0.9999f) { dl *= dly_amt; dr *= dly_amt; }  // 0.9.42 DUB DELAY AMOUNT
    rv[n].l += dl * 0.25f;
    rv[n].r += dr * 0.25f;
    g_wash += (fx_wash - g_wash) * 0.0005f;  // 0.9.54 the fader's REVERB: the whole mix into the reverb
    if (g_wash > 1e-4f) { rv[n].l += cl * g_wash * 0.6f; rv[n].r += cr * g_wash * 0.6f; }
    g_fx_space += (fx_space_t - g_fx_space) * (fx_space_t > g_fx_space ? 0.0006f : 0.003f);  // 0.9.49: in over ~35 ms (it popped)
    float sl = 0, sr = 0;
    if (space_sent || !g_space->idle) {  // the RACK's SPACE ECHO: only what is sent
      g_space->Process(space_sent ? sbl[n] * 2.0f : 0.0f, space_sent ? space_amt : 0.0f, beat_s, &sl, &sr);
    }
    float fdl, fdr;  // 0.9.54: the fader's DELAY throws the whole mix in
    g_fdly->Process(sp_in[n], g_fx_space, beat_s, &fdl, &fdr, dly_rep, dly_beats);
    out[2 * n] = cl + dl + sl + fdl + xfl[n];
    out[2 * n + 1] = cr + dr + sr + fdr + xfr[n];
    if (room_on || !g_room->idle) {  // 0.15.1 the room, everyone in it
      float ra, rb;
      g_room->Process(rml[n], rmr[n], &ra, &rb);
      out[2 * n] += ra * room_amt * 1.2f;
      out[2 * n + 1] += rb * room_amt * 1.2f;
    }
  }
  g_reverb.set_amount(1.0f);
  g_reverb.set_input_gain(0.3f);
  float rtime = 0.5f + 0.48f * G(G_REVERB_SIZE);
  // 0.9.54: the fader's REVERB is the reverb as set; 0.9.55 SIZE (DATA) takes
  // it from there to the old endless WASH as the fader comes up
  g_reverb.set_time(rtime + (0.985f - rtime) * g_wash * G(G_FX_RV_SIZE));
  g_reverb.set_diffusion(0.7f);
  g_reverb.set_lp(0.3f + 0.65f * G(G_REVERB_TONE));
  for (size_t n = 0; n < kBlock; ++n) Sec().rvin = std::max(Sec().rvin, std::max(fabsf(rv[n].l), fabsf(rv[n].r)));
  g_reverb.Process(rv, kBlock);
  g_tape.Set(G(G_TAPE_DRIVE), G(G_TAPE_AGE), G(G_HISS), G(G_CRACKLE), G(G_GLUE));
  // DJ filter coefficients once per block (smoothing per block is inaudible)
  g_fx_lp += (fx_lp_t - g_fx_lp) * 0.035f;
  g_fx_hp += (fx_hp_t - g_fx_hp) * 0.035f;
  // 0.7.3: both filters always run (switching them in and out popped);
  // fully open they sit at 20 kHz / 12 Hz.
  float usb_gain = powf(10.0f, -40.0f * (1.0f - G(G_USB_LEVEL)) / 20.0f);  // -40..0 dB (0.9.30; was -24)
  float g_lp = Svf::G(40.0f * powf(500.0f, g_fx_lp));
  const float lp_wet_t = g_fx_lp > 0.999f && fx_lp_t > 0.999f && G(G_FX_LP_RES) == 0 ? 0.0f : 1.0f;
  float g_hp = Svf::G(12.0f * powf(250.0f, g_fx_hp));
  // 0.9.55 RESONANCE (DATA): 0 = as before (Q 1.1 / 0.9), up to ~7x; glides
  static float s_lpr = 0, s_hpr = 0;
  s_lpr += (G(G_FX_LP_RES) - s_lpr) * 0.05f; if (fabsf(G(G_FX_LP_RES) - s_lpr) < 1e-5f) s_lpr = G(G_FX_LP_RES);
  s_hpr += (G(G_FX_HP_RES) - s_hpr) * 0.05f; if (fabsf(G(G_FX_HP_RES) - s_hpr) < 1e-5f) s_hpr = G(G_FX_HP_RES);
  const float q_lp = s_lpr == 0 ? 1.1f : 1.1f * powf(6.5f, s_lpr), q_hp = s_hpr == 0 ? 0.9f : 0.9f * powf(7.5f, s_hpr);
  MasterParams mcp = MasterPrep();
  const float bus_db = -24.0f + 30.0f * G(G_BUS_LEVEL);
  const float bus_t = fabsf(bus_db) < 0.01f ? 1.0f : powf(10.0f, bus_db / 20.0f);  // 0.9.41 MASTER LEVEL
  float smp_l[kBlock] = {0}, smp_r[kBlock] = {0};
  SamplerRender(smp_l, smp_r);
  InBlock();  // 0.9.31: SAMPLE IN's input (rear, mic, USB-C), when one is picked
  if (!g_in_have) g_in_mon_s = 0.0f;  // 0.9.34: MONITOR glides in from silence (InMonitorGain)
  {
    int ct = g_pad_track.load(std::memory_order_relaxed);
    if (ct < 0) ct = g_chop_track.load(std::memory_order_relaxed);
    float sp = 0;
    for (size_t n = 0; n < kBlock; ++n) sp = std::max(sp, std::max(fabsf(smp_l[n]), fabsf(smp_r[n])));
    if (ct >= 0 && ct < kTracks) LevelPeak(ct, sp);
  }
  for (size_t n = 0; n < kBlock; ++n) {
    float l = out[2 * n] + (rev_amt < 0.9999f ? rv[n].l * rev_amt : rv[n].l);  // 0.9.42 REVERB AMOUNT
    float rr = out[2 * n + 1] + (rev_amt < 0.9999f ? rv[n].r * rev_amt : rv[n].r);
    l *= kBusGain;
    rr *= kBusGain;
    l += smp_l[n];  // slices and scrub join the mix here (so the fader fx and tape colour them)
    rr += smp_r[n];
    g_stutter->Process(&l, &rr, fx_stutter, beat_s, stut_len);
    float sg = g_slicer.Gain(g_clock, fx_slicer, slice_rate);
    g_clock += sps;
    TapeBarCheck(g_clock, g_seq.playing);
    l *= sg;
    rr *= sg;
    g_lp_wet += (lp_wet_t - g_lp_wet) * 0.002f;
    m_bus = std::max(m_bus, std::max(fabsf(l), fabsf(rr)));
    if (tape_amt >= 0.9999f) g_tape.Process(&l, &rr);  // glue, tape saturation, head bump, age, noise
    else if (tape_amt > 1e-4f) {  // 0.9.42 TAPE AMOUNT: dry / tape blend; 0 = no tape at all
      float tl = l, tr2 = rr;
      g_tape.Process(&tl, &tr2);
      l += (tl - l) * tape_amt;
      rr += (tr2 - rr) * tape_amt;
    }
    {
      float a, b;
      // 0.15.3: fully open, the low pass is out (at 20 kHz, Q 1.1, it lifted
      // 18 kHz by 1.6 dB: twice for a MIXTAPE take played back on a pad);
      // it runs on, and fades in and out over ~10 ms
      g_djf[0].Run(l, g_lp, q_lp, &a, &b); l += (a - l) * g_lp_wet;
      g_djf[1].Run(rr, g_lp, q_lp, &a, &b); rr += (a - rr) * g_lp_wet;
      g_djh[0].Run(l, g_hp, q_hp, &a, &b); l = b;
      g_djh[1].Run(rr, g_hp, q_hp, &a, &b); rr = b;
    }
    // performance PAN (fader): balance of the whole mix, effects included
    l *= pan_l;
    rr *= pan_r;
    g_bus_s += (bus_t - g_bus_s) * 0.002f;
    l *= g_bus_s;
    rr *= g_bus_s;
    MasterDyn(&l, &rr, mcp);  // 0.9.27 RACK MASTER: comp, then limiter
    // hard stop (KILL): fade everything out in 30 ms, clear, fade back in
    if (g_kill == 1) { g_kill_g -= 1.0f / 1440.0f; if (g_kill_g <= 0) { g_kill_g = 0; g_kill = 2; } }
    else if (g_kill == 3) { g_kill_g += 1.0f / 480.0f; if (g_kill_g >= 1) { g_kill_g = 1; g_kill = 0; } }
    l *= g_kill_g;
    rr *= g_kill_g;
    TapeWrite(l, rr);  // the rolling tape: what you hear, before MAIN VOLUME
    // 0.9.43: SAMPLE IN's GAIN works on MIX too (it was only applied to the
    // inputs): the meter and the recording take the mix times the gain
    // (clamped at full scale); what you hear is not changed.
    // 0.9.55: SAMPLE IN on MIX: its EQ is heard too (it shaped only the take,
    // so what was recorded was never what was monitored)
    // 0.9.56: crossfaded in and out (~15 ms): it switched with SAMPLE IN and popped
    {
      static float s_eqmix = 0;
      const bool want = g_in_src.load(std::memory_order_relaxed) == 0 && g_in_act.load(std::memory_order_relaxed);
      s_eqmix += ((want ? 1.0f : 0.0f) - s_eqmix) * 0.0015f;
      if (want || s_eqmix > 1e-4f) {
        float el = l, er = rr;
        InEq(&el, &er);
        l += (el - l) * s_eqmix;
        rr += (er - rr) * s_eqmix;
      } else {
        s_eqmix = 0;
      }
    }
    float mxl = l, mxr = rr;
    if (g_in_src.load(std::memory_order_relaxed) == 0) {
      const float g = g_in_gain.load(std::memory_order_relaxed);
      if (g != 1.0f) {
        mxl = std::max(-1.0f, std::min(1.0f, mxl * g));
        mxr = std::max(-1.0f, std::min(1.0f, mxr * g));
      }
    }
    InMeterMix(mxl, mxr);  // 0.9.31: SAMPLE IN from MIX: its meter
    if (g_ana_mix.load(std::memory_order_relaxed)) {  // 0.9.51: the visualizer: what FM-STEP plays
      InAnaPush(l, rr);
    } else if (g_in_act.load(std::memory_order_relaxed)) {  // 0.9.47: and its analysis (inanalyze.h)
      if (g_in_src.load(std::memory_order_relaxed) == 0) InAnaPush(mxl, mxr);
      else if (g_in_have) InAnaPush(g_in_l[n], g_in_r[n]);
    }
    // 0.9.33: sampling from USB-C, the USB copy is the mix without that input
    // (else what the phone plays comes straight back to it: an echo loop)
    const bool usb_echo = g_in_have && g_in_src.load(std::memory_order_relaxed) == 3;
    const float ul = l, ur = rr;
    if (g_in_have) {
      PadRecWrite(g_in_l[n], g_in_r[n]);  // 0.9.31: SAMPLE IN from an input onto a pad
      const float in_mon = InMonitorGain();
      l += g_in_l[n] * in_mon;  // MONITOR: hear it (MIXTAPE records it too)
      rr += g_in_r[n] * in_mon;
    } else if (g_in_src.load(std::memory_order_relaxed) == 0 || !g_in_act.load(std::memory_order_relaxed)) {
      PadRecWrite(mxl, mxr);  // SAMPLE IN: the mix onto a pad (with GAIN, 0.9.43)
    }
    MixtapeWrite(&l, &rr);  // MIXTAPE: the same, to the card (when recording); MONITOR: hear it processed
    LevelPeak(kTracks, std::max(fabsf(l), fabsf(rr)));
    MixtapePlay(&l, &rr);  // LISTEN: a take from the card (not recorded)
    if (g_usb_dst) {  // USB copy: before MAIN VOLUME, at its own level
      g_usb_smooth += (usb_gain - g_usb_smooth) * 0.002f;
      float ol, orr;
      UsbLimit((usb_echo ? ul : l) * g_usb_smooth, (usb_echo ? ur : rr) * g_usb_smooth, &ol, &orr);
      g_usb_dst[2 * n] = ol;
      g_usb_dst[2 * n + 1] = orr;
      float up = std::max(fabsf(g_usb_dst[2 * n]), fabsf(g_usb_dst[2 * n + 1]));
      if (up > g_usb_peak.load(std::memory_order_relaxed)) g_usb_peak.store(up, std::memory_order_relaxed);
      if (up > g_usb_peak_10s.load(std::memory_order_relaxed)) g_usb_peak_10s.store(up, std::memory_order_relaxed);
    }
    if (spec_t >= 0) g_scope.Push(g_scope_tr[n], g_scope_tr[n]);
    else g_scope.Push(l, rr);
    sc_l = std::max(sc_l, fabsf(l));
    sc_r = std::max(sc_r, fabsf(rr));
    g_master_smooth += (master_target - g_master_smooth) * 0.002f;
    float g = g_master_smooth * g_master_smooth;
    l *= g;
    rr *= g;
    m_out = std::max(m_out, std::max(fabsf(l), fabsf(rr)));
    Sec().out = std::max(Sec().out, std::max(fabsf(l), fabsf(rr)));
    ++g_frames; ++m_tot; if (fabsf(l) > 0.7f) ++m_hot;
    out[2 * n] = SafeClip(l);
    out[2 * n + 1] = SafeClip(rr);
  }
  g_scope.Peaks(sc_l, sc_r);
  if (g_kill == 2) KillAll();
}


// ------------------------------------------------------------------ commands

// Everything silent: voices, echoes, reverb, stutter, filters (called while
// the output is faded to zero, so clearing cannot click).
static void KillAll() {
  for (auto& v : g_voices) { v.gate = false; v.note = -1; v.env.stage = Env::IDLE; v.env.v = 0; v.tail = 0; v.lp = 0; }
  for (auto& t : g_trk) {
    t.held_low = -1; t.sub_amp = 0;
    t.ladder = Ladder();
    for (auto& q : t.eq) q.z1 = q.z2 = 0;
  }
  g_delay->Clear();
  g_space->Clear();
  g_fdly->Clear();
  g_stutter->Clear();
  g_stutter->zone = -1; g_stutter->mix = 0; g_stutter->g[0] = g_stutter->g[1] = 0;
  g_reverb.Clear();
  for (auto& v : g_sv) v.on = false;
  for (auto& v : g_pv) v.on = false;  // 0.9.29: STOP STOP silences the pads too
  g_scrub_gain = 0;
  g_tape.Reset();
  for (auto& f : g_djf) f = Svf();
  for (auto& f : g_djh) f = Svf();
  memset(g_chorus->bl, 0, sizeof(g_chorus->bl)); memset(g_chorus->br, 0, sizeof(g_chorus->br));
  for (auto* f : g_sfx) memset((void*)f, 0, sizeof(SendFx));  // all-zero is its start state
  g_kill = 3;
}

static bool ValidStep(int p, int t, int s) { return p >= 0 && p < kPatterns && t >= 0 && t < kTracks && s >= 0 && s < kSteps; }

static void Handle(const Cmd& c) {
  if (PadHandle(c)) return;
  if (SamplerHandle(c)) return;
  switch (c.op) {
    case OP_NOTE_ON: if (c.i[1] >= 0 && c.i[1] < kTracks) NoteOn(c.i[1], c.i[0], c.f[0]); break;
    case OP_NOTE_OFF: if (c.i[1] >= 0 && c.i[1] < kTracks) NoteOff(c.i[1], c.i[0]); break;
    case OP_ALL_OFF: AllOff(); break;
    case OP_CLEAR_FX: g_delay->Clear(); g_space->Clear(); g_fdly->Clear(); break;
    case OP_STEP:
      if (ValidStep(c.i[0], c.i[1], c.i[2])) {
        Step& st = g_pat[c.i[0]].s[c.i[1]][c.i[2]];
        st.on = c.i[3] != 0;
        st.note = std::max(0, std::min(255, c.i[4]));  // 0.11.0: sample pads go to 255
        st.vel = std::max(0.0f, std::min(1.0f, c.f[0]));
        st.gate = std::max(0.05f, std::min(16.0f, c.f[1]));
        st.micro = std::max(-0.45f, std::min(0.45f, c.f[2]));
      }
      break;
    case OP_STEP_EXT:
      if (ValidStep(c.i[0], c.i[1], c.i[2])) {
        Step& st = g_pat[c.i[0]].s[c.i[1]][c.i[2]];
        st.xc = 0;
        for (int k = 0; k < c.i[9] && k < kExt; ++k) {
          const int v = c.i[3 + k];
          st.xn[st.xc] = (uint8_t)std::max(0, std::min(255, v / 1000));
          st.xv[st.xc] = (uint8_t)lrintf(std::max(0, std::min(999, v % 1000)) * 255.0f / 999.0f);
          ++st.xc;
        }
      }
      break;
    case OP_LOCK:
      if (ValidStep(c.i[0], c.i[1], c.i[2]) && c.i[3] >= 0) SetLock(g_pat[c.i[0]].s[c.i[1]][c.i[2]], c.i[3], c.f[0], nullptr);
      break;
    case OP_LOCK_CLEAR:
      if (ValidStep(c.i[0], c.i[1], c.i[2])) {
        Step& st = g_pat[c.i[0]].s[c.i[1]][c.i[2]];
        for (int i = 0; i < kLocks; ++i) st.lp[i] = -1;
      }
      break;
    case OP_LEN:
      if (c.i[0] >= 0 && c.i[0] < kPatterns) {
        int len = std::max(1, std::min(kSteps, c.i[1]));
        g_pat[c.i[0]].len = len;
        // live length change: stay on the bar grid (counted from PLAY), so
        // going 32 -> 4 -> 32 lands back where the full groove would be
        if (g_seq.playing && c.i[0] == g_seq.enq_pat) g_seq.enq_step = (int)(g_seq.next_k % len);
      }
      break;
    case OP_CLR:
      if (c.i[0] >= 0 && c.i[0] < kPatterns)
        for (int t = 0; t < kTracks; ++t)
          if (c.i[1] < 0 || c.i[1] == t)
            for (int s = 0; s < kSteps; ++s) g_pat[c.i[0]].s[t][s] = Step();
      break;
    case OP_PAT:
      if (c.i[0] >= 0 && c.i[0] < kPatterns) {
        g_seq.sel_pat = c.i[0];
        if (g_seq.playing) g_seq.queued = c.i[0];
      }
      break;
    case OP_CHAIN:
      g_seq.chain_len = 0;
      for (int i = 0; i < c.i[9] && i < 8; ++i)
        if (c.i[i] >= 0 && c.i[i] < kPatterns) g_seq.chain[g_seq.chain_len++] = c.i[i];
      break;
    case OP_SONG_SET:  // 0.9.57: SONGSET i pat reps
      if (c.i[0] >= 0 && c.i[0] < Seq::kSongMax && c.i[1] >= 0 && c.i[1] < kPatterns) {
        g_seq.song_pat[c.i[0]] = c.i[1];
        g_seq.song_reps[c.i[0]] = std::max(1, std::min(64, c.i[2]));
      }
      break;
    case OP_SONG_LEN: g_seq.song_len = std::max(0, std::min((int)Seq::kSongMax, c.i[0])); break;
    case OP_SONG_ON: g_seq.song_on = c.i[0] != 0; g_seq.song_start = c.i[1]; break;
    case OP_PLAY: SeqPlay(); break;
    case OP_STOP: SeqStop(); break;
    case OP_KILL: if (g_kill == 0) g_kill = 1; break;
    case OP_MUTE: if (c.i[0] >= 0 && c.i[0] < kTracks) g_trk[c.i[0]].muted = c.i[1] != 0; break;
    case OP_REC_ON:
      if (RecNoteOn(c.i[1], c.i[0], c.f[0], c.f[1])) NoteOn(c.i[1], c.i[0], c.f[0]);
      break;
    case OP_REC_OFF:
      NoteOff(c.i[1], c.i[0]);
      RecNoteOff(c.i[1], c.i[0]);
      break;
    case OP_REC_LOCK: RecLock(c.i[1], c.i[0], c.f[0]); break;
    case OP_NR_ON: NrOn(c.i[0], c.i[1], c.f[0], c.i[2] != 0); break;
    case OP_NR_OFF: NrOff(c.i[0], c.i[1]); break;
    case OP_NR_STOP: NrStop(); break;
  }
}

// Parse one command line. Parameter writes are applied directly (atomics);
// everything else is returned in *c for the audio thread.
// Returns 0 = nothing to queue, 1 = queue *c, 2 = quit.
static int Parse(const char* line, Cmd* c) {
  char op[16] = {0}, name[64];
  int n = 0;
  if (sscanf(line, "%15s%n", op, &n) != 1) return 0;
  const char* a = line + n;
  memset(c, 0, sizeof(*c));
  int ui = g_ui_track.load();
  float v;
  int t;
  if (!strcmp(op, "Q")) return 2;
  {
    int pr = PadParse(op, a, c);
    if (pr >= 0) return pr;
    int sr = SamplerParse(op, a, c);
    if (sr >= 0) return sr;
    if (MixtapeParse(op, a) == 0) return 0;
    if (InParse(op, a) == 0) return 0;
  }
  if (!strcmp(op, "P")) {
    if (sscanf(a, "%63s %f", name, &v) != 2) return 0;
    int gi = FindG(name), ti = FindT(name);
    if (gi >= 0) g_gp[gi].store(v);
    else if (ti >= 0) g_tp[ui][ti].store(v);
    return 0;
  }
  if (!strcmp(op, "T")) {
    if (sscanf(a, "%d %63s %f", &t, name, &v) != 3 || t < 0 || t >= kTracks) return 0;
    int ti = FindT(name);
    if (ti >= 0) g_tp[t][ti].store(v);
    return 0;
  }
  if (!strcmp(op, "OS")) {  // 0.15.0: the instruments' filters and drives: OS 0 1x (to compare), 1 governed, 2 / 4 held
    if (sscanf(a, "%d", &t) == 1 && (t == 0 || t == 1 || t == 2 || t == 4)) {
      g_inst_os.store(t);
      g_os_now.store(t == 0 ? 1 : t == 1 ? kOs : t);
    }
    return 0;
  }
  if (!strcmp(op, "PAR")) {  // 0.14.7: PAR 0 renders every voice on the audio thread (to compare)
    if (sscanf(a, "%d", &t) == 1) g_par.store(t ? 1 : 0);
    return 0;
  }
  if (!strcmp(op, "U")) {
    if (sscanf(a, "%d", &t) == 1 && t >= 0 && t < kTracks) g_ui_track.store(t);
    return 0;
  }
  c->i[1] = ui;
  if (!strcmp(op, "N")) { c->op = OP_NOTE_ON; return sscanf(a, "%d %f %d", &c->i[0], &c->f[0], &c->i[1]) >= 2; }
  if (!strcmp(op, "O")) { c->op = OP_NOTE_OFF; return sscanf(a, "%d %d", &c->i[0], &c->i[1]) >= 1; }
  if (!strcmp(op, "R")) { c->op = OP_REC_ON; c->f[1] = 0; return sscanf(a, "%d %f %f", &c->i[0], &c->f[0], &c->f[1]) >= 2; }  // 0.16.6: + ms since the hit
  if (!strcmp(op, "r")) { c->op = OP_REC_OFF; return sscanf(a, "%d", &c->i[0]) == 1; }
  if (!strcmp(op, "TLT")) {  // 0.17.2: a lock on a named track (a pad's sample track, not the one on screen)
    if (sscanf(a, "%d %63s %f", &c->i[1], name, &c->f[0]) != 3) return 0;
    c->op = OP_REC_LOCK;
    c->i[0] = FindT(name);
    return c->i[0] >= 0 && c->i[1] >= 0 && c->i[1] < kTracks;
  }
  if (!strcmp(op, "TL")) {
    if (sscanf(a, "%63s %f", name, &c->f[0]) != 2) return 0;
    c->op = OP_REC_LOCK;
    c->i[0] = FindT(name);
    return c->i[0] >= 0;
  }
  if (!strcmp(op, "A")) { c->op = OP_ALL_OFF; return 1; }
  if (!strcmp(op, "NRON")) { c->op = OP_NR_ON; return sscanf(a, "%d %d %f %d", &c->i[0], &c->i[1], &c->f[0], &c->i[2]) >= 3; }
  if (!strcmp(op, "NROFF")) { c->op = OP_NR_OFF; return sscanf(a, "%d %d", &c->i[0], &c->i[1]) == 2; }
  if (!strcmp(op, "NRSTOP")) { c->op = OP_NR_STOP; return 1; }
  if (!strcmp(op, "NRR")) { float r = 1; sscanf(a, "%f", &r); g_nr_rate.store(std::max(0.125f, std::min(8.0f, r))); return 0; }
  if (!strcmp(op, "C")) { c->op = OP_CLEAR_FX; return 1; }
  if (!strcmp(op, "S")) {
    c->op = OP_STEP;
    return sscanf(a, "%d %d %d %d %d %f %f %f", &c->i[0], &c->i[1], &c->i[2], &c->i[3], &c->i[4], &c->f[0], &c->f[1], &c->f[2]) == 8;
  }
  if (!strcmp(op, "L")) {
    c->op = OP_LOCK;
    if (sscanf(a, "%d %d %d %63s %f", &c->i[0], &c->i[1], &c->i[2], name, &c->f[0]) != 5) return 0;
    c->i[3] = FindT(name);
    return c->i[3] >= 0;
  }
  if (!strcmp(op, "SX")) {  // 0.9.49: SX pat trk step [note*1000+vel*999]...
    c->op = OP_STEP_EXT;
    int n = 0, used = 0, k = 0;
    if (sscanf(a, "%d %d %d%n", &c->i[0], &c->i[1], &c->i[2], &n) != 3) return 0;
    a += n;
    while (k < kExt && sscanf(a, "%d%n", &c->i[3 + k], &used) == 1) { a += used; ++k; }
    c->i[9] = k;
    return 1;
  }
  if (!strcmp(op, "LX")) { c->op = OP_LOCK_CLEAR; return sscanf(a, "%d %d %d", &c->i[0], &c->i[1], &c->i[2]) == 3; }
  if (!strcmp(op, "LEN")) { c->op = OP_LEN; return sscanf(a, "%d %d", &c->i[0], &c->i[1]) == 2; }
  if (!strcmp(op, "CLR")) { c->op = OP_CLR; c->i[1] = -1; return sscanf(a, "%d %d", &c->i[0], &c->i[1]) >= 1; }
  if (!strcmp(op, "PAT")) { c->op = OP_PAT; return sscanf(a, "%d", &c->i[0]) == 1; }
  if (!strcmp(op, "CHAIN")) {  // up to 8 patterns (i[9] = count); no args = loop one
    c->op = OP_CHAIN;
    int k = sscanf(a, "%d %d %d %d %d %d %d %d", &c->i[0], &c->i[1], &c->i[2], &c->i[3], &c->i[4], &c->i[5], &c->i[6], &c->i[7]);
    c->i[9] = k > 0 ? k : 0;
    return 1;
  }
  if (!strcmp(op, "SONGSET")) { c->op = OP_SONG_SET; return sscanf(a, "%d %d %d", &c->i[0], &c->i[1], &c->i[2]) == 3; }
  if (!strcmp(op, "SONGLEN")) { c->op = OP_SONG_LEN; return sscanf(a, "%d", &c->i[0]) == 1; }
  if (!strcmp(op, "SONGON")) { c->op = OP_SONG_ON; c->i[1] = 0; return sscanf(a, "%d %d", &c->i[0], &c->i[1]) >= 1; }
  if (!strcmp(op, "PLAY")) { c->op = OP_PLAY; return 1; }
  if (!strcmp(op, "STOP")) { c->op = OP_STOP; return 1; }
  if (!strcmp(op, "KILL")) { c->op = OP_KILL; return 1; }
  if (!strcmp(op, "SPEC")) {  // reader-side only: SPEC on [track]
    int on = 0, t = -1;
    sscanf(a, "%d %d", &on, &t);
    g_spec_on.store(on != 0);
    g_spec_track.store(t >= 0 && t < kTracks ? t : -1);
    return 3;
  }
  if (!strcmp(op, "M")) { c->op = OP_MUTE; return sscanf(a, "%d %d", &c->i[0], &c->i[1]) == 2; }
  return 0;
}

static void PrintReps() {
  Rep r;
  while (g_reps.Pop(&r)) {
    if (r.kind == 'R') printf("REC %d %d %d %d %.3f %.3f\n", r.pat, r.trk, r.step, r.a, r.x, r.y);
    else if (r.kind == 'X') printf("RECX %d %d %d %d %.3f\n", r.pat, r.trk, r.step, r.a, r.x);
    else if (r.kind == 'G') printf("RECG %d %d %d %.3f\n", r.pat, r.trk, r.step, r.x);
    else if (r.kind == 'L') printf("RECL %d %d %d %s %.4f\n", r.pat, r.trk, r.step, kTNames[r.a], r.x);
  }
}

// ------------------------------------------------------------------ ALSA

// ------------------------------------------------------------------ ALSA

struct Pcm { int fd = -1; unsigned period = 0, buffer = 0; long xruns = 0; };

static snd_mask* Mask(snd_pcm_hw_params* p, int n) { return &p->masks[n - SNDRV_PCM_HW_PARAM_FIRST_MASK]; }
static snd_interval* Ival(snd_pcm_hw_params* p, int n) { return &p->intervals[n - SNDRV_PCM_HW_PARAM_FIRST_INTERVAL]; }
static void Any(snd_pcm_hw_params* p) {
  memset(p, 0, sizeof(*p));
  for (int n = SNDRV_PCM_HW_PARAM_FIRST_MASK; n <= SNDRV_PCM_HW_PARAM_LAST_MASK; ++n) memset(Mask(p, n), 0xff, sizeof(snd_mask));
  for (int n = SNDRV_PCM_HW_PARAM_FIRST_INTERVAL; n <= SNDRV_PCM_HW_PARAM_LAST_INTERVAL; ++n) { Ival(p, n)->min = 0; Ival(p, n)->max = ~0u; }
  p->rmask = ~0u; p->info = ~0u;
}
static void SetMask(snd_pcm_hw_params* p, int n, unsigned bit) { snd_mask* m = Mask(p, n); memset(m, 0, sizeof(*m)); m->bits[bit >> 5] = 1u << (bit & 31); }
static void SetInt(snd_pcm_hw_params* p, int n, unsigned v) { snd_interval* i = Ival(p, n); i->min = i->max = v; i->integer = 1; }

static bool PcmOpen(const char* dev, Pcm* pcm) {
  pcm->fd = open(dev, O_RDWR);
  if (pcm->fd < 0) { printf("ERR open %s: %s\n", dev, strerror(errno)); return false; }
  snd_pcm_hw_params hw;
  Any(&hw);
  SetMask(&hw, SNDRV_PCM_HW_PARAM_ACCESS, SNDRV_PCM_ACCESS_RW_INTERLEAVED);
  SetMask(&hw, SNDRV_PCM_HW_PARAM_FORMAT, SNDRV_PCM_FORMAT_S32_LE);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_CHANNELS, 2);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_RATE, 48000);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_PERIOD_SIZE, 240);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_PERIODS, 4);
  if (ioctl(pcm->fd, SNDRV_PCM_IOCTL_HW_PARAMS, &hw) < 0) { printf("ERR HW_PARAMS: %s\n", strerror(errno)); return false; }
  pcm->period = Ival(&hw, SNDRV_PCM_HW_PARAM_PERIOD_SIZE)->min;
  pcm->buffer = Ival(&hw, SNDRV_PCM_HW_PARAM_BUFFER_SIZE)->min;
  snd_pcm_sw_params sw;
  memset(&sw, 0, sizeof(sw));
  sw.avail_min = pcm->period;
  sw.xfer_align = 1;
  sw.start_threshold = pcm->period * 2;
  sw.stop_threshold = pcm->buffer;
  sw.proto = SNDRV_PCM_VERSION;
  if (ioctl(pcm->fd, SNDRV_PCM_IOCTL_SW_PARAMS, &sw) < 0) { printf("ERR SW_PARAMS: %s\n", strerror(errno)); return false; }
  if (ioctl(pcm->fd, SNDRV_PCM_IOCTL_PREPARE) < 0) { printf("ERR PREPARE: %s\n", strerror(errno)); return false; }
  return true;
}

static void PcmWrite(Pcm* pcm, const int32_t* buf, unsigned frames) {
  unsigned off = 0;
  while (off < frames) {
    snd_xferi x;
    x.result = 0;
    x.buf = (void*)(buf + off * 2);
    x.frames = frames - off;
    if (ioctl(pcm->fd, SNDRV_PCM_IOCTL_WRITEI_FRAMES, &x) < 0) {
      if (errno == EPIPE) { pcm->xruns++; ioctl(pcm->fd, SNDRV_PCM_IOCTL_PREPARE); continue; }
      if (errno == EINTR) continue;
      return;
    }
    off += x.result;
  }
}

// ------------------------------------------------------------------ threads

static std::atomic<long> g_render_max_us{0};
static std::atomic<long> g_os_down{0};  // 0.15.0: times the governor stepped the rate down (stats)

// 0.15.0: the oversampling governor (instruments.h): a period over 3 ms of its
// 5 steps the rate down at once (4x, 2x, 1x); two seconds under 2 ms steps it up.
static void OsGovern(long us) {
  if (g_inst_os.load(std::memory_order_relaxed) != 1) return;
  static int quiet = 0;
  const int r = g_os_now.load(std::memory_order_relaxed);
  if (us > 3000) {
    quiet = 0;
    if (r > 1) { g_os_now.store(r / 2, std::memory_order_relaxed); g_os_down.fetch_add(1, std::memory_order_relaxed); }
  } else if (us < 2000 && r < kOs) {
    if (++quiet >= 400) { quiet = 0; g_os_now.store(r * 2, std::memory_order_relaxed); }
  } else quiet = 0;
}
static std::atomic<long> g_render_sum_us{0}, g_render_n{0};
static std::atomic<int> g_active{0};
static Pcm g_pcm;

static long NowUs() { timespec t; clock_gettime(CLOCK_MONOTONIC, &t); return t.tv_sec * 1000000L + t.tv_nsec / 1000; }

static int CountActive() {
  int act = 0;
  for (auto& v : g_voices) if (!v.Free()) ++act;
  return act;
}

// ------------------------------------------------------------------ USB audio
// The MPC presents a USB audio interface (UAC2 gadget) to a connected
// computer. A separate thread copies FM-STEP's output to it so the computer
// can record. The audio thread only drops frames into a ring buffer; if the
// gadget is missing or the computer is not recording, nothing else happens.
// The two clocks (codec and USB host) drift a little, so the ring is kept
// about two periods deep and re-centred when it drifts (rare tiny glitch in
// the USB copy only, never in the main output).
// 0.9.36: real-time priorities stay under the kernel's interrupt threads
// (SCHED_FIFO 50). At 60 / 55 the audio thread's 1-2.4 ms render every 5 ms
// could hold off the USB controller's interrupt work: the USB-C clicks in
// B07 002 come every 4.95 ms (one audio period), in and out of the MPC alike.
static const int kPrioAudio = 45;  // was 60
static const int kPrioIo = 47;     // USB out, inputs (light, must not wait for a render); was 55
static const unsigned kUsbRing = 1u << 15;  // frames (0.68 s)
static float g_usb_ring[kUsbRing * 2];
static std::atomic<unsigned> g_usb_w{0}, g_usb_r{0};
static std::atomic<bool> g_usb_on{false};
static std::atomic<bool> g_usb_streaming{false};  // 0.9.30: the computer / phone is reading right now
static std::atomic<long> g_usb_last_write_us{0};
static std::atomic<long> g_usb_frames{0}, g_usb_skips{0}, g_usb_xruns{0};
static char g_usb_info[200] = "starting";

static void UsbPush(const float* f, unsigned n) {  // audio thread
  if (!g_usb_on.load(std::memory_order_relaxed)) return;
  unsigned w = g_usb_w.load(std::memory_order_relaxed), r = g_usb_r.load(std::memory_order_acquire);
  if (kUsbRing - (w - r) < n) return;  // computer not taking audio: drop
  for (unsigned i = 0; i < n; ++i) {
    unsigned k = (w + i) & (kUsbRing - 1);
    g_usb_ring[2 * k] = f[2 * i];
    g_usb_ring[2 * k + 1] = f[2 * i + 1];
  }
  g_usb_w.store(w + n, std::memory_order_release);
}

static int FindUac2Card() {
  FILE* f = fopen("/proc/asound/cards", "r");
  if (!f) return -1;
  char line[256];
  int card = -1;
  while (fgets(line, sizeof(line), f))
    if (strstr(line, "UAC2") && sscanf(line, " %d", &card) == 1) break;
  fclose(f);
  return card;
}

static std::atomic<bool> g_quit{false};
#include "audioin_dev.h"  // 0.9.31: capture threads (needs PcmOpen's helpers, NowUs, g_quit)

static void* UsbThread(void*) {
  // 0.9.33: real-time like the audio thread (one step below it). At normal
  // priority the UI's drawing made it miss the gadget's 8 ms buffer: clicks.
  { sched_param sp; sp.sched_priority = kPrioIo; pthread_setschedparam(pthread_self(), SCHED_FIFO, &sp); }
  int card = FindUac2Card();
  if (card < 0) { snprintf(g_usb_info, sizeof(g_usb_info), "off(no-uac2-card)"); return nullptr; }
  char dev[64];
  snprintf(dev, sizeof(dev), "/dev/snd/pcmC%dD0p", card);
  int fd = open(dev, O_RDWR | O_NONBLOCK);
  if (fd < 0) { snprintf(g_usb_info, sizeof(g_usb_info), "off(open-%s:%s)", dev, strerror(errno)); return nullptr; }
  snd_pcm_hw_params hw;
  Any(&hw);
  if (ioctl(fd, SNDRV_PCM_IOCTL_HW_REFINE, &hw) < 0) { snprintf(g_usb_info, sizeof(g_usb_info), "off(refine:%s)", strerror(errno)); close(fd); return nullptr; }
  const int fmts[] = {SNDRV_PCM_FORMAT_S32_LE, SNDRV_PCM_FORMAT_S24_LE, SNDRV_PCM_FORMAT_S24_3LE, SNDRV_PCM_FORMAT_S16_LE};
  const int bps_of[] = {4, 4, 3, 2};
  int fi = -1;
  snd_mask* fm = Mask(&hw, SNDRV_PCM_HW_PARAM_FORMAT);
  for (int i = 0; i < 4 && fi < 0; ++i) if (fm->bits[fmts[i] >> 5] & (1u << (fmts[i] & 31))) fi = i;
  snd_interval* ci = Ival(&hw, SNDRV_PCM_HW_PARAM_CHANNELS);
  snd_interval* ri = Ival(&hw, SNDRV_PCM_HW_PARAM_RATE);
  unsigned chans = std::max(2u, ci->min);
  if (ci->max < 2) chans = ci->min;
  // the MPC's gadget runs at 44.1 kHz: we resample 48k -> its rate below
  unsigned rate = (ri->min <= 48000 && ri->max >= 48000) ? 48000 : ri->min;
  if (fi < 0 || rate < 8000 || rate > 192000) {
    snprintf(g_usb_info, sizeof(g_usb_info), "off(unsupported fmt=%d ch=%u-%u rate=%u-%u)", fi, ci->min, ci->max, ri->min, ri->max);
    close(fd); return nullptr;
  }
  Any(&hw);
  SetMask(&hw, SNDRV_PCM_HW_PARAM_ACCESS, SNDRV_PCM_ACCESS_RW_INTERLEAVED);
  SetMask(&hw, SNDRV_PCM_HW_PARAM_FORMAT, fmts[fi]);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_CHANNELS, chans);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_RATE, rate);
  if (ioctl(fd, SNDRV_PCM_IOCTL_HW_PARAMS, &hw) < 0) { snprintf(g_usb_info, sizeof(g_usb_info), "off(hw_params:%s)", strerror(errno)); close(fd); return nullptr; }
  unsigned period = Ival(&hw, SNDRV_PCM_HW_PARAM_PERIOD_SIZE)->min;
  unsigned buffer = Ival(&hw, SNDRV_PCM_HW_PARAM_BUFFER_SIZE)->min;
  period = std::max(48u, std::min(period, 2048u));
  snd_pcm_sw_params sw;
  memset(&sw, 0, sizeof(sw));
  sw.avail_min = period;
  sw.xfer_align = 1;
  sw.start_threshold = std::min(buffer, period * 2);
  sw.stop_threshold = buffer;
  sw.proto = SNDRV_PCM_VERSION;
  ioctl(fd, SNDRV_PCM_IOCTL_SW_PARAMS, &sw);
  ioctl(fd, SNDRV_PCM_IOCTL_PREPARE);
  int bps = bps_of[fi];
  snprintf(g_usb_info, sizeof(g_usb_info), "on(card%d,fmt=%d,ch=%u,rate=%u,period=%u,buffer=%u)", card, fmts[fi], chans, rate, period, buffer);
  unsigned char* out = new unsigned char[period * chans * 4];
  int fails = 0;
  UsbResampler rs;
  rs.Init(48000.0 / rate, period);
  float* lr = new float[period * 2];
  g_usb_on.store(true);
  while (!g_quit.load()) {
    pollfd p = {fd, POLLOUT, 0};
    if (poll(&p, 1, 100) <= 0) {  // computer not recording: keep the ring fresh
      g_usb_r.store(g_usb_w.load(std::memory_order_acquire), std::memory_order_release);
      rs.started = false;
      continue;
    }
    g_usb_last_write_us.store(NowUs(), std::memory_order_relaxed);
    // Resample from the ring (48 kHz, codec clock) to the gadget rate (USB
    // host clock) with cubic interpolation. The step is nudged by how full
    // the ring is, so the two clocks never drift apart.
    unsigned w = g_usb_w.load(std::memory_order_acquire);
    int got = rs.Pull(g_usb_ring, kUsbRing, w, g_usb_r.load(std::memory_order_relaxed), period, lr);
    if (got < 0) { usleep(1500); continue; }
    if (got == 2) g_usb_skips++;
    memset(out, 0, period * chans * bps);
    for (unsigned i = 0; i < period; ++i) {
      for (int ch = 0; ch < 2 && ch < (int)chans; ++ch) {
        float x = std::max(-1.0f, std::min(1.0f, lr[2 * i + ch]));
        unsigned char* d = out + (i * chans + ch) * bps;
        if (bps == 2) { int16_t v = (int16_t)lrintf(x * 32767.0f); memcpy(d, &v, 2); }
        else if (bps == 3) { int32_t v = (int32_t)lrintf(x * 8388607.0f); d[0] = v & 255; d[1] = (v >> 8) & 255; d[2] = (v >> 16) & 255; }
        else if (fmts[fi] == SNDRV_PCM_FORMAT_S24_LE) { int32_t v = (int32_t)lrintf(x * 8388607.0f); memcpy(d, &v, 4); }
        else { int32_t v = (int32_t)(x * 2147483000.0f); memcpy(d, &v, 4); }
      }
    }
    g_usb_r.store(rs.Consumed(), std::memory_order_release);

    unsigned done = 0;
    while (done < period && !g_quit.load()) {
      snd_xferi x;
      x.result = 0;
      x.buf = out + done * chans * bps;
      x.frames = period - done;
      if (ioctl(fd, SNDRV_PCM_IOCTL_WRITEI_FRAMES, &x) < 0) {
        if (errno == EPIPE) {
          g_usb_xruns++;
          ioctl(fd, SNDRV_PCM_IOCTL_PREPARE);
          if (++fails > 200) {  // the gadget keeps failing: give up quietly
            snprintf(g_usb_info, sizeof(g_usb_info), "off(too-many-xruns)");
            g_usb_on.store(false);
            done = period;
            break;
          }
          usleep(2000);
          continue;
        }
        if (errno == EAGAIN || errno == EINTR) { pollfd q = {fd, POLLOUT, 0}; poll(&q, 1, 20); continue; }
        snprintf(g_usb_info, sizeof(g_usb_info), "off(write:%s)", strerror(errno));
        g_usb_on.store(false);
        done = period;
        break;
      }
      done += x.result;
      g_usb_frames += x.result;
      fails = 0;
    }
    if (!g_usb_on.load()) break;
  }
  g_usb_on.store(false);
  ioctl(fd, SNDRV_PCM_IOCTL_DROP);
  close(fd);
  delete[] out;
  delete[] lr;
  return nullptr;
}

static void* AudioThread(void*) {
  sched_param sp; sp.sched_priority = kPrioAudio;
  pthread_setschedparam(pthread_self(), SCHED_FIFO, &sp);
  ParPin(1);  // 0.14.7: cpu1; the voice helpers on cpu2 and cpu3, cpu0 keeps the interrupts and the screen
  if (getenv("FMSTEP_PAR") == nullptr || strcmp(getenv("FMSTEP_PAR"), "0") != 0) ParStart(kPrioAudio);
  const unsigned frames = g_pcm.period;
  float* f = new float[frames * 2];
  float* ub = new float[frames * 2];
  int32_t* pcm = new int32_t[frames * 2];
  while (!g_quit.load()) {
    long t0 = NowUs();
    Cmd c;
    // 0.15.4: about 1 ms of commands a period at most; a burst (a whole
    // project, a kit) goes on in the next periods, in order, not in one 10 ms one
    for (int n = 0; g_cmds.Pop(&c);) {
      Handle(c);
      if ((++n & 15) == 0 && NowUs() - t0 > 1000) break;
    }
    while (g_grab_swaps.Pop(&c)) Handle(c);
    for (unsigned off = 0; off + kBlock <= frames; off += kBlock) {
      g_usb_dst = ub + off * 2;
      RenderBlock(f + off * 2);
    }
    g_usb_dst = nullptr;
    for (unsigned i = 0; i < frames * 2; ++i) {
      float x = std::max(-1.0f, std::min(1.0f, f[i]));
      pcm[i] = (int32_t)(x * 2147483000.0f);
    }
    long us = NowUs() - t0;
    OsGovern(us);
    if (us > g_render_max_us.load()) g_render_max_us.store(us);
    g_render_sum_us.fetch_add(us, std::memory_order_relaxed);  // 0.14.7: the average too
    g_render_n.fetch_add(1, std::memory_order_relaxed);
    g_active.store(CountActive());
    PcmWrite(&g_pcm, pcm, frames);
    UsbPush(ub, frames);
  }
  // fade out over ~100 ms, then drop the stream
  g_gp[G_MASTER].store(0);
  for (int k = 0; k < 20; ++k) {
    for (unsigned off = 0; off + kBlock <= frames; off += kBlock) RenderBlock(f + off * 2);
    for (unsigned i = 0; i < frames * 2; ++i) pcm[i] = (int32_t)(std::max(-1.0f, std::min(1.0f, f[i])) * 2147483000.0f);
    PcmWrite(&g_pcm, pcm, frames);
  }
  ioctl(g_pcm.fd, SNDRV_PCM_IOCTL_DROP);
  close(g_pcm.fd);
  return nullptr;
}

// stdout: playhead (when it moves), recorded data, and stats every 10 s.
static void* OutThread(void*) {
  int last_pos = -2, spec_tick = 0, mt_tick = 0;
  long last_stats = NowUs();
  while (!g_quit.load()) {
    usleep(4000);
    {  // 0.9.57: where in the song, and its end
      static int last_song = -2;
      const int sp = g_song_pos.load();
      if (sp != last_song) { printf("SONGPOS %d %d\n", sp < 0 ? -1 : sp / 100, sp < 0 ? -1 : sp % 100); last_song = sp; }
      if (g_song_end.exchange(0)) printf("SONGEND\n");
    }
    int p = g_pos.load();
    if (p != last_pos) {
      if (p < 0) printf("POS -1 -1\n");
      else printf("POS %d %d\n", p / 64, p % 64);
      last_pos = p;
    }
    PrintReps();
    MixtapeReport(++mt_tick);
    PadReport(mt_tick);
    {  // 0.13.1: the watched pad's playhead, ~60 a second while it sounds
      static float last_pp = -2.0f;
      const int w = g_pwatch.load();
      const float pp = w >= 0 ? g_ppos.load() : -1.0f;
      if (w >= 0 && mt_tick % 4 == 0 && (pp >= 0 || last_pp >= 0) && pp != last_pp) {
        printf("PPOS %d %.4f\n", w, pp);
        last_pp = pp;
      }
    }
    InReport(mt_tick);
    MasterReport(mt_tick);
    if (spec_tick % 10 == 5) SamplerTapeReport();
    { Cmd gc; if (SamplerPoll(&gc)) while (!g_grab_swaps.Push(gc)) usleep(1000); }
    if (++spec_tick >= 10) spec_tick = 0;
    if (spec_tick % 5 == 0 && g_spec_on.load()) {  // ~50 per second (0.9.54; was 25)
      float bands[kScopeBands];
      g_scope.Spectrum(bands, 48000.0f);
      char hex[2 * kScopeBands + 1];
      for (int b = 0; b < kScopeBands; ++b) {
        int v = (int)lrintf((bands[b] + 90.0f) * (255.0f / 90.0f));
        v = v < 0 ? 0 : v > 255 ? 255 : v;
        snprintf(hex + 2 * b, 3, "%02x", v);
      }
      // 0.9.59: + K-weighted mean square (L+R), and mean L*L, R*R, L*R since the last line
      float kms = 0, ll = 0, rr = 0, lr = 0;
      g_scope.Stats(&kms, &ll, &rr, &lr);
      printf("SPEC %.3f %.3f %s %.3e %.3e %.3e %.3e\n", g_scope.peak_l.exchange(0), g_scope.peak_r.exchange(0), hex,
             kms, ll, rr, lr);
    }
    // 0.9.30 USB check: when a phone / computer starts or stops reading, the
    // level sent (UL, ~12 per second, while it reads) and the 10 s peak.
    {
      static int ul_tick = 0;
      bool reading = g_usb_on.load() && NowUs() - g_usb_last_write_us.load() < 500000L;
      if (reading != g_usb_streaming.load()) {
        g_usb_streaming.store(reading);
        printf("USB_STREAM %s %s\n", reading ? "on" : "off", g_usb_info);
      }
      if (++ul_tick >= 20) {  // ~12 per second
        ul_tick = 0;
        printf("UL %d %.4f\n", g_usb_streaming.load() ? 1 : 0, g_usb_peak.exchange(0));
      }
    }
    if (NowUs() - last_stats > 10000000L) {
      last_stats = NowUs();
      float up = g_usb_peak_10s.exchange(0);
      char ins[160];
      InStats(ins, sizeof(ins), 10.0);  // 0.9.34
      const long rsum = g_render_sum_us.exchange(0), rn = g_render_n.exchange(0);
      printf("STATS render_max_us=%ld render_avg_us=%ld os=%d/%dx/down=%ld par=%d helpers=%d helped=%ld/%ld budget_us=%u xruns=%ld voices=%d usb=%s usb_frames=%ld usb_skips=%ld usb_xruns=%ld usb_peak_db=%.1f usb_reading=%d usb_limit_db=%.1f in_xruns=%ld %s\n",
             g_render_max_us.exchange(0), rn ? rsum / rn : 0L, g_inst_os.load(), g_os_now.load(), g_os_down.exchange(0), g_par.load(), g_par_helpers.load(),
             g_par_jobs_helped.exchange(0), g_par_jobs_total.exchange(0), g_pcm.period * 1000000u / 48000u, g_pcm.xruns, g_active.load(),
             g_usb_info, g_usb_frames.load(), g_usb_skips.load(), g_usb_xruns.load(),
             up > 1e-6f ? 20.0f * log10f(up) : -120.0f, g_usb_streaming.load() ? 1 : 0,
             20.0f * log10f(std::max(1e-6f, g_usb_gr.exchange(1.0f))), g_in_xruns.load(), ins);
    }
    fflush(stdout);
  }
  return nullptr;
}

// Offline mode for auditioning and benchmarking without the MPC:
//   fmstep-dsp --render out.wav script.txt
// Script lines are the normal commands, plus "W <seconds>" to render time.
static int RenderOffline(const char* wav, const char* script) {
  FILE* in = fopen(script, "r");
  FILE* out = fopen(wav, "wb");
  if (!in || !out) { perror("open"); return 1; }
  unsigned char hdr[44] = {0};
  fwrite(hdr, 1, 44, out);
  unsigned long frames_total = 0;
  long worst = 0;
  double total_us = 0;
  long blocks = 0;
  int max_voices = 0;
  char line[256];
  float f[kBlock * 2];
  while (fgets(line, sizeof(line), in)) {
    if (line[0] == 'W' && line[1] == ' ') {
      float v;
      if (sscanf(line + 1, "%f", &v) != 1) continue;
      long n = (long)(v * kSR / kBlock);
      for (long b = 0; b < n; ++b) {
        { Cmd gc; if (SamplerPoll(&gc)) Handle(gc); }
        // offline runs faster than real time: let the MIXTAPE threads keep up
        while (g_mt_on.load() && g_mt_w.load() - g_mt_r.load() > kMtRing / 2) usleep(1000);
        while (g_mp_on.load() && !g_mp_eof.load() && g_mp_w.load() - g_mp_r.load() < 4096) usleep(500);
        if (b % 400 == 0) MixtapeReport(0);
        if (b % 32 == 0 && g_pwatch.load() >= 0) printf("PPOS %d %.4f\n", g_pwatch.load(), g_ppos.load());  // 0.13.1 (offline: every 32 blocks)
        long t0 = NowUs();
        RenderBlock(f);
        long us = NowUs() - t0;
        total_us += us; ++blocks;
        if (us > worst) worst = us;
        max_voices = std::max(max_voices, CountActive());
        int16_t s16[kBlock * 2];
        for (size_t i = 0; i < kBlock * 2; ++i) s16[i] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, f[i])) * 32767.0f);
        fwrite(s16, 2, kBlock * 2, out);
        frames_total += kBlock;
      }
      PrintReps();
      continue;
    }
    Cmd c;
    int r = Parse(line, &c);
    if (r == 1) Handle(c);
    if (r == 2) break;
  }
  g_mt_on.store(0);
  while (g_mt_busy.load()) usleep(1000);
  unsigned data = frames_total * 4;
  auto put32 = [&](int o, unsigned x) { for (int i = 0; i < 4; ++i) hdr[o + i] = (x >> (8 * i)) & 255; };
  auto put16 = [&](int o, unsigned x) { hdr[o] = x & 255; hdr[o + 1] = (x >> 8) & 255; };
  memcpy(hdr, "RIFF", 4); put32(4, 36 + data); memcpy(hdr + 8, "WAVEfmt ", 8);
  put32(16, 16); put16(20, 1); put16(22, 2); put32(24, 48000); put32(28, 48000 * 4); put16(32, 4); put16(34, 16);
  memcpy(hdr + 36, "data", 4); put32(40, data);
  fseek(out, 0, SEEK_SET); fwrite(hdr, 1, 44, out); fclose(out);
  if (getenv("FMSTEP_METER")) {
    printf("METER ladder-in peak per track (>1 = tanh saturating):");
    for (int t = 0; t < kTracks; ++t) printf(" %.2f", m_lad[t]);
    printf("\nMETER mix bus peak %.2f | glue GR max %.1f dB avg %.1f dB | tape input peak %.2f | pre-clip peak %.2f, %.1f%% samples in limiter\n",
           m_bus, g_tape.m_gr, g_tape.m_gr_sum / std::max(1L, g_tape.m_n), g_tape.m_sat, m_out, 100.0 * m_hot / std::max(1L, m_tot));
  }
  if (getenv("FMSTEP_METER"))
    for (long i = 0; i <= std::min(119L, g_frames / 48000); ++i)
      printf("SEC %3ld  delay-in %.2f  reverb-in %.3f  tape-in %.2f  out %.2f\n", i, g_sec[i].dly, g_sec[i].rvin, g_sec[i].tape, g_sec[i].out);
  printf("RENDERED %.1f s; per 12-frame block: avg %.1f us, worst %ld us (real time = 250 us); max voices %d\n",
         frames_total / kSR, total_us / std::max(1L, blocks), worst, max_voices);
  if (g_par_helpers.load()) printf("PAR helpers=%d jobs %ld, of which the helpers took %ld\n", g_par_helpers.load(), g_par_jobs_total.load(), g_par_jobs_helped.load());
  return 0;
}

static void InitEngine() {
  DefaultParams();
  InstInit();  // 0.9.40: sine and wavetables
  for (auto& v : g_voices) v.Init();
  OsInit();  // 0.15.0
  for (auto& t : g_trk) { memset(t.lock_on, 0, sizeof(t.lock_on)); }
  for (int t = 0; t < kTracks; ++t) g_pan_s[t] = 0.5f;
  g_pat = new Pattern[kPatterns];
  g_chorus = new Chorus();
  g_sfx[0] = new SendFx(); g_sfx[1] = new SendFx();
  g_delay = new DubDelay();
  g_delay->Clear();
  g_tapep = new Tape();
  g_space = new SpaceEcho(); g_space->Clear();
  g_room = new Room(); g_room->SetSize(kGDefault[G_ROOM_SIZE]);
  g_fdly = new FaderDelay(); g_fdly->Clear();
  g_stutter = new Stutter(); g_stutter->Clear();
  g_reverb.Init(g_reverb_buf);
  SamplerInit();
  PadInit();
  InAnaInit();  // 0.9.47
  MtFxInit();
}

int main(int argc, char** argv) {
  setvbuf(stdout, nullptr, _IOLBF, 0);
  InitEngine();
  if (argc > 3 && !strcmp(argv[1], "--render")) {
    g_gp[G_MASTER].store(0.8f);
    g_trace = getenv("FMSTEP_TRACE") != nullptr;
    if (const char* tune = getenv("FMSTEP_TUNE")) {  // e.g. track=0.6,bus=0.5
      struct { const char* n; float* p; } kv[] = {{"track", &kTrackGain}, {"perc", &kPercGain}, {"bus", &kBusGain},
        {"tapek", &kTapeK}, {"thr", &kGlueThr}, {"atk", &kGlueAtk}, {"rel", &kGlueRel}, {"boost", &kGlueBoost}, {"out", &kOutGain}};
      char buf[256]; snprintf(buf, sizeof(buf), "%s", tune);
      for (char* tok = strtok(buf, ","); tok; tok = strtok(nullptr, ",")) {
        char* eq = strchr(tok, '='); if (!eq) continue; *eq = 0;
        for (auto& x : kv) if (!strcmp(tok, x.n)) *x.p = strtof(eq + 1, nullptr);
      }
    }
    if (const char* par = getenv("FMSTEP_PAR")) if (strcmp(par, "0") != 0) ParStart(45);  // 0.14.7: to compare offline
    if (const char* o = getenv("FMSTEP_OS")) {  // 0.15.0: 0, 2 or 4 (offline there is no governor: 1 is 4x)
      const int t = atoi(o);
      g_inst_os.store(t == 1 ? 4 : t);
      g_os_now.store(t == 0 ? 1 : t == 2 ? 2 : kOs);
    }
    return RenderOffline(argv[2], argv[3]);
  }
  const char* dev = argc > 1 ? argv[1] : "/dev/snd/pcmC2D0p";
  if (!PcmOpen(dev, &g_pcm)) return 2;
  g_out_lat.store((int)g_pcm.buffer);  // 0.15.5: PSTAMP: what is queued is not heard yet
  printf("READY period=%u buffer=%u voices=%d engines=24 tracks=%d patterns=%d steps=%d\n",
         g_pcm.period, g_pcm.buffer, kMaxVoices, kTracks, kPatterns, kSteps);
  // 0.14.0: every thread gets glibc's 8 MB stack, also when built against musl
  // (128 KB there; the Mac build uses zig's static musl)
  pthread_attr_t sa;
  pthread_attr_init(&sa);
  pthread_attr_setstacksize(&sa, 8u << 20);
  pthread_t at, ot, ut;
  pthread_create(&at, &sa, AudioThread, nullptr);
  pthread_create(&ot, &sa, OutThread, nullptr);
  bool usb = getenv("FMSTEP_NO_USB_AUDIO") == nullptr;
  if (usb) pthread_create(&ut, &sa, UsbThread, nullptr);
  InInit();  // 0.9.31: input capture threads (idle until SAMPLE IN asks)
  pthread_t it1, it3;
  pthread_create(&it1, &sa, InThread, (void*)(intptr_t)1);
  pthread_create(&it3, &sa, InThread, (void*)(intptr_t)3);

  char line[256];
  while (fgets(line, sizeof(line), stdin)) {
    Cmd c;
    int r = Parse(line, &c);
    if (r == 2) break;
    if (r == 1) while (!g_cmds.Push(c)) usleep(1000);
  }
  // stdin closed or Q: the UI is exiting (or died) -> fade out and stop.
  g_quit.store(true);
  pthread_join(at, nullptr);
  pthread_join(ot, nullptr);
  if (usb) pthread_join(ut, nullptr);
  pthread_join(it1, nullptr);
  pthread_join(it3, nullptr);
  printf("EXIT xruns=%ld usb=%s usb_frames=%ld\n", g_pcm.xruns, g_usb_info, g_usb_frames.load());
  return 0;
}
