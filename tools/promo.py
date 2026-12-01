#!/usr/bin/env python3
"""FM-STEP promo theme: social stills and videos in the press page's look.

    python3 tools/promo.py story  --screen docs/press/media/pickup.gif --caption "Knobs that pick up" --out promo/x.mp4
    python3 tools/promo.py story  --screen docs/press/now/hsboot-menu.png --out promo/x.png
    python3 tools/promo.py card   --screen docs/press/now/hsboot-menu.png --out docs/press/share.png

story = 1080 x 1920 (9:16: Reels, TikTok, Shorts, Stories); square = 1080 x 1080 (feed posts,
Instagram, Facebook, forums); card = 1200 x 630 (link previews on
Facebook, X, Discord, iMessage). The layout comes from tools/promo/theme.html, rendered by Chromium
(Playwright); a GIF or MP4 screen is laid into the bezel with ffmpeg (H.264, 30 fps, loops to --secs)."""
import argparse, os, subprocess, tempfile
from playwright.sync_api import sync_playwright

HERE = os.path.dirname(os.path.abspath(__file__))
HENRY = "file://" + os.path.join(os.path.dirname(HERE), "docs", "press", "collab", "henry-skillz-dsb.png")
TAGLINE = "FM-STEP is where <b>live performance</b> meets the kinetic energy of the sample-based producer's loop."
GLYPHS = {"F": [31, 16, 16, 30, 16, 16, 16], "M": [17, 27, 21, 21, 17, 17, 17], "-": [0, 0, 0, 31, 0, 0, 0],
          "S": [15, 16, 16, 14, 1, 1, 30], "T": [31, 4, 4, 4, 4, 4, 4], "E": [31, 16, 16, 30, 16, 16, 31],
          "P": [30, 17, 17, 30, 16, 16, 16]}  # the app's 5x7 dot-matrix letters (internal/panel Glyph5x7)


def dot_title(text, pitch):
    """FM-STEP in the MPC screen's own dot-matrix letters, as an SVG: lit dots in ink, unlit ones faint."""
    dots, x0 = [], 0
    for ch in text:
        for row, bits in enumerate(GLYPHS[ch]):
            for col in range(5):
                on = bits >> (4 - col) & 1
                cx, cy = (x0 + col + 0.5) * pitch, (row + 0.5) * pitch
                dots.append(f'<circle cx="{cx:.1f}" cy="{cy:.1f}" r="{pitch * 0.42:.1f}" fill="{"#16150F" if on else "#DAD5C7"}"/>')
        x0 += 6
    w, h = (x0 - 1) * pitch, 7 * pitch
    return f'<svg width="{w:.0f}" height="{h:.0f}" viewBox="0 0 {w:.0f} {h:.0f}">{"".join(dots)}</svg>'


DOTS = "".join(f'<b class="{"on" if i in (0, 3, 6, 10, 12) else ""}"></b>' for i in range(16))


