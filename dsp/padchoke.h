// padchoke.h (0.16.1): which sounding pad a hit lets go. Original FM-STEP
// code (GPL-3.0-or-later). Plain, so it is tested on its own
// (cmd/fmstep/v0161_test.go builds dsp/padchoke_test.cc).
//
// A hit on pad a (its MUTE GROUP ga, role ra, voices va) cuts a voice of
// pad b (group gb, role rb):
//   the same pad: when it is MONO (voices 1); POLY lets its hits ring on
//   another pad: in the same group on the same track, unless a is RECEIVE
//   (2: it is cut, it cuts none) or b is MASTER (1: it cuts, nothing cuts it)
#pragma once

static inline bool PadCuts(int a, int ga, int ra, int va, int b, int gb, int rb) {
  if (a == b) return va <= 1;
  return ga > 0 && ga == gb && a / 128 == b / 128 && ra != 2 && rb != 1;
}
