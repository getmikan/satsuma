# Satsuma tasks. The daemon is Linux/Android code: its tests run in a Linux
# container, so the same recipes work on Windows, macOS and Linux.
set shell := ["sh", "-cu"]
set windows-shell := ["sh", "-cu"]

go_image := "golang:1.26.11-bookworm"
root := justfile_directory()
version := env_var_or_default("SATSUMA_VERSION", "0.1.0")
commit := `git rev-parse --short HEAD 2>/dev/null || echo unknown`
ldflags := "-s -w -X main.version=" + version + " -X main.commit=" + commit
docker_go := "docker run --rm -v " + root + ":/src -w /src/daemon -v satsuma-gomod:/go/pkg/mod -v satsuma-gocache:/root/.cache/go-build -e GOTOOLCHAIN=local"

default:
    @just --list

# go vet and race tests of the daemon (Linux container)
daemon-test:
    MSYS_NO_PATHCONV=1 {{docker_go}} {{go_image}} sh -c 'gofmt -l . | tee /dev/stderr | (! read) && go vet ./... && go test -race -count=1 ./...'

# netengine integration tests: nftables, iptables-restore and policy routing in network namespaces
daemon-integration:
    MSYS_NO_PATHCONV=1 {{docker_go}} --privileged {{go_image}} sh -c 'apt-get update -qq && apt-get install -y -qq iptables iproute2 util-linux >/dev/null && go test -tags integration -count=1 ./internal/netengine/...'

# satsumad for arm64-v8a (GOOS=android) and armeabi-v7a (GOOS=linux: android/arm cannot link without cgo)
daemon-android:
    cd daemon && GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="{{ldflags}}" -o ../dist/bin/arm64-v8a/satsumad ./cmd/satsumad
    cd daemon && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="{{ldflags}}" -o ../dist/bin/armeabi-v7a/satsumad ./cmd/satsumad

# module.prop, LF line endings, executable bits and sh -n of the module scripts
module-check:
    sh scripts/check-module.sh

# satsuma-module-v<version>.zip: the script builds satsumad itself, then adds the pinned Citrus core and zashboard
module-zip:
    sh scripts/package-module.sh {{version}}

# JVM unit tests of every app module
app-test:
    cd app && ./gradlew testDebugUnitTest

# debug APK
app-build:
    cd app && ./gradlew assembleDebug

# secrets, TODO markers and open security findings
audit:
    sh scripts/check-secrets.sh

# end-to-end check on a rooted device over adb
device-verify:
    sh scripts/device-verify.sh

# everything CI runs on a pull request
verify: daemon-test module-check app-test audit
