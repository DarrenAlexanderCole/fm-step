#!/usr/bin/env python3
"""Build the FM-STEP experimental release card: HS Boot (Henry Skillz's boot menu) with FM-STEP as an entry.

Card layout (firmware 1.3.0.12), unzip to the root of an exFAT SD card:

  autorun/                HS Boot, built from its source at a pinned commit (MIT, LICENSE + NOTICE in boot/). Its
                          cover art is trimmed to what this card shows (Stock's cover; FM-STEP brings its own):
                          the covers for other community OSes and their catalogue are left out
  autorun/os/fm-step/     FM-STEP's entry: os.json, start.sh, cover, label, launch/autorun.sh
  FMSTEP/                 FM-STEP itself (binaries, licence, README); ENABLE is present because picking
                          FM-STEP in the menu is the opt-in
  READ-ME-FIRST.txt

Inputs: a card from tools/package.py (its autorun/autorun.sh becomes the entry's launcher; its autorun.json and
autorun.check are not used: HS Boot's take their place) and a checkout of hs-boot-loader at --loader-commit.
"""
import argparse, hashlib, json, os, platform, shutil, subprocess, sys, tempfile, time, zipfile

HERE = os.path.dirname(os.path.abspath(__file__))
SRC = os.path.dirname(HERE)

README = """FM-STEP {version} - experimental release for the Akai MPC Sample (firmware 1.3.0.12)
with HS Boot, the boot menu by Henry Skillz

THIS IS EXPERIMENTAL. Use a spare SD card. Save your MPC projects first.

Install
  1. Check your MPC Sample is on firmware 1.3.0.12 (Settings).
  2. Use a spare exFAT SD card. Copy everything in this zip to the card root,
     keeping the autorun and FMSTEP folders as they are.
  3. Eject the card properly, put it in the MPC Sample and power on.
  4. HS Boot's menu appears. Turn the encoder or tap a pad to pick FM-STEP,
     then push the encoder to start it.

Help
  SHIFT + 16 LEVELS opens a quick reference in FM-STEP (it opens once by
  itself the first time).

Leaving FM-STEP
  SHIFT + STOP, then STOP again to confirm. FM-STEP saves your session, the
  MPC restarts and HS Boot's menu comes back. Pick Stock there for the normal
  MPC.

Switching off
  In the menu, press POWER, then B3 to confirm. Or pick Stock and switch off
  as usual.

If something goes wrong
  Hold POWER until the MPC turns off, take the card out, and power on: the MPC
  starts as normal. Nothing on the MPC itself is changed. FM-STEP's logs are in
  FMSTEP/logs on the card.

More: FMSTEP/README.txt, and https://github.com/DarrenAlexanderCole/fm-step
HS Boot: https://github.com/Holla-Back-Entertainment/hs-boot-loader
(MIT licence, autorun/boot/LICENSE.txt and NOTICE.txt)
"""


def run(cmd, cwd, env=None):
    print("+", " ".join(cmd), flush=True)
    subprocess.run(cmd, cwd=cwd, env=env, check=True)


def build_loader(src, commit, cc, prebuilt=None):
    head = subprocess.run(["git", "rev-parse", "HEAD"], cwd=src, capture_output=True, text=True, check=True).stdout.strip()
    if head != commit:
        sys.exit(f"hs-boot-loader at {src} is {head}, expected the pinned {commit}")
    if subprocess.run(["git", "status", "--porcelain", "--untracked-files=no"], cwd=src,
                      capture_output=True, text=True).stdout.strip():
        sys.exit(f"hs-boot-loader at {src} has local changes; the release uses it unchanged")
    work = tempfile.mkdtemp(prefix="hsboot-")
    arch = subprocess.run(["git", "archive", commit], cwd=src, capture_output=True, check=True).stdout
    subprocess.run(["tar", "-x", "-C", work], input=arch, check=True)
    apply_patches(work)
    if prebuilt:  # the same pinned loader, its binaries taken from an earlier release card (no aarch64 glibc compiler here)
        os.makedirs(os.path.join(work, "out"), exist_ok=True)
        with zipfile.ZipFile(prebuilt) as z:
            for name in ("hsboot", "hs-menukey.so", "hsrecords"):
                dst = os.path.join(work, "out", name)
                open(dst, "wb").write(z.read("autorun/boot/" + name))
                os.chmod(dst, 0o755)
        print("+ loader binaries from", prebuilt, flush=True)
    else:
        env = dict(os.environ, CC=cc)
        run(["sh", "build.sh"], work, env)
    run([sys.executable, "tools/make_card.py", "--layout", "1.3", "--theme", "records"], work)
    return os.path.join(work, "out", "card-1.3-records")


# FM-STEP's fixes to HS Boot, applied to the pinned source before it is built (so its pins cover them). Each one
# is also sent to Henry Skillz; drop it here once his loader has it and HSBOOT_COMMIT moves past it.
PATCHES = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "launcher", "hsboot", "patches")


def apply_patches(work):
    if not os.path.isdir(PATCHES):
        return
    for name in sorted(os.listdir(PATCHES)):
        if name.endswith(".patch"):
            run(["patch", "-p1", "--forward", "--batch", "-d", os.path.join(work, "src", "boot"),
                 "-i", os.path.abspath(os.path.join(PATCHES, name))], work)


# What stays of HS Boot's boot/ folder besides the program files: its licences and notices, and the one cover
# this card displays. A missing cover is drawn as a text label by the loader, so nothing else is needed.
KEEP_ART = {"stock.png"}
DROP_BOOT = {"COMMUNITY-OS.md"}


