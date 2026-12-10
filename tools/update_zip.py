"""An update-only zip for USB LINK /update (FM-STEP 0.14.0+): FM-STEP's own files, no HS Boot.

/update writes only FMSTEP/bin and autorun/os/fm-step (cmd/fmstep/devlink.go releaseFiles), so the
boot menu needn't be rebuilt (it can't be on a Mac). Run in the repo after `make arm64` and
tools/package.py --out dist/release-sd; it checks the launcher's hashes against the zipped files.
"""
# usage: python3 tools/update_zip.py VERSION
import os, sys, json, shutil, zipfile, time, hashlib, re
v=sys.argv[1]; src="dist/release-sd"; out=f"dist/update-{v}"
shutil.rmtree(out, ignore_errors=True)
os.makedirs(out+"/FMSTEP/bin"); e=out+"/autorun/os/fm-step"; os.makedirs(e+"/launch")
for b in ["fmstep-app","fmstep-dsp","fmstep-supervisor","restore-stock.sh"]:
    shutil.copy2(f"{src}/FMSTEP/bin/{b}", f"{out}/FMSTEP/bin/{b}")
shutil.copyfile(f"{src}/autorun/autorun.sh", e+"/launch/autorun.sh")
shutil.copyfile("launcher/hsboot/start.sh", e+"/start.sh")
shutil.copyfile("launcher/hsboot/dsb-cover.png", e+"/dsb-cover.png")
open(e+"/os.json","w").write(json.dumps({"name": "FM-STEP", "version": v, "start": "start.sh"})+"\n")
open(e+"/dsb-record.txt","w").write("FM-STEP\n%s\n" % v)
dt=time.gmtime(1767225600)[:6]; zp=f"dist/fm-step-{v}-update-only.zip"
with zipfile.ZipFile(zp,"w",zipfile.ZIP_DEFLATED) as z:
    for root, dirs, files in os.walk(out):
        dirs.sort()
        for n in sorted(files):
            full=os.path.join(root,n); rel=os.path.relpath(full,out)
            zi=zipfile.ZipInfo(rel,dt); zi.external_attr=(0o100755 if os.access(full,os.X_OK) or n.endswith(".sh") else 0o100644)<<16
            zi.compress_type=zipfile.ZIP_DEFLATED; z.writestr(zi, open(full,"rb").read())
z=zipfile.ZipFile(zp); L=z.read("autorun/os/fm-step/launch/autorun.sh").decode()
m=re.search(r"\nPAYLOAD='([^']*)'", L); ok=True
for line in m.group(1).strip().splitlines():
    h,rel=line.split(); got=hashlib.sha256(z.read("FMSTEP/"+rel)).hexdigest(); print(("OK  " if got==h else "BAD ")+rel); ok&=got==h
print(zp, "sha256", hashlib.sha256(open(zp,"rb").read()).hexdigest(), "ALL_OK" if ok else "MISMATCH")
