# FM-STEP manual (v0.10.1)

**A synth and sampler groovebox for the Akai MPC Sample.**
FM-STEP is where live performance meets the kinetic energy of the sample-based producer's loop.

This manual has four parts: **getting started** (install, the boot menu, help, leaving), **a first session** (a guided tour of the whole instrument, in the order you'd show it to someone), **the complete controls reference**, and **safety and troubleshooting**.

> FM-STEP is experimental and unofficial: it is not made or endorsed by Akai Professional or inMusic. It never flashes or changes the MPC: it runs from the SD card, in memory, until you power off. Use a spare SD card and save your MPC projects first.

---

## Part 1 · Getting started

### What you need

- An **Akai MPC Sample** on stock firmware **1.3.0.12** (Settings shows the version). On any other firmware FM-STEP refuses to start and the normal MPC starts instead.
- An **exFAT SD card**, ideally a spare one.
- `fm-step-0.10.1-experimental-mpc-sample-1.3.zip` from the [Releases page](https://github.com/DarrenAlexanderCole/fm-step/releases).

### Install

1. Check the download against its `.sha256` file (macOS: `shasum -a 256 <file>`).
2. Unzip and copy **everything** to the **root** of the card: `READ-ME-FIRST.txt`, `autorun/` and `FMSTEP/`. Updating an older FM-STEP card: merge the `FMSTEP` folder so your projects in `FMSTEP/user/` stay.
3. macOS: clean Finder's hidden files and eject properly:
   ```
   dot_clean /Volumes/<CARD>
   sync; diskutil unmount /Volumes/<CARD>
   ```
4. Put the card in the MPC and power on. If the MPC is plugged into a computer by USB-C at power-on, the card's autorun doesn't run: unplug it first (plug it back in once FM-STEP is running, for audio in and out).

### The boot menu: HS Boot by Henry Skillz

![HS Boot's Records menu with FM-STEP next to Stock](press/now/hsboot-menu.png)

The card starts in **HS Boot**, the boot menu made by **Henry Skillz**, used with his blessing. Each OS is a record:

| Control | Does |
|---|---|
| Turn the encoder, or tap a pad | pick a record (**FM-STEP** or **Stock**) |
| Push the encoder | start it |
| SHIFT + turn | switch the menu between its Records and SD Card looks |

**Stock** is the normal MPC software. FM-STEP takes a few seconds to start: a short intro, then the first page.

### Help on the MPC

![HELP's welcome page](press/now/help.png)

The first time FM-STEP starts, **HELP** opens: six pages of quick reference. **SHIFT + 16 LEVELS** brings it back from anywhere.

| In HELP | Does |
|---|---|
| Screen left / right, − / +, DATA | turn the pages |
| Any other button, or a pad | close it (the button does nothing else) |

### Leaving, and switching off

- **Exit to stock: SHIFT + STOP, then STOP.** FM-STEP stops playback, saves, and restarts the MPC (about 20 s). The boot menu comes back: pick Stock or FM-STEP.
- **Switching off:** in the menu, press **POWER**, then **B3** to confirm. Or pick **Stock** and switch off as usual.
- **Emergency** (frozen or black screen): hold **POWER** until the MPC turns off, take the card out, power on. Nothing on the MPC itself was changed.
- Your session is saved every 30 seconds and on exit.

---

## Part 2 · A first session

A tour of the whole instrument in a sensible order. Each step says what to press and what to look for on screen; it doubles as a running order for a demo video.

### 1. The screen, the pages and the knobs

![SUB + FILTER: the filter curve over the live sound, with three arc knobs](press/now/sub-filter.png)

- The top bar shows the **track** (its colour and number), the **sound's name**, and the playhead (**pattern, bar.beat**).
- Each **page** has a live graphic and three arc knobs for **K1, K2, K3** (cyan, orange, magenta). The **screen buttons** above the display: **left / right** turn the pages, **middle** shows the other face of the view.
- The **bottom pill** always says what the controls do on that screen.
- **DATA** turns pages in the play view. **SHIFT + DATA** fine-tunes the last knob; **SHIFT + DATA push** resets it (twice quickly: the whole page).

### 2. Press PLAY

The **STARTER GROOVES** project plays: three patterns in a chain. **STOP** stops the sequencer and lets the echoes ring; **STOP again** silences everything at once.

### 3. Knobs that pick up

![K1 and K2 showing their pick-up markers](press/now/pickup.png)

The MPC's knobs are not motorised, so FM-STEP never lets a value jump. A knob changes **nothing** until it reaches the stored value. Until then a **hollow marker** shows where the physical knob sits, a **dotted path** leads to the value, and an **arrow** shows which way to turn. Turn past the value and it's picked up: from there the value follows the knob. This works on every dial and fader, the mixer's too.

### 4. Pick a track and shape its sound

- **Tracks 1–8 are synths**: ADDITIVE, SUBTRACTIVE, BASS, NOISE, GRANULAR, MONO SYNTH, FM SYNTH, WAVETABLE. **Tracks 9–16 are sample tracks**, each with **8 banks (A–H) of 16 pads**: 128 sounds per track. **PAD BANK** pages the selected track's banks; the track stays where it is.
- Press **SEQ** for the **tracks view**: all 16 tracks' notes. **Pads 1–8 pick a track**, pads 9–16 mute. Pick track 5 (the bass), then press **SAMPLE** to open the selected track's **sound**: the synth pages for tracks 1–8, the pad shaper for tracks 9–16.
- The eight sound pages: **INSTRUMENT** (pick the synth and its factory sounds), **VOICE**, **OSCILLATOR**, **GAIN + COMP**, **LFO**, **AMP**, **SUB + FILTER**, **EQ**. Play the pads to hear the selected track; **− / +** change the octave.
- **EQ**: K1 LOW, K2 MID, K3 HIGH. Centre is flat, right boosts to +18 dB, left cuts to a full kill. The curve is drawn over the track's live spectrum.
- **SHIFT + − / +** is **undo / redo** for steps, sounds, the mixer, effects and pads, while the music keeps playing.

### 5. Program steps

![STEPS: 64 steps as dots](press/now/steps.png)

- In the tracks view, press **SEQ again** (or **SHIFT + SEQ** from anywhere) for **step edit**: four bars of 16 dots for the selected track. SEQ goes back to the tracks view. **Tap a pad** to turn a step on or off; **PAD BANK** moves to the next bar.
- **Hold a step + K1 / K2 / K3**: note, velocity, length. **Hold + DATA**: timing.
- **Hold a step + SHIFT + a knob**: a **parameter lock** (that step plays with its own setting). Ringed dots show locks.
- **ERASE + pad** clears a step. **SHIFT + ERASE** (twice) clears the track in the pattern; a third press within 5 s undoes it.

### 6. GRID and SONG

![GRID as a piano roll](press/now/grid-notes.png)

- The screen buttons inside step edit pick the face: **left STEPS, middle GRID, right SONG**.
- **GRID** is a piano roll on a synth track (DATA moves the row) and a drum grid on a sample track. Pads put the row's note on the 16 steps of the bar; tap again to take it off. K1–K3 edit the picked note.
- **SONG** arranges patterns into sections: pads drop the bank's patterns in, K1 PATTERN, K2 REPEATS, K3 MOVE, ERASE takes one out. **PLAY in SONG plays the song and stops at its end**, so a whole song records in one take.

### 7. Patterns

![PATTERNS](press/now/patterns.png)

- **SHIFT + LOOP** opens **PATTERNS**: 128 patterns in banks A–H. Tap a pad to play that pattern; **SHIFT + pads** chain patterns.
- **LOOP + pad** sets the playing pattern's **length**: pads 1–7 = 1, 2, 4, 8 steps, 1, 2, 4 bars; pads 15 / 16 = one step less / more.
- **SEQ RECORD** arms recording: pads record notes, knobs record locks. **NOTE REPEAT + pads** rolls notes (tap NOTE REPEAT for the next rate).
- **TAP TEMPO**: tap the tempo, or hold it + DATA (1 BPM per click; **+ SHIFT: 0.01 BPM**, for tempos like 120.84). Hold + K1 SWING, K2 REC QUANT, K3 USB LEVEL.

### 8. Samples: record, chop, play

![SAMPLE IN with the input EQ](press/now/samplein-eq.png)

- **SAMPLE SELECT** opens the sampler's **LIBRARY**: your MIXTAPE takes, then the WAVs and kits in `FMSTEP/samples` on the card. Hit a pad to choose which pad gets the sound, **DATA** picks, the **middle** button listens, **right** (or PUSH) loads it onto the pad. A folder opens; a saved **kit** loads every sample track's pads at once.
- **SHIFT + PUSH** in the LIBRARY **chops** the pick into 16 equal pieces across the 16 pads of the bank on screen, ready to play.
- An empty pad asks first: **left** for SAMPLE IN, **right** for the LIBRARY.
- **SAMPLE IN** records onto a pad from the rear inputs, a phone or computer over USB-C, or FM-STEP's own mix, with an input EQ, a level meter, and the key and BPM it hears.
- **RTS** (the **left** button in SAMPLE IN) slices in real time: play the music, and **each pad you tap cuts a slice onto that pad**, from that moment to your next tap. The first tap starts the take; **PAD BANK** carries on onto the track's next bank; **left** (or **STOP**) finishes and cuts the slices; **K3 SNAP** puts each tap on the beat (1/16 to start). Then **CHOP** to shape them.
- **RTS on a pad**: a sound already on a pad slices the same way. Open it in CHOP, go to **TRIM**, press **left**, then pad 1: the sound plays from IN, and each next pad you tap (2, 3, 4...) ends the slice playing and starts the next one there; past pad 16 the next bank comes up. When the sound ends it just stops. A slice's pad plays from that slice to the end, so pad 1 again plays it all and lets you re-cut it; **K1** and **K3** move the playing slice's start and end, **DATA** zooms, **ERASE + left** clears the slices and starts over. A slice's start stays put: its pad always plays from it, so you can jam; to move one, use K1, or ERASE + its pad and cut it again while the sound plays. SHIFT + middle copies the slice of the pad you hit last to another pad. To place a mark exactly: zoom in with DATA, turn K1 (start) or K3 (end) to grab it, move it with DATA (a pixel a click), and PUSH to set it. SHIFT + DATA zooms with the view riding the playhead. The slice points stay with the pad: come back with **left** on TRIM, **DATA** picks a slice, **SHIFT + middle** sends it to the next pad you tap, **SHIFT + right** sends them all from pad 1 of the bank, **ERASE + pad** empties a pad.
- **CHOP** opens the picked pad in the **pad shaper**, and each press turns its pages: ENV → TRIM → TUNE → KEY → EQ → FILTER → DELAY → REVERB. **TRIM** shows the real waveform down to single samples; **KEY** plays one pad's sound across all 16 pads as keys.

### 9. Mix and perform

![The mixer](press/now/mixer.png)

- **KNOB FX** opens the **MIXER** (also the **middle** button or DATA in the tracks view): a fader per track, sends A and B, pan, mute. Pads pick the track; K1 LEVEL, K2 SEND A, K3 SEND B, SHIFT + K1 PAN. DATA push switches which send K3 sets.
- **PAD FX** opens the **EFFECTS**. **Hold PAD FX + pads 1–8** to pick what the **fader** rides: LOW PASS, HIGH PASS, SLICER, STUTTER, DELAY, REVERB, PAN, VOLUME. **DATA** sets the picked effect's second setting (resonance, rate, repeats, size…). **Hold PAD FX + pads 9–16** switches effects on and off; **SHIFT + KNOB FX** turns them all off.
- **MUTE** cycles track mutes → track solos → pad mutes → pad solos. **SHIFT + MUTE** clears them all.
- **SHIFT + PAD FX** (or KNOB FX a second time) opens the **RACK**: the master bus (level, compressor, limiter) and, on the middle button, GLOBAL (tempo, swing, key, dub delay, reverb, warmth, tape).

### 10. The visualizer

![The visualizer](press/now/visualizer.png)

**16 LEVELS** switches between the pages and the **VISUALIZER**: the last two seconds of the mix as a landscape (the front ridge is now), with **LOUD** (LUFS), **PEAK**, **PUNCH**, a **STEREO** dial and the **LOW / MID / HIGH** balance, plus the key and BPM it hears. The knobs keep working while it's up.

### 11. Record the jam: MIXTAPE

- Tap **SAMPLE RECORD**: everything you hear records to the card as `FMSTEP/MIXTAPE/take 001.wav` (up to 20 minutes). Keep playing and switching views; a red counter stays in the top bar.
- Tap again to stop, then choose **DELETE · LISTEN · KEEP** on the screen buttons. Kept takes show up in the sampler's LIBRARY.

### 12. Save

- Sessions save themselves (every 30 s and on exit).
- **SHIFT + SAMPLE SELECT** opens **Sounds** (banks A–D) for the selected track: pad = load, **hold SAMPLE RECORD + pad = save**.
- **SHIFT + pad 16 (PROJECT)** opens the **PROJECT** menu: SAVE, PROJECT SLOTS, NEW PROJECT, CLEAR PATTERN, CLEAR AUTOMATION, SAVE KIT, LOAD KIT, UNDO. DATA picks, PUSH does it.
- **PROJECT SLOTS** holds 16 projects: pad = load, hold SAMPLE RECORD + pad = save, ERASE + pad = a new project with these sounds.
- The other **SHIFT + pad** shortcuts follow the MPC's pad labels (half / double pattern, half / double tempo, record quantize, time correct, trim…): see the shortcuts table in Part 3.

---

## Part 3 · Controls reference

{{CONTROLS}}

---

## Part 4 · Safety and troubleshooting

### If something goes wrong

- **Frozen or black screen:** hold **POWER** until off, remove the card, power on. The MPC starts as normal.
- **FM-STEP crashes:** its supervisor brings the stock software back by itself.
- **Red screen ("stock could not be restarted"):** press any **pad** to reboot now, or push **DATA** to retry; with no input the MPC reboots after 60 s.
- **FM-STEP won't start and the MPC goes straight to stock:** check the firmware is 1.3.0.12, and that `FMSTEP/ENABLE` is still on the card. After two failed starts in a row FM-STEP switches itself off and writes `FMSTEP/DISABLED_BY_BREAKER.txt`; read the logs, then put an empty `ENABLE` file back in `FMSTEP` to switch it on again.
- **The menu doesn't appear:** the card's autorun doesn't run when a computer is connected by USB-C at power-on. Unplug, power on again.

### Turning FM-STEP off or removing it

Delete `FMSTEP/ENABLE` (FM-STEP stays off, your projects stay), delete the `autorun` folder (no menu: the MPC starts as normal), or delete both folders.

### Logs

`FMSTEP/logs/` on the card: `launcher.log` (startup checks), `recovery.log` (supervisor and hand-back to stock), `app.log` (FM-STEP itself). Attach them to any bug report on [GitHub](https://github.com/DarrenAlexanderCole/fm-step/issues).

### Files on the card

| Path | What |
|---|---|
| `autorun/` | HS Boot, the boot menu (its licence and notices in `autorun/boot/`) |
| `autorun/os/fm-step/` | FM-STEP's entry in the menu |
| `FMSTEP/bin/` | FM-STEP's programs |
| `FMSTEP/user/` | your projects and sounds |
| `FMSTEP/samples/` | put your own WAVs here to chop them |
| `FMSTEP/MIXTAPE/` | MIXTAPE recordings |
| `FMSTEP/logs/` | logs |
| `FMSTEP/ENABLE` | FM-STEP is on while this file exists |

---

## Credits

FM-STEP is made by **Darren Alexander Cole**, with the help of Claude, Anthropic's AI. The release card's boot menu is **HS Boot by Henry Skillz** ([hs-boot-loader](https://github.com/Holla-Back-Entertainment/hs-boot-loader), MIT). FM-STEP is free software under the GNU GPL v3.0 or later; its source code is at [github.com/DarrenAlexanderCole/fm-step](https://github.com/DarrenAlexanderCole/fm-step). Third-party components and their licences: `FMSTEP/THIRD_PARTY.txt`.
