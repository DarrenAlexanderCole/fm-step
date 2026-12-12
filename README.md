# FM-STEP

**A synth and sampler groovebox that runs on the Akai MPC Sample.** Eight synth tracks, eight sample tracks, a step sequencer with a piano roll and a song arranger, live performance effects, and an interface that draws the sound as you play. It launches from the SD card next to the stock firmware: nothing is flashed, and the normal MPC is always one exit away.

![Knob pick-up: K2's marker travels to the CUTOFF value, catches it, and the value follows the knob](docs/press/media/pickup.gif)
![FM-STEP as a record in HS Boot's menu, next to Stock. Boot menu: HS Boot by Henry Skillz](docs/press/now/hsboot-menu-credit.png)

> **Experimental release v0.16.5, with HS Boot by Henry Skillz.** One card zip for the MPC Sample on stock firmware **1.3.0.12**: power on, pick FM-STEP in [HS Boot](https://github.com/Holla-Back-Entertainment/hs-boot-loader)'s menu, play. FM-STEP works and is played every day, but it is young: expect rough edges and use a spare card. It has been tested on one MPC Sample; on any other firmware the launcher steps aside and the stock software starts. Unofficial: not affiliated with or endorsed by Akai Professional or inMusic.

**New in 0.12:** **USB LINK** (GLOBAL › USB LINK): plug the MPC into a computer by USB-C and open http://192.168.155.1:8080 to see the screen (for Zoom or OBS), read the logs, copy samples and whole folders on and off the card (**FILES**), and install updates without taking the card out. **MIXTAPE** takes are named with the date and time, listed newest first, and recorded clean: what you hear is what goes on the card, with the app's EQ, a −1 dB limiter and a TOO HOT meter. Projects keep their sample pads, and you can name them or start a new one with the pads cleared. **FM-STEP DRUMS** is an original 16-sound kit FM-STEP makes on the card. SAMPLE SELECT takes the whole sample. In STEPS each chop gets its own steps, and K2 moves the view when zoomed in on TRIM or RTS. **KEY** moves the instrument tracks to the new key.

**New in 0.11:** every sample track now has **8 banks of 16 pads** (128 pads, PAD BANK pages A–H), with mute groups across the whole track. **RTS slicing on a pad:** from TRIM, press left and play the sound from pad 1, then tap empty pads to cut it in time. Every slice stays on its own pad, so you can jam on them, and past pad 16 the next bank comes up. To place a mark exactly, zoom in on the real waveform, grab START or END with K1 / K3, move it with the encoder and push to set it. SEND copies a slice to any pad, and ERASE + pad clears one. **Fine tempo:** SHIFT + DATA on TAP TEMPO sets BPM in steps of 0.01 (e.g. 120.84). Plus GLOBAL MUTE GROUPS, SNAP for RTS, and STOP ends a take.

![RTS on a pad: slices cut in time, each on its own pad](docs/press/now/rts-slices.png)
![Zoomed 32x on a drum hit: START grabbed and moved onto the attack](docs/press/now/rts-zoom-mark.png)

**New in 0.16:** the sampler rebuilt for live capture. RTS cuts land on the hit you heard (SNAP HIT); one set of CUT knobs (K1 START · K2 ZOOM · K3 END) on SAMPLE SELECT, TRIM and the CUT editor; **MAKE** chops a sound on its hits, in equal parts or on a note grid; pads get VOICES (MONO / POLY) and choke roles (MASTER / RECEIVE); SAMPLE IN starts on the next bar or the first hit; every knob picks up; **EXPORT** saves a project as a folder with copies of its samples. **New in 0.15:** eight new instruments after classic hardware, the MPC's cores sharing the work, oversampling, and one shared room. The full list is in [`CHANGELOG.md`](CHANGELOG.md).

**📖 The manual:** [`FM-STEP-manual.pdf`](docs/FM-STEP-manual.pdf) (getting started, a first session in 15 steps, every control, safety), also as [`docs/MANUAL.md`](docs/MANUAL.md). Quick reference: [`docs/CONTROLS.md`](docs/CONTROLS.md). On the MPC: SHIFT + 16 LEVELS opens HELP.

**Press page and build log** (features, screens, test reports, every build): [`docs/press`](docs/press/index.html), also at `https://darrenalexandercole.github.io/fm-step/press/` once GitHub Pages is on. Full history: [`CHANGELOG.md`](CHANGELOG.md).

## What it does

![FM-STEP at a glance (v0.14.5 preview): 16 tracks with eight instruments after classic synths, sequencer, sampling with RTS, performance, see the sound, safe to play; boots with HS Boot by Henry Skillz](docs/press/media/fm-step-highlights-wide.png)

- **Synths (tracks 1–8):** eight instruments written for FM-STEP: ADDITIVE, SUBTRACTIVE, BASS, NOISE, GRANULAR, MONO SYNTH, FM SYNTH and WAVETABLE, each with its own controls and factory sounds. Every track has gain and compressor, LFO, envelope, sub oscillator and drive filter, and a 3-band EQ that goes from +18 dB to a DJ-style kill. The classic Plaits-based sounds (Mutable Instruments) are still in the sound banks.
- **Samples (tracks 9–16):** each sample track has 8 banks of 16 pads (128 pads). Record from the rear inputs, from a phone or computer over USB-C, or from FM-STEP's own mix (up to 5 minutes, with input EQ, and the key and BPM it hears). Chop loops (even slices, on the hits, your own markers, or cut them in time on the pads with RTS), load folders as kits, and shape each pad: four play modes, trim with a zoomable waveform, tune, play a pad across the keys (chords too), EQ, filter, modulation, delay and reverb, and mute groups.
- **Sequencer:** 128 patterns (banks A–H) of up to 64 steps. Up to 7 notes per step, pitch, velocity, length and timing per step, parameter locks, swing, chains, live recording of notes and knob moves, note repeat, and undo / redo. **GRID** is a piano roll for synths and a drum grid for samples. **SONG** arranges patterns into a song of up to 64 sections that stops at its end, so a whole track records in one take.
- **Performance:** eight fader effects (low pass, high pass, slicer, stutter, delay, reverb, pan, volume), each with a second setting on the DATA encoder. Track and pad mutes and solos, two-step STOP (let the echoes ring, then silence), and the **MIXTAPE**, which records everything you hear to the card.
- **Mix:** a mixer with level, pan and two sends, a master bus with compressor and limiter, and global dub delay, reverb, warmth and tape. Audio goes out and in over USB-C.
- **Interface:** every page draws what it does to the sound: EQ over the track's live spectrum, filter curves, envelopes, waveforms. Knobs pick up the value instead of jumping, and show where they are and which way to turn. The visualizer shows the mix as a moving landscape of its last two seconds, with live loudness (LUFS), peak, punch, stereo width and low / mid / high balance.
- **Safety:** firmware and file-hash checks before launch, a supervisor with watchdog and crash restart, a circuit breaker that falls back to stock, and projects autosaved to the card. See [`docs/RECOVERY.md`](docs/RECOVERY.md).

![GRID: the piano roll](docs/press/now/grid-notes.png)
![EQ: cutting the low band, drawn over the live spectrum](docs/press/media/eq.gif)
![The visualizer: the mix as a landscape, with loudness, punch and stereo readings](docs/press/media/visualizer.gif)
![SONG: the arranger, with each track's lanes under the sections](docs/press/now/song.png)

## Install (players)

1. Download `fm-step-0.16.5-experimental-mpc-sample-1.3.zip` from the [Releases](../../releases) page and check it against its `.sha256` file. (Already running FM-STEP 0.12 or later? Install it over the cable instead: GLOBAL › USB LINK, then drop the zip on http://192.168.155.1:8080/update.)
2. **Use a spare exFAT SD card** (or back yours up). Unzip and copy everything to the root of the card, keeping the `autorun` and `FMSTEP` folders as they are.
3. Insert the card and power on. **HS Boot**, Henry Skillz's boot menu, appears: turn the encoder or tap a pad to pick **FM-STEP**, push the encoder to start it. **Stock** starts the normal MPC. (If the MPC is plugged into a computer by USB-C when it powers on, the card's autorun doesn't run, so unplug it first.)
4. **Help:** SHIFT + 16 LEVELS opens a quick reference on the MPC (it also opens once on the first start).
5. **Exit to stock:** SHIFT + STOP, then STOP. FM-STEP saves and restarts the MPC, and the menu comes back.
6. **Switching off:** in the menu, press **POWER**, then **B3** to confirm (or pick Stock and switch off as usual). Emergency: hold POWER until off, remove the card, power on.

Full steps: [`docs/INSTALL.md`](docs/INSTALL.md). Controls: [`docs/CONTROLS.md`](docs/CONTROLS.md). Tested firmware: [`docs/COMPATIBILITY.md`](docs/COMPATIBILITY.md).

## Build (developers)

The Go parts (UI app, supervisor) cross-compile anywhere; the C++ sound engine builds natively on arm64 Linux. On an Apple Silicon Mac with Docker Desktop, one command does everything:

```sh
./build-on-mac.sh            # = docker (linux/arm64): make release
# -> dist/fm-step-<version>-experimental-mpc-sample-1.3.zip (+ .sha256)
```

`make release` also fetches HS Boot at a pinned commit and builds it from its source for the release card (its program unchanged; only the Stock cover from its artwork); `make release-plain` builds FM-STEP alone, started by the stock autorun question. Details, reproducibility notes and the offline renderer (audition the engine on a computer): [`docs/BUILD.md`](docs/BUILD.md).

## How it works

```
MPC boot → HS Boot menu → FM-STEP entry (autorun/os/fm-step/start.sh)
  → launcher (firmware + hash checks, copies to RAM)
  → fmstep-supervisor (stops the stock app, watchdog, restores stock on exit / crash)
    → fmstep-app (Go: UI, sequencer state, pads, knobs, screen)
      → fmstep-dsp (C++: synths, sampler, effects, sequencer clock, audio, spectrum)
```

Nothing is written outside RAM and the SD card. Layout: `cmd/` (app, supervisor, lab tools), `internal/` (gfx drawing kit, panel/DRM screen, controls, sequencer, sounds), `dsp/` (sound engine), `launcher/`, `tools/` (packaging, fonts, press art, GIFs), `tests/` (host recovery simulation), `docs/`.

## Credits

Built by **Darren Alexander Cole**, a moving-image and sound artist studying computational media in the Interactive Media & Game Development department at Worcester Polytechnic Institute, with the help of Claude, Anthropic's AI. The release card's boot menu is **HS Boot by Henry Skillz** ([hs-boot-loader](https://github.com/Holla-Back-Entertainment/hs-boot-loader), MIT), used with his blessing and built from his source. Inspiration, thanks and open-source components: [`CREDITS.md`](CREDITS.md) and [`THIRD_PARTY.md`](THIRD_PARTY.md).

## Licence

FM-STEP is free software: Copyright (C) 2026 Darren Alexander Cole, licensed under the **GNU General Public License v3.0 or later**; see [`LICENSE`](LICENSE). You can use, study, share and change it, and share your changed versions, as long as they stay under the GPL with their source available. (Versions up to 0.9.28 were first published under MIT; from 7 Nov 2026 the project is GPL-3.0-or-later.)

Third-party components keep their own licences (Plaits / Clouds / stmlib by Émilie Gillet: MIT; Inter: SIL OFL 1.1; HS Boot on the release card: MIT, with its LICENSE and NOTICE in `autorun/boot/`); see [`THIRD_PARTY.md`](THIRD_PARTY.md).

## Contributing

Help is welcome: ideas, bug reports from your MPC, sounds, code. See [`CONTRIBUTING.md`](CONTRIBUTING.md).

## The name, and Akai

"FM-STEP" is the name of this project. If you publish a fork, please give it its own name so players know which one they are installing.

FM-STEP is an independent project. It is not affiliated with or endorsed by Akai Professional or inMusic. It contains no Akai / inMusic code, firmware or assets, it never modifies the stock firmware, and it returns to the stock software whenever you exit. MPC is a trademark of its owner.
