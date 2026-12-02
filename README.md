<div align="center">

<img src=".github/assets/logo.svg" alt="Satsuma" width="120">

# Satsuma

**A root proxy for Android 12–16 on the [Citrus](https://github.com/getmikan/Citrus) core: one module, one app, and a lock that keeps chosen apps off the network unless they go through the proxy.**

[![Release](https://img.shields.io/github/v/release/getmikan/satsuma?color=f07a2e&label=release&include_prereleases&style=flat-square)](https://github.com/getmikan/satsuma/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/getmikan/satsuma/ci.yml?branch=main&label=CI&style=flat-square)](https://github.com/getmikan/satsuma/actions/workflows/ci.yml)
[![Android](https://img.shields.io/badge/Android-12--16-3ddc84?style=flat-square&logo=android&logoColor=white)](#install)
[![Root](https://img.shields.io/badge/root-KernelSU%20%C2%B7%20APatch%20%C2%B7%20Magisk-f07a2e?style=flat-square)](#install)
[![License](https://img.shields.io/badge/license-GPL--3.0-2f9e6b?style=flat-square)](LICENSE)
[![Citrus](https://img.shields.io/badge/core-Citrus-9e8eff?style=flat-square)](https://github.com/getmikan/Citrus)

**English** · [Русский](README.ru.md)

</div>

---

## Install

You need Android 12–16 on an arm64-v8a or armeabi-v7a device, rooted with KernelSU, KernelSU Next, APatch or Magisk.

1. Download `satsuma-module-vX.Y.Z.zip` from the [latest release](https://github.com/getmikan/satsuma/releases/latest).
2. Install the zip in your root manager (**Modules → Install from storage**). The app comes in the zip and installs itself. KernelSU with hot install starts Satsuma right away; Magisk, APatch and older KernelSU start it after a reboot.
3. Open the app and allow root when it asks. The app uses root only to get an access token from the daemon when it starts; everything else goes through the daemon.

Module updates come through the root manager (the module has an `updateJson`) and bring the new app with them. On KernelSU with [hot install](https://kernelsu.org/guide/module.html#hot-install) an update needs no reboot. On Magisk and APatch the daemon and the core switch to the new version at once, while the module scripts and the WebUI change on the next reboot. The module never downgrades the app and never replaces an app signed with another key (a debug build over a release build): it says so and leaves the app and its data alone. `Satsuma-vX.Y.Z.apk` is in every release for installing the app by hand.

## Why Satsuma

<table>
<tr>
<td width="50%" valign="top">

### 🔀 Four ways to catch traffic
TPROXY, TUN, REDIRECT and MIXED. When it starts, Satsuma tries each kernel feature instead of trusting `/proc/config.gz`, and falls back to REDIRECT when TPROXY is missing. Switching modes needs no reboot.

</td>
<td width="50%" valign="top">

### 🔒 Anti-Leak Lock
Locked apps reach the network only through the proxy: from boot (the lock goes up before Zygote), through stops, restarts, mode switches and core crashes. IPv4 and IPv6, TCP, QUIC, DoT and DoH, work profiles and SDK Runtime processes included. If netd or another root tool flushes the rules, Satsuma puts them back on its next check (every 10 s, every 30 s on iptables).

</td>
</tr>
<tr>
<td valign="top">

### 🧭 DNS of the whole device
Port 53 of every process, netd included, goes to Citrus. Private DNS in automatic mode falls back to port 53 because DoT (853) is rejected. The network's real DNS servers replace `system` in the profile, and the cache is flushed when the network changes.

</td>
<td valign="top">

### 🛟 Fail-safe
If the core dies, Satsuma restarts it after 0.5, 2 and 5 seconds. If it keeps failing, ordinary apps get their direct network back and locked apps stay locked. A core update that does not come up is rolled back.

</td>
</tr>
<tr>
<td valign="top">

### 📱 Per app, per user, per network
Proxy every app, only the chosen ones, or all but the chosen ones, in every user and work profile. Tethered devices are proxied or bypassed, and Satsuma follows the hotspot as it goes up and down. On a trusted home Wi-Fi the proxy can pause, or chosen locked apps can go out directly.

</td>
<td valign="top">

### 🍊 Citrus inside
Desync presets for networks with DPI (TLS record split, split, disorder, fake), chain groups with the health of every hop, BitTorrent sent direct, age-encrypted profiles, a choice of CA roots, and core and geodata updates checked against their checksums.

</td>
</tr>
<tr>
<td valign="top">

### 🎛️ App, dashboard and WebUI
A Compose app with Material 3 Expressive and wallpaper colors, in English and Russian: status, proxies, profiles with a YAML editor, apps, live connections and logs. zashboard opens inside the app, and a small KernelSU WebUI works without the app.

</td>
<td valign="top">

### 🤖 Automation
A Quick Settings tile, and an Intent API for Tasker, MacroDroid and adb: start, stop, restart, toggle and switch profile. The API stays off until you turn it on, and every call needs a 256-bit secret.

</td>
</tr>
</table>

## How it works

```mermaid
flowchart LR
    APP[Satsuma app] -- "JSON-RPC on 127.0.0.1:956<br>token from su" --> D[satsumad<br>root daemon]
    CLI[KSU WebUI<br>satsumad ctl] -- admin.sock --> D
    D -- "starts as 0:3005" --> C[Citrus core]
    D -- "nftables or iptables<br>policy routing, lock" --> K[Linux kernel]
    A[Apps] --> K
    K -- "TPROXY 954 · REDIRECT 955<br>DNS 953 · TUN satsuma0" --> C
    APP -. "zashboard on 127.0.0.1:957" .-> C
```

The module starts `satsumad` at boot. The daemon raises the lock before Zygote, runs Citrus as uid 0 with gid 3005 (the only traffic the rules let through untouched), and keeps the kernel rules, the DNS plane and the lock in step with the network. Closing the app or stopping the proxy leaves the lock in place.

## Modes

| Mode | TCP | UDP | Needs |
|---|---|---|---|
| **TPROXY** | TPROXY | TPROXY | TPROXY in nftables or `xt_TPROXY` |
| **TUN** | `satsuma0` | `satsuma0` | `/dev/tun` or `/dev/net/tun` |
| **REDIRECT** | NAT redirect | QUIC is rejected so apps switch to TCP; other UDP goes direct | any kernel |
| **MIXED** | NAT redirect | `satsuma0` | `/dev/tun` or `/dev/net/tun` |

Rules go through nftables over netlink; on kernels without usable nftables, through `iptables-restore`.

## Command line

The daemon is `/data/adb/satsuma/bin/satsumad`; run it as root.

| Command | What it does |
|---|---|
| `satsumad ctl <method> [params\|-]` | calls a daemon method and prints its result; `-` reads the parameters from stdin, so secrets stay off the command line |
| `satsumad diag` | tables, rules, routes, ports and the daemon status |
| `satsumad recover-clean [--all]` | removes proxy rules left behind; `--all` also lifts the lock |
| `satsumad early-guard` | raises the lock at boot (the module runs it in `post-fs-data`) |
| `satsumad auth-issue <package>` | issues an access token for the app (the app runs it through su) |
| `satsumad version` | version and commit |

## Security

- Every local listener sits below port 1024, where apps cannot bind: DNS 953, TPROXY 954, REDIRECT 955, the app channel 956, the Citrus controller 957. No app can take one over while it is briefly free.
- The app gets a 256-bit token from `satsumad auth-issue` through su. The token lives only in memory, and every connection is also checked against the app's uid through `NETLINK_SOCK_DIAG`.
- The CLI and the WebUI talk to `admin.sock` (mode 0600, peer uid 0).
- Citrus reads its controller secret from a file with mode 0600, never from its command line. The secret changes on every core start, and WebSockets use one-time tickets.
- No secrets in logs, on `/sdcard` or in this repository. The security audit with every finding and its fix: [docs/SECURITY_AUDIT.md](docs/SECURITY_AUDIT.md).

## Repository

| Path | What |
|---|---|
| `proto/satsuma/v1/` | IPC contract (`ipc_schema.json`) and golden fixtures both sides must round-trip |
| `daemon/` | Go module `github.com/getmikan/satsuma/daemon` (satsumad) |
| `module/` | KernelSU, APatch and Magisk module: scripts and the WebUI |
| `app/` | Android app (Gradle root, `core/*` and `feature/*` modules) |
| `scripts/` | packaging, module checks, secret scan, device verification |
| `docs/` | security audit |

On the device everything lives in `/data/adb/satsuma` (`bin/`, `run/`, `state/`, `citrus/`); the module itself is `/data/adb/modules/satsuma`.

## Building from source

You need Go 1.26, JDK 21, the Android SDK (compile SDK 37), Node 24 for the WebUI, Docker for the daemon tests on hosts other than Linux, and [just](https://github.com/casey/just) (optional: every recipe is a plain command).

```shell
just verify              # what CI runs on a pull request
just daemon-test         # gofmt, go vet and go test -race in a Linux container
just daemon-integration  # the network engine against a real kernel, privileged container
just app-test            # unit tests of the app
just app-build           # debug APK
just module-zip          # satsuma-module-v<version>.zip
just device-verify       # end-to-end check on a rooted device over adb
```

`satsumad` for arm64 is built with `GOOS=android`. For armeabi-v7a it is a static `GOOS=linux` binary, because the Go toolchain cannot link `android/arm` without cgo.

A `v*` tag signs the APK in a job that never runs Gradle, builds the module zip with that APK inside, and publishes both with `update.json`, a changelog and `SHA256SUMS`. CI keeps debug builds (`satsuma-debug-apk`, and `satsuma-module-v<version>-ci.<run>.zip`, a module zip with the debug APK that downloads ready to flash) in the run's artifacts only; they never reach a release. CI signs every debug APK with one debug key, the repository secret `SATSUMA_DEBUG_KEYSTORE_BASE64`, so a newer CI build installs over the one before and keeps the app's data; a debug build never installs over a release build, nor a release build over a debug one.

## ⛔ Forks and third-party builds

> [!CAUTION]
> **The official Satsuma lives only here:** the repository `getmikan/satsuma` and its releases, the module zip and the app signed with the Satsuma key. Anything else is not Satsuma, whatever it calls itself.
>
> **The Satsuma project considers every fork and every build from other sources potentially unsafe.** Satsuma runs as root and sees all of the device's traffic.
>
> **Official builds can be checked.** Every release is built by CI from the open code of this repository and published with `SHA256SUMS`, and the app is signed with the Satsuma key: Android installs an update over it only when the update carries the same signature. What someone else's build is made of, only its author knows.
>
> **A fork does not get our updates.** It cannot sign with the Satsuma key, so fixes of bugs and vulnerabilities reach it only if its author carries them over.
>
> **We do not support forks.** We do not review them and are not responsible for bugs, vulnerabilities or lost data in them. Questions about someone else's build are not handled in issues.
>
> **The name is not part of the license.** GPL v3 covers the code, not the name Satsuma or its logo (GPL v3 section 7, see [NOTICE.md](NOTICE.md) and [TRADEMARK.md](TRADEMARK.md)). A fork must use another name, application id and module id, and must not pass itself off as Satsuma.

## License

Satsuma is free software under the [GNU GPL v3](LICENSE) with the additional terms in [NOTICE.md](NOTICE.md): keep the attribution, do not pass a modified version off as the original, no rights to the name and the logo. Copyright (C) 2026 Miroshka and Mikan. The module ships [Citrus](https://github.com/getmikan/Citrus), a fork of [mihomo](https://github.com/MetaCubeX/mihomo) (GPL-3.0), and [zashboard](https://github.com/Zephyruso/zashboard) (MIT).

<div align="center">
<sub>Made with 🍊</sub>
</div>
