import * as api from "./bridge";
/* ============================================================================
   HyperHoster desktop UI — premium dark, Linear/Raycast-tier. The markup builds
   on the design system in style.css (cards, switches, chips, collapsibles,
   toasts). Interaction wiring lives toward the bottom.
   ========================================================================== */
const root = document.documentElement;
root.classList.add("js");
try {
    const saved = localStorage.getItem("hh_theme");
    if (saved)
        root.setAttribute("data-theme", saved);
}
catch { /* ignore */ }
const I = {
    logo: `<svg class="logo-mark" viewBox="0 0 512 512" width="22" height="22" aria-hidden="true"><rect x="112" y="112" width="288" height="288" rx="78" fill="none" stroke="currentColor" stroke-width="42"/><rect x="206" y="206" width="100" height="100" rx="30" fill="currentColor"/></svg>`,
    dashboard: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="9" rx="1.5"/><rect x="14" y="3" width="7" height="5" rx="1.5"/><rect x="14" y="12" width="7" height="9" rx="1.5"/><rect x="3" y="16" width="7" height="5" rx="1.5"/></svg>`,
    server: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="7" rx="1.5"/><rect x="3" y="13" width="18" height="7" rx="1.5"/><path d="M7 7.5h.01M7 16.5h.01"/></svg>`,
    tunnel: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12a8 8 0 0 1 16 0"/><path d="M4 12v6M20 12v6M12 12v6"/><rect x="9" y="9" width="6" height="6" rx="1.5"/></svg>`,
    runtime: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2l8 4.5v9L12 20l-8-4.5v-9z"/><path d="M12 11l8-4.5M12 11v9M12 11L4 6.5"/></svg>`,
    sun: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 3v2M12 19v2M5.6 5.6l1.4 1.4M17 17l1.4 1.4M3 12h2M19 12h2M5.6 18.4l1.4-1.4M17 7l1.4-1.4"/></svg>`,
    moon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/></svg>`,
    lock: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="10" width="16" height="10" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/></svg>`,
    folder: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`,
    check: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12l5 5L20 6"/></svg>`,
    chevron: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" width="16" height="16"><path d="M6 9l6 6 6-6"/></svg>`,
    plus: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M5 12h14"/></svg>`,
    play: `<svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><path d="M7 5.5v13l11-6.5z"/></svg>`,
    stop: `<svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><rect x="6" y="6" width="12" height="12" rx="2"/></svg>`,
    globe: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a15 15 0 0 1 0 18M12 3a15 15 0 0 0 0 18"/></svg>`,
    cpu: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="6" width="12" height="12" rx="2"/><path d="M9 2v3M15 2v3M9 19v3M15 19v3M2 9h3M2 15h3M19 9h3M19 15h3"/></svg>`,
    gamepad: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 12h4M8 10v4M15 11h.01M18 13h.01"/><rect x="2" y="6" width="20" height="12" rx="5"/></svg>`,
    world: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20z"/><path d="M2 12h20M12 2c3 3 3 17 0 20M12 2c-3 3-3 17 0 20"/></svg>`,
    sparkle: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l1.8 4.7L18.5 9l-4.7 1.8L12 15l-1.8-4.2L5.5 9l4.7-1.3z"/><path d="M19 15l.7 1.8L21.5 17l-1.8.7L19 19l-.7-1.3L16.5 17l1.8-.2z"/></svg>`,
    sliders: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h11M18 6h2M4 12h5M12 12h8M4 18h9M16 18h4"/><circle cx="16" cy="6" r="2"/><circle cx="10" cy="12" r="2"/><circle cx="14" cy="18" r="2"/></svg>`,
    puzzle: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14 4a2 2 0 1 0-4 0v1H7a1 1 0 0 0-1 1v3H5a2 2 0 1 0 0 4h1v3a1 1 0 0 0 1 1h3v1a2 2 0 1 0 4 0v-1h3a1 1 0 0 0 1-1v-3h1a2 2 0 1 0 0-4h-1V6a1 1 0 0 0-1-1h-3z"/></svg>`,
    alert: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/></svg>`,
    x: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>`,
    inbox: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 13l2.5-8h11L20 13v5a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z"/><path d="M4 13h4l1 3h6l1-3h4"/></svg>`,
    arrow: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" width="14" height="14"><path d="M5 12h14M13 6l6 6-6 6"/></svg>`,
};
const KIND_LABEL = { vanilla: "Vanilla", tmodloader: "tModLoader", tshock: "TShock" };
const VIEWS = [
    { id: "dashboard", label: "Dashboard", icon: I.dashboard, group: "Manage" },
    { id: "servers", label: "Servers", icon: I.server, group: "Manage" },
    { id: "tunnel", label: "Hyper-Tunnel", icon: I.tunnel, group: "Network" },
    { id: "runtimes", label: "Runtimes", icon: I.runtime, group: "System" },
];
/* ============================================================================
   TOASTS
   ========================================================================== */
function toast(kind, title, msg = "") {
    const wrap = document.getElementById("toasts");
    if (!wrap)
        return;
    const ic = kind === "ok" ? I.check : kind === "err" ? I.alert : I.sparkle;
    const el = document.createElement("div");
    el.className = `toast ${kind}`;
    el.innerHTML = `<div class="t-ic">${ic}</div><div class="t-body"><div class="t-title">${title}</div>${msg ? `<div class="t-msg">${msg}</div>` : ""}</div>`;
    wrap.appendChild(el);
    requestAnimationFrame(() => el.classList.add("show"));
    setTimeout(() => {
        el.classList.remove("show");
        setTimeout(() => el.remove(), 450);
    }, 3800);
}
/* ============================================================================
   SHELL
   ========================================================================== */
function shell() {
    let lastGroup = "";
    const nav = VIEWS.map((v, i) => {
        const header = v.group !== lastGroup ? `<div class="nav-group">${v.group}</div>` : "";
        lastGroup = v.group;
        return `${header}<a class="nav-item${i === 0 ? " on" : ""}" data-view="${v.id}">${v.icon}<span>${v.label}</span></a>`;
    }).join("");
    return `
  <div class="shell">
    <aside class="side">
      <div class="brand">${I.logo}<span>Hyper<b>Hoster</b></span></div>
      ${nav}
      <div class="side-spacer"></div>
      <div class="host-card" id="hostCard">
        <div class="hc-row"><span class="hc-k">Host</span><span class="hc-v" id="sideOs">—</span></div>
        <div class="hc-row"><span class="hc-k">Sandbox</span><span class="hc-v ok" id="sideState">ready</span></div>
      </div>
    </aside>

    <div class="main">
      <header class="topbar">
        <div class="crumbs"><h1 id="crumb">Dashboard</h1><span class="sub" id="crumbSub">overview</span></div>
        <div class="topbar-actions">
          <button class="icon-btn" id="revealBtn" title="Reveal ~/.hyperhoster">${I.folder}</button>
          <button class="icon-btn" id="themeToggle" title="Toggle theme">${I.sun}</button>
        </div>
      </header>
      <div class="content-scroll"><div class="content" id="content"></div></div>
    </div>
  </div>

  <div class="toasts" id="toasts"></div>

  <div class="overlay" id="overlay" role="alert">
    <div class="overlay-in">
      <div class="overlay-head">${I.alert} Tunnel closing soon
        <button class="overlay-x" id="overlayX" aria-label="Dismiss">${I.x}</button>
      </div>
      <p>15 minutes of tunnel time left. Watch an ad to keep playing — your world stays running either way.</p>
      <div class="cmd" id="overlayCmd"></div>
      <button class="btn btn-block" id="overlayRedeem">Watch ad · +2h</button>
    </div>
  </div>`;
}
/* ============================================================================
   VIEWS
   ========================================================================== */
