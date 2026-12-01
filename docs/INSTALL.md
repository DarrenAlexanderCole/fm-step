# Installing FM-STEP

FM-STEP runs **from the SD card**, next to the stock MPC Sample software. It never flashes or changes the MPC: it is copied into RAM at start-up and is gone after power-off.

The release card starts with **HS Boot**, the boot menu by Henry Skillz ([hs-boot-loader](https://github.com/Holla-Back-Entertainment/hs-boot-loader), MIT). You pick FM-STEP or Stock there each time you power on.

> **v0.10.1 is an experimental release.** It works, but expect rough edges. Use a spare card or back yours up.

## You need

- An Akai MPC Sample on stock firmware **1.3.0.12** (see [COMPATIBILITY.md](COMPATIBILITY.md)). On any other firmware FM-STEP refuses and the stock software starts.
- An exFAT SD card, ideally a spare one.
- `fm-step-0.10.1-experimental-mpc-sample-1.3.zip` from the Releases page, or your own build (see [BUILD.md](BUILD.md)).

## Steps

1. Check the download: `shasum -a 256 fm-step-0.10.1-experimental-mpc-sample-1.3.zip` must match the `.sha256` file.
2. Unzip and copy **everything** to the **root** of the SD card: `READ-ME-FIRST.txt` and the folders **`autorun`** and **`FMSTEP`**. (Updating an older FM-STEP card: merge the `FMSTEP` folder to keep your projects in `FMSTEP/user/`.)
3. macOS only: remove the hidden `._` files Finder adds, then eject properly:
   ```sh
   dot_clean /Volumes/<CARD>
   sync; diskutil unmount /Volumes/<CARD>
   ```
4. Insert the card into the MPC and power on. HS Boot's menu appears. **Turn the encoder or tap a pad** to pick **FM-STEP**, then **push the encoder** to start it. **Stock** starts the normal MPC software. In the Records theme, SHIFT + encoder switches between the Records and SD Card looks.
5. If the MPC is connected to a computer by USB-C when it powers on, the card's autorun doesn't run: unplug the computer first. You can plug USB-C in once FM-STEP is running, for audio in and out.

`FMSTEP/ENABLE` is already on the card: picking FM-STEP in the menu is your choice to run it.

The first time, a HELP screen opens: six pages of quick reference (screen buttons or − / + turn the pages, any other button closes it). **SHIFT + 16 LEVELS** brings it back any time. Your projects and sounds are saved on the card (`FMSTEP/user/`), every 30 s and on exit. MIXTAPE recordings go to `FMSTEP/MIXTAPE/`; put your own WAVs in `FMSTEP/samples/` to chop them.

## Leaving FM-STEP

- **SHIFT + STOP, then STOP**: saves and restarts the MPC (about 20 s). HS Boot's menu comes back: Stock for the stock software, FM-STEP to return. (For a faster hand-back without a restart, about 6 s, set `exit_mode = restore` in `FMSTEP/fmstep.conf`; the stock software sometimes switches the MPC off after it.)
- If FM-STEP crashes or freezes, the supervisor brings the stock software back by itself.

## Switching off

In the menu, press **POWER**, then **B3** to confirm. Or pick **Stock** and switch off as you normally would. (Fixed in HS Boot by Henry Skillz for 0.10.1; on 0.10.0, POWER then B3 opened the text list instead, so use Stock there.) Holding POWER until the MPC turns off is always safe once your session is saved.

## Turning it off / removing it

- Delete `FMSTEP/ENABLE` (FM-STEP stays off, your projects stay), or delete the `autorun` folder (no menu, the MPC starts as normal), or delete both folders.
- Emergency, even with a frozen or black screen: hold **POWER** until off → remove the card → power on. Nothing on the MPC itself was changed.

## Adding other OSes to the menu

HS Boot can hold other community OSes next to FM-STEP: each goes in its own folder in `autorun/os/`. See HS Boot's [README](https://github.com/Holla-Back-Entertainment/hs-boot-loader#set-up-your-sd-card) and its [community catalogue](https://github.com/Holla-Back-Entertainment/hs-boot-loader/blob/main/docs/COMMUNITY-OS.md). Those are separate projects with their own licences and firmware requirements; FM-STEP doesn't ship or support them.

More: [RECOVERY.md](RECOVERY.md) (all recovery layers and the automatic safety stop) and the logs in `FMSTEP/logs/` (launcher, recovery, app). Please attach them to any issue you report.
