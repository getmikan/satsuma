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
const APP_ACTIVITY = "org.getmikan.satsuma/.MainActivity";
const REFRESH_MS = 3000;

// The only methods and values that ever reach the shell.
const METHODS = ["daemon.status", "proxy.start", "proxy.stop", "proxy.restart", "settings.get", "settings.update"] as const;
type Method = (typeof METHODS)[number];
const MODES = ["tproxy", "tun", "redirect", "mixed"] as const;
type Mode = (typeof MODES)[number];

// States in which the proxy is up or on its way up: the main button stops it.
const ACTIVE_STATES = ["running", "starting", "restarting", "paused"];

// ---- Strings ----------------------------------------------------------------

const EN = {
  start: "Start",
  stop: "Stop",
  restart: "Restart",
  details: "Details",
  profile: "Profile",
  core: "Core",
  guard: "Anti-Leak Lock",
  network: "Network",
  dataPlane: "Data plane",
  dashboard: "Dashboard",
  app: "Satsuma app",
  appHint: "Profiles, apps, settings",
  openApp: "Open the Satsuma app",
  none: "not selected",
  coreStopped: "not running",
  restarts: "restarts",
  guardOff: "off",
  guardOn: "on",
  guardIdle: "standing by",
  apps: "apps",
  blocked: "blocked",
  trusted: "trusted",
  effective: "Working as",
  noProfileTitle: "No profile selected",
  noProfileBody: "Satsuma needs a profile to start. Add a subscription or pick a profile in the app, then press Start.",
  offlineTitle: "The daemon is not answering",
  offlineBody: "satsumad may still be starting after boot. If this stays, reinstall the module or reboot.",
  noBridge: "This page only works inside the WebUI of KernelSU or another root manager.",
  cannotOpen: "Cannot open it",
  states: {
    stopped: "Stopped",
    starting: "Starting…",
    running: "Running",
    restarting: "Restarting…",
    paused: "Paused",
    failsafe: "Failsafe",
    stopping: "Stopping…",
    offline: "Daemon offline",
  } as Record<string, string>,
  pid: "pid",
};

type Strings = typeof EN;

const RU: Strings = {
  start: "Запустить",
  stop: "Остановить",
  restart: "Перезапуск",
  details: "Состояние",
  profile: "Профиль",
  core: "Ядро",
  guard: "Anti-Leak Lock",
  network: "Сеть",
  dataPlane: "Режим перехвата",
  dashboard: "Панель",
  app: "Приложение Satsuma",
  appHint: "Профили, приложения, настройки",
  openApp: "Открыть приложение Satsuma",
  none: "не выбран",
  coreStopped: "не запущено",
  restarts: "перезапусков",
  guardOff: "выключен",
  guardOn: "включён",
  guardIdle: "в ожидании",
  apps: "прилож.",
  blocked: "заблокировано",
  trusted: "доверенная",
  effective: "Сейчас работает как",
  noProfileTitle: "Профиль не выбран",
  noProfileBody: "Без профиля Satsuma не запустится. Добавьте подписку или выберите профиль в приложении, потом нажмите «Запустить».",
  offlineTitle: "Демон не отвечает",
  offlineBody: "satsumad может ещё запускаться после загрузки. Если так и останется, переустановите модуль или перезагрузите телефон.",
  noBridge: "Эта страница работает только внутри WebUI KernelSU или другого root-менеджера.",
  cannotOpen: "Не удалось открыть",
  states: {
    stopped: "Остановлен",
    starting: "Запускается…",
    running: "Работает",
    restarting: "Перезапускается…",
    paused: "На паузе",
    failsafe: "Аварийный режим",
    stopping: "Останавливается…",
    offline: "Демон недоступен",
  },
  pid: "pid",
};

const T: Strings = (navigator.language || "en").toLowerCase().startsWith("ru") ? RU : EN;

// ---- The bridge -------------------------------------------------------------

class NoBridgeError extends Error {}

let callbackSeq = 0;

