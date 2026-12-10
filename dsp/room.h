// 0.15.1: one room. Every instrument track plays out of its own SPEAKER
// (DIRECT as before, a 1x12 combo, a 4x10 cab, a small radio, a rotary slow
// or fast), and every track stands somewhere in one shared ROOM: near tracks
// are mostly direct, far ones are darker and more of the room. The room is
// one space for all of them, so the tracks bleed into each other's air like a
// band recorded together. ROOM (global) is how much of the room reaches the
// mix; at 0 nothing changes (the sound is the same sample for sample).

static const int kSpeakers = 6;  // 0 DIRECT, 1 COMBO 1x12, 2 CAB 4x10, 3 RADIO, 4 ROTARY SLOW, 5 ROTARY FAST

// RBJ low / high pass and peak (TDF II)
struct RmBq {
  float b0 = 1, b1 = 0, b2 = 0, a1 = 0, a2 = 0, z1 = 0, z2 = 0;
  float Run(float x) { float y = b0 * x + z1; z1 = b1 * x - a1 * y + z2; z2 = b2 * x - a2 * y; return y; }
  void Pass(bool hp, float hz, float q) {
    float w = 6.2831853f * hz / kSR, c = cosf(w), al = sinf(w) / (2 * q), a0 = 1 + al;
    if (hp) { b0 = (1 + c) / 2; b1 = -(1 + c); } else { b0 = (1 - c) / 2; b1 = 1 - c; }
    b2 = b0; a1 = -2 * c; a2 = 1 - al;
    b0 /= a0; b1 /= a0; b2 /= a0; a1 /= a0; a2 /= a0;
  }
  void Peak(float hz, float db, float q) {
    float A = powf(10.0f, db / 40.0f), w = 6.2831853f * hz / kSR, c = cosf(w), al = sinf(w) / (2 * q), a0 = 1 + al / A;
    b0 = (1 + al * A) / a0; b1 = -2 * c / a0; b2 = (1 - al * A) / a0; a1 = -2 * c / a0; a2 = (1 - al / A) / a0;
  }
};

struct SpeakerModel {  // the cabinet's curve: high pass, three bumps, a steep low pass, the cone
  float hp, hp_q, f1, g1, q1, f2, g2, q2, f3, g3, q3, lp, lp_q, drive, makeup;
};
static const SpeakerModel kSpk[kSpeakers] = {
  {},
  {75, 0.7f, 115, 3.0f, 1.2f, 600, -2.0f, 1.0f, 2600, 4.0f, 1.4f, 5200, 0.8f, 1.5f, 1.05f},  // COMBO 1x12: open back
  {45, 0.7f, 85, 5.0f, 1.4f, 400, -3.0f, 0.9f, 1800, 3.0f, 1.2f, 4200, 0.75f, 1.2f, 0.95f},   // CAB 4x10: closed, deep
  {280, 1.0f, 900, 5.0f, 1.0f, 2200, 3.0f, 1.5f, 160, 0.0f, 1.0f, 3600, 0.9f, 2.5f, 1.25f},   // RADIO: small, nasal
  {50, 0.7f, 120, 2.0f, 1.0f, 800, 0.0f, 1.0f, 3000, 2.0f, 1.0f, 6500, 0.7f, 1.3f, 1.0f},     // ROTARY (horn and drum)
  {50, 0.7f, 120, 2.0f, 1.0f, 800, 0.0f, 1.0f, 3000, 2.0f, 1.0f, 6500, 0.7f, 1.3f, 1.0f},
};

