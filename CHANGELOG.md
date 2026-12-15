# Changelog

Dates and times are UTC. The detailed log with measurements and pictures is on the press page (`docs/press`).

## 0.20.1 — Export to the stock MPC (15 Dec 2026)

- **EXPORT · STOCK MPC PROJECT** (PROJECT menu) writes `FMSTEP/EXPORT/<NAME> MPC/`: `<NAME>.xpj`
  and `<NAME>_[ProjectData]/` with the WAVs, laid out as the MPC Sample's own software saves a project
  (firmware 1.3.0.12). It is built from a project the MPC saved, changing only what FM-STEP fills in.
- Each sample track (9–16) with pads becomes a drum track. Pad A01–H16 is the MPC's pad 1–128. A chop
  stays a slice of one WAV. Tune, level, pan, mute group and voices come along.
- Each pattern with notes on those tracks becomes a sequence (A1, A2…) at the project's tempo, with
  velocity, gate, swing and micro timing. 12-step patterns become a bar of 3/4.
- KEY notes get pads of their own at the top of the program, each tuned to its note.
- Not yet: synth tracks (bounce to audio is next), pad envelopes, pad FX, reverse, the song.

## 0.20.0 — A project is a folder (15 Dec 2026)

- **SAVE writes the project to its own folder**, `FMSTEP/PROJECTS/<its name>/`:
  - `<name>.fmstep` holds everything but the audio: every track's instrument and settings, the
    patterns and their automation, the song, the mixer and rack, and the pads (which sample,
    chops, trims, envelopes, groups);
  - `samples/` and `mixtape/` hold a copy of every sample and MIXTAPE take the pads use.
- A sample is copied in the first time the project uses it, in the background; later saves only
  rewrite the `.fmstep`. Nothing in the folder is ever deleted, and deleting a take no longer
  silences a saved project.
- **The `.fmstep` alone** carries the control information: on the card it was made on it finds
  its samples where they came from; elsewhere those pads show as missing.
- **OPEN PROJECT** (PROJECT menu) opens any `.fmstep` from SAMPLE SELECT, where projects show in lime.
- **PROJECT SLOTS** point at folders. A project saved to a second slot, or another project of the
  same name, gets a folder of its own (`NAME 2`). Slots saved before 0.20.0 still load, and become
  folders when saved again.
- **EXPORT** writes the same folder to `FMSTEP/EXPORT`, as a copy that stays put.
- SAVE on a project never saved picks the first free slot as it is on the card (it could pick
  a used one after a restart, before PROJECT SLOTS had been opened).

## 0.19.3 — The last eight PLAITS pictures: all 24 done (14 Dec 2026)

- **ADDITIVE**: the 24 harmonics as organ pipes, as loud as Plaits' own formula makes them, the
  peak marked; the wave they add up to.
- **SPEECH**: a mouth shaping the vowel (A E I O U), or saying the word, with the word itself big:
  Plaits' five banks of real words (colours, numbers, letters, NATO, synth words) and the ones
  after it; the vowel's formants, shifted by TIMBRE.
- **SWARM**: eight sawtooth birds in flight at their pitches, flickering as their grains fire,
  trails as long as the grains; the eight pitches on a ladder.
- **PARTICLE**: a night sky of dust, each speck a soft haze or a ringing streak, as MORPH sets.
- **STRING**: the string between its bridges, plucked into a sharp or round shape, then ringing,
  stiffer as HARMONICS turns; how long it rings under it.
- **BASS DRUM**: the kick from the front, swelling on each hit, beside its wave: the pitch drop,
  the decay, the drive's flat tops.
- **SNARE**: the head from above, its vibration patterns lit as TIMBRE mixes them, and the wires
  underneath buzzing.
- **HI-HAT**: two cymbals, apart as far as MORPH opens them (CLOSED to OPEN), shimmering with metal
  glints or a mist of noise; the high-pass.

## 0.19.2 — Eight more PLAITS pictures (14 Dec 2026)

- **PHASE DIST**: a clock face whose marks bunch where the bent clock reads the sine, the bend
  itself, and the wave it gives.
