# FM-STEP controls (v0.16.5)

The bottom pill on every screen says what the controls do there. This is the full list.

## Everywhere

| Control | Does |
|---|---|
| Screen buttons (top) | **left** page down · **right** page up · **middle** the other face of this view (a page ↔ its visualizer, tracks notes ↔ mixer, step view follow ↔ hold bar; elsewhere back to the play view) |
| K1 · K2 · K3 | **pick-up**: a knob changes nothing until it reaches the value, then the value follows it. Wherever the knob sits away from the value, its dial, fader or bar shows a hollow mark where the knob is, a dotted path and an arrow the way to turn (0.9.53: all the time, the mixer's faders too) |
| DATA encoder | turn: page (play view), length (step view), notes ↔ mixer (tracks) · SHIFT + turn: fine-tune the last knob · SHIFT + push: reset the last knob to neutral (twice quickly: the whole page) |
| K1 · K2 · K3 | the three settings shown (colours: K1 cyan, K2 orange, K3 magenta); SHIFT for the alternates shown in orange |
| PLAY / STOP | start from the top / stop the sequencer (echoes ring out); STOP again = hard stop, silence in 30 ms |
| SHIFT + STOP, then STOP | **Exit to stock** (saves first) |
| SHIFT + STOP, then PLAY | **Power off** (saves first, then the MPC switches off; 0.14.3) |
| SHIFT + 16 LEVELS | **HELP** (0.10.0): quick reference in six pages · screen left / right, − / + or DATA: pages · any other button or a pad: close |
| TAP TEMPO | tap the tempo · hold + DATA: 1 BPM per click (+ SHIFT: 0.01 BPM, e.g. 120.84) · hold + K1 SWING, K2 REC QUANT, K3 USB LEVEL |
| RACK (SHIFT + PAD FX, or KNOB FX twice: MIXER, then RACK) | **MASTER** (LEVEL of the whole bus, MASTER COMP, LIMITER: DATA push switches them, off until you do) · middle button: **GLOBAL** (GROOVE: tempo, swing, rec quant · KEY: root, scale · USB LEVEL · DUB DELAY · REVERB · WARMTH · TAPE: each of these four has AMOUNT on K3, OFF until turned up · **MUTE GROUPS**: K1 START IN, the group a new pad sound starts in (GROUP 1 to start, OFF to 8; the pads of a group on a track cut each other, across all 8 of its banks), K2 PUSH MOVES THIS TRACK / ALL TRACKS, DATA push moves the pads there · **USB LINK**: PUSH or K1 on / off; on a computer on the USB-C cable open http://192.168.155.1:8080 for the live screen (/?bare for OBS), /logs and /update) · DATA picks the row |
| − / + | octave |
| SHIFT + − / SHIFT + + | **UNDO / REDO** (0.9.46): steps, sounds, mixer, track and pad effects, pads. One undo takes back one gesture (a burst of turns and presses); up to 40. The music keeps playing |
| NOTE REPEAT | **hold + pads: note repeat** (on the grid while playing; SEQ RECORD records the hits) · tap: next rate (1/4, 1/8, 1/8T, 1/16, 1/16T, 1/32) · SHIFT + hold: dub throw into the delay |
| SEQ RECORD | arm recording: pads record notes, knobs record locks |
| MUTE | TRACK MUTES → TRACK SOLOS → PAD MUTES → PAD SOLOS → TRACK MUTES … (pads toggle; any view button leaves; SHIFT + MUTE clears all) · on PAD MUTES / SOLOS, **PAD BANK pages the sample track's banks A–H** (SHIFT: back) |
| KNOB FX | **MIXER** (the tracks view, mixer face) · again: the **RACK** · SHIFT + KNOB FX: all pad effects off |
| PAD FX | tap: the **EFFECTS** view · hold PAD FX + pads 1–8: pick the fader effect · hold + pads 9–16: switch effects on / off · SHIFT + PAD FX: the **RACK** |
| Fader | rides the picked effect: LOW PASS · HIGH PASS · SLICER · STUTTER · DELAY (synced ping-pong) · REVERB · PAN · VOLUME. **DATA** (in the EFFECTS view, or while PAD FX is held) sets the picked one's second setting, **PUSH** puts it back (0.9.55): LOW / HIGH PASS **RESONANCE** · SLICER **RATE** and STUTTER **LENGTH** (AUTO or 1/4 … 1/32) · DELAY **REPEATS**, SHIFT + DATA **TIME** (1/16 … 1/2) · REVERB **SIZE** (ROOM → HALL → WASH as the fader comes up) · PAN the pan itself (PUSH: centre) · VOLUME **MASTER or T1–T16** (the fader picks the track's level up; its number lights in the track colour while it sounds; PUSH: MASTER) |
| LOOP (tap) / hold LOOP + pad | **PATTERN LENGTH** of the playing pattern (a tap keeps it up until LOOP again; works over CHOP / SAMPLE too): pads 1–7 = 1, 2, 4, 8 steps, 1, 2, 4 bars; pad 15 / 16 = one step less / more |
| SHIFT + LOOP | **PATTERNS** (banks A–H, 128 patterns) from anywhere · again: the **PAD MAP** of that bank · again: PATTERNS |
| ERASE + LOOP | clear the chain |
| SHIFT + ERASE (twice) | erase all: the selected track in the step view, or the whole pattern elsewhere · a third press within 5 s undoes · in CHOP / SAMPLE: **copy a pad** (hit the pad to copy, then where it goes; PAD BANK in between for another bank; ERASE cancels) |
| 16 LEVELS | the VISUALIZER ↔ the pages (knobs keep working): the mix as a landscape of its last ~2 s (front = now), with LOUD (LUFS), PEAK, PUNCH, STEREO (correlation, width), LOW / MID / HIGH balance, KEY and BPM |
| SAMPLE SELECT | **LIBRARY** (sampler): takes, WAVs and kits on the card · again: the pad shaper · SHIFT + SAMPLE SELECT: **SOUNDS** (sound slots) |
| CHOP | the pad shaper for the picked pad · again: the next page (ENV → … → REVERB, then it leaves) · SHIFT + CHOP: leave the sampler |
| SAMPLE RECORD (tap) | **MIXTAPE**: start recording the jam to the card · tap again: stop, then DELETE · LISTEN · KEEP on the screen buttons · SHIFT + tap: show the cassette · (holding it with a pad still saves a sound / project) |
| MAIN VOLUME | output level |

## Views

| Button | View | Pads |
|---|---|---|
| (start) | **Play**: 8 sound pages (INSTRUMENT, VOICE, OSCILLATOR, GAIN + COMP, LFO, AMP, SUB + FILTER, EQ) | play notes on the selected track |
| SEQ | **Tracks**: all tracks' notes · SEQ again (or SHIFT + SEQ): **Step edit** of the selected track | tracks: 1–8 select a track, 9–16 mute · steps: tap = step on/off · hold a step + K1/K2/K3 = note / velocity / length · hold + DATA = timing · hold + SHIFT + K = lock a setting · ERASE + pad = clear step · PAD BANK = next bar |
| Middle button / DATA (in Tracks) | **Mixer** face of the tracks view (also KNOB FX) | K1 LEVEL, K2 SEND A, K3 SEND B, SHIFT + K1 PAN (the selected track) · **ERASE + pad: reset that track's effects** (0.14.6: EQ flat; a sample track's TRACK FILTER open and MOD, DELAY, REVERB off; level, pan, sends and pad effects stay; SHIFT + − undoes) |
| SAMPLE | the selected track's **sound**: the 8 synth pages (tracks 1–8) or the pad shaper (tracks 9–16) | play notes / pads · on a sample track, **PAD BANK: its next bank (A–H)**, SHIFT + PAD BANK: back |
| SHIFT + LOOP | **Patterns** (banks A–H: left / right, DATA or PAD BANK change the bank) | tap = play that pattern · SHIFT + pads = chain · ERASE + pad = clear · CHOP + pad = copy here |
| PAD FX | **Effects** | 1–8 pick, 9–16 on/off |
| SAMPLE SELECT | **Library** (sampler) | pick the pad that gets the sound |
| SHIFT + SAMPLE SELECT | **Sounds** (banks A–D) | load · hold SAMPLE RECORD + pad = save · PAD BANK = next bank |
| SHIFT + pad 16 → PROJECT SLOTS | **Projects** (16 slots) | load · hold SAMPLE RECORD + pad = save · ERASE + pad = new project with these sounds |

