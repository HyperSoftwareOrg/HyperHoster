/* Thin bridge to the Wails Go backend.
 *
 * At runtime Wails injects the bound App methods at window.go.main.App and its
 * event bus at window.runtime. We access them dynamically so the frontend also
 * builds and renders in a plain browser (vite dev) — there, calls resolve to
 * mock data instead of throwing, which keeps the design iterable without a Go
 * build. */
const w = window;
export const isWails = () => Boolean(w.go?.main?.App);
function app() {
    return w.go?.main?.App;
}
// Warning command, mirrored from app.go so the browser-dev simulation shows the
// exact string the backend injects into the server console.
export const WARNING_COMMAND = "say [HyperHoster] 15 mins of tunnel time left! Watch an ad now to keep playing!";
/* --- backend calls (with browser-dev fallbacks) --------------------------- */
export async function getSystemInfo() {
    const a = app();
    if (a?.GetSystemInfo)
        return (await a.GetSystemInfo());
    return { os: "browser", arch: "amd64", supported: true, homeDir: "~/.hyperhoster", steamCmdReady: false };
}
export async function ensureSteamCMD() {
    await app()?.EnsureSteamCMD?.();
}
export async function provisionJava(mcVersion) {
    const a = app();
    if (a?.ProvisionJava)
        return (await a.ProvisionJava(mcVersion));
    // Browser-dev fallback: plausible verified runtime for the given version.
    const major = mcVersion >= "1.20" ? 21 : 17;
    return {
        major,
        javaPath: `(dev) ~/.hyperhoster/runtimes/java${major}/bin/java`,
        version: `openjdk version "${major}.0.2" 2024-01-16 (dev mock)`,
    };
}
export async function openModsFolder() {
    const a = app();
    if (a?.OpenModsFolder)
        return (await a.OpenModsFolder());
    return "~/.hyperhoster/servers/tmodloader/Mods";
}
const DEV_MODS = [
    { id: "2824688072", title: "Calamity Mod", description: "Huge content mod", fileSize: 353814400, previewUrl: "", appId: "1281930", subscriptions: 9430567, updated: 0 },
    { id: "2563309347", title: "Magic Storage", description: "Unified storage", fileSize: 5242880, previewUrl: "", appId: "1281930", subscriptions: 4200000, updated: 0 },
    { id: "2669644269", title: "Fargo's Mutant Mod", description: "QoL + bosses", fileSize: 20971520, previewUrl: "", appId: "1281930", subscriptions: 3100000, updated: 0 },
];
export async function resolveCollection(urlOrId) {
    const a = app();
    if (a?.ResolveWorkshopCollection)
        return (await a.ResolveWorkshopCollection(urlOrId));
    return DEV_MODS;
}
export async function searchWorkshop(query) {
    const a = app();
    if (a?.SearchWorkshop)
        return (await a.SearchWorkshop(query));
    return DEV_MODS.filter((m) => m.title.toLowerCase().includes(query.toLowerCase()));
}
export async function scanLocalMods() {
    const a = app();
    if (a?.ScanLocalMods)
        return (await a.ScanLocalMods());
    return DEV_MODS.map((m) => ({ id: m.id, title: m.title, internalName: m.title.replace(/\s/g, ""), tmodPath: `~/steam/.../${m.id}`, size: m.fileSize, sizeText: "" }));
}
export async function importWorkshopMods(kind, ids) {
    const a = app();
    if (a?.ImportWorkshopMods)
        return (await a.ImportWorkshopMods(kind, ids));
    return { added: ids, missing: [] };
}
export async function importLocalMods(kind, tmodPaths) {
    const a = app();
    if (a?.ImportLocalMods)
        return (await a.ImportLocalMods(kind, tmodPaths));
    return { added: tmodPaths, missing: [] };
}
export async function getEnabledMods(kind) {
    const a = app();
    if (a?.GetEnabledMods)
        return (await a.GetEnabledMods(kind));
    return [];
}
export async function removeEnabledMod(kind, name) {
    await app()?.RemoveEnabledMod?.(kind, name);
}
export async function getSettings() {
    const a = app();
    if (a?.GetSettings)
        return (await a.GetSettings());
    return { steamApiKey: "" };
}
export async function setSteamApiKey(key) {
    await app()?.SetSteamAPIKey?.(key);
}
export async function startTerrariaServer(kind, version, cfg) {
    const a = app();
    if (a?.StartTerrariaServer) {
        return (await a.StartTerrariaServer(kind, version, cfg));
    }
    // Browser-dev: simulate a boot sequence + running status for the kind.
    devBootServer(kind, cfg);
    return { kind, dir: `~/.hyperhoster/servers/${kind}`, version: version || "latest" };
}
export async function stopServer(id) {
    const a = app();
    if (a?.StopServer) {
        await a.StopServer(id);
        return;
    }
    localEmit("server:status", { id, status: "stopped" });
}
export async function listServers() {
    const a = app();
    if (a?.ListServers)
        return (await a.ListServers());
    return []; // browser-dev: nothing installed
}
export async function startServer(kind) {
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
export async function openSandbox() {
    await app()?.OpenSandbox?.();
}
function devBootServer(kind, cfg) {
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
            if (i === lines.length - 1)
                localEmit("server:status", { id: kind, status: "running" });
        }, 350 * (i + 1));
    });
}
export async function openTunnel(id, game) {
    const a = app();
    if (a?.OpenTunnel)
        return (await a.OpenTunnel(id, game));
    const session = {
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
export async function closeTunnel() {
    const a = app();
    if (a?.CloseTunnel) {
        await a.CloseTunnel();
        return;
    }
    devStop();
}
export async function redeemAd(adToken) {
    const a = app();
    if (a?.RedeemAdToken)
        return (await a.RedeemAdToken(adToken));
    if (devSession)
        devStartCountdown(devSession); // reset the demo window
    return devSession;
}
export async function broadcast(id, command) {
    await app()?.BroadcastToServer?.(id, command);
}
const localHandlers = {};
export function on(event, cb) {
    if (w.runtime?.EventsOn) {
        w.runtime.EventsOn(event, cb);
    }
    else {
        (localHandlers[event] ??= []).push(cb); // browser-dev: driven by the sim
    }
}
function localEmit(event, data) {
    (localHandlers[event] ?? []).forEach((h) => h(data));
}
/* --- browser-dev token simulation ----------------------------------------
 * Mirrors the Go scheduler on a compressed timeline (60s window, 15s lead) so
 * the countdown, the warning overlay, and graceful closure can be seen without
 * a Go build. Under Wails this code never runs — real events come from the
 * backend. */
const DEV_WINDOW = 60;
const DEV_LEAD = 15;
let devSession = null;
let devInterval;
function devStop() {
    if (devInterval !== undefined) {
        clearInterval(devInterval);
        devInterval = undefined;
    }
    if (devSession) {
        localEmit("tunnel:status", { ...devSession, status: "closed", publicAddr: "not connected" });
    }
    devSession = null;
}
function devStartCountdown(session) {
    if (devInterval !== undefined)
        clearInterval(devInterval);
    devSession = session;
    let remaining = DEV_WINDOW;
    const tick = () => {
        localEmit("tunnel:token", { session, remainingSeconds: remaining });
        if (remaining === DEV_LEAD) {
            localEmit("tunnel:warning", {
                session,
                remainingSeconds: remaining,
                command: WARNING_COMMAND,
                serversNotified: 1,
            });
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
export async function copyText(text) {
    if (w.runtime?.ClipboardSetText) {
        await w.runtime.ClipboardSetText(text);
        return;
    }
    await navigator.clipboard.writeText(text);
}
