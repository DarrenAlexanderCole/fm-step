#!/usr/bin/env python3
"""Facebook cover photo: 1640 x 624 (twice the 820 x 312 desktop view). Everything that matters sits in
the centre 1280 x 624 (twice the 640 x 312 area that also shows on phones); the bottom-left corner,
where the profile picture sits on desktop, stays clear.

    python3 tools/fb_cover.py promo/fm-step-facebook-cover.png"""
import os, sys
from playwright.sync_api import sync_playwright
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from promo import dot_title, DOTS  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
NOW = "file://" + os.path.join(ROOT, "docs", "press", "now")
HENRY = "file://" + os.path.join(ROOT, "docs", "press", "collab", "henry-skillz-dsb.png")
W, H, SAFE = 1640, 624, 1280
L = (W - SAFE) // 2          # 180: left edge of the safe area
html = f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>
@font-face {{ font-family:I; src:url("file:///usr/share/fonts/opentype/inter/Inter-Medium.otf"); font-weight:500 }}
@font-face {{ font-family:I; src:url("file:///usr/share/fonts/opentype/inter/Inter-SemiBold.otf"); font-weight:600 }}
* {{ box-sizing:border-box; margin:0 }}
html,body {{ width:{W}px; height:{H}px; overflow:hidden; background:#EFECE4; color:#16150F; font-family:I,sans-serif; position:relative }}
.stripe {{ display:grid; grid-template-columns:repeat(8,1fr); height:14px }}
.stripe span:nth-child(1){{background:#FE2814}} .stripe span:nth-child(2){{background:#FE8C00}} .stripe span:nth-child(3){{background:#E6CC00}}
.stripe span:nth-child(4){{background:#5FD414}} .stripe span:nth-child(5){{background:#0078FE}} .stripe span:nth-child(6){{background:#A028FE}}
.stripe span:nth-child(7){{background:#00C8C8}} .stripe span:nth-child(8){{background:#FE28A0}}
.dots {{ display:grid; grid-template-columns:repeat(16,1fr); gap:8px; width:400px }}
.dots b {{ aspect-ratio:1; border-radius:50%; background:#CFCAB9 }}
.dots b.on:nth-child(4n+1){{background:#0078FE}} .dots b.on:nth-child(4n+2){{background:#FE2814}}
.dots b.on:nth-child(4n+3){{background:#E6CC00}} .dots b.on:nth-child(4n){{background:#FE28A0}}
.label {{ font:500 20px/1 "DejaVu Sans Mono",monospace; color:#57544A; letter-spacing:.05em; text-transform:uppercase }}
.tag {{ font:500 32px/1.25 I; letter-spacing:-.01em }} .tag b {{ color:#4F6B00; font-weight:600 }}
.bezel {{ position:absolute; width:520px; height:400px; background:#1B1C18; border-radius:30px; box-shadow:0 18px 44px rgba(22,21,15,.28) }}
.bezel img {{ position:absolute; left:20px; top:20px; width:480px; height:360px; border-radius:8px; image-rendering:pixelated }}
</style></head><body>
<div class="stripe"><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span></div>
<div style="position:absolute;left:{L + 40}px;top:70px;width:680px">
  <div class="label">Akai MPC Sample · v0.10.1 out now · free</div>
  <div style="margin-top:20px">{dot_title("FM-STEP", 13)}</div>
  <div class="dots" style="margin-top:16px">{DOTS}</div>
  <div class="tag" style="margin-top:26px">Where <b>live performance</b> meets the kinetic energy of the sample-based producer's loop.</div>
  <div style="margin-top:24px;display:flex;align-items:center;gap:14px">
    <img src="{HENRY}" style="width:84px;height:63px;border-radius:8px;object-fit:cover">
    <div class="label" style="color:#16150F;line-height:1.4">Boots with HS Boot<br><span style="color:#FE2814">by Henry Skillz</span></div>
  </div>
</div>
<div class="bezel" style="left:{L + SAFE - 40 - 520}px;top:{(H - 400) // 2 + 7}px"><img src="{NOW}/sub-filter.png"></div>
</body></html>"""
open("/tmp/fbcover.html", "w").write(html)
with sync_playwright() as p:
    b = p.chromium.launch(); pg = b.new_page(viewport={"width": W, "height": H})
    pg.goto("file:///tmp/fbcover.html", wait_until="networkidle"); pg.wait_for_timeout(400)
    pg.screenshot(path=sys.argv[1]); b.close()
print(sys.argv[1])