function dashboardView() {
    return `
  <section class="view" id="view-dashboard">
    <div class="page-head rise d1">
      <span class="eyebrow"><span class="i">◆</span> Overview</span>
      <h2>Host game servers straight from your machine.</h2>
      <p>Zero-config runtimes, sandboxed worlds, and a hyper-tunnel that gets past NAT and school Wi-Fi.</p>
    </div>

    <div class="grid cols-3 rise d2" style="margin-bottom:1.1rem">
      <div class="stat">
        <div class="s-label">${I.server} Servers</div>
        <div class="s-value" id="statServers">0 <small>installed</small></div>
        <div class="s-sub" id="statRunning">none running</div>
      </div>
      <div class="stat">
        <div class="s-label">${I.tunnel} Tunnel</div>
        <div class="s-value" id="statTunnel">Idle</div>
        <div class="s-sub" id="statTunnelSub">not connected</div>
      </div>
      <div class="stat">
        <div class="s-label">${I.cpu} Host</div>
        <div class="s-value" id="statHost">—</div>
        <div class="s-sub">isolated sandbox</div>
      </div>
    </div>

    <div class="grid cols-2">
      <div class="hero-card rise d3" aria-hidden="true">
        <div class="hc-rings"><i></i><i></i><i></i></div>
        <div class="hc">
          <div class="hc-bar"><i></i><i></i><i></i><span>hyperhoster · session</span></div>
          <div class="hc-body">
            <div class="hc-status"><span class="hc-live off" id="dashLive"></span> <span id="dashTunnelState">Tunnel idle</span><span class="loc count" id="dashCountdown">—</span></div>
            <div class="hc-rows">
              <div class="r"><span class="k">host os</span><span class="v" id="dashOs">—</span></div>
              <div class="r"><span class="k">public addr</span><span class="v" id="dashAddr">not connected</span></div>
              <div class="r"><span class="k">local port</span><span class="v" id="dashPort">—</span></div>
              <div class="r"><span class="k">sandbox root</span><span class="v" id="dashRoot">—</span></div>
            </div>
            <div class="hc-foot">${I.lock} isolated runtimes · no global installs</div>
          </div>
        </div>
      </div>

      <div class="card rise d4">
        <div class="card-head"><div class="ch-icon">${I.sparkle}</div><div class="ch-text"><h3>Quick start</h3><p>Three steps to a live server</p></div></div>
        <div class="srv-list">
          <div class="srv" style="grid-template-columns:36px 1fr auto"><div class="s-badge" style="width:36px;height:36px">${I.gamepad}</div><div><h4>Provision a server</h4><div class="s-meta">Terraria · tModLoader · TShock</div></div><span class="tag">1</span></div>
          <div class="srv" style="grid-template-columns:36px 1fr auto"><div class="s-badge" style="width:36px;height:36px">${I.runtime}</div><div><h4>Runtimes auto-resolve</h4><div class="s-meta">SteamCMD · OpenJDK</div></div><span class="tag">2</span></div>
          <div class="srv" style="grid-template-columns:36px 1fr auto"><div class="s-badge" style="width:36px;height:36px">${I.tunnel}</div><div><h4>Open the tunnel</h4><div class="s-meta">copyable public link</div></div><span class="tag">3</span></div>
        </div>
        <div style="margin-top:1.2rem"><button class="btn" data-goto="servers">${I.plus} Create a server</button></div>
      </div>
    </div>
  </section>`;
}
function serverTypeCards() {
    const types = [
        { k: "vanilla", ic: I.gamepad, name: "Vanilla", desc: "Official dedicated server" },
        { k: "tmodloader", ic: I.puzzle, name: "tModLoader", desc: "Modded via SteamCMD" },
        { k: "tshock", ic: I.sliders, name: "TShock", desc: "Plugins & admin tools" },
    ];
    return types.map((t, i) => `
    <button type="button" class="type-card${i === 0 ? " on" : ""}" data-kind="${t.k}">
      <div class="tc-check">${I.check}</div>
      <div class="tc-icon">${t.ic}</div>
      <div class="tc-name">${t.name}</div>
      <div class="tc-desc">${t.desc}</div>
    </button>`).join("");
}
function collapse(id, icon, title, sub, body, open = false) {
    return `
  <div class="collapse${open ? " open" : ""}" data-collapse="${id}">
    <button type="button" class="collapse-head">
      <span class="ch-ic">${icon}</span>
      <span class="ch-txt"><span class="ch-t">${title}</span><span class="ch-s">${sub}</span></span>
      <span class="chev">${I.chevron}</span>
    </button>
    <div class="collapse-body"><div><div class="collapse-inner">${body}</div></div></div>
  </div>`;
}
const SECRET_SEEDS = [
    { v: "drunk", label: "Drunk (both evils)" },
    { v: "worthy", label: "For the Worthy" },
    { v: "bees", label: "Not the Bees" },
    { v: "celebration", label: "Celebration" },
    { v: "constant", label: "The Constant" },
    { v: "notraps", label: "No Traps" },
    { v: "dontdigup", label: "Don't Dig Up" },
    { v: "remix", label: "Remix" },
];
function serversView() {
    const worldBody = `
    <div class="field"><span class="lbl">World name</span><input id="tWorld" class="control" value="World" spellcheck="false" /></div>
    <div class="form-grid">
      <div class="field"><span class="lbl">Size</span>
        <select id="tSize" class="control"><option value="1">Small</option><option value="2" selected>Medium</option><option value="3">Large</option></select></div>
      <div class="field"><span class="lbl">Difficulty</span>
        <select id="tDiff" class="control"><option value="0" selected>Classic</option><option value="1">Expert</option><option value="2">Master</option><option value="3">Journey</option></select></div>
    </div>
    <div class="field"><span class="lbl">Evil biome</span>
      <select id="tEvil" class="control"><option value="random" selected>Random</option><option value="corruption">Corruption</option><option value="crimson">Crimson</option></select></div>`;
    const secretsBody = `
    <div class="chips" id="tSecrets">
      ${SECRET_SEEDS.map((s) => `<label class="chip"><input type="checkbox" value="${s.v}" /><span class="dot"></span>${s.label}</label>`).join("")}
      <label class="chip chip-all"><input type="checkbox" value="getfixedboi" /><span class="dot"></span>${I.sparkle} Get Fixed Boi (all)</label>
    </div>
    <p class="hint">Special worlds combine freely — pick several. “Get Fixed Boi” enables everything at once.</p>`;
    const netBody = `
    <div class="form-grid">
      <div class="field"><span class="lbl">Max players</span><input id="tMax" class="control" type="number" min="1" max="255" value="8" /></div>
      <div class="field"><span class="lbl">Port</span><input id="tPort" class="control" type="number" min="1" max="65535" value="7777" /></div>
    </div>
    <div class="field"><span class="lbl">Password <span class="hint">optional</span></span><input id="tPass" class="control" type="password" placeholder="leave blank for open" /></div>
    <div class="field"><span class="lbl">Message of the day</span><input id="tMotd" class="control" placeholder="Welcome to the server!" /></div>
    <div class="form-grid">
      <label class="switch-row"><span class="sw-text"><span class="sw-title">Anti-cheat</span><span class="sw-desc">secure mode</span></span><span class="switch"><input type="checkbox" id="tSecure" checked /><span class="track"></span><span class="knob"></span></span></label>
      <label class="switch-row"><span class="sw-text"><span class="sw-title">UPnP</span><span class="sw-desc">router forward</span></span><span class="switch"><input type="checkbox" id="tUpnp" /><span class="track"></span><span class="knob"></span></span></label>
    </div>`;
    const advBody = `
    <div class="form-grid">
      <div class="field"><span class="lbl">World seed</span><input id="tSeed" class="control" placeholder="random" spellcheck="false" /></div>
      <div class="field" id="tVerWrap"><span class="lbl">Server version</span><input id="tVer" class="control" value="1.4.5.6" spellcheck="false" /></div>
    </div>`;
    const modsBody = `
    <div class="modtabs" id="modTabs">
      <button type="button" data-modtab="steam" class="on">${I.gamepad} From Steam</button>
      <button type="button" data-modtab="collection">${I.puzzle} Collection</button>
      <button type="button" data-modtab="search">${I.globe} Search</button>
    </div>

    <div class="modpane" data-pane="steam">
      <div class="modpane-bar">
        <button type="button" class="btn btn-ghost btn-sm" id="modScan">${I.arrow} Scan Steam</button>
        <span class="hint" id="modScanHint">Find mods you're already subscribed to.</span>
      </div>
      <div class="mod-list" id="listSteam"></div>
    </div>

    <div class="modpane hide" data-pane="collection">
      <div class="modpane-bar">
        <input id="modColl" class="control" placeholder="Workshop collection URL or ID" spellcheck="false" />
        <button type="button" class="btn btn-ghost btn-sm" id="modResolve">Resolve</button>
      </div>
      <div class="mod-list" id="listColl"></div>
    </div>

    <div class="modpane hide" data-pane="search">
      <div id="modKeyWrap" class="hide" style="margin-bottom:.6rem">
        <div class="field"><span class="lbl">Steam Web API key <span class="hint">for search · steamcommunity.com/dev/apikey</span></span>
          <div class="modpane-bar"><input id="modKey" class="control" type="password" placeholder="paste key" /><button type="button" class="btn btn-ghost btn-sm" id="modKeySave">Save</button></div></div>
      </div>
      <div class="modpane-bar">
        <input id="modQuery" class="control" placeholder="Search mods…" spellcheck="false" />
        <button type="button" class="btn btn-ghost btn-sm" id="modSearchBtn">Search</button>
      </div>
      <div class="mod-list" id="listSearch"></div>
    </div>

    <div class="mods-enabled">
      <div class="mods-enabled-head"><span class="lbl">Enabled mods · <span id="modCount">0</span></span>
        <button type="button" class="btn btn-ghost btn-sm" id="tOpenMods">${I.folder} Mods folder</button></div>
      <div class="chips" id="modEnabled"></div>
      <p class="hint" id="modEnabledEmpty">No mods enabled yet — import from a tab above, or drop .tmod files in the Mods folder.</p>
    </div>`;
    return `
  <section class="view" id="view-servers">
    <div class="page-head rise d1" style="display:flex;align-items:flex-end;justify-content:space-between;gap:1rem;flex-wrap:wrap">
      <div>
        <span class="eyebrow"><span class="i">◆</span> Servers</span>
        <h2>Your hosted worlds.</h2>
        <p>Provision, launch and manage Terraria servers — each in its own sandbox on port 7777.</p>
      </div>
    </div>

    <div class="card rise d2" style="margin-bottom:1.6rem">
      <div class="card-head"><div class="ch-icon">${I.server}</div><div class="ch-text"><h3>Installed</h3><p>Servers on this machine</p></div></div>
      <div class="srv-list" id="serverList"></div>
      <div class="empty" id="serverEmpty">
        <div class="e-icon">${I.inbox}</div>
        <h4>No servers yet</h4>
        <p>Configure one below and hit Provision — it installs into a sandbox and boots automatically.</p>
      </div>
    </div>

    <div class="page-head rise d3" style="margin-bottom:1rem"><span class="eyebrow">Create</span><h2 style="font-size:1.15rem">New server</h2></div>
    <div class="cfg-stack rise d3">
      <div class="card">
        <div class="card-head"><div class="ch-icon">${I.gamepad}</div><div class="ch-text"><h3>Server type</h3><p>Pick a flavour to host</p></div></div>
        <div class="type-grid" id="tKind">${serverTypeCards()}</div>
      </div>
      ${collapse("world", I.world, "World", "Name, size, difficulty & evil", worldBody, true)}
      ${collapse("secrets", I.sparkle, "Special worlds", "Secret seeds — combine freely", secretsBody)}
      ${collapse("net", I.globe, "Players & network", "Slots, port, password, MOTD", netBody)}
      ${collapse("adv", I.sliders, "Advanced", "Seed & server version", advBody)}
      <div id="tModsWrap" class="hide">${collapse("mods", I.puzzle, "Mods", "tModLoader enabled mods", modsBody, true)}</div>

      <div class="card summary-card">
        <div class="card-head"><div class="ch-icon">${I.check}</div><div class="ch-text"><h3>Review & launch</h3><p>Confirm the setup, then provision</p></div></div>
        <div class="sum-grid">
          <div class="sum-cell"><span class="k">Type</span><span class="v accent" id="sumType">Vanilla</span></div>
          <div class="sum-cell"><span class="k">World</span><span class="v" id="sumWorld">World</span></div>
          <div class="sum-cell"><span class="k">Mode</span><span class="v" id="sumMode">Medium · Classic</span></div>
          <div class="sum-cell"><span class="k">Evil biome</span><span class="v" id="sumEvil">Random</span></div>
          <div class="sum-cell"><span class="k">Players</span><span class="v" id="sumPlayers">8</span></div>
          <div class="sum-cell"><span class="k">Special worlds</span><span class="v" id="sumSecrets">None</span></div>
        </div>
        <button class="btn btn-lg btn-block" id="tProvision">${I.play} Provision &amp; start</button>
        <div class="sum-out" id="tOut">Ready to provision.</div>
        <p class="hint" style="margin-top:0.6rem">Vanilla &amp; TShock download their release directly; tModLoader pulls via SteamCMD (larger first run).</p>
      </div>
    </div>

    <div class="card console-card rise d4" style="margin-top:1.6rem">
      <div class="term-head">
        <div class="th-title"><span class="th-dots"><i></i><i></i><i></i></span> Console</div>
        <div class="th-actions">
          <span class="th-target" id="termTarget">no server</span>
          <button class="th-btn" id="termClear" title="Clear (/clear)">${I.x}</button>
        </div>
      </div>
      <div class="term-body" id="console"></div>
      <div class="term-quick" id="termQuick"></div>
      <div class="term-inputbar">
        <span class="term-prompt">›</span>
        <input id="cmdInput" class="term-field" placeholder="/help  ·  or a server command like: say hi" autocomplete="off" spellcheck="false" />
        <button class="btn btn-sm" id="cmdSend">Run</button>
        <div class="term-suggest hide" id="termSuggest"></div>
      </div>
    </div>
  </section>`;
}
function tunnelView() {
    return `
  <section class="view" id="view-tunnel">
    <div class="page-head rise d1"><span class="eyebrow"><span class="i">◆</span> Hyper-Tunnel</span><h2>One copyable address, anywhere.</h2><p>Redirects the local game port to a HyperHoster edge node so friends connect without port-forwarding.</p></div>
    <div class="grid cols-2">
      <div class="card rise d2">
        <div class="card-head"><div class="ch-icon">${I.globe}</div><div class="ch-text"><h3>Session</h3><p>Public endpoint & token</p></div></div>
        <div class="copyfield" style="margin-bottom:1rem"><span class="cf-label">addr</span><span class="cf-value" id="tunAddr">not connected</span><button class="copy" id="tunCopy" data-copy="tunAddr">Copy</button></div>
        <div class="sum-list" style="margin-bottom:1.1rem">
          <div class="sum-row"><span class="sum-k">Game</span><span class="sum-v" id="tunGame">terraria</span></div>
          <div class="sum-row"><span class="sum-k">Port</span><span class="sum-v" id="tunPort">7777</span></div>
          <div class="sum-row"><span class="sum-k">State</span><span class="sum-v" id="tunState">idle</span></div>
          <div class="sum-row"><span class="sum-k">Time left</span><span class="sum-v count" id="tunCountdown">—</span></div>
        </div>
        <div style="display:flex;gap:.6rem;flex-wrap:wrap">
          <button class="btn" id="tunOpen">${I.play} Open tunnel</button>
          <button class="btn btn-ghost" id="tunRedeem">Watch ad · +time</button>
          <button class="btn btn-ghost" id="tunClose">${I.stop} Close</button>
        </div>
        <p class="hint" style="margin-top:.9rem">Time is validated server-side. 15 min before expiry the tunnel warns your server console, then closes cleanly — the world keeps running.</p>
      </div>
      <div class="hero-card rise d3" aria-hidden="true">
        <div class="hc-rings"><i></i><i></i><i></i></div>
        <div class="hc">
          <div class="hc-bar"><i></i><i></i><i></i><span>edge · au1</span></div>
          <div class="hc-body">
            <div class="hc-status"><span class="hc-live off" id="tunLiveDot"></span> <span id="tunLiveState">standby</span></div>
            <div class="hc-rows">
              <div class="r"><span class="k">egress</span><span class="v">:443 (https)</span></div>
              <div class="r"><span class="k">appears as</span><span class="v">hyperhoster.com</span></div>
              <div class="r"><span class="k">tokens</span><span class="v"><b>server-side</b></span></div>
            </div>
            <div class="hc-foot">${I.lock} tunnel severs cleanly · never kills your world</div>
          </div>
        </div>
      </div>
    </div>
  </section>`;
}
function runtimesView() {
    return `
  <section class="view" id="view-runtimes">
    <div class="page-head rise d1"><span class="eyebrow"><span class="i">◆</span> Runtimes</span><h2>Isolated, never global.</h2><p>Dependencies live under <span class="mono">~/.hyperhoster</span> and are referenced by absolute path — nothing touches your system PATH or JAVA_HOME.</p></div>
    <div class="card rise d2">
      <div class="srv-list">
        <div class="srv">
          <div class="s-badge">${I.gamepad}</div>
          <div><h4>SteamCMD</h4><div class="s-meta">anonymous · tModLoader app 1281930</div></div>
          <div class="s-actions"><button class="btn btn-sm btn-ghost" data-ensure="steamcmd">Install & verify</button></div>
        </div>
        <div class="srv">
          <div class="s-badge">${I.runtime}</div>
          <div><h4>OpenJDK — Minecraft matrix</h4><div class="s-meta">&lt;1.17 → 11 · 1.17–1.19 → 17 · 1.20+ → 21</div></div>
          <div class="s-actions"><button class="btn btn-sm btn-ghost" data-ensure="java">Resolve 1.20.4</button></div>
        </div>
      </div>
      <div class="sum-out" id="runtimeOut" style="margin-top:1.1rem">Idle — nothing resolving.</div>
    </div>
  </section>`;
}
const VIEW_HTML = {
    dashboard: dashboardView, servers: serversView, tunnel: tunnelView, runtimes: runtimesView,
};
/* ============================================================================
   MOUNT + RENDER
   ========================================================================== */