## SHIFT + pad shortcuts

The pads' MPC labels, as far as FM-STEP has them. Shortcuts marked "—" do nothing yet.

| Pad | Does | Pad | Does |
|---|---|---|---|
| 1 FULL LEVEL | every hit at 127, on / off | 9 FADER | the EFFECTS view (fader effects) |
| 2 HALF SEQ | pattern half as long (undoable) | 10 REC QUANTIZE | record quantize on/off |
| 3 DOUBLE SEQ | pattern played twice over, locks too | 11 RESAMPLE | MIXTAPE (record what you hear) |
| 4 COUNT-IN | — | 12 SONG | PATTERNS and the chain |
| 5 COMPRESSOR | the MIXTAPE's COMP + FX page | 13 TRIM SAMPLE | the picked pad's TRIM page |
| 6 HALF SPEED | half tempo | 14 TIME CORRECT | the track's notes onto the steps (undoable) |
| 7 DOUBLE SPEED | double tempo | 15 WARP | — |
| 8 MIDI CONFIG | — | 16 PROJECT | **PROJECT** menu: SAVE · PROJECT SLOTS · NEW PROJECT · CLEAR PATTERN · CLEAR AUTOMATION · SAVE KIT · LOAD KIT · UNDO (DATA picks, PUSH does) |

## SEQ: STEPS | GRID | SONG (0.9.49)

