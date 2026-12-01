FM-STEP for MPC Sample  -  READ BEFORE USE
==========================================
Controls, build and source: the "fm-step" repository on GitHub.
Experimental release: it works, but expect rough edges.
Unofficial. Not affiliated with Akai or inMusic. Use at your own risk.
Supported stock firmware: 1.3.0.12 only. Any other firmware starts stock.
FM-STEP never flashes or modifies the MPC. It runs from RAM until power-off.

INSTALL
  The release card comes with HS Boot, the boot menu by Henry Skillz
  (autorun folder; MIT licence in autorun/boot). See READ-ME-FIRST.txt.
  1. Use a spare exFAT SD card (or back yours up).
  2. Copy everything in the zip to the root of the card, keeping the
     "autorun" and "FMSTEP" folders as they are.
  FMSTEP/ENABLE is already there: picking FM-STEP in the menu is your
  choice to run it. Delete ENABLE to switch FM-STEP off.

START
  Power on with the card inserted. HS Boot's menu appears. Turn the
  encoder or tap a pad to pick FM-STEP, push the encoder to start it.
  Pick Stock for the normal MPC software.
  (A card without the menu asks "Start FM-STEP?" instead.)
  If the MPC is connected to a computer by USB-C when it powers on, the
  card's autorun does not run: unplug the computer first, and plug it in
  once FM-STEP is running (USB-C carries audio both ways).

HELP
  SHIFT + 16 LEVELS: six pages of quick reference, any time. Screen
  buttons or - / + turn the pages; any other button closes it.

EXIT TO STOCK
  Press SHIFT + STOP, then STOP. FM-STEP stops playback, saves, and
  restarts the MPC (about 20 seconds). The boot menu comes back: Stock
  for the normal software, FM-STEP to return.
  For a faster hand-back without a restart (about 6 seconds, but the
  stock software sometimes switches the MPC off afterwards), set
  exit_mode = restore in FMSTEP/fmstep.conf.
  If FM-STEP crashes or freezes, the normal software is started
  automatically.

SWITCHING OFF
  Pick Stock in the menu, then switch off as usual. (POWER then B3 in
  this HS Boot build opens its text list instead of switching off.)

IF THE STOCK SOFTWARE CANNOT BE RESTARTED
  A red screen appears: press any PAD to reboot now, or push the DATA
  encoder to retry. With no input the MPC reboots after 60 seconds.

EMERGENCY RECOVERY (works even if the screen is frozen or black)
  1. Hold the POWER button until the MPC switches off.
  2. Remove the SD card.
  3. Power on. The MPC starts the normal software. Nothing on the MPC
     itself was changed, so no further steps are needed.
  4. To keep the card in without FM-STEP: on a computer, delete
     FMSTEP/ENABLE (or rename the "autorun" folder to "autorun-off").

AUTOMATIC SAFETY STOP
  After 2 failed starts in a row, FM-STEP disables itself and writes
  FMSTEP/DISABLED_BY_BREAKER.txt. Read FMSTEP/logs/, then create
  FMSTEP/ENABLE again to re-enable.

LOGS
  FMSTEP/logs/launcher.log   startup checks
  FMSTEP/logs/recovery.log   supervisor and stock-restore events
  FMSTEP/logs/app.log        FM-STEP application output