const appEl = document.getElementById("app");
appEl.innerHTML = shell();
function render(view) {
    const content = document.getElementById("content");
    content.innerHTML = (VIEW_HTML[view] ?? dashboardView)();
    document.getElementById("crumb").textContent = VIEWS.find((v) => v.id === view)?.label ?? "Dashboard";
    document.getElementById("crumbSub").textContent = view === "dashboard" ? "overview" : view;
    document.querySelectorAll(".nav-item").forEach((n) => n.classList.toggle("on", n.dataset.view === view));
    wireView();
    if (view === "dashboard")
        refreshDashboard();
    if (view === "servers")
        loadServers();
}
function goto(view) { render(view); }
/* global controls */
document.querySelectorAll(".nav-item").forEach((n) => n.addEventListener("click", () => goto(n.dataset.view)));
const themeBtn = document.getElementById("themeToggle");
function syncThemeIcon() { themeBtn.innerHTML = root.getAttribute("data-theme") === "light" ? I.moon : I.sun; }
syncThemeIcon();
themeBtn.addEventListener("click", () => {
    const next = root.getAttribute("data-theme") === "light" ? "dark" : "light";
    root.setAttribute("data-theme", next);
    try {
        localStorage.setItem("hh_theme", next);
    }
    catch { /* ignore */ }
    syncThemeIcon();
});
document.getElementById("revealBtn").addEventListener("click", () => { api.openSandbox(); toast("info", "Opened sandbox", "~/.hyperhoster in your file explorer"); });
document.getElementById("overlayX").addEventListener("click", hideOverlay);
document.getElementById("overlayRedeem").addEventListener("click", () => redeem());
/* ============================================================================
   SYSTEM + DASHBOARD
   ========================================================================== */