def layout(kind, caption, version):
    if kind == "story":
        W, H = 1080, 1920
        sx, sy, sw, sh = 84, 540, 912, 684             # screen: 320x240 at 2.85x
        v = dict(W=W, H=H, STRIPE=18, LABEL=30, TITLE=230, TAG=58, SUB=32, BX=sx - 30, BY=sy - 30, BW=sw + 60, BH=sh + 60,
                 BR=44, SH=24, SH2=60, SX=sx, SY=sy, SW=sw, SHH=sh, DG=10, DW=520, PP=16, PP2=24, PILL=26, PD=14)
        body = f"""
<div class="abs label" style="left:84px;top:96px">FM-STEP · Akai MPC Sample</div>
<div class="abs" style="left:84px;top:160px">{dot_title("FM-STEP", 22)}</div>
<div class="abs label" style="left:84px;top:350px;color:var(--ink)">{caption}</div>
<div class="abs dots" style="left:84px;top:420px">{DOTS}</div>
<div class="abs tag" style="left:84px;top:1300px;width:912px">{TAGLINE}</div>
<div class="abs" style="left:84px;top:1600px;width:912px;display:flex;align-items:center;gap:28px;padding:18px;border-radius:28px;background:#0B0C0A">
  <img src="{HENRY}" style="width:200px;height:150px;border-radius:14px;object-fit:cover">
  <div><div class="label" style="color:#9A978B">Boots with</div>
       <div style="font:600 56px/1.05 var(--body);color:#EEEBE2">HS Boot</div>
       <div style="font:500 34px/1.3 var(--body);color:#EEEBE2">the boot menu by <span style="color:#FE2814">Henry Skillz</span></div></div>
</div>
<div class="abs" style="left:84px;top:1802px"><span class="pill"><i></i>{version}</span></div>
<div class="abs sub" style="left:84px;top:1866px;font-size:26px">github.com/DarrenAlexanderCole/fm-step</div>"""
    elif kind == "square":
        W, H = 1080, 1080
        sx, sy, sw, sh = 180, 262, 720, 540            # screen: 320x240 at 2.25x
        v = dict(W=W, H=H, STRIPE=14, LABEL=22, TITLE=160, TAG=38, SUB=22, BX=sx - 24, BY=sy - 24, BW=sw + 48, BH=sh + 48,
                 BR=36, SH=18, SH2=46, SX=sx, SY=sy, SW=sw, SHH=sh, DG=8, DW=380, PP=12, PP2=18, PILL=20, PD=11)
        body = f"""
<div class="abs label" style="left:64px;top:58px">FM-STEP · Akai MPC Sample</div>
<div class="abs" style="left:64px;top:98px">{dot_title("FM-STEP", 13)}</div>
<div class="abs label" style="left:64px;top:206px;color:var(--ink)">{caption}</div>
<div class="abs" style="right:64px;top:58px;display:flex;align-items:center;gap:16px;padding:12px;border-radius:20px;background:#0B0C0A">
  <img src="{HENRY}" style="width:128px;height:96px;border-radius:10px;object-fit:cover">
  <div><div class="label" style="color:#9A978B">Boots with</div>
       <div style="font:600 34px/1.05 var(--body);color:#EEEBE2">HS Boot</div>
       <div style="font:500 20px/1.3 var(--body);color:#EEEBE2">by <span style="color:#FE2814">Henry Skillz</span></div></div>
</div>
<div class="abs tag" style="left:64px;top:862px;width:952px">{TAGLINE}</div>
<div class="abs" style="left:64px;top:1004px"><span class="pill"><i></i>{version}</span></div>
<div class="abs sub" style="right:64px;top:1012px">github.com/DarrenAlexanderCole/fm-step</div>"""
    else:
        W, H = 1200, 630
        sx, sy, sw, sh = 640, 120, 480, 360            # screen: 320x240 at 1.5x
        v = dict(W=W, H=H, STRIPE=10, LABEL=18, TITLE=120, TAG=27, SUB=18, BX=sx - 18, BY=sy - 18, BW=sw + 36, BH=sh + 36,
                 BR=26, SH=12, SH2=32, SX=sx, SY=sy, SW=sw, SHH=sh, DG=6, DW=300, PP=9, PP2=14, PILL=15, PD=9)
        body = f"""
<div class="abs label" style="left:64px;top:62px">FM-STEP · Akai MPC Sample</div>
<div class="abs" style="left:64px;top:104px">{dot_title("FM-STEP", 12)}</div>
<div class="abs dots" style="left:64px;top:208px">{DOTS}</div>
<div class="abs tag" style="left:64px;top:250px;width:520px">{TAGLINE}</div>
<div class="abs" style="left:64px;top:396px"><span class="pill"><i></i>{version}</span></div>
<div class="abs" style="left:64px;top:452px;display:flex;align-items:center;gap:14px">
  <img src="{HENRY}" style="width:120px;height:90px;border-radius:10px;background:#000;object-fit:cover">
  <div><div class="label" style="color:var(--ink)">Boots with HS Boot</div><div class="sub" style="color:var(--ink)">the boot menu by <b style="font-weight:600">Henry Skillz</b></div></div>
</div>
<div class="abs sub" style="left:64px;top:570px;width:540px">github.com/DarrenAlexanderCole/fm-step</div>"""
    html = open(os.path.join(HERE, "promo", "theme.html")).read()
    for k, val in v.items():
        html = html.replace("{" + k + "}", str(val))
    return html.replace("{BODY}", body), (W, H), (sx, sy, sw, sh)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("kind", choices=["story", "square", "card"])
    ap.add_argument("--screen", required=True, help="PNG, GIF or MP4 of the 320x240 screen (any 4:3 size)")
    ap.add_argument("--caption", default="A groovebox for the MPC Sample")
    ap.add_argument("--version", default="v0.10.1 · experimental release")
    ap.add_argument("--secs", type=float, default=12, help="video length; the screen loops")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    html, (W, H), (sx, sy, sw, sh) = layout(a.kind, a.caption, a.version)
    with tempfile.TemporaryDirectory() as tmp:
        page = os.path.join(tmp, "p.html"); open(page, "w").write(html)
        bg = os.path.join(tmp, "bg.png")
        with sync_playwright() as p:
            b = p.chromium.launch(); pg = b.new_page(viewport={"width": W, "height": H})
            pg.goto("file://" + page, wait_until="networkidle"); pg.wait_for_timeout(800)
            pg.screenshot(path=bg); b.close()
        os.makedirs(os.path.dirname(os.path.abspath(a.out)), exist_ok=True)
        scale = f"scale={sw}:{sh}:flags=neighbor"
        if a.out.endswith(".mp4"):
            ext = os.path.splitext(a.screen)[1].lower()
            src = {".gif": ["-ignore_loop", "0"], ".png": ["-loop", "1"]}.get(ext, ["-stream_loop", "-1"]) + ["-i", a.screen]
            cmd = ["ffmpeg", "-y", "-loglevel", "error", "-loop", "1", "-i", bg] + src + [
                   "-filter_complex", f"[1:v]{scale},fps=30[s];[0:v][s]overlay={sx}:{sy},format=yuv420p[v]",
                   "-map", "[v]", "-t", str(a.secs), "-r", "30", "-c:v", "libx264", "-preset", "veryfast", "-crf", "18",
                   "-movflags", "+faststart", a.out]
        else:
            cmd = ["ffmpeg", "-y", "-loglevel", "error", "-i", bg, "-i", a.screen, "-filter_complex",
                   f"[1:v]{scale}[s];[0:v][s]overlay={sx}:{sy}", "-frames:v", "1", a.out]
        subprocess.run(cmd, check=True)
    print(a.out)


if __name__ == "__main__":
    main()
