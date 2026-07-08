/* Thin bridge to the Wails Go backend.
 *
 * At runtime Wails injects the bound App methods at window.go.main.App and its
 * event bus at window.runtime. We access them dynamically so the frontend also
 * builds and renders in a plain browser (vite dev) — there, calls resolve to
 * mock data instead of throwing, which keeps the design iterable without a Go
 * build. */

type Bound = Record<string, (...args: unknown[]) => Promise<unknown>>;

interface WailsWindow {
  go?: { main?: { App?: Bound } };
  runtime?: {
    EventsOn: (event: string, cb: (data: unknown) => void) => void;
    ClipboardSetText?: (text: string) => Promise<boolean>;
  };
}

const w = window as unknown as WailsWindow;

export const isWails = (): boolean => Boolean(w.go?.main?.App);

function app(): Bound | undefined {
  return w.go?.main?.App;
}

export interface SystemInfo {
  os: string;
  arch: string;
  supported: boolean;
  homeDir: string;
  steamCmdReady: boolean;
}

export interface Session {
  id: string;
  game: string;
  localPort: number;
  publicAddr: string;
  status: string;
  startedAt: string;
  expiresAt: string;
}

export interface TokenEvent {
  session: Session;
  remainingSeconds: number;
  command?: string;
  serversNotified?: number;
}

// Warning command, mirrored from app.go so the browser-dev simulation shows the
// exact string the backend injects into the server console.
export const WARNING_COMMAND =
  "say [HyperHoster] 15 mins of tunnel time left! Watch an ad now to keep playing!";

/* --- backend calls (with browser-dev fallbacks) --------------------------- */

export async function getSystemInfo(): Promise<SystemInfo> {
  const a = app();
  if (a?.GetSystemInfo) return (await a.GetSystemInfo()) as SystemInfo;
  return { os: "browser", arch: "amd64", supported: true, homeDir: "~/.hyperhoster", steamCmdReady: false };
}

export async function ensureSteamCMD(): Promise<void> {
  await app()?.EnsureSteamCMD?.();
}

export interface Runtime {
  major: number;
  javaPath: string;
  version: string;
}

export async function provisionJava(mcVersion: string): Promise<Runtime> {
  const a = app();
  if (a?.ProvisionJava) return (await a.ProvisionJava(mcVersion)) as Runtime;
  // Browser-dev fallback: plausible verified runtime for the given version.
  const major = mcVersion >= "1.20" ? 21 : 17;
  return {
    major,
    javaPath: `(dev) ~/.hyperhoster/runtimes/java${major}/bin/java`,
    version: `openjdk version "${major}.0.2" 2024-01-16 (dev mock)`,
  };
}

export interface WorldConfig {
  name: string;
  size: number;
  difficulty: number;
  evil: string;
  autoCreate: boolean;
  seed: string;
  secretSeeds: string[];
}
export interface TerrariaConfig {
  serverName: string;
  port: number;
  maxPlayers: number;
  password: string;
  motd: string;
  secure: boolean;
  upnp: boolean;
  npcStream: number;
  language: string;
  world: WorldConfig;
  mods: string[];
}

export async function openModsFolder(): Promise<string> {
  const a = app();
  if (a?.OpenModsFolder) return (await a.OpenModsFolder()) as string;
  return "~/.hyperhoster/servers/tmodloader/Mods";
}

/* --- Steam Workshop mods -------------------------------------------------- */
export interface WorkshopItem {
  id: string;
  title: string;
  description: string;
  fileSize: number;
  previewUrl: string;
  appId: string;
  subscriptions: number;
  updated: number;
}
export interface LocalMod {
  id: string;
  title: string;
  internalName: string;
  tmodPath: string;
  size: number;
  sizeText: string;
}
export interface AppSettings { steamApiKey: string }

const DEV_MODS: WorkshopItem[] = [
  { id: "2824688072", title: "Calamity Mod", description: "Huge content mod", fileSize: 353814400, previewUrl: "", appId: "1281930", subscriptions: 9430567, updated: 0 },
  { id: "2563309347", title: "Magic Storage", description: "Unified storage", fileSize: 5242880, previewUrl: "", appId: "1281930", subscriptions: 4200000, updated: 0 },
  { id: "2669644269", title: "Fargo's Mutant Mod", description: "QoL + bosses", fileSize: 20971520, previewUrl: "", appId: "1281930", subscriptions: 3100000, updated: 0 },
];

