// padchoke_test.cc (0.16.1): PadCuts against the rules; prints OK
#include <cstdio>
#include "padchoke.h"

int main() {
  struct { int a, ga, ra, va, b, gb, rb; bool want; const char* what; } t[] = {
    {4, 0, 0, 1, 4, 0, 0, true, "MONO: a hit cuts its last"},
    {4, 0, 0, 4, 4, 0, 0, false, "POLY: they ring on"},
    {4, 0, 0, 1, 5, 0, 0, false, "no group: other pads ring on"},
    {4, 1, 0, 1, 5, 1, 0, true, "group 1: both cut each other"},
    {4, 1, 0, 1, 5, 2, 0, false, "another group"},
    {4, 1, 0, 1, 128 + 5, 1, 0, false, "another track"},
    {4, 1, 1, 1, 5, 1, 2, true, "MASTER (closed hat) cuts RECEIVE (open hat)"},
    {5, 1, 2, 1, 4, 1, 1, false, "RECEIVE (open hat) never cuts MASTER"},
    {5, 1, 2, 1, 6, 1, 0, false, "RECEIVE cuts no one"},
    {6, 1, 0, 1, 4, 1, 1, false, "nothing cuts a MASTER"},
    {6, 1, 0, 1, 5, 1, 2, true, "BOTH cuts a RECEIVE"},
    {4, 1, 1, 4, 4, 1, 1, false, "a POLY MASTER rings on itself"},
  };
  int bad = 0;
  for (auto& c : t)
    if (PadCuts(c.a, c.ga, c.ra, c.va, c.b, c.gb, c.rb) != c.want) {
      std::printf("FAIL: %s\n", c.what);
      ++bad;
    }
  if (!bad) std::printf("OK\n");
  return bad;
}
