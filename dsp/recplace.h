// recplace.h (0.16.6): which step a live-recorded hit goes on.
// at: where the hit was, in 1/16 steps since PLAY (the sequencer's place less
// how long ago the pad was hit and what the output buffer still holds);
// cur_k / cur_step: the step playing now (it has fired) in absolute steps and
// in the pattern of len steps; swing(step): that step's swing offset. The
// hit goes on the nearest step, from the ones already played this pass up to
// the next one (it can't go further ahead: the sequencer isn't there yet).
// ahead: that step hasn't fired yet (it will play the note itself).
#pragma once
#include <cmath>

struct RecSpot { int step; double t; bool ahead; };

template <typename Swing>
static inline RecSpot RecPlace(double at, long cur_k, int cur_step, int len, Swing swing) {
  RecSpot best{cur_step, (double)cur_k + swing(cur_step), false};
  double bd = 1e9;
  const long kb = (long)std::floor(at);
  for (long k = kb - 1; k <= kb + 2; ++k) {
    if (k > cur_k + 1 || k < 0 || k <= cur_k - len) continue;
    const int st = (int)(((cur_step + (k - cur_k)) % len + len) % len);
    const double tk = k + swing(st);
    const double d = std::fabs(at - tk);
    if (d < bd) { bd = d; best = {st, tk, k == cur_k + 1}; }
  }
  return best;
}
