# On-device test plan (firmware 1.3.0.12)

Run in order. Record result, date, and attach `FMSTEP/logs/*` for each.
Stop at the first failure. Back up the SD card first.

## A. Assumptions to confirm before anything else

| # | Check | How |
|---|---|---|
| A1 | Firmware 1.3.0.12 | SHIFT + PAD 8 (MIDI Config), top right |
| A2 | Stock boots with no SD | Power on without card |
| A3 | Runner shows our prompt and runs `autorun.sh` as root | Install package, no ENABLE: `launcher.log` shows `STAY_STOCK reason=NOT_ENABLED` |
| A4 | Hashes match | With ENABLE: `launcher.log` shows `FIRMWARE_OK version=1.3.0.12` |
| A5 | `/run` is executable, `systemd-run` with `ExecStopPost` + `WatchdogSec` accepted | `SUPERVISOR_STARTED`, then `SUPERVISOR_START` in `recovery.log` |

## B. Recovery tests (stub app; set mode in `FMSTEP/stub_mode.txt`)

| # | Spec item | stub_mode.txt | Expected |
|---|---|---|---|
| B1 | Normal exit to stock | `ok 30s` | Screen dark ~30 s, stock returns, `STOCK_RESTORED`; pads, audio, USB work in stock |
| B2 | Exit during audio playback | (Phase 3 app) | Pending FM app |
| B3 | Application crash | `crash 30s` | Restart once, crash again → stock; `crash_count=2` |
| B4 | Application freeze | `freeze 30s` | `heartbeat_timeout` ×2 → stock |
| B5 | Supervisor crash | `killsup 30s` (stub SIGKILLs the supervisor) | `RESTORE_SH STOCK_STARTED`, stock returns |
| B6 | Invalid SD card | edit 1 byte of `FMSTEP/bin/fmstep-app` | `HASH_MISMATCH`, stock untouched |
| B7 | Missing files | delete `FMSTEP/bin/fmstep-supervisor` | `MISSING:...`, stock untouched |
| B8 | Repeated startup failures | `crash 2s`, boot twice | ENABLE removed, `DISABLED_BY_BREAKER.txt`; 3rd boot stock |
| B9 | Forced power-off | `run`, hold POWER during the dark startup | Next boot: stock; then `PREVIOUS_LAUNCH_UNFINISHED` counted |
| B10 | Failed stock restart | needs a way to make ac50 fail (TBD on device) | Recovery screen, pad → reboot |
| B11 | SD removed while running | `run`, pull card | Stock returns within ~5 s |
| B12 | Emergency procedure | any | Hold POWER, remove SD, power on → stock |
| B13 | Stock services after return | after B1 | Compare `SERVICES_BEFORE` list with `systemctl list-units` (via SSH) |

Results go into `COMPATIBILITY.md`.

## C. Feature tests, 0.11.x (2 Dec 2026)

Each line: what to do, then what should happen. Send `app.log` after.

