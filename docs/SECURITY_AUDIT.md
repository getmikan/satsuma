# Satsuma security audit

This file is the threat model of Satsuma, the checklist of the adversarial audit and the
register of its findings. `scripts/check-secrets.sh` (`just audit`, CI job `audit`) fails while
any finding below has the status `OPEN` or no valid status, so a release cannot ship with a known
open hole.

## Scope

| Component | Where | Runs as |
| --- | --- | --- |
| satsumad | `daemon/` | root, `0:3006`, from `service.sh`; `early-guard` from `post-fs-data.sh` |
| Citrus core | release binary pinned in `scripts/versions.env` | `0:3005` |
| Module scripts and KSU WebUI | `module/` | root (installer, boot scripts, `ksu.exec` of the WebUI) |
| Android app | `app/` | the app uid of `org.getmikan.satsuma` |
| zashboard | release zip pinned in `scripts/versions.env` | a browser, served by Citrus on `127.0.0.1:957/ui` |
| Build and release | `scripts/`, `.github/workflows/` | GitHub-hosted runners |

## Assets

1. **Traffic of locked apps.** An app under the Anti-Leak Lock reaches the network only through
   the proxy, or directly on a trusted home Wi-Fi when the user allowed it. Any packet of a locked
   app on another path is a leak, whatever the proxy state.
2. **Root on the device.** satsumad, Citrus and the module scripts run as root; whoever drives
   them controls the device.
3. **Secrets:** the app's bearer token, the Citrus controller secret (`run/citrus.secret`), the
   age identity (`state/age.key`), subscription URLs and credentials inside profiles, the Intent
   API secret, the release keystore and its passwords.
4. **Location data:** SSIDs and BSSIDs of trusted networks tell where the user lives.
5. **Connectivity of ordinary apps:** when the proxy fails, apps that are not locked get their
   network back (fail-open); the proxy must not take the phone offline.
6. **Privacy of Satsuma itself:** some apps refuse to work when they detect a proxy or VPN, so
   ports, broadcasts and files should not reveal Satsuma to them more than necessary.

## Actors and trust boundaries

- **Other apps on the device** (any uid ≥ 10000, isolated and SDK sandbox processes): untrusted.
  They reach every loopback port, can send broadcasts to exported receivers and can read
  anything world-readable.
- **The Satsuma app uid:** trusted after the `auth-issue` handshake; every request carries the
  bearer token and the daemon checks the peer uid through `NETLINK_SOCK_DIAG`.
- **Root clients** (`satsumad ctl`, the WebUI through `ksu.exec`): trusted; `admin.sock` is
  `0600` and checks `SO_PEERCRED` uid 0.
- **Networks:** Wi-Fi and cellular peers, hotspot clients, DNS resolvers, DPI middleboxes, proxy
  servers and subscription providers: untrusted.
- **Someone holding the locked phone:** may use the lock screen and Quick Settings, nothing else.
- **Upstream projects and CI:** Citrus and zashboard releases, Go modules, npm packages, Gradle
  and its plugins, GitHub Actions: trusted only through pinned hashes and commits.

## Checklist

Each item names what to break and how to look. A failed item becomes a finding.

### A. Secrets

- [ ] No token, secret, age key, subscription URL or profile content in logcat, `logs/`, crash
      reports, exception messages or `toString()` of app state (Kotlin, Go and WebUI).
- [ ] No secret on a command line: `/proc` is mounted with `hidepid=2`, so apps cannot see other
      uids' processes, but root and the `readproc` group (`adb shell`) read every
      `/proc/<pid>/cmdline`, and typed commands end up in shell history. Check how satsumad starts
      Citrus (secret from `run/citrus.secret`, never `-secret`), how the app runs `auth-issue`, and
      that secrets reach `satsumad ctl` on stdin (`ctl <method> -`).
- [ ] No secret in environment variables passed to child processes that do not need it.
- [ ] Files: `run/` and `state/` are `0700`, `citrus.secret`, `age.key`, `settings.json`,
      `guard_uids.json` and `profiles/*` are `0600`, all owned by root; nothing secret under
      `/data/local/tmp` or `/sdcard`; temporary files created with a safe umask and renamed
      atomically.
- [ ] The app keeps the bearer token in memory only; tokens expire (24 h) and die with the daemon;
      the daemon stores only their SHA-256 and compares in constant time.
- [ ] App backups and device-to-device transfer: `allowBackup="false"` does not stop D2D transfer
      on Android 12+, so `dataExtractionRules` must exclude the DataStore files that hold secrets
      (Intent API secret) or everything.
- [ ] Screens that reveal secrets set `FLAG_SECURE`; copied secrets carry
      `android.content.extra.IS_SENSITIVE`.
- [ ] `scripts/check-secrets.sh` is clean on the release commit; the keystore exists on the runner
      only during the APK job and is deleted with `if: always()`.

### B. Shell and command injection, path traversal

- [ ] satsumad never builds a shell command line from data it did not create: package names,
      interface names, SSIDs, profile ids and names, DNS servers and hostnames go through
      argument vectors or netlink, never through `sh -c`.
- [ ] `iptables-restore` input and the generated Citrus `runtime.yaml` escape or reject every
      user-controlled string (newlines, quotes, YAML anchors, `#`).
- [ ] Profile ids match `^[a-z0-9-]{1,64}$` before they become file names; no `..`, symlinks or
      absolute paths reach `state/profiles/`.
- [ ] Module scripts quote every expansion, use `set -u` or explicit defaults, and never run
      `rm -rf "$VAR"/...` with a variable that can be empty.
- [ ] The WebUI never concatenates user data into `ksu.exec()` strings; arguments are passed
      through `satsumad ctl` with JSON built by `JSON.stringify`.
- [ ] Archives (zashboard, Citrus updates, imported profiles) are checked for entries outside
      their directory and for symlinks before extraction.

### C. IPC and peer identity

- [ ] Every listener of Satsuma is below 1024 (DNS 953, TPROXY 954, REDIRECT 955, the app port
      956, the Citrus controller 957), so no app can bind or share one while it is free;
      satsumad never falls back to another port, the app refuses grants and controllers on
      ports of 1024 and above, and `diag` shows whether `ip_unprivileged_port_start` still
      keeps apps out.
- [ ] Every TCP connection to `127.0.0.1:956` is matched to its owner uid through INET_DIAG
      (IPv4 and IPv4-mapped IPv6, both directions of the 4-tuple), and requests on a connection
      whose uid does not match `AuthGrant.app_id` are refused, including after the socket is
      reused or the app reinstalled with another uid.
- [ ] A missing or ambiguous INET_DIAG answer refuses the request (fail closed).
- [ ] Bearer tokens are compared in constant time; failures answer `-32001` without telling which
      part failed; unauthenticated requests cannot exhaust memory or goroutines (body limits,
      connection limits, timeouts on headers and idle connections).
- [ ] WebSocket `/events` authenticates in the header, never in the URL; browsers cannot reach
      the IPC port with a usable request (no CORS, no cookies, `Host` checked against loopback to
      stop DNS rebinding).