struct Speaker {
  int type = -1;
  RmBq hp, p1, p2, p3, lp1, lp2, xo;  // xo: the rotary's crossover (low pass at 800 Hz)
  static const int kDl = 256;
  float dl[kDl] = {0};
  int w = 0;
  float horn = 0, drum = 0, hs = 0, ds = 0;  // rotor phases, speeds (they spin up and down)
  void Set(int t) {
    if (t == type) return;
    const SpeakerModel& m = kSpk[t];
    if (t > 0) {
      hp.Pass(true, m.hp, m.hp_q); p1.Peak(m.f1, m.g1, m.q1); p2.Peak(m.f2, m.g2, m.q2); p3.Peak(m.f3, m.g3, m.q3);
      lp1.Pass(false, m.lp, m.lp_q); lp2.Pass(false, m.lp, 0.54f); xo.Pass(false, 800, 0.707f);
    }
    if (type <= 0) { hp.z1 = hp.z2 = p1.z1 = p1.z2 = p2.z1 = p2.z2 = p3.z1 = p3.z2 = lp1.z1 = lp1.z2 = lp2.z1 = lp2.z2 = xo.z1 = xo.z2 = 0; }
    type = t;
  }
  // x: the track, mono; *wide: the rotary's stereo swing (-1..1, 0 otherwise)
  float Process(float x, float* wide) {
    *wide = 0;
    if (type <= 0) return x;
    const SpeakerModel& m = kSpk[type];
    float y = p3.Run(p2.Run(p1.Run(hp.Run(x))));
    y = y * m.drive;  // the cone: soft, and only when pushed
    y = y / (1.0f + fabsf(y) * 0.35f) / m.drive;
    y = lp2.Run(lp1.Run(y)) * m.makeup;
    if (type >= 4) {
      const bool fast = type == 5;
      hs += ((fast ? 6.8f : 0.8f) - hs) * 0.00004f;  // the horn gets there in about a second
      ds += ((fast ? 5.9f : 0.67f) - ds) * 0.000012f;  // the drum takes longer
      if (hs == 0) { hs = fast ? 6.8f : 0.8f; ds = fast ? 5.9f : 0.67f; }
      horn += hs / kSR; if (horn >= 1) horn -= 1;
      drum += ds / kSR; if (drum >= 1) drum -= 1;
      const float lo = xo.Run(y), hi = y - lo;
      const float sh = sinf(6.2831853f * horn), sd = sinf(6.2831853f * drum);
      dl[w] = hi;  // the horn: doppler (a moving delay) and its beam passing
      float d = 48.0f + 14.0f * sh;
      float rp = (float)w - d;
      if (rp < 0) rp += kDl;
      int i0 = (int)rp;
      float fr = rp - i0, a = dl[i0 & (kDl - 1)], b = dl[(i0 + 1) & (kDl - 1)];
      w = (w + 1) & (kDl - 1);
      float h = (a + (b - a) * fr) * (1.0f + 0.35f * sh);
      float l = lo * (1.0f + 0.15f * sd);
      *wide = 0.55f * cosf(6.2831853f * horn);
      return h + l;
    }
    return y;
  }
};

static Speaker g_spk[kSynthTracks];