def trim_loader(out):
    art = os.path.join(out, "autorun", "boot", "art")
    for name in sorted(os.listdir(art)):
        p = os.path.join(art, name)
        if name not in KEEP_ART:
            shutil.rmtree(p) if os.path.isdir(p) else os.remove(p)
    for name in DROP_BOOT:
        p = os.path.join(out, "autorun", "boot", name)
        if os.path.exists(p):
            os.remove(p)
    for need in ("LICENSE.txt", "NOTICE.txt", "STB-LICENSE.txt", "hsboot", "hsrecords", "hs-menukey.so", "boot.sh", "back.sh"):
        if not os.path.exists(os.path.join(out, "autorun", "boot", need)):
            sys.exit(f"HS Boot card lacks boot/{need}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--version", required=True)
    ap.add_argument("--fmstep-card", required=True, help="output folder of tools/package.py")
    ap.add_argument("--loader", required=True, help="hs-boot-loader checkout")
    ap.add_argument("--loader-commit", required=True)
    ap.add_argument("--cc", default="gcc" if platform.machine() in ("aarch64", "arm64") else "aarch64-linux-gnu-gcc")
    ap.add_argument("--loader-bin-from", help="an earlier release zip built from the same --loader-commit: reuse its loader binaries")
    ap.add_argument("--out", required=True)
    ap.add_argument("--zip", required=True)
    a = ap.parse_args()

    if os.path.exists(os.path.join(a.fmstep_card, "autorun", "sampleboot.txt")):
        sys.exit("the FM-STEP card was built with --sampleboot; releases never carry boot-menu test files")
    loader = build_loader(a.loader, a.loader_commit, a.cc, a.loader_bin_from)

    if os.path.exists(a.out):
        shutil.rmtree(a.out)
    shutil.copytree(loader, a.out)
    trim_loader(a.out)
    shutil.copytree(os.path.join(a.fmstep_card, "FMSTEP"), os.path.join(a.out, "FMSTEP"))
    open(os.path.join(a.out, "FMSTEP", "ENABLE"), "w").close()

    entry = os.path.join(a.out, "autorun", "os", "fm-step")
    os.makedirs(os.path.join(entry, "launch"))
    shutil.copyfile(os.path.join(a.fmstep_card, "autorun", "autorun.sh"), os.path.join(entry, "launch", "autorun.sh"))
    shutil.copyfile(os.path.join(SRC, "launcher", "hsboot", "start.sh"), os.path.join(entry, "start.sh"))
    shutil.copyfile(os.path.join(SRC, "launcher", "hsboot", "dsb-cover.png"), os.path.join(entry, "dsb-cover.png"))
    with open(os.path.join(entry, "os.json"), "w") as f:
        f.write(json.dumps({"name": "FM-STEP", "version": a.version, "start": "start.sh"}) + "\n")
    with open(os.path.join(entry, "dsb-record.txt"), "w") as f:
        f.write("FM-STEP\n%s\n" % a.version)
    with open(os.path.join(a.out, "READ-ME-FIRST.txt"), "w") as f:
        f.write(README.format(version=a.version))
    with open(os.path.join(a.out, "FMSTEP", "HSBOOT.txt"), "w") as f:
        f.write("This card's boot menu is HS Boot by Henry Skillz, built from\n"
                "https://github.com/Holla-Back-Entertainment/hs-boot-loader at commit %s\n"
                "(MIT licence: autorun/boot/LICENSE.txt, NOTICE.txt and STB-LICENSE.txt).\n"
                "Of its artwork only the Stock cover is included, since that is the only one\n"
                "this card shows.\n" % a.loader_commit)
    patches = sorted(n for n in os.listdir(PATCHES) if n.endswith(".patch")) if os.path.isdir(PATCHES) else []
    if patches:   # only when FM-STEP carries a fix Henry's loader doesn't have yet
        with open(os.path.join(a.out, "FMSTEP", "HSBOOT.txt"), "a") as f:
            f.write("\nFM-STEP changed its boot script before building (sent to Henry):\n\n")
            for name in patches:
                f.write("== %s ==\n%s\n" % (name, open(os.path.join(PATCHES, name)).read()))

    # Deterministic zip, same rules as tools/package.py; scripts and binaries keep their execute bit.
    epoch = int(os.environ.get("SOURCE_DATE_EPOCH", "1767225600"))
    dt = time.gmtime(max(epoch, 315532800))[:6]
    with zipfile.ZipFile(a.zip, "w", zipfile.ZIP_DEFLATED) as z:
        for root, dirs, files in os.walk(a.out):
            dirs.sort()
            for name in sorted(files) + [d + "/" for d in sorted(dirs) if not os.listdir(os.path.join(root, d))]:
                full = os.path.join(root, name.rstrip("/"))
                rel = os.path.relpath(full, a.out) + ("/" if name.endswith("/") else "")
                zi = zipfile.ZipInfo(rel, dt)
                mode = 0o40755 if rel.endswith("/") else (0o100755 if os.access(full, os.X_OK) else 0o100644)
                zi.external_attr = mode << 16
                zi.compress_type = zipfile.ZIP_DEFLATED
                z.writestr(zi, b"" if rel.endswith("/") else open(full, "rb").read())
    h = hashlib.sha256(open(a.zip, "rb").read()).hexdigest()
    with open(a.zip + ".sha256", "w") as f:
        f.write(f"{h}  {os.path.basename(a.zip)}\n")
    print(f"{h}  {os.path.basename(a.zip)}")


if __name__ == "__main__":
    main()
