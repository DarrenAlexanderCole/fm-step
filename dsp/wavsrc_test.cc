// wavsrc_test.cc (0.16.5): MpSrc / MpFill on the WAVs LISTEN used to refuse
// (44.1 kHz, 24-bit, float, mono, extensible); prints OK
#include <cmath>
#include <cstdio>
#include <vector>
#include "wavsrc.h"

static const double kSR = 48000;

// wav: a sine of hz for secs, written as fmt (1 PCM, 3 float) bits, ch, rate
static bool wav(const char* path, int fmt, int bits, int ch, unsigned rate, double hz, double secs, bool ext) {
  FILE* f = fopen(path, "wb");
  if (!f) return false;
  long n = (long)(secs * rate);
  int bps = bits / 8;
  unsigned data = (unsigned)(n * ch * bps), fsz = ext ? 40 : 16;
  auto u32 = [&](unsigned v) { fwrite(&v, 4, 1, f); };
  auto u16 = [&](unsigned v) { uint16_t x = (uint16_t)v; fwrite(&x, 2, 1, f); };
  fwrite("RIFF", 1, 4, f); u32(4 + 8 + fsz + 8 + 6 + 8 + data); fwrite("WAVE", 1, 4, f);
  fwrite("fmt ", 1, 4, f); u32(fsz);
  u16(ext ? 0xFFFE : fmt); u16(ch); u32(rate); u32(rate * ch * bps); u16(ch * bps); u16(bits);
  if (ext) { u16(22); u16(bits); u32(3); u16(fmt); unsigned char g[14] = {0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xAA, 0, 0x38, 0x9B, 0x71}; fwrite(g, 1, 14, f); }
  fwrite("LIST", 1, 4, f); u32(5); fwrite("abcde\0", 1, 6, f);  // an odd chunk before the data
  fwrite("data", 1, 4, f); u32(data);
  for (long i = 0; i < n; ++i)
    for (int c = 0; c < ch; ++c) {
      double v = 0.5 * sin(2 * M_PI * hz * i / rate);
      if (fmt == 3) { float x = (float)v; fwrite(&x, 4, 1, f); }
      else if (bits == 16) { int16_t x = (int16_t)lrint(v * 32767); fwrite(&x, 2, 1, f); }
      else if (bits == 24) { int32_t x = (int32_t)lrint(v * 8388607); fwrite(&x, 3, 1, f); }
      else if (bits == 8) { unsigned char x = (unsigned char)lrint(128 + v * 127); fwrite(&x, 1, 1, f); }
    }
  fclose(f);
  return true;
}

int main(int argc, char** argv) {
  const char* dir = argc > 1 ? argv[1] : ".";
  struct { int fmt, bits, ch; unsigned rate; bool ext; } t[] = {
      {1, 16, 2, 48000, false}, {1, 16, 2, 44100, false}, {1, 24, 2, 44100, false}, {1, 24, 2, 96000, true},
      {3, 32, 2, 48000, false}, {1, 16, 1, 22050, false}, {1, 8, 1, 44100, false},
  };
  int bad = 0;
  for (auto& c : t) {
    char p[1024];
    snprintf(p, sizeof p, "%s/t_%d_%d_%d_%u.wav", dir, c.fmt, c.bits, c.ch, c.rate);
    if (!wav(p, c.fmt, c.bits, c.ch, c.rate, 1000, 1.0, c.ext)) { printf("can't write %s\n", p); return 1; }
    MpSrc s;
    if (!s.open(p)) { printf("FAIL open %s\n", p); ++bad; continue; }
    double step = (double)s.rate / kSR;
    long total = (long)(s.frames / step);
    if (std::abs(total - 48000) > 2) { printf("FAIL %s: %ld frames at 48k\n", p, total); ++bad; }
    // read it all in blocks as MpReader does, then: a 1 kHz sine at 48 kHz, level 0.5
    std::vector<float> out(2 * (total + 8192));
    static float buf[8192 * 2];
    long at = 0;
    for (;;) {
      long k = MpFill(s, at, std::min(8192L, total - at), step, buf);
      if (k <= 0) break;
      std::copy(buf, buf + 2 * k, out.begin() + 2 * at);
      at += k;
    }
    if (std::abs(at - total) > 2) { printf("FAIL %s: read %ld of %ld\n", p, at, total); ++bad; }
    double err = 0;
    for (long i = 100; i < at - 100; ++i)
      for (int ch = 0; ch < 2; ++ch) err = std::max(err, std::abs(out[2 * i + ch] - 0.5 * sin(2 * M_PI * 1000 * i / 48000.0)));
    double tol = c.bits == 8 ? 0.03 : c.rate < 44100 ? 0.06 : 0.02;
    if (err > tol) { printf("FAIL %s: off by %.4f\n", p, err); ++bad; }
    fclose(s.f);
  }
  MpSrc none;
  if (none.open("/nonexistent.wav")) { printf("FAIL: opened nothing\n"); ++bad; }
  if (!bad) printf("OK\n");
  return bad != 0;
}