// The room: early reflections off the walls (two taps lines, the sides
// crossing over) into a short, dark diffuse tail (4 delay lines, mixed by a
// Hadamard matrix). SIZE scales the walls and the tail.
struct Room {
  static const int kEr = 8192;
  float el[kEr] = {0}, er[kEr] = {0};
  int ew = 0;
  static const int kFd = 8192;
  float fd[4][kFd];
  int fw = 0;
  float damp[4] = {0};
  float tone_l = 0, tone_r = 0;
  float size = -1, gfb = 0;
  int fl[4] = {0};
  bool idle = true;
  long quiet = 0;
  Room() { memset(fd, 0, sizeof(fd)); }
  void Clear() { memset(el, 0, sizeof(el)); memset(er, 0, sizeof(er)); memset(fd, 0, sizeof(fd)); memset(damp, 0, sizeof(damp)); tone_l = tone_r = 0; }
  void SetSize(float s) {
    if (fabsf(s - size) < 1e-4f) return;
    size = s;
    static const int base[4] = {1031, 1327, 1523, 1871};
    const float k = 0.55f + 1.1f * s;
    for (int i = 0; i < 4; ++i) fl[i] = std::min(kFd - 2, (int)(base[i] * k));
    const float rt = 0.3f + 0.7f * s;  // seconds to -60 dB
    const float mean = 0.25f * (fl[0] + fl[1] + fl[2] + fl[3]) / kSR;
    gfb = powf(10.0f, -3.0f * mean / rt);
  }
  float Tap(const float* b, float ms) const {
    int d = std::min(kEr - 1, (int)(ms * size_k * kSR / 1000.0f));
    return b[(ew - d) & (kEr - 1)];
  }
  float size_k = 1;
  void Process(float inl, float inr, float* ol, float* orr) {
    if (inl == 0 && inr == 0) { if (idle) { *ol = *orr = 0; return; } if (++quiet > (long)kSR * 3) { idle = true; Clear(); *ol = *orr = 0; return; } }
    else { quiet = 0; idle = false; }
    size_k = 0.6f + 1.0f * size;
    el[ew] = inl; er[ew] = inr;
    // walls: left and right, near to far, some from the other side
    float l = 0.62f * Tap(el, 7.1f) - 0.50f * Tap(er, 11.3f) + 0.44f * Tap(el, 17.9f) - 0.36f * Tap(er, 23.5f)
            + 0.30f * Tap(el, 31.2f) - 0.24f * Tap(er, 41.7f) + 0.18f * Tap(el, 53.0f);
    float r = 0.62f * Tap(er, 8.3f) - 0.50f * Tap(el, 12.9f) + 0.44f * Tap(er, 19.6f) - 0.36f * Tap(el, 26.1f)
            + 0.30f * Tap(er, 33.8f) - 0.24f * Tap(el, 44.2f) + 0.18f * Tap(er, 57.5f);
    ew = (ew + 1) & (kEr - 1);
    // the tail
    float o[4];
    for (int i = 0; i < 4; ++i) {
      o[i] = fd[i][(fw - fl[i]) & (kFd - 1)];
      damp[i] += 0.42f * (o[i] - damp[i]);  // about 5 kHz, a room, not a hall
      o[i] = damp[i];
    }
    const float h0 = o[0] + o[1], h1 = o[0] - o[1], h2 = o[2] + o[3], h3 = o[2] - o[3];
    const float m0 = (h0 + h2) * 0.5f, m1 = (h1 + h3) * 0.5f, m2 = (h0 - h2) * 0.5f, m3 = (h1 - h3) * 0.5f;
    const float fin = 0.35f * (l + r);
    fd[0][fw] = fin + l * 0.3f + m0 * gfb;
    fd[1][fw] = fin + r * 0.3f + m1 * gfb;
    fd[2][fw] = fin - l * 0.2f + m2 * gfb;
    fd[3][fw] = fin - r * 0.2f + m3 * gfb;
    fw = (fw + 1) & (kFd - 1);
    float tl = 0.8f * l + 0.55f * (o[0] + o[2]);
    float tr = 0.8f * r + 0.55f * (o[1] + o[3]);
    tone_l += 0.6f * (tl - tone_l);  // walls eat the top
    tone_r += 0.6f * (tr - tone_r);
    *ol = 0.8f * tone_l + 0.2f * tone_r;  // a room, not a wide hall: keep it together in mono
    *orr = 0.8f * tone_r + 0.2f * tone_l;
  }
};

static Room* g_room = nullptr;
static float g_room_dark[kTracks][2];  // far tracks: a one-pole per side on the direct sound
static float g_room_pos_s[kTracks];
static bool g_room_pos_init = false;

// what a track at pos (0 close, out of the room .. 1 far) sends, and how its direct sound changes, with ROOM at amt
struct RoomPlace { float send, direct, dark_a; };
static inline RoomPlace RoomPlaceFor(int t, float pos, float amt) {
  if (!g_room_pos_init) { for (int i = 0; i < kTracks; ++i) g_room_pos_s[i] = pos; g_room_pos_init = true; }
  g_room_pos_s[t] += (pos - g_room_pos_s[t]) * 0.05f;
  const float p = g_room_pos_s[t], a = std::min(1.0f, amt * 2.0f);  // the first half of ROOM brings the places in
  RoomPlace r;
  r.send = p;  // CLOSE (0) is out of the room: a resampled mix doesn't go round it twice
  r.direct = 1.0f - 0.45f * p * a;  // far is quieter, near is as before
  const float hz = 20000.0f * powf(0.2f, p * a);  // and darker: 20 kHz near, 4 kHz far
  r.dark_a = hz >= 19999.0f ? 1.0f : 1.0f - expf(-6.2831853f * hz / kSR);
  return r;
}
