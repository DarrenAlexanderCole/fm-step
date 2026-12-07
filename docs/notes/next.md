# Next up

- **MIDI** (0.13.0 has MIDI IN + MIDI LEARN; still to do: MIDI clock sync in/out, channel-per-track, pitch bend / mod wheel, a USB keyboard straight into the USB-C port if IO_USB_ROLE says the port can be a host) (Darren, 4 Dec 2026: "add midi as something we should update for tomorrow"). Scope still to settle together: MIDI in (play and record tracks from a keyboard or controller), MIDI out / clock (sync with other gear), and which tracks listen on which channels.
- **EXPORT menu** (Darren, 4 Dec 2026). Get recordings, chops and samples out as a project, with automation:
  - Our own FM-STEP project folder: the project, its kit, and copies of every WAV it uses (MIXTAPE takes, chops), so it travels and survives deleting takes.
  - MPC .xpj (the 16 pads as an MPC program/project) as another export type.
  - Others to decide together (stems per track, chops as separate WAVs, MIDI file of the patterns).
- More FM-STEP-made kits (a second drum kit, percussion, one-shot bass and chord stabs) if FM-STEP DRUMS works out.
- On the device: check 0.12.4's SAMPLE SELECT (UP to / CARD, > MIXTAPE TAKES, opens on the takes after KEEP) and listen to the 0.12.3 MIXTAPE FX (TAPE, EQ, SUPAGLU).
- Still waiting: merge fm-step #13 and site #1; open a PR for feature/screen-usb.