| # | Test | Expected |
|---|---|---|
| C1 | Track 10: PAD BANK in the play view, the sampler and PAD MUTES | the banks page A–H; the track stays; the header reads SAMPLES · BANK X |
| C2 | Mute group 1 on a bank A pad and a bank C pad of the same track | each cuts the other; a pad in group 1 on another track does not |
| C3 | Pad mute / solo on bank B (MUTE to PAD MUTES, PAD BANK, pad) | that pad drops out of the pattern; other banks play |
| C4 | SAMPLE IN → left (RTS), K3 SNAP 1/16, tap along to a loop | slices land on the 1/16 grid; the line shows bars, beats, steps |
| C5 | K3 SNAP to OFF, same | slices start exactly where tapped |
| C6 | STOP during an RTS take | the take ends and is cut, as left does (log: RTS_STOP) |
| C7 | A pad with a sound: CHOP → TRIM → left, tap pads while it plays, left | slices on the pads tapped (log: PRTS_START / PRTS_DONE) |
| C8 | Leave, come back: TRIM → left on the same pad | the same points show |
| C9 | DATA to slice 2, SHIFT + middle, PAD BANK, a pad | that pad plays slice 2 |
| C10 | ERASE + a pad in that view | the pad empties, the point stays (grey) |
| C11 | SHIFT + right | all slices in order from pad 1 of the bank on screen |
| C12 | Exit (SHIFT + STOP), start again, TRIM → left | the points are still there (kit) |
| C12a | While RTS on a pad plays, hit the playing slice's pad again (and again) | it plays that slice again from its start each time; another pad then cuts a new slice |
| C12b | Kept slices: hit a pad holding one, turn K1, then K3 | the slice plays; its start moves (the slice before ends there too); K3 moves its end (the next slice's start, or the last slice's end) |
| C12c | **0.11.5** TRIM → left, pad 1, then pads 2, 3, 4 as it plays; let it run to the end | slices 1–4; at the end it stops, the view stays, the slices are kept |
| C12d | Pad 1 again, then pad 2 later than before | it all plays from the top; slice 2 now starts where you tapped; slices it played past are gone |
| C12e | While a slice plays, K1, then K3 | that slice's start / end move (linked to the neighbours); the pads follow when it stops |
| C12f | DATA up / down | the wave zooms (2x...32x) on the playhead; K1 / K3 get finer |
| C12g | Cut on through pad 16 | bank B comes up by itself; its pad 1 takes the next slice |
| C12h | Stopped: tap an empty pad; then ERASE + LEFT | the slices stay (it says so); then they clear |
| C12i | **0.11.6** SNAP 1 BAR: pad 1, then pad 2 early in the bar, then pads 3, 4 | pad 2 cuts at the bar behind (or where tapped), never ahead; pads 3, 4 cut; it stops at the end |
| C12j | Stopped: ERASE + pads 1 and 2, then pad 1 | pad 1 takes slice 1 back and plays from it |
| C12k | **0.11.7** Cut 4 slices, then jam: pads 1, 3, 2, 4, 1, 1... while it plays | each plays from its own start; no start point moves (the marks on the screen stay put) |
| C12l | While slice 1 plays on past slice 3, tap an empty pad | a new slice there; slices 2 and 3 stay |
| C12m | ERASE + pad 2 (playing or not), then tap pad 2 while the sound plays | its mark goes, then comes back where you tapped |
| C12n | Hit pad 3, SHIFT + middle (it says SEND SLICE 3 (A03)), PAD BANK to H, a pad | that pad plays slice 3; pad 3 still has it |
| C12o | **0.11.8** Hit a slice's pad, DATA to zoom while it plays | the view stays on that slice (no riding the playhead) |
| C12p | SHIFT + DATA | zooms and FOLLOW shows: the view rides the playhead |
| C12q | Turn K1 a click, then DATA, then PUSH (hit the pad between to hear it) | START grabbed (bright, START [DATA]); DATA moves it a pixel a click; PUSH sets it and plays the slice from there |
| C12r | PAD BANK through the banks in the RTS screen | the little pads show every sound on that bank (dim), the slices bright; the bank strip lights B, C... where there are sounds |
| C12s | **0.11.9** RTS on a drum loop: zoom in (DATA) on a hit | the wave is the real audio: sharp attacks; close in, a line through the samples; the height doesn't jump as you zoom |
| C13 | **TEMPO**: hold TAP TEMPO + DATA | 1 BPM a click; the panel shows it |
| C14 | **TEMPO**: hold TAP TEMPO + SHIFT + DATA to 120.84 | 0.01 a click (0.1 turned fast); panel, header, RACK read 120.84 |
| C15 | **TEMPO**: play a pattern at 120.84, save, exit, start again | the tempo is still 120.84; the pattern runs at it (MIXTAPE take length checks it) |
| C16 | HALF / DOUBLE SPEED (SHIFT + pad 6 / 7) at 120.84 | 60.42, then back to 120.84 |
| C17 | **0.12.0** MPC on the Mac by USB-C, FM-STEP running: GLOBAL › USB LINK, PUSH | the row reads 192.168.155.1:8080 |
| C18 | On the Mac: System Settings › Network | an MPC / USB network entry, connected, 192.168.155.x |
| C19 | On the Mac: open http://192.168.155.1:8080 in Safari or Chrome, then make the window full screen | the MPC screen, live; turn a knob and it follows; the corner shows ~20–30 fps; **0.12.1** sharp at every size |
| C20 | Play a pattern with the page open for 5 minutes | no clicks or dropouts in the sound; STATS xruns stay 0 |
| C21 | Zoom: Share Screen › that browser window; microphone: MPC Sample (Original Sound on) | the screen and the sound arrive together |
| C22 | GLOBAL › SCREEN TO USB, PUSH again | OFF; the page says "waiting for FM-STEP" |
| C23 | **0.12.1** http://192.168.155.1:8080/logs | the card's logs, newest first; "end" shows the last lines; Download all gives a zip |
| C24 | /update: drop the next release zip, Install | a list of changed files and FMSTEP/backup/<time>-pre-<version>; Restart FM-STEP restarts; after picking FM-STEP the intro shows the new version |
| C25 | /update: drop any other zip | "Not installed: …"; nothing on the card changes |