- [ ] `admin.sock` is created `0600` before `listen`, checks `SO_PEERCRED` uid 0 and is not
      reachable from the app's SELinux domain.
- [ ] `auth.*` methods answer `-32002` on the app channel.
- [ ] Citrus controller `127.0.0.1:957`: secret required for every endpoint, a new secret for
      every core start, one-time tickets for WebSockets, no listener on a non-loopback address.

### D. Anti-Leak Lock (`inet satsuma_guard`)

- [ ] IPv4 and IPv6: every rule exists in the `inet` family; IPv6 of locked apps is blocked even
      when the proxy has no IPv6.
- [ ] UDP: QUIC (UDP/443), DNS (UDP/53 and TCP/53), DoT (853) and every other UDP of a locked app
      is blocked unless it goes to the proxy.
- [ ] ICMP and ping sockets of locked apps.
- [ ] Locked uids are complete: all Android users and work profiles
      (`user_id * 100000 + app_id`), apps that share a uid, isolated processes
      (`99000–99999`) and SDK Runtime processes started for a locked app.
- [ ] DNS made by `netd` on behalf of a locked app goes to the Citrus DNS listener, never to the
      network's resolvers; Private DNS of `netd` (DoT) cannot carry it out.
- [ ] Boot: the guard is up in `post-fs-data` before Zygote starts any app; check that no app
      process exists before `early-guard` finishes.
- [ ] Crash and restart: killing satsumad or Citrus, `proxy.stop`, mode switches and
      `recover-clean` leave the guard in place; only `recover-clean --all` and uninstall remove it.
- [ ] Module update and uninstall: no window in which the old guard is gone and the new one is not
      yet loaded.
- [ ] Trusted home Wi-Fi: matching needs SSID and BSSID and Wi-Fi as the default route; cellular
      never counts. SSID and BSSID can be cloned by an evil twin, so the trade-off must be stated
      in the app; consider the gateway MAC as an extra factor.
- [ ] Hotspot: forwarded traffic of tethered clients follows `hotspot.policy` and never carries a
      locked app's traffic out.
