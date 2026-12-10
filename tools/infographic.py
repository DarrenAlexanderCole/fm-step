#!/usr/bin/env python3
"""FM-STEP at a glance: the major highlights as one picture, in the promo theme's look.

    python3 tools/infographic.py portrait  promo/fm-step-highlights.png        # 1080 x 1350 (4:5 feed posts)
    python3 tools/infographic.py landscape promo/fm-step-highlights-wide.png   # 1920 x 1080 (listings, slides, YouTube)

Screens are the app's own renders in docs/press/now/; Henry Skillz's logo comes from docs/press/collab/."""
import os, sys
from playwright.sync_api import sync_playwright

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from promo import dot_title, DOTS  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
NOW = "file://" + os.path.join(ROOT, "docs", "press", "now")
HENRY = "file://" + os.path.join(ROOT, "docs", "press", "collab", "henry-skillz-dsb.png")
VERSION = "v0.14.5 preview"
FONTS = os.environ.get("INTER_DIR", "/usr/share/fonts/opentype/inter")  # Inter-*.otf (the Linux package's place)

TILES = [  # colour, title, lines, screen
    ("--t5", "16 tracks", ["8 synth tracks, 8 instruments, each after a classic: organs, OB, Moog bass, DX7, 3rd Wave",
                           "8 sample tracks, 8 banks of 16 pads each"], "tracks.png"),
    ("--t3", "Sequencer", ["128 patterns of up to 64 steps, parameter locks, swing, chains",
                           "GRID piano roll and drum grid, SONG arranger, MIDI IN"], "grid-notes.png"),
    ("--t1", "Sampling", ["Record the inputs, USB-C or the mix; RTS slices as you tap the pads",
                          "Trim and shape on the real waveform, 1,024 pads"], "rts.png"),
    ("--t8", "Perform", ["8 fader effects under your fingers, mutes and solos",
                         "MIXTAPE records the whole jam to the card"], "effects.png"),
    ("--t4", "See the sound", ["Every page draws what it does: EQ over the live spectrum, filters, waveforms",
                               "Knobs pick up the value, no jumps"], "visualizer.png"),
    ("--t7", "Safe to play", ["Runs from the SD card; nothing is flashed",
                              "SHIFT + STOP: back to stock, or power off; HELP on the MPC"], "exit.png"),
]


def page(kind):
    land = kind == "landscape"
    W, H = (1920, 1080) if land else (1080, 1350)
    cols = 3 if land else 2
    pitch = 13 if land else 12
    tiles = "".join(f"""
<div class="tile" style="--c:var({c})">
  <img src="{NOW}/{img}">
  <div><div class="tt"><i></i>{t}</div>{''.join(f'<p>{ln}</p>' for ln in lines)}</div>
</div>""" for c, t, lines, img in TILES)
    head_w = "auto" if land else "100%"
    return f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>
@font-face {{ font-family: I; src: url("file://{FONTS}/Inter-Regular.otf"); font-weight: 400; }}
@font-face {{ font-family: I; src: url("file://{FONTS}/Inter-Medium.otf"); font-weight: 500; }}
@font-face {{ font-family: I; src: url("file://{FONTS}/Inter-SemiBold.otf"); font-weight: 600; }}
:root {{ --paper:#EFECE4; --paper-2:#E4E0D5; --ink:#16150F; --ink-2:#57544A; --rule:#CFCAB9; --accent:#4F6B00;
  --t1:#FE2814; --t2:#FE8C00; --t3:#E6CC00; --t4:#5FD414; --t5:#0078FE; --t6:#A028FE; --t7:#00C8C8; --t8:#FE28A0;
  --mono:"DejaVu Sans Mono",monospace; }}