function exec(command: string): Promise<ExecResult> {
  return new Promise((resolve, reject) => {
    if (typeof ksu === "undefined") {
      reject(new NoBridgeError(T.noBridge));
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

// ---- Rendering --------------------------------------------------------------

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

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

// cleanReason drops the RPC framing ("rpc error -32012: invalid_state: ")
// from a reason so that only its words are shown.
function cleanReason(reason: string): string {
  return reason.replace(/^rpc error -?\d+:\s*/i, "").replace(/^[a-z_]+:\s*/, "").trim();
}

function isNoProfile(text: string): boolean {
  return /no active profile/i.test(text);
}

function showMessage(text: string): void {
  const message = element("message");
  message.textContent = text;
  message.hidden = text === "";
}

function showNotice(title: string, body: string, withApp: boolean): void {
  element("notice").hidden = false;
  element("notice-title").textContent = title;
  element("notice-body").textContent = body;
  element("open-app").hidden = !withApp;
}

function hideNotice(): void {
  element("notice").hidden = true;
}

let lastState = "";

function renderState(state: string): void {
  lastState = state;
  document.body.dataset.state = state;
  setText("state", T.states[state] ?? state);
  const active = ACTIVE_STATES.includes(state);
  const toggle = element<HTMLButtonElement>("toggle");
  toggle.textContent = active ? T.stop : T.start;
  toggle.className = active ? "danger" : "primary";
}

function render(status: DaemonStatus): void {
  renderState(status.state);
  element("version").textContent = `v${status.daemon.version}`;

  const noProfile = status.active_profile === null || isNoProfile(status.reason);
  if (noProfile && !ACTIVE_STATES.includes(status.state)) {
    showNotice(T.noProfileTitle, T.noProfileBody, true);
  } else {
    hideNotice();
  }
  // The reason is shown under the state, except when the notice already says it.
  const reason = cleanReason(status.reason);
  element("summary").textContent = noProfile && isNoProfile(reason) ? "" : reason;

  setText("profile", status.active_profile ? status.active_profile.name : T.none);
  setText(
    "core",
    status.citrus.running
      ? `${status.citrus.version}${status.citrus.restarts > 0 ? ` · ${status.citrus.restarts} ${T.restarts}` : ""}`
      : T.coreStopped,
  );
  const guard = status.guard;
  setText(
    "guard",
    !guard.enabled
      ? T.guardOff
      : `${guard.active ? T.guardOn : T.guardIdle} · ${guard.locked.length} ${T.apps}` +
          (guard.blocked_packets > 0 ? ` · ${guard.blocked_packets} ${T.blocked}` : ""),
  );
  const net = status.network;
  const wifi = net.wifi_ssid ? ` · ${net.wifi_ssid}${net.on_trusted_wifi ? ` (${T.trusted})` : ""}` : "";
  setText("network", (net.default_iface || "—") + wifi);

  for (const radio of document.querySelectorAll<HTMLInputElement>('input[name="mode"]')) {
    radio.checked = radio.value === status.mode;
  }
  const effective = status.effective_mode;
  element("effective").textContent =
    effective && effective !== status.mode ? `${T.effective}: ${effective.toUpperCase()}` : "";

  element("restart").hidden = !ACTIVE_STATES.includes(status.state);
  element("daemon").textContent = `satsumad ${status.daemon.version} · ${T.pid} ${status.daemon.pid}`;
}

function renderOffline(error: unknown): void {
  renderState("offline");
  element("summary").textContent = "";
  element("restart").hidden = true;
  if (error instanceof NoBridgeError) {
    showNotice(T.states.offline, T.noBridge, false);
  } else {
    showNotice(T.offlineTitle, T.offlineBody, false);
    element("summary").textContent = cleanReason(errorText(error));
  }
}

async function refresh(): Promise<void> {
  try {
    render((await ctl("daemon.status")) as DaemonStatus);
  } catch (error) {
    renderOffline(error);
  }
}

// ---- Actions ----------------------------------------------------------------

function controls(): (HTMLButtonElement | HTMLInputElement)[] {
  return Array.from(document.querySelectorAll<HTMLButtonElement | HTMLInputElement>("button, input"));
}

// busy disables the controls while a call runs and reports its failure.
async function busy(action: () => Promise<void>): Promise<void> {
  const all = controls();
  all.forEach((control) => (control.disabled = true));
  showMessage("");
  try {
    await action();
  } catch (error) {
    const text = errorText(error);
    if (isNoProfile(text)) {
      showNotice(T.noProfileTitle, T.noProfileBody, true);
    } else {
      showMessage(cleanReason(text) || text);
    }
  } finally {
    all.forEach((control) => (control.disabled = false));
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

// openWith runs one of the fixed "am start" commands below.
async function openWith(command: string): Promise<void> {
  const result = await exec(command);
  if (result.errno !== 0) {
    throw new Error(result.stderr.trim() || T.cannotOpen);
  }
}

const openDashboard = () => openWith(`am start -a android.intent.action.VIEW -d ${shellQuote(DASHBOARD_URL)}`);
const openApp = () => openWith(`am start -n ${shellQuote(APP_ACTIVITY)}`);

function translate(): void {
  document.documentElement.lang = T === RU ? "ru" : "en";
  for (const node of document.querySelectorAll<HTMLElement>("[data-i18n]")) {
    const key = node.dataset.i18n as keyof Strings;
    const text = T[key];
    if (typeof text === "string") {
      node.textContent = text;
    }
  }
}

function bind(): void {
  element("toggle").addEventListener("click", () =>
    void busy(async () => void (await ctl(ACTIVE_STATES.includes(lastState) ? "proxy.stop" : "proxy.start"))),
  );
  element("restart").addEventListener("click", () => void busy(async () => void (await ctl("proxy.restart"))));
  for (const radio of document.querySelectorAll<HTMLInputElement>('input[name="mode"]')) {
    radio.addEventListener("change", () => void busy(() => changeMode(radio.value)));
  }
  element("dashboard").addEventListener("click", () => void busy(openDashboard));
  element("app").addEventListener("click", () => void busy(openApp));
  element("open-app").addEventListener("click", () => void busy(openApp));
}

translate();
bind();
void refresh();
setInterval(() => {
  if (document.visibilityState === "visible") {
    void refresh();
  }
}, REFRESH_MS);
