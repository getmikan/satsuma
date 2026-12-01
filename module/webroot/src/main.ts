// KSU WebUI of the Satsuma module: the state of the daemon, start/stop and
// the data plane. Every call goes through "satsumad ctl" over the root
// manager's ksu.exec; nothing typed by the user reaches a command line.

interface KsuBridge {
  exec(command: string, options: string, callback: string): void;
}

declare const ksu: KsuBridge | undefined;

interface ExecResult {
  errno: number;
  stdout: string;
  stderr: string;
}

interface DaemonStatus {
  state: string;
  mode: string;
  effective_mode: string | null;
  reason: string;
  daemon: { version: string; pid: number };
  citrus: { running: boolean; version: string; restarts: number };
  guard: { enabled: boolean; active: boolean; locked: unknown[]; blocked_packets: number };
  network: { default_iface: string; wifi_ssid: string; on_trusted_wifi: boolean };
  active_profile: { id: string; name: string } | null;
}

interface Settings {
  mode: string;
  [field: string]: unknown;
}

const DAEMON = "/data/adb/satsuma/bin/satsumad";
const DASHBOARD_URL = "http://127.0.0.1:957/ui/";
const REFRESH_MS = 3000;

// The only methods and values that ever reach the shell.
const METHODS = ["daemon.status", "proxy.start", "proxy.stop", "proxy.restart", "settings.get", "settings.update"] as const;
type Method = (typeof METHODS)[number];
const MODES = ["tproxy", "tun", "redirect", "mixed"] as const;
type Mode = (typeof MODES)[number];

let callbackSeq = 0;

function exec(command: string): Promise<ExecResult> {
  return new Promise((resolve, reject) => {
    if (typeof ksu === "undefined") {
      reject(new Error("the KernelSU WebUI bridge is not available"));
      return;
    }
    const callbacks = window as unknown as Record<string, unknown>;
    const name = `satsuma_exec_${Date.now()}_${callbackSeq++}`;
    callbacks[name] = (errno: number, stdout: string, stderr: string) => {
      delete callbacks[name];
      resolve({ errno, stdout, stderr });
    };
    try {
      ksu.exec(command, "{}", name);
    } catch (error) {
      delete callbacks[name];
      reject(error instanceof Error ? error : new Error(String(error)));
    }
  });
}

// shellQuote wraps a value in single quotes; a quote inside becomes '\''.
function shellQuote(value: string): string {
  return "'" + value.replace(/'/g, "'\\''") + "'";
}

async function ctl(method: Method, params?: object): Promise<unknown> {
  if (!METHODS.includes(method)) {
    throw new Error(`method ${method} is not allowed`);
  }
  let command = `${DAEMON} ctl ${method}`;
  if (params !== undefined) {
    command += " " + shellQuote(JSON.stringify(params));
  }
  const result = await exec(command);
  if (result.errno !== 0) {
    throw new Error(result.stderr.trim() || `satsumad exited with ${result.errno}`);
  }
  return JSON.parse(result.stdout) as unknown;
}

function element<T extends HTMLElement>(id: string): T {
  const found = document.getElementById(id);
  if (found === null) {
    throw new Error(`missing #${id}`);
  }
  return found as T;
}

function setText(id: string, text: string): void {
  element(id).textContent = text === "" ? "—" : text;
}

function showMessage(text: string): void {
  element("message").textContent = text;
}

function render(status: DaemonStatus): void {
  const state = element("state");
  state.textContent = status.state;
  state.className = status.state;
  setText("mode", status.mode);
  setText("effective", status.effective_mode ?? "");
  setText("profile", status.active_profile ? status.active_profile.name : "");
  const core = status.citrus.running ? `${status.citrus.version}, restarts ${status.citrus.restarts}` : "not running";
  setText("core", core);
  const guard = status.guard.enabled
    ? `${status.guard.active ? "active" : "inactive"}, ${status.guard.locked.length} locked, ${status.guard.blocked_packets} blocked`
    : "off";
  setText("guard", guard);
  const wifi = status.network.wifi_ssid ? `, ${status.network.wifi_ssid}${status.network.on_trusted_wifi ? " (trusted)" : ""}` : "";
  setText("network", status.network.default_iface + wifi);
  setText("reason", status.reason);
  element<HTMLSelectElement>("mode-select").value = status.mode;
  element("daemon").textContent = `satsumad ${status.daemon.version}, pid ${status.daemon.pid}`;
}

async function refresh(): Promise<void> {
  try {
    render((await ctl("daemon.status")) as DaemonStatus);
  } catch (error) {
    showMessage(error instanceof Error ? error.message : String(error));
  }
}

// busy disables the controls while a call runs and reports its failure.
async function busy(action: () => Promise<void>): Promise<void> {
  const controls = Array.from(document.querySelectorAll<HTMLButtonElement | HTMLSelectElement>("button, select"));
  controls.forEach((control) => (control.disabled = true));
  showMessage("");
  try {
    await action();
  } catch (error) {
    showMessage(error instanceof Error ? error.message : String(error));
  } finally {
    controls.forEach((control) => (control.disabled = false));
    await refresh();
  }
}

function isMode(value: string): value is Mode {
  return (MODES as readonly string[]).includes(value);
}

async function changeMode(mode: string): Promise<void> {
  if (!isMode(mode)) {
    throw new Error(`unknown mode ${mode}`);
  }
  const settings = (await ctl("settings.get")) as Settings;
  if (settings.mode === mode) {
    return;
  }
  await ctl("settings.update", { settings: { ...settings, mode } });
}

function bind(): void {
  element("start").addEventListener("click", () => void busy(async () => void (await ctl("proxy.start"))));
  element("stop").addEventListener("click", () => void busy(async () => void (await ctl("proxy.stop"))));
  element("restart").addEventListener("click", () => void busy(async () => void (await ctl("proxy.restart"))));
  const select = element<HTMLSelectElement>("mode-select");
  select.addEventListener("change", () => void busy(() => changeMode(select.value)));
  element("dashboard").addEventListener("click", () =>
    void busy(async () => {
      const result = await exec(`am start -a android.intent.action.VIEW -d ${shellQuote(DASHBOARD_URL)}`);
      if (result.errno !== 0) {
        throw new Error(result.stderr.trim() || "cannot open the dashboard");
      }
    }),
  );
}

bind();
void refresh();
setInterval(() => {
  if (document.visibilityState === "visible") {
    void refresh();
  }
}, REFRESH_MS);