- [ ] Interfaces created later (another VPN's tun, a new `rmnet`) do not open a path.
- [ ] `scripts/device-verify.sh` passes on a real device, including the tcpdump capture of the
      anti-leak step.

### E. Proxy data planes and fail-safe

- [ ] TPROXY, TUN, REDIRECT and MIXED: no loop through Citrus' own uid `0:3005`, no bypass by
      marking packets (`SO_MARK` needs `CAP_NET_ADMIN`, apps cannot set it).
- [ ] Fail-safe: after three failed restarts the proxy rules go, the guard stays, and the state
      says `failsafe`.
- [ ] Citrus inbound ports (`953`, `954`, `955`, `957`) refuse connections that were not
      redirected to them: an app connecting directly must not get a free proxy (that would bypass
      `split` and make Satsuma easy to detect by port scans).

### F. Intent API (`feature/integration`)

- [ ] The receiver is disabled in the manifest and only an explicit `COMPONENT_ENABLED_STATE_ENABLED`
      counts (`ControlApiSwitch`).
- [ ] The secret is 256 bits from `SecureRandom`, compared with `MessageDigest.isEqual`, stored in
      the app's private DataStore, never logged.
- [ ] Order of checks: switch, secret, then the command; an unauthenticated caller gets no
      result and no daemon call.
- [ ] Malformed extras (foreign Parcelable or Serializable values on API 31–32) cannot crash the
      app.
- [ ] While enabled, any app can discover the receiver through its intent filter; the screen says
      so. Wrong secrets never lock out the right one (no failure limit: a 256-bit secret needs
      none).

### G. Quick Settings tile

- [ ] Stopping the proxy from the lock screen goes through `unlockAndRun`; a click on a locked
      phone never stops a proxy that started in the meantime.
- [ ] The service is bound only with `BIND_QUICK_SETTINGS_TILE`.

### H. KSU WebUI and zashboard

- [ ] The WebUI runs inside the root manager with `ksu.exec`: any script injection there is root.
      No `innerHTML` or template insertion of daemon data, a strict Content-Security-Policy, no
      remote scripts, fonts or styles, no `eval`.
- [ ] zashboard comes from the pinned `dist-no-fonts.zip` (no CDN requests); its controller
      secret stays on the device.

### I. App

- [ ] Exported components: only the tile service (system permission) and the disabled Intent
      API receiver; no exported activities other than the launcher.
- [ ] Network security config allows cleartext only to `127.0.0.1`.
- [ ] Every daemon call validates input on the boundary with `ContractPatterns`.

### J. Build, release and supply chain

- [ ] Actions pinned to commit SHAs, `permissions: contents: read` by default and `contents:
      write` only in the publish job, `persist-credentials: false`, no `pull_request_target`, no
      `${{ }}` of untrusted data inside `run:` scripts, docker images pinned by digest.
- [ ] Release jobs use no caches (cache poisoning) and run only on tags.
- [ ] Citrus and zashboard are verified against `scripts/versions.env`; their entries are checked
      for unsafe paths; Go modules against `go.sum`; npm through `npm ci --ignore-scripts` from the
      lockfile; the Gradle wrapper by `wrapper-validation` and `distributionSha256Sum`.
- [ ] The module zip is repeatable from the tag (`SOURCE_DATE_EPOCH`, sorted entries, fixed modes)
      and listed in `SHA256SUMS`.
- [ ] Module updates through `updateJson` trust GitHub release assets only; a stolen maintainer
      account could ship a malicious module to every user. Consider signing the zip and checking
      the signature in `customize.sh` of the installed version.

## Finding format

Findings get the next free id and stay in this file after they are fixed. Severity follows the
impact on the assets above:

- **Critical:** root or a leak of locked-app traffic without user interaction.
- **High:** secret disclosure, a leak that needs a specific but common condition, remote denial of
  service of networking.
- **Medium:** a leak or disclosure that needs an unusual condition or another app's cooperation.
- **Low:** hardening, defence in depth.
- **Info:** observations that need no change.

**Owner** is the agent that fixes it: A1 netengine, A2 daemon and module, A3 app (with
`feature:integration` and `feature:automation`), A4 scripts and CI, or the coordinator for frozen
files. Every finding has exactly one status line, which `check-secrets.sh` checks:

- `OPEN` until the fix is merged and verified;
- `FIXED: <evidence>`: the commit, test or command that proves the fix;
- `ACCEPTED: <reason>`: a one-line reason the coordinator approved for leaving it as it is.

```markdown
### SAT-000: Short title

- **Severity:** High
- **Owner:** A2
- **Location:** `daemon/internal/ipc/auth.go:42`
- **Scenario:** what an attacker does, step by step, and what they get.
- **Fix:** the change that closes it, and the test that proves it.
- **Status:** OPEN
```

## Wave 2 leads

Each lead of the coordinator was checked against the code; "rejected" means no finding.

| Lead | Verdict | Findings |
| --- | --- | --- |
| 1. Citrus listeners on `::` | Confirmed: reachable from the network before the INPUT filter exists and after netd flushes it; worse on loopback, where any app can share the DNS listener | SAT-001, SAT-008, SAT-010 |
| 2. App port squatting | Confirmed in part: a harvested token is useless (the daemon checks the peer uid, `daemon/internal/ipc/app_server.go:152`), but the app keeps its grant across a daemon restart and talks to whoever holds the port | SAT-002 |
| 3. Intent API `FailureThrottle` | Confirmed: one global lock that drops even the right secret | SAT-012 |
| 4. Secrets in `ctl` argv | Confirmed, fixed by A2 during the audit (`ctl <method> -`). The WebUI and `device-probe.sh` still pass settings (no credentials) in argv, visible to root and `readproc` only | SAT-019 |
| 5. `runtime.yaml` and log redaction | Rejected. The redactor covers the controller secret, age keys, bearer tokens, `key=value` credentials and URLs; no log path prints profile YAML or JSON values (daemon logs, `citrus -t` output, updater errors). `runtime.yaml` and `.validate-*.yaml` are `0600` root in `run/`, next to `state/age.key` with the same protection, so the decrypted copy gives nobody more than they already have | none |
| 6. netd flush and re-assert | Confirmed for the iptables backend (filter INPUT, nat PREROUTING); the guard in filter OUTPUT survives; nothing re-asserts lost rules on either backend | SAT-008 |
| 7. early-guard fail-closed | Confirmed and worse: any probe error, not only a missing `packages.list`, leaves the boot without a guard | SAT-006 |
| 8. Reinstalled app uid | Confirmed: 5 s poll, and a DE directory created after `packages.list` leaves the uid unresolved | SAT-007 |
| 9. `core.update` supply chain | Rejected for the supply chain: Citrus checks the ed25519-signed manifest, the artifact SHA-256 and anti-rollback; zashboard is pinned by `external-ui-sha256`. A core that does not come up is not rolled back | SAT-016 |
| 10. `auth-issue` | Rejected: `admin.sock` is `0600` with `SO_PEERCRED` uid 0, and a token works only from the app id it was issued to | none |
| 11. KSU WebUI `ksu.exec` injection | Rejected for injection: methods are allowlisted (`module/webroot/src/main.ts:39`), params go through `JSON.stringify` and `shellQuote`, daemon data through `textContent`. No CSP as a second line | SAT-015 |
| 12. `release.yml` | Confirmed: the keystore was reachable from Gradle; fixed by A4 | SAT-009 |

| App lead | Verdict | Findings |
| --- | --- | --- |
| 1. zashboard WebView | Navigation stays on the controller origin, no JavaScript interface, no file or content access, secret only through `localStorage`; but the origin itself can be taken over, and the secret outlives a killed process | SAT-003, SAT-021 |
| 2. `SubscriptionDownloader` | https only (http only to loopback), 8 MiB enforced while reading, no https-to-http redirect, no URL in logs. Same-scheme redirects to LAN hosts are followed, but the provider already controls the whole proxy config, so a blind GET adds nothing | none |
| 3. Profiles, `RulesOverride`, daemon overrides | No YAML breakout; the daemon drops listener, secret and controller keys (`daemon/internal/core/runtime_config.go:20-26`) and pins the controller | none |
| 4. `core:ipc` | Token in memory only, one re-handshake after 401, no token in logs; the grant outlives a daemon restart | SAT-002 |
| 5. `core:citrus` | Loopback http only, WebSocket tickets, no secret in URLs; the cached secret is resent to whatever holds the port after a core restart | SAT-003 |
| 6. `RootShell` | Closed command set, no user data on the command line | none |
| 7. Manifest and resources | Exported components, network security config, data extraction rules, `IS_SENSITIVE` and the SAF size cap are right; screens with proxy credentials lack `FLAG_SECURE`; model classes print secrets in `toString()` | SAT-014, SAT-017 |

## Findings

| Id | Severity | Area | Owner |
| --- | --- | --- | --- |
| SAT-001 | Critical | DNS plane, Citrus DNS listener | A2, A1 |
| SAT-002 | High | App IPC client | A3, A2 |
| SAT-003 | High | Citrus controller, zashboard | A3, A2 |
| SAT-004 | Medium | Private DNS | A2, A1 |
| SAT-005 | Medium | Guard uids (SDK Runtime) | A2 |
| SAT-006 | Medium | early-guard | A2 |
| SAT-007 | Medium | Guard uids (reinstall, profiles) | A2 |
| SAT-008 | Medium | Rules lost underneath | A1, A2 |
| SAT-009 | Medium | Release signing | A4 |
| SAT-010 | Low | Listener exposure at start | A2 |
| SAT-011 | Low | iptables guard per family | A1 |
| SAT-012 | Low | Intent API | A3 |
| SAT-013 | Low | Trusted home Wi-Fi | A3, A2 |
| SAT-014 | Low | `FLAG_SECURE` | A3 |
| SAT-015 | Low | KSU WebUI | A2 |
| SAT-016 | Low | Core update | A2 |
| SAT-017 | Low | Model `toString()` | coordinator, A3 |
| SAT-018 | Low | Gradle dependencies | coordinator |
| SAT-019 | Low | `satsumad ctl` params | A2 |
| SAT-020 | Low | `device-verify.sh` | A4 |
| SAT-021 | Low | zashboard storage | A3 |

Final gate (A4, 2026-12-02, two rounds): every fix was read in the code. `gofmt`, `go vet` and
`go test -count=1 ./...` of the daemon (offline, `golang:1.26.11-bookworm`), the named Go tests
with `-v`, the netengine integration tests (`-tags integration`, privileged container, the DoT
guard included) and the Gradle test tasks of `core:model`, `core:ipc`, `core:citrus`, `core:ui`
and `feature:{settings,apps,integration,profiles,automation}`, rerun with `--rerun`, all pass.
Nothing was run on a device or in a real WebView.

### SAT-001: Any app can take over the DNS of the whole device through the Citrus DNS listener

- **Severity:** Critical
- **Owner:** A2 (core, readiness), A1 (listener ports); the socket option is in Citrus
- **Location:** `daemon/internal/netengine/plan/dns.go:21-27`, `daemon/internal/actor/desired.go:71`,
  `daemon/internal/netengine/constants.go:68-70`, `daemon/internal/core/runtime_dns.go:29`,
  `daemon/internal/core/supervisor.go:84,215`, `daemon/internal/core/dnsprobe.go:28-30`; Citrus
  `dns/server.go:160-166`, `common/sockopt/reuse_unix.go:9-12`, `hub/metrics/metrics.go:63-71`
- **Scenario:** while the proxy runs, the DNS plane DNATs TCP and UDP port 53 of every uid except
  the core, netd included, to `127.0.0.1:15353` and `[::1]:15353`. Citrus binds its DNS listener
  on `[::]:15353` and then sets `SO_REUSEADDR` and `SO_REUSEPORT` on the bound UDP socket. Linux
  lets a socket of any uid bind the same UDP port when both carry `SO_REUSEADDR`, and a socket
  bound to `127.0.0.1` wins over the wildcard one. So an ordinary app with a foreground service
  opens a UDP socket with `SO_REUSEADDR`, binds `127.0.0.1:15353` and from then on receives every
  DNS query of the device, those of locked apps included, and answers them: it learns every name
  the user resolves and sends any app to an address of its choice, or forwards the queries past
  the proxy. If it takes the port while the core is down (boot, crash restart, mode switch), the
  Citrus bind fails, `/readyz` still reports ready (it counts only the `listeners` section), and
  the daemon's DNS probe accepts the app's answer. Taking TCP `15354` or `15355` the same way
  before a start makes every start fail ("listeners failed to start") until failsafe. Reproduced
  on Linux 6.18 with a Go program in `golang:1.26.11-bookworm`: a root socket bound like Citrus,
  then uid 65534 bound `127.0.0.1:15353` with `SO_REUSEADDR` and received the query, the root
  socket nothing; without `SO_REUSEADDR` the bind failed; bound first, it made the root bind fail.
- **Fix:** move every loopback listener of the core (DNS, TPROXY, REDIRECT) to ports below 1024:
  apps have no `CAP_NET_BIND_SERVICE` and can neither take nor share them (the core runs as uid 0
  with its capabilities). In Citrus, stop setting `SO_REUSEADDR`/`SO_REUSEPORT` on the DNS socket.
  After each start and on the counters poll, check through sock_diag that no socket of another
  uid is bound to a listener port, and fail the start with that uid in the reason. Test: a socket
  of another uid on the DNS port fails the start.
- **Status:** FIXED: every listener is below 1024 (netengine DNSPort 953, TProxyPort 954, RedirPort 955; apiv1.DefaultAppPort 956, CitrusControllerAddr 127.0.0.1:957), the runtime config and the DNAT use the constants (TestGenerateRuntimeGolden, plan goldens), satsumad warns and `diag` shows `== ports ==` when `ip_unprivileged_port_start` is 957 or less (TestPortProtection); the reproduction repeated on port 953 with `ip_unprivileged_port_start` 1024: uid 65534 gets EACCES with and without `SO_REUSEADDR`, before and while the root socket listens, and the root socket gets the query. Follow-up, not a blocker: Citrus `dns/server.go` should stop setting `SO_REUSEADDR`/`SO_REUSEPORT` on the DNS socket

### SAT-002: The app keeps using the old app port after satsumad restarts, so any app receives its profiles, age key and settings

- **Severity:** High
- **Owner:** A3 (`core:ipc`), A2 (app listener)
- **Location:** `app/core/ipc/src/main/kotlin/org/getmikan/satsuma/core/ipc/session/DaemonSession.kt:43-51`,
  `app/core/ipc/src/main/kotlin/org/getmikan/satsuma/core/ipc/rpc/JsonRpcTransport.kt:45-51`,
  `app/core/ipc/src/main/kotlin/org/getmikan/satsuma/core/ipc/SatsumaDaemonClient.kt:94,106,162,171,181-203`,
  `app/core/ipc/src/main/kotlin/org/getmikan/satsuma/core/ipc/events/DaemonEventStream.kt:34-42`,
  `daemon/internal/ipc/app_server.go:45-55`
- **Scenario:** the grant (port and token) lives as long as the app process and is dropped only
  after HTTP 401 or a refused connection. When satsumad dies (crash, OOM kill), its port
  `127.0.0.1:15356`, or the ephemeral one it fell back to, stays free until `service.sh` restarts
  it. A local app binds that port and answers like the daemon: it echoes the JSON-RPC id with any
  result and accepts the `/events` WebSocket. The restarted daemon finds the port taken and
  silently listens on an ephemeral one; the app never sees a 401 or a refused connection and keeps
  talking to the impostor until the grant expires (24 h). The token is useless there, the payloads
  are not: `putProfile` (profile content with proxy credentials), `setAgeKey` (the age identity),
  `updateSettings` (trusted SSIDs and BSSIDs). The impostor can also answer `citrusCredentials`
  with a controller of its own on loopback and report a running proxy and lock.
- **Fix:** do not carry a grant across a daemon restart: drop it whenever the `/events` stream
  ends, and before any call that carries a secret, handshake again with `auth-issue`, which
  returns the port the daemon really holds. Stronger: `auth-issue` also hands out a server key and
  each response carries an HMAC of a nonce the app sent, checked before the app sends anything
  secret. An app port below 1024 (as in SAT-001) ends the squatting. Test: after a simulated daemon
  restart, a fake server on the old port never receives a profile or the age key.
- **Status:** FIXED: the app port is 956 with no fallback, satsumad waits for the port instead of moving (TestListenAppNeverFallsBack, TestListenRetryingWaitsForThePort, TestAppServerShutdownBeforeTheBind, TestAppServerContextEndsTheWait), and the app refuses a grant for a port of 1024 or above (AuthHandshakeTest.aGrantForAPortAnyAppCanBindIsRefused, SatsumaDaemonClientTest.aGrantForAPortAnyAppCanBindIsNeverUsed); a grant still outlives a daemon restart, but no app can bind 956 in between

### SAT-003: The Citrus controller secret goes to whatever holds 127.0.0.1:9090 after a core restart

- **Severity:** High
- **Owner:** A3 (`core:citrus`, zashboard), A2 (secret, controller check)
- **Location:** `daemon/internal/config/secret.go:19-28`; Citrus `hub/route/server.go:136-141,248-251`;
  `app/core/citrus/src/main/kotlin/org/getmikan/satsuma/core/citrus/internal/CitrusSession.kt:14`,
  `app/core/citrus/src/main/kotlin/org/getmikan/satsuma/core/citrus/internal/CitrusRest.kt:43-49,71`,
  `app/core/citrus/src/main/kotlin/org/getmikan/satsuma/core/citrus/internal/CitrusSockets.kt:34-39`,
  `app/core/data/src/main/kotlin/org/getmikan/satsuma/core/data/telemetry/TelemetryRepository.kt:30-36`,
  `app/feature/settings/src/main/kotlin/org/getmikan/satsuma/feature/settings/zashboard/ZashboardClient.kt:13-15`,
  `app/feature/settings/src/main/kotlin/org/getmikan/satsuma/feature/settings/zashboard/ZashboardScripts.kt:43-45`,
  `app/feature/settings/src/main/kotlin/org/getmikan/satsuma/feature/settings/zashboard/ZashboardScreen.kt:43-46`
- **Scenario:** every core restart (crash restart, a switch to or from TUN, `proxy.restart`, a
  core update) frees `127.0.0.1:9090` for a moment, and a local app binds it first. Citrus then
  cannot open its TCP controller, logs the error and runs on with the unix socket, which is all
  the daemon uses, so the start succeeds. The app's traffic, memory and connections streams
  reconnect with backoff to the cached endpoint and send `Authorization: Bearer <secret>` to
  `POST /auth/ws-ticket` on the impostor. Opening zashboard loads the impostor's page on the
  trusted origin, and the app's script writes the secret into that page's `localStorage`, where a
  secret left by a killed app process can already be waiting. The secret never changes (it
  survives daemon restarts and reboots), and Citrus retries the controller listener on its next
  reload, so once the impostor lets the port go it controls the real core: `PUT /configs` to send
  all traffic through its own server, `PATCH /configs` to open a `mixed-port` with `allow-lan`,
  `DELETE /connections`.
- **Fix:** daemon: before reporting the core ready and on every `citrus.credentials`, check through
  sock_diag that the listener on the controller port belongs to the core process, and fail with
  the holder's uid otherwise; generate a new secret for every core start. App: ask the daemon for
  the credentials again whenever a controller call or stream fails instead of retrying the cached
  endpoint; zashboard: clear the origin's storage (`WebStorage.deleteOrigin`) before loading and
  when the screen is disposed, not only on back. A controller port below 1024 (as in SAT-001)
  ends the squatting. Test: with another uid on the controller port the start fails and the app
  sends no Authorization header.
- **Status:** FIXED: the controller is 127.0.0.1:957 and `TrustedController` refuses ports of 1024 and above for calls and for zashboard (CitrusApiClientTest.aControllerOnAPortAnyAppCanBindIsRefused, ZashboardTargetTest.aDashboardOnAPortAnyAppCanBindIsRefused); every core start gets a new secret (TestSupervisorRotatesTheSecretOnEveryStart, TestNewCitrusSecretIsFreshEveryTime); credentials are asked for again after a failed call or stream (aFailedCallAsksSatsumadForTheControllerAgain, aCallThatWorkedKeepsTheCredentials, aFailedStreamAsksSatsumadForTheControllerAgain). The zashboard storage clearing does not reach localStorage: SAT-021

### SAT-004: With default settings, Private DNS carries locked apps' lookups past the proxy and the lock

- **Severity:** Medium
- **Owner:** A2 (defaults), A1 (data plane)
- **Location:** `daemon/internal/apiv1/settings.go:118-119,170-188`,
  `daemon/internal/netengine/plan/filter.go:34-39`, `daemon/internal/netengine/plan/dns.go:5-13`,
  `daemon/internal/netengine/plan/guard.go:100-101`, `daemon/internal/netmon/private_dns.go:18-19`
- **Scenario:** Android's default Private DNS mode is Automatic: when the network's resolver
  answers on port 853, netd sends every lookup over DNS over TLS. `reject_dot_853` defaults to
  false and the DNS plane captures port 53 only, so the lookups of every app, locked ones included,
  go straight to that resolver whether the proxy runs or not. The guard does not stop them: netd's
  DoT sockets are shared between apps and not owned by the app uid (plain port-53 sockets are,
  which is why the guard blocks those). On a network whose DHCP hands out 1.1.1.1 or 8.8.8.8, or
  with a Private DNS hostname set, the resolver's operator sees every name a locked app looks up.
  The only hint is a line on the Automation screen.
- **Fix:** default `reject_dot_853` to true while Private DNS is Automatic (lookups fall back to
  port 53, which the DNS plane captures); in hostname mode, carry netd's TCP/853 through the data
  plane instead of letting it out, and say on the locked-apps screen that hostname mode sends
  locked apps' lookups past the lock while the proxy is off. Test: plan test with Private DNS
  Automatic rejects TCP/853.
- **Verified:** the first fix rejected DoT only in the proxy table, which `tearDown` removes, so
  a stopped, paused or failed-safe proxy still let netd's DoT carry locked apps' lookups (the "or
  not" of the scenario). The second fix moved the reject into the guard, which stays up in those
  states.
- **Decision (after an independent review):** the reject in the guard was taken out again. With
  the proxy stopped, paused or in failsafe nothing captures port 53, so resetting TCP/853 there
  stopped no leak: netd fell back to plain UDP/53 for the whole phone, which the same resolver
  sees in clear text, and every other app lost DoT. The reject now lives only in the running
  `satsuma_proxy`, where the DNS plane captures what falls back to port 53. With the proxy off,
  locked apps still cannot connect anywhere (the guard), and netd may resolve their names over
  Private DNS: that is the residual, and the lock promises no traffic, not hidden lookups.
- **Status:** FIXED: while the proxy runs, `reject_dot_853` defaults to true and applies unless Private DNS has a hostname (TestBuildDesiredRejectsDoTUnlessPrivateDNSHasAHostname, TestPrivateDNSModeDecidesTheDoTRejectAndAFailedApplyIsRetried, TestMonitorRecheckFindsAPrivateDNSChange); the guard never matches a port (TestGuardNeverMatchesPorts, TestComputeGuardIgnoresDoT; TestIntegrationNftablesGuardLeavesDoTAlone and TestIntegrationIptablesGuardLeavesDoTAlone: with an app locked, uid 0 and a free uid still reach :853); a guard file of the build that stored reject_dot_853 still loads (TestGuardStoreIgnoresUnknownFields); hostname mode is warned about on Apps → Lock, not proxied (AppsViewModelTest.privateDnsWithAProviderHostnameIsFlagged); residual: with the proxy off, netd may resolve locked apps' names over Private DNS

### SAT-005: SDK Runtime processes of a locked app are not locked

- **Severity:** Medium
- **Owner:** A2
- **Location:** `daemon/internal/actor/guard.go:22-34`, `daemon/internal/netengine/constants.go:77`
- **Scenario:** on Android 13 and later an app that uses runtime-enabled SDKs (ad and analytics
  SDKs of the Privacy Sandbox) runs them in an SDK Runtime process with uid `app uid + 10000`
  (20000-29999 in each user), which has network access. `computeGuard` locks only the package uid,
  so the SDK code of a locked app reaches the network directly; the split data plane does not
  proxy it either. Checklist item D (SDK Runtime) is not met.
- **Fix:** add `uid + 10000` for every locked and every proxied package uid (it already passes
  `IsAppUID`). Test in `computeGuard` and the split scope.
- **Status:** FIXED: `withSDKRuntime` adds uid + 10000 for locked, home-OK and split uids, and the persisted guard carries them to early-guard (TestComputeGuard, TestComputeScope, TestWithSDKRuntime)

### SAT-006: early-guard gives up on any probe error, leaving the boot without a lock

- **Severity:** Medium
- **Owner:** A2
- **Location:** `daemon/cmd/satsumad/engine_commands.go:30-39,56-65`,
  `daemon/internal/netengine/engine/guard.go:9-17`, `daemon/internal/netengine/probe/prober.go:79`,
  `module/service.sh:53-56`
- **Scenario:** `early-guard` builds the engine through `newEngine`, which runs the full kernel
  probe (nftables, iptables-restore for IPv4 and IPv6) and fails on any error the probe reports: a
  probe step that could not clean up after itself, an unreadable kernel release, or the 3-second
  budget running out on a slow cold boot. Then no guard is raised, although `ApplyGuardOnly` needs
  no probe at all. satsumad starts only after `sys.boot_completed`, so locked apps that run at boot
  (boot receivers, push, sync) have no lock from Zygote until the daemon is up.
- **Fix:** in `cmdEarlyGuard`, create the engine with `engine.New` and call `ApplyGuardOnly`
  directly with the whole budget; keep the probe for `recover-clean` and `diag`. Test: with a
  failing prober, early-guard still applies the saved guard.
- **Status:** FIXED: early-guard builds the engine without a probe and calls `ApplyGuardOnly` with the whole 3 s budget (`raiseSavedGuard`; TestEarlyGuardNeedsNoProbe, TestEarlyGuardWithoutASavedState)

### SAT-007: A reinstalled locked app, or one in a work profile started later, can stay unlocked

- **Severity:** Medium
- **Owner:** A2
- **Location:** `daemon/internal/uids/source.go:39-41`, `daemon/internal/uids/snapshot.go:32-53`,
  `daemon/internal/actor/guard_apply.go:79-99`, `daemon/internal/actor/actor.go:21`
- **Scenario:** a package counts as installed for a user only while
  `/data/user_de/<user>/<package>` exists, and the snapshot is reloaded only when `packages.list`
  changes (polled every 5 s). A locked app reinstalled with a new uid runs unlocked until the next
  poll. Worse, when the DE directory appears after `packages.list` was written, the uid stays
  unresolved until some other package changes: PackageManager creates DE data only for running
  users, so an app installed or updated while the work profile is stopped gets its DE directory
  when the profile starts. That locked app then runs without the lock indefinitely, and
  `guard.status` shows it as unresolved.
- **Fix:** resolve a locked package for every existing user from `packages.list` alone (locking a
  uid without a process is harmless), watch `packages.list` with inotify instead of polling, and
  re-resolve unresolved locked packages on every poll. Test: a snapshot without the DE directory
  still yields the uid.
- **Status:** FIXED: a locked package resolves from `packages.list` alone for every user (TestPackageUIDWithoutTheDataDirectory), and the package version also follows `/data/user_de` and its user directories, so a profile that starts later triggers a reload (TestPackageVersionFollowsTheDataDirectories, TestPackageInstallResolvesALockedApp); still a 5 s poll without inotify, so a reinstalled app is locked within one poll

### SAT-008: Rules removed underneath the daemon are never put back

- **Severity:** Medium
- **Owner:** A1 (engine), A2 (poll)
- **Location:** `daemon/internal/netengine/iptables/builtin.go:23-35`,
  `daemon/internal/netengine/iptables/script.go:70-74`, `daemon/internal/actor/plan.go:141-144`,
  `daemon/internal/actor/guard_apply.go:28-31,60-73`
- **Scenario:** with the iptables backend the proxy table hooks filter INPUT and nat PREROUTING.
  When netd restarts (a crash; init restarts zygote with it), it flushes those built-in chains
  (they are netd's exclusive chains), and Satsuma's jumps are gone; filter OUTPUT, which holds the
  guard, is kept. The actor applies rules only when the desired state changes (`reflect.DeepEqual`
  in `applyEngine` and `applyGuard`), so after this soft reboot the Citrus listeners answer the
  network (SAT-010 without a time limit) and, with the hotspot proxy on, tethered clients' DNS
  (and their TCP in REDIRECT mode) goes out directly, until a setting or the network changes. The
  same holds on either backend when another root tool flushes the guard or the proxy table: the
  10 s counters poll only logs the error.
- **Fix:** let the engine verify its hooks (nft tables, iptables jumps) and re-apply the last state
  when they are missing; call it from the counters poll and on network events. Test: delete a jump
  in the fake backend and the next poll restores it.
- **Status:** FIXED: `Engine.Reassert` puts back missing tables, chains, jumps, rules and routes (TestIntegrationReassertNftables, TestIntegrationReassertIptables, run with `-tags integration` in a privileged container); the actor calls it on every 10 s poll with nftables, every 30 s with iptables, and on every network event (TestPollChecksTheRulesByBackend, TestNetworkEventPutsBackMissingRules)

### SAT-009: The release signing key was reachable from Gradle and its plugins

- **Severity:** Medium
- **Owner:** A4
- **Location:** `.github/workflows/release.yml:77-164`
- **Scenario:** the APK job decoded the keystore and exported its passwords before
  `./gradlew assembleRelease`, so every Gradle plugin and build dependency, any of them compromised
  upstream, ran where it could read the key and its passwords and send them out.
- **Fix:** `apk` builds the unsigned APK without secrets or environment; `sign` checks out nothing
  and runs only `actions/download-artifact` and `actions/upload-artifact`, decodes the keystore
  into `$RUNNER_TEMP` with umask 077, signs with the SDK's `zipalign` and `apksigner` (passwords
  from the environment, never argv), verifies, and deletes the keystore with `if: always()`.
- **Status:** FIXED: `release.yml` split into `apk` (no secrets) and `sign` (environment `release`, no checkout); actionlint 1.7.12 (`rhysd/actionlint@sha256:b1934ee5f1c509618f2508e6eb47ee0d3520686341fec936f3b79331f9315667`) and shellcheck 0.11.0 clean

### SAT-010: Citrus listeners answer the network until the proxy rules are in place

- **Severity:** Low
- **Owner:** A2
- **Location:** `daemon/internal/core/runtime_config.go:121-136`,
  `daemon/internal/core/runtime_input.go:81-87`, `daemon/internal/core/runtime_dns.go:29`,
  `daemon/internal/actor/lifecycle.go:94-104`, `daemon/internal/netengine/plan/filter.go:9-27`
- **Scenario:** the DNS, TPROXY and REDIRECT listeners bind `::` (or `0.0.0.0`), and only the
  proxy table's `filter_in` chain keeps them local. `bringUp` starts the core and waits until it is
  ready (up to 15 s) before `ApplyProxy` creates that chain, on every start, the autostart after
  boot included. In that window a host on the same Wi-Fi, or a hotspot client, can use the phone's
  DNS listener as an open resolver and find Satsuma by its ports.
- **Fix:** bind the listeners to `127.0.0.1` and `::1` (and point TPROXY there) while the hotspot
  proxy is off; with it on, create `filter_in` before starting the core, for example in the guard
  table, which already outlives starts. Test: plan test of the listener addresses.
- **Status:** FIXED: `bringUp` calls the new `Engine.PrepareProxy` before `Citrus.Start`; it puts `satsuma_proxy` in place with only `filter_in` (`plan.ProxyListeners`, the same chain and sets as the whole table, no policy routing), `ApplyProxy` then replaces the table atomically with `filter_in` in both versions, and `TeardownProxy` and `recover-clean` remove it like the whole table, so a failed start leaves nothing (TestListenersAreKeptLocalBeforeTheCoreStarts: prepare, then citrus.start, then apply; TestStartStopsWhenTheListenersCannotBeKeptLocal; TestFailedStartRemovesThePreparedFilter; TestProxyListenersIsTheInputFilterAlone; TestPrepareProxyKeepsTheListenersLocalFirst; TestPreparedProxyFollowsTheNetworkAndIsTornDown; TestIntegrationNftablesListenersStayLocalFromTheStart and TestIntegrationIptablesListenersStayLocalFromTheStart: in network namespaces joined by a veth pair, a host on the link reaches a listener on [::]:953 until PrepareProxy, gets silence after it and after ApplyProxy while lo still connects, and reaches it again after TeardownProxy)

### SAT-011: The iptables guard can update IPv4 and leave IPv6 behind

- **Severity:** Low
- **Owner:** A1
- **Location:** `daemon/internal/netengine/iptables/backend.go:36-49`,
  `daemon/internal/netengine/guard/keeper.go:36-55`
- **Scenario:** without usable nftables the guard falls back to iptables-restore, one run per
  family. When the IPv4 run succeeds and the IPv6 run fails (the xtables lock held past the 5 s
  wait, a missing ip6tables module), the keeper returns an error and the actor keeps the old state
  as applied, but the kernel holds the new IPv4 guard and the old IPv6 one: an app locked by this
  change keeps IPv6 until some later input change re-applies the guard.
- **Fix:** retry a failed guard apply on the next poll instead of waiting for an input change, and
  report a half-applied guard in `guard.status`. Test: a fake restore that fails for IPv6 only.
- **Status:** FIXED: a failed guard apply stays dirty and every poll retries it (TestPollRetriesAFailedGuardApply); the keeper keeps the requested guard and `Reassert` finishes a half-applied iptables guard (TestHalfAppliedIptablesGuardIsRetried, with a failing ip6tables-restore); `guard.status` reports the last successful apply and the failure is logged

### SAT-012: Any app can keep the Intent API locked out

- **Severity:** Low
- **Owner:** A3
- **Location:** `app/feature/integration/src/main/kotlin/org/getmikan/satsuma/feature/integration/control/FailureThrottle.kt:20-24`,
  `app/feature/integration/src/main/kotlin/org/getmikan/satsuma/feature/integration/control/ControlRequestHandler.kt:34-38`
- **Scenario:** while the Intent API is on, its receiver can be found through its intent filter.
  Five wrong secrets a minute from any app keep the one global throttle locked, and a locked
  throttle drops requests with the right secret too, so the user's Tasker or MacroDroid profiles
  stop working for as long as the other app keeps sending. A receiver cannot tell senders apart,
  so a per-sender limit is not possible.
- **Fix:** compare the secret first (constant time, cheap) and let the right secret through even
  while the throttle is locked; keep the throttle for wrong secrets only. A 256-bit secret needs no
  lockout against guessing. Test: locked throttle plus the right secret runs the command.
- **Status:** FIXED: `FailureThrottle` is gone; the checks are switch, secret, command, and wrong secrets never block the right one (ControlRequestHandlerTest and ControlReceiverTest aFloodOfWrongSecretsNeverLocksOutTheRightOne)

### SAT-013: Trusted home Wi-Fi can be imitated, and the app does not say so

- **Severity:** Low
- **Owner:** A3 (texts), A2 (parser)
- **Location:** `app/feature/automation/src/main/res/values/strings.xml:21`,
  `app/feature/apps/src/main/res/values/strings.xml:15`, `daemon/internal/netmon/wifi_parse.go:71,94-97`
- **Scenario:** an access point that copies the home SSID and BSSID (any hostapd sets both)
  becomes trusted: locked apps with home access go out directly through it, and "Pause on trusted
  Wi-Fi" stops the proxy for everything. Both screens present SSID plus BSSID as the safeguard.
  Besides, `cutSSID` ends a quoted SSID at the first `", BSSID: `, so an SSID that contains that
  text and a MAC is read as the home network whatever the real BSSID is, and
  `Supplicant state: COMPLETED` is searched anywhere in the line, the SSID included.
- **Fix:** say on both screens that a nearby attacker can imitate a trusted network; take the
  BSSID after the last `", BSSID: "` and the state from its own field (or read both through
  nl80211); optionally check the gateway MAC as a third factor (checklist D). Test: parser cases
  with such SSIDs.
- **Status:** FIXED: the SSID ends at the last `", BSSID: ` within 32 bytes and the supplicant state is read from its own field (TestParseWifiInfoWithHostileSSIDs); `automation_trusted_hint` and `apps_lock_home_hint` (EN, RU) say that a nearby access point can imitate a trusted network; no gateway MAC factor

### SAT-014: Screens with proxy credentials allow screenshots and recents thumbnails

- **Severity:** Low
- **Owner:** A3
- **Location:** `app/feature/profiles/src/main/kotlin/org/getmikan/satsuma/feature/profiles/editor/ProfileEditorScreen.kt:120`,
  `app/feature/profiles/src/main/kotlin/org/getmikan/satsuma/feature/profiles/AddSubscriptionDialog.kt:35-40`
- **Scenario:** the profile editor shows the whole profile (server passwords, UUIDs, share links)
  and the subscription dialog the URL with its token, without `FLAG_SECURE`, so they end up in the
  recents thumbnail, in screen recordings and in screenshots users share when they ask for help.
  Only the Intent API screen sets the flag (checklist A).
- **Fix:** move `SecureWindowWhile` from `feature:integration` to `core:ui` and use it on the
  profile editor and the subscription dialog. Test: the flag is set while the editor is shown.
- **Status:** FIXED: `SecureWindowWhile` moved to `core:ui` and covers the profile editor and the subscription dialog (SecureWindowTest.theFlagIsSetOnlyWhileActive, aDialogShownMeanwhileTakesTheFlagToo; SecureScreensTest.theEditorIsKeptOutOfScreenshotsWhileShown, theSubscriptionDialogIsKeptOutOfScreenshots)

### SAT-015: The KSU WebUI has no Content-Security-Policy

- **Severity:** Low
- **Owner:** A2
- **Location:** `module/webroot/index.html:3-6`
- **Scenario:** the WebUI runs inside the root manager with `ksu.exec`, so any script that gets
  into the page runs commands as root. Nothing does today, but no policy would stop a future
  `innerHTML` or injected `<script>` (checklist H).
- **Fix:** add `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">`
  (the inline `<style>` needs `style-src`, or move it to a file and allow `'self'`).
- **Status:** FIXED: `index.html` sets `default-src 'none'; script-src 'self'; style-src 'self'; base-uri 'none'; form-action 'none'`, the styles moved to `style.css` (packaged by `copy_webroot`), no inline script, style or handler is left; checked in a browser by A2, not inside a real KSU WebView

### SAT-016: A core update that does not come up is never rolled back

- **Severity:** Low
- **Owner:** A2
- **Location:** `daemon/internal/core/updater.go:59-95`; Citrus `component/updater/update_core.go:247-296`
- **Scenario:** Citrus verifies the update, backs the running binary up to `citrus-backup/` and
  restores it only when the replacement itself fails. When the new core installs but never becomes
  ready (a regression, a kernel feature it needs), the daemon only reports `failed`; the supervisor
  restarts the same binary until failsafe, and the proxy stays down until the module is
  reinstalled.
- **Fix:** when the core is not ready after an upgrade, put `citrus-backup/` back, restart, and
  report both. Test: updater with a fake client whose core never becomes ready.
- **Status:** FIXED: a core that is not ready after an upgrade is replaced by the copy in `bin/citrus-backup/` and restarted, and both are reported (TestUpdaterRollsBackACoreThatNeverBecomesReady, TestBinaryRollbackRestoresTheBackup, TestRestartCoreAfterARollback)

### SAT-017: Model classes print secrets in toString()

- **Severity:** Low
- **Owner:** coordinator (`core:model` is frozen), then A3
- **Location:** `app/core/model/src/main/kotlin/org/getmikan/satsuma/core/model/AuthGrant.kt:9-20`,
  `app/core/model/src/main/kotlin/org/getmikan/satsuma/core/model/CitrusCredentials.kt:7-15`,
  `app/core/model/src/main/kotlin/org/getmikan/satsuma/core/model/ProfileContent.kt:6-12`,
  `app/core/model/src/main/kotlin/org/getmikan/satsuma/core/model/rpc/AgeKeyParams.kt:8-10`,
  `app/core/model/src/main/kotlin/org/getmikan/satsuma/core/model/rpc/ProfilePutParams.kt:8-14`,
  `app/core/model/src/main/kotlin/org/getmikan/satsuma/core/model/rpc/ValidateParams.kt:7-9`
- **Scenario:** these data classes generate a `toString()` with the bearer token, the controller
  secret, the profile content or the age key. No code logs them today, but one string template in
  a log line, a crash reporter or an exception message would put the secret into logcat
  (checklist A). `CitrusEndpoint` and `ZashboardTarget` override `toString()` for this reason.
- **Fix:** override `toString()` in these classes without the secret; a unit test checks that the
  secret is not in the string.
- **Status:** FIXED: `toString()` of AuthGrant, CitrusCredentials, ProfileContent, AgeKeyParams, ProfilePutParams and ValidateParams prints `<redacted>` or the content length (`core:model` Redaction.kt; SecretToStringTest)

### SAT-018: Gradle dependencies are not verified

- **Severity:** Low
- **Owner:** coordinator (`app/gradle/**` is frozen)
- **Location:** `app/gradle/` (no `verification-metadata.xml`)
- **Scenario:** the wrapper is pinned (`distributionSha256Sum`, `wrapper-validation`), but plugins
  and libraries come from Google Maven, Maven Central and the plugin portal on trust. A replaced
  artifact (a compromised repository, mirror or publisher account) runs in the release build and
  ships in the signed APK; after SAT-009 it can no longer take the key, but it can still change the
  app (checklist J).
- **Fix:** `./gradlew --write-verification-metadata sha256 assembleRelease testDebugUnitTest lint`
  and commit `gradle/verification-metadata.xml`; Gradle then fails on any unknown or changed
  artifact. Review the file with every dependency bump.
- **Status:** ACCEPTED: Dependencies resolve per group from one repository (com.android/androidx only from Google Maven, settings.gradle.kts content filters), the wrapper is pinned by SHA-256 and validated in CI, and signing is isolated from Gradle (SAT-009). Checksum verification is not enabled: it needs per-OS aapt2 entries and a metadata refresh on every dependency bump.

### SAT-019: satsumad ctl took its params only from the command line

- **Severity:** Low
- **Owner:** A2
- **Location:** `daemon/cmd/satsumad/admin_commands.go:47-91`
- **Scenario:** `satsumad ctl secrets.set_age_key '<json>'` was the only way to pass params, so
  the age identity went into `/proc/<pid>/cmdline`, readable by root and the `readproc` group
  (`adb shell`), and into the shell history of whoever typed it.
- **Fix:** `ctl <method> -` reads the params from stdin, at most `ipc.MaxBody`; tests in
  `daemon/cmd/satsumad/main_test.go:60-84`.
- **Status:** FIXED: A2 added stdin params during the audit; `go test -count=1 ./cmd/satsumad/` passes (`golang:1.26.11-bookworm`, offline module cache)

### SAT-020: device-verify ran a root script from /data/local/tmp

- **Severity:** Low
- **Owner:** A4
- **Location:** `scripts/device-verify.sh:85-93`, `scripts/device-probe.sh:19-21,36-57`
- **Scenario:** `device-verify.sh` pushed `device-probe.sh` to `/data/local/tmp` and ran it with
  `su`. That directory belongs to the shell uid, so `adb shell` or an app running as shell
  (Shizuku clients) could swap the script between push and run and get root; root also wrote the
  tcpdump capture there under a fixed name, which a planted symlink could redirect.
- **Fix:** the probe reaches root's `sh -s` on `adb shell -T` stdin and never lands on the device;
  the capture goes into a `mktemp -d` directory (0700, random name) that is removed afterwards.
- **Status:** FIXED: probe fed to `sh -s` over adb stdin, capture in `mktemp -d`; `sh -n` and shellcheck 0.11.0 (`koalaman/shellcheck-alpine:stable`) clean

### SAT-021: Leaving zashboard leaves the controller secret in the WebView's localStorage

- **Severity:** Low
- **Owner:** A3
- **Location:** `app/feature/settings/src/main/kotlin/org/getmikan/satsuma/feature/settings/zashboard/WebOriginStorage.kt:6-9`,
  `app/feature/settings/src/main/kotlin/org/getmikan/satsuma/feature/settings/zashboard/ZashboardScreen.kt:70,86`,
  `app/feature/settings/src/main/kotlin/org/getmikan/satsuma/feature/settings/zashboard/ZashboardScripts.kt:40-41`;
  Chromium `android_webview/browser/aw_quota_manager_bridge.cc` (`DeleteOriginFramework`)
- **Scenario:** found while verifying SAT-003. The script that blanked the stored password on leaving
  was replaced by `WebStorage.deleteOrigin(origin)` before the page loads and when the screen goes
  away. In Android WebView `deleteOrigin` clears only the origin's file systems and IndexedDB
  (`REMOVE_DATA_MASK_FILE_SYSTEMS | REMOVE_DATA_MASK_INDEXEDDB`); localStorage, where zashboard
  keeps its backends and where the app's script writes the secret, stays. So the secret of the
  running core now remains in the app's WebView storage after the screen closes, where before the
  back button blanked it. ZashboardScreenTest passes because `OriginStorage` is a fake and cannot
  tell which storage is cleared. Not exploitable today: only the app and root read that storage,
  backups exclude it, no app can serve the origin (port 957), and the secret changes with every
  core start; it contradicts "kept in memory only" and the screen's own comment.
- **Fix:** clear localStorage itself: `WebStorage.getInstance().deleteAllData()` (it includes the
  HTML5 Web Storage API, and zashboard is the app's only WebView), or blank the password with the
  old script on leaving and before the page loads.
- **Status:** FIXED: `WebViewStorage.clear` (formerly `WebOriginStorage`) calls `WebStorage.deleteAllData()`, which includes HTML5 Web Storage, before `loadUrl` and on dispose, and the arrow and the last back run the `forget` script that blanks the stored password before the screen closes (ZashboardScreenTest.localStorageIsClearedBeforeThePageLoads, localStorageIsClearedWhenTheScreenGoesAway, leavingBlanksTheStoredPasswordFirst, with the Robolectric shadow `RecordingWebStorage` recording which WebStorage call ran); not checked in a real WebView