let sysInfo = null;
async function loadSystem() {
    sysInfo = await api.getSystemInfo();
    const set = (id, v) => { const el = document.getElementById(id); if (el)
        el.textContent = v; };
    set("sideOs", `${sysInfo.os}/${sysInfo.arch}`);
    refreshDashboard();
}
function refreshDashboard() {
    if (!sysInfo)
        return;
    const set = (id, v) => { const el = document.getElementById(id); if (el)
        el.textContent = v; };
    set("dashOs", `${sysInfo.os} · ${sysInfo.arch}`);
    set("dashRoot", sysInfo.homeDir);
    set("statHost", `${sysInfo.os}`);
    const running = [...servers.values()].filter((s) => s.status === "running").length;
    set("statServers", `${servers.size}`);
    const statServers = document.getElementById("statServers");
    if (statServers)
        statServers.innerHTML = `${servers.size} <small>installed</small>`;
    set("statRunning", running ? `${running} running` : "none running");
}
const servers = new Map();
let activeServerId = "";
function renderServerList() {
    const list = document.getElementById("serverList");
    const empty = document.getElementById("serverEmpty");
    if (!list)
        return;
    if (servers.size === 0) {
        list.innerHTML = "";
        if (empty)
            empty.style.display = "flex";
        refreshDashboard();
        return;
    }
    if (empty)
        empty.style.display = "none";
    list.innerHTML = [...servers.entries()].map(([id, s]) => {
        const running = s.status === "running";
        const idle = s.status === "stopped" || s.status === "crashed";
        return `<div class="srv">
      <div class="s-badge">${I.gamepad}</div>
      <div><h4>${KIND_LABEL[s.kind] ?? s.kind}</h4><div class="s-meta">${s.world} · port 7777</div></div>
      <div class="s-actions">
        <span class="pill ${s.status}"><span class="dot"></span>${s.status}</span>
        ${running ? `<button class="btn btn-sm btn-ghost" data-tunnel="${id}">${I.tunnel} Tunnel</button>` : ""}
        ${running ? `<button class="btn btn-sm btn-danger" data-stop="${id}">Stop</button>` : ""}
        ${idle ? `<button class="btn btn-sm" data-start="${id}">${I.play} Start</button>` : ""}
      </div>
    </div>`;
    }).join("");
    wireServerButtons();
    refreshDashboard();
    updateTermTarget();
}
function wireServerButtons() {
    document.querySelectorAll("[data-stop]").forEach((b) => {
        b.onclick = async () => {
            const id = b.dataset.stop;
            b.setAttribute("disabled", "true");
            appendConsole(`[HyperHoster] stopping ${id}…`, true);
            try {
                await api.stopServer(id);
                toast("info", "Stopping server", KIND_LABEL[id] ?? id);
            }
            catch (e) {
                toast("err", "Stop failed", String(e));
            }
        };
    });
    document.querySelectorAll("[data-tunnel]").forEach((b) => {
        b.onclick = async () => {
            activeServerId = b.dataset.tunnel;
            const s = await api.openTunnel(activeServerId, "terraria");
            applyTunnel(s);
            toast("ok", "Tunnel opening", "Redirecting port 7777");
            goto("tunnel");
        };
    });
    document.querySelectorAll("[data-start]").forEach((b) => {
        b.onclick = async () => {
            const id = b.dataset.start;
            b.setAttribute("disabled", "true");
            activeServerId = id;
            appendConsole(`[HyperHoster] starting ${id}…`, true);
            const entry = servers.get(id);
            if (entry) {
                entry.status = "starting";
                renderServerList();
            }
            try {
                await api.startServer(id);
            }
            catch (e) {
                toast("err", "Start failed", String(e));
            }
        };
    });
}
async function loadServers() {
    const list = await api.listServers();
    for (const s of list) {
        const existing = servers.get(s.kind);
        servers.set(s.kind, { kind: s.kind, world: existing?.world ?? "world", status: s.status });
    }
    renderServerList();
}
/* ============================================================================
   CONFIG FORM
   ========================================================================== */
