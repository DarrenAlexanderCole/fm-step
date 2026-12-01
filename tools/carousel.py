#!/usr/bin/env python3
"""Instagram carousel for FM-STEP: 1080 x 1350 (4:5) slides in the promo theme's look.

    python3 tools/carousel.py promo/carousel

Writes 01.png … 08.png. Screens are the app's own renders (docs/press/now/), drawn 3x with sharp pixels."""
import os, sys
from playwright.sync_api import sync_playwright

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from promo import dot_title, DOTS  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
NOW = "file://" + os.path.join(ROOT, "docs", "press", "now")
HENRY = "file://" + os.path.join(ROOT, "docs", "press", "collab", "henry-skillz-dsb.png")
VERSION = "v0.10.1"
URL = "github.com/DarrenAlexanderCole/fm-step"

# (colour, kicker, headline, body, screen)
SLIDES = [
    None,  # cover
    ("--t5", "16 tracks", "Synths and samples together",
     "Tracks 1–8 are synths on eight instruments: FM, wavetable, granular, subtractive and more. Tracks 9–16 are 16-pad sample banks.", "tracks.png"),
    ("--t3", "Sequencer", "128 patterns, 64 steps, a song",
     "Parameter locks, swing and chains. GRID is a piano roll for synths and a drum grid for samples; SONG arranges the whole track.", "grid-notes.png"),
    ("--t1", "Sampling", "Record it, chop it, shape it",
     "Sample the inputs, USB-C or the mix, up to 5 minutes. Chop loops, load kits, and trim, tune and filter every pad.", "trim.png"),
    ("--t8", "Perform", "Effects under your fingers",
     "Eight fader effects from any screen, mutes and solos, and the MIXTAPE recording the whole jam to the card.", "effects.png"),
    ("--t4", "See the sound", "Every knob draws what it does",
     "EQ over the live spectrum, filter curves, waveforms. Knobs pick up the value instead of jumping.", "eq.png"),
    ("henry", "Boots with", "HS Boot by Henry Skillz",
     "Power on and FM-STEP sits as a record in Henry's boot menu, next to Stock. Pick it and play.", "hsboot-menu.png"),
    None,  # get it
]
N = len(SLIDES)

CSS = """
@font-face { font-family: I; src: url("file:///usr/share/fonts/opentype/inter/Inter-Regular.otf"); font-weight: 400; }
@font-face { font-family: I; src: url("file:///usr/share/fonts/opentype/inter/Inter-Medium.otf"); font-weight: 500; }
@font-face { font-family: I; src: url("file:///usr/share/fonts/opentype/inter/Inter-SemiBold.otf"); font-weight: 600; }
:root { --paper:#EFECE4; --paper-2:#E4E0D5; --ink:#16150F; --ink-2:#57544A; --rule:#CFCAB9; --accent:#4F6B00;
  --t1:#FE2814; --t2:#FE8C00; --t3:#E6CC00; --t4:#5FD414; --t5:#0078FE; --t6:#A028FE; --t7:#00C8C8; --t8:#FE28A0; --red:#FE2814;
  --mono:"DejaVu Sans Mono",monospace; }
* { box-sizing:border-box; margin:0 }
html,body { width:1080px; height:1350px; overflow:hidden; background:var(--paper); color:var(--ink); font-family:I,sans-serif; position:relative }
.stripe { display:grid; grid-template-columns:repeat(8,1fr); height:16px }
.stripe span:nth-child(1){background:var(--t1)} .stripe span:nth-child(2){background:var(--t2)} .stripe span:nth-child(3){background:var(--t3)}
.stripe span:nth-child(4){background:var(--t4)} .stripe span:nth-child(5){background:var(--t5)} .stripe span:nth-child(6){background:var(--t6)}
.stripe span:nth-child(7){background:var(--t7)} .stripe span:nth-child(8){background:var(--t8)}
.top { position:absolute; left:60px; right:60px; top:52px; display:flex; justify-content:space-between; font:500 22px/1 var(--mono); color:var(--ink-2); letter-spacing:.05em; text-transform:uppercase }
.kicker { display:flex; align-items:center; gap:14px; font:500 26px/1 var(--mono); text-transform:uppercase; letter-spacing:.05em; color:var(--ink-2) }
.kicker i { width:20px; height:20px; border-radius:50%; background:var(--c) }
h1 { font:600 64px/1.05 I; letter-spacing:-.02em; margin-top:20px }
.body { font:400 30px/1.38 I; color:var(--ink-2); margin-top:20px }
.bezel { position:absolute; left:48px; width:984px; height:744px; background:#1B1C18; border-radius:40px; box-shadow:0 22px 56px rgba(22,21,15,.28) }
.bezel img { position:absolute; left:12px; top:12px; width:960px; height:720px; border-radius:30px; image-rendering:pixelated }
.foot { position:absolute; left:60px; right:60px; bottom:52px; display:flex; justify-content:space-between; align-items:center; font:500 21px/1 var(--mono); color:var(--ink-2) }
.pill { display:inline-flex; align-items:center; gap:12px; padding:13px 20px; border:1.5px solid var(--rule); border-radius:999px; background:var(--paper-2) }
.pill i { width:12px; height:12px; border-radius:50%; background:var(--t4); display:inline-block }
.dots { display:grid; grid-template-columns:repeat(16,1fr); gap:9px; width:440px }
.dots b { aspect-ratio:1; border-radius:50%; background:var(--rule) }
.dots b.on:nth-child(4n+1){background:var(--t5)} .dots b.on:nth-child(4n+2){background:var(--t1)}
.dots b.on:nth-child(4n+3){background:var(--t3)} .dots b.on:nth-child(4n){background:var(--t8)}
.tag { font:500 40px/1.24 I; letter-spacing:-.01em }
.tag b { color:var(--accent); font-weight:600 }
.henry { display:flex; align-items:center; gap:22px; background:#0B0C0A; border-radius:24px; padding:16px 26px 16px 16px; color:#EEEBE2 }
.henry img { width:160px; height:120px; border-radius:12px; object-fit:cover }
.hk { font:500 18px/1.3 var(--mono); color:#9A978B; letter-spacing:.05em; text-transform:uppercase }
.hn { font:600 40px/1.05 I } .hn span { color:var(--red) }
"""


