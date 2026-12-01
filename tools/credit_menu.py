#!/usr/bin/env python3
"""The HS Boot menu shot with a credit strip under it, so the picture says whose menu it is.

    python3 tools/credit_menu.py docs/press/now/hsboot-menu.png docs/press/now/hsboot-menu-credit.png

The screen itself is HS Boot's own render, left untouched; the strip below carries Henry Skillz's logo
(docs/press/collab/henry-skillz-dsb.png, from HS Boot) and the credit line."""
import sys
from PIL import Image, ImageDraw, ImageFont

src, out = sys.argv[1], sys.argv[2]
LOGO = "docs/press/collab/henry-skillz-dsb.png"
F = "/usr/share/fonts/opentype/inter/"
menu = Image.open(src).convert("RGB")                     # 640 x 480
W, H, STRIP = menu.width, menu.height, 132
img = Image.new("RGB", (W, H + STRIP), (11, 12, 10))
img.paste(menu, (0, 0))
d = ImageDraw.Draw(img)
d.rectangle([0, H, W, H + 3], fill=(254, 40, 20))         # HS Boot's red rule
logo = Image.open(LOGO).convert("RGBA").resize((136, 102), Image.LANCZOS)
img.paste(logo, (16, H + 18), logo)
small = ImageFont.truetype(F + "Inter-Medium.otf", 15)
big = ImageFont.truetype(F + "Inter-SemiBold.otf", 30)
body = ImageFont.truetype(F + "Inter-Medium.otf", 16)
x = 170
d.text((x, H + 22), "BOOT MENU", font=small, fill=(154, 151, 139))
d.text((x, H + 42), "HS Boot", font=big, fill=(238, 235, 226))
d.text((x + d.textlength("HS Boot ", font=big), H + 42), "by Henry Skillz", font=big, fill=(254, 40, 20))
d.text((x, H + 88), "github.com/Holla-Back-Entertainment/hs-boot-loader", font=body, fill=(154, 151, 139))
img.save(out)
print(out, img.size)
