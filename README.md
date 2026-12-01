# FM-STEP

**A synth and sampler groovebox that runs on the Akai MPC Sample.** Eight synth tracks, eight sample tracks, a step sequencer with a piano roll and a song arranger, live performance effects, and an interface that draws the sound as you play. It launches from the SD card next to the stock firmware: nothing is flashed, and the normal MPC is always one exit away.

![SONG: the arranger, with each track's lanes under the sections and the playhead running through](docs/press/now/song.png)
![The knob flag riding with CUTOFF on the SUB + FILTER page](docs/press/media/flag.gif)

> **Early concept (v0.9.58), no public download yet.** FM-STEP works and is played every day, but it is young. The first experimental release is being prepared; until then you can build it from source (below). Expect rough edges, and back up your card. It has been tested on one MPC Sample with stock firmware **1.3.0.12** only; on any other firmware the launcher steps aside and the stock software starts. Unofficial: not affiliated with or endorsed by Akai Professional or inMusic.

**Press page and build log** (features, screens, test reports, every build): [`docs/press`](docs/press/index.html), also at `https://darrenalexandercole.github.io/fm-step/press/` once GitHub Pages is on. Full history: [`CHANGELOG.md`](CHANGELOG.md).

## What it does

- **Synths (tracks 1–8):** eight instruments written for FM-STEP: ADDITIVE, SUBTRACTIVE, BASS, NOISE, GRANULAR, MONO SYNTH, FM SYNTH and WAVETABLE, each with its own controls and factory sounds. Every track has gain and compressor, LFO, envelope, sub oscillator and drive filter, and a 3-band EQ that goes from +18 dB to a DJ-style kill. The classic Plaits-based sounds (Mutable Instruments) are still in the sound banks.
- **Samples (tracks 9–16):** each sample track is a bank of 16 pads. Record from the rear inputs, from a phone or computer over USB-C, or from FM-STEP's own mix (up to 5 minutes, with input EQ, and the key and BPM it hears). Chop loops (even slices, on the hits, or your own markers), load folders as kits, and shape each pad: four play modes, trim with a zoomable waveform, tune, play a pad across the keys (chords too), EQ, filter, modulation, delay and reverb, and mute groups.
- **Sequencer:** 128 patterns (banks A–H) of up to 64 steps. Up to 7 notes per step, pitch, velocity, length and timing per step, parameter locks, swing, chains, live recording of notes and knob moves, note repeat, and undo / redo. **GRID** is a piano roll for synths and a drum grid for samples. **SONG** arranges patterns into a song of up to 64 sections that stops at its end, so a whole track records in one take.
- **Performance:** eight fader effects (low pass, high pass, slicer, stutter, delay, reverb, pan, volume), each with a second setting on the DATA encoder. Track and pad mutes and solos, two-step STOP (let the echoes ring, then silence), and the **MIXTAPE**, which records everything you hear to the card.
- **Mix:** a mixer with level, pan and two sends, a master bus with compressor and limiter, and global dub delay, reverb, warmth and tape. Audio goes out and in over USB-C.
- **Interface:** every page draws what it does to the sound: EQ over the track's live spectrum, filter curves, envelopes, waveforms. Knobs pick up the value instead of jumping, and show where they are and which way to turn. The visualizer shows the mix as a moving landscape of its last two seconds, with live loudness (LUFS), peak, punch, stereo width and low / mid / high balance.
- **Safety:** firmware and file-hash checks before launch, a supervisor with watchdog and crash restart, a circuit breaker that falls back to stock, and projects autosaved to the card. See [`docs/RECOVERY.md`](docs/RECOVERY.md).

![GRID: the piano roll](docs/press/now/grid-notes.png)
![EQ: cutting the low band, drawn over the live spectrum](docs/press/media/eq.gif)

## Install (players)

1. Download the SD-card zip from the [Releases](../../releases) page once the first experimental release is out (or build it yourself, below) and check it against its `.sha256` file.
2. **Back up your SD card.** Unzip and copy the `autorun` and `FMSTEP` folders to the root of the card.
3. FM-STEP is **off** until you create an empty file named `ENABLE` inside the `FMSTEP` folder.
4. Insert the card and power on. The MPC asks whether to run the card's autorun: yes starts FM-STEP; no (or doing nothing) keeps the normal MPC. If the MPC is plugged into a computer by USB-C when it powers on, it doesn't ask, so unplug it first.
5. **Exit to stock:** SHIFT + STOP, then STOP. FM-STEP saves and restarts the MPC (about 20 seconds). Emergency: hold POWER until off, remove the card, power on.

Full steps: [`docs/INSTALL.md`](docs/INSTALL.md). Controls: [`docs/CONTROLS.md`](docs/CONTROLS.md). Tested firmware: [`docs/COMPATIBILITY.md`](docs/COMPATIBILITY.md).

## Build (developers)

The Go parts (UI app, supervisor) cross-compile anywhere; the C++ sound engine builds natively on arm64 Linux. On an Apple Silicon Mac with Docker Desktop, one command does everything:

```sh
./build-on-mac.sh            # = docker (linux/arm64): make release
# -> dist/fmstep-<version>-sd.zip (+ .sha256)
```

Details, reproducibility notes and the offline renderer (audition the engine on a computer): [`docs/BUILD.md`](docs/BUILD.md).

## How it works

```
MPC boot → stock autorun prompt → launcher (autorun/autorun.sh: firmware + hash checks, copies to RAM)
  → fmstep-supervisor (stops the stock app, watchdog, restores stock on exit / crash)
    → fmstep-app (Go: UI, sequencer state, pads, knobs, screen)
      → fmstep-dsp (C++: synths, sampler, effects, sequencer clock, audio, spectrum)
```

Nothing is written outside RAM and the SD card. Layout: `cmd/` (app, supervisor, lab tools), `internal/` (gfx drawing kit, panel/DRM screen, controls, sequencer, sounds), `dsp/` (sound engine), `launcher/`, `tools/` (packaging, fonts, press art, GIFs), `tests/` (host recovery simulation), `docs/`.

## Credits

Built by **Darren Alexander Cole**, a moving-image and sound artist studying computational media in the Interactive Media & Game Development department at Worcester Polytechnic Institute, with the help of Claude, Anthropic's AI. Inspiration, thanks and open-source components: [`CREDITS.md`](CREDITS.md) and [`THIRD_PARTY.md`](THIRD_PARTY.md).

## Licence

FM-STEP is free software: Copyright (C) 2026 Darren Alexander Cole, licensed under the **GNU General Public License v3.0 or later**; see [`LICENSE`](LICENSE). You can use, study, share and change it, and share your changed versions, as long as they stay under the GPL with their source available. (Versions up to 0.9.28 were first published under MIT; from 7 Nov 2026 the project is GPL-3.0-or-later.)

Third-party components keep their own licences (Plaits / Clouds / stmlib by Émilie Gillet: MIT; Inter: SIL OFL 1.1); see [`THIRD_PARTY.md`](THIRD_PARTY.md).

## Contributing

Help is welcome: ideas, bug reports from your MPC, sounds, code. See [`CONTRIBUTING.md`](CONTRIBUTING.md).

## The name, and Akai

"FM-STEP" is the name of this project. If you publish a fork, please give it its own name so players know which one they are installing.

FM-STEP is an independent project. It is not affiliated with or endorsed by Akai Professional or inMusic. It contains no Akai / inMusic code, firmware or assets, it never modifies the stock firmware, and it returns to the stock software whenever you exit. MPC is a trademark of its owner.
