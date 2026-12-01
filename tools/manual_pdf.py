"""Render docs/MANUAL.md (with docs/CONTROLS.md as Part 3) to a PDF.

    python3 tools/manual_pdf.py docs/FM-STEP-manual.pdf

Also writes docs/manual.html next to the markdown so the images resolve.
"""
import os, re, sys
import markdown
from playwright.sync_api import sync_playwright

here = os.path.dirname(os.path.abspath(__file__))
docs = os.path.abspath(os.path.join(here, "..", "docs"))

man = open(os.path.join(docs, "MANUAL.md"), encoding="utf-8").read()
ctl = open(os.path.join(docs, "CONTROLS.md"), encoding="utf-8").read()
ctl = ctl.split("\n", 1)[1]                                   # drop its own title
ctl = re.sub(r"^(#{2,5}) ", lambda m: "#" + m.group(1) + " ", ctl, flags=re.M)  # one level down
man = man.replace("{{CONTROLS}}", ctl.strip())

body = markdown.markdown(man, extensions=["tables", "fenced_code", "toc", "sane_lists"])
css = """
@font-face{font-family:Inter;src:local('Inter'),local('Inter Regular')}
body{font-family:Inter,'DejaVu Sans',sans-serif;font-size:11pt;line-height:1.5;color:#16161a;
     max-width:780px;margin:0 auto;padding:0 8px}
h1{font-size:28pt;margin:0 0 4px;letter-spacing:-.5px}
h2{font-size:18pt;margin:34px 0 8px;padding-top:10px;border-top:3px solid #ff5a1f;break-before:page}
h1+p+p+p+blockquote+hr+h2{break-before:auto}
h3{font-size:13pt;margin:22px 0 6px;color:#0b7285}
h4{font-size:11.5pt;margin:16px 0 4px}
p,li{orphans:3;widows:3}
img{display:block;max-width:420px;width:100%;margin:10px 0;border-radius:6px;
    image-rendering:pixelated;box-shadow:0 2px 10px rgba(0,0,0,.18)}
table{border-collapse:collapse;width:100%;margin:8px 0 14px;font-size:9.5pt}
th,td{border:1px solid #d8d8de;padding:5px 7px;vertical-align:top;text-align:left}
th{background:#f1f1f4}
tr,img,pre,blockquote{break-inside:avoid}
code,pre{font-family:'DejaVu Sans Mono',monospace;font-size:9.5pt}
pre{background:#16161a;color:#f1f1f4;padding:10px 12px;border-radius:6px}
blockquote{margin:12px 0;padding:8px 14px;background:#fff4ee;border-left:4px solid #ff5a1f}
hr{border:0;margin:0}
a{color:#0b7285}
"""
html = f"""<!doctype html><html><head><meta charset="utf-8"><title>FM-STEP manual</title>
<style>{css}</style></head><body>{body}</body></html>"""
out_html = os.path.join(docs, "manual.html")
open(out_html, "w", encoding="utf-8").write(html)

with sync_playwright() as p:
    b = p.chromium.launch()
    pg = b.new_page()
    pg.goto("file://" + out_html, wait_until="networkidle")
    pg.pdf(path=sys.argv[1], format="Letter", print_background=True,
           margin={"top": "0.6in", "bottom": "0.7in", "left": "0.6in", "right": "0.6in"},
           display_header_footer=True, header_template="<span></span>",
           footer_template='<div style="font-size:8px;width:100%;text-align:center;color:#888">'
                           'FM-STEP manual · v0.10.1 · <span class="pageNumber"></span> / <span class="totalPages"></span></div>')
    b.close()
print("wrote", sys.argv[1])
