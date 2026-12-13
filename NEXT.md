# Next up

- **Digitakt sequencer ideas** (Darren, 13 Dec 2026; from `Instruments/Digitakt-User-Manual_ENG_OS1.54_260930.pdf`, ch. 10), one version each:
  1. **Trig conditions + FILL.** Hold a step, SHIFT + DATA: A:B (1:2 … 4:4), %, 1ST / NOT 1ST, PRE / NEI and their NOTs, FILL / NOT FILL. FILL is held for a fill (button to pick; maybe NOTE REPEAT + PLAY).
  2. **Retrigs.** A step rolls at 1/32, 1/24, 1/64 … with a velocity fade in or out.
  3. **Per-track length and speed.** Polyrhythms (12 against 16) and 1/2x, 2x tracks.
  4. **Sound locks.** One step plays another saved sound on the same track.
- **OGFM:** FM-STEP's own original synths, to be designed. A new one takes the next engine number (39 up) with `sound.InstFam` set to OGFM.
- **More REDUX instruments** as manuals come in: each goes in its own `dsp/inst_*.h`, `internal/sound/inst_*.go`, `cmd/fmstep/inst_*.go`, wired into the generated `WIRE:` blocks.
