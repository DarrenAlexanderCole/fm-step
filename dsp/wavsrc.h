// wavsrc.h (0.16.5): a WAV file streamed as 48 kHz stereo floats, whatever
// it holds (8 / 16 / 24 / 32-bit, float, 1-8 channels, any rate: what
// ReadWav takes for pads). LISTEN in SAMPLE SELECT plays through it; before,
// it only played 16-bit 48 kHz files and a 44.1 kHz sample pack was silent.
#pragma once
#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <cstring>

// MpSrc: a WAV's frames as stereo floats
struct MpSrc {
  FILE* f = nullptr;
  long data_at = -1, frames = 0;
  int fmt = 0, ch = 0, bits = 0;
  unsigned rate = 0;
  bool open(const char* path) {
    f = fopen(path, "rb");
    if (!f) return false;
    unsigned char h[12];
    if (fread(h, 1, 12, f) != 12 || memcmp(h, "RIFF", 4) || memcmp(h + 8, "WAVE", 4)) return false;
    long data_sz = 0;
    for (;;) {
      unsigned char c8[8];
      if (fread(c8, 1, 8, f) != 8) break;
      unsigned sz = c8[4] | c8[5] << 8 | c8[6] << 16 | (unsigned)c8[7] << 24;
      if (!memcmp(c8, "fmt ", 4)) {
        unsigned char b[40] = {0};
        size_t n = fread(b, 1, std::min(sz, 40u), f);
        if (sz > 40) fseek(f, sz - 40 + (sz & 1), SEEK_CUR);
        else if (sz & 1) fseek(f, 1, SEEK_CUR);
        if (n < 16) return false;
        fmt = b[0] | b[1] << 8; ch = b[2] | b[3] << 8;
        rate = b[4] | b[5] << 8 | b[6] << 16 | (unsigned)b[7] << 24;
        bits = b[14] | b[15] << 8;
        if (fmt == 0xFFFE && n >= 26) fmt = b[24] | b[25] << 8;  // extensible: the sub-format
      } else if (!memcmp(c8, "data", 4)) {
        data_at = ftell(f);
        fseek(f, 0, SEEK_END);
        data_sz = std::min<long>(sz ? sz : 0x7fffffff, ftell(f) - data_at);  // a crashed take: trust the file size
        break;
      } else fseek(f, sz + (sz & 1), SEEK_CUR);
    }
    if (data_at < 0 || ch < 1 || ch > 8 || rate < 4000 || rate > 384000 || !(fmt == 1 || fmt == 3) ||
        !(bits == 8 || bits == 16 || bits == 24 || bits == 32) || (fmt == 3 && bits != 32))
      return false;
    frames = data_sz / (ch * (bits / 8));
    return frames > 0;
  }
  // read: n frames from frame at into lr (stereo); how many there were
  long read(long at, long n, float* lr) {
    static unsigned char raw[16384 * 8 * 4];
    int bps = bits / 8;
    n = std::max(0L, std::min({n, frames - at, (long)(sizeof(raw) / (ch * bps))}));
    if (n <= 0 || fseek(f, data_at + at * ch * bps, SEEK_SET)) return 0;
    long got = (long)fread(raw, ch * bps, n, f);
    for (long i = 0; i < got; ++i)
      for (int c = 0; c < 2; ++c) {
        const unsigned char* q = raw + (i * ch + std::min(c, ch - 1)) * bps;
        float v;
        if (fmt == 3) memcpy(&v, q, 4);
        else if (bits == 8) v = (q[0] - 128) / 128.0f;
        else if (bits == 16) v = (int16_t)(q[0] | q[1] << 8) / 32768.0f;
        else if (bits == 24) v = (int32_t)(q[0] << 8 | q[1] << 16 | q[2] << 24) / 2147483648.0f;
        else v = (int32_t)(q[0] | q[1] << 8 | q[2] << 16 | (unsigned)q[3] << 24) / 2147483648.0f;
        lr[2 * i + c] = v;
      }
    return got;
  }
};

// MpFill: n frames at 48 kHz from 48 kHz frame fpos into out (stereo), the
// file read at fpos * step (step = rate / 48000) and interpolated, as pads
// load it; how many there were (fewer at the end of the file)
static long MpFill(MpSrc& src, long fpos, long n, double step, float* out) {
  static float sbuf[(16384 + 4) * 2];
  n = std::min(n, (long)(16384 / step) - 2);
  long i0 = (long)(fpos * step);
  long need = (long)((fpos + n - 1) * step) - i0 + 2;
  long got = src.read(i0, need, sbuf);
  long k = 0;
  for (; k < n && got > 0; ++k) {
    double p = (fpos + k) * step - i0;
    long a = (long)p;
    if (a >= got) break;
    long b = std::min(a + 1, got - 1);
    float t = (float)(p - a);
    for (int c = 0; c < 2; ++c) out[2 * k + c] = sbuf[2 * a + c] + (sbuf[2 * b + c] - sbuf[2 * a + c]) * t;
  }
  return k;
}