def shell(n, inner, foot=True):
    f = f'<div class="foot"><span class="pill"><i></i>{VERSION} · free · open source</span><span>{"Swipe →" if n < N else URL}</span></div>' if foot else ""
    return f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>{CSS}</style></head><body>
<div class="stripe"><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span></div>
<div class="top"><span>FM-STEP · Akai MPC Sample</span><span>{n} / {N}</span></div>
{inner}{f}</body></html>"""


def cover():
    return shell(1, f"""
<div style="position:absolute;left:60px;top:112px">{dot_title("FM-STEP", 18)}</div>
<div class="dots" style="position:absolute;left:60px;top:254px">{DOTS}</div>
<div class="tag" style="position:absolute;left:60px;right:60px;top:300px">A synth and sampler groovebox for the MPC Sample, where <b>live performance</b> meets the kinetic energy of the sample-based producer's loop.</div>
<div class="bezel" style="top:472px"><img src="{NOW}/sub-filter.png"></div>""")


def feature(n, c, kicker, head, body, img):
    dot = "var(--red)" if c == "henry" else f"var({c})"
    extra = ""
    top = 472
    if c == "henry":
        extra = f"""<div class="henry" style="position:absolute;left:60px;right:60px;top:1076px">
  <img src="{HENRY}"><div><div class="hk">The boot menu by</div><div class="hn">Henry <span>Skillz</span></div>
  <div style="font:400 20px/1.35 I;color:#C9C5B8;margin-top:6px">github.com/Holla-Back-Entertainment/hs-boot-loader</div></div></div>"""
        top = 300
    return shell(n, f"""
<div style="position:absolute;left:60px;right:60px;top:112px;--c:{dot}">
  <div class="kicker"><i></i>{kicker}</div><h1>{head}</h1>
  {'' if c == 'henry' else f'<div class="body">{body}</div>'}
</div>
<div class="bezel" style="top:{top}px{';width:744px;height:744px;left:168px' if False else ''}"><img src="{NOW}/{img}"></div>{extra}""",
                 foot=True)


def last():
    rows = [("--t4", "Free and open source", "GPL-3.0, on GitHub"),
            ("--t5", "Runs from the SD card", "Nothing is flashed; SHIFT + STOP, STOP goes back to stock"),
            ("--t3", "Firmware 1.3.0.12", "Any other firmware simply starts the stock software"),
            ("--t8", "Manual and HELP", "A full PDF manual, and SHIFT + 16 LEVELS on the MPC")]
    items = "".join(f"""<div style="display:flex;gap:20px;align-items:flex-start;--c:var({c})"><i style="width:22px;height:22px;border-radius:50%;background:var(--c);flex:none;margin-top:10px"></i>
<div><div style="font:600 40px/1.15 I">{a}</div><div style="font:400 28px/1.35 I;color:var(--ink-2);margin-top:4px">{b}</div></div></div>""" for c, a, b in rows)
    return shell(N, f"""
<div style="position:absolute;left:60px;right:60px;top:112px">
  <div class="kicker" style="--c:var(--t4)"><i></i>Out now · {VERSION}</div><h1 style="font-size:76px">Get FM-STEP</h1>
</div>
<div style="position:absolute;left:60px;right:60px;top:340px;display:flex;flex-direction:column;gap:44px">{items}</div>
<div style="position:absolute;left:60px;right:60px;top:1000px;background:#0B0C0A;color:#EEEBE2;border-radius:24px;padding:30px 34px">
  <div class="hk">Download, manual and source</div>
  <div style="font:600 36px/1.2 I;margin-top:10px">{URL}</div>
  <div style="font:500 24px/1.3 I;color:#C9C5B8;margin-top:10px">Boots with HS Boot by <span style="color:var(--red)">Henry Skillz</span> · link in bio</div>
</div>""")


def main():
    out = sys.argv[1]
    os.makedirs(out, exist_ok=True)
    pages = []
    for i, s in enumerate(SLIDES, 1):
        pages.append(cover() if i == 1 else last() if i == N else feature(i, *s))
    with sync_playwright() as p:
        b = p.chromium.launch(); pg = b.new_page(viewport={"width": 1080, "height": 1350})
        for i, html in enumerate(pages, 1):
            path = f"/tmp/carousel-{i}.html"; open(path, "w").write(html)
            pg.goto("file://" + path, wait_until="networkidle"); pg.wait_for_timeout(300)
            pg.screenshot(path=os.path.join(out, f"{i:02d}.png")); print(os.path.join(out, f"{i:02d}.png"))
        b.close()


if __name__ == "__main__":
    main()