The screen buttons pick the face: left **STEPS**, middle **GRID**, right **SONG** (0.9.57). SHIFT + PAD BANK holds the bar (no following).

| GRID | Synth track (piano roll) | Sample track (drum grid) |
|---|---|---|
| Rows | pitch, the KEY's notes shaded | the track's 128 pads (A01–H16, with names), 8 at a time |
| DATA · SHIFT + DATA | row up / down · an octave | row · a bank (16 pads) |
| Pads | the 16 steps of the bar (PAD BANK: next bar): put the row's note there; a tap on it takes it off | the same, for the row's pad |
| K1 · K2 · K3 | NOTE · VELOCITY · LENGTH of the picked note | VELOCITY · TIMING · LENGTH |
| Take a note off | tap it again (the row's note on that step) | tap it again |
| ERASE + pad | clear the step | clear the step |

A step holds up to 7 notes (a chord, or several pads); they share its length and timing.

**SONG** (0.9.57): the arranger. The song is a row of sections, each a pattern played a number of times (up to 64 sections); the lanes under it show what each track plays in each section.

| SONG | Does |
|---|---|
| Pads | drop the bank's pattern in after the picked section (lit: in the song; green: playing) |
| PAD BANK | the next pattern bank (A–H) |
| DATA | pick a section |
| K1 · K2 · K3 | the picked section's PATTERN · REPEATS (×1–16) · MOVE it earlier / later |
| ERASE | take the picked section out |
| PLAY | the song from the picked section; it **stops at the end** (arm the MIXTAPE to record the whole song in one take). PLAY in STEPS / GRID plays the patterns as before |

## EQ page

K1 LOW, K2 MID, K3 HIGH: centre is flat, right boosts to +18 dB, left cuts to a full kill (−36 dB). SHIFT + K1 / K2 / K3 move each band's frequency: low shelf 40–400 Hz, mid 200 Hz–5 kHz, high shelf 2–16 kHz. The low band also acts on the track's sub oscillator.

## MIXTAPE (the cassette recorder)

Tap SAMPLE RECORD and everything you hear is recorded to the card (after the effects, before MAIN VOLUME) as `FMSTEP/MIXTAPE/take 013 2026-12-04 0139.wav` (take number, date, time; 16-bit stereo 48 kHz). A take can run 20 minutes, or less when the card is nearly full; the cassette shows the time left. Keep playing and switching views while it records: a red counter stays in the top bar. Tap SAMPLE RECORD again to stop.

| On stop | Does |
|---|---|
| left: DELETE | throw the take away (press twice) |
| middle: LISTEN | play it back (again: pause) |
| right: KEEP | keep it (trimmed to IN–OUT if you trimmed it); SAMPLE SELECT finds it |
| DATA | trim: moves IN (PUSH switches to OUT and back; SHIFT + PUSH: fine) |

The question stays on screen until you answer it. Starting a new take keeps the last one whole.

The file is safe on the card even if FM-STEP stops unexpectedly (good up to the last second). Takes shorter than half a second aren't kept.

**The date and time**: the MPC's own clock is hours off, so FM-STEP takes the time from your computer: open any USB LINK page (http://192.168.155.1:8080) once and it is set and kept on the card. The cassette, the LIBRARY and SAMPLE SELECT's MIXTAPE folder show each take as TAKE 013 with TODAY 1:39 AM / YESTERDAY / DEC 2, newest first. Older takes without a date in the name use the file's time.

**MONITOR** (left button) is on by default: while the cassette is up or a take records you hear exactly what goes on the card. The meter under the knobs shows that level, holds peaks, marks -1 dB and says TOO HOT when the limiter is working (turn K1 REC LEVEL down).

**MIXTAPE FX** (the cassette's right button FX, or the COMPRESSOR page): six switches. DATA picks one, PUSH turns it on / off, K1–K3 set it:

| Stage | K1 · K2 · K3 |
|---|---|
| COMP | THRESHOLD · RATIO · MAKE-UP (SHIFT: attack / release) |
| EQ | LOW · MID · HIGH (the app's EQ: FLAT in the middle, down to KILL) · SHIFT: their frequencies |
| DRIVE | DRIVE |
| WIDTH | WIDTH |
| SEND A | on / off: the MIXTAPE's send to RACK A |
| SUPAGLU | PUSH steps OFF › LIGHT › MID › HEAVY: a bus glue compressor, with a GLUE meter |

The sound runs EQ › COMP › DRIVE › WIDTH › SUPAGLU › a clean limiter at -1 dBFS (nothing below that level is changed).

## Sampler LIBRARY

SAMPLE SELECT opens the **LIBRARY**: your MIXTAPE takes (newest first), then the WAVs and kits in `FMSTEP/samples`. Pads pick which pad gets the sound.

In SAMPLE SELECT's folder browser, **> MIXTAPE TAKES** sits at the top of every folder: PUSH opens FMSTEP/MIXTAPE with the newest take picked. After KEEP on the cassette, SAMPLE SELECT opens there by itself. UP goes as far as the top of the card (/ CARD).

| Control | Does |
|---|---|
| DATA | pick a take, file, folder or kit |
| Left | up a folder |
| Middle | LISTEN / stop (0.16.5: any WAV a pad takes: 8–32-bit, float, 44.1 / 48 / 96 kHz) |
| Right or PUSH | load onto the picked pad (opens the shaper) · a folder: open it · a kit: load it (every sample track's pads) |
| SHIFT + PUSH | **CHOP** (0.15.8, 0.16.0): the part onto pad 1, the CUT editor opens in **MAKE** (HITS / EVEN / GRID, below); MIDDLE or PUSH keeps the slices (mute group 1, MONO) |
| K1 / K2 / K3 | the CUT knobs (0.15.9): **K1 START · K2 ZOOM (SHIFT: scroll) · K3 END** of the part that loads, pointing into the view; SHIFT + K1 / K3 fine |
| SAMPLE SELECT | the pad shaper |

PLAY, STOP, SEQ REC, SAMPLE RECORD (MIXTAPE), TAP TEMPO, − / +, NOTE REPEAT, LOOP and PAD BANK keep working inside the sampler; any other view button leaves it.

## CHOP: pad design (0.9.46)

CHOP opens the pad picked (also a tap on CHOP in PATTERNS; CHOP + pad there copies a pattern). CHOP (or the right button) turns the pages: **ENV → TRIM → TUNE → KEY → EQ → FILTER → DELAY → REVERB**, then CHOP leaves. Hit a pad to hear it and pick it (0.13.4: pads pick the pad; DATA no longer steps through them).

| Control | Does |
|---|---|
| Middle button | **PAD ↔ TRACK** (shown under it): the effect pages for this pad, or for the whole sample track (all its pads, banks A–H) |
| EQ | K1 LOW · K2 MID · K3 HIGH · SHIFT: their frequencies (the track's EQ is its own, as on the instruments) |
| DATA (ENV) | 0.13.4: **zooms the wave** on the point of the knob turned last (ATTACK, DECAY or RELEASE), which stays put on screen · SHIFT + DATA moves the view · PUSH: the whole sound. The knobs never zoom by themselves |
| Left / right | ENV: ONE SHOT / GATE / LOOP / 1SHOT LOOP (a hit starts it looping, the next hit stops it) · TRIM / TUNE: pages · effect pages: page before / after |
| TRIM | **left: the CUT editor (RTS on this pad)** · the CUT knobs (0.15.8): **K1 IN · K2 ZOOM (SHIFT: scroll) · K3 OUT**, pointing into the view, SHIFT + K1 / K3 fine · **DATA moves the playhead** ▶ (SHIFT + DATA: a sample), always between IN and OUT · **the pad plays from what you touched last** (0.18.5): K1 → from IN, K3 → the last second up to OUT, DATA → from the playhead; the ▶ tag says which · **PUSH**: DATA zooms around the playhead instead (ZOOM chip), PUSH again: back · **SHIFT + PUSH: the whole sound** · SHIFT + RIGHT: SNAP to zero crossings · DATA never moves IN / OUT (0.18.3) |
| ENV: VOICES and choke (0.16.1) | **SHIFT + K1 VOICES**: MONO or POLY 2 / 4 / 8 · in a mute group, **SHIFT + left** the pad's role: BOTH, **MASTER** (cuts the group, never cut: a closed hat) or **RECEIVE** (cut by the group, never cuts: an open hat) |
| KEY (0.9.52) | the pad's sound across the 16 pads as keys (chords too; SEQ RECORD records them) · **PUSH: keep as keys on the track** (its pads play them everywhere) · **SHIFT + pad: tune the pad to that key** · K1 OCTAVE · K2 SCALE (CHROMATIC / the project's KEY) · K3 ROOT (the sound's note) |
| FILTER (0.9.50) | K1 HIGH PASS · K2 LOW PASS · K3 DEPTH · SHIFT: MOD (K1 TYPE: CHORUS, FLANGER, PHASER, TREMOLO, VIBRATO · K2 RATE · K3 AMOUNT; MOD is heard only once you turn AMOUNT up) |
| DELAY | K1 TIME (synced, 1/32 … 1/1) · K2 FEEDBACK · K3 AMOUNT · SHIFT + K3 TONE |
| REVERB | K1 SIZE · K2 TONE · K3 AMOUNT |
| SHIFT + LOOP | **PATTERNS**; from PATTERNS, SHIFT + LOOP opens the **PAD MAP**: the 16 pads of the bank on screen as they sit on the MPC (name, wave, mode, mute group, FX) · pads play and pick · DATA picks · PUSH / middle opens the pad · left / right: the track's banks A–H · SHIFT + LOOP again: PATTERNS |

SAMPLE IN (0.9.50): **the pad being sampled onto records** (again: stop; another pad picks the target) · middle: **INPUT EQ** (K1 LOW · K2 MID · K3 HIGH, SHIFT: frequencies, ERASE: flat; also while recording) · **left: RTS** (realtime slicing, below; SAMPLE goes back to the pad) · DATA / right: INPUT · **PUSH: MONITOR on / off** (off each time SAMPLE IN opens; it fades in) · **SHIFT + PUSH: MONITOR stays on** outside SAMPLE IN · K1 GAIN (the marker under the meters) · K2 MONITOR level · **K3 LENGTH**: FREE (up to 5 minutes) or 1 / 2 BEATS, 1 / 2 / 4 / 8 / 16 BARS (in the BPM heard on an input when sure, else the tempo; starts on the first hit, stops exactly on length). It shows the level on a dB scale, the spectrum, and the KEY and BPM it hears.

RTS, realtime slicing (0.10.2): **left** in SAMPLE IN arms it; the first pad you tap starts one take of the input, every tap after that cuts it there and the piece goes to the pad you hit; **PAD BANK** moves on to the track's next bank; **left** or STOP: done. **K3 SNAP**. 0.15.5: each tap is stamped by the engine, so the cut lands on the hit you heard; **SNAP HIT** (the default) puts it just ahead of the transient (also ZERO, and the beat grid 1 BAR … 1/32).

SAMPLE IN **START** (0.16.2, **SHIFT + K3**): **AUTO** (FREE at once, a set LENGTH on the first hit) · **NOW** · **HIT** (the first hit it hears) · **BAR** (the next bar line of FM-STEP's sequencer, to the frame; 0.16.5: with the sequencer stopped, the first hit, or the first bar if PLAY comes first). The screen says what it is waiting for. All SAMPLE IN knobs pick up.

**The CUT editor** (RTS on a pad; 0.15.5–0.16.0): on TRIM, **left** opens it for the pad picked. Pad 1 (the pad holding the sound, which is slice 1) plays it from IN; each **empty pad** tapped while it plays cuts a slice onto it; past pad 16 the next bank comes up. A **slice's pad plays just that slice** and picks it. **K1 START · K2 ZOOM (SHIFT: scroll) · K3 END** of the picked slice point into the view (SHIFT + K1 / K3: fine); **DATA** nudges the grabbed marker, **PUSH** sets it and plays; **SHIFT + DATA: SNAP**; **SHIFT + PUSH: FOLLOW**. **ERASE + pad** clears a slice, **ERASE + left** clears them all. **SHIFT + middle: SEND** the picked slice to the next pad tapped, **SHIFT + right: SEND ALL** from pad 1 of the bank. **MIDDLE: MAKE** (0.16.0): **K1 HITS / EVEN / GRID**, **K2** its amount (HITS: sensitivity · EVEN: 4 / 8 / 16 / 32 · GRID: 1 BAR … 1/16 at the tempo); the slices are recut as you turn and the pads play them; MIDDLE or PUSH keeps them (64 at most, into the next banks). **Left** or STOP: done; the source pad takes slice 1 and keeps the whole sound for later; the slices stay with the kit.

AMOUNT starts at 0 (off). A pad keeps its effects when it gets a new sound. The track's effects are its own settings, saved with the project and lockable on steps.

## Instruments (0.9.40)

Tracks 1–8 are synth tracks, and each can play any engine. The engines come in three families, picked with **SHIFT + K1** on the INSTRUMENT page (0.16.7):

| Family | Engines | What |
|---|---|---|
| **PLAITS** | 0–23 | Mutable Instruments' 24 Plaits models (VA + FILTER to HI-HAT) |
| **REDUX** | 24–49 | the instruments rebuilt from their manuals: NERD, 99OB, THUD, FBOX, SM23, MOD26, FM, WAVY, JUNE, SB37, IMPAC, X999, HEXD, FARM, OPX8, MFRK, BS2, NYMF, REV2, SUP6, WPST, OPSX, BFRG, STRX, JP08, LYRA |
| **OGFM** | to come | FM-STEP's own original synths (COMING until the first one) |

**K1** runs through the family's engines.

**FM** (0.14.5, the Yamaha DX7: six operators, its 32 algorithms; its track shows FM). The VOICE picture draws the algorithm as the DX's panel does: the filled boxes are heard (carriers), the others modulate what's under them.

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | ALGORITHM (1–32) · FEEDBACK (0–7) · VEL > BRIGHT (harder notes, more modulation) · RATE SCALING (higher notes, quicker envelopes) |
| OP 1 … OP 6 | RATIO (rests on the DX's coarse ratios 0.50, 1 … 31) · LEVEL (0–99) · DECAY (all the way up: held) · DETUNE (−7 … +7) |

**WAVY** (0.14.5, after the Groove Synthesis 3rd Wave: three wavetable oscillators layered; its track shows WAVY). Eight tables: ANALOG, RESO, VOCAL, ORGAN, GLASS, SYNC, PWM, DIGITAL.

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | CUTOFF · RESONANCE (LP 24 rings at the top) · EG AMOUNT (left closes, right opens) · TYPE (LP 24, LP 12, BP, HP) |
| OSC 1 / 2 / 3 | TABLE · WAVE (0–63, where the wave envelope starts) · LEVEL · PITCH (±24 semitones) |
| WAVE ENV | DEPTH (±63 waves) · TIME · MODE (SWEEP, LOOP, PING-PONG, STEPS) · SPREAD (each oscillator's envelope a little slower and later: the layers drift apart) |
| MOD | FM (OSC 2 into OSC 1, OSC 3 into OSC 2) · DETUNE (OSC 2 up, OSC 3 down) · SATURATION · SYNC (OSC 1 to OSC 2) |
| FILT EG | ATTACK · DECAY · SUSTAIN · RELEASE |

**The drum machines** (0.17.0): **IMPAC** (DrumBrute Impact), **X999** (XBase 999), **HEXD** (HexDrums) and **FARM** (Drum Farm) work like SM23: each factory sound is a piece of the kit (INSTRUMENT K2 picks it), each piece names its own knobs, every hit runs to its end, and the note you play tunes it (C4 as set). Put one on a track per piece, or several voices of one.

**SB37** (0.17.0, after the Moog Subsequent 37). VOICE: CUTOFF · RESONANCE (sings past 7) · EG AMOUNT (±) · SHIFT: MULTIDRIVE. Layers: OSC 1 and OSC 2 (OCTAVE, WAVE, LEVEL; SHIFT: KB RESET / HARD SYNC), TUNE (FREQUENCY, BEAT, GLIDE; SHIFT: GLIDE TYPE), MIXER (SUB, NOISE, FDBK; levels past 5 overdrive the filter), FILTER (SLOPE 6–24 dB, KB TRACK, VEL AMT), FILT EG (ADSR).

**OPX8** (0.17.0, after the Yamaha MODX's FM-X). VOICE: ALGORITHM (32 of the 88) · FEEDBACK (OP 8) · BRIGHT · SHIFT: FILTER (left low-pass, right high-pass). Layers: OP 1+2, 3+4, 5+6, 7+8 (both LEVELs, then the RATIOs on K3 and SHIFT), FORM (SINE / ALL / ODD / RES, SKIRT, RES; SHIFT: which operators), MOD EG (the modulators' envelope; the carriers follow the AMP page).

**MFRK, BS2, NYMF, REV2, SUP6** (0.18.0, after the Arturia MiniFreak, Novation Bass Station II, Dreadbox Nymphes, Sequential Prophet Rev2 and UDO Super 6): each has its filter on VOICE (cutoff, resonance, envelope amount; SHIFT + K3 its own extra) and its panel's sections as OSCILLATOR layers, with every SHIFT knob on K3; the line under each instrument's name says what it is. MFRK's oscillator TYPE is SHIFT + K3 on OSC 1 and OSC 2.

**WPST, OPSX, BFRG, STRX, JP08, LYRA** (0.19.0, after the Cre8audio West Pest, Korg opsix, Erica Synths Bullfrog Drums and SYNTRX II, Roland JP-08 and SOMA Lyra-8). BFRG is a drum machine like SM23 (the sound is the piece); the others are synths with their sections as OSCILLATOR layers and every SHIFT knob on K3. OPSX: each OP layer's SHIFT + K3 is the operator's MODE (FM, RING, FILTER, FILTER FM, FOLD …). LYRA's MOD DELAY is the track's DELAY send.

**JUNE** (0.16.8, after the Roland Juno-60; its track shows JUNE). Sliders read 0–10 as on the Juno's panel, so its manual's patch charts can be dialled straight in. There's one envelope, as on the Juno: the **AMP page** shapes both the VCF and (VCA ENV) the volume. The chorus works in stereo after the track's EQ.

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | FREQ · RES (10 rings on its own: bank 7 of the Juno's sounds plays the filter) · ENV · CHORUS (OFF, I, II) |
| DCO | WAVE (the PULSE and SAW buttons: OFF, PULSE, SAW, BOTH) · SUB (a square an octave down) · NOISE · OCTAVE (DOWN, NORMAL, UP) |
| PWM | PWM (MAN: square at 0, narrower up; LFO / ENV: how far it sweeps) · MODE (LFO, MAN, ENV) · LFO (vibrato) |
| LFO | RATE (0.3–20 Hz, a triangle shared by the track's voices) · DELAY (0–2 s after a key played detached) · VCF LFO |
| VCF + VCA | HPF (0 passes everything, 1–3 thin the bass) · KYBD · POLARITY (NORMAL, INVERT) · VCA (ENV, GATE) |

**NERD** (0.14.4, the Nord Electro 7's organs; its track shows NERD). The drawbars rest on 0–8; the picture shows the registration (888 000 000). Vibrato / chorus, drive and the rotary work on the whole track, as on the organ.

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | MODEL (B3, VOX, FARF, PIPE) · DRIVE · ROTARY (OFF, SLOW, FAST; the rotors speed up and slow down in their own time) · VIB/CHORUS (OFF, V1, C1, V2, C2, V3, C3) |
| BARS 1-3 | 16' · 5 1/3' · 8' · CLICK (key click; PIPE: the chiff) |
| BARS 4-6 | 4' · 2 2/3' · 2' · TONE |
| BARS 7-9 | 1 3/5' · 1 1/3' · 1' · SWELL (the expression pedal: never silent, darker as it closes) |
| PERC | LEVEL (OFF → loud) · DECAY (FAST → SLOW) · HARMONIC (2ND, 3RD) · POLY (off: only when no other key is down, as on the B3) |

PERC is B3 only, and while it's on the 1' drawbar is silent, as on the organ.

**99OB** (0.14.4, a voice of the Oberheim OB-X8; its track shows 99OB). The AMP page is the volume envelope. None of the filters self-oscillates, as on the OBs.

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | FREQ · RES · MOD (the filter envelope's amount, upward) · TYPE (X 2-POLE, XA 2-POLE, XA 4-POLE, HP, BP, NOTCH) |
| OSC 1 | WAVE (TRI, SAW, PULSE, SAW+PULSE) · PULSE WIDTH (both oscillators: square → gone) · LEVEL · X-MOD (OSC 2's saw bends OSC 1) |
| OSC 2 | PITCH (±24 semitones) · WAVE · LEVEL · SYNC (OSC 2 hard-synced to OSC 1) |
| CONTROL | DETUNE (OSC 2, ±25 cents) · VINTAGE (each voice a little out of calibration, and wandering) · NOISE · F-ENV > OSC 2 (the filter envelope sweeps OSC 2 by MOD: with SYNC, the classic sweep) |
| FILTER EG | ATTACK · DECAY · SUSTAIN · RELEASE |

**THUD** (0.14.0, a fat Moog bass after the Minitaur; its track shows THUD):

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | CUTOFF · EG AMOUNT (left closes, right opens) · RESONANCE · KEY TRACK |
| VCO 1 + 2 | WAVE 1 · WAVE 2 (saw → square) · VCO 2 FREQ (±1 octave) · BEAT (±50 cents) |
| MIX | VCO 1 · VCO 2 (past ~2/3 they overload the filter) · GLIDE (held notes, time per octave) · NOTE SYNC |
| FILTER EG | ATTACK · DECAY (also its release) · SUSTAIN · VELOCITY |

**FBOX** (0.14.2, after the Analogue Solutions Fusebox; its track shows FBOX). VCO 3 isn't in the mixer, as on the panel: you hear it through its SUB and VCO 3 > FREQ.

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | FREQ · RES (past ~0.91 the filter rings by itself) · MODE (12 dB: LP → NOTCH → HP → BP) · VEL > FREQ |
| VCO 1 | WAVE (saw → square → narrow pulse) · XMOD (VCO 2's square bends its pitch) · LEVEL · OCT (up one) |
| VCO 2 | TUNE (±5 octaves, rests on semitones) · WAVE · LEVEL · SYNC (hard-synced to VCO 1: sweep TUNE) |
| VCO 3 | TUNE (±5 octaves) · SUB (a square an octave under VCO 3) · NOISE · VCO 3 > FREQ |
| EG 1 | ATTACK · DECAY (also its release) · AMOUNT (left closes, right opens) · SUSTAIN |

**MOD26** (0.14.0, the ARP 2600's prewired voice; mono; its track shows MOD26; the AMP page's ADSR also opens the filter):

| Page | K1 · K2 · K3 · SHIFT + K3 |
|---|---|
| VOICE | CUTOFF · RESONANCE · **S&H** (the clock's random steps into pitch and cutoff) · ENV > FILTER |
| VCO 1 | TUNE · CROSS-MOD (VCO 2's sine bends it) · LEVEL · GLIDE |
| VCO 2 | TUNE · PULSE WIDTH · LEVEL · NOISE > PWM |
| VCO 3 | TUNE · SHAPE (saw → narrow pulse) · LEVEL · FINE |
| MOD | RING MOD (VCO 1 × VCO 2) · NOISE · COLOUR · CLOCK RATE (the S&H's speed) |

**SM23** (0.14.0 as DRUM, renamed in 0.17.1; after the Pulsar-23; its track shows SM23). INSTRUMENT K2 picks the piece: 1 KICK, 2 SNARE, 3 HAT, 4 TOM, 5 SHAKER, 6 CYMBAL. Every hit runs its own envelope to the end; SM23 on several tracks plays several pieces at once.

| Piece | VOICE: K1 · K2 · K3 · SHIFT + K3 | OSCILLATOR: K1 · K2 · K3 · SHIFT + K3 |
|---|---|---|
| KICK | TUNE · PITCH (the jump) · DECAY · ATTACK | DRIVE (tri → sine → square) · NOISE > PITCH · CLICK · DROP |
| TOM | TUNE · PITCH · DECAY · ATTACK | DRIVE · SKIN · CLICK · DROP |
| SNARE | TUNE (its noise) · BODY · DECAY · ATTACK | MIX (pink → spectral) · CLAP · BAND · WIRES |
| HAT, SHAKER, CYMBAL | TUNE · WARP · DECAY · ATTACK | HIGH-PASS · RESONANCE · METAL |

| Page | K1 · K2 · K3 (SHIFT: the orange one) |
|---|---|
| INSTRUMENT | the engine in its family (an instrument loads its first sound) · its factory sounds · voices · SHIFT + K1: the family (PLAITS / REDUX / OGFM) |
| VOICE | the synth's own controls, its picture on screen (e.g. ADDITIVE: BRIGHT, ODD/EVEN, PARTIAL DECAY, SHIFT+K1 STRETCH; FM: ALGORITHM, RATIO, INDEX, SHIFT+K3 FEEDBACK) |
| OSCILLATOR | one layer per oscillator / operator: the **middle screen button** steps through them (MONO OSC 1-3, SUBTRACTIVE OSC 1-2, FM OP 1-4, BASS OSC + FILTER / SUB, NOISE BAND / TEXTURE, ADDITIVE PARTIALS / COLOUR, GRANULAR SOURCE / MOTION). SHAPE is smooth: sine → tri → saw → square → narrow pulse. TUNE rests on the semitones; SHIFT+K3 FINE (every instrument's SHIFT knob is K3) |
| GAIN + COMP | GAIN (+24 dB) · COMP (with its own make-up; 0 = off) · ATTACK · SHIFT+K3 RELEASE: the start of the track's chain |
| LFO | middle button: CUTOFF · RESONANCE · DEPTH (the LFO drawn around the cutoff) · SHAPE (smooth: sine, tri, saw, square, S&H) · RATE (synced) · DEPTH · SHIFT+K3 TARGET (cutoff, pitch, VOICE K1, level, pan) |

A sound made before 0.9.40 (CLASSIC, in the Sounds banks) shows its old SOUND knobs on VOICE and its MODEL on OSCILLATOR. The mixer has each track's LEVEL and PAN; SUB + FILTER has DRIVE on SHIFT + K3.

## MIDI IN and MIDI LEARN

Plug a keyboard or pad controller into the MPC's **MIDI IN** jack (a 3.5 mm TRS-to-MIDI adapter, type A), or send MIDI over the **USB-C cable** from a computer or iPad. It plays the track you're on: instruments get the notes themselves, sample tracks get their pads from **C1 = pad 1**.

**A USB controller** (Midi Fighter, keyboard, pads) can't plug straight into the MPC: its USB-C port connects to a computer and doesn't power or host devices. Plug the controller into the computer instead, connect the MPC to the same computer, and open `tools/fmstep-midi-bridge.html` in Chrome or Edge. It sends the controller's notes and knobs to the MPC over the USB-C cable.

**MIDI LEARN**: RACK › GLOBAL › **MIDI IN**, PUSH. Move a knob, fader or button on the controller, then turn K1, K2 or K3, or press PLAY, STOP, REC or SAMPLE RECORD. PUSH again when done. SHIFT + PUSH forgets every link.

## FILES over the cable (USB LINK)

With GLOBAL › USB LINK on, open **http://192.168.155.1:8080/files** on the computer: the card's folders. Drop files or whole folders onto the box to copy them into the folder you're in (sample packs keep their folders; put them in FMSTEP/samples to find them in SAMPLE SELECT). **download** gets a file, **zip** a whole folder. FM-STEP's program folders are read only.

## FM-STEP DRUMS

An original kit FM-STEP makes on the card (FMSTEP/samples/FM-STEP DRUMS, 16 sounds, free to use). PROJECT › LOAD KIT › FM-STEP DRUMS puts it on track 9, pads A01–A16.

## PROJECT menu (SHIFT + pad 16)

DATA picks, PUSH does, any other button closes.

| Item | Does |
|---|---|
| SAVE · THE PROJECT AND ITS SAMPLES | saves to the project's slot (or the first empty one): instruments, patterns, song, automation and every sample pad with its chops |
| NAME PROJECT | DATA letter · PUSH / + next · ERASE / − delete · right button DONE |
| PROJECT SLOTS · LOAD | the 16 slots: a pad loads (samples too); SAMPLE RECORD + pad saves to that slot |
| NEW PROJECT · CLEAR SAMPLES | empty project, every sample pad cleared (press twice; the old one goes to PROJECTS/BEFORE_NEW) |
| NEW PROJECT · KEEP SAMPLES | empty patterns, same sounds and pads |
| CLEAR PATTERN, CLEAR AUTOMATION, SAVE KIT, LOAD KIT, UNDO, OUTPUT CHECK | as before |
| EXPORT · PROJECT FOLDER (0.16.4) | `FMSTEP/EXPORT/<name>/`: `project.json`, `kit.json` and `samples/` (a copy of every WAV the pads use), copied in the background · SAMPLE SELECT loads the folder's `kit.json` with its samples |
