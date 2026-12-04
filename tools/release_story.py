#!/usr/bin/env python3
"""Release story for FM-STEP + HS Boot: three 1080 x 1920 (9:16) slides for Instagram and Facebook Stories.

    python3 tools/release_story.py promo/story

Writes release-1.png (the release card, works on its own), release-2.png (power on and pick the record)
and release-3.png (test it and tell us). Screens are the app's own renders, drawn with sharp pixels.
Henry Skillz's artwork credits HS Boot, the boot menu the release card starts in (see docs/press/collab/CREDITS.md)."""
import os, sys
from playwright.sync_api import sync_playwright

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from promo import dot_title  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
NOW = "file://" + os.path.join(ROOT, "docs", "press", "now")
HENRY = "file://" + os.path.join(ROOT, "docs", "press", "collab", "henry-skillz-dsb.png")
VERSION = "v0.10.1"
URL = "github.com/DarrenAlexanderCole/fm-step"
SITE = "darrenalexandercole.github.io"
HSURL = "github.com/Holla-Back-Entertainment/hs-boot-loader"

CSS = """
@font-face { font-family: I; src: url("file:///usr/share/fonts/opentype/inter/Inter-Regular.otf"); font-weight: 400; }
@font-face { font-family: I; src: url("file:///usr/share/fonts/opentype/inter/Inter-Medium.otf"); font-weight: 500; }
@font-face { font-family: I; src: url("file:///usr/share/fonts/opentype/inter/Inter-SemiBold.otf"); font-weight: 600; }
:root { --bg:#0E0F0C; --card:#181915; --ink:#EEEBE2; --ink2:#A9A598; --rule:#2E2F28; --red:#FE2814; --green:#5FD414;
  --t1:#FE2814; --t2:#FE8C00; --t3:#E6CC00; --t4:#5FD414; --t5:#0078FE; --t6:#A028FE; --t7:#00C8C8; --t8:#FE28A0;
  --mono:"DejaVu Sans Mono",monospace; }
* { box-sizing:border-box; margin:0 }
html,body { width:1080px; height:1920px; overflow:hidden; background:var(--bg); color:var(--ink); font-family:I,sans-serif; position:relative }
.stripe { display:grid; grid-template-columns:repeat(8,1fr); height:18px }
.stripe span:nth-child(1){background:var(--t1)} .stripe span:nth-child(2){background:var(--t2)} .stripe span:nth-child(3){background:var(--t3)}
.stripe span:nth-child(4){background:var(--t4)} .stripe span:nth-child(5){background:var(--t5)} .stripe span:nth-child(6){background:var(--t6)}
.stripe span:nth-child(7){background:var(--t7)} .stripe span:nth-child(8){background:var(--t8)}
.top { position:absolute; left:72px; right:72px; top:150px; display:flex; justify-content:space-between; font:500 24px/1 var(--mono); color:var(--ink2); letter-spacing:.06em; text-transform:uppercase }
.live { display:inline-flex; align-items:center; gap:14px; color:var(--ink) } .live i { width:16px; height:16px; border-radius:50%; background:var(--green); box-shadow:0 0 18px var(--green) }
h1 { font:600 84px/1.02 I; letter-spacing:-.03em }
h2 { font:600 64px/1.05 I; letter-spacing:-.02em }
.lede { font:400 34px/1.38 I; color:var(--ink2) }
.bezel { position:absolute; left:120px; width:840px; height:630px; background:#000; border-radius:40px; border:3px solid #2A2B25; box-shadow:0 30px 80px rgba(0,0,0,.6) }
.bezel img { position:absolute; left:16px; top:16px; width:802px; height:592px; border-radius:26px; image-rendering:pixelated; object-fit:cover }
.sig { display:flex; align-items:center; gap:28px; background:#000; border:2px solid #2A2B25; border-radius:30px; padding:20px 30px 20px 20px }
.sig img { width:224px; height:168px; border-radius:16px; object-fit:cover; flex:none }
.k { font:500 22px/1.3 var(--mono); color:var(--ink2); letter-spacing:.06em; text-transform:uppercase }
.hn { font:600 54px/1.05 I; margin-top:6px } .hn span { color:var(--red) }
.x { font:300 64px/1 I; color:var(--ink2) }
.pill { display:inline-flex; align-items:center; gap:14px; padding:16px 24px; border:2px solid var(--rule); border-radius:999px; font:500 24px/1 var(--mono); color:var(--ink) }
.pill i { width:12px; height:12px; border-radius:50%; background:var(--green) }
.foot { position:absolute; left:72px; right:72px; bottom:150px; display:flex; flex-direction:column; gap:10px }
.foot .u { font:600 34px/1.2 I } .foot .s { font:500 24px/1.3 var(--mono); color:var(--ink2) }
.step { display:flex; gap:28px; align-items:flex-start } .step b { width:64px; height:64px; border-radius:50%; background:var(--c); color:#0E0F0C; font:600 32px/64px I; text-align:center; flex:none }
.step div { font:600 38px/1.2 I } .step p { font:400 28px/1.35 I; color:var(--ink2); margin-top:6px }
"""


