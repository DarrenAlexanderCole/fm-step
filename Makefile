# Reproducible build: pinned Go toolchain (see Dockerfile), no cgo, trimmed
# paths, empty build IDs, fixed archive timestamps.
VERSION ?= 0.1.0-recovery
SOURCE_DATE_EPOCH ?= 1767225600
GOFLAGS_REPRO := -trimpath -buildvcs=false -ldflags="-s -w -buildid="
export SOURCE_DATE_EPOCH CGO_ENABLED=0

.PHONY: all arm64 host test package probe lab synth club dsp release release-plain hsboot-src clean
APP_VERSION := 0.16.2
# HS Boot, Henry Skillz's boot menu (MIT), built from source at this commit for the release card (art trimmed: tools/hsboot_release.py).
HSBOOT_REPO := https://github.com/Holla-Back-Entertainment/hs-boot-loader
# HS Boot main, 1 Dec 2026: firmware 1.3 power-off fix
HSBOOT_COMMIT ?= 7f0c19ded38d1ceb78bebb8e59bfbff2d7ee8bcb
HSBOOT_DIR ?= build/hs-boot-loader
all: package

arm64:
	GOOS=linux GOARCH=arm64 go build $(GOFLAGS_REPRO) -o build/arm64/fmstep-supervisor ./cmd/fmstep-supervisor
	GOOS=linux GOARCH=arm64 go build $(GOFLAGS_REPRO) -o build/arm64/fmstep-stub ./cmd/fmstep-stub
	GOOS=linux GOARCH=arm64 go build $(GOFLAGS_REPRO) -o build/arm64/fmstep-probe ./cmd/fmstep-probe
	GOOS=linux GOARCH=arm64 go build $(GOFLAGS_REPRO) -o build/arm64/fmstep-lab ./cmd/fmstep-lab
	GOOS=linux GOARCH=arm64 go build $(GOFLAGS_REPRO) -o build/arm64/fmstep ./cmd/fmstep

host:
	go build $(GOFLAGS_REPRO) -o build/host/fmstep-supervisor ./cmd/fmstep-supervisor
	go build $(GOFLAGS_REPRO) -o build/host/fmstep-stub ./cmd/fmstep-stub

# The recovery simulation needs Linux (/proc) and root: it runs in CI
# (.github/workflows/test.yml) and in the Docker build, not on a Mac.
test: host
	go vet ./...
	go test ./...
ifeq ($(shell uname -s),Linux)
	python3 tests/test_recovery.py
else
	@echo "SKIPPED tests/test_recovery.py: needs Linux and root (runs in CI)"
endif

# Phase-2 package: the "app" is the stub until the FM engine exists.
package: arm64
	python3 tools/package.py --version $(VERSION) \
	  --supervisor build/arm64/fmstep-supervisor --app build/arm64/fmstep-stub \
	  --out dist/sd --zip dist/fmstep-$(VERSION)-sd.zip
	cd build/arm64 && sha256sum fmstep-supervisor fmstep-stub > ../../dist/SHA256SUMS.bin

# Probe package: first device run. ENABLE is pre-created; the MPC still asks Yes/No.
probe: arm64
	python3 tools/package.py --version $(VERSION)-probe \
	  --supervisor build/arm64/fmstep-supervisor --app build/arm64/fmstep-probe \
	  --out dist/probe-sd --zip dist/fmstep-$(VERSION)-probe-sd.zip --enable

# Lab package: controls capture, first FM sound, recovery tests (FMSTEP/lab.txt).
lab: arm64
	python3 tools/package.py --version $(VERSION)-lab \
	  --supervisor build/arm64/fmstep-supervisor --app build/arm64/fmstep-lab \
	  --out dist/lab-sd --zip dist/fmstep-$(VERSION)-lab-sd.zip --enable
	printf 'exit\n' > dist/lab-sd/FMSTEP/lab.txt

# Synth package: the FM-STEP app itself (Phase 4).
synth: arm64
	python3 tools/package.py --version 0.4.0-synth \
	  --supervisor build/arm64/fmstep-supervisor --app build/arm64/fmstep \
	  --out dist/synth-sd --zip dist/fmstep-0.4.0-synth-sd.zip --enable

# FM-STEP 0.7: 8-track groovebox (Plaits + dub/club engine + sequencer). build/arm64/fmstep-dsp is built on an
# aarch64 machine (make dsp / dsp/build.sh) and copied in.
club: arm64
	python3 tools/package.py --version $(APP_VERSION) \
	  --supervisor build/arm64/fmstep-supervisor --app build/arm64/fmstep \
	  --dsp build/arm64/fmstep-dsp \
	  --out dist/club-sd --zip dist/fmstep-$(APP_VERSION)-sd.zip --enable --sampleboot

# The sound engine (C++). Needs native arm64 Linux with gcc and git: a
# Raspberry Pi, an arm64 VM, or Docker on an Apple Silicon Mac
# (./build-on-mac.sh release). Fetches Plaits/Clouds/stmlib at pinned commits.
dsp:
	sh dsp/build.sh
	mkdir -p build/arm64 && cp dsp/fmstep-dsp build/arm64/fmstep-dsp

# Public release (experimental): FM-STEP as an entry in HS Boot's menu, one card zip for firmware 1.3.0.12.
# build/arm64/fmstep-dsp must already be built (make dsp on arm64, or the cross build in docs/BUILD.md).
release: test arm64 hsboot-src
	test -x build/arm64/fmstep-dsp || { echo "build/arm64/fmstep-dsp missing: make dsp first"; exit 1; }
	python3 tools/package.py --version $(APP_VERSION) \
	  --supervisor build/arm64/fmstep-supervisor --app build/arm64/fmstep \
	  --dsp build/arm64/fmstep-dsp --out dist/release-sd
	python3 tools/hsboot_release.py --version $(APP_VERSION) --fmstep-card dist/release-sd \
	  --loader $(HSBOOT_DIR) --loader-commit $(HSBOOT_COMMIT) \
	  --out dist/release-card --zip dist/fm-step-$(APP_VERSION)-experimental-mpc-sample-1.3.zip

hsboot-src:
	test -d $(HSBOOT_DIR)/.git || git clone $(HSBOOT_REPO) $(HSBOOT_DIR)
	cd $(HSBOOT_DIR) && (git cat-file -e $(HSBOOT_COMMIT)^{commit} 2>/dev/null || git fetch origin) && git checkout -q $(HSBOOT_COMMIT)

# FM-STEP alone, started by the stock autorun question (no boot menu). OFF until FMSTEP/ENABLE exists.
release-plain: test arm64 dsp
	python3 tools/package.py --version $(APP_VERSION) \
	  --supervisor build/arm64/fmstep-supervisor --app build/arm64/fmstep \
	  --dsp build/arm64/fmstep-dsp \
	  --out dist/release-sd --zip dist/fmstep-$(APP_VERSION)-sd.zip
	cd dist && sha256sum fmstep-$(APP_VERSION)-sd.zip > fmstep-$(APP_VERSION)-sd.zip.sha256

# Hardware test loop (macOS): build, save + clear the card's logs, copy, eject.
card:
	./tools/card.sh

clean:
	rm -rf build dist
