# FM-STEP promo theme

The press page's look (warm paper, ink, the MPC's dark screen, the eight track colours, FM-STEP in the screen's own dot-matrix letters) at social sizes, with the line:

> FM-STEP is where live performance meets the kinetic energy of the sample-based producer's loop.

| Size | Use | Command |
|---|---|---|
| 1080 × 1920 (9:16) | Reels, TikTok, Shorts, Stories | `python3 tools/promo.py story --screen <gif/png/mp4> --caption "..." --out promo/<name>.mp4` (or `.png`) |
| 1080 × 1080 (1:1) | feed posts: Instagram, Facebook, forums, catalog listings | `python3 tools/promo.py square --screen <gif/png/mp4> --caption "..." --out promo/<name>.mp4` (or `.png`) |
| 1200 × 630 | link previews (Facebook, X, Discord, iMessage) | `python3 tools/promo.py card --screen <png> --out docs/press/share.png` |

`--screen` takes any 4:3 picture or loop of the MPC's screen (the GIFs in `docs/press/media/`, the stills in `docs/press/now/`, or your own screen recording cropped to the screen). `--secs` sets a video's length (default 12 s; the screen loops). Layout and colours: `tools/promo/theme.html`. Needs Playwright (Chromium) and ffmpeg.

Ready-made here (v0.10.1): stories `fm-step-story-pickup.mp4`, `-visualizer.mp4`, `-eq.mp4`, `-menu.png`, `-help.png`; squares `fm-step-square-pickup.mp4`, `-visualizer.mp4`, `-menu.png`; the link card is `docs/press/share.png`; the infographic is `fm-step-highlights.png` (1080 × 1350) and `fm-step-highlights-wide.png` (1920 × 1080), made by `python3 tools/infographic.py portrait|landscape <out.png>`.

Videos for sites that take a link: GitHub's raw links download instead of playing, so use the GitHub Pages copies, e.g. `https://darrenalexandercole.github.io/fm-step/press/media/video/fm-step-square-pickup.mp4`.

Credit line to use with posts: *Boots with HS Boot by Henry Skillz* (github.com/Holla-Back-Entertainment/hs-boot-loader).

## Release story (9:16)

`promo/story/release-1.png` is the release card on its own (FM-STEP × HS Boot by Henry Skillz, live and ready to test); `release-2.png` (power on, pick the record) and `release-3.png` (try it, tell us what breaks) follow it. Rebuild with `python3 tools/release_story.py promo/story`.