def page(n, inner):
    return f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>{CSS}</style></head><body>
<div class="stripe"><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span></div>
<div class="top"><span class="live"><i></i>Live · ready to test</span><span>{n} / 3</span></div>
{inner}</body></html>"""


def title():
    return dot_title("FM-STEP", 22).replace("#16150F", "#EEEBE2").replace("#DAD5C7", "#22231E")


def card():
    return page(1, f"""
<div style="position:absolute;left:72px;right:72px;top:236px">{title()}</div>
<div style="position:absolute;left:72px;right:72px;top:424px" class="lede">The synth and sampler groovebox for the <b style="color:var(--ink);font-weight:600">Akai MPC Sample</b>, out now as an experimental release.</div>
<div style="position:absolute;left:72px;top:530px" class="x">×</div>
<div class="sig" style="position:absolute;left:72px;right:72px;top:610px"><img src="{HENRY}">
  <div><div class="k">Boots with HS Boot by</div><div class="hn">Henry <span>Skillz</span></div><div class="k" style="margin-top:10px;text-transform:none;letter-spacing:0;font-size:18px">{HSURL}</div></div></div>
<div class="bezel" style="top:860px"><img src="{NOW}/hsboot-menu.png"></div>
<div class="foot" style="bottom:180px"><div style="display:flex;gap:14px;flex-wrap:wrap;margin-bottom:18px"><span class="pill"><i></i>{VERSION}</span><span class="pill">Free · open source</span><span class="pill">Firmware 1.3.0.12</span></div>
  <div class="u">{URL}</div><div class="s">Download, manual and source · link in bio</div></div>""")


def boot():
    steps = [("--t5", "Copy it to the SD card", "Unzip the release and copy everything to the card's root."),
             ("--t3", "Power on", "Henry's HS Boot menu opens, with FM-STEP next to Stock."),
             ("--t1", "Turn, then push", "Turn the encoder to the FM-STEP record and push to start it."),
             ("--t4", "Play", "SHIFT + 16 LEVELS opens HELP. POWER then B3 switches off.")]
    rows = "".join(f'<div class="step" style="--c:var({c})"><b>{i}</b><div>{a}<p>{t}</p></div></div>' for i, (c, a, t) in enumerate(steps, 1))
    return page(2, f"""
<div style="position:absolute;left:72px;right:72px;top:236px"><h1>Power on.<br>Pick the record.</h1></div>
<div class="bezel" style="top:460px"><img src="{NOW}/hsboot-menu.png"></div>
<div style="position:absolute;left:72px;right:72px;top:1150px;display:flex;flex-direction:column;gap:34px">{rows}</div>
<div class="foot" style="bottom:170px"><div class="s">Nothing is flashed. It runs from the card; Stock is always one pick away.</div></div>""")


def test():
    items = [("--t5", "Sixteen tracks", "8 synths on eight instruments, 8 sample banks of 16 pads"),
             ("--t3", "Patterns and songs", "128 patterns of up to 64 steps, a piano roll and SONG"),
             ("--t8", "Perform", "Fader effects, the mixer and MIXTAPE recording the jam"),
             ("--t1", "Sampling", "Record from the inputs or USB-C, chop and trim every pad")]
    rows = "".join(f'<div class="step" style="--c:var({c})"><b style="width:28px;height:28px;margin-top:10px"></b><div>{a}<p>{t}</p></div></div>' for c, a, t in items)
    return page(3, f"""
<div style="position:absolute;left:72px;right:72px;top:236px"><h1>Try it.<br>Tell us what breaks.</h1>
  <p class="lede" style="margin-top:28px">It's experimental: it works, with rough edges. Use a spare card or back yours up, then put it through its paces.</p></div>
<div class="bezel" style="top:600px;height:500px"><img src="{NOW}/sub-filter.png" style="height:462px;object-position:50% 100%"></div>
<div style="position:absolute;left:72px;right:72px;top:1150px;display:flex;flex-direction:column;gap:26px">{rows}</div>
<div class="foot" style="bottom:170px"><div class="u">{URL}/issues</div><div class="s">Report bugs with the logs from FMSTEP/logs · {SITE}</div></div>""")


def main():
    out = sys.argv[1] if len(sys.argv) > 1 else os.path.join(ROOT, "promo", "story")
    os.makedirs(out, exist_ok=True)
    with sync_playwright() as p:
        b = p.chromium.launch(); pg = b.new_page(viewport={"width": 1080, "height": 1920})
        for i, html in enumerate([card(), boot(), test()], 1):
            path = f"/tmp/release-story-{i}.html"; open(path, "w").write(html)
            pg.goto("file://" + path, wait_until="networkidle"); pg.wait_for_timeout(300)
            dst = os.path.join(out, f"release-{i}.png"); pg.screenshot(path=dst); print(dst)
        b.close()


if __name__ == "__main__":
    main()
