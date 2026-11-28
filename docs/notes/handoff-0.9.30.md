# FM-STEP handoff, 0.9.30 (27 Nov 2026)

Read `handoff-0.9.29.md` first (workflow, safety rules, architecture). This note covers what changed.

## Where things are now
- Darren's local project: `~/Documents/SUPA DEV/FSM27` (a clone of `DarrenAlexanderCole/fm-step`, branch `dev-0.9.30`, every tag up to v0.9.30). Work continues there.
- GitHub `main` is still at 0.9.24 + the licence commit. The repo could be cloned without signing in on 27 Nov (public?) — Darren wanted it private until launch: check.
- The engine builds on the Mac's Linux VM from `dsp/build.sh` (fetches the pinned Plaits/Clouds/stmlib; ~20 s). An unchanged rebuild renders bit-identical audio to the shipped binary (the binaries differ in bytes only).

## 0.9.29 test results (Nov 9-12 + 27 Nov)
- 16 launches, ~5 h. 0 xruns, launch ~1 s, MIXTAPE drops=0.
- 6 heartbeat_timeout kills. Each came right after card I/O on the UI loop: SAMPLE SELECT (smpScan read every take's header), the browser's right button (WAV header + peaks), or the 30 s autosave (fsync) while MIXTAPE wrote. Two cut takes off (029, 038: headers valid, ~0.5 s short).
- Nov 11, twice: stock started after EXIT_TO_STOCK, then its PID went to 0 ~1 s later; the MPC was powered off. Unanswered: did the screen go black?
- USB: the phone (iPhone) read FM-STEP's USB stream for only ~29 s (Nov 9; usb_frames stayed at 336 otherwise). usb_level was already 0 (-24 dB) and Darren still found the recording very hot.

## 0.9.30 (built 27 Nov, not yet on hardware)
- cardio.go: background cache for WAV lengths / peaks / folder lists + coalescing background writer. freeze.go: FREEZE + stacks at 1.5 s. mixtape_repair.go. iomon.go + iocheck.go: OUTPUT CHECK. Engine: USB level -40..0 dB, UL / USB_STREAM lines, usb_peak_db in STATS. GLOBAL: USB meter.

## Next (0.9.31)
1. Read the 0.9.30 logs: any FREEZE stacks; IO_* lines from the OUTPUT CHECK steps (IOCHECK_STEP n marks each step).
2. Routing Darren asked for: headphones always on and following MAIN VOLUME; when the rear outs are plugged in, sound only from headphones + rear outs, never the speaker. Use the switch / control the check finds.
3. USB: from STATS usb_peak_db and USB_STREAM vs how hot the iPhone recording sounds, decide between a lower default, a limiter on the USB copy, or telling the phone app's input gain.
4. Then Darren's list in handoff-0.9.29 §8.

## 0.9.31 (27 Nov, built after the 0.9.30 test)
- 0.9.30 on hardware: no freezes (31 min), takes repaired, OUTPUT CHECK not run but the startup log listed the codec controls: Headphones Jack, Line Out Jack, Builtin Speaker Switch, TRS Switch, Builtin Microphone Switch, Playback Volume. Input devices: event1 "I2S Headphones" (SW_HEADPHONE_INSERT), event2 "I2S Line Out Jack" (SW_LINEOUT_INSERT). The iPhone never read the USB stream.
- Darren's rules: speaker only when nothing is in headphones or rear outs. SAMPLE IN must record the rear input or the phone (it recorded only the mix).
- 0.9.31: ioroute.go (speaker + input switches), sampin.go (INPUT list, meter, GAIN, MONITOR), dsp/audioin.h + audioin_dev.h (capture threads, I2S at 48k, UAC2 at its rate via UsbResampler). The capture side is untested on hardware: check INSTATE lines.
- Next: 0.9.34 instruments (tracks 1-8 fresh: ADDITIVE, SUBTRACTIVE, BASS, NOISE, GRANULAR, MONO SYNTH, FM SYNTH, WAVETABLE; page 1 INSTRUMENT, an OSCILLATOR page, an LFO page; MODEL page and old names gone). Open: keep a backup of the old project (recommended yes); GRANULAR as Plaits' grain sounds or true granular from samples.

## 0.9.32 (27 Nov, after the 0.9.31 test)
- 0.9.31 on hardware: speaker routing fine; SAMPLE IN from MIX, REAR, MIC and USB-C all worked (INSTATE data; iPhone over USB at 44.1 kHz). Darren: good mic levels.
- Darren found: STOP STOP left sampler playback going; ENV/TRIM/TUNE navigation clashed with the OUT marker (his fix: K1 IN, K3 OUT, DATA zoom, SHIFT+DATA fine, buttons for pages); DATA push on the INPUT list started recording; no activity on MUTE pages; SHIFT+SAMPLE RECORD unreliable; USB to iPhone crunchy and low.
- The iPhone clip (IMG_1954.MOV, Camera app) peaked at -38..-47 dBFS = usb_peak_db in STATS: USB LEVEL was -40 dB. Only ~745 distinct sample values in 12 s: the crunch is the quiet signal made loud. 0.9.32 raises it once to -6 dB. If it is still crunchy at a healthy level, look at the iPhone app's own processing next (try Voice Memos / GarageBand).
- Engine unchanged from 0.9.31 (same fmstep-dsp).

## 0.9.33 (28 Nov, after the 0.9.32 test)
- 0.9.32 on hardware: K1/K3 trim fine; DATA zoom glitchy; USB-C sampling had "feedback flutter static"; USB out to the iPhone very crunchy.
- Causes found: (1) USB copy through SafeClip (knee 0.7 = -3 dBFS) with the mix hot before MAIN VOLUME; (2) UsbThread and InThread at normal priority with an 8 ms gadget buffer: B13 001.wav had clicks every ~220 ms + 35 gaps of 8-17 ms; (3) TRIM peaks read from the card per zoom step and normalised per view.
- The resampler (usb_resampler.h) tested clean offline: 1 kHz through 48k->44.1k with 100 ppm drift, THD+N -82.6 dB; SAMPLE IN's 12-frame pulls with drift up to 0.2 %: steady, no jumps.
- Fixes: UsbLimit (look-ahead limiter), SCHED_FIFO 55 for USB / input threads, USB echo guard while sampling USB-C, padAudio in cardio.go for TRIM. New STATS fields: usb_limit_db, in_xruns.

## 0.9.34 (28 Nov, after the 0.9.33 test)
- Test results: rear sampling clean, TRIM zoom good. USB-C sampling crackles (worse heard with MONITOR + MAIN VOLUME up), playhead runs after STOP, pop opening SAMPLE IN, PRECDONE x8 at the 20 s limit, stock restore after exit failed again (STOCK_PID_CHANGED -> SYSTEM_STOPPING).
- Analysis (clicks = 3rd difference > 12x local median, events 1 ms apart merged): B15 USB 393 in 15.8 s (24.9/s), bursts at 6.3-7.5 ms; B16 rear 17 in 8.2 s; HF (20-24 kHz) crest 38 vs 16: impulsive. Click positions mod 12 are flat, so not dropped audio blocks (B13 on 0.9.32 had a peak at 0 = dropped blocks). in_xruns=0, usb_skips=0. 288 frames at 44.1 kHz = 9 x 32 (capture) = 6 x 48 (USB out): the suspicion is the gadget when both periods land together; 0.9.34 asks for 92-frame capture periods and saves the raw capture to FMSTEP/logs to settle it.
- Engine now builds in the cloud container: apt g++-aarch64-linux-gnu + qemu-user-static, `CXX=aarch64-linux-gnu-g++ STRIP=aarch64-linux-gnu-strip sh dsp/build.sh`; renders run under qemu (75 s for demo-warm). Its 0.9.33 build differs from the Mac VM's at -73 dB (compiler float order), so the bit-identical check is now against the container's own 0.9.33 build (/tmp/base33.wav).
- Instruments (INSTRUMENT page, LFO + OSCILLATOR pages) wait for mock-ups and two answers: keep the old sounds as a backup? GRANULAR as Plaits grains or from samples?

## 0.9.35 (28 Nov, after the 0.9.34 test)
- B05 raw (44.1 kHz, from the gadget, untouched): 164,956 frames, 31 % exact zeros. Zero runs >= 20 frames start at 0.92 s and repeat every 1024 frames (1019-1060, a sawtooth of lengths 250-450). 1024 frames at 44.1 kHz = iOS's default 23 ms IO buffer: the phone's audio cycle comes up short. Not the MPC: no xruns, raw is before any processing. B13 (0.9.32) shows the same pattern from 6.26 s; B15 (0.9.33) has none.
- in_rate 43,800-44,120 (output side 44,121 over the same 10 s): the phone runs ~-0.4 %. UsbResampler err gain 0.002 gave at most -0.2 % (in_adj_ppm -1,765), so fill fell to 5 and emptied (in_under 3). Input resampler now kp 0.05, lim 2 % (output resampler unchanged). Harness (/tmp/intest) reproduces the old failure (fill 10, unders) and the fix (fill 1,731..2,193 at -0.5 %).
- Exit black screen: failures 13:09, 13:50 (0.9.30), 19:03 (0.9.32), 19:41 (0.9.33), 20:17 (0.9.34); good: 14:48 (0.9.31), all 0.9.29. Not USB or codec writes (0.9.30 sessions had neither). The card's 151 WAVs all have correct headers. Supervisor unchanged since 0.9.29. Next log should carry exit-journal-*.txt.
- Open questions for Darren: which iPhone app played (a DAW with input monitoring?), and does a Mac as the USB source show holes.

## 0.9.36 (28 Nov, after the 0.9.35 test)
- B07 001 raw: 2.3 s, 26.8 % zeros (holes, in_gap_pct 37). B07 002 raw: 17.4 s, no holes, but splices (jumps of 3-6k LSB with no zeros) in some seconds; HF (>16 kHz) crest 148 vs 13.5 for B16 rear. Event spacing 4.9 / 9.9 / 19.9 / 24.9 ms = multiples of the 5 ms audio period. No repeated (stale) 16-frame windows in any raw take. Phone camera recordings of the MPC's USB out also distorted (Darren).
- Theory: SCHED_FIFO 60/55 above the IRQ threads (50 by default where IRQs are threaded). Lowered to 45/47. IO_RT_THREADS will show whether the USB controller's IRQ is a thread and at what priority; if the kernel is not threaded, this theory is out and the next suspects are the link itself (power over USB-C: extcon DCP vs SDP; cable) - the control test is stock firmware with the same iPhone.
- Exit: 0.9.35 run died in Verify (STOCK_PID_CHANGED 475 -> 0, then STOCK_NOT_READY_YET until SYSTEM_STOPPING 20 s later). stock.Controller.OnDied -> dumpJournal at that moment.

## 0.9.36 test result (28 Nov, 00:29 ET): USB-C FIXED
- Darren: sampling from the iPhone clean, and the MPC -> iPhone recording clean. Raw takes B01 / B02 / B08: no holes (0.0 % zeros), HF crest 22-29 (B07 002 was 148), in_under 0 while streaming. So the cause was FM-STEP's SCHED_FIFO 60/55 threads above the PREEMPT_RT kernel's irq/30-dwc3 (FIFO 50). Kernel: 6.12.60-imb-rt13 PREEMPT_RT, UDC fcc00000.usb high-speed. Keep every FM-STEP RT thread under 50.
- Exit black screen, from exit-journal / stop-journal: the stock program starts, prints "*** delay for 2 s", and systemd immediately queues poweroff.target: the stock program itself powers the MPC off ~6 s after it starts. Not new: the same happened on 11 Nov twice (0.9.2x). Unknown trigger (no reason printed). Next: log /sys/class/power_supply at start and at exit; consider exiting by a clean reboot with a one-shot "stay stock" flag instead of restarting ac50 in place.
