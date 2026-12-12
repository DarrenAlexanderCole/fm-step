// recplace_test.cc (0.16.6): RecPlace against the jam that clumped: quarter
// notes hit on the beat as heard, reaching the engine late by a frame of the
// UI (20-80 ms, varying) plus the output buffer; prints OK
#include <cstdio>
#include <cstdlib>
#include "recplace.h"

static double none(int) { return 0; }

int main() {
  int bad = 0;
  auto want = [&](const char* what, RecSpot r, int step, bool ahead) {
    if (r.step != step || r.ahead != ahead) { printf("FAIL %s: step %d ahead %d, want %d %d\n", what, r.step, r.ahead, step, ahead); ++bad; }
  };
  // on the step playing now, a little after it
  want("just after", RecPlace(4.2, 4, 4, 32, none), 4, false);
  // just before the next step: it goes there, and that step plays it
  want("just before the next", RecPlace(4.8, 4, 4, 32, none), 5, true);
  // came in late: the step before
  want("late, the step before", RecPlace(3.3, 4, 4, 32, none), 3, false);
  // at a fast tempo a late hit can be two steps back
  want("two back", RecPlace(1.9, 4, 4, 32, none), 2, false);
  // across the loop: step 0 playing, the hit belongs to the last step
  want("across the loop", RecPlace(31.9 + 32, 64, 0, 32, none), 0, false);
  want("before the loop", RecPlace(31.2 + 32, 64, 0, 32, none), 31, false);
  // never further ahead than the next step
  want("not past the next", RecPlace(6.0, 4, 4, 32, none), 5, true);
  // swing: step 5 (odd) pushed late by 0.3: a hit at 5.2 is nearer step 5
  want("swing", RecPlace(5.2, 5, 5, 32, [](int s) { return s % 2 ? 0.3 : 0.0; }), 5, false);
  // the jam: 136 BPM (9.07 steps a second), quarter notes on steps 0, 4, 8 ...
  // as heard; each reaches the engine 20 ms (buffer) + 20-80 ms (UI) late.
  // With the age known (the fix) every one lands on its beat; without, they
  // spread over two steps (the clumping).
  const double sps = 136 * 4 / 60.0;
  srand(7);
  int spread = 0;
  for (int b = 0; b < 64; ++b) {
    const double hit = 4.0 * b + (rand() % 30 - 15) / 1000.0 * sps;  // played +-15 ms
    const double ui = (20 + rand() % 61) / 1000.0, buf = 0.020;
    const double pos = hit + (ui + buf) * sps;  // where the engine is when it arrives
    const long k = (long)pos;
    const RecSpot fixed = RecPlace(pos - (ui + buf) * sps, k, (int)(k % 64), 64, none);
    if (fixed.step != (4 * b) % 64) { printf("FAIL beat %d: step %d\n", b, fixed.step); ++bad; }
    const RecSpot old = RecPlace(pos, k, (int)(k % 64), 64, none);
    spread += old.step != (4 * b) % 64;
  }
  if (spread < 8) { printf("FAIL: the old placement should miss beats here (%d)\n", spread); ++bad; }
  if (!bad) printf("OK\n");
  return bad != 0;
}