- **DX7 BANK A / B / C**: the patch itself, read from Plaits' 96 DX7 patches. The cartridge's 32
  slots; the algorithm as a constellation (carriers on the horizon, modulators above, each star as
  bright as its operator's level, with its ratio); the first carrier's envelope at MORPH's stretch.
- **WAVE TERRAIN**: the landscape as a heat map (Plaits' own formulas and wavetables), the circle
  you walk on it, the walker, and the wave the walk gives.
- **STRING MACHINE**: the chord's notes as strings, drawn in the registration's teeth, split into
  three shimmering copies by the ensemble; the 8' 4' 2' drawbars.
- **CHIPTUNE**: pixels. The arpeggio as a piano roll, stepping on with each note, the bass under it,
  and the synced square as stairs.
- **GRANULAR**: the grains firing once per cycle of the note in two formant lanes, and the spectrum
  with its two humps.
- Eight models are left: ADDITIVE, SPEECH, SWARM, PARTICLE, STRING and the three drums.

## 0.19.1 — PLAITS pictures, and what each knob does (14 Dec 2026)

- A Plaits model's VOICE page has a new frame. The top line: the model, what it is, and a map of
  the 24 models. The bottom line, over each knob: what that knob does on this model, with its
  value (CHORD MINOR 7, INVERSION 6 / 20, CLOCK 880 HZ, RATIO 1 : 2.00). Turning a knob lights its
  words and its H / T / M tags in the picture.
- Eight models have their own moving pictures, drawn from Plaits' own maths:
  - **VA + FILTER**: the wave through the real filter, and the filter's curve over the harmonics.
  - **ANALOG**: the two oscillators, their sum, and two clock hands apart by the detune.
  - **WAVESHAPER**: the triangle, the shaper's curve, the folded wave with a spark at each fold.
  - **2-OP FM**: a flower whose petals are the ratio and their depth the index; the wave out.
  - **WAVETABLE**: the bank's 64 real waves as a grid, the cursor, the wave that plays.
  - **CHORDS**: a keyboard with the five voices lit and named; drawbars or the wave.
  - **NOISE**: the held noise as steps, the clock as ticks, the filter LP > BP > HP.
  - **MODAL**: the struck bar bending in its modes, the mallet, the modes by material.
- The other 16 models show their legends and the dot field, until their pictures come.

## 0.19.0 — Six more for REDUX, each with its own picture (14 Dec 2026)

- **WPST**, after the Cre8audio West Pest (engine 44): a wavefolder of up to 6 folds into a
  vactrol-style low-pass gate whose tail darkens as it closes, through-zero FM, the multi-tool
  (decay, LFO, random, key) into the fold. Its picture: the folded wave as a ribbon behind a gate
  that opens with each note.
- **OPSX**, after the Korg opsix (45): six operators, all 40 algorithms and ALG FB, and each
  operator's MODE: FM (also SAW3 and LOFI), RING, FILTER LP / BP / HP / NOISE, FILTER FM and FOLD.
  Its picture: an orrery, the operators orbiting the output, drawn by their modes.
- **BFRG**, after the Erica Synths Bullfrog Drums (46): its seven sample voices (kick, snare, tom,
  clap, metal, hat, cymbal) as synthesised stand-ins that still take the Bullfrog's sample controls
  (PITCH as speed, START, LOOP, REVERSE, the DJ filter). Its picture: a pond; every hit a stone.
- **STRX**, after the Erica Synths SYNTRX II and the Synthi AKS (47): three oscillators, ring mod,
  HPF into LPF, the looping trapezoid envelope, seven matrix routes on knobs, DRIFT. Its picture:
  the pin matrix with pulses running along the routes, a Lissajous scope and the trapezoid.
- **JP08**, after the Roland JP-08 / Jupiter-8 (48): two VCOs with CROSS MOD and SYNC, the HPF,
  the 12 / 24 dB VCF, ENV-1, the LFO with delay. Its picture: the planet Jupiter, its bands the
  VCOs, the Great Red Spot the filter, moons at the LFO rate.
- **LYRA**, after the SOMA Lyra-8 (49): each note a Lyra pair with SHARP, MOD from the next pair
  (OPEN or LOOP), the HYPER LFO or total feedback, the sensor envelope with HOLD, distortion.
  Its picture: a lyre's eight strings, cross-linked by glowing threads.
- REDUX now holds 26 instruments. Where a manual gives no values, the ranges are ours; BFRG's
  sounds stand in for samples, LYRA's MOD DELAY is the track's DELAY send.

## 0.18.5 — TRIM: the pad plays from what you touched last (14 Dec 2026)

- **The pad follows the control you touched last.** After K1 (IN) it plays from IN; after K3
  (OUT) it plays the last second up to OUT, so you hear the cut; after the encoder it plays from
  the playhead. In 0.18.3 it always went to the playhead once it had been moved, even while you
  were setting IN and OUT. A tag at the top left says which: ▶ IN, ▶ END 1 S or ▶ PLAYHEAD.
- **The playhead stays between IN and OUT**, however fast the encoder turns, and comes along when
  IN or OUT is moved past it. It's dimmed when the pad isn't playing from it.

## 0.18.4 — Track colours that stand apart (14 Dec 2026)

- The 16 track colours ran round the colour wheel in order, and tracks 9-16 were lighter copies
  of 1-8, so pads next to each other looked alike. Now there are 16 different hues, placed so each
  pad differs strongly from the ones beside, above and below it (at least a third of the way round
  the wheel). Bottom row, tracks 1-4: orange, white, purple, lime; 5-8: blue, red, green, magenta;
  9-12: yellow, sky, pink, mint; top row, 13-16: violet, amber, cyan, peach. The screen's track
  colours and the sample banks A-H follow.

## 0.18.3 — TRIM: DATA moves a playhead, not IN / OUT (14 Dec 2026)

- On CHOP › TRIM the encoder used to nudge the IN or OUT you touched last, which made it easy to
  undo a careful trim. Now **DATA moves a playhead** (a white line with ▶ and its time; SHIFT +
  DATA: a sample at a time), the view scrolling to keep it in sight, and **the pad plays from the
  playhead**: check any spot without touching IN or OUT. K1 and K3 still move IN and OUT, K2 zooms.
- **PUSH** switches DATA to zooming the whole wave around the playhead (a ZOOM chip shows it);
  PUSH again goes back. **SHIFT + PUSH** shows the whole sound (TRIM's FOLLOW is gone; the playhead
  covers it). The CUT editor (RTS on a pad) is unchanged.

## 0.18.2 — SAMPLE IN: purple while waiting, red while recording (14 Dec 2026)

- The pad you sample onto was red whether it was only picked, armed and waiting for the first hit
  or the bar, or really recording, so a waiting pad looked like a recording one. Now it's dim
  purple when picked, bright purple when armed and waiting, and red only while the take records.
  It changes the moment the take starts.

## 0.18.1 — Every instrument's VOICE picture is its own (13 Dec 2026)

- Twelve VOICE pictures were the same filter curve and the five drum machines the same decaying
  wave. Each now draws what makes it that instrument: 99OB's two oscillators layered, THUD's fat
  glowing wave, FBOX's three VCOs, MOD26's patch and S&H staircase, WAVY's wavetable waterfall,
  JUNE's slider bank and chorus, SB37's signal flow with the feedback loop, OPX8's operators as
  spectral bars, MFRK's oscillator-type icons and Cycling Envelope loop, BS2's acid scope, NYMF's
  smoke, REV2's shape strip, SUP6's SUPER fan; SM23 a living cell, IMPAC its pad grid, X999 the
  kick with its attack gate (a 909 step strip for the rest), HEXD a honeycomb, FARM its field.
- They react to the knobs and move gently while the track plays (the mixer's level drives them),
  and sit still when it's quiet. NERD and FM keep theirs. Each draws in about the time the old
  one did.

## 0.18.0 — Five more synths for REDUX: MFRK, BS2, NYMF, REV2, SUP6 (13 Dec 2026)

- **MFRK**, after the Arturia MiniFreak (engine 39): two digital oscillators, each with 10 types
  (BasicWaves, SuperWave, Harmo, KarplusStr, Waveshaper, Two Op FM, Formant, Chords, Noise,
  Wavetable; Osc 2 also FM/RM, Multi Filter and Destroy), the 12 dB LP/BP/HP filter that sings,
  and the Cycling Envelope (ENV, RUN, LOOP) into pitch, timbre, wave, cutoff and the VCA.
- **BS2**, after the Novation Bass Station II (40): two oscillators and a locked sub, ring mod,
  sync, the Classic filter (12/24 dB LP/BP/HP) and the Acid diode ladder, overdrive before the
  filter and distortion after it, the Mod Env, glide.
- **NYMF**, after the Dreadbox Nymphes (41): one oscillator with wave sweep, PW, sub and noise,
  the 4-pole low-pass that self-oscillates in tune, the high-pass, the filter EG, LFO 1 with
  delay, fade and one-shot. POLY and UNISON are the track's VOICES and UNISON.
- **REV2**, after the Sequential Prophet Rev2 (42): two DCOs with shape and shape mod, sub, sync,
  noise, slop, the Curtis filter in 2 or 4 poles, the filter and aux envelopes, glide.
- **SUP6**, after the UDO Super 6 (43): two DDS oscillators with SUPER, cross mod and sync,
  X-FADE, the 4-pole low-pass with its high-pass, ENV 1 with LOOP, LFO 1 to PWM / SUPER. FM-STEP's
  voices are mono, so its binaural stereo isn't here.
- REDUX now holds 20 instruments. Arpeggiators, sequencers, effects and mod matrices stay out;
  where the manuals give no values, the ranges are ours. All sit within about 1.5x of 99OB on the
  CPU (SUP6 with SUPER, an ALT wave and cross mod together: about 1.8x).

## 0.17.2 — A pad's LEVEL can be automated (13 Dec 2026)

- **CHOP › TUNE K3 (LEVEL) records under SEQ RECORD.** With SEQ RECORD on and the pattern
  playing, turning a pad's LEVEL records the ride on each step it passes, like any other knob.
  Play it back and the pad's volume follows: fades, swells, drops on one hit.
- It's that pad's level only: other pads on the track keep theirs, and the pad's own LEVEL
  stays where it was (the ride is the automation on top). A ride takes one of a step's four
  locks; it shows as PAD LEVEL with the pad and level (A05 72). While you record, the knob shows
  LEVEL ● and the ride's value.
- The level glides between steps (about 2 ms), so a recorded ride doesn't click.
- One pad per step per track: riding a second pad's LEVEL on the same step replaces the first.

## 0.17.1 — DRUM is now SM23 (13 Dec 2026)

- The Pulsar-23 instrument is renamed **SM23**, after the Soma Pulsar-23 its manual comes from,
  in the same spirit as the other REDUX names. Its tracks, chips and pages show SM23. It's the
  same engine (28), so projects and saved sounds that use it open as before.

## 0.17.0 — Six more for REDUX: SB37, IMPAC, X999, HEXD, FARM, OPX8 (13 Dec 2026)

- **SB37**, after the Moog Subsequent 37 (engine 33): two oscillators with a continuous wave,
  a square sub, pink noise, a mixer that overdrives the filter past 5, a ladder with 6/12/18/24 dB
  slopes that sings past RESONANCE 7, FEEDBACK, MultiDrive, its own filter EG, three glide types.
- Four drum machines, each working like DRUM (the sound is the piece, the note tunes it, every hit
  runs to its end):
  - **IMPAC**, the Arturia DrumBrute Impact (34): kick, two snares, two toms, cymbal, cowbell, two
    hats and the FM drum, each with its COLOR and an ACCENT; the distortion per hit.
  - **X999**, the Jomox XBase 999 (35): its bass drum in detail (the attack gate of 0.5-4.5 ms,
    harmonics, EQ 1-7, compress, LIN / SEM tuning), snare, toms; synthesised stand-ins for its
    sample voices (hats, clap, rim, crash, ride, with their 909 / 808 / CR7 / JMX choices).
  - **HEXD**, the Erica Synths x Hexinverter HexDrums (36): BD9 and 808-style kicks, the Mutant
    Machine, snare, clap, rim, hats; the crash and ride are synthesised (the real one plays samples).
  - **FARM**, Drum Farm (37): all sixteen of its models, with an FX layer (distort, fold, crush,
    ring, dive, compress, DJ EQ).
- **OPX8**, the FM-X engine of the Yamaha MODX (38): eight operators, 32 of its 88 algorithms
  (the manual doesn't draw them: the set is ours), spectral forms ALL / ODD / RES, feedback, a
  shared modulator envelope and a filter. Its sample engine (AWM2) isn't here.
- REDUX now holds 15 instruments; the INSTRUMENT picture pages through them ten at a time.
- Where a manual gives no circuit values (most don't), the ranges are ours. All are lighter on the
  CPU than 99OB except SB37 (the same) and OPX8 (about twice FM).
- Each new instrument lives in its own files (`dsp/inst_*.h`, `inst_*.go`); a test loads every
  factory sound of every instrument and draws its pages.

## 0.16.8 — JUNE: the Juno-60 joins REDUX (13 Dec 2026)

- **JUNE**, written from the Roland Juno-60's owner's manual (engine 32, in REDUX; SHIFT + K1 on
  INSTRUMENT, then K1 to the end). A DCO with the PULSE and SAW buttons, SUB (a square an octave
  down) and NOISE; PWM by LFO, hand or ENV; the HPF's four positions; a 24 dB VCF up to
  self-oscillation, with ENV (NORMAL or INVERT), LFO and KYBD; one LFO for the track, a triangle,
  0.3-20 Hz, faded in by DELAY after a detached key; VCA ENV or GATE; and the **chorus I / II**,
  in stereo, after the track's EQ.
- **One envelope, as on the Juno:** the AMP page shapes the filter and the volume together.
- Sliders read 0-10 like the panel. The nine factory sounds are the Juno's own patches from
  its manual's charts: STRINGS, BRASS, ORGAN, BASS, MELLOW PIANO, PWM CHORUS, FUNK, SPACE HARP
  and SYNTH DRUM (the filter alone, ringing).
- The DCO doesn't drift and has no portamento, as the manual says. It gives no filter slope,
  corner frequencies or chorus figures; the ladder, the HPF corners and the chorus's rates
  (I 0.5 Hz, II 0.83 Hz) are our choices.
- The INSTRUMENT picture shows up to ten chips at once (five a row), so all of REDUX fits.
- About as heavy as 99OB on the CPU.

## 0.16.7 — Three engine families: PLAITS, REDUX, OGFM (13 Dec 2026)

- **SHIFT + K1 on INSTRUMENT picks the family.** **PLAITS** is Mutable Instruments' 24 models
  (engines 0-23, the old CLASSIC sounds), **REDUX** is the instruments rebuilt from their
  manuals (NERD to WAVY, engines 24-31), and **OGFM** is for FM-STEP's own original synths. Picking PLAITS puts a fresh Plaits sound on ANALOG on the track; picking REDUX loads NERD.
  OGFM shows COMING until its first instrument. The track's level, pan and EQ stay.
- **K1 runs through the family's engines.** On a Plaits sound it now reaches all 24 models,
  not only the instruments.
- The INSTRUMENT picture shows the three families (the track's is lit) and the family's engines
  a page at a time, with "2 / 4" when there are more.
- Ready for more instruments: a new one takes the next engine number, so engines
  already saved in projects and sound slots keep their meaning. A test checks the app and the
  engine agree on how many instruments there are.

## 0.16.6 — SEQ RECORD puts each hit where you played it (12 Dec 2026)

- **No more clumping in SEQ RECORD.** The pads were read once a screen frame, so a hit waited
  20-80 ms (more on a busy screen) before the sequencer saw it, and the output buffer adds
  another 20 ms on top. Hits played on the beat you heard came in about half a step late, by a
  different amount each time, so they rounded onto either side of the beat: quarter notes landed
  on steps 3, 7, 11, 14, 18, 22, 25, 29 in the jam log. Now the panel is read on its own and each
  hit is stamped as it arrives. The engine puts the note where it was played, as heard, on the
  nearest step: the one playing, one already played this pass, or the next.
- A hit that lands on a step already playing that note doesn't sound twice.
- The UI loop wakes as soon as a pad is hit, instead of after its next pause.

## 0.16.5 — LISTEN plays any WAV; BAR while stopped starts on the hit (12 Dec 2026)

- **SAMPLE SELECT's LISTEN plays every WAV a pad can load.** It only played 16-bit 48 kHz
  files, so a 44.1 kHz sample pack (or 24-bit, float, 96 kHz) was silent while browsing, though
  its sounds loaded onto pads fine. The engine now streams any of them at 48 kHz
  (`dsp/wavsrc.h`), with the same place, IN / OUT and LOOP as before.
- **START BAR with the sequencer stopped starts on the first hit.** Sampling another machine
  with FM-STEP stopped, BAR waited for a bar that never came. It now starts on the first hit
  it hears, or on the first bar if you press PLAY first. Playing, it waits for the next bar as
  before. The screen says which.

## 0.16.4 — EXPORT: the project as a folder that travels (12 Dec 2026)

- **UTILITY › EXPORT · PROJECT FOLDER** writes the project to `FMSTEP/EXPORT/<its name>`:
  `project.json` (patterns, song, mixer, sounds), `kit.json` (the pads: sounds, chops, trims,
  envelopes) and `samples/` with a copy of every WAV the pads use: MIXTAPE takes, chops,
  samples. Deleting a take later keeps the export whole. A project with no name is named for the
  date and time; a second export of the same name goes next to the first (`DUB SUB 2`).
- The copies are made in the background, so playing goes on; the screen says when it's done,
  how many samples and MB, and if a pad's file was already gone.
- **Loading it back:** SAMPLE SELECT › FMSTEP › EXPORT › the folder lists `kit.json` as a kit;
  loading it brings the pads back with their samples from the folder.

## 0.16.3 — KEY, GRID and SONG knobs pick up (12 Dec 2026)

- **The last knobs that stepped a click at a time now pick up**, as every other knob does: KEY
  (OCTAVE, CHROMATIC / SCALE, ROOT), the GRID's picked note (NOTE, VELOCITY, LENGTH; drums
  VELOCITY, TIMING, LENGTH) and SONG (PATTERN, REPEATS, MOVE). They stalled at the knob's end
  stops; now the knob takes the value up as it passes it, and its whole travel covers the range.
  A newly picked note or section is picked up afresh, so nothing jumps to where the knob was left.
  The pick-up shows on their knob bars.

## 0.16.2 — SAMPLE IN starts on the bar or the hit; its knobs pick up (11 Dec 2026)

- **START (SHIFT + K3 on SAMPLE IN): when a take begins.** **BAR** starts it on the next bar
  line of FM-STEP's sequencer, to the frame (stopped: when PLAY starts), so a 1 BAR take is
  exactly that bar and loops clean. **HIT** waits for the first hit it hears, now with a FREE
  length too. **NOW** starts as you hit the pad, a set length too. **AUTO** is as it was (FREE at
  once, a set LENGTH on the first hit). The screen says what it waits for.
- **SAMPLE IN's knobs pick up:** GAIN, MONITOR, LENGTH, RTS SNAP and the input EQ took a step a
  click and stalled at the knob's stops; they now take their value up as the other knobs do.

## 0.16.1 — VOICES and choke roles: MONO / POLY, MASTER / RECEIVE (11 Dec 2026)

- **VOICES per pad (SHIFT + K1 on ENV):** MONO, as every pad was (a hit cuts the pad's last),
  or POLY 2 / 4 / 8: its hits ring on over each other (cymbals, long one-shots, rolls), the
  oldest let go past that many.
- **A pad's role in its MUTE GROUP (SHIFT + LEFT on ENV):** BOTH, as before (it cuts the others
  and they cut it); **MASTER**, it cuts the others and nothing cuts it; **RECEIVE**, the others
  cut it and it cuts none. Hi-hats: the closed hat MASTER, the open hat RECEIVE, and the open
  hat stops when the closed one plays, never the other way round.
- Both stay with the kit and with the pad when it gets a new sound. The engine's rules are in
  dsp/padchoke.h, and a test builds and checks them on the Mac and in CI.

## 0.16.0 — MAKE: chop a break on its hits (11 Dec 2026)

- **CHOP cuts on the hits.** SHIFT + PUSH in SAMPLE SELECT opens the CUT editor in **MAKE**,
  with the part cut where its drum hits start, each slice just ahead of its attack on a zero
  crossing (as SNAP HIT puts a tap). The pads play the slices at once.
- **MAKE**, MIDDLE in the editor (RTS on a pad): **K1** picks the way, **HITS**, **EVEN** (4 / 8
  / 16 / 32 equal slices) or **GRID** (1 bar to 1/16 at the tempo), and **K2** its amount
  (HITS: SENSITIVITY). The slices change as you turn. MIDDLE or PUSH keeps them; then K1 / K3
  fix any one. The way you used last is kept for next time.
- Slices go onto the pads from the sound's own pad on (pad 1 for a CHOP), on into the next
  banks, 64 at most. Pads a re-cut leaves are emptied. Slices take the sound's MUTE GROUP, so a
  CHOP's slices cut each other as before.
- On made-up breaks of kicks, snares, hats and soft hits at 70%, 93-100% of the hits were cut
  on, and none on nothing; the misses are the quietest, which a higher SENSITIVITY takes.

## 0.15.9 — SAMPLE SELECT gets the CUT knobs (11 Dec 2026)

- **K1 START · K2 ZOOM · K3 END on the part of a file you take,** as on TRIM and RTS: K1 / K3
  point into the view on screen (picked up, no jump), K2 zooms on the marker touched last
  (down to a quarter second across the screen; SHIFT + K2 scrolls), SHIFT + K1 / K3 move finely.
  K1 took a 50th of the part a click and K3 set how much was taken, both stalling at the knob's
  stops; on a 20-minute MIXTAPE take you couldn't get near a hit. The wave now shows the view,
  with a bar for where it is in the file.

## 0.15.8 — The CUT knobs: the sampler's markers go where the knob points (11 Dec 2026)

- **K1 and K3 point into the view on screen.** On TRIM (IN / OUT) and in RTS (a slice's START /
  END), the knob's whole travel is the stretch of sound on screen: the marker goes where the
  knob points, picked up like the other knobs (it moves once the knob reaches it, no jump). The
  markers moved a step a click, so a knob at its end stop could take a marker no further; that
  is what made the sampler's TRIM hard to use.
- **K2 is ZOOM, on the marker you touched last.** That marker stays where it is on screen, so
  its knob still holds it and the same turn now moves it finer. In close it shows some 300
  samples across the screen. **SHIFT + K2 scrolls** along the sound.
- **Fine moves:** SHIFT + K1 / K3 take small steps; DATA nudges the marker a pixel (SHIFT +
  DATA on TRIM: one sample). PUSH shows the whole sound on TRIM, and sets the grabbed mark and
  plays its slice in RTS.
- **Moved:** TRIM's SNAP (zero crossings) is SHIFT + RIGHT. RTS's SNAP is SHIFT + DATA, and its
  FOLLOW (the view riding the playhead) is SHIFT + PUSH, as on TRIM. TRIM's wave HEIGHT knob is
  gone.
- **CHOP opens the CUT editor.** SHIFT + PUSH in SAMPLE SELECT puts the part on pad 1 with 16
  equal slices over the bank's pads and opens RTS on it: every pad plays its slice at once, and
  K1 / K3 move the cuts before you keep them (LEFT). Pad 1 takes slice 1 when you leave. It
  made 16 fixed pieces, each trimmed on its own.

## 0.15.7 — In RTS, the pad holding the sound is slice 1 (11 Dec 2026)

- **The pad you start RTS on can be a slice, so pad 1 is slice 1.** It was refused ("THAT PAD
  HOLDS THE SOUND BEING CUT"), and the next pad took slice 1. Now it plays like any pad: tapped
  first, it plays from IN and is slice 1; tapped while the sound plays with no slice on it, it
  cuts one. While RTS is on it still plays the whole sound under the slices. When RTS ends, it
  takes its own slice and keeps the whole sound beside it, so RTS on it again brings the whole
  sound back with its slices. SEND ALL from pad 1 puts slice 1 there too.

## 0.15.6 — An RTS slice's pad plays just that slice (11 Dec 2026)

- **A slice plays to the next slice's start, not to the end of the sound.** In RTS on a pad,
  hitting a slice's pad played the sound from that slice on to the very end. Now it stops where
  the next slice starts (the engine ends it there, with a 3 ms fade). The last slice plays to
  the end, or to where K3 has brought its END in. Tapping an empty pad while a slice plays
  still cuts it in two.

## 0.15.5 — RTS cuts land on the hit you heard; SNAP HIT (11 Dec 2026)

- **RTS cuts where you heard the sound, not 20-40 ms after it.** A tap took its time from
  FM-STEP's own clock, which runs ahead of what comes out of the speakers (the engine's output
  buffer, 20 ms, and the wait for the sound to start), a different amount each tap. Slices
  started just after their hits and lost the attack. Now the engine says where the sound you
  heard was at the tap, on a pad's sound and on SAMPLE IN.
- **SNAP HIT, the new default.** Each cut goes just ahead of the hit you tapped: the loudest
  attack from 60 ms before the tap to 25 ms after, onto a zero crossing. A tap where nothing
  reads as a hit (a held note) stays where it was. **ZERO** (OFF before) cuts where you tapped;
  the beat-grid snaps are as they were. The setting is new, so it starts on HIT.

## 0.15.4 — UNDO no longer stalls the music; TRIM and ENV pictures match what plays (10 Dec 2026)

- **UNDO during a jam no longer stalls the sound.** Each UNDO sent the engine the whole project
  (about 2,900 lines, with a clear of all 128 patterns), and the audio thread took it all before
  the next 5 ms of sound: periods of 9-11 ms while recording and undoing with MIXTAPE running.
  UNDO now sends only the patterns, tracks and globals that changed (one step: one pattern, about
  70 lines). The engine also takes at most about 1 ms of commands a period; a larger burst goes on
  in the next periods, in order.
- **TRIM and ENV draw the whole pad.** The picture held only the pad's first 30 s and stretched
  them over the width, while IN / OUT and the engine use the whole pad (up to 5 minutes): on a
  300 s pad the picture was 10 times off the markers. It now holds the whole pad.
- **IN / OUT reach the engine to the frame** (they went in steps of 1/100,000 of the pad, 144
  frames on a 300 s pad) and TRIM shows them to the millisecond (it showed tenths of a second, so
  a fine move looked like nothing happened).
- **A REVERSE pad's playhead runs the right way** on TRIM and ENV (it was turned round twice).

## 0.15.3 — MIXTAPE takes play back at the level they were recorded; GLOBAL ROOM has each track's SPEAKER (10 Dec 2026)

- **A MIXTAPE take on a pad sounds as it was recorded.** A take is the mix after MASTER LEVEL and
  the take's LEVEL; a pad plays at half and goes through MASTER LEVEL again. On 0.15.2 a take came
  back about 4 dB quieter with MASTER LEVEL at +6 dB and the take's LEVEL at -2 dB, and about
  14 dB quieter with both where they start. A take loaded onto a pad (or cut from one) now carries
  a make-up gain for the MASTER LEVEL and take LEVEL of the moment; with the pad's and the track's
  LEVEL where they start, it plays back at the recorded level. Offline, take -> pad -> take: the
  same level, and the same within 0.01 dB from 200 Hz up.
- **The fader's low pass is out of the mix when fully open.** At 20 kHz it lifted 16-20 kHz by
  about 1.5 dB, once per pass, so a take played back through it got the lift twice. Now it fades
  out (~10 ms) when open and back in when turned; below 8 kHz the mix is the same as 0.15.2.
- **GLOBAL › ROOM: K2 is the selected track's SPEAKER, SHIFT + K2 where it stands.** They were
  only on the MIXER (SHIFT + K3, SHIFT + K2), so the ROOM row's K2 looked dead.

## 0.15.2 — IN THE ROOM and SPEAKER turn straight away; sample tracks start out of the room (10 Dec 2026)

- **SHIFT + K2 and SHIFT + K3 on the MIXER turn straight away.** IN THE ROOM and SPEAKER move from
  where they are, as far as the knob turns (0.15.1 used the pick-up, so the knob did nothing until
  it passed the stored value: SPEAKER needed the knob all the way left first).
- **CLOSE is out of the room.** IN THE ROOM at 0 sends nothing to the room ("OUT OF THE ROOM"),
  and sample tracks start there, in new projects and in projects saved before. A take of the mix
  already has its room in it; on 0.15.1 a sample track played it back 35% into the room, darker
  and through the room a second time, so it sounded different from what was recorded.

## 0.15.1 — One room: a SPEAKER per instrument track and one shared room for every track (10 Dec 2026)

- **One room.** Every track now stands in one shared room (RACK › GLOBAL › **ROOM**: SIZE and
  AMOUNT, saved with the project, OFF in a new one): early reflections off the walls into a short,
  dark tail, all tracks in the same space, so they bleed into each other's air like a band in a
  room. On the MIXER, **SHIFT + K2 IN THE ROOM** sets where a track stands: close is as before,
  far is quieter, darker (down to 4 kHz) and more of the room.
- **SPEAKER per instrument track (MIXER, SHIFT + K3)**: DIRECT (as before), COMBO 1X12 (open
  back), CAB 4X10 (closed, deep), RADIO (small and nasal), ROTARY SLOW and ROTARY FAST (horn and
  drum at their own speeds, the horn's doppler and beam, spinning up and down over a second or
  two).
- With ROOM off and every speaker on DIRECT the engine renders sample for sample as 0.15.0.
  Offline, the room and six speakers cost a few percent of a block.

## 0.15.0 — The instruments' analog stages 4x oversampled, with a governor that keeps it safe (10 Dec 2026)

- **The analog stages at 4x.** The filters and the drives and output stages around them in
  99OB, THUD, FBOX, MOD26 and WAVY, and NERD's tube drive, now run at 4x the rate (192 kHz)
  and come back down through an 8-pole filter at 19 kHz. Pushed hard (high RESONANCE, drive,
  high notes), the old 1x stages folded their top harmonics back down as tones that aren't in
  the note: measured offline, the energy off the note's harmonics fell from about level with
  the note to 6–9 dB under it (JUMP BRASS, 2600 LEAD, PPG SWEEP). At their factory settings
  the sounds barely change (within 1 dB).
- **A governor keeps it safe.** 4x costs about 1.6x the voice work, so the engine runs 4x while
  a period renders in under 3 ms of its 5, steps to 2x and then 1x above that, and comes back up
  after two quiet seconds. Between blocks, with the filters keeping their state.
- DSP STATS `os=mode/rate/down` (down: how often the governor stepped down). The engine's
  `OS 0` is the old 1x path, sample for sample 0.14.9; USB LINK `/sys?os=0` and `?os=1`
  switch it until the next start, to compare on the MPC.

## 0.14.9 — More voices: up to 12 per track, UNISON and SPREAD (9 Dec 2026)

- **More voices.** The engine has 32 voices (was 12), and VOICES on INSTRUMENT goes to 12
  notes per track (was 6). Measured on the MPC with 0.14.8, the cores take about three quarters
  of the voice work, and the slowest blocks with several voices went from 3.1–3.5 ms to about
  2 ms of the 5 ms.
- **UNISON (INSTRUMENT, SHIFT + K3)**: each note on 1 to 4 voices, detuned evenly around it;
  **SPREAD (SHIFT + K2)** sets how far, up to ±30 cents for the outer ones. The level stays the
  same (each voice plays at 1/√n), the voices share one note-off, and VOICES still counts notes
  (so 4 notes at UNISON 4 take 16 voices). Every sound starts at UNISON 1, which renders sample
  for sample as 0.14.8.

## 0.14.8 — The voices really use the MPC's other cores (9 Dec 2026)

- **The helpers really use cpu2 and cpu3.** On 0.14.7 both helpers stayed on cpu1 next to the
  audio thread and never took a job (`helped=0/…` all session): the engine's C library counts
  only the cores a thread may run on, and a helper starts with the audio thread's (cpu1), so it
  saw one core and skipped pinning itself. The cores are now counted once, before anything is
  pinned.

## 0.14.7 — The voices spread over the MPC's cores (9 Dec 2026)

- **The voices over the cores.** The MPC Sample has four Cortex-A55s, and until now one thread
  rendered every voice on one of them (12 voices: 4–5 ms of the 5 ms period). Each 12-frame
  block's voices are now cut into one job per track, and the audio thread (cpu1) and two
  helpers (cpu2, cpu3) take them; cpu0 keeps the interrupts and the screen. Every voice has its
  own random stream for its drift, so the sound is the same sample for sample whichever core
  plays it (checked offline: PAR on and off render identical files). The groundwork for more
  voices, oversampled filters and drives, and the room.
- DSP STATS: `render_avg_us`, `par`, `helpers`, `helped` (jobs the helpers took / all jobs).
  USB LINK /sys shows the last ones, and `/sys?par=0` / `?par=1` switches the cores off and on
  until the next start, to compare.

## 0.14.6 — USB LINK shows the processor; MIXER: ERASE + pad resets a track's effects (9 Dec 2026)

- USB LINK **/sys**: what the MPC's processor is doing, read only, as plain text. The cores and
  their clocks (governor, range), each core's load and each thread's share over a second (as
  /proc/stat and top -H: its core, policy, priority and the cores it may use), where the
  interrupts land, memory, and /proc/cpuinfo. `?ms=` sets the window. For planning work across
  the cores.
- **MIXER: ERASE + pad resets that track's effects.** Its EQ goes flat and, on a sample
  track, the TRACK effects go back to the start: FILTER open, MOD, DELAY and REVERB off.
  Level, pan, sends and the pads' own effects stay; SHIFT + − undoes it. While ERASE is held
  the mixer's bottom line says so. (Pads' effects: SHIFT + KNOB FX, as before.)

## 0.14.5 — FM (after the DX7) and WAVY (after the 3rd Wave) (8 Dec 2026)

- **FM**, the seventh (FM SYNTH redone), after the Yamaha DX7: six operators and the DX7's 32
  algorithms (VOICE draws the one picked, carriers filled), FEEDBACK 0–7 (on the operator each
  algorithm has it; 4 and 6 loop through two operators, as on the DX), VEL > BRIGHT, RATE
  SCALING. Each operator: RATIO resting on the DX's coarse ratios (0.50, 1 … 31), LEVEL 0–99,
  DECAY (up: held), DETUNE −7 … +7. Instruments can have six layers now (keys x40–x53).
  Sounds: E.PIANO 1, TUB BELLS, FM BASS, DX BRASS, MARIMBA.
- **WAVY**, the eighth (WAVETABLE redone), after the Groove Synthesis 3rd Wave: three wavetable
  oscillators layered, each its own TABLE (ANALOG, RESO, VOCAL, ORGAN, GLASS, SYNC, PWM,
  DIGITAL: 64 waves each, gliding), WAVE, LEVEL and PITCH. The wave envelope sweeps them
  (SWEEP, LOOP, PING-PONG, STEPS: PPG-style wave stepping), and SPREAD sets each oscillator's
  envelope a little slower and later than the one before, so the layers drift apart. MOD:
  linear FM (OSC 2 into 1, 3 into 2), DETUNE, SATURATION into the filter, SYNC (band-limited).
  Filter LP 24 (rings at the top), LP 12, BP, HP with its own ADSR. Sounds: LUSH LAYERS,
  PPG SWEEP, VOX STEPS, DIGI BELLS, SYNC BASS, PWM STRINGS.
- Every track 1–8 now shows its instrument's own name.

## 0.14.4 — NERD (Nord Electro organs) and 99OB (after the OB-X8) (8 Dec 2026)

- **NERD**, the fifth (it replaces ADDITIVE, track 1), after the Nord Electro 7's organs. Nine
  drawbars resting on 0–8 (3 dB a step), four models: B3 (tonewheels, tempered as the wheels
  are, with foldback at both ends and a faint leak from the wheels next door), VOX (flute → reed
  on TONE), FARF (buzz) and PIPE (pure ratios, each rank a little off, a chiff). The wheels turn
  all the time, so the same pitch from two keys adds up as on the organ. CLICK: each drawbar's
  contact closes at its own moment, with a burst of contact noise, and again at the release.
  B3 percussion: LEVEL, DECAY, 2ND / 3RD, single-triggered as on the organ (POLY: every note),
  and it takes the 1' drawbar. On the whole track: the vibrato / chorus scanner (V1–C3), DRIVE
  (the rotary's tube preamp) and the ROTARY: a horn and a drum with their own speeds, Doppler
  and inertia (OFF, SLOW, FAST). SWELL, never silent, darker as it closes. Organs don't play
  louder for harder notes. Sounds: GOSPEL B3, JAZZ PERC, ROCK FAST, VOX CONTI, FARF BUZZ,
  CHAPEL PIPE.
- **99OB**, the sixth (it replaces SUBTRACTIVE, track 2), a voice of the Oberheim OB-X8. Two
  oscillators, each TRI, SAW, PULSE or SAW+PULSE as the two switches; one PULSE WIDTH for both,
  as the panel knob. X-MOD (OSC 2's saw into OSC 1), SYNC (band-limited), F-ENV > OSC 2 by the
  filter's MOD knob (the OB-Xa sync sweep). The filters: X 2-POLE (the OB-X's SEM), XA 2-POLE
  and XA 4-POLE (the CEM3320), and the SEM's HP, BP, NOTCH; none self-oscillates, as on the
  OBs. Its own filter envelope (ADSR) on the CEM3310's curve. VINTAGE: each voice its own
  calibration (pitch, cutoff, envelope times) and a slow wander, as the OB-X8's knob. Sounds:
  JUMP BRASS, OB PAD, SYNC SWEEP, OB BASS, XMOD KEYS.

## 0.14.3 — Power off from the MPC: SHIFT + STOP, then PLAY (8 Dec 2026)

- **Power off.** SHIFT + STOP's screen (now LEAVE FM-STEP?) has a second choice: PLAY
  saves everything as Exit does, then switches the MPC off (`systemctl poweroff`; the
  supervisor's `poweroff_cmd`). STOP still exits to the MPC, and any other button cancels.
  As with the restart exit, the bootloader's boot count is reset first, so quick boots in a
  row can't end in UPDATE MODE. If that can't be done, FM-STEP goes back to the MPC instead
  of switching off.

## 0.14.2 — FBOX, after the Fusebox (8 Dec 2026)

- **FBOX**, the fourth (it replaces NOISE, track 4), after the Analogue Solutions Fusebox.
  Three VCOs: VCO 1 and 2 go saw → square → narrow pulse. XMOD lets VCO 2's square bend
  VCO 1's pitch, and SYNC hard-syncs VCO 2 to VCO 1 (sweep VCO 2's TUNE; the sync edges are
  band-limited). VCO 2 and 3 TUNE ±5 octaves, down to LFO speeds, as WIDE TUNE does. VCO 3
  isn't in the mixer: you hear it through its SUB (a square an octave below) and through
  VCO 3 > FREQ, which goes from wah up to filter FM. NOISE. The signature is the 12 dB
  multimode: MODE crossfades LP → NOTCH → HP → BP. RES past about 0.91 rings by itself. EG 1
  is attack, decay (also its release, one knob as on the panel), sustain and a bipolar
  AMOUNT. Each VCO drifts a few cents, as the analogue ones do.
- Sounds: FUSE BASS, SYNC LEAD, XMOD ZAP, NOTCH WAH, TRILL (VCO 2 at LFO speed through XMOD).

## 0.14.1 — DRUM, after the Pulsar-23 (8 Dec 2026)

- **DRUM**, the third (it replaces GRANULAR, track 5), after the Pulsar-23's synthesis
  modules. The sound (INSTRUMENT K2) is the piece: 1 KICK, 2 SNARE, 3 HAT, 4 TOM, 5 SHAKER,
  6 CYMBAL, and each names its own knobs. KICK and TOM: a triangle through DRIVE
  (triangle > sine > square), the PITCH jump, CLICK, DROP (the slow hip-hop fall), noise into
  the pitch (kick) or SKIN (tom). SNARE: its own spectral noise against pink (MIX), CLAP, a
  band-pass whose resonance is the BODY, WIRES. HAT, SHAKER, CYMBAL: held noise (TUNE),
  WARP, a resonant high-pass, METAL (six squares at the 808's ratios). Every hit runs its own
  attack / decay to the end, whatever the note length, and frees its voice when done. Put
  DRUM on more tracks (INSTRUMENT K1) for more pieces at once.

## 0.14.0 — A new line of instruments: THUD (after the Minitaur) and MOD26 (after the ARP 2600) (8 Dec 2026)

- **THUD**, the first instrument redone (it replaces BASS, track 3): a fat Moog bass after
  the Minitaur. Two VCOs (each saw to square), VCO 2 up to an octave either way with BEAT,
  and its own 4-pole ladder that keeps the low end as RESONANCE comes up (offline, from
  resonance 0 to 0.9: the old BASS lost 6.1 dB below 100 Hz, THUD stays within 0.2 dB).
  VCO levels past about 2/3 overload the filter. EG AMOUNT is the signature knob: left
  closes the filter, right opens it. Its own filter EG (attack, decay, sustain, velocity),
  constant-rate GLIDE on held notes, NOTE SYNC.
- Its track shows THUD (TRACKS view and the header: THUD · TAURUS). Sounds: TAURUS,
  PLUCK, ROUND SUB, GROWL.
- **MOD26**, the second (it replaces MONO SYNTH, track 6): the ARP 2600's prewired voice,
  from its service manual. Three VCOs (VCO 2's sine bends VCO 1: CROSS-MOD; VCO 2's pulse
  width wanders with noise), a ring modulator (VCO 1 saw x VCO 2 sine), coloured noise and
  a 24 dB filter that thins out with resonance and sings at the top, like the 4012. S&H is
  its signature knob: the internal clock's random steps into the VCOs and the filter. Mono,
  with the lag processor as GLIDE; the AMP page's ADSR also opens the filter (ENV > FILTER).
  Its track shows MOD26. Sounds: 2600 LEAD, BLEEPS, RING BELL, CROSS GROWL, WIND.
- The sound engine builds on a Mac with zig (static musl); every engine thread now asks
  for glibc's 8 MB stack, since musl's default is 128 KB.
- Old BASS, MONO SYNTH and GRANULAR sounds aren't converted (the `next` line starts clean).

## 0.13.7 — SEQ RECORD no longer double-triggers pads (8 Dec 2026)

- SEQ RECORD double hits fixed (engine). A hit just before a step is played live and
  the step is told not to play it again; that only covered the last note per track, so
  with two pads (or a fast re-hit) the others played twice ~30 ms apart, re-triggering
  the pad under itself. Every note played live onto a step is now covered.
- Overdubbing a pad that is already on the step: a hit that lands just after the step
  played it (within 90 ms) no longer re-triggers it; the step keeps the hit's velocity.

## 0.13.6 — ENV keeps the start of the sound in view and shows where there's more (8 Dec 2026)

- ENV's left edge: zooming on ATTACK holds the very start of the sound on the left edge
  (it used to creep a few ms in and cut the onset off). The start of the sound is marked
  with a line; when the view doesn't reach an end of the sound, that edge fades with an
  arrow (more sound that way). Close up, the samples are cut exactly at the frame instead
  of being drawn past it.

## 0.13.5 — ENV shows the real wave when zoomed (8 Dec 2026)

- ENV draws the sound itself: from the pad's audio in memory (the same copy TRIM
  uses), signed, with the body of the sound (RMS) brighter inside the peaks. Zoomed
  in you see the real cycles of the wave instead of a mirrored block; closer still,
  the samples as a line. Each envelope stage keeps its colour; the unshaped wave
  stays faint behind.

## 0.13.4 — DATA zooms ENV by hand and no longer changes pads (7 Dec 2026)

- DATA no longer scrolls from pad to pad in the sampler (CHOP pages and the PAD MAP):
  pads pick the pad, so DATA is free for menus and control.
- ENV zoom is by hand: DATA zooms in / out on the point of the knob turned last
  (ATTACK, DECAY or RELEASE), which stays where it is on the screen; SHIFT + DATA moves
  the view; PUSH shows the whole sound. The knobs no longer zoom by themselves, and the
  glide is quick (about 80 ms). If a knob moves its point out of a zoomed view, the view
  slides to keep it in sight.

## 0.13.3 — smooth ENV zoom (7 Dec 2026)

- ENV zoom is smooth: each pad keeps fine peaks, so the zoomed wave never shows as
  stretched blocks while it moves; when the view is closer than those, the samples
  are read and faded in at the same level (before, a quiet tail was scaled up).
- The view holds still while you turn a knob: it frames the shaped point once and
  only re-frames when the point nears an edge, gliding in zoom and position together.
- The wave is drawn as smooth filled shapes with soft edges instead of a line per pixel.

## 0.13.2 — MIDI IN names its ports reliably and logs the first note (7 Dec 2026)

- MIDI IN: on the MPC the port-name query comes back empty, so FM-STEP now names
  each port from /proc/asound/cards and reliably skips the MPC's own control surface.
- MIDI IN: the first note from each port is written to the log (MIDI_IN_FIRST), so a
  log check shows whether a controller (or the Midi Fighter via the bridge page) is arriving.

## 0.13.1 — the freeze fixed; STEPS shows each chop's own steps; CHOP:ENV zooms; the playhead follows the sound (7 Dec 2026)
- **The crash in today's jam is fixed.** The log showed FM-STEP's screen loop stuck for 1.6 s writing one line to app.log: that file is on the SD card, and a MIXTAPE take had just started writing to the card. The supervisor took the silence for a crash and restarted FM-STEP. The log now never holds the app up: lines go to a queue with a writer of its own, and if the card falls far behind a few lines are dropped and counted (LOG_DROPPED) rather than the app waiting. A project's sample pads are saved the same way now (they were written on the screen's loop).
- **STEPS on a sample track shows which chop is where.**
  - The step strip: a **solid dot** is a step with the chop you're placing; an **empty ring** is a step where only other chops play; a number shows how many chops play on a step.
  - Under it, instead of the help card, a **lane for each chop** in the bar: "PLACING A02", then A01, A03… each with its own steps lit, so you can see the whole pattern pad by pad.
  - The pads: steps with the chop you're placing light in the track's colour; steps with only other chops glow **dim white**.
- **CHOP:ENV zooms onto what you're shaping.** Turning ATTACK or DECAY zooms the wave onto the start of the sound (down to single cycles, read from the file itself); RELEASE zooms onto the tail. Two seconds after you let go it eases back to the whole sound. The ends of the view show the time (0:00 · 84 MS).
- **The playhead follows the real sound.** It was worked out from a clock, which drifted in LOOP and 1SHOT LOOP (a loop comes round to just after the start, to cross-fade its seam) and with pads played as notes, so it ran past the end. The engine now reports where the shown pad is playing (PPOS), about 60 times a second, and the screen draws that: loops wrap where the sound wraps, release tails and sequencer hits show too.
- The engine (fmstep-dsp) changed, so this update replaces it too.

## 0.13.0 — MIDI IN: play FM-STEP from a keyboard or pad controller, and MIDI LEARN (4 Dec 2026)
- **MIDI IN.** Anything that sends MIDI plays the track you're on, instead of the pads:
  - through the MPC's **MIDI IN jack** (3.5 mm TRS type A: a TRS-to-DIN adapter takes any keyboard with a 5-pin MIDI out, or a USB-MIDI host box for USB-only controllers), or
  - over the **USB-C cable from a computer or iPad** (the MPC shows up there as a MIDI device), so a controller plugged into the computer can be routed to FM-STEP.
  - Ports are found while FM-STEP runs: plug in and play. Log lines MIDI_IN_PORT / MIDI_IN_GONE.
- **Notes**, on any channel: an instrument track plays the notes themselves (a keyboard plays real pitches); a sample track plays its pads, **C1 (note 36) = pad 1** of the bank shown, upward across the banks, as on an MPC. Recording, the hits display and the note STEPS uses next all work as from the pads.
- **MIDI LEARN** (GLOBAL › **MIDI IN**, PUSH): move a knob, fader or button on the controller, then turn **K1, K2 or K3**, or press **PLAY, STOP, REC or SAMPLE RECORD**, and they're linked; move the next one, or PUSH to finish. A learned knob is a second hand on that knob of whatever page is up (with the same pick-up). Links are kept (midi.json); SHIFT + PUSH forgets them all. The row shows what's plugged in and how many links.
- **tools/fmstep-midi-bridge.html**: for USB controllers (a Midi Fighter, keyboards, pads). The MPC's USB-C port connects to a computer and can't power or host a controller, so plug the controller into the computer and open this page in Chrome or Edge. It sends the controller to FM-STEP over the same cable.
- The GLOBAL rows are a little slimmer to fit the new row.
- The log now records whether the USB-C port could act as a USB host (IO_USB_ROLE), to see if a USB keyboard could one day plug straight in.

## 0.12.9 — chops each get their own steps; move the zoomed view; KEY moves the instruments (4 Dec 2026)
- **STEPS on a sample track: every chop gets its own steps.** Before, tapping a lit step with another pad picked turned it off, and the next tap put the new pad there instead of the old one. Now a tap on a lit step adds the picked pad to it (up to 7 pads on a step, "STEP 5: + A03 · 2 PADS"); a tap on a step that has the picked pad takes only that pad off. Steps where other pads play but not the picked one show dim, so you see the picked chop's own pattern. Pick the chop by playing its pad (as before).
- **Zoomed in on a pad's TRIM or RTS, K2 moves the view** along the sound (it reads MOVE). Zoomed all the way out, K2 is HEIGHT (TRIM) / SNAP (RTS) as before, and SHIFT + K2 is SNAP. Turning a marker brings the view back to it; DATA zooms around the middle of a moved view. In the RTS slice trim (SLICE), **SHIFT + K3** moves the view.
- **KEY moves the instruments.** Turning GLOBAL › KEY now moves every note of the instrument tracks (1–8) in every pattern by the same amount, so the song follows the key to match a sample (C to F: everything up 5; the shortest way round, so turning back brings them back). Sample tracks stay. Before, KEY only re-laid the pads, and in CHROMATIC (the default) did nothing at all. CHROMATIC pads now start on the key too (pad 1 = the root). UNDO takes the move back. Log line KEY_TRANSPOSE.

## 0.12.8 — SAMPLE SELECT takes the whole sample (4 Dec 2026)
- **SAMPLE SELECT takes all of a file** when you pick it (it used to take only the first 20 seconds, so longer loops, takes and breaks were cut short). It says TAKE ALL OF IT · 45.00 S. A file longer than 5 minutes (the most a pad holds) takes its first 5:00. K1 START and K3 TAKE still pick a part, and SHIFT + PUSH still chops what's taken over the bank.

## 0.12.7 — FM-STEP DRUMS, FILES over the cable, a clean NEW PROJECT (4 Dec 2026)
- **FM-STEP DRUMS**: an original 16-sound drum kit made by FM-STEP itself (synthesised on the MPC, no samples from anyone, free to use in anything): kick, punch kick, long 808, snare, clap, rim, closed and open hat, three toms, cowbell, shaker, crash, snap, an FM blip. Written once to FMSTEP/samples/FM-STEP DRUMS the first time 0.12.7 starts, so SAMPLE SELECT shows it straight away, and **PROJECT › LOAD KIT › FM-STEP DRUMS** puts all 16 on track 9's pads A01–A16.
- **FILES over USB LINK** (http://192.168.155.1:8080/files): browse the card from the computer, **drop files or whole folders** in (a sample pack keeps its folders), download any file, or a whole folder as a zip, make a folder. A name already there is never replaced (the new one gets " 2"). FM-STEP's own program folders (FMSTEP/bin, autorun) are read only. A true "hard drive mode" can't work while FM-STEP runs from the card (the MPC and the computer writing one card at once would damage it), so this does it through FM-STEP. Log lines USB_LINK_FILES_PUT / _ZIP / _MKDIR.
- **NEW PROJECT · CLEAR SAMPLES lands on the sequencer**: done from the sampler, every pad was empty and each press opened its "IS EMPTY" screen, so pads and SEQ seemed not to answer. It also no longer waits for the card while saving the cleared pads.

## 0.12.6 — MIXTAPE: takes sound like what you hear (TAPE removed, the app's EQ, MONITOR like SAMPLE IN) (4 Dec 2026)
- **Why takes sounded distorted**: the take is recorded before MAIN VOLUME, and the end of its chain was a soft clipper that started at -0.9 dBFS. A loud mix you were hearing at a comfortable MAIN VOLUME was being squashed on the way to the card (a +3 dB peak came out with its distortion only 18 dB below the music). **It is now a clean peak limiter at -1 dBFS**: below that, the take is the mix sample for sample (checked: no difference at all at -20, -6 and -1.4 dBFS); above it, peaks are turned down, not clipped (distortion over 150 dB down).
- **TAPE is gone** from MIXTAPE FX (and from the engine). An old setting that had it on is ignored.
- **The EQ is the one used across the app**: K1 LOW · K2 MID · K3 HIGH (FLAT in the middle, down to KILL), SHIFT: their frequencies, the same as the instruments' and SAMPLE IN's EQ. Off until you PUSH it on. The old LOW CUT went with the old EQ.
- **MONITOR works like SAMPLE IN's**: it's on by default and stays as you leave it. While the cassette is up or a take records, you hear exactly what goes on the card (level, pad, FX, limiter). Turn it off (left button) to hear the plain mix.
- **The meter shows what the take gets** (with MONITOR on, before you record too), holds peaks for 2 s, marks -1 dB, and says **TOO HOT · TURN K1 REC LEVEL DOWN** when the limiter is working.
- MIXTAPE FX is six switches now: COMP · EQ · DRIVE · WIDTH · SEND A · SUPAGLU. The cassette's right button is FX.
- The engine (fmstep-dsp) changed, so this update replaces it too.

## 0.12.5 — PROJECT menu: projects keep their samples, a name, and a clean start (4 Dec 2026)
- **A project keeps its samples.** SAVE writes the project (the 8 instruments, every pattern, the song, automation) and now also its sample pads (which file on which pad, every chop, trim, envelope, tune, level and pan) as projectNN.kit.json beside it. Loading the project from PROJECT SLOTS brings the pads back. Projects saved before 0.12.5 load with the pads as they were.
- **SAVE without a slot picks the first empty one** (before, it sent you to the slots page). The message says the slot, the name and how many sample pads went with it.
- **NAME PROJECT**: DATA picks the letter, PUSH (or +) goes to the next one, ERASE (or −) deletes, the right screen button is DONE. A project already in a slot is saved with the new name straight away. A project nobody named is saved under the date and time (DEC 4 3:02 AM).
- **NEW PROJECT · CLEAR SAMPLES**: a new, empty project with every sample pad cleared (the 8 instrument sounds stay). Press twice. What was there is copied to PROJECTS/BEFORE_NEW first, pads included, and UNDO brings the patterns back. The old one is still **NEW PROJECT · KEEP SAMPLES**.
- The PROJECT menu scrolls (it has 13 items now).
- The WAV files themselves stay where they are on the card (MIXTAPE, samples): don't delete a take a saved project uses. A self-contained project folder is part of the EXPORT work next.

## 0.12.4 — SAMPLE SELECT: the whole card, and MIXTAPE TAKES one press away (4 Dec 2026)
- **UP no longer gets stuck outside the card.** Started from HS Boot, FM-STEP sees the card through a small RAM folder that holds only a link to FMSTEP; going UP past FMSTEP landed there, where the link didn't show as a folder, so nothing else on the card could be reached. The browser's top is now the card itself (/ CARD), with every folder on it, and linked folders show as folders.
- **MIXTAPE TAKES is pinned at the top of every folder** (in the cassette's orange): PUSH and you're in FMSTEP/MIXTAPE with the newest take picked, takes newest first with their time.
- **After KEEP, SAMPLE SELECT opens on the takes** with the one you just kept picked.

## 0.12.3 — test build: dated takes, newest first; MIXTAPE FX: TAPE, 3-band EQ, SEND A switch, SUPAGLU (4 Dec 2026)
- **MIXTAPE takes carry the date and time**: new takes are named `take 013 2026-12-04 0139.wav`. The MPC's clock runs hours off, so opening any USB LINK page sets FM-STEP's clock from the computer (time and time zone, kept on the card in clock.json; log line CLOCK_SET). Old takes use the file's time.
- **Newest first everywhere you pick a take**: the LIBRARY and SAMPLE SELECT's MIXTAPE folder list takes by when they were recorded, each as TAKE 013 with TODAY 1:39 AM, YESTERDAY or DEC 2. The selected take shows RECORDED and the full time; the cassette shows it too.
- **MIXTAPE FX is seven switches**: TAPE · COMP · EQ · DRIVE · WIDTH · SEND A · SUPAGLU.
  - **TAPE** (new): saturation with a low bump, wow and flutter, and age (top end rolls off, a little hiss). Level-neutral on quiet material.
  - **EQ** is now a 3-band graphic: LOW 120 Hz shelf · MID · HIGH 8 kHz shelf, ±12 dB (LOW CUT on SHIFT).
  - **SEND A** is a switch now (on keeps your send amount).
  - **SUPAGLU** (new): a glue compressor with three settings, LIGHT (1.5:1), MID (2:1), HEAVY (3:1), each with its own attack, release and make-up, and a GLUE meter.
- The engine (fmstep-dsp) changed, so this update replaces it too.

## 0.12.2 — test build: MIXTAPE shows the real wave (4 Dec 2026)
- **The MIXTAPE card draws the take's real waveform** while listening and when stopped, not the 0.1-second level blocks: true peaks as a translucent outline with the RMS body solid inside, so every hit and its decay shows. It fits the take's loudest moment (a quiet take still fills the card; K1 HEIGHT still scales it).
- The trim view (before KEEP) uses the same wave for the whole take and every zoom up to 60 s; zoomed in, single hits show their shape.
- It stays light while it scrolls: columns are read from the card once and kept, so a playing take reads only the new few KB each frame.
- The strip under the card keeps the loudest moment of each pixel (no hits skipped on long takes).
- Recording still shows the live level (the wave is drawn from the file once the take is done).

## 0.12.1 — test build: USB LINK, logs and updates over the cable, a sharp screen (3 Dec 2026)
- **SCREEN TO USB is now GLOBAL › USB LINK**, and it does more than the screen. The 0.12.0 test showed the MPC already gives the computer on the cable an address (its own USB network, 192.168.155.x), so the page is at **http://192.168.155.1:8080** (the MPC's built-in web server keeps port 80). The row shows the address.
- **The screen stays sharp at any window size**, full screen too: the page draws at the display's own pixels, each MPC pixel a solid block. In 0.12.0 the browser blended pixels at in-between sizes, so it only looked sharp small.
- **Logs over the cable**: /logs lists the card's logs (newest first), with the end of each one, the whole file, or all of them as one zip. No card out to send logs.
- **Updates over the cable**: /update takes a release zip. FM-STEP checks every program file against the launcher's own hash list before writing anything, writes only FM-STEP's own files (FMSTEP/bin and autorun/os/fm-step, never projects, kits or samples), keeps what it replaces in FMSTEP/backup (the last 5), writes the launcher last, reads everything back, and offers a restart. A damaged or wrong zip changes nothing. The launcher checks the hashes again at the next start, so a bad install still falls back to the stock software.
- Log lines: USB_LINK_UPDATE_INSTALLED / _REFUSED / _NOTHING, USB_LINK_LOGS_ZIP, USB_LINK_RESTART, EXIT_BY_USB_LINK.

## 0.12.0 — test build: SCREEN TO USB, the screen on your computer over USB-C (3 Dec 2026)
- **GLOBAL › SCREEN TO USB** (the last row; PUSH or K1 turns it on). The MPC's USB-C port already offers a small network link next to its audio and MIDI (usb0, found by the 0.9.15 probe). With this on, FM-STEP gives that link the address 169.254.77.1 and serves the screen there: on the computer at the other end of the cable, open **http://169.254.77.1** in a browser and the screen shows live, scaled up with sharp pixels. For Zoom, share that window; or add the page to OBS as a Browser Source (add `?bare` to hide the line at the bottom) and turn on OBS's Virtual Camera, which Zoom then lists as a camera. The sound goes over the same cable as always: pick the MPC as the microphone (Zoom: turn on Original Sound).
- Only frames that change are sent, as PNG, about 30 a second at most, and nothing at all unless a page is open. Off by default; it stays on after a restart if you leave it on. Off again takes the address back off usb0.
- The log says what happened: SCREEN_USB_ON (the address and whether it was set), SCREEN_USB_NET_ERR, SCREEN_USB_PAGE (a computer opened the page), SCREEN_USB_OFF (frames sent).
- GLOBAL's rows are a little slimmer to fit the ninth.

## 0.11.9 — RTS on a pad: the real wave, for exact slices (3 Dec 2026)
- **The RTS screen draws the sound's real wave**, read from the pad's audio in memory the way TRIM does. Each pixel shows its lowest and highest value at the whole sound's scale, so the height stays put as you zoom. Zoomed in far enough, it draws a line through the samples themselves, with dots once they are far apart. Transients show sharp, so you can put a start right on the attack. Before, it stretched a 1,024-point overview of the whole sound: about 6 ms a point on a 6 s sound, so 32x zoom showed blocks.
- The wave and TRIM now look at up to 2,048 values per pixel column (up from 512), so a short click between them isn't skipped.

## 0.11.8 — RTS on a pad: mark with the encoder; zoom stays put; see what's on the pads (3 Dec 2026)
- **Set a mark with the big encoder.** Turn **K1** (START) or **K3** (END) and that mark is grabbed: it turns bright on the wave and the view centres on it. Now **DATA moves it one pixel of the view a click**, so the closer you zoom, the finer it goes. **K1 / K3 still make fine moves** (a tenth of a pixel). **PUSH sets it**: the pads take the new point and the slice plays from it. Keep hitting pads to retrigger while you get it right. **SHIFT + DATA zooms in and out on the grabbed mark.** Before, K1 / K3 moved a 300th of the view per step and were hard to land exactly.
- **The zoom stays where you put it**, on the picked slice (or the grabbed mark), instead of riding the playhead. **SHIFT + DATA zooms with FOLLOW**: the view rides the playhead (shown as FOLLOW on the wave).
- **The pads on the RTS screen show every sound on the bank**, so you can see what a cut would replace. This sound's slices are bright, other sounds dim, the pad being cut red, and empty pads outlined. **A strip of the track's 8 banks** lights the banks that hold sounds, with the bank on the pads framed. On 3 Dec the copies sent to banks B, C and G didn't show at all, because only this sound's own slices were drawn.

## 0.11.7 — RTS on a pad: start points stay put; SEND sends the right slice (3 Dec 2026)
- **A slice's start point stays put once it is set.** Hitting a slice's pad always plays the sound from that slice (playing or not, again and again), so you can jam on the pads. In 0.11.5 / 0.11.6 a later slice's pad, hit while an earlier one played, moved that slice's start to the moment you hit it. On 3 Dec that kept reshuffling the slices (slice 2 ended up on A04 and slice 4 on A02). A new slice is cut only on a pad with no slice, while the sound plays, and it no longer drops the points it plays past.
- **ERASE + pad clears that slice**: the pad empties and its start point goes (the slice before it runs on to the next point). Tap the pad while the sound plays to give it a new start. This works while it plays too. Only K1 moves a start point otherwise.
- **SEND sends the slice of the pad you hit last** (or picked with SHIFT + DATA), shown on screen as "SEND SLICE 2 (A02)", and it works while the sound plays. Before, it went by the slice's place in a list that changed as the points moved, and it was blocked while the sound played. On 3 Dec H01 got the slice on A02, not the one you picked. SEND now **copies** the slice to the pad you hit (the slice keeps its own pad and its place among the slices). **SEND ALL** copies them all from pad 1 of the bank on screen, skipping pads that hold another slice.
- Stopped, a pad with no slice takes the start of the sound if no slice starts there; otherwise it says how to cut one.

## 0.11.6 — RTS on a pad: the SNAP freeze (3 Dec 2026)
- **Fixed: SNAP could put a cut ahead of the sound, and every pad after it was ignored.** On 3 Dec, with SNAP on 1 BAR at 106.44 BPM, pad 2 tapped at about 1.5 s cut at the next bar, 2.25 s, where the sound hadn't got to yet. Every new pad after that landed before that cut and was dropped without a word, while pads 1 and 2 kept restarting the sound, so it never reached its end (34 s, until STOP). Turning SNAP off didn't help, since the cut was already there. Now a snapped cut goes to the nearest grid point only if that is a little ahead (150 ms at most); otherwise it goes to the grid point just behind, or exactly where you tapped. A tap that can't cut says why.
- **Fixed: erased pads left slices nothing could play.** ERASE + pads 1 and 2 left both slices without a pad, and a pad with no slice did nothing, so nothing could play again. Now, stopped, a pad with no slice takes the first slice that has no pad (else slice 1) and plays from it.

## 0.11.5 — RTS on a pad: one session, pad by pad (2 Dec 2026)
- **Slicing a pad is now one session that stays open.** Pad 1 starts the sound playing from IN, with slice 1 there; it plays on until you tap the next pad (2, 3, 4...), which ends the slice playing and starts the next one right there. If the sound reaches its end, it stops and that's one slice. In the 2 Dec test of 0.11.4 a 0.75 s sound ran out every time, and each tap after it started a new take that threw the slices away (25 takes in a row on T15 A11).
- **A slice's pad plays the sound from that slice on, to the end**, playing or not. Hit pad 1 again and it all plays from the top; tap pad 2 before the end and slice 2 starts there instead (the slice playing ends there too). Slices it plays on past are dropped. The playing slice's pad retriggers it; an earlier slice's pad jumps back to it. **Past pad 16 the next bank comes up on its own**, so pad 1 of bank B is slice 17.
- **K1 START / K3 END work on the slice playing, while it plays** (and on the picked slice when stopped; the pads follow when it stops). **DATA zooms** the wave (up to 32x, on the playhead while it plays, on the slice otherwise; a bar shows where you are), and K1 / K3 get finer as you zoom. SHIFT + DATA picks a slice.
- Stopped, a pad with no slice keeps the slices (it says so). **ERASE + LEFT clears them** to start over. STOP or LEFT stops the sound; the view stays. The playing slice's pad is lit green on the little pads.

## 0.11.4 — RTS on a pad: retrigger, slice start / end on K1 / K3 (2 Dec 2026)
- **Retrigger while it plays.** The pad of the slice that is playing plays that slice again from its start (as often as you hit it) until another pad cuts a new slice, from where the sound has got to. The engine can now start a pad voice part-way into its sound (PN slot vel seconds).
- **K1 moves the picked slice's start, K3 its end.** The end is the next slice's start, so the two push and pull on each other; for the last slice K3 sets where it ends (shown dimmed after it). K2 is SNAP now. The pads follow a moment after the knob stops (only the slices that changed reload).
- With the slices kept, **a pad holding one plays it and picks it** (as DATA does); another pad starts a new cut.
- Unlinked slices (each with its own end) are for later.

## 0.11.3 — RTS on a pad: the slices are kept, and sent where you want (2 Dec 2026)
- **The slice points stay with the pad** they were cut from (saved in the kit, and in undo) until you cut it again. The 2 Dec test cut T15 A16 twice; the second cut replaced the first with nothing to go back to. Now LEFT on TRIM shows the kept slices on the sound, and the view stays on them after a cut.
- **DATA picks a slice** (it plays, and shows where it is). **SHIFT + MIDDLE: SEND**: the next pad you tap gets the picked slice (PAD BANK first for another bank). **SHIFT + RIGHT: SEND ALL**: every slice, in order, from pad 1 of the bank on screen (on into the next banks past 16). **ERASE + pad empties that pad**; its point stays, so the other slices keep their lengths, and it can be sent again.
- Tapping a pad still starts a new cut (it replaces the kept points when it ends). The pad being cut can't receive a slice of itself.
- The legend shows SEND / SEND ALL while SHIFT is held.

## 0.11.2 — tempo to the hundredth (2 Dec 2026)
- **Tempo to the hundredth, e.g. 120.84 BPM.** Hold TAP TEMPO and turn DATA: 1 BPM a click as before (the hundredths stay); **add SHIFT for 0.01 a click** (0.1 when turned fast). The tempo panel, the header, the RACK and the views show 120.84 (a whole tempo still reads 120). HALF / DOUBLE SPEED keep the hundredths. The engine always ran on the exact value; only the controls and the screens rounded it. Tapping still gives a whole BPM (taps are not that steady).

## 0.11.1 — RTS on a pad's own sound, SNAP, STOP ends RTS (2 Dec 2026)
- **RTS on a sample already on a pad.** On the pad's TRIM page, **LEFT is now RTS** (SHIFT + LEFT: back to ENV). The first pad you tap starts the pad's sound playing from IN, at its tune, and puts a slice there; every tap after that cuts the sound at that moment, the piece up to the next tap going to the pad you hit. PAD BANK moves on through the track's banks while it plays. LEFT or STOP ends it, and so does the sound reaching OUT. The slices point into the pad's file (no resampling), keep its tune and start on a zero crossing; the screen shows the sound with each cut, the beats under it and the bank's pads.
- **K3 SNAP in RTS** (input and pad): each tap lands on the beat grid, from the first tap: OFF, 1 BAR, 1/2, 1/4 (a beat), 1/8, **1/16 (to start)**, 1/32. On the input it counts in the BPM heard when sure, else FM-STEP's tempo, caught at the first tap; on a pad, in FM-STEP's tempo at the pad's tune. The 2 Dec takes were tapped by hand on 94 BPM beats (0.59 to 0.69 s apart); with SNAP they land on the beat. The RTS line now shows bars, beats and the SNAP steps between them.
- **STOP ends an RTS take** as LEFT does (in the 2 Dec log STOP was pressed five times during a take and did nothing), then stops as ever.
- The pad shaper's big title shows the bank and pad (A05); the header already names the track.

## 0.11.0 — 8 banks of 16 pads on every sample track (2 Dec 2026)
- **Each sample track (9-16) holds 8 banks, A-H, of 16 pads: 128 sounds per track, 1,024 in all** (there were 128, one bank per track). **PAD BANK pages the selected track's banks**; the track no longer changes with it. Each track remembers the bank it was left on. This is what broke RTS across banks: PAD BANK used to jump to the next track, so a take spread over several tracks.
- PAD BANK pages the banks wherever the pads play a sample track: the sampler and its BANKS view, the play view (SHIFT + PAD BANK: back a bank), RTS mid-take, the PAD MAP (left / right), and PAD MUTES / PAD SOLOS (MUTE stays on).
- **Mute groups, pad mutes and pad solos cover the whole track**: a pad cuts the others of its group in any of the track's banks, never another track's. GLOBAL MUTE GROUPS' THIS TRACK moves all 128 pads of the track. KEY is kept per track.
- **GRID on a sample track** has a row for each of the 128 pads (A01-H16), opening on the bank on the pads; SHIFT + DATA jumps a bank. STEP EDIT names a pad step by its pad (D05); - / + on a held step moves it a bank.
- The header reads SAMPLES · BANK X on a sample track. Recordings are named by track, bank and pad (`T10 C05 001.wav`).
- **Old projects and kits play as they did.** A kit's bank B was track 10, so its pads land on track 10's bank A (and its KEY pad with them); bank A keeps notes 36-51, so old patterns and pad mutes find the same pads. Banks B-H play on notes 144-255; notes 52-127 are still KEY.
- Engine: 1,024 pad slots, pad mutes and solos per slot (PMUTECLR / PSOLOCLR clear them), mute groups and the track bus by slot / 128, step notes up to 255. Checked by offline renders: a bank A pad cuts a bank C pad in its group and not one on another track; muted and soloed pads in other banks fall silent.
- The undo list keeps only the pads that have a sound (1,024 empty slots made every snapshot big), and startup sends nothing for empty pads.

## 0.10.3 — second RTS take, mute groups from GLOBAL (2 Dec 2026)
- **A second RTS take never started.** After the first take the "stop is on its way" flag stayed set, so every pad tap after it was ignored (the 2 Dec logs: 15 PAD BANK presses and no RTS_START). It is cleared when the slices are cut.
- **GLOBAL MUTE GROUPS.** K1 START IN: the mute group a new pad sound starts in, GROUP 1 to begin with, so a sample track plays one sound at a time unless you say otherwise (OFF and groups 1-8). K2: what PUSH moves, THIS TRACK or ALL TRACKS. DATA push moves every pad with a sound there into the START IN group. A pad given a new sound keeps its group now (it fell back to none).

## 0.10.2 — RTS realtime slicing, CHOP selects the sample track (2 Dec 2026)
- **RTS, realtime slicing** on SAMPLE IN's left button (it was BACK; SAMPLE still goes back to the pad). Tap pads while the music plays: the first tap starts a take of the input, and each tap cuts the take there and sends the piece up to the next tap onto the pad you hit, on the selected sample track. PAD BANK moves to the next sample track mid-take, so one take can fill all 128 pads; a pad hit twice keeps its last piece. Left again ends it, and the slices are cut once the file is on the card (each pad points into the one take, from a zero crossing), ready for CHOP. Taps are timed from the engine's own frame count, not the screen's clock. The take is `samples/recorded/RTS nnn.wav`.
- **CHOP (or SAMPLE SELECT) from a synth track left the selected track on the synth**, so knobs, recording and step edit went to a track you weren't looking at. Opening the sampler now selects the bank's sample track (9-16), and changing the bank in the sampler moves the track with it.

## 0.10.1 — HELP fixed, switch off from the menu (1 Dec 2026)
- **Switching off from HS Boot's menu works.** POWER then B3 in the record menu used to open the text list: hsrecords exits 3 for power off, and boot.sh took every non-zero exit as a failed menu. Henry Skillz fixed it in HS Boot (commit 7f0c19d, "Honor the graphical picker power-off request on firmware 1.3", now on HS Boot's main), and the release builds from that commit. FM-STEP's own patch for it is gone. `make release` can still apply patches from `launcher/hsboot/patches/` and lists them in FMSTEP/HSBOOT.txt, but there are none. Tested on hardware: POWER then B3 switches off.
- **HELP had wrong buttons.** An audit of the button code found that HELP, `docs/CONTROLS.md` and the code's own header described SEQ, SAMPLE, KNOB FX, PAD FX and SAMPLE SELECT as they were before 0.9.28. HELP now says: SEQ tracks (again: step edit), SAMPLE the track's sound, KNOB FX mixer (again: rack), PAD FX effects (hold + pads 1-8 pick, 9-16 on / off), SAMPLE SELECT the library (SHIFT: sounds), CHOP the pad shaper, SHIFT + pad 16 PROJECT. Checked on hardware.
- `docs/CONTROLS.md` corrected the same way, with a new table of the SHIFT + pad shortcuts, the mixer knobs (K1 LEVEL, K2 SEND A, K3 SEND B, SHIFT + K1 PAN) and the sampler LIBRARY as it works now (the old LIBRARY · CHOP · SLICE table is gone).
- **The manual**: `docs/MANUAL.md` (getting started, a first session in 12 steps, the controls reference, safety) and `docs/FM-STEP-manual.pdf` (`python3 tools/manual_pdf.py`).
- Press page: the mixer next to the tracks, "(XR)", Open Graph tags and a share card for social posts, and a callout for HS Boot by Henry Skillz. Promo theme for 9:16 stories (`tools/promo.py`, outputs in `promo/`).

## 0.10.0 — 1 Dec (first experimental release, with HS Boot by Henry Skillz)
- 0.9.59 test: clean (12 min, no xruns, no crashes; the visualizer and its readings ran on the MPC).
- **The first experimental release.** One card zip for the MPC Sample on stock firmware 1.3.0.12: `fm-step-0.10.0-experimental-mpc-sample-1.3.zip`. It boots into **HS Boot**, Henry Skillz's boot menu (Records theme), where FM-STEP is an entry next to Stock. Exit to Stock restarts the MPC into the menu. To switch off, pick Stock and switch off as usual: in this HS Boot build the menu's POWER → B3 opens HS Boot's text list instead (its boot script reads the menu's power-off exit as a failure; reported to Henry with a fix).
- `make release` builds that card: it fetches HS Boot at a pinned commit, builds it from its source (`tools/hsboot_release.py`; its program unchanged, its artwork trimmed to the Stock cover, the only one the card shows: the covers of other community OSes are left out), adds FM-STEP's entry (`launcher/hsboot/`: `start.sh`, cover, label) and the `FMSTEP` folder with `ENABLE` (picking FM-STEP in the menu is the opt-in), and writes the zip and its `.sha256`. Builds are byte-for-byte reproducible. `make release-plain` keeps the old FM-STEP-only card.
- The entry script that ran on the test cards since 0.9.58 moves into the repo. README, INSTALL, the card's README and a new READ-ME-FIRST.txt describe the menu, the exit and power-off; credits and third-party notices name HS Boot.
- **HELP replaces the guided tour.** The tour dated from 0.7: its second step asked for SAMPLE to show the tracks (SAMPLE opens the sampler now), so it could not be finished, and it could not be left (0.10.0 test). It is gone. **SHIFT + 16 LEVELS** opens HELP from anywhere: six pages of quick reference (welcome, playing, sequencing, mix and perform, samples and saving, leaving and safety). Screen left / right, - / + or DATA turn the pages; any other button or a pad closes it and does nothing else; knobs change nothing behind it. It opens by itself once on the first start (`FMSTEP/user/help_v1_seen`).
- 0.10.0 tests (on the menu card): 3 launches and exits, no xruns, no crashes; HELP opened on the first start, closed with a button, and came back with SHIFT + 16 LEVELS.

## 0.9.59 — 1 Dec (the visualizer, redone: TERRAIN + MIX READINGS)
- 16 LEVELS is a new visualizer. The spectrum of the last ~1.7 s is a wireframe landscape: the front ridge is now and older moments roll back toward the horizon, so a kick is a ridge that rolls away, a held pad a mountain range, a melody a ridge that steps from side to side. The loudest frequency is marked on the front ridge. A knob that sets a frequency flags it, and the mesh takes the colour of the knob being turned.
- Beside it, live readings of the mix: **LOUD** (LUFS, ITU-R BS.1770: short-term 3 s as the number, momentary 0.4 s as the bar, with a mark at -14), **PEAK** (dB FS, last second), **PUNCH** (peak over RMS: how far the hits stand out of the mix), **STEREO** (a correlation dial: right = in phase, left = out of phase; W = how much of the mix is side), and the **LOW / MID / HIGH** balance leaning toward how it sounds (half an A-weighting, so raw bass energy does not swamp it), with the KEY and BPM it hears.
- Engine: the visualizer tap keeps the side signal, and each SPEC line carries the K-weighted loudness and L·L, R·R, L·R since the last one (read on the reporting thread, nothing more on the audio thread). Check: a 1 kHz sine at full scale in both channels reads 0.0 LUFS; in antiphase, correlation -1. Audio renders identical to 0.9.58.
- The squares from 0.9.58 are gone from the visualizer.

## Docs — 30 Nov (early concept release)
- 0.9.58 is the **early concept** (no public download yet; the first experimental release comes later). Release zips no longer carry the boot-menu name and picture (test cards only). README, INSTALL, COMPATIBILITY, CONTROLS, the card's README and the press page (with its PDF) are brought up to date: synth and sample tracks, sampling, GRID, SONG, the fader's second settings, current screenshots, and test results through 0.9.58.
- The interface GIFs are redrawn from the current code (FLOW, put away in 0.9.51, is gone from them).

## 0.9.58 — 30 Nov (visualizer shapes)
- The SPECTRUM is drawn as columns of small shapes (a cell's side less 60%), coloured low / mid / high. Mids and highs are squares; in the very low end (under ~150 Hz) a column's shapes round into circles as it fills, so a heavy kick or 808 shows as a stack of dots. The line and peak hold stay on top.

## 0.9.57 — 30 Nov (SONG mode)
- 0.9.56 test: clean (14 min, no xruns, no crashes).
- **SONG** (SEQ, right screen button): the arranger. Pads drop the bank's patterns in, in the order they play (PAD BANK: the next bank); DATA picks a section; K1 its PATTERN, K2 its REPEATS (x1-16), K3 MOVES it; ERASE takes it out. Lanes under the sections show what each track plays in each, a ruler counts the bars, and the bottom line the bar, time and length.
- PLAY in SONG plays the song from the picked section and **stops at its end**, so a whole song records to the MIXTAPE in one take (the engine steps through up to 64 sections at each pattern's end; the playhead follows). PLAY in STEPS or GRID plays patterns as before. The song is saved with the project.

## 0.9.56 — 30 Nov (no pop leaving SAMPLE IN, cleaner pad EQ, TRIM draws the real wave)
- 0.9.55 test: clean (16 min, no xruns, no crashes).
- SAMPLE IN on MIX popped going in and out (BACK and back): the EQ that 0.9.55 let you hear switched in and out at once. It now crossfades (~15 ms), as the monitor does.
- **Pad EQ ripping during playback**: the headroom guard 0.9.54 put after an EQ boost sat before the pad's own gain, so a boosted (bass) sound was rounded off where there was plenty of room: that was the tearing. It is gone from the pads and tracks (it stays only on SAMPLE IN, which goes straight to the file). And a pad's EQ now starts at its setting on every hit (it glided in from flat over the first 3 ms).
- **TRIM draws the real wave**: the memory copy kept only each sample's level, so close up it could draw only blocks. It keeps the signed samples now: each column shows its true low and high, and zoomed in past a sample per column TRIM draws the wave itself, a line through the samples (dots once they are far apart), with a zero line, for cutting at the right spot.

## 0.9.55 — 30 Nov (DATA on every fader effect, clean track volume, trim without pops, SAMPLE IN hears its EQ)
- 0.9.54 test: clean (26 min, no xruns, no crashes).
- **VOLUME on a track ripped** (the master didn't): a track's LEVEL stepped every block. It now glides (~4 ms, sample by sample), for the synths and the sample tracks; a sample track's pan glides too.
- **Trim pops**: K1 / K3 turned while a pad played moved the sound inside the sample (a click per step). A sounding pad now keeps the IN / OUT it started with (a looping pad takes the new trim when it comes round), and a trimmed start fades in over 1.5 ms (0.5 before).
- **SAMPLE IN from MIX** now lets you hear its EQ: what you monitor is what records (the EQ shaped only the take before, so flattening it sounded different with no way to hear it).
- **DATA on every fader effect** (EFFECTS view, or KNOB FX held), PUSH puts it back: LOW / HIGH PASS RESONANCE; SLICER RATE and STUTTER LENGTH (AUTO = the fader picks, or 1/4 .. 1/32); DELAY REPEATS and SHIFT + DATA TIME (1/16 .. 1/2); REVERB SIZE (as set → ROOM → HALL → the old WASH, as the fader comes up), drawn as rings that grow with it; PAN on DATA as well as the fader (PUSH: centre). The tiles show the setting.
- VOLUME: the track number **lights in the track's colour while it sounds**.

## 0.9.54 — 30 Nov (clean EQ, fader DELAY / REVERB, VOLUME per track, faster visualizer)
- 0.9.53 test: clean (38 min, render max 4.2 ms once, else under 2 of 5; no xruns, no crashes).
- **EQ ripping** on sampled audio fixed (pads, sample tracks and SAMPLE IN's EQ). The EQ was textbook biquads whose settings jumped every time a knob moved, and it switched itself in and out (clearing its state) as a band passed the centre: on full-range audio that tore. It is now three state-variable bands (low shelf, mid bell, high shelf) whose gain and frequency **glide** to the knob in ~3 ms and which keep running until they have glided back to flat. Measured on bass-heavy material with knob-step sweeps: ~9 dB less tearing, half the worst jump. A boost no longer hits the hard edge at full scale (the master LIMITER is off by default): after a boost a **headroom guard** leaves everything up to -3 dB untouched and rounds off what goes past.
- Fader: **SPACE ECHO is now DELAY**: a clean ping-pong at a dotted 1/8 of the tempo; the fader sets how much goes in and how long it repeats (never running away). The tape SPACE ECHO stays on the RACK as a send.
- Fader: **REVERB WASH is now REVERB**: the whole mix into the reverb as set (no longer stretched into an endless wash).
- Fader **VOLUME**: **DATA picks MASTER or a track** (T1-T16), **PUSH goes back to MASTER** (in the EFFECTS view, or while KNOB FX is held). On a track the fader is that track's level once it has come to it (no jump), and the tile shows whose volume and how much.
- The visualizer runs about **2.5x smoother** (25 frames a second, was 10; the engine sends 50 spectrum frames a second, was 25), also for sound that isn't the sequencer (SAMPLE IN's monitor, USB).

## 0.9.53 — 30 Nov (pick-up always shown, faders too · TRIM FOLLOW · MOD stays off)
- 0.9.52 test: clean (55 min, render max 1.2 ms of 5, no xruns, no crashes).
- FILTER: turning MOD's TYPE or RATE no longer brings its AMOUNT in. Effects come on only when you turn them up; with AMOUNT at zero the bottom line says so.
- **Knob pick-up, all the time**: wherever a knob sits away from the value it would set, its dial shows the hollow ring, dotted path and arrow (until the knob reaches the value), not only for a moment after a turn. On the **MIXER** the selected track's fader, SEND A / B bars and pan (SHIFT + K1) show it too, so changing track never jumps a level the wrong way.
- CHOP TRIM: **SHIFT + PUSH: FOLLOW**. The view rides the playhead (and stays where it got to between hits), DATA zooms in on it, and a marker you move holds the view for a moment. It comes in close when turned on from the whole sound. PUSH still shows the whole sound.

## 0.9.52 — 30 Nov (KEY on the track and recorded, pick-up path, SAMPLE IN dot matrix)
- KEY now plays through the bank's track: **SEQ RECORD records the keys** and the pattern plays them back (a sample track's notes 52 and up are its key pad, pitched; chords too). Recording keys makes the bank keep them.
- KEY: **PUSH keeps the keys on the bank**: the track's pads play that sound as keys everywhere (the play view, recording, the pattern) until PUSH again. The kit remembers it.
- KEY: **SHIFT + pad tunes the pad itself** to that key (its TUNE), for when you want the sample at that note for good.
- KEY's OCTAVE is -1 .. +3 now (the keys' note range).
- **Knob pick-up path**: a knob that hasn't caught its value yet shows on its dial a ring where the knob really is, a dotted path to the value and an arrow the way to turn (the parameter pages and CHOP's effect pages; the bars elsewhere as before).
- CHOP: an empty pad on an effect page: its SAMPLE IN / SAMPLE SELECT buttons turned the page instead. They ask first now.
- FILTER: turning MOD's TYPE or RATE (SHIFT) with its AMOUNT at zero did nothing to hear; the first turn brings the amount in (40%).
- SPACE ECHO popped on the way out: it went quiet the moment the fader reached zero, cutting the last repeats. It now rests only once its echoes have died away.
- TAP TEMPO: the tempo panel flashed on every tap. It shows once TAP TEMPO is held (0.4 s) or DATA / a knob is turned.
- SAMPLE IN: the spectrum is a **dot matrix** (a column per band, coloured low to high, the peak a brighter dot). Its EQ has a **reset: ERASE on the EQ face** (gains and frequencies flat).

## 0.9.51 — 30 Nov (one visualizer, with KEY / BPM / level)
- 0.9.49 test: clean (render max 0.9 ms of 5, no xruns).
- 16 LEVELS shows one visualizer now, the SPECTRUM; press it again for the pages. FLOW, DOTS, MELT and COLLAGE are put away to be redone (the code stays).
- The SPECTRUM shows what is playing the way SAMPLE IN shows an input: the KEY and BPM it hears (with how sure, in %) and the level in dB. The engine listens to the mix only while the visualizer is up.
- GRID: the bottom line says how to take notes off: tap a note that is there (on the row picked with DATA); ERASE + pad clears the whole step.
- Includes everything in 0.9.50.

## 0.9.50 — 29 Nov (SAMPLE IN EQ and pad record, clean loops, FILTER, KEY)
- 0.9.48 test: one crash (the app restarted itself): SAMPLE opened CHOP's ENV page while TRACK was on, and the effect page drawing looked up page -3. TRACK now always lands on an effect page; regression test.
- SAMPLE IN: **the pad you are sampling onto records** (hit it again to stop); another pad picks the target. The middle button is now **INPUT EQ** (LOW / MID / HIGH, SHIFT: their frequencies), over the input's spectrum, usable while recording; flip back and forth. BACK stays on the left. The EQ is on what is recorded, metered and monitored, from any input.
- SAMPLE IN spectrum: 64 bands (was 32), twice as fast, drawn like the parameter pages (soft fill, bright line, falling peaks).
- **SHIFT + PUSH: MONITOR stays on** outside SAMPLE IN, so the phone (or the rear inputs) can play under the jam. A red chip with the input's name sits in the top bar while it does; PUSH in SAMPLE IN (MONITOR off) ends it.
- Loops from a set LENGTH were not clean: the phone's song was not at FM-STEP's tempo (the takes measured ~107 and ~120 BPM against 134), and the take started whenever MIDDLE was pressed. Now on an input the LENGTH counts in the **BPM it hears** (when sure enough; shown as HEARD), a set length **starts on the first hit** (with 3 ms kept from before it), and a looping pad **crossfades its end into its start** (no click at the seam).
- CHOP: **FILTER** replaces MOD: K1 HIGH PASS, K2 LOW PASS, K3 DEPTH (resonance), drawn as the response over the live spectrum. MOD (chorus, flanger, phaser, tremolo, vibrato) moved to SHIFT: K1 TYPE, K2 RATE, K3 AMOUNT. For the pad and the track.
- CHOP: **KEY**, a page after TUNE: the picked pad's sound across the 16 pads as keys (pad 1 as it is, then up; chords too). K1 OCTAVE, K2 SCALE (CHROMATIC or the project's KEY), K3 ROOT (the sound's own note, for the names). The keys pressed light on a keyboard with sparks coming off them, and the note, interval and chord show in text.
- Fader SPACE ECHO popped when first moved: its filters and spring kept the last tail's state. They start clean now, it fades in over ~10 ms, and the fader eases it in over ~35 ms.
- MUTE: muted (or not soloed) pads are off, not dim; playing pads flash brighter.
- Engine with everything off: identical to 0.9.49.

## 0.9.49 — 29 Nov (GRID: piano roll and drum grid)
- SEQ has three faces on the screen buttons: **STEPS | GRID | SONG** (left / middle / right). SONG is a placeholder for now (the arranger comes later). Holding the bar moved off the middle button: SHIFT + PAD BANK, as before.
- **GRID** on a synth track: a piano roll. Pitch up the side (the KEY's notes shaded), two bars across, each note as long as it plays and as bright as its velocity, the pattern in a strip below with the window boxed. On a sample track: a **drum grid**, one row per pad with its name; a hit's height is its velocity and late / early hits sit off the line.
- Pads are the 16 steps of the bar (PAD BANK: next bar). DATA moves the row (pitch, or pad); SHIFT + DATA an octave, or pads 1-8 / 9-16. A pad puts the row's note on its step; a tap on one that's there takes it off. K1 K2 K3 change the picked note: NOTE / VELOCITY / LENGTH on a synth, VELOCITY / TIMING / LENGTH on a sample track.
- **A step holds up to 7 notes** (it was one): chords on synth tracks, several pads at once on a sample track. The notes of a step share its length and timing; each has its own velocity. STEPS shows the extra notes as small dots over the step, and the held step's card says +N.
- Recording: playing a second note (or pad) onto a step that already has one now adds it, instead of replacing what was there. Live-recorded drums layer.
- Projects from 0.9.48 load as they were; older versions read the first note of each step.
- Copy a pad (SHIFT + ERASE in CHOP / SAMPLE): with SHIFT still held, the pad you hit went to the SHIFT + pad shortcuts ("COUNT-IN: NOT IN FM-STEP YET") instead of being picked. The copy now takes the pad first.
- Engine with no extra notes: identical to 0.9.48.

## 0.9.48 — 29 Nov (pattern banks, note repeat, ONESHOT LOOP, SAMPLE IN up to 5 min)
- 0.9.47 test: clean (render max 2.6 ms of 5, no xruns).
- SAMPLE IN, coming back after recording from USB-C: it opened with a loud stutter. The input ring still held the last visit's sound and the monitor was still up, so it played that straight away. Now the engine drops what is left, waits 0.3 s for the device to settle, and **MONITOR starts off** on every visit and every input change. **PUSH turns it on** (it fades in over ~0.25 s); K2 sets how much.
- SAMPLE IN: **K3 LENGTH**. FREE records up to **5 minutes** (was 20 s). 1 / 2 BEATS and 1 / 2 / 4 / 8 / 16 BARS stop by themselves at exactly that length at the tempo. The take is written to the card off the engine's command thread, and the screen says SAVING until the file is whole. Pads can hold up to 5 minutes; SAMPLE SELECT still offers the first 20 s of a file to begin with.
- SAMPLE IN screen redrawn: hairline L / R meters on a dB scale (-48 … 0, green / amber / red), peak hold, and a **GAIN marker** on the same scale (GAIN spans 60 dB like the meter, so turning it up moves the marker and the bars together). The spectrum is a smooth curve with a falling peak line over the EQ pages' + grid. GAIN, MONITOR and LENGTH sit on the usual knob row.
- CHOP: a fourth play mode, **1SHOT LOOP**. A hit starts the pad looping and it keeps going after you let go; the next hit stops it (sequenced hits too).
- **128 patterns, banks A–H** (A1 … H16). SHIFT + LOOP opens PATTERNS from anywhere, on the bank that's playing. Left / right, DATA or PAD BANK change the bank. SHIFT + LOOP again shows that bank's PAD MAP; again: PATTERNS. Projects keep the old layout for bank A; empty banks are not written.
- **LOOP tap: PATTERN LENGTH** stays up (also over CHOP / SAMPLE) until LOOP again; pads set the length. Holding LOOP + pad works as before.
- **NOTE REPEAT**: hold it and hold pads to repeat them (on the grid while the sequencer plays; SEQ RECORD records the hits). A tap steps the rate: 1/4, 1/8, 1/8T, 1/16, 1/16T, 1/32. The dub throw moved to **SHIFT + NOTE REPEAT**.
- CHOP / SAMPLE: **SHIFT + ERASE copies a pad**: hit the pad to copy, then where it goes (PAD BANK in between for another bank). Sound, trim, envelope, tune, level, pan, mute group and effects go with it. ERASE cancels.
- Engine with everything off: identical to 0.9.47.

## 0.9.47 — 29 Nov (EQ in CHOP, filters, SAMPLE IN key + BPM)
- 0.9.46 test: effects ran clean (render max 2.5 ms of 5, no xruns); undo / redo worked.
- CHOP: PAD | TRACK now sits in the middle, under the middle button that switches it.
- CHOP: an **EQ** page before MOD, for the pad and for the track: LOW, MID, HIGH (SHIFT: their frequencies), drawn as on the instruments' EQ page over the live spectrum. The track's EQ is the sample track's own eq_* (lockable on steps). Kits from 0.9.46 come in flat.
- MOD: three more TYPEs, **LOW PASS, HIGH PASS, BAND PASS** (K1 CUTOFF 40 Hz-20 kHz, K2 RESONANCE, K3 AMOUNT), drawn as the filter's response.
- PATTERNS: a tap on CHOP opens CHOP (CHOP + pad still copies a pattern). (The copy check was swallowing the tap.)
- SAMPLE IN: a 32-band spectrum of what comes in (40 Hz-12 kHz, falling peak dots), and **KEY** and **BPM** chips with how sure they are. The engine listens on its own thread: the key from the notes of the last ~10 s (major / minor), the tempo from the hits of the last ~8 s (70-180, leaning to 85-160). A new input starts over. Test loop at 100 BPM in A minor: 100.3 BPM, A MIN.
- Logs: only the newest 3 stop journals are kept (each Exit to Stock wrote one).
- Engine with everything off: identical to 0.9.46.

## 0.9.46 — 29 Nov (pad design: effects in CHOP, undo / redo, pad map)
- 0.9.45 test: Exit to Stock now hands back at once (EXIT_BY_RESTART_SIGNAL on every exit, no 20 s stop timeout). A 52-minute jam ran clean: no xruns, render max 2.2 ms of 5 ms.
- CHOP: the middle button no longer plays the pad (hit the pad). It switches **PAD ↔ TRACK**. After ENV, TRIM and TUNE come **MOD** (chorus, flanger, phaser, tremolo, vibrato), **DELAY** (synced ping-pong) and **REVERB**, drawn like the instrument pages (title, live picture, three round knobs). K3 is AMOUNT on each, off until turned up; SHIFT + K3 is TYPE (MOD) and TONE (DELAY). PAD: this pad's effects (kept in the kit, kept when the pad gets a new sound). TRACK: the sample track's (all 16 pads), saved with the project and lockable on steps.
- Engine: each effect chain runs MOD → DELAY → REVERB. Pads borrow one of 12 effect units while they (or their tails) sound; each sample track has its own. Chains with every AMOUNT at 0 cost nothing; with everything off the render is identical to 0.9.45. STOP clears the tails.
- **SHIFT + − undo, SHIFT + + redo** (up to 40): steps, sounds, mixer, track and pad effects, pads. One undo takes back one gesture. Picking a pad or a pattern is not an edit. The music keeps playing.
- **SHIFT + LOOP in CHOP: PAD MAP**: the bank's 16 pads as laid out on the MPC, with name, wave, mode, mute group, FX and pitch; pads play and pick, PUSH opens one.

## 0.9.45 — 29 Nov (quick hand-back after Exit to Stock)
- 0.9.44 test: the SampleBoot menu starts FM-STEP and the stock app. FM-STEP log clean (render max 2.4 ms, no xruns).
- Exit to Stock: after asking for the restart the supervisor slept and never read systemd's stop signal, so every exit waited out the 20 s stop timeout ("State 'stop-sigterm' timed out. Killing."). It now leaves as soon as the signal comes (logged EXIT_BY_RESTART_SIGNAL). New recovery test.
- Mute groups for CHOP: already in place. CHOP opens the SHAPER on the pads (since 0.9.26), where SHIFT + K3 sets MUTE GROUP, and sequenced pad hits choke the same way.
- Engine unchanged from 0.9.44.

## 0.9.44 — 28 Nov (starts from SampleBoot)
- From SampleBoot's menu FM-STEP stayed stock ("STOCK_NOT_ACTIVE"): SampleBoot stops the stock app before it starts a system, and the launcher wanted it running. From autorun/mods/ it now goes ahead (logged STOCK_ALREADY_STOPPED by=boot_menu); started directly from autorun/ it still checks, as before.
- Recovery test for SampleBoot now starts with stock stopped, as on the MPC.

## 0.9.43 — 28 Nov (SampleBoot, LFO cutoff, mute groups, MIX gain)
- 0.9.42 test ran clean (no xruns, render max 2.4 ms, Exit to Stock by restart fine).
- SampleBoot (pxcm's boot menu, MIT): FM-STEP runs as one of its systems from autorun/mods/FM-STEP (the launcher finds the card root from there) and ships its menu name and picture (sampleboot.txt / .png). The installer puts FM-STEP in mods/ when SampleBoot is on the card, instead of replacing its launcher. Exit to Stock by restart then lands in SampleBoot's menu.
- SAMPLE IN from MIX: GAIN now acts on what is recorded and on the meter (it was only applied to the inputs). What you hear is unchanged; the recording is clamped at full scale.
- LFO: the middle button flips to CUTOFF, RESONANCE, DEPTH, drawn as the LFO moving around the cutoff. TARGET moved to SHIFT + K3.
- SHIFT knobs on the instrument pages are K3 now (two-hand reach): VOICE (STRETCH, KEY TRACK, DRIVE, CRUSH, SCATTER, LEGATO, FEEDBACK, SWEEP) and OSCILLATOR (FINE, DETUNE, STACK).
- GLOBAL: USB LEVEL row has a level meter by its name.
- SWING and REC QUANT start off (new projects, the starter, and once for the current session); SWING reads OFF at 0.
- Pads: MUTE GROUP (ENV page, SHIFT + K3: OFF, 1-8). A pad cuts the other pads of its group in its bank. CHOP over a bank puts the 16 chops in group 1, so the pieces of a break cut each other; set a pad to OFF to let it ring.
- Engine render unchanged from 0.9.42.

## 0.9.42 — 28 Nov (GLOBAL effects: AMOUNT, off until turned up)
- 0.9.41 test ran clean (no xruns, render max 3.2 ms of 5, Exit to Stock by restart fine).
- GLOBAL: DUB DELAY, REVERB, WARMTH and TAPE each have AMOUNT on K3: how much reaches the master. All start OFF (also for an existing character), so nothing colours the sound until you turn one up. The row reads "OFF · K3 TO TURN UP".
- DUB DELAY: TIME, FEEDBACK, AMOUNT (SHIFT+K1 TONE). REVERB: SIZE, TONE, AMOUNT. WARMTH: DRIFT, CHORUS, AMOUNT (SHIFT+K1 SOFTNESS; AMOUNT scales all three). TAPE: DRIVE, AGE, AMOUNT (SHIFT: GLUE, HISS, CRACKLE; AMOUNT blends dry and tape, so 0 also means no hiss).
- The tracks' delay / reverb sends stay on the mixer; they are heard once the effect's AMOUNT is up.
- Classic render: within 1 LSB of the reference (948 of 5.6 M samples differ by 1, compiler reordering).

## 0.9.41 — 28 Nov (shape the oscillators; MASTER and GLOBAL)
- OSCILLATOR pages have a layer per oscillator / operator; the middle screen button steps through them and K1-K3 shape the one showing: MONO SYNTH OSC 1-3 and SUBTRACTIVE OSC 1-2 (SHAPE, TUNE, LEVEL, SHIFT+K2 FINE), FM SYNTH OP 1-4 (RATIO, LEVEL, DECAY, SHIFT+K1 DETUNE), BASS OSC + FILTER and SUB (level, square→sine, -1→-2 oct), NOISE BAND and TEXTURE, ADDITIVE PARTIALS and COLOUR, GRANULAR SOURCE and MOTION. Each layer draws itself from its knobs.
- SHAPE is one smooth knob (sine → triangle → saw → square → narrowing pulse) instead of steps; tunings glide but rest on the semitones, FM ratios rest on the halves; ADDITIVE's partial count, GRANULAR's source (all 8 waves) and WAVETABLE's unison (1-7 voices, fading in) are smooth too, and WAVETABLE has STACK (SHIFT+K1 on OSCILLATOR): the extra voices slide up through the intervals. The LFO SHAPE is smooth as well.
- NOISE TEXTURE: FIELD (gusts and rain), STATIC (crackle, dropouts), DIST (fuzz, folding). New sounds RAIN FIELD, OCEAN WIND, RADIO STATIC, VINYL DUST, FUZZ SNARE, DIST NOISE.
- ADDITIVE COLOUR: GRIT, BREATH, SHIMMER. New sounds GRIT ORGAN, FUZZ BELL, TINE KEYS, AIR CHOIR, WARM FLUTE (gritty to soft).
- GAIN + COMP page on every instrument, at the start of the chain: up to +24 dB, a compressor with its own make-up, a soft ceiling. New BASS sounds BIG SUB, PUNCH BASS.
- WARMTH, DUB DELAY, REVERB and TAPE left the track pages. The RACK is MASTER (bus LEVEL, MASTER COMP, LIMITER; comp and limiter off until switched on) and, on the middle button, GLOBAL (GROOVE, KEY + SCALE, USB LEVEL, DUB DELAY, REVERB, WARMTH, TAPE). The sends are fixed to dub delay (A) and reverb (B) again.
- MASTER LEVEL (-24..+6 dB) sits before the comp and limiter, so SAMPLE IN from MIX takes it; it starts at -6 dB.
- KEY + SCALE: the pads play the scale from the root (CHROMATIC = as before); root pads light brighter.
- Holding SHIFT no longer brings up the pad sheet (SHIFT + pad still works).
- INSTRUMENT K2 loads a sound only when it changes (0.9.40 loaded the same one dozens of times while turning).
- Fixed: the 0.9.40 migration flag was not saved, so tracks 1-8 were reset to the instruments at every start. Sounds saved in 0.9.40 are converted to the new knobs on load; the session before is kept in FMSTEP/user/before_0.9.41/.
- Classic sounds still render bit-identically.

## 0.9.40 — 28 Nov (the eight instruments)
- Tracks 1-8 are eight synths written from scratch (dsp/instruments.h, engines 24-31), each with its own sound and its own pages: ADDITIVE (16 sine partials, brightness, odd/even, partial decay, stretch), SUBTRACTIVE (2 band-limited oscillators into a resonant ladder with its own envelope and key tracking), BASS (saw/square + sub, accent on hard hits, slide on held notes, snap, drive), NOISE (white to brown, a tuned resonant band, body, snap, crush, highpass), GRANULAR (clouds of grains of its own sine/tri/saw/vowel wave: size, density, spray, pitch scatter, octaves), MONO SYNTH (3 oscillators, glide, osc 3 bends 1+2, drive, legato), FM SYNTH (4 operators, 8 algorithms, 8 ratio sets, index, feedback, modulator decay, velocity brightness) and WAVETABLE (8 band-limited waves morphed, warp, unison 1-4, sweep, sub, tone). 3 factory sounds each.
- Pages: INSTRUMENT (K1 the synth, K2 its sounds, K3 voices), VOICE and OSCILLATOR (the synth's own knobs and picture), LFO (was WOBBLE: shape sine / tri / saw / square / S&H, rate, depth, SHIFT+K1 target cutoff / pitch / VOICE K1 / level / pan), then AMP, SUB + FILTER (DRIVE on SHIFT+K3), EQ, WARMTH, DUB DELAY, REVERB, TAPE.
- GLOBAL and GROOVE left the track's pages (they set the whole project): hold TAP TEMPO for BPM (DATA), SWING (K1), REC QUANT (K2) and USB LEVEL (K3). LEVEL and PAN are on the mixer, VOICES on INSTRUMENT.
- Once, the session's tracks 1-8 become the 8 instruments in order (mixer settings kept); the session before is kept in FMSTEP/user/before_0.9.40/. The sounds from before stay in the Sounds banks as CLASSIC: loading one shows its SOUND knobs on VOICE and its MODEL on OSCILLATOR.
- Old sounds render bit-identically (demo render vs the 0.9.33 container build).

## 0.9.39 — 28 Nov (restart exit: back to the question)
- 0.9.38 test: Exit to Stock restarted cleanly (BOOT_MARKED_GOOD, no update mode). But at the "Start FM-STEP?" question after the restart, Start FM-STEP went to stock: the one-time stay-stock flag overrode the answer. The question already gives the choice, so the flag is gone (an old one is cleared at the next start, OLD_STAY_STOCK_FLAG_CLEARED).
- Found in the test: with the MPC connected to a computer by USB-C at power-on, the stock software does not ask "Start FM-STEP?" at all. Noted in FMSTEP/README.txt.

## 0.9.38 — 28 Nov (restart exit: no more UPDATE MODE)
- 0.9.37 test: the first Exit to Stock restarted, but FM-STEP came back up; the second restart landed in UPDATE MODE. Two bugs: (1) "systemctl reboot" gets killed while the restart stops the supervisor ("signal: terminated"), and the supervisor took that as a failure and removed the stay-stock flag; (2) the MPC's bootloader counts boots and only clears the count when the stock oneshot az07-reset-bootcount runs, minutes after boot. Restarting 62 s and then 129 s after boot left the count high, and the third boot went into update mode.
- Now: before restarting, the supervisor runs that oneshot itself and checks it succeeded (BOOT_MARKED_GOOD). If it cannot, there is no restart and it hands back in place. A killed reboot command while the system is stopping counts as success (EXIT_BY_RESTART_UNDERWAY), so the flag stays.
- recovery.log logs the boot-counter timer at start (BOOT_GOOD_TIMER).

## 0.9.37 — 28 Nov (Exit to Stock by restart)
- 0.9.36 test: USB-C clean both ways (sampling from the iPhone, and the iPhone recording the MPC). Raw takes have no holes and no splices. The cause was FM-STEP's real-time threads above the USB controller's interrupt thread on the MPC's real-time kernel; they stay under it from now on.
- The black screen after Exit to Stock, from the 0.9.36 journal: the stock MPC program starts, prints "*** delay for 2 s" and powers the MPC off about 6 s later. It is the stock program's own doing (it happened on 11 Nov too), with no reason given.
- Exit to Stock now restarts the MPC straight into the stock software (exit_mode = restart in fmstep.conf, the default): the screen says BACK TO THE MPC · RESTARTING, and a one-time flag (FMSTEP/state/stay_stock_once) makes that boot skip FM-STEP; the next one starts it as usual. About 20 s, but no black screen. exit_mode = restore keeps the old hand-back. If the restart cannot be asked for, it hands back in place.
- recovery.log gets POWER lines (battery and supply) at start and at Exit to Stock, and the journal dumps include them, to find what makes the stock program power off.

## 0.9.36 — 28 Nov (USB-C: the interrupt threads, exit evidence)
- B07 002 (0.9.35, no holes from the phone) still has splices: the wave jumps by thousands mid-cycle (e.g. 5387 -> -68 at 2.432 s), data missing, not silence, in runs about 4.95 ms apart: one audio period (240 frames at 48 kHz). The camera-app recordings on the phone were distorted too, so both directions of the USB link were hurt, while the rear input stays clean. Suspect: FM-STEP's real-time threads sat above the kernel's interrupt threads (FIFO 50): the audio thread (60) renders 1-2.4 ms every 5 ms and could keep the USB controller from re-queueing its 1 ms packets in time. Now audio 45, USB / inputs 47, all under 50. Untested on the MPC.
- app.log gets IO_KERNEL, IO_UDC (USB link speed), IO_IRQ and IO_RT_THREADS (every real-time thread and its priority) 6 s after start, to confirm.
- Exit to Stock: 0.9.35 failed again but before its 20 s watch (the stock program died within a second, STOCK_PID_CHANGED now=0). The journal is now saved the moment the stock program dies (exit-journal-*.txt), and restore-stock.sh saves one too when it sees the system stopping (stop-journal-*.txt).

## 0.9.35 — 28 Nov (USB-C holes found, black screen after exit)
- The raw take from 0.9.34 settled the USB-C question: "B05 001 raw 44100.wav" (what the MPC received, untouched) has ~0.9 s of clean audio, then a hole of ~250-450 frames of exact silence in every 1024 frames (the iPhone's 23 ms audio cycle): 31 % of the take is silence the phone sent. That is the ripping. FM-STEP lost nothing on its side (in_xruns=0). B13 (0.9.32) had the same holes from 6.3 s.
- The phone also sent ~0.4 % less than 44.1 kHz (in_rate ~43,950). 0.9.34's rate follower could pull only 0.2 %, so its buffer ran down to 5 frames and emptied 3 times (in_under). It now pulls up to 2 %; offline, a source 0.5 % slow holds at 1,700-2,200 frames with no empties.
- SAMPLE IN shows HOLES IN WHAT THE PHONE SENDS (n %) while they arrive, and STATS logs in_gaps / in_gap_pct, so a bad take is visible before recording.
- Exit to Stock: since 0.9.30, 5 of 7 exits went black: the stock program starts, then it quits or the system begins shutting down within seconds (recovery.log: STOCK_PID_CHANGED now=0, or STOCK_RESTORED then RESTORE_SH SYSTEM_STOPPING). Nothing FM-STEP writes says why, so the supervisor now watches for 20 s after the restore and, if that happens, saves the system journal to FMSTEP/logs/exit-journal-*.txt (AFTER_RESTORE_OK when all is well).
- app.log says the right version again (0.9.34 still said 0.9.33).

## 0.9.34 — 28 Nov (fixes from the 0.9.33 test)
- SAMPLE IN from USB-C: B15 (iPhone, 0.9.33) has ~25 clicks a second (B16 from the rear: 2, the music's own edges). They are inside the stream, not dropped blocks, and in bursts about 6.5 ms apart: the moment the USB input's 32-frame wake-ups and the USB output's 48-frame ones line up. The USB input now asks the gadget for 4 x 92 frames (a wake-up every 2 ms). If the input ever runs dry, the recording keeps time with silence and fades back in over 20 ms (it used to lose 12 frames: a splice). STATS gains in_rate, in_under, in_jumps, in_fill, in_adj_ppm. Each take from an input also saves what the device delivered, before the rate change, to FMSTEP/logs ("B15 001 raw 44100.wav"), so the next take shows whether a click came in over USB or was made here.
- No pop opening SAMPLE IN: MONITOR glides in (~40 ms) from silence, the input fades in for 20 ms when it starts, and the codec's TRS / mic switches are only written when they need to change (each write clicked).
- STOP also stops the playhead in CHOP / TRIM / the pad wave (the sound stopped, the line kept going).
- The 20 s limit asked the engine to stop on every redraw: B09 was written and PRECDONE logged 8 times. Now once (the app asks once, and the engine ignores a stop when nothing is recording).

## 0.9.33 — 28 Nov (USB-C audio, TRIM zoom)
- USB-C to a phone: clean. The USB copy went through SafeClip, which squashes everything over -3 dBFS; at the 0.9.32 level (-6 dB) the mix lived there (STATS usb_peak_db -2.6..-4 the whole take): the crunch on the iPhone. Now a look-ahead limiter (1 ms, ceiling -1 dBFS, ~50 ms release): offline, a +6 dBFS hit comes out at -1.00 dBFS with nothing clipped and the tone between hits clean to -100 dB. STATS shows usb_limit_db (the most it turned down).
- USB threads real-time: the USB output and the input capture threads (USB-C, rear, mic) run SCHED_FIFO just under the audio thread. At normal priority the UI's drawing made them miss the gadget's 8 ms buffer: B13 (sampled from the iPhone on 0.9.32) had clicks every ~220 ms and 35 gaps of ~9 ms. STATS shows in_xruns.
- Sampling from USB-C, the USB output carries the mix without that input, so what the phone plays can't come straight back to it (no echo loop).
- TRIM zoom: the pad's audio (its 20 s) is read into memory once; every DATA step draws from it at once and the height no longer changes with the zoom (0.9.32 read the card per step: blank frames and jumping heights). SHIFT + DATA is gone from the hint (DATA's zoom is enough).

## 0.9.32 — 27 Nov (fixes from the 0.9.31 test)
- STOP: also stops a file playing in SAMPLE SELECT or a take (LISTEN), and the held pad previews (STOP STOP left them playing in the sampler).
- TRIM: the screen buttons only change pages (LEFT: ENV, RIGHT: TUNE; on TUNE, RIGHT goes round to ENV), so ENV · TRIM · TUNE no longer gets mixed up with the OUT marker. K1 moves IN, K3 moves OUT, K2 HEIGHT (SHIFT + K2: SNAP). DATA zooms around the marker moved last; SHIFT + DATA moves it finely; PUSH shows the whole sound. The IN / OUT locks are gone.
- SAMPLE IN: turning DATA opens the INPUT list; with the list open, PUSH picks the input and closes it (it used to start recording).
- MUTE pages: each track box lights and shows a level bar while the track sounds (the engine's track levels), and blinks dimly when a muted track's notes go by; PAD pages blink with the pad's steps. The pads do the same (bright while sounding).
- SHIFT + SAMPLE RECORD acts on the press and always brings MIXTAPE to the front (from MUTE, the PROJECT menu, the sampler, any page); pressed again it hides it. Letting go of SHIFT first no longer starts a take.
- USB-C: the 0.9.31 iPhone clip measured -38 to -47 dBFS, the same as the USB meter: USB LEVEL was at its bottom (-40 dB), and the quiet signal turned to crunch when turned up. Once, a USB LEVEL under -20 dB is raised to -6 dB (USB_LEVEL_RAISED in app.log). Aim for about -12 dB on the GLOBAL USB meter.
- Character settings that are not 0..1 (SAMPLE IN input, gain, monitor) are no longer squeezed into 0..1 when loaded, and are not sent to the engine as parameters.

## 0.9.31 — 27 Nov (speaker, SAMPLE IN inputs)
- Speaker: plays only when nothing is in the headphones or the rear outs (Darren's rule). FM-STEP watches the codec's "Headphones Jack" and "Line Out Jack" and sets its "Builtin Speaker Switch" (found by the 0.9.30 OUTPUT CHECK logs). Logged as IO_SPEAKER on / off.
- SAMPLE IN records from an input: the right button is INPUT, a drop-down list (REAR IN · MIC · USB-C · MIX); each press moves down, DATA turns it, it closes after 2.5 s. REAR / MIC flip the codec's "TRS Switch" / "Builtin Microphone Switch" (put back as found at Exit to Stock). USB-C records what a phone or computer plays into the MPC (44.1 kHz, converted to 48 kHz with the clocks kept together). MIX is the old behaviour (what FM-STEP plays).
- A live stereo input meter (-60..0 dBFS, 1.5 s peak hold; green, amber from -6, red from -1 with TOO HOT), K1 GAIN (-24..+36 dB), K2 MONITOR (hear the input; MIXTAPE records it too). MIC starts with MONITOR at 0 (feedback). Messages for waiting (USB: pick the MPC as the phone's speaker) and very quiet.
- The input devices open only while SAMPLE IN is on screen (engine: audioin.h / audioin_dev.h, INSRC INGAIN INMON INACT, IL meter, INSTATE log lines).
- MIXTAPE: while recording, the live wave shows what goes to the card (MTL), so MONITOR no longer makes it jump.
- Leaving the sampler saves the kit in the background (0.9.30 did it on the spot).

## 0.9.30 — 27 Nov (stability + I/O check)
- No more freezes from the card (0.9.29 was restarted 6 times between 9 and 27 Nov: heartbeat_timeout, the UI loop stuck > 3 s). The UI loop no longer reads or writes the SD card: WAV lengths, waveforms and folder lists come from a cache filled in the background (cardio.go), and the autosave, kit, character and KEEP files are written in the background (newest wins; exit flushes, then saves as before). SAMPLE SELECT no longer scans every MIXTAPE take (that scan fed the old LIBRARY, no longer shown). While a folder or file is being read, the browser says READING...
- Freeze recorder: if the UI loop ever stops for 1.5 s, app.log gets FREEZE and every goroutine's stack (before the supervisor's 3 s kill), and FREEZE_END when it moves again.
- MIXTAPE: at start, takes a crash left open get their WAV header sizes set to what is on the card (MIXTAPE_REPAIRED).
- OUTPUT CHECK (PROJECT menu): 7 guided steps of 90 s (ERASE + PUSH: next) for the speaker / headphones / rear outs question and USB-C recording. The whole session, app.log records the sound cards, every mixer control and its changes, input devices that report jacks (IO_SWITCH), and extcon. Read-only: nothing is switched yet; 0.9.31 routes the speaker from what this finds (speaker off when the rear outs are in; headphones always on, following MAIN VOLUME).
- USB-C: USB LEVEL now goes down to -40 dB (was -24; SHIFT + K3 on GLOBAL). GLOBAL shows a USB meter (-60..0 dBFS, peak hold, red from -1 dBFS) and lights USB · RECORDING while a phone or computer records. The engine logs USB_STREAM on / off and the 10 s USB peak in STATS.
- Engine rebuilt on the Mac's Linux VM from the pinned sources: an unchanged rebuild rendered audio bit-identical to the 0.9.29 card binary; the 0.9.30 engine's main output is bit-identical too (demo-warm render).

## 0.9.29 — 8 Nov
- STOP: the second STOP (or STOP when stopped) now silences the pads too. 0.9.28's kill faded everything for 30 ms but left pad voices playing, so long pads came straight back.
- Fader effects work on every screen: on the SHAPER, SAMPLE SELECT and PAD BANKS the fader went to the retired chop scrubber and did nothing. The fader SPACE ECHO now takes the pads (tracks 9-16) as well as the synths.
- MIXTAPE: after a take the screen buttons are DELETE (press twice) · LISTEN · KEEP. DATA trims (PUSH: IN / OUT, SHIFT + PUSH: fine). The question stays until it is answered (other view buttons no longer hide it); a new take keeps the last one whole. SHIFT + PLAY and ERASE x2 still work.
- MUTE: TRACK MUTES → TRACK SOLOS → PAD MUTES → PAD SOLOS, then round again; no off step, no parameter screen in the cycle (any view button leaves). PAD SOLOS is new: only the soloed pads of that bank play in the sequence (engine PSOLO; not saved, like track solos).
- SHAPES (was COLLAGE): five shapes, one per frequency band, low to high: circle, triangle, square, diamond, bar. Each rises with its band, is kicked up by an onset in it and bounces back to the floor; the angular ones turn while their band is loud.

## Licence — 7 Nov
- FM-STEP is now licensed under the GNU GPL v3.0 or later (was MIT). Third-party parts keep their own licences (Plaits / Clouds / stmlib MIT, Inter SIL OFL). The card now carries LICENSE.txt, THIRD_PARTY.txt and SOURCE.txt. CONTRIBUTING.md added; the README says what FM-STEP is not (affiliated with Akai) and asks forks to use their own name.

## 0.9.28 — 7 Nov
- 16 tracks: 1-8 synths, 9-16 sample tracks, one per pad bank (track 9 = bank A ... 16 = bank H). The pads play through their track's level, pan and sends; SEQ REC records pad hits onto the bank's track (note 36 + pad). 0.9.27 projects load with 9-16 empty; the first start keeps a copy in projects/before_0.9.28.
- SEQ: TRACKS (16 boxes as the pads sit) → STEP EDIT of the selected track → TRACKS. KNOB FX: MIXER → RACK → MIXER. SAMPLE: the selected track's sound, synth pages (1-8) or the SHAPER (9-16). The parameter pages are no longer in any other cycle.
- MIXER: 8 strips a page (the selected track's page); pads 1-16 pick the track; pads 9-16 are no longer mutes.
- MUTE: TRACK MUTES → PAD MUTES (the sample track's 16 pads, in the sequence) → SOLO → off. SHIFT + MUTE clears everything.
- K1-K3 pick-up: a knob changes nothing until it passes the stored value, then moves it over its whole range (pages, mixer, RACK, SHAPER ENV / TUNE, MIXTAPE level and TAPE FX). A hollow tick shows where the knob is until then.
- SHAPER: TRIM opens with nothing picked (LEFT = IN, RIGHT = OUT).
- MIXTAPE: no pause bars over the wave while paused.
- COLLAGE: small triangles, squares, circles, diamonds, dots and dashes on a paper card; gravity pulls them down, each kind lifts and bounces with its own frequency band.
- MELT follows the page's K1-K3: K1 how the shapes flow together, K2 how many, K3 the texture (dots, lines, checks).

## 0.9.27 — 7 Nov
- New sampler: every pad its own sound. 8 banks x 16 pads = 128 sounds, each with its own trim, envelope, mode, pitch, fine, level, pan, reverse. Loading onto a pad never touches another. Engine: dsp/padsampler.h (int16 stereo, up to 20 s per pad, a loader thread so nothing drops out, 16 voices, choke on retrigger).
- The old sampler (one sound cut into 16, GRAB, CHOP modes, SLICE, LIBRARY) is retired.
- SAMPLE SELECT browses the whole card (folders, kits); the file's wave shows with the part to take (K1 START, K3 TAKE); push = onto the pad, SHIFT + push = CHOP it over the bank's 16 pads; the middle button listens.
- SHAPER (CHOP): ENV (the wave coloured by envelope stage), TRIM (IN / OUT like the MIXTAPE trim: press again = lock, DATA with acceleration, push = fine, K2 snap to zero crossings, K3 zoom), TUNE (pitch, fine, level, SHIFT: pan, left: reverse). CHOP moves through the pages. An empty pad offers SAMPLE IN or SAMPLE SELECT.
- SAMPLE IN records what you hear onto a pad (up to 20 s), saved to FMSTEP/samples/recorded.
- PAD BANK: the 8-bank overview, again = next bank. ERASE + pad twice empties a pad. Pads record onto T8 with SEQ REC (note = pad slot).
- Kits: kept as you go; SHIFT + pad 16 PROJECT: SAVE KIT (FMSTEP/kits), LOAD KIT.
- Buttons: PAD FX = pad effects (the fader effects; hold + pad as before), SHIFT + PAD FX = RACK, KNOB FX = MIXER (K1 level, K2 send A, K3 send B, SHIFT + K1 pan; both sends on every strip, named by their RACK effects), SHIFT + KNOB FX = pad effects off.
- RACK MASTER: MASTER COMP (threshold, ratio, attack, release, makeup) and LIMITER (ceiling, release) after TAPE + GLUE, each with a switch (DATA push) and a gain-reduction meter.
- MIXTAPE TAPE FX (right button / SHIFT + pad 5): the take's own chain, never the mix bus: COMP, EQ (low cut, mid, air), DRIVE, WIDTH, SEND A. The recording page's COMP types set the COMP stage.
- 16 LEVELS: visualizers only, SPECTRUM, FLOW, DOTS, MELT (shapes melting together with the sound and the knobs), COLLAGE (cut-outs landing with the notes).
- Button lights: the record buttons light when armed / recording, and the view buttons show where you are (CC on channel 1, value 8 = on).
- The SHIFT sheet no longer covers MIXTAPE; SHIFT + DATA there scrolls the tape.
- Faster drawing: rounded shapes cost about half (every screen, the Patterns page included).

## 0.9.26 — 6 Nov
- SHAPER (CHOP): the pad's sound fills the card as a filled wave, reshaped live by its envelope (the untouched sound stays as a ghost); the envelope is a faint line with four nodes. K1 ATTACK, K2 DECAY (SHIFT: SUSTAIN), K3 RELEASE; left button ONE SHOT / GATE / LOOP per pad; middle plays the pad; DATA picks the pad. An empty pad asks: SAMPLE IN (the recorder) or SAMPLE SELECT (the card). Each pad's envelope and mode are kept (shaper.json). The old CHOP screen is retired.
- Engine: a real ADSR per pad / slice (SLENV) and a play mode per pad; a one-shot releases in time to end with the sound.
- RACK: three more effects for send A / B: CHORUS (rate, depth), PHASER (rate, resonance), CRUSH (bits, downsample). Old RACK picks carry over.
- SHIFT + PAD: the functions printed under the pads. Hold SHIFT to see the sheet. FULL LEVEL, HALF / DOUBLE SEQ, COMPRESSOR, HALF / DOUBLE SPEED, FADER, REC QUANTIZE, RESAMPLE, SONG, TRIM SAMPLE (SHAPER), TIME CORRECT, PROJECT (menu: save, project slots, new project, clear pattern, clear automation track / pattern, undo). COUNT-IN, MIDI CONFIG and WARP are not in yet. Destructive ones ask twice; UNDO brings back the last change.
- Buttons: SEQ = TRACKS, SHIFT + SEQ = STEP EDIT, SAMPLE = the sound pages, SAMPLE SELECT = the card's samples, SHIFT + SAMPLE SELECT = sound slots.
- MIXTAPE: the loop has its own place (IN / OUT stay put; DATA slides the loop); pressing IN or OUT again locks it; SHIFT + DATA scrolls the view; fast DATA spins go further; REC LEVEL reaches its whole range in one turn (quarter-dB steps).
- MIXTAPE COMP + FX (right button while recording or before a take, or SHIFT + pad 5): K1 COMP, K2 AMOUNT (threshold +-12 dB), K3 SEND A (the mix into RACK send A's effect); curve, gain reduction meter.
- Record button lights: first try at lighting SEQ RECORD / SAMPLE RECORD (logged as TALLY).

## 0.9.25 — 6 Nov
- RACK on PAD FX: send A and send B each feed an effect you pick (DUB DELAY, REVERB, SPACE ECHO) with its settings on K2 / K3; the master slot shows TAPE + GLUE.
- Mixer: tabs show which send K3 sets (A or B, named by its effect); PUSH DATA flips it; the active send is the thick bar on each strip.
- MODEL: 8 instruments: ANALOG, 2-OP FM, CHORDS, MODAL plus VA + FILTER (drum & bass), WAVETABLE (house), WAVESHAPER (dubstep), NOISE (noise / ambience). No flag, no subtitle line, no big dot word; the page stays plain.
- Sound pages: one smooth curve through K1 / K2 / K3 replaces the three tiers, shaded 40% dots, 20% layers, 20% flow lines, 20% juice (breathes with the output level).
- Automation shows: recorded knob moves (step locks) drive the graphs and numbers while the pattern plays.
- MIXTAPE: left / right pick IN / OUT, DATA moves it (push = fine), middle plays / pauses; K1 HEIGHT, K2 LOOP (from the playhead, OUT follows), K3 ZOOM; the engine follows marker moves live (no restarts, no jammed playhead) and reports the true position; a real line waveform when zoomed in; SHIFT + PLAY saves (trimmed), ERASE twice deletes; MONITOR (left button) to hear level, pad and comp.
- CHOP opens the sampler LIBRARY (PAD FX no longer does).

## 0.9.24 — 6 Nov
- MODEL offers only the 4 instruments: ANALOG, 2-OP FM, CHORDS, MODAL (older sounds still play their model).
- Fix: a track's sub bass now follows its LEVEL (it stayed audible with the mixer fader down).
- Mixer: SHIFT + pad 9–16 solos a track.
- Recorder knobs act on the take only: K1 REC LEVEL, K2 PAD (0 to −40 dB), K3 COMP (OFF, GLUE, PUNCH, LIMIT), kept between sessions; a soft ceiling stops clipping.
- Before SAVE: K1 IN, K3 OUT, K2 LOOP (1/4 beat to 4 bars, loops from IN); DATA moves, DATA push = FINE (2-second view); SAVE writes the take trimmed.
- CHOP starts in MANUAL (MAN · 16 · 8 · BEATS); pad previews are thin line waveforms scaled to each slice; SHIFT + K3 HEIGHT removed.

## 0.9.23 — 6 Nov
- MIXTAPE recorder screen redesigned in FM-STEP's own UI language: title row and state chip like the sound pages, the wave as translucent layers around the head in a rounded card, the whole take as a slim strip, dot clock, meters. No reels or cassette (SUPA TAPE directions dropped).
- Pause while recording (paused time is not written) and while listening; listening transport on the screen buttons (−5 s · play/pause · +5 s, SHIFT 30 s), DATA jog 1 s (SHIFT 10 s) debounced into one seek; STOP ends listening.
- SLICE is a zoom trim: K1 IN, K2 OUT, K3 ZOOM down to single samples, the view follows the marker; SHIFT: PITCH, REVERSE, HEIGHT. Real sample columns from the engine (GZM); trims in frames.

## 0.9.22 — MIXTAPE, mixer level dots, the TAPE view removed (6 Nov 2026)
- MIXTAPE: tap SAMPLE RECORD to record the jam to the card (FMSTEP/MIXTAPE/take NNN.wav, 16-bit stereo 48 kHz, up to 20 minutes or what fits). The audio engine only copies the mix into a 21-second ring; a separate writer thread does all the card work, so a slow card can't cause a dropout. The WAV header is rewritten every second, so a crash still leaves a good take.
- The cassette view: reels that move the tape from one side to the other as the take grows, a dot-matrix counter, time left, card space and level. On stop: DELETE (twice) · LISTEN · SAVE on the screen buttons. A red counter stays in the top bar on every view while recording.
- LISTEN streams a take from the card (DATA jumps 5 s).
- The rolling TAPE view and JAM GRAB are gone. PAD FX now opens the LIBRARY: MIXTAPE takes (newest first), then FMSTEP/samples. For a take, K1 picks where the 16 seconds to chop start (the take's overview shows the window) and the middle button listens; PAD FX loads that stretch straight from the file (LOADAT).
- Mixer: each track has a column of level dots that rise and fall with what it plays (orange near the top), with a white peak dot that hangs for a second. The fader is a slim bar beside them.
- Choosing the 4 instruments: on the MODEL page each model shows which of the proposed four it would belong to (ANALOG, FM, CHORDS, DRUMS, or not in the 4); DATA push marks it KEEP (a lime ring on the model grid). The list is saved in FMSTEP/user/keepers.txt and written to app.log.
- The salmon colour is gone; lilac takes its place.
- Engine tests (offline, arm64 emulation): a 58 s take matches the output sample for sample (correlation 0.99999995, level exact); LISTEN plays it back exactly from any point and reports the end; LOADAT loads 16 s from 20.5 s into a take.

## 0.9.21 — the sampler: sequencing, BEATS, MANUAL, your own samples (5 Nov 2026)
- Into the sequence: a chop track (T8 to start, DATA in CHOP: OFF / T1–T8). Its notes play slices (note 36 = pad 1); SEQ REC + PLAY records pad hits onto it; MOTION and DRIFT apply to sequenced hits too.
- CHOP modes: 16 · 8 · BEATS (cut on the hits the engine finds) · MAN (move each slice's marker in SLICE with K1; starts from the slices you had).
- Your own samples: WAVs in FMSTEP/samples (any rate, mono/stereo, 16/24/32-bit, up to 16 s). A file is a loop to chop; a folder is a kit (one sound per pad). SHIFT + PAD FX switches JAM / CARD; DATA picks; PAD FX loads.
- SHIFT + PAD FX in CHOP saves the chop to the card as "chop 001.wav".
- MOTION: ONE SHOT · GATE · LOOP (repeats while held), replacing TAPE.
- Fixes from the 0.9.20 test: bar lines now reset on every PLAY (a 4-bar grab after a stop/start came out 16 s); a silent tape is never grabbed (GRABEMPTY), so a double PAD FX can't wipe your chops; pads with no slice stay silent.
- Engine tests: grab after restart the right length; WAV conversion (44.1k mono 24-bit → 48k stereo); onsets found within 5 ms; kit boundaries; SAVE; sequenced slices on the chop track; LOOP; recording a slice and hearing it on the next loop pass.

## 0.9.20 — FLUX part 2: the sampler, first build (5 Nov 2026)
- Rolling tape: the last 24 s of what you hear (after the effects, before MAIN VOLUME), always recording; bar lines are remembered while the sequencer plays.
- GRAB (PAD FX in TAPE): the last 1, 2 or 4 bars, cut exactly on the bar lines; pressed in the second half of a bar it waits for that bar to finish. The copy runs off the audio thread.
- CHOP: 16 slices (or 8 + 8 reversed) on the pads, 6 slice voices, ONE SHOT / GATE / TAPE motion, DRIFT (late, loose hits), pad pressure drags the slice (slower, tape wow), fader scrub, NOTE REPEAT + fader spins the reel with the low end.
- SLICE: start / end trims, pitch ±12, reverse, with a detailed zoom from the engine (GZ).
- TAPE / CHOP / SLICE screens are live, from engine level data (lows magenta, the rest lime).
- Engine test (offline, under arm64 emulation): slices played in order rebuild the grab (0.96 correlation, cut within 1 ms of the bar line), level within 0.8 dB, no added clicks.
- The PAD FX design preview is replaced by the real views; GRID and ROLL designs stay in the tests until the grid editor is built.

## 0.9.19 — FLUX design preview on the MPC (5 Nov 2026)
- PAD FX steps through the five FLUX part 2 and grid editor design screens (TAPE, CHOP, SLICE, GRID, ROLL), drawn in the style of Darren's references, so spacing can be judged on the real screen. Any other button goes back. GRID and the playheads follow the real pattern and transport; nothing records or edits yet.
- Spacing pass on all five screens.

## 0.9.18 — symmetrical DOTS, approve-once installer (5 Nov 2026)
- DOTS: columns grow up and down from the middle line by the same amount, so the matrix bounces symmetrically.
- Install FM-STEP.app: approve it once and keep it. It installs the newest build it finds: the one inside it, or a newer FM-STEP-<version>-card.zip (or unzipped folder) in Downloads. Card zips are plain files, so macOS doesn't block them. `tools/mac_app.py --card-zip DIR` writes the card zip.

## 0.9.17 — DOTS, quieter GLOBAL, visible intro, installer app (5 Nov 2026)
- DOTS: a third visualizer face (16 LEVELS: spectrum → FLOW → DOTS → pages). The mix as a 36 × 16 dot matrix, low to high, columns rising and falling with the level in the knob colours by frequency zone, with peak-hold dots.
- GLOBAL: no chip over the big BPM while turning a knob, and no repeated big value; a dot slides along the bottom instead.
- Intro: the first 0.9.16 test showed a 40 ms budget on the first launch (the full firmware check used the 5 s), so the moment was invisible. It now always plays at least 1.2 s (1.8 s when the launch is on time). INTRO_DONE logs draw and flush times.
- Install FM-STEP.app (tools/mac_app.py, icon in tools/icon): double-click to save the logs, clear the card, install and eject, with dialogs instead of Terminal.

## 0.9.16 — startup moment (5 Nov 2026, untested on hardware)
- Startup moment: the screen opens first and an animation plays while the sound engine, controls and session load: the track colours land on the loop line, the knob-colour hills rise, FM-STEP lights up dot by dot, and a playhead plays the loop across the screen and the 16 pads. It lasts at least 1.8 s and ends as soon as loading is done.
- Lighter type: small, label, body, value and title text back to Inter Medium (page names stay bold).
- Faster launch: the firmware check remembers a passed result (FMSTEP/state/firmware.cache) and only hashes the stock program again when its size, times or inode change. Saves ~2.4 s per launch (measured 2.44 s on 1.3.0.12). `firmware_check = full` in fmstep.conf turns it off. Two new recovery tests (27/27 pass).
- 5-second budget: the launcher records when it started; the startup moment shortens (and speeds up, to 2.5x) so FM-STEP is playable within 5 s of the launcher starting.
- `tools/card.sh` (or `make card`) for the hardware test loop on a Mac: build, save the card's logs to `test-logs/` with a timing summary, clear logs and launch state, copy the build, eject. Projects in `FMSTEP/user` are never touched.
- Startup timings in app.log: `STARTUP screen_ms dsp_ms surface_ms session_ms playable_ms` and `uptime`, to line up with the launcher and supervisor logs.

## 0.9.15 — first public beta (Nov 2026)
- Heavier small type for readability; graph flags sit below the graph labels.
- Public repo: MIT licence, install / controls / build / compatibility docs, reproducible `make release` (DSP from pinned upstream sources), interface GIFs.

## 0.9.13 — 5 Nov 16:46
- EQ: SHIFT + K1 / K3 move the low (40–400 Hz) and high (2–16 kHz) shelf frequencies, like the mid. FLOW shows the page and knobs.

## 0.9.12 — 5 Nov 14:32
- Screen buttons: left page down, right page up, middle flips to the view's other face. LOOP: hold = loop length (no flash), SHIFT + LOOP = patterns, ERASE + LOOP = clear chain.

## 0.9.11 — 5 Nov 14:07
- The knob flag on every page and visualizer; FLOW watercolour layer.

## 0.9.10 — 5 Nov 13:48
- FLOW visualizer (16 LEVELS twice).

## 0.9.9 — 5 Nov 13:39
- Loop line on every screen; all-tracks notes view next to the mixer; SHIFT + ERASE erase-all with undo.

## 0.9.8 — 5 Nov 09:47
- Mixer knobs; a different dot motion per page.

## 0.9.7 — 5 Nov 09:22
- EQ shows the track's own spectrum; the low kill also removes the sub; visualizer knob flags; ambient dot fields.

## 0.9.6 — 5 Nov 08:48
- Live spectrum (DSP FFT, 48 bands): behind the EQ, and the SPECTRUM visualizer.

## 0.9.1 – 0.9.5 — 5 Nov 07:40 – 08:36
- Partial screen updates (54 ms → a few ms), big page names, knob colours and watercolour washes, every view redesigned.

## 0.9 — 5 Nov ≈07:00
- New interface: drawing engine, live graphics on every page, dot-grid step view.

## 0.7.1 – 0.8.6 — 5 Nov (overnight)
- Gain staging, full-resolution reverb, pop fixes, 64 steps, EQ, resets, effect toggles, USB-C audio, reliability tests on hardware.

## 0.7 — 4 Nov ≈23:10
- 8-track sequencer, patterns, chains, recording, mutes.

## 0.5 – 0.6 — 4 Nov ≈18:00
- Plaits engines, dub layer, warmth and tape, fader effects.

## 0.4 — 4 Nov ≈13:50
- First sound: a four-operator FM voice.

## 0.1 – 0.3 — 3 Nov 21:32
- Safe launch from the SD card, supervisor and recovery; every recovery test passed on hardware.
