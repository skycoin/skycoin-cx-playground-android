.PHONY: bundle check-bundle check-version test vet apk apk-unsigned install emulator-image emulator-smoke collector

# gogio at a fixed commit of github.com/0magnet/gio-cmd, the one skycoin/skywire pins.
GOGIO_VERSION := 6f7051c91887360fa6a635233b77fc68a5570f2f
GOGIO := build/gogio-$(GOGIO_VERSION)/gogio
APPID := com.skycoin.cxplayground
ARCH ?= arm64,amd64
APK ?= build/cx-playground.apk
APK_UNSIGNED ?= build/cx-playground-unsigned.apk
# X.Y.Z.CODE, see version.properties. The debug build and the release have the same.
VERSION_NAME := $(shell sed -n 's/^versionName=//p' version.properties)
VERSION_CODE := $(shell sed -n 's/^versionCode=//p' version.properties)
ANDROID_HOME ?= /opt/android-sdk
ANDROID_NDK_ROOT ?= $(ANDROID_HOME)/ndk/30.0.16248370
# The newest build-tools, as gogio picks them.
BUILD_TOOLS ?= $(lastword $(sort $(wildcard $(ANDROID_HOME)/build-tools/*)))
# Where the benchmark suite app POSTs results. Empty disables upload.
BENCHMARK_UPLOAD_URL ?=
export ANDROID_HOME ANDROID_NDK_ROOT

# gogio with the flags every APK has, followed by the output and the package.
GOGIO_ANDROID = $(GOGIO) -target android -arch $(ARCH) -minsdk 26 -appid $(APPID) -name "CX Playground" \
	-version $(VERSION_NAME) -ldflags "$(strip -X github.com/skycoin/skycoin-cx-playground-android/benchsuite.AppVersion=$(basename $(VERSION_NAME)) \
	$(if $(BENCHMARK_UPLOAD_URL),-X main.benchmarkUploadURL=$(BENCHMARK_UPLOAD_URL)))"

bundle: ## Rebuild the embedded app bundle from apps/
	go run ./cmd/cxmanifest bundle -o cmd/cxplayground/bundle apps/* tests/*/app

check-bundle: ## Fail if the committed bundle is stale
	go run ./cmd/cxmanifest bundle -o build/bundle-check -signatures cmd/cxplayground/bundle apps/* tests/*/app > /dev/null
	diff -r build/bundle-check cmd/cxplayground/bundle

test: ## Run the tests, including every bundled CX app headless
	go test ./...
	go test -tags cxopcount ./tests/benchmark-opcounts

vet:
	go vet ./...

$(GOGIO):
	GOBIN=$(CURDIR)/$(@D) GOFLAGS= go install github.com/0magnet/gio-cmd/gogio@$(GOGIO_VERSION)

check-version: ## Fail unless versionName is X.Y.Z.CODE and versionCode is X*1000000+Y*1000+Z
	@echo '$(VERSION_NAME) $(VERSION_CODE)' | awk '{ n = split($$1, v, "."); code = v[1]*1000000+v[2]*1000+v[3] } \
		n != 4 || $$1 !~ /^[0-9.]+$$/ || v[2] > 999 || v[3] > 999 || v[4] != code || $$2 != code { print "version.properties: " $$0 " does not fit together"; exit 1 }'

apk: $(GOGIO) check-version check-bundle ## Build the APK for $(ARCH), signed with the debug key
	GOFLAGS=-mod=vendor $(GOGIO_ANDROID) -o $(APK) ./cmd/cxplayground

# gogio always signs, here with a debug key. zip deletes the v1 signature files, zipalign
# drops the v2 and v3 signature block, and the last two lines fail if any is left.
apk-unsigned: $(GOGIO) check-version check-bundle ## Build the release APK for $(ARCH) with no signature
	mkdir -p build/unsigned
	GOFLAGS="-mod=vendor -trimpath -buildvcs=false" $(GOGIO_ANDROID) -o build/unsigned/signed.apk ./cmd/cxplayground
	zip -q -d build/unsigned/signed.apk 'META-INF/*'
	$(BUILD_TOOLS)/zipalign -f 4 build/unsigned/signed.apk $(APK_UNSIGNED)
	rm build/unsigned/signed.apk
	! $(BUILD_TOOLS)/apksigner verify --min-sdk-version 26 $(APK_UNSIGNED) > /dev/null 2>&1
	! unzip -l $(APK_UNSIGNED) | grep META-INF/

install: apk ## Install the APK on the adb device and start it
	adb install -r $(APK)
	adb shell am start -n $(APPID)/org.gioui.GioActivity

RIG_IMAGE ?= cx-android-rig
# Extra driver flags, e.g. -container and the ports for a second rig.
EMULATOR_FLAGS ?=

emulator-image: ## Build the headless Android emulator image
	docker build -t $(RIG_IMAGE) -f docker/android-emulator.dockerfile docker

emulator-smoke: ## Boot the rig, build the APK, run every emulator test in tests/, stop the rig
	docker image inspect $(RIG_IMAGE) > /dev/null 2>&1 || $(MAKE) emulator-image
	go run ./cmd/emulator-driver suite -boot -stop -image $(RIG_IMAGE) $(EMULATOR_FLAGS)

collector: ## Build the benchmark results collector
	go build -o build/benchmark-collector ./cmd/benchmark-collector