* {{ box-sizing:border-box; margin:0 }}
html,body {{ width:{W}px; height:{H}px; overflow:hidden; background:var(--paper); color:var(--ink); font-family:I,sans-serif }}
.stripe {{ display:grid; grid-template-columns:repeat(8,1fr); height:14px }}
.stripe span:nth-child(1){{background:var(--t1)}} .stripe span:nth-child(2){{background:var(--t2)}} .stripe span:nth-child(3){{background:var(--t3)}}
.stripe span:nth-child(4){{background:var(--t4)}} .stripe span:nth-child(5){{background:var(--t5)}} .stripe span:nth-child(6){{background:var(--t6)}}
.stripe span:nth-child(7){{background:var(--t7)}} .stripe span:nth-child(8){{background:var(--t8)}}
.wrap {{ padding:{'44px 64px' if land else '40px 52px'}; display:flex; flex-direction:column; gap:{'26px' if land else '24px'}; height:calc(100% - 14px) }}
.head {{ display:flex; gap:40px; align-items:{'center' if land else 'flex-start'}; flex-direction:{'row' if land else 'column'} }}
.label {{ font:500 18px/1.3 var(--mono); color:var(--ink-2); letter-spacing:.04em; text-transform:uppercase }}
.tag {{ font:500 {'30px' if land else '28px'}/1.25 I; letter-spacing:-.01em; max-width:{'760px' if land else '100%'} }}
.tag b {{ color:var(--accent); font-weight:600 }}
.dots {{ display:grid; grid-template-columns:repeat(16,1fr); gap:7px; width:330px; margin-top:14px }}
.dots b {{ aspect-ratio:1; border-radius:50%; background:var(--rule) }}
.dots b.on:nth-child(4n+1){{background:var(--t5)}} .dots b.on:nth-child(4n+2){{background:var(--t1)}}
.dots b.on:nth-child(4n+3){{background:var(--t3)}} .dots b.on:nth-child(4n){{background:var(--t8)}}
.henry {{ display:flex; align-items:center; gap:22px; background:#0B0C0A; border-radius:22px; padding:14px 22px 14px 14px; color:#EEEBE2 }}
.henry img {{ width:{'150px' if land else '136px'}; height:{'112px' if land else '102px'}; border-radius:12px; object-fit:cover }}
.henry .k {{ font:500 16px/1.3 var(--mono); color:#9A978B; letter-spacing:.05em; text-transform:uppercase }}
.henry .n {{ font:600 38px/1.05 I }}
.henry .n span {{ color:#FE2814 }}
.henry .d {{ font:400 19px/1.35 I; color:#C9C5B8; margin-top:4px }}
.grid {{ display:grid; grid-template-columns:repeat({cols},1fr); gap:{'20px' if land else '18px'}; flex:1 }}
.tile {{ background:#F7F5EF; border:1.5px solid var(--rule); border-radius:20px; padding:16px; display:flex; gap:16px; align-items:center }}
.tile img {{ width:{'208px' if land else '176px'}; height:{'156px' if land else '132px'}; border-radius:10px; background:#0B0C0A; image-rendering:pixelated; flex:none;
            box-shadow:0 0 0 5px #1B1C18 }}
.tile > div {{ margin-left:6px }}
.tt {{ font:600 {'30px' if land else '27px'}/1.1 I; display:flex; align-items:center; gap:10px; margin-bottom:8px }}
.tt i {{ width:14px; height:14px; border-radius:50%; background:var(--c); flex:none }}
.tile p {{ font:400 {'19px' if land else '17.5px'}/1.35 I; color:var(--ink-2); margin-top:4px }}
.foot {{ display:flex; justify-content:space-between; align-items:center; font:500 {'19px' if land else '16px'}/1.3 var(--mono); color:var(--ink-2); white-space:nowrap }}
.pill {{ display:inline-flex; align-items:center; gap:12px; padding:11px 18px; border:1.5px solid var(--rule); border-radius:999px; background:var(--paper-2) }}
.pill i {{ width:11px; height:11px; border-radius:50%; background:var(--t4); display:inline-block }}
</style></head><body>
<div class="stripe"><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span></div>
<div class="wrap">
  <div class="head">
    <div style="flex:none">
      <div class="label">FM-STEP · Akai MPC Sample · at a glance</div>
      <div style="margin-top:14px">{dot_title("FM-STEP", pitch)}</div>
      <div class="dots">{DOTS}</div>
    </div>
    <div style="display:flex;flex-direction:column;gap:18px;width:{head_w};flex:1">
      <div class="tag">A synth and sampler groovebox for the MPC Sample, where <b>live performance</b> meets the kinetic energy of the sample-based producer's loop.</div>
      <div class="henry"><img src="{HENRY}"><div><div class="k">Boots with</div>
        <div class="n">HS Boot <span>by Henry Skillz</span></div>
        <div class="d">FM-STEP sits as a record in his boot menu, next to Stock.</div></div></div>
    </div>
  </div>
  <div class="grid">{tiles}</div>
  <div class="foot"><span class="pill"><i></i>{VERSION} · {'free, open source (GPL-3.0)' if land else 'free · GPL-3.0'} · firmware 1.3.0.12</span>
    <span>github.com/DarrenAlexanderCole/fm-step</span></div>
</div></body></html>""", (W, H)


def main():
    kind, out = sys.argv[1], sys.argv[2]
    html, (W, H) = page(kind)
    tmp = os.path.join("/tmp", f"infographic-{kind}.html")
    open(tmp, "w").write(html)
    with sync_playwright() as p:
        b = p.chromium.launch(); pg = b.new_page(viewport={"width": W, "height": H})
        pg.goto("file://" + tmp, wait_until="networkidle"); pg.wait_for_timeout(500)
        over = pg.evaluate("document.querySelector('.wrap').scrollHeight > document.querySelector('.wrap').clientHeight + 1")
        pg.screenshot(path=out); b.close()
    print(out, (W, H), "OVERFLOW" if over else "fits")


if __name__ == "__main__":
    main()
