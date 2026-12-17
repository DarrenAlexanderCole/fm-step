# FM-STEP manual (v0.16.5)

**A synth and sampler groovebox for the Akai MPC Sample.**
FM-STEP is where live performance meets the kinetic energy of the sample-based producer's loop.

This manual describes **v0.20.1**. Tracks 1–8 are synth tracks, and each plays any engine: **SHIFT + K1** on the INSTRUMENT page picks the family. **PLAITS** is Mutable Instruments' 24 models; **REDUX** is twenty-six instruments rebuilt from their originals' manuals (Nord organs, the OB-X8, a Minitaur-style bass, the Fusebox, the Pulsar-23, the ARP 2600, the DX7, the 3rd Wave, the Juno-60, the Subsequent 37, four drum machines, the MODX's FM-X, the MiniFreak, the Bass Station II, the Nymphes, the Prophet Rev2, the Super 6, the West Pest, the opsix, the Bullfrog Drums, the SYNTRX II, the JP-08 and the Lyra-8), each with its own picture; **OGFM** is for FM-STEP's own synths, to come. Tracks 9–16 are the sampler, rebuilt for live capture in 0.15.5–0.16.5: RTS cuts land on the hit, one set of CUT knobs is used everywhere, MAKE chops a sound on its hits, pads have VOICES and choke roles, SAMPLE IN can start on the bar or the hit, and EXPORT saves a project as a folder that travels. Since then a pad's LEVEL can be automated, TRIM has a playhead the pad plays from, the 16 track colours stand apart, every PLAITS model draws its own picture that says what each knob does on it, each project is a folder of its own, and a project can be exported for the stock MPC software.

This manual has four parts: **getting started** (install, the boot menu, help, leaving), **a first session** (a guided tour of the whole instrument, in the order you'd show it to someone), **the complete controls reference**, and **safety and troubleshooting**.

> FM-STEP is experimental and unofficial: it is not made or endorsed by Akai Professional or inMusic. It never flashes or changes the MPC: it runs from the SD card, in memory, until you power off. Use a spare SD card and save your MPC projects first.

---

## Part 1 · Getting started

### What you need

- An **Akai MPC Sample** on stock firmware **1.3.0.12** (Settings shows the version). On any other firmware FM-STEP refuses to start and the normal MPC starts instead.
- An **exFAT SD card**, ideally a spare one.
- The newest `fm-step-…-experimental-mpc-sample-1.3.zip` from the [Releases page](https://github.com/DarrenAlexanderCole/fm-step/releases).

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

![LEAVE FM-STEP?: STOP exits to the MPC, PLAY powers off](press/now/exit.png)

**SHIFT + STOP** asks **LEAVE FM-STEP?** Both choices save your project and sounds first; any other button cancels.

- **STOP: exit to the MPC.** FM-STEP stops playback and restarts the MPC (about 20 s). The boot menu comes back: pick Stock or FM-STEP.
- **PLAY: power off.** The MPC switches itself off.
- From the boot menu you can also switch off: press **POWER**, then **B3** to confirm.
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

- **Tracks 1–8 are synth tracks.** A new project starts them as NERD, 99OB, THUD, FBOX, SM23, MOD26, FM and WAVY, but each can play any engine (INSTRUMENT page: K1 the engine, SHIFT + K1 the family; each track shows its instrument's name; see *The REDUX instruments* below). **Tracks 9–16 are sample tracks**, each with **8 banks (A–H) of 16 pads**: 128 sounds per track. **PAD BANK** pages the selected track's banks; the track stays where it is.
![The tracks view: the eight instruments on tracks 1–8, the sample tracks above](press/now/tracks.png)

- Press **SEQ** for the **tracks view**: all 16 tracks' notes. **Pads 1–8 pick a track**, pads 9–16 mute. Pick track 3 (THUD, the bass), then press **SAMPLE** to open the selected track's **sound**: the synth pages for tracks 1–8, the pad shaper for tracks 9–16.
- The eight sound pages: **INSTRUMENT** (K1 the synth, K2 its factory sounds, K3 voices: up to 12 notes at once; **SHIFT + K3 UNISON** plays each note on 1 to 4 voices, detuned around it, and **SHIFT + K2 SPREAD** sets how far, up to 30 cents), **VOICE** (the instrument's own front panel), **OSCILLATOR** (its layers: oscillators, drawbars, operators, envelopes; the middle button steps through them), **GAIN + COMP**, **LFO**, **AMP**, **SUB + FILTER**, **EQ**. Play the pads to hear the selected track; **− / +** change the octave.
- **EQ**: K1 LOW, K2 MID, K3 HIGH. Centre is flat, right boosts to +18 dB, left cuts to a full kill. The curve is drawn over the track's live spectrum.
- **SHIFT + − / +** is **undo / redo** for steps, sounds, the mixer, effects and pads, while the music keeps playing.

### 5. The REDUX instruments

**Families (0.16.7).** On the INSTRUMENT page, **SHIFT + K1** picks a family and **K1** runs through its engines. **PLAITS** is Mutable Instruments' 24 Plaits models. **REDUX** is the eight instruments below. **OGFM** is for FM-STEP's own original synths; it shows COMING until the first one. Any synth track can play any engine.

**PLAITS pictures (0.19.1).** A Plaits model's VOICE page (its SOUND knobs) shares one frame. The top line names the model and what it is, with a map of all 24 models on the right. The bottom line sits over the knobs and says what each knob does on *this* model, with its value: on CHORDS, HARMONICS is the chord and TIMBRE the inversion; on NOISE, TIMBRE is the clock. The knob you turn lights its words and the H, T or M tags on the parts it moves. Every one of the 24 models has its own picture (0.19.1–0.19.3), drawn from Plaits' own maths and data: the real DX7 patches, wavetables, terrains, chords and spoken words.

Each REDUX instrument was built from its original's manual, draws its own picture of what it's doing, and comes with factory sounds (INSTRUMENT, K2). Every one is in Part 3 knob by knob.

| Track | Instrument | After | Try |
|---|---|---|---|
| 1 | **NERD** | the Nord Electro 7's organs: nine drawbars, B3 / VOX / FARF / PIPE, percussion, vibrato and chorus, drive, a rotary speaker that speeds up and slows down | GOSPEL B3, JAZZ PERC |
| 2 | **99OB** | a voice of the Oberheim OB-X8: two oscillators, X-MOD and sync, the X and XA filters, VINTAGE | JUMP BRASS, OB PAD |
| 3 | **THUD** | a Minitaur-style fat Moog bass: two VCOs, the ladder filter | TAURUS, GROWL |
| 4 | **FBOX** | the Analogue Solutions Fusebox: three VCOs, XMOD, sync, a 12 dB multimode filter | SYNC LEAD, NOTCH WAH |
| 5 | **SM23** | the Soma Pulsar-23 (called DRUM before 0.17.1): kick, snare, hat, tom, shaker and cymbal (K2 SOUND picks the piece) | KICK, SNARE |
| 6 | **MOD26** | the ARP 2600: three VCOs, ring mod, sample and hold | 2600 LEAD, RING BELL |
| 7 | **FM** | the Yamaha DX7: six operators, its 32 algorithms, feedback | E.PIANO 1, TUB BELLS |
| 8 | **WAVY** | the Groove Synthesis 3rd Wave: three wavetable oscillators layered, a wave envelope that sweeps them apart | LUSH LAYERS, PPG SWEEP |
| – | **SB37** (0.17.0) | the Moog Subsequent 37: two oscillators with a continuous wave, sub, noise, a mixer that overdrives, a 6–24 dB ladder, feedback, MultiDrive, glide | MOOG SUB BASS, SYNC LEAD |
| – | **IMPAC** (0.17.0) | the Arturia DrumBrute Impact: its ten drums (kick, two snares, toms, cymbal, cowbell, hats, FM drum), each with its COLOR, and the distortion | KICK, FM DRUM |
| – | **X999** (0.17.0) | the Jomox XBase 999: the bass drum in detail (attack gate, harmonics, EQ, compress), snare, toms, and stand-ins for its sample voices | 909 KICK, LONG 909 |
| – | **HEXD** (0.17.0) | the Erica Synths x Hexinverter HexDrums: BD9 and 808-style kicks, the Mutant Machine, snare, clap, rim, hats, and synthesised crash and ride | BD9 KICK, HEX CLAP |
| – | **FARM** (0.17.0) | Drum Farm: its sixteen drum models as pieces, with an FX layer (distort, fold, crush, ring, dive, compress, DJ EQ) | KICK TECHNO, SPECTRAL HAT |
| – | **OPX8** (0.17.0) | the FM-X engine of the Yamaha MODX: eight operators, 32 of its algorithms, spectral forms (ALL, ODD, RES), a shared modulator envelope, a filter | 8OP E.PIANO, FORMANT CHOIR |
| – | **MFRK** (0.18.0) | the Arturia MiniFreak: two digital oscillators with 10 types each (Osc 2 adds FM/RM, Multi Filter, Destroy), the 12 dB analog-style filter, the Cycling Envelope | FREAK SUPERSAW, KARPLUS HARP |
| – | **BS2** (0.18.0) | the Novation Bass Station II: two oscillators and sub, ring mod, sync, the Classic and Acid filters, overdrive and distortion | ACID LINE, STATION SUB |
| – | **NYMF** (0.18.0) | the Dreadbox Nymphes: one oscillator with sub and noise, its 4-pole low-pass and high-pass, the filter EG, LFO 1 with delay and one-shot | NYMPH PAD, DREAD BASS |
| – | **REV2** (0.18.0) | the Sequential Prophet Rev2: two DCOs with shape and shape mod, sub, sync, slop, the Curtis 2 / 4-pole filter, the aux envelope | PROPHET BRASS, SHAPE PAD |
| – | **SUP6** (0.18.0) | the UDO Super 6: two DDS oscillators, SUPER, cross mod and sync, the 4-pole low-pass with its high-pass, ENV 1 with LOOP (mono here: the binaural stereo isn't) | SUPER 6 PAD, XMOD BELL |
| – | **WPST** (0.19.0) | the Cre8audio West Pest: a wavefolder of up to 6 folds into a vactrol-style low-pass gate, through-zero FM, the multi-tool | BONGO PLUCK, FOLDED LEAD |
| – | **OPSX** (0.19.0) | the Korg opsix: 6 operators, all 40 algorithms, each operator FM, RING, FILTER, FILTER FM or FOLD | FILTER PAD, FOLD BASS |
| – | **BFRG** (0.19.0) | the Bullfrog Drums: its seven sample voices as synthesised stand-ins, with the sample controls (PITCH as speed, START, LOOP, REVERSE) | HAWTIN KICK, TIGHT HAT |
| – | **STRX** (0.19.0) | the Erica SYNTRX II (after the Synthi AKS): three oscillators, ring mod, HPF + LPF, the looping trapezoid, seven matrix routes on knobs | TRAPEZOID SWELL, RING BELLS |
| – | **JP08** (0.19.0) | the Roland JP-08 (Jupiter-8): two VCOs with CROSS MOD and SYNC, HPF, the 12 / 24 dB VCF, ENV-1, the LFO | JUPITER BRASS, SYNC LEAD |
| – | **LYRA** (0.19.0) | the SOMA Lyra-8: each note a Lyra pair, SHARP, MOD from the next pair / the HYPER LFO / total feedback, distortion | SLOW DRONE, FM GROWL |
| – | **JUNE** (0.16.8) | the Roland Juno-60: a DCO with pulse, saw, sub and noise, the HPF, a 24 dB filter that sings on its own, one delayed LFO, the stereo chorus I / II. Its sounds are the Juno's own factory patches | STRINGS, PWM CHORUS |

![NERD: the drawbars and the rotary](press/now/inst-nerd.png)
![99OB: the OB-X8's oscillators and filter](press/now/inst-99ob.png)
![FM: the DX7 algorithm, carriers filled](press/now/inst-fm.png)
![WAVY: three wavetables layered](press/now/inst-wavy.png)

**KEY** (RACK › GLOBAL) moves the instruments' notes to the project's key and scale.

### 6. Program steps

![STEPS: 64 steps as dots](press/now/steps.png)

- In the tracks view, press **SEQ again** (or **SHIFT + SEQ** from anywhere) for **step edit**: four bars of 16 dots for the selected track. SEQ goes back to the tracks view. **Tap a pad** to turn a step on or off; **PAD BANK** moves to the next bar.
- **Hold a step + K1 / K2 / K3**: note, velocity, length. **Hold + DATA**: timing.
- **Hold a step + SHIFT + a knob**: a **parameter lock** (that step plays with its own setting). Ringed dots show locks.
- **ERASE + pad** clears a step. **SHIFT + ERASE** (twice) clears the track in the pattern; a third press within 5 s undoes it.

### 7. GRID and SONG

![GRID as a piano roll](press/now/grid-notes.png)

- The screen buttons inside step edit pick the face: **left STEPS, middle GRID, right SONG**.
- **GRID** is a piano roll on a synth track (DATA moves the row) and a drum grid on a sample track. Pads put the row's note on the 16 steps of the bar; tap again to take it off. K1–K3 edit the picked note.
- **SONG** arranges patterns into sections: pads drop the bank's patterns in, K1 PATTERN, K2 REPEATS, K3 MOVE, ERASE takes one out. **PLAY in SONG plays the song and stops at its end**, so a whole song records in one take.

### 8. Patterns

![PATTERNS](press/now/patterns.png)

- **SHIFT + LOOP** opens **PATTERNS**: 128 patterns in banks A–H. Tap a pad to play that pattern; **SHIFT + pads** chain patterns.
- **LOOP + pad** sets the playing pattern's **length**: pads 1–7 = 1, 2, 4, 8 steps, 1, 2, 4 bars; pads 15 / 16 = one step less / more.
- **SEQ RECORD** arms recording: pads record notes, knobs record locks. **NOTE REPEAT + pads** rolls notes (tap NOTE REPEAT for the next rate).
- **TAP TEMPO**: tap the tempo, or hold it + DATA (1 BPM per click; **+ SHIFT: 0.01 BPM**, for tempos like 120.84). Hold + K1 SWING, K2 REC QUANT, K3 USB LEVEL.

### 9. Samples: record, chop, play

![SAMPLE IN with the input EQ](press/now/samplein-eq.png)

![PAD BANKS: eight banks of 16 pads on each sample track](press/now/banks.png)

- Each sample track has **8 banks (A–H) of 16 pads**, 1,024 pads in all; **PAD BANK** pages them.
- **SAMPLE SELECT** opens the sampler's **LIBRARY**: your MIXTAPE takes, then the WAVs and kits on the card (the whole card: UP goes to its top). Hit a pad to choose which pad gets the sound, **DATA** picks, the **middle** button listens (any WAV: 44.1 or 48 kHz, 16 or 24-bit), **right** (or PUSH) loads it onto the pad. A folder opens; a saved **kit** loads every sample track's pads at once.
- **The CUT knobs** work the same on every screen that cuts a sound (SAMPLE SELECT, TRIM and the CUT editor): **K1 START** and **K3 END** point into the view on screen, **K2 ZOOMS** on the marker you touched last (SHIFT + K2 scrolls), **SHIFT + K1 / K3** are fine. Like every knob in FM-STEP they pick up: a knob does nothing until it reaches the value, so nothing jumps.
- **CHOP** (SHIFT + PUSH in the LIBRARY) puts the part you picked on pad 1 and opens the **CUT editor** in **MAKE**: the slices are cut on the sound's hits and the pads play them as you turn. **K1** picks how: **HITS** (K2 the sensitivity), **EVEN** (K2: 4, 8, 16 or 32 equal slices) or **GRID** (K2 a note value at the tempo). **MIDDLE** or **PUSH** keeps them. Past 16 slices they go on into the next banks (64 at most).
- An empty pad asks first: **left** for SAMPLE IN, **right** for the LIBRARY.
- On SAMPLE IN the target pad is **purple** while it waits (dim when picked, bright when armed for the first hit or the bar) and turns **red** only while it really records (0.18.2).
- **SAMPLE IN** records onto a pad from the rear inputs, a phone or computer over USB-C, or FM-STEP's own mix, with an input EQ, a level meter, and the key and BPM it hears. **K3 LENGTH** is FREE or a set number of beats or bars. **SHIFT + K3 START** says when the take begins: **AUTO** (FREE at once, a set length on the first hit), **NOW**, **HIT** (the first hit it hears), or **BAR** (exactly on the next bar line of FM-STEP's sequencer, so a 1 BAR take loops clean; with the sequencer stopped it starts on the first hit, or on the first bar if you press PLAY).
![RTS: each pad you tap cuts a slice](press/now/rts.png)

- **RTS** (the **left** button in SAMPLE IN) slices in real time: play the music, and **each pad you tap cuts a slice onto that pad**, from that moment to your next tap. The first tap starts the take; **PAD BANK** carries on onto the track's next bank; **left** (or **STOP**) finishes and cuts the slices; **K3 SNAP** puts each tap on the beat (1/16 to start). Then **CHOP** to shape them.
- **RTS cuts land on the hit you heard**: the engine stamps each tap, and **SNAP HIT** (the default) puts the cut just ahead of the transient. SHIFT + DATA steps SNAP (HIT, ZERO, or the beat grid).
- **The CUT editor (RTS on a pad)**: open a pad in CHOP, go to **TRIM** and press **left**. Pad 1 plays the sound; each empty pad you tap cuts a slice there while it plays (past pad 16 the next bank comes up). The pad holding the sound is slice 1. A slice's pad plays just that slice and picks it: **K1 START · K2 ZOOM · K3 END** move it, **DATA** nudges the grabbed marker a pixel, **PUSH** sets it. **ERASE + pad** clears a slice, **ERASE + left** clears them all, **MIDDLE** opens **MAKE**, **SHIFT + PUSH** is FOLLOW (the view rides the playhead). **Left** again (or STOP) finishes: the slices stay with their pads and the kit. **SHIFT + middle** sends the picked slice to the next pad you tap, **SHIFT + right** sends them all from pad 1 of the bank.
- **VOICES and choke** (CHOP › ENV): **SHIFT + K1 VOICES** is MONO (a new hit cuts the last) or POLY 2, 4 or 8. In a **MUTE GROUP**, **SHIFT + left** sets the pad's role: **BOTH** (cuts and is cut), **MASTER** (cuts the others, like a closed hat), or **RECEIVE** (is cut, never cuts, like an open hat). Chops start MONO in group 1.
![CHOP › ENV: the envelope drawn over the real wave](press/now/env.png)

- **CHOP** opens the picked pad in the **pad shaper**, and each press turns its pages: ENV → TRIM → TUNE → KEY → EQ → FILTER → DELAY → REVERB. **ENV** draws ATTACK, DECAY and RELEASE over the sound's real wave (DATA zooms on the point you turned last). **TRIM** shows the real waveform down to single samples: K1 and K3 move IN and OUT, K2 zooms, and **DATA moves a playhead** ▶ between IN and OUT; the pad plays from what you touched last (K1: IN; K3: the last second up to OUT; DATA: the playhead; 0.18.5) (PUSH: DATA zooms around it; SHIFT + PUSH: the whole sound), so DATA can't knock IN or OUT (0.18.3); **KEY** plays one pad's sound across all 16 pads as keys. **TUNE** is PITCH, FINE and LEVEL (SHIFT + K1 PAN). With **SEQ RECORD** on and the pattern playing, turning **LEVEL** records it as automation for that pad (0.17.2): the step shows it as a lock (PAD LEVEL A05 72), and the pad's own LEVEL stays where it was.
- Each chop gets its **own steps**: STEPS on a sample track shows the pad you picked.
- **FM-STEP DRUMS**: an original 16-sound kit FM-STEP makes on the card, free to use. PROJECT › LOAD KIT › FM-STEP DRUMS puts it on track 9.

### 10. Mix and perform

![The mixer](press/now/mixer.png)

- **KNOB FX** opens the **MIXER** (also the **middle** button or DATA in the tracks view): a fader per track, sends A and B, pan, mute. Pads pick the track; K1 LEVEL, K2 SEND A, K3 SEND B, SHIFT + K1 PAN. DATA push switches which send K3 sets. **SHIFT + K2 IN THE ROOM** puts the track out of the room (0, where sample tracks start, so a take of the mix isn't roomed twice), close to the mics, or far back (darker, quieter, more of the room), and **SHIFT + K3 SPEAKER** plays an instrument track out of DIRECT (as before), a COMBO 1X12, a CAB 4X10, a RADIO, or a ROTARY on SLOW or FAST (it speeds up and slows down like a real one).
- **PAD FX** opens the **EFFECTS**. **Hold PAD FX + pads 1–8** to pick what the **fader** rides: LOW PASS, HIGH PASS, SLICER, STUTTER, DELAY, REVERB, PAN, VOLUME. **DATA** sets the picked effect's second setting (resonance, rate, repeats, size…). **Hold PAD FX + pads 9–16** switches effects on and off; **SHIFT + KNOB FX** turns them all off.
- **MUTE** cycles track mutes → track solos → pad mutes → pad solos. **SHIFT + MUTE** clears them all.
- **SHIFT + PAD FX** (or KNOB FX a second time) opens the **RACK**: the master bus (level, compressor, limiter) and, on the middle button, GLOBAL (tempo, swing, key, dub delay, reverb, warmth, tape, room). **ROOM** puts every track in one shared room, so they bleed into the same air like a band recorded together: K1 SIZE (booth, studio, hall), K3 AMOUNT (OFF in a new project); **K2** is the selected track's SPEAKER and **SHIFT + K2** where it stands, the same as on the MIXER. It is saved with the project.

### 11. The visualizer

![The visualizer](press/now/visualizer.png)

**16 LEVELS** switches between the pages and the **VISUALIZER**: the last two seconds of the mix as a landscape (the front ridge is now), with **LOUD** (LUFS), **PEAK**, **PUNCH**, a **STEREO** dial and the **LOW / MID / HIGH** balance, plus the key and BPM it hears. The knobs keep working while it's up.

### 12. Record the jam: MIXTAPE

![MIXTAPE: the take's real wave, ready to LISTEN or KEEP](press/now/mixtape.png)

- Tap **SAMPLE RECORD**: everything you hear records to the card as `FMSTEP/MIXTAPE/take 013 2026-12-04 0139.wav` (up to 20 minutes). Keep playing and switching views; a red counter stays in the top bar. **MONITOR** lets you hear exactly what goes on the card. Load a take onto a pad and it plays back at the level it was recorded (with the pad's and the track's LEVEL where they start; a softer hit plays it softer).
- Tap again to stop, then choose **DELETE · LISTEN · KEEP** on the screen buttons; DATA trims it first. Kept takes show up in the sampler's LIBRARY, newest first, with their date.
- **MIXTAPE FX** (the cassette's right button): COMP, EQ, DRIVE, WIDTH, SEND A and SUPAGLU, a bus glue compressor, before a clean limiter at -1 dBFS.

### 13. Play from MIDI

![RACK › GLOBAL: USB LINK on, MIDI IN below it](press/now/midi.png)

Plug a keyboard or pad controller into the MPC's **MIDI IN** (a 3.5 mm TRS-to-MIDI adapter, type A), or send MIDI over the USB-C cable. It plays the track you're on: instruments get the notes, sample tracks get their pads from **C1 = pad 1**. **MIDI LEARN**: RACK › GLOBAL › MIDI IN, PUSH, move a control on the controller, then turn K1, K2 or K3 or press PLAY, STOP, REC or SAMPLE RECORD.

### 14. Your computer: USB LINK

Turn on RACK › GLOBAL › **USB LINK** and open **http://192.168.155.1:8080** on a computer on the USB-C cable: the MPC's screen, live (`/?bare` for OBS). **/files** shows the card: drop samples or whole folders in, download takes, zip a folder. **/logs** has the logs and **/update** takes a new FM-STEP. Opening any page also sets FM-STEP's clock, so takes get the right date.

### 15. Save

- Sessions save themselves (every 30 s and on exit).
- **SHIFT + SAMPLE SELECT** opens **Sounds** (banks A–D) for the selected track: pad = load, **hold SAMPLE RECORD + pad = save**.
- **SHIFT + pad 16 (PROJECT)** opens the **PROJECT** menu: SAVE (the project **and its samples**), NAME PROJECT, PROJECT SLOTS, OPEN PROJECT, NEW PROJECT (clear the samples or keep them), CLEAR PATTERN, CLEAR AUTOMATION, SAVE KIT, LOAD KIT, UNDO, EXPORT (a folder, or a stock MPC project). DATA picks, PUSH does it.
- **A project is a folder** (0.20.0), `FMSTEP/PROJECTS/<its name>/`:
  - `<name>.fmstep`: the project itself. Every track's instrument and all its settings, the patterns and their automation, the song, the mixer and rack, and the pads (which sample, chops, trims, envelopes, groups). It is small and opens on its own.
  - `samples/` and `mixtape/`: a copy of every sample and MIXTAPE take the pads use, so deleting a take never breaks the project.
  - SAVE copies a sample in the first time the project uses it, in the background while you play; later saves only rewrite the `.fmstep`. Nothing in the folder is ever deleted.
  - Copy the whole folder to carry everything, or only the `.fmstep` to carry the control information: on the card it was made on, it still finds its samples where they came from; anywhere else those pads show as missing.
- **OPEN PROJECT** opens SAMPLE SELECT on `FMSTEP > PROJECTS`; a project shows in lime, and the right button opens it. Any `.fmstep` opens this way, wherever it is on the card.
- **PROJECT SLOTS** holds 16 projects: pad = load (its samples too), hold SAMPLE RECORD + pad = save. Each slot points at a project folder; a project saved to a second slot, or a different project with the same name, gets a folder of its own (`NAME 2`). Slots saved before 0.20.0 still load, and become folders when saved again.
- **EXPORT · PROJECT FOLDER** writes the same folder to `FMSTEP/EXPORT/<its name>`, a copy that stays as it is. Folders exported before 0.20.0 still load their pads from their `kit.json`.
- **EXPORT · STOCK MPC PROJECT** (0.20.1) writes `FMSTEP/EXPORT/<NAME> MPC/`: `<NAME>.xpj` and `<NAME>_[ProjectData]/`, a project the MPC's own software opens. Each sample track with pads becomes a drum track (pad A01–H16 is the MPC's pad 1–128; chops stay slices of one WAV; tune, level, pan, mute group and voices come along). Each pattern with notes on those tracks becomes a sequence (A1, A2…) with velocity, gate, swing and micro timing. KEY notes get pads of their own at the top, each tuned to its note. Synth tracks, pad envelopes, pad FX, reverse and the song don't come along yet.
- The other **SHIFT + pad** shortcuts follow the MPC's pad labels (half / double pattern, half / double tempo, record quantize, time correct, trim…): see the shortcuts table in Part 3.

---

## Part 3 · Controls reference

{{CONTROLS}}

---

## Part 4 · Safety and troubleshooting

### If something goes wrong

- **Updating over the cable:** with USB LINK on, drop the update zip on http://192.168.155.1:8080/update. FM-STEP backs up the programs it replaces in `FMSTEP/backup/` first.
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
| `FMSTEP/PROJECTS/` | your projects, a folder each (0.20.0) |
| `FMSTEP/user/` | your sounds, the session and the project slots |
| `FMSTEP/samples/` | put your own WAVs here to chop them |
| `FMSTEP/MIXTAPE/` | MIXTAPE recordings |
| `FMSTEP/logs/` | logs |
| `FMSTEP/ENABLE` | FM-STEP is on while this file exists |

---

## Credits

FM-STEP is made by **Darren Alexander Cole**, with the help of Claude, Anthropic's AI. The release card's boot menu is **HS Boot by Henry Skillz** ([hs-boot-loader](https://github.com/Holla-Back-Entertainment/hs-boot-loader), MIT). FM-STEP is free software under the GNU GPL v3.0 or later; its source code is at [github.com/DarrenAlexanderCole/fm-step](https://github.com/DarrenAlexanderCole/fm-step). Third-party components and their licences: `FMSTEP/THIRD_PARTY.txt`.

**Inspiration.** FM-STEP is free and not sold. It learns by studying other instruments and credits what it learns from. Each REDUX instrument is written from scratch from its original's user manual: the Nord Electro 7, the Oberheim OB-X8, the Moog Minitaur, the Analogue Solutions Fusebox, the Soma Pulsar-23, the ARP 2600, the Yamaha DX7, the Groove Synthesis 3rd Wave, the Roland Juno-60, the Moog Subsequent 37, the Arturia DrumBrute Impact, the Jomox XBase 999, the Erica Synths x Hexinverter HexDrums, Drum Farm, the Yamaha MODX, the Arturia MiniFreak, the Novation Bass Station II, the Dreadbox Nymphes, the Sequential Prophet Rev2, the UDO Super 6, the Cre8audio West Pest, the Korg opsix, the Erica Synths Bullfrog Drums and SYNTRX II, the Roland JP-08 and the SOMA Lyra-8. No circuits, firmware or samples are copied, and those names belong to their owners. The sampler draws on Maschine's sampler and on the MPC's own way of chopping. Other MPC Sample projects share ideas with FM-STEP, including Melodee, Console, DFOS, MaiaOS and am-mod. FM-STEP takes no code from them. The full list of people, instruments and projects is in `FMSTEP/CREDITS.txt`.
