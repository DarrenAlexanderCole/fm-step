# FM-STEP promo theme

The press page's look (warm paper, ink, the MPC's dark screen, the eight track colours, FM-STEP in the screen's own dot-matrix letters) at social sizes, with the line:

> FM-STEP is where live performance meets the kinetic energy of the sample-based producer's loop.

| Size | Use | Command |
|---|---|---|
| 1080 × 1920 (9:16) | Reels, TikTok, Shorts, Stories | `python3 tools/promo.py story --screen <gif/png/mp4> --caption "..." --out promo/<name>.mp4` (or `.png`) |
| 1200 × 630 | link previews (Facebook, X, Discord, iMessage) | `python3 tools/promo.py card --screen <png> --out docs/press/share.png` |

`--screen` takes any 4:3 picture or loop of the MPC's screen (the GIFs in `docs/press/media/`, the stills in `docs/press/now/`, or your own screen recording cropped to the screen). `--secs` sets a video's length (default 12 s; the screen loops). Layout and colours: `tools/promo/theme.html`. Needs Playwright (Chromium) and ffmpeg.

Ready-made here: `fm-step-story-pickup.mp4`, `fm-step-story-visualizer.mp4`, `fm-step-story-eq.mp4`, `fm-step-story-menu.png`.

Credit line to use with posts: *Boots with HS Boot by Henry Skillz* (github.com/Holla-Back-Entertainment/hs-boot-loader).