export async function resolveCollection(urlOrId: string): Promise<WorkshopItem[]> {
  const a = app();
  if (a?.ResolveWorkshopCollection) return (await a.ResolveWorkshopCollection(urlOrId)) as WorkshopItem[];
  return DEV_MODS;
}
export async function searchWorkshop(query: string): Promise<WorkshopItem[]> {
  const a = app();
  if (a?.SearchWorkshop) return (await a.SearchWorkshop(query)) as WorkshopItem[];
  return DEV_MODS.filter((m) => m.title.toLowerCase().includes(query.toLowerCase()));
}
export async function scanLocalMods(): Promise<LocalMod[]> {
  const a = app();
  if (a?.ScanLocalMods) return (await a.ScanLocalMods()) as LocalMod[];
  return DEV_MODS.map((m) => ({ id: m.id, title: m.title, internalName: m.title.replace(/\s/g, ""), tmodPath: `~/steam/.../${m.id}`, size: m.fileSize, sizeText: "" }));
}
export interface ImportResult { added: string[]; missing: string[] }
export async function importWorkshopMods(kind: string, ids: string[]): Promise<ImportResult> {
  const a = app();
  if (a?.ImportWorkshopMods) return (await a.ImportWorkshopMods(kind, ids)) as ImportResult;
  return { added: ids, missing: [] };
}
export async function importLocalMods(kind: string, tmodPaths: string[]): Promise<ImportResult> {
  const a = app();
  if (a?.ImportLocalMods) return (await a.ImportLocalMods(kind, tmodPaths)) as ImportResult;
  return { added: tmodPaths, missing: [] };
}
export async function getEnabledMods(kind: string): Promise<string[]> {
  const a = app();
  if (a?.GetEnabledMods) return (await a.GetEnabledMods(kind)) as string[];
  return [];
}
export async function removeEnabledMod(kind: string, name: string): Promise<void> {
  await app()?.RemoveEnabledMod?.(kind, name);
}
export async function getSettings(): Promise<AppSettings> {
  const a = app();
  if (a?.GetSettings) return (await a.GetSettings()) as AppSettings;
  return { steamApiKey: "" };
}
export async function setSteamApiKey(key: string): Promise<void> {
  await app()?.SetSteamAPIKey?.(key);
}
export interface ServerInstall {
  kind: string;
  dir: string;
  version: string;
}

export async function startTerrariaServer(
  kind: string,
  version: string,
  cfg: TerrariaConfig,
): Promise<ServerInstall> {
  const a = app();
  if (a?.StartTerrariaServer) {
    return (await a.StartTerrariaServer(kind, version, cfg)) as ServerInstall;
  }
  // Browser-dev: simulate a boot sequence + running status for the kind.
  devBootServer(kind, cfg);
  return { kind, dir: `~/.hyperhoster/servers/${kind}`, version: version || "latest" };
}

export async function stopServer(id: string): Promise<void> {
  const a = app();
  if (a?.StopServer) {
    await a.StopServer(id);
    return;
  }
  localEmit("server:status", { id, status: "stopped" });
}

export interface ServerInfo {
  kind: string;
  dir: string;
  version: string;
  status: string;
}

export async function listServers(): Promise<ServerInfo[]> {
  const a = app();
  if (a?.ListServers) return (await a.ListServers()) as ServerInfo[];
  return []; // browser-dev: nothing installed
}

export async function startServer(kind: string): Promise<void> {
  const a = app();
  if (a?.StartServer) {
    await a.StartServer(kind);
    return;
  }
  devBootServer(kind, {
    serverName: kind,
    port: 7777,
    maxPlayers: 8,
    password: "",
    motd: "",
    secure: true,
    upnp: false,
    npcStream: 0,
    language: "en-US",
    world: { name: "world", size: 2, difficulty: 0, evil: "random", autoCreate: true, seed: "", secretSeeds: [] },
    mods: [],
  });
}

