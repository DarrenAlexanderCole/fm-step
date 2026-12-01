#!/bin/sh
# FM-STEP as an entry in HS Boot, the boot menu by Henry Skillz
# (https://github.com/Holla-Back-Entertainment/hs-boot-loader, MIT).
#
# HS Boot has already stopped stock and runs this in the foreground (see its
# docs/IMPLEMENTING.md, "native entry"). FM-STEP's own launcher is run unchanged
# from a RAM folder laid out as <card>/autorun/mods/FM-STEP, with the card's FMSTEP
# folder linked in, so it finds its files and knows stock is already stopped.
#
# Exit 100 = stock was started (by FM-STEP's supervisor or by this script).
# Exit to Stock inside FM-STEP restarts the MPC, which brings HS Boot's menu back.
CARD="${HSBOOT_DIR%/autorun}"
T=/tmp/fmstep-hsboot
L=/run/hs-boot/fmstep-entry.log
log() { echo "$(date '+%F %T') fm-step entry: $*" >> "$L" 2>/dev/null; }
stock() { systemctl is-active --quiet ac50.service || systemctl start ac50.service; exit 100; }

rm -rf "$T"; mkdir -p "$T/autorun/mods/FM-STEP" || stock
ln -s "$CARD/FMSTEP" "$T/FMSTEP"
cp "$HSBOOT_OS_DIR/launch/autorun.sh" "$T/autorun/mods/FM-STEP/autorun.sh" || stock
log "card=$CARD: running FM-STEP's launcher"
sh "$T/autorun/mods/FM-STEP/autorun.sh"

i=0
while ! systemctl is-active --quiet fmstep-supervisor && [ "$i" -lt 20 ]; do sleep 0.5; i=$((i + 1)); done
if ! systemctl is-active --quiet fmstep-supervisor; then
    log "FM-STEP did not start (see FMSTEP/logs/launcher.log): stock"
    stock
fi
log "FM-STEP running"
while systemctl is-active --quiet fmstep-supervisor; do sleep 1; done
log "FM-STEP ended"
stock
