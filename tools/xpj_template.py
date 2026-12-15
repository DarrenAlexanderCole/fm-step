#!/usr/bin/env python3
"""Makes cmd/fmstep/xpj_template.json.gz, the stock project FM-STEP's XPJ export
starts from, out of a project saved by the MPC Sample itself (firmware 1.3.0.12).

    python3 tools/xpj_template.py "TEST XPJ/bbbbbbbbbb.xpj"

Everything the export doesn't fill stays exactly as the MPC wrote it. What is
cleared: the samples, every pad (each becomes a copy of an empty one), the
notes, and all sequences but one (the export clones it per pattern).
"""
import copy, gzip, json, sys

src = sys.argv[1]
out = sys.argv[2] if len(sys.argv) > 2 else "cmd/fmstep/xpj_template.json.gz"
raw = gzip.open(src).read().decode()
head, body = raw.split("\n", 5)[:5], raw.split("\n", 5)[5]
assert head[0] == "ACVS", head
d = json.loads(body)
p = d["data"]
p["samples"] = []
drum = next(t for t in p["tracks"] if t["program"]["type"] == 0)
drum["samples"] = []
ins = drum["program"]["drum"]["instruments"]
empty = next(i for i in ins if not i["layersv"][0]["sampleName"])
empty = copy.deepcopy(empty)
empty["mixable"]["mute"] = False
drum["program"]["drum"]["instruments"] = [copy.deepcopy(empty) for _ in ins]
seq = p["sequences"][0]
seq["key"] = 0
for row in seq["value"]["trackClipMaps"]:
    for c in row:
        c["value"]["eventList"]["events"] = []
p["sequences"] = [seq]
p["currentSequence"] = 0
p["currentTrackIndex"] = 0
json.dump(d, gzip.open(out, "wt"), separators=(",", ":"))
print(out, "from", src, "firmware", head[1])