export async function openSandbox(): Promise<void> {
  await app()?.OpenSandbox?.();
}

function devBootServer(kind: string, cfg: TerrariaConfig): void {
  const lines = [
    `Provisioning ${kind} server…`,
    kind === "tmodloader" ? "steamcmd +login anonymous +app_update 1281930 validate" : "downloading release…",
    `Terraria Server v1.4.5.6`,
    `Creating world "${cfg.world.name}" (size ${cfg.world.size})…`,
    `Listening on port ${cfg.port || 7777}`,
    `Server started. Type 'help' for a list of commands.`,
  ];
  localEmit("server:status", { id: kind, status: "starting" });
  lines.forEach((line, i) => {
    setTimeout(() => {
      localEmit("server:log", { id: kind, line });
      if (i === lines.length - 1) localEmit("server:status", { id: kind, status: "running" });
    }, 350 * (i + 1));
  });
}

export async function openTunnel(id: string, game: string): Promise<Session> {
  const a = app();
  if (a?.OpenTunnel) return (await a.OpenTunnel(id, game)) as Session;
  const session: Session = {
    id,
    game,
    localPort: game === "terraria" ? 7777 : 25565,
    publicAddr: "au1.hyperhoster.com:443",
    status: "active",
    startedAt: new Date().toISOString(),
    expiresAt: "0001-01-01T00:00:00Z",
  };
  devStartCountdown(session); // simulate the token timer so the UI is visible
  return session;
}

export async function closeTunnel(): Promise<void> {
  const a = app();
  if (a?.CloseTunnel) {
    await a.CloseTunnel();
    return;
  }
  devStop();
}

export async function redeemAd(adToken: string): Promise<Session | null> {
  const a = app();
  if (a?.RedeemAdToken) return (await a.RedeemAdToken(adToken)) as Session | null;
  if (devSession) devStartCountdown(devSession); // reset the demo window
  return devSession;
}

export async function broadcast(id: string, command: string): Promise<void> {
  await app()?.BroadcastToServer?.(id, command);
}

/* --- events --------------------------------------------------------------- */

type Handler = (data: unknown) => void;
const localHandlers: Record<string, Handler[]> = {};

export function on(event: string, cb: Handler): void {
  if (w.runtime?.EventsOn) {
    w.runtime.EventsOn(event, cb);
  } else {
    (localHandlers[event] ??= []).push(cb); // browser-dev: driven by the sim
  }
}

function localEmit(event: string, data: unknown): void {
  (localHandlers[event] ?? []).forEach((h) => h(data));
}

/* --- browser-dev token simulation ----------------------------------------
 * Mirrors the Go scheduler on a compressed timeline (60s window, 15s lead) so
 * the countdown, the warning overlay, and graceful closure can be seen without
 * a Go build. Under Wails this code never runs — real events come from the
 * backend. */
const DEV_WINDOW = 60;
const DEV_LEAD = 15;
let devSession: Session | null = null;
let devInterval: ReturnType<typeof setInterval> | undefined;

function devStop(): void {
  if (devInterval !== undefined) {
    clearInterval(devInterval);
    devInterval = undefined;
  }
  if (devSession) {
    localEmit("tunnel:status", { ...devSession, status: "closed", publicAddr: "not connected" });
  }
  devSession = null;
}

function devStartCountdown(session: Session): void {
  if (devInterval !== undefined) clearInterval(devInterval);
  devSession = session;
  let remaining = DEV_WINDOW;
  const tick = () => {
    localEmit("tunnel:token", { session, remainingSeconds: remaining } as TokenEvent);
    if (remaining === DEV_LEAD) {
      localEmit("tunnel:warning", {
        session,
        remainingSeconds: remaining,
        command: WARNING_COMMAND,
        serversNotified: 1,
      } as TokenEvent);
    }
    if (remaining <= 0) {
      devStop();
      return;
    }
    remaining -= 1;
  };
  tick();
  devInterval = setInterval(tick, 1000);
}

export async function copyText(text: string): Promise<void> {
  if (w.runtime?.ClipboardSetText) {
    await w.runtime.ClipboardSetText(text);
    return;
  }
  await navigator.clipboard.writeText(text);
}
