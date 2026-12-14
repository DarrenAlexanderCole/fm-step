# Credits

FM-STEP is a groovebox app for the Akai MPC Sample, built by Darren Alexander Cole.

## How FM-STEP uses inspiration

FM-STEP is free, non-commercial software (GPL-3.0-or-later). It is a personal instrument first: a sampler, a synth and a sequencer for playing live, capturing ideas and flipping them. It is not sold, and nothing here is offered as a product.

Studying other instruments, and other people's work on the same hardware, is how it learns. The rules it keeps:
- **Credit what it learns from.** Everyone it draws on is named on this page.
- **No copied code, samples, firmware or artwork** except the open-source parts in [`THIRD_PARTY.md`](THIRD_PARTY.md), which are used under their licences and credited there.
- **Its own words and names.** Screens, controls and modes are named and written for FM-STEP.
- **Instruments built from public manuals.** Each instrument is written from scratch from its original's published user manual: what the controls do and how the sound behaves. No circuit, firmware or sample data is copied. The plan is to keep rebuilding them in FM-STEP's own way as we learn more about building instruments.

If you made something and see your idea in FM-STEP without credit here, please open an issue. It will be credited or changed.

## Inspiration

### People
- GwalaKeyz
- Mike Feedback
- Jsen Surreal
- Aleksey Malykh (am-mod)
- Killa Vic

### Instruments studied
Each of FM-STEP's instruments is a study of a classic, written from its user manual. The names and trademarks belong to their owners. FM-STEP is not affiliated with or endorsed by any of them.

| FM-STEP | Studied from |
|---|---|
| NERD | Nord Electro 7 organs (Clavia) |
| 99OB | Oberheim OB-X8 |
| THUD | Moog Minitaur |
| FBOX | Analogue Solutions Fusebox |
| SM23 (was DRUM) | Soma Laboratory Pulsar-23 |
| MOD26 | ARP 2600 |
| FM | Yamaha DX7 |
| WAVY | Groove Synthesis 3rd Wave |
| JUNE | Roland Juno-60 |
| SB37 | Moog Subsequent 37 |
| IMPAC | Arturia DrumBrute Impact |
| X999 | Jomox XBase 999 |
| HEXD | Erica Synths x Hexinverter HexDrums |
| FARM | Drum Farm (Eurorack module) |
| OPX8 | Yamaha MODX (its FM-X engine) |
| MFRK | Arturia MiniFreak |
| BS2 | Novation Bass Station II |
| NYMF | Dreadbox Nymphes |
| REV2 | Sequential Prophet Rev2 |
| SUP6 | UDO Super 6 |
| WPST | Cre8audio West Pest |
| OPSX | Korg opsix |
| BFRG | Erica Synths x Richie Hawtin Bullfrog Drums |
| STRX | Erica Synths SYNTRX II (after the EMS Synthi AKS) |
| JP08 | Roland JP-08 (the Jupiter-8) |
| LYRA | SOMA Laboratory Lyra-8 |
| the sampler | Native Instruments Maschine MK3's sampler, folded into FM-STEP's three-knob layout |
| the pads, CHOP, SAMPLE SELECT | the Akai MPC: the hardware's own buttons and the MPC way of chopping onto pads |

### Fellow MPC Sample projects
Many people are building their own software for the MPC Sample, and FM-STEP is one of them. These projects share ideas with FM-STEP. Most are common to samplers and grooveboxes in general. FM-STEP was built on its own, and no code was taken from any of them. They are credited because they work on the same instrument and some had these ideas first.

| Project | By | Ideas in common |
|---|---|---|
| [Melodee](https://github.com/keremimo/melodee-sample) and builds on it (hdslaveOS, Found OS, Tape Workshop) | Kerem Kiliç and others | 128 pads in 8 banks; chopping a sample on its hits, on beats or in equal parts (FM-STEP's MAKE); TRIM and KEYS screens |
| [Console](https://github.com/briwil/console-mpc) (from Console for Ableton Move) | briwil | a Mutable Instruments Clouds granular sound; sampling the input onto 16 pads (CATCH; FM-STEP's SAMPLE IN came out on 7 Nov 2026, three days before Console's first release); a tape recorder of the mix (FM-STEP's MIXTAPE came out on 6 Nov 2026) |
| [DFOS](https://getdfos.com/) | Damon Flores | chopping by equal parts, by level and by tapping pads while a sample plays (FM-STEP's RTS and MAKE); MONO / POLY voices; an FM instrument |
| [MaiaOS](https://github.com/rosen-wav/MaiaOS---Mpc-Sample-CFW) | Rosen | a six-operator DX7-style FM engine (FM-STEP's is written from the DX7 manual, not from Dexed); MONO / POLY sample voices; knob pickup |
| [am-mod](https://github.com/AlekseyMalykh/am-mod) | Aleksey Malykh | knob pickup; resampling a pad; a reference for the step sequencer and the card's autorun format (see `THIRD_PARTY.md`) |
| [EMBER-8](https://mpctoolkit.com/downloads/ember-8-hybrid-synthesizer-mod-for-akai-mpc-sample/) | mpctoolkit.com | FM, wavetable and granular synth engines |
| [KAOSAMPLE](https://github.com/omarhuertasllc-ops/kaosample-beta) | omarhuertasllc-ops | recording the MPC's own output; tape colour on the master |
| [mpc-minimod](https://github.com/ioma8/mpc-minimod) | ioma8 | automatic chopping on detected hits |
| [Tape Workshop](https://github.com/bsauce42/tape-workshop-mpc-sample) | bsauce42 | a web page over the USB cable for updates (FM-STEP's USB LINK) |

Knob pickup, MONO / POLY voices, choke groups, chopping by hits or in equal parts, and resampling are standard on samplers such as the MPC, the SP-404 and the Octatrack. These lists were last checked on 11 Dec 2026.

## Thanks
For listening to way too many conversations about how to make this:
- Kate Mytty
- Jerrold Goodman (Jayroll)
- Husani Lewis
- Mike Wilson
- 5D5K
- OMNI.SONO
- Doctor Igor
- Ben Olsen

## Collaboration
- Henry Skillz (Holla Back Entertainment): the release card boots into his HS Boot menu, used with his blessing

## Open-source components
- HS Boot by Henry Skillz (MIT licence)
- Plaits and Clouds reverb by Émilie Gillet / Mutable Instruments (MIT licence)
- Inter typeface by Rasmus Andersson (SIL Open Font License 1.1)

Full details and licence notices: [`THIRD_PARTY.md`](THIRD_PARTY.md).