function wireCollapsibles() {
    document.querySelectorAll("[data-collapse] .collapse-head").forEach((h) => {
        h.onclick = () => h.closest(".collapse").classList.toggle("open");
    });
}
/* ============================================================================
   WORKSHOP MODS PANEL
   ========================================================================== */
function humanSize(b) {
    if (!b)
        return "";
    const u = ["B", "KB", "MB", "GB", "TB"];
    let i = 0, n = b;
    while (n >= 1024 && i < u.length - 1) {
        n /= 1024;
        i++;
    }
    return `${i === 0 ? n : n.toFixed(1)} ${u[i]}`;
}
function fmtSubs(n) {
    if (n >= 1e6)
        return `${(n / 1e6).toFixed(1)}M`;
    if (n >= 1e3)
        return `${(n / 1e3).toFixed(0)}K`;
    return String(n);
}
function escAttr(s) { return s.replace(/&/g, "&amp;").replace(/"/g, "&quot;"); }
function wireModsPanel() {
    const tabs = document.getElementById("modTabs");
    if (!tabs)
        return;
    const kind = "tmodloader";
    tabs.querySelectorAll("[data-modtab]").forEach((b) => {
        b.onclick = () => {
            tabs.querySelectorAll(".on").forEach((x) => x.classList.remove("on"));
            b.classList.add("on");
            const t = b.dataset.modtab;
            document.querySelectorAll(".modpane").forEach((p) => p.classList.toggle("hide", p.dataset.pane !== t));
            if (t === "search")
                checkKey();
        };
    });
    const wsRow = (m) => {
        const subs = m.subscriptions ? ` · ${fmtSubs(m.subscriptions)} subs` : "";
        return `<div class="mod-row"><div class="mod-info"><div class="mod-title">${m.title}</div><div class="mod-sub">${humanSize(m.fileSize)}${subs}</div></div><button class="btn btn-sm btn-ghost" data-add-id="${m.id}">Add</button></div>`;
    };
    const scan = document.getElementById("modScan");
    if (scan)
        scan.onclick = async () => {
            scan.setAttribute("disabled", "true");
            const o = scan.innerHTML;
            scan.innerHTML = `<span class="spinner"></span>`;
            try {
                const mods = await api.scanLocalMods();
                const list = document.getElementById("listSteam");
                list.innerHTML = mods.map((m) => `<div class="mod-row"><div class="mod-info"><div class="mod-title">${m.title}</div><div class="mod-sub">${m.internalName}${m.sizeText ? " · " + m.sizeText : ""}</div></div><button class="btn btn-sm btn-ghost" data-add-path="${escAttr(m.tmodPath)}">Add</button></div>`).join("") || `<p class="hint">No subscribed tModLoader mods found in your Steam install.</p>`;
                const hint = document.getElementById("modScanHint");
                if (hint)
                    hint.textContent = `${mods.length} subscribed mods found.`;
                wireAdd();
            }
            catch (e) {
                toast("err", "Scan failed", String(e));
            }
            finally {
                scan.removeAttribute("disabled");
                scan.innerHTML = o;
            }
        };
    const resolve = document.getElementById("modResolve");
    if (resolve)
        resolve.onclick = async () => {
            const url = document.getElementById("modColl").value.trim();
            if (!url)
                return;
            resolve.setAttribute("disabled", "true");
            const o = resolve.innerHTML;
            resolve.innerHTML = `<span class="spinner"></span>`;
            try {
                const items = await api.resolveCollection(url);
                const list = document.getElementById("listColl");
                const all = items.length ? `<button class="btn btn-sm btn-block" data-add-all='${escAttr(JSON.stringify(items.map((i) => i.id)))}' style="margin-bottom:.4rem">${I.plus} Import all ${items.length}</button>` : "";
                list.innerHTML = all + items.map(wsRow).join("") || `<p class="hint">No mods in that collection.</p>`;
                wireAdd();
            }
            catch (e) {
                toast("err", "Resolve failed", String(e));
            }
            finally {
                resolve.removeAttribute("disabled");
                resolve.innerHTML = o;
            }
        };
    const doSearch = async () => {
        const q = document.getElementById("modQuery").value.trim();
        if (!q)
            return;
        try {
            const items = await api.searchWorkshop(q);
            const list = document.getElementById("listSearch");
            list.innerHTML = items.map(wsRow).join("") || `<p class="hint">No results.</p>`;
            wireAdd();
        }
        catch (e) {
            toast("err", "Search failed", "Add a Steam API key below");
            checkKey();
        }
    };
    document.getElementById("modSearchBtn")?.addEventListener("click", doSearch);
    const query = document.getElementById("modQuery");
    if (query)
        query.onkeydown = (e) => { if (e.key === "Enter")
            doSearch(); };
    async function checkKey() {
        const s = await api.getSettings();
        document.getElementById("modKeyWrap")?.classList.toggle("hide", Boolean(s.steamApiKey));
    }
    document.getElementById("modKeySave")?.addEventListener("click", async () => {
        const key = document.getElementById("modKey").value.trim();
        await api.setSteamApiKey(key);
        toast("ok", "API key saved", "Workshop search enabled");
        checkKey();
    });
    function wireAdd() {
        document.querySelectorAll("[data-add-id]").forEach((b) => { b.onclick = () => importIds([b.dataset.addId], b); });
        document.querySelectorAll("[data-add-all]").forEach((b) => { b.onclick = () => importIds(JSON.parse(b.dataset.addAll), b); });
        document.querySelectorAll("[data-add-path]").forEach((b) => { b.onclick = () => importPaths([b.dataset.addPath], b); });
    }
    const reportImport = (r) => {
        const deps = r.added.length > 1 ? ` (+${r.added.length - 1} dependency${r.added.length > 2 ? "s" : ""})` : "";
        toast("ok", "Mods installed", (r.added[0] ?? "done") + deps);
        if (r.missing.length)
            toast("err", "Missing dependencies", `Subscribe on Steam & re-scan: ${r.missing.join(", ")}`);
        renderEnabled();
    };
    async function importIds(ids, b) {
        b.setAttribute("disabled", "true");
        const o = b.innerHTML;
        b.innerHTML = `<span class="spinner"></span>`;
        toast("info", "Downloading mods", `${ids.length} via SteamCMD…`);
        appendConsole(`[HyperHoster] downloading ${ids.length} workshop mod(s)…`, true);
        try {
            reportImport(await api.importWorkshopMods(kind, ids));
        }
        catch (e) {
            toast("err", "Import failed", String(e));
        }
        finally {
            b.removeAttribute("disabled");
            b.innerHTML = o;
        }
    }
    async function importPaths(paths, b) {
        b.setAttribute("disabled", "true");
        const o = b.innerHTML;
        b.innerHTML = `<span class="spinner"></span>`;
        try {
            reportImport(await api.importLocalMods(kind, paths));
        }
        catch (e) {
            toast("err", "Import failed", String(e));
        }
        finally {
            b.removeAttribute("disabled");
            b.innerHTML = o;
        }
    }
    document.getElementById("tOpenMods")?.addEventListener("click", () => { api.openModsFolder(); toast("info", "Opened Mods folder", "Drop .tmod files here"); });
    async function renderEnabled() {
        const enabled = await api.getEnabledMods(kind);
        const el = document.getElementById("modEnabled");
        const empty = document.getElementById("modEnabledEmpty");
        const count = document.getElementById("modCount");
        if (count)
            count.textContent = String(enabled.length);
        if (empty)
            empty.style.display = enabled.length ? "none" : "block";
        if (!el)
            return;
        el.innerHTML = enabled.map((n) => `<span class="chip-mod">${n}<button data-rm="${escAttr(n)}" aria-label="Remove">${I.x}</button></span>`).join("");
        el.querySelectorAll("[data-rm]").forEach((b) => {
            b.onclick = async () => { await api.removeEnabledMod(kind, b.dataset.rm); renderEnabled(); toast("info", "Mod disabled", b.dataset.rm); };
        });
    }
    renderEnabled();
}
function wireProvisionForm() {
    const provisionBtn = document.getElementById("tProvision");
    if (!provisionBtn)
        return;
    let kind = "vanilla";
    const kindEl = document.getElementById("tKind");
    const verWrap = document.getElementById("tVerWrap");
    const modsWrap = document.getElementById("tModsWrap");
    const syncKind = () => {
        verWrap.classList.toggle("hide", kind === "tmodloader");
        modsWrap.classList.toggle("hide", kind !== "tmodloader");
        updateSummary();
    };
    kindEl.querySelectorAll("[data-kind]").forEach((b) => {
        b.onclick = () => {
            kind = b.dataset.kind;
            kindEl.querySelectorAll(".on").forEach((x) => x.classList.remove("on"));
            b.classList.add("on");
            syncKind();
        };
    });
    wireModsPanel();
    const val = (id) => document.getElementById(id)?.value ?? "";
    const checked = (id) => document.getElementById(id)?.checked ?? false;
    const SIZE = { "1": "Small", "2": "Medium", "3": "Large" };
    const DIFF = { "0": "Classic", "1": "Expert", "2": "Master", "3": "Journey" };
    const EVIL = { random: "Random", corruption: "Corruption", crimson: "Crimson" };
    function selectedSecrets() {
        return Array.from(document.querySelectorAll("#tSecrets input:checked")).map((c) => c.value);
    }
    function updateSummary() {
        const set = (id, v) => { const el = document.getElementById(id); if (el)
            el.textContent = v; };
        set("sumType", KIND_LABEL[kind] ?? kind);
        set("sumWorld", val("tWorld").trim() || "World");
        set("sumMode", `${SIZE[val("tSize")] ?? "Medium"} · ${DIFF[val("tDiff")] ?? "Classic"}`);
        set("sumEvil", EVIL[val("tEvil")] ?? "Random");
        set("sumPlayers", val("tMax") || "8");
        const secrets = selectedSecrets();
        set("sumSecrets", secrets.includes("getfixedboi") ? "Get Fixed Boi" : secrets.length ? `${secrets.length} selected` : "None");
    }
    // "Get Fixed Boi" is exclusive-ish: selecting it hints it supersedes the rest.
    const allChip = document.querySelector('#tSecrets input[value="getfixedboi"]');
    document.querySelectorAll("#tSecrets input").forEach((c) => {
        c.addEventListener("change", () => {
            if (c === allChip && c.checked) {
                document.querySelectorAll("#tSecrets input").forEach((o) => { if (o !== allChip)
                    o.checked = false; });
            }
            else if (c.checked && allChip) {
                allChip.checked = false;
            }
            updateSummary();
        });
    });
    document.querySelectorAll(".cfg-main input, .cfg-main select").forEach((el) => {
        el.addEventListener("input", updateSummary);
    });
    updateSummary();
    provisionBtn.onclick = async () => {
        const world = val("tWorld").trim() || "World";
        const cfg = {
            serverName: `HyperHoster ${KIND_LABEL[kind] ?? kind}`,
            port: Number(val("tPort")) || 7777,
            maxPlayers: Number(val("tMax")) || 8,
            password: val("tPass"),
            motd: val("tMotd").trim(),
            secure: checked("tSecure"),
            upnp: checked("tUpnp"),
            npcStream: 0,
            language: "en-US",
            world: {
                name: world, size: Number(val("tSize")), difficulty: Number(val("tDiff")),
                evil: val("tEvil"), autoCreate: true, seed: val("tSeed").trim(), secretSeeds: selectedSecrets(),
            },
            mods: [], // managed via the Workshop mods panel (enabled.json)
        };
        const version = val("tVer").trim();
        const out = document.getElementById("tOut");
        provisionBtn.disabled = true;
        if (out)
            out.innerHTML = `<span class="spinner"></span> Provisioning ${KIND_LABEL[kind] ?? kind}…`;
        servers.set(kind, { kind, world, status: "starting" });
        renderServerList();
        appendConsole(`[HyperHoster] provisioning ${kind} "${world}"…`, true);
        try {
            const inst = await api.startTerrariaServer(kind, version, cfg);
            if (out)
                out.textContent = `Installed: ${inst.version}`;
            activeServerId = kind;
            toast("ok", "Server provisioned", `${KIND_LABEL[kind] ?? kind} · ${world}`);
        }
        catch (e) {
            if (out)
                out.textContent = "Error: " + String(e);
            servers.delete(kind);
            renderServerList();
            toast("err", "Provision failed", String(e));
        }
        finally {
            provisionBtn.disabled = false;
        }
    };
    renderServerList();
}
/* per-view wiring */
function wireView() {
    wireCollapsibles();
    document.querySelectorAll(".copy").forEach((b) => {
        b.onclick = async () => {
            const target = document.getElementById(b.dataset.copy);
            if (!target)
                return;
            await api.copyText(target.textContent ?? "");
            const orig = b.textContent;
            b.textContent = "Copied";
            b.classList.add("done");
            setTimeout(() => { b.textContent = orig; b.classList.remove("done"); }, 1400);
        };
    });
    document.querySelectorAll("[data-goto]").forEach((b) => { b.onclick = () => goto(b.dataset.goto); });
    document.querySelectorAll("[data-ensure]").forEach((b) => {
        b.onclick = async () => {
            const out = document.getElementById("runtimeOut");
            const which = b.dataset.ensure;
            b.disabled = true;
            const orig = b.innerHTML;
            b.innerHTML = `<span class="spinner"></span>`;
            try {
                if (which === "java") {
                    if (out)
                        out.innerHTML = `<span class="spinner"></span> resolving + verifying openjdk…`;
                    const rt = await api.provisionJava("1.20.4");
                    if (out)
                        out.textContent = `✓ java ${rt.major} — ${rt.version}`;
                    toast("ok", "Runtime ready", `OpenJDK ${rt.major}`);
                }
                else if (which === "steamcmd") {
                    if (out)
                        out.innerHTML = `<span class="spinner"></span> installing steamcmd…`;
                    await api.ensureSteamCMD();
                    if (out)
                        out.textContent = "✓ steamcmd ready";
                    toast("ok", "SteamCMD ready", "verified via self-update");
                }
            }
            catch (e) {
                if (out)
                    out.textContent = "error: " + String(e);
                toast("err", "Failed", String(e));
            }
            finally {
                b.disabled = false;
                b.innerHTML = orig;
            }
        };
    });
    const tunOpen = document.getElementById("tunOpen");
    if (tunOpen) {
        tunOpen.onclick = async () => {
            const s = await api.openTunnel(activeServerId || "terraria", "terraria");
            applyTunnel(s);
            toast("ok", "Tunnel open", s.publicAddr);
        };
        document.getElementById("tunClose").onclick = async () => {
            await api.closeTunnel();
            setTunnelText("idle", "not connected");
            setCountdown(null);
            toast("info", "Tunnel closed", "world keeps running");
        };
        document.getElementById("tunRedeem").onclick = () => redeem();
    }
    wireProvisionForm();
    wireTerminal();
}
/* ============================================================================
   TUNNEL + CONSOLE + COUNTDOWN
   ========================================================================== */
function applyTunnel(s) {
    setTunnelText(s.status, s.publicAddr);
    const set = (id, v) => { const el = document.getElementById(id); if (el)
        el.textContent = v; };
    set("tunGame", s.game);
    set("tunPort", String(s.localPort));
}
function setTunnelText(state, addr) {
    const set = (id, v) => { const el = document.getElementById(id); if (el)
        el.textContent = v; };
    const active = state === "active";
    set("tunState", state);
    set("tunAddr", addr);
    set("tunLiveState", active ? "live" : "standby");
    document.getElementById("tunLiveDot")?.classList.toggle("off", !active);
    set("dashTunnelState", active ? "Tunnel active" : "Tunnel idle");
    document.getElementById("dashLive")?.classList.toggle("off", !active);
    set("dashAddr", addr);
    set("statTunnel", active ? "Active" : "Idle");
    set("statTunnelSub", active ? addr : "not connected");
    const dashPort = document.getElementById("dashPort");
    if (dashPort)
        dashPort.textContent = addr === "not connected" ? "—" : "7777";
}
function nowTs() {
    const d = new Date();
    const p = (n) => String(n).padStart(2, "0");
    return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
}
function termPrint(text, kind = "out") {
    const c = document.getElementById("console");
    if (!c)
        return;
    const atBottom = c.scrollHeight - c.scrollTop - c.clientHeight < 48;
    const line = document.createElement("div");
    line.className = `tline ${kind}`;
    line.innerHTML = `<span class="ts">${nowTs()}</span><span class="tx"></span>`;
    line.querySelector(".tx").textContent = text;
    c.appendChild(line);
    while (c.childElementCount > 500)
        c.removeChild(c.firstChild);
    if (atBottom)
        c.scrollTop = c.scrollHeight;
}
function termClear() { const c = document.getElementById("console"); if (c)
    c.innerHTML = ""; }
// legacy shim — callers pass own=true for HyperHoster messages, else server output
function appendConsole(line, own = false) { termPrint(line, own ? "sys" : "out"); }
function commandTarget() {
    return activeServerId || [...servers.keys()].find((k) => servers.get(k)?.status === "running") || "";
}
function updateTermTarget() {
    const el = document.getElementById("termTarget");
    if (!el)
        return;
    const t = commandTarget();
    const running = Boolean(t) && servers.get(t)?.status === "running";
    el.textContent = t ? `${KIND_LABEL[t] ?? t}${running ? " · live" : ""}` : "no server";
    el.classList.toggle("live", running);
}
const SRV_COMMANDS = [
    { name: "help", desc: "the server's own command list", quick: true },
    { name: "playing", desc: "list connected players", quick: true },
    { name: "say", usage: "say <message>", desc: "broadcast a message to players", quick: true, needsArg: true },
    { name: "save", desc: "save the world now", quick: true },
    { name: "settle", desc: "settle all liquids", quick: true },
    { name: "dawn", desc: "set time to dawn", quick: true },
    { name: "noon", desc: "set time to noon", quick: true },
    { name: "dusk", desc: "set time to dusk", quick: true },
    { name: "midnight", desc: "set time to midnight", quick: true },
    { name: "time", desc: "show the in-game time" },
    { name: "kick", usage: "kick <player>", desc: "kick a player", needsArg: true },
    { name: "ban", usage: "ban <player>", desc: "ban a player", needsArg: true },
    { name: "password", usage: "password <pass>", desc: "change the password", needsArg: true },
    { name: "motd", usage: "motd <text>", desc: "set the message of the day", needsArg: true },
    { name: "version", desc: "show the server version" },
    { name: "seed", desc: "show the world seed" },
    { name: "exit", desc: "save & stop the server" },
];
const HH_COMMANDS = [
    { name: "help", usage: "/help", desc: "show this help", run: () => showHelp() },
    { name: "clear", usage: "/clear", desc: "clear the console", run: () => termClear() },
    { name: "servers", usage: "/servers", desc: "list installed servers", run: () => {
            if (!servers.size) {
                termPrint("no servers installed", "sys");
                return;
            }
            termPrint("SERVERS", "head");
            servers.forEach((s, id) => termPrint(`  ${(KIND_LABEL[id] ?? id).padEnd(12)} ${s.status}`, s.status === "running" ? "info" : "sys"));
        } },
    { name: "mods", usage: "/mods", desc: "list enabled tModLoader mods", run: async () => {
            const mods = await api.getEnabledMods("tmodloader");
            if (!mods.length) {
                termPrint("no mods enabled", "sys");
                return;
            }
            termPrint(`ENABLED MODS (${mods.length})`, "head");
            mods.forEach((m) => termPrint("  " + m, "out"));
        } },
    { name: "start", usage: "/start <vanilla|tmodloader|tshock>", desc: "provision & start a server", run: async (a) => {
            const k = a[0];
            if (!k) {
                termPrint("usage: /start <kind>", "warn");
                return;
            }
            termPrint(`starting ${k}…`, "info");
            try {
                await api.startServer(k);
                activeServerId = k;
                updateTermTarget();
            }
            catch (e) {
                termPrint(String(e), "err");
            }
        } },
    { name: "stop", usage: "/stop [kind]", desc: "stop a running server", run: async (a) => {
            const k = a[0] || commandTarget();
            if (!k) {
                termPrint("no running server", "warn");
                return;
            }
            termPrint(`stopping ${k}…`, "info");
            try {
                await api.stopServer(k);
            }
            catch (e) {
                termPrint(String(e), "err");
            }
        } },
    { name: "tunnel", usage: "/tunnel [close]", desc: "open or close the hyper-tunnel", run: async (a) => {
            if (a[0] === "close") {
                await api.closeTunnel();
                setTunnelText("idle", "not connected");
                termPrint("tunnel closed", "info");
                return;
            }
            const s = await api.openTunnel(commandTarget() || "terraria", "terraria");
            applyTunnel(s);
            termPrint(`tunnel → ${s.publicAddr}`, "info");
        } },
    { name: "target", usage: "/target <kind>", desc: "set the command target server", run: (a) => {
            if (!a[0]) {
                termPrint(`target: ${commandTarget() || "none"}`, "sys");
                return;
            }
            activeServerId = a[0];
            updateTermTarget();
            termPrint(`target → ${a[0]}`, "info");
        } },
    { name: "ad", usage: "/ad", desc: "redeem ad time (+2h tunnel)", run: () => redeem() },
    { name: "theme", usage: "/theme", desc: "toggle light / dark", run: () => document.getElementById("themeToggle")?.click() },
    { name: "folder", usage: "/folder", desc: "reveal the sandbox folder", run: () => { api.openSandbox(); termPrint("opened ~/.hyperhoster", "info"); } },
];
function showHelp() {
    termPrint("HYPERHOSTER COMMANDS", "head");
    HH_COMMANDS.forEach((c) => termPrint(`  ${c.usage.padEnd(36)}${c.desc}`, "sys"));
    termPrint("SERVER COMMANDS  (sent to the running server)", "head");
    SRV_COMMANDS.forEach((c) => termPrint(`  ${(c.usage ?? c.name).padEnd(36)}${c.desc}`, "sys"));
    termPrint("↑/↓ history · Tab complete · click a chip below", "sys");
}
function runCommand(raw) {
    termPrint(raw, "cmd");
    if (raw.startsWith("/")) {
        const parts = raw.slice(1).trim().split(/\s+/);
        const cmd = HH_COMMANDS.find((c) => c.name === parts[0].toLowerCase());
        if (cmd)
            Promise.resolve(cmd.run(parts.slice(1))).catch((e) => termPrint(String(e), "err"));
        else
            termPrint(`unknown command: /${parts[0]} — try /help`, "err");
        return;
    }
    const target = commandTarget();
    if (!target) {
        termPrint("no running server — start one first (/start …)", "warn");
        return;
    }
    api.broadcast(target, raw).catch(() => { });
}
/* autocomplete */
let suggestNames = [];
let suggestIdx = -1;
function candidatesFor(v) {
    if (v.startsWith("/")) {
        const q = v.slice(1).toLowerCase();
        return HH_COMMANDS.filter((c) => c.name.startsWith(q)).map((c) => ({ name: "/" + c.name, desc: c.desc }));
    }
    const q = v.toLowerCase();
    if (!q)
        return [];
    return SRV_COMMANDS.filter((c) => c.name.startsWith(q)).map((c) => ({ name: c.name, desc: c.desc }));
}
function showSuggest(v) {
    const box = document.getElementById("termSuggest");
    if (!box)
        return;
    const q = v.trim();
    const items = candidatesFor(q);
    if (!q || items.length === 0 || (items.length === 1 && items[0].name === q)) {
        hideSuggest();
        return;
    }
    suggestNames = items.map((i) => i.name);
    suggestIdx = -1;
    box.innerHTML = items.slice(0, 6).map((i) => `<div class="ts-item"><span class="tsi-name">${i.name}</span><span class="tsi-desc">${i.desc}</span></div>`).join("");
    box.classList.remove("hide");
    box.querySelectorAll(".ts-item").forEach((el) => { el.onclick = () => applySuggest(el.querySelector(".tsi-name").textContent); });
}
function hideSuggest() { document.getElementById("termSuggest")?.classList.add("hide"); suggestIdx = -1; }
function suggestVisible() { const b = document.getElementById("termSuggest"); return Boolean(b) && !b.classList.contains("hide"); }
function suggestNav(dir) {
    if (!suggestVisible())
        return false;
    const items = document.querySelectorAll("#termSuggest .ts-item");
    if (!items.length)
        return false;
    suggestIdx = (suggestIdx + dir + items.length) % items.length;
    items.forEach((el, i) => el.classList.toggle("on", i === suggestIdx));
    return true;
}
function suggestPick() {
    if (!suggestVisible() || suggestIdx < 0)
        return false;
    const el = document.querySelectorAll("#termSuggest .ts-item")[suggestIdx];
    if (el) {
        applySuggest(el.querySelector(".tsi-name").textContent);
        return true;
    }
    return false;
}
function applySuggest(name) {
    const input = document.getElementById("cmdInput");
    input.value = name + " ";
    input.focus();
    hideSuggest();
}
function wireTerminal() {
    const input = document.getElementById("cmdInput");
    const send = document.getElementById("cmdSend");
    if (!input || !send)
        return;
    const quick = document.getElementById("termQuick");
    if (quick) {
        quick.innerHTML = SRV_COMMANDS.filter((c) => c.quick).map((c) => `<button class="term-chip" data-cmd="${c.name}" data-arg="${c.needsArg ? 1 : 0}" title="${c.desc}">${c.name}</button>`).join("");
        quick.querySelectorAll("[data-cmd]").forEach((b) => {
            b.onclick = () => {
                const name = b.dataset.cmd;
                if (b.dataset.arg === "1") {
                    input.value = name + " ";
                    input.focus();
                }
                else
                    runCommand(name);
            };
        });
    }
    document.getElementById("termClear")?.addEventListener("click", termClear);
    const hist = [];
    let hi = -1;
    const submit = () => {
        const raw = input.value.trim();
        if (!raw)
            return;
        hist.unshift(raw);
        if (hist.length > 100)
            hist.pop();
        hi = -1;
        input.value = "";
        hideSuggest();
        runCommand(raw);
    };
    send.onclick = submit;
    input.oninput = () => showSuggest(input.value);
    input.onkeydown = (e) => {
        if (e.key === "Enter") {
            if (suggestPick())
                return;
            submit();
        }
        else if (e.key === "Tab") {
            e.preventDefault();
            if (suggestNames.length)
                applySuggest(suggestNames[Math.max(0, suggestIdx)]);
        }
        else if (e.key === "Escape") {
            hideSuggest();
        }
        else if (e.key === "ArrowUp") {
            e.preventDefault();
            if (suggestNav(-1))
                return;
            if (hi < hist.length - 1) {
                hi++;
                input.value = hist[hi];
            }
        }
        else if (e.key === "ArrowDown") {
            e.preventDefault();
            if (suggestNav(1))
                return;
            if (hi > 0) {
                hi--;
                input.value = hist[hi];
            }
            else {
                hi = -1;
                input.value = "";
            }
        }
    };
    if (!document.getElementById("console")?.childElementCount) {
        termPrint("HyperHoster terminal ready — type /help for commands", "sys");
    }
    updateTermTarget();
}
function fmtDuration(sec) {
    if (sec <= 0)
        return "expired";
    const h = Math.floor(sec / 3600), m = Math.floor((sec % 3600) / 60), s = sec % 60;
    return h > 0 ? `${h}h ${String(m).padStart(2, "0")}m` : `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}
const WARN_AT = 15 * 60;
function setCountdown(sec) {
    ["tunCountdown", "dashCountdown"].forEach((id) => {
        const el = document.getElementById(id);
        if (!el)
            return;
        el.textContent = sec === null ? "—" : fmtDuration(sec);
        el.classList.toggle("warn", sec !== null && sec <= WARN_AT);
    });
}
async function redeem() {
    const s = await api.redeemAd("dev-ad-token");
    hideOverlay();
    if (s) {
        applyTunnel(s);
        toast("ok", "Time added", "+2h tunnel time");
    }
}
function showOverlay(cmd) {
    const cmdEl = document.getElementById("overlayCmd");
    if (cmdEl)
        cmdEl.textContent = cmd;
    document.getElementById("overlay")?.classList.add("show");
}
function hideOverlay() { document.getElementById("overlay")?.classList.remove("show"); }
/* ============================================================================
   BACKEND EVENTS
   ========================================================================== */
api.on("server:log", (data) => { appendConsole(data.line); });
api.on("server:status", (data) => {
    const d = data;
    const existing = servers.get(d.id);
    servers.set(d.id, { kind: existing?.kind ?? d.id, world: existing?.world ?? "world", status: d.status });
    renderServerList();
    if (d.status === "running")
        toast("ok", "Server running", KIND_LABEL[d.id] ?? d.id);
    if (d.status === "crashed")
        toast("err", "Server crashed", KIND_LABEL[d.id] ?? d.id);
});
api.on("tunnel:status", (data) => {
    const s = data;
    setTunnelText(s.status, s.publicAddr || "not connected");
    if (s.status === "closed" || s.status === "idle")
        setCountdown(null);
});
api.on("tunnel:token", (data) => { setCountdown(data.remainingSeconds); });
api.on("tunnel:warning", (data) => {
    const t = data;
    setCountdown(t.remainingSeconds);
    showOverlay(t.command ?? api.WARNING_COMMAND);
    appendConsole(`[HyperHoster] injecting console alert → ${t.command ?? api.WARNING_COMMAND}`, true);
    toast("info", "Tunnel closing soon", "15 minutes left");
});
/* boot */
render("dashboard");
loadSystem();
loadServers(); // populate the registry so the dashboard counts are right up front
