// Thin frontend over the Wails-bound Go handlers. The backend binds one struct
// per domain (servers, files, content, players, ops, playit, system); merge
// them into a single flat namespace so call sites stay `go().Method(...)`.
let _api;
const go = () => (_api ||= Object.assign({}, ...Object.values(window.go).map((pkg) => Object.values(pkg)[0])));
const rt = () => window.runtime;

let state = { servers: [], current: null, consoleOff: null };

// --- helpers ---
function toast(msg, isError) {
  const t = document.getElementById("toast");
  t.textContent = msg;
  t.className = "toast" + (isError ? " error" : "");
  t.hidden = false;
  clearTimeout(t._t);
  t._t = setTimeout(() => (t.hidden = true), isError ? 6000 : 3000);
}
const gb = (mb) => (mb / 1024).toFixed(1) + " GB";
const el = (html) => { const d = document.createElement("div"); d.innerHTML = html.trim(); return d.firstChild; };

function showView(name) {
  document.querySelectorAll(".view").forEach((v) => v.classList.remove("active"));
  document.getElementById("view-" + name).classList.add("active");
}

// --- system info ---
async function loadSysInfo() {
  const s = await go().SystemInfo();
  const javaTxt = s.java && s.java.length ? s.java.map((j) => "Java " + j.Major).join(", ") : "none (auto-installs)";
  document.getElementById("sysinfo").innerHTML =
    `<div><b>CPU</b> ${s.cpuCores} cores</div>` +
    `<div><b>RAM</b> ${gb(s.ramTotalMB)}</div>` +
    `<div><b>Disk free</b> ${gb(s.diskFreeMB)}</div>` +
    `<div><b>Java</b> ${javaTxt}</div>`;
  return s;
}

function renderStats(s, servers) {
  const running = servers.filter((v) => v.Status.State === "running").length;
  const ramPct = s.ramTotalMB ? Math.round((s.ramUsedMB / s.ramTotalMB) * 100) : 0;
  const diskPct = s.diskTotalMB ? Math.round(((s.diskTotalMB - s.diskFreeMB) / s.diskTotalMB) * 100) : 0;
  document.getElementById("stats").innerHTML = `
    <div class="stat"><div class="label">Servers</div><div class="value">${servers.length}</div><div class="sub">${running} running</div></div>
    <div class="stat"><div class="label">System RAM</div><div class="value">${ramPct}%</div><div class="bar"><span style="width:${ramPct}%"></span></div><div class="sub">${gb(s.ramUsedMB)} / ${gb(s.ramTotalMB)}</div></div>
    <div class="stat"><div class="label">Disk</div><div class="value">${diskPct}%</div><div class="bar"><span style="width:${diskPct}%"></span></div><div class="sub">${gb(s.diskFreeMB)} free</div></div>
    <div class="stat"><div class="label">CPU</div><div class="value">${s.cpuCores}</div><div class="sub" title="${s.cpuModel}">cores</div></div>`;
}

// --- dashboard ---
async function refresh() {
  try {
    const [sys, servers] = await Promise.all([go().SystemInfo(), go().ListServers()]);
    state.servers = servers || [];
    renderStats(sys, state.servers);
    renderServers(state.servers);
    if (state.current) updateServerView();
  } catch (e) { console.error(e); }
}

function renderServers(servers) {
  const list = document.getElementById("server-list");
  if (!servers.length) {
    list.innerHTML = "";
    list.appendChild(el(`<div class="empty">No servers yet. Click <b>Create Server</b> to make your first one.</div>`));
    return;
  }
  list.innerHTML = "";
  servers.forEach((v) => {
    const st = v.Status.State;
    const running = st === "running" || st === "starting";
    const card = el(`
      <div class="server-card">
        <h3><span class="dot ${st}"></span> ${escapeHtml(v.Name)}</h3>
        <div class="tags"><span class="tag">${v.Type}</span><span class="tag">MC ${v.MCVersion}</span><span class="tag">${v.MemoryMB} MB</span></div>
        <div class="card-actions"></div>
      </div>`);
    const acts = card.querySelector(".card-actions");
    if (running) acts.appendChild(button("Stop", "danger", (e) => act(e, () => go().StopServer(v.ID))));
    else acts.appendChild(button("Start", "primary", (e) => act(e, () => go().StartServer(v.ID))));
    acts.appendChild(button("Console", "", (e) => { e.stopPropagation(); openServer(v.ID); }));
    card.addEventListener("click", () => openServer(v.ID));
    list.appendChild(card);
  });
}

function button(label, cls, onClick) {
  const b = el(`<button class="btn ${cls}">${label}</button>`);
  b.addEventListener("click", onClick);
  return b;
}
async function act(e, fn) {
  e.stopPropagation();
  const b = e.currentTarget; const old = b.textContent;
  b.disabled = true; b.innerHTML = `<span class="spin"></span>`;
  try { await fn(); await refresh(); }
  catch (err) { toast(String(err), true); }
  finally { b.disabled = false; b.textContent = old; }
}
function escapeHtml(s) { return String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c])); }

// --- dialogs (replace native alert/prompt/confirm with in-app modals) ---
function openDialog({ title, message, fields = [], confirmText = "OK", cancelText = "Cancel", danger = false }) {
  return new Promise((resolve) => {
    const back = el(`<div class="modal-backdrop"></div>`);
    const modal = el(`<div class="modal" role="dialog" aria-modal="true"></div>`);
    let html = `<h3>${escapeHtml(title || "")}</h3>`;
    if (message) html += `<p class="dlg-msg">${escapeHtml(message)}</p>`;
    fields.forEach((f, i) =>
      html += `<label>${escapeHtml(f.label || "")}<input data-i="${i}" type="${f.type || "text"}" value="${escapeHtml(f.value || "")}" placeholder="${escapeHtml(f.placeholder || "")}" /></label>`);
    html += `<div class="modal-actions"><button class="btn ghost" data-act="cancel">${escapeHtml(cancelText)}</button>` +
      `<button class="btn ${danger ? "danger" : "primary"}" data-act="ok">${escapeHtml(confirmText)}</button></div>`;
    modal.innerHTML = html;
    back.appendChild(modal);
    document.body.appendChild(back);
    const inputs = [...modal.querySelectorAll("input")];
    if (inputs[0]) { inputs[0].focus(); inputs[0].select(); }
    const collect = () => (fields.length ? inputs.map((x) => x.value) : true);
    const done = (val) => { document.removeEventListener("keydown", onKey); back.remove(); resolve(val); };
    const onKey = (e) => {
      if (e.key === "Escape") done(null);
      else if (e.key === "Enter") { e.preventDefault(); done(collect()); }
    };
    modal.querySelector('[data-act="ok"]').addEventListener("click", () => done(collect()));
    modal.querySelector('[data-act="cancel"]').addEventListener("click", () => done(null));
    back.addEventListener("click", (e) => { if (e.target === back) done(null); });
    document.addEventListener("keydown", onKey);
  });
}
async function confirmDialog(title, message, opts = {}) {
  return (await openDialog({ title, message, confirmText: opts.confirmText || "Confirm", cancelText: "Cancel", danger: opts.danger })) !== null;
}
async function promptDialog(title, { label = "", value = "", placeholder = "", message = "", confirmText = "OK" } = {}) {
  const r = await openDialog({ title, message, fields: [{ label, value, placeholder }], confirmText });
  return r === null ? null : r[0].trim();
}

// --- server detail + console ---
async function openServer(id) {
  state.current = id;
  showView("server");
  const cons = document.getElementById("console");
  cons.innerHTML = "";
  // history
  const hist = (await go().ConsoleHistory(id)) || [];
  hist.forEach(appendLine);
  // live
  if (state.consoleOff) state.consoleOff();
  state.consoleOff = rt().EventsOn("console:" + id, appendLine);
  fmPath = "";
  document.getElementById("crash-banner").hidden = true;
  switchTab("console");
  updateServerView();
  pollMetrics();
}

function updateServerView() {
  const v = state.servers.find((s) => s.ID === state.current);
  if (!v) return;
  document.getElementById("server-title").innerHTML = `<span class="dot ${v.Status.State}"></span> ${escapeHtml(v.Name)}`;
  document.getElementById("server-meta").innerHTML =
    `<div><b>${v.Type}</b> · MC ${v.MCVersion}</div><div><b>${v.MemoryMB}</b> MB</div><div>State: <b>${v.Status.State}</b></div>` +
    (v.Status.PID ? `<div>PID <b>${v.Status.PID}</b></div>` : "");
  const running = v.Status.State === "running" || v.Status.State === "starting";
  const a = document.getElementById("server-actions");
  a.innerHTML = "";
  if (running) {
    a.appendChild(button("Stop", "danger", (e) => act(e, () => go().StopServer(v.ID))));
    a.appendChild(button("Restart", "", (e) => act(e, () => go().RestartServer(v.ID))));
    a.appendChild(button("Kill", "danger", (e) => act(e, () => go().KillServer(v.ID))));
  } else {
    a.appendChild(button("Start", "primary", (e) => act(e, () => go().StartServer(v.ID))));
    a.appendChild(button("Update", "", (e) => act(e, () => go().UpdateServer(v.ID))));
    a.appendChild(button("Export", "", (e) => act(e, () => go().ExportServer(v.ID))));
    a.appendChild(button("Delete", "danger", (e) => act(e, async () => {
      if (await confirmDialog("Delete server", "Delete this server and all its files? This cannot be undone.", { danger: true })) { await go().DeleteServer(v.ID); backToDashboard(); }
    })));
  }
  a.appendChild(button("Rename", "", async () => {
    const n = await promptDialog("Rename server", { label: "Server name", value: v.Name });
    if (n && n !== v.Name) { await go().RenameServer(v.ID, n).catch((x) => toast(String(x), true)); await refresh(); updateServerView(); }
  }));
  a.appendChild(button("Duplicate", "", (e) => act(e, async () => {
    const n = await promptDialog("Duplicate server", { label: "New instance name", value: v.Name + " copy", confirmText: "Duplicate" });
    if (n) { await go().DuplicateServer(v.ID, n); await refresh(); toast("Duplicated as “" + n + "”"); }
  })));
  document.getElementById("cmd-input").disabled = !running;
  renderShare(v);
}

// --- Playit share panel ---
async function renderShare(v) {
  const box = document.getElementById("share");
  const status = await go().PlayitStatus();
  const addr = await go().PlayitAddress(v.ID);
  box.innerHTML = `<div class="share-title">🌐 Share Online</div>`;
  const spacer = el(`<div class="spacer"></div>`);
  box.appendChild(spacer);

  if (!status.installed || !status.authed) {
    box.appendChild(el(`<span class="muted">Connect a free playit.gg account to share this server over the internet — no port forwarding.</span>`));
    const b = button("Connect playit.gg", "primary", async (e) => {
      const btn = e.currentTarget; btn.disabled = true; btn.innerHTML = `<span class="spin"></span> Opening…`;
      try {
        const url = await go().PlayitConnect();
        await go().OpenURL(url);
        btn.innerHTML = `<span class="spin"></span> Waiting for approval…`;
        toast("Approve Minego in the browser tab that opened");
      } catch (err) { toast(String(err), true); btn.disabled = false; btn.textContent = "Connect playit.gg"; }
    });
    box.appendChild(b);
    return;
  }

  if (addr) {
    box.appendChild(el(`<span class="addr" title="Click to copy">${addr}</span>`));
    box.querySelector(".addr").addEventListener("click", () => { navigator.clipboard.writeText(addr); toast("Address copied"); });
    box.appendChild(el(`<span class="muted">${status.running ? "● tunnel online" : "○ agent stopped"}</span>`));
  } else {
    box.appendChild(el(`<span class="muted">Account connected. Create a public address for this server.</span>`));
    box.appendChild(button("Enable Sharing", "primary", (e) => act(e, async () => {
      try {
        const a = await go().PlayitEnable(v.ID);
        toast("Public address: " + a);
      } catch (err) {
        await renderShare(v); // secret may have been cleared → offer Connect again
        throw err;
      }
    })));
  }
}

function appendLine(line) {
  const cons = document.getElementById("console");
  const atBottom = cons.scrollHeight - cons.scrollTop - cons.clientHeight < 40;
  const d = document.createElement("div");
  d.className = "line " + (line.Stream || "out");
  d.textContent = line.Text;
  cons.appendChild(d);
  if (atBottom) cons.scrollTop = cons.scrollHeight;
}

// --- tabs ---
let fmPath = "";
function switchTab(name) {
  document.querySelectorAll(".tab").forEach((t) => t.classList.toggle("active", t.dataset.tab === name));
  document.querySelectorAll(".tab-panel").forEach((p) => p.classList.toggle("active", p.id === "tab-" + name));
  if (name === "files") loadFiles(fmPath);
  if (name === "props") loadProps();
  if (name === "worlds") loadWorlds();
  if (name === "backups") loadBackups();
  if (name === "tasks") loadTasks();
  if (name === "players") loadPlayers();
}

// --- file manager ---
async function loadFiles(rel) {
  fmPath = rel || "";
  document.getElementById("fm-editor").hidden = true;
  const crumb = document.getElementById("fm-crumb");
  const parts = fmPath ? fmPath.split("/") : [];
  crumb.innerHTML = `<a data-p="">/</a>` + parts.map((p, i) => ` ${p} <a data-p="${parts.slice(0, i + 1).join("/")}"></a>`).join("");
  crumb.querySelectorAll("a").forEach((a) => a.addEventListener("click", () => loadFiles(a.dataset.p)));
  // segment click: rebuild as clickable path
  crumb.innerHTML = `<a data-p="">📁 /</a>` + parts.map((p, i) => `<span> › </span><a data-p="${escapeHtml(parts.slice(0, i + 1).join("/"))}">${escapeHtml(p)}</a>`).join("");
  crumb.querySelectorAll("a").forEach((a) => a.addEventListener("click", () => loadFiles(a.dataset.p)));

  const list = document.getElementById("fm-list");
  try {
    const entries = (await go().ListFiles(state.current, fmPath)) || [];
    list.innerHTML = "";
    if (fmPath) {
      const up = el(`<div class="fm-row"><span>⬆</span><span class="name">..</span></div>`);
      up.addEventListener("click", () => loadFiles(fmPath.split("/").slice(0, -1).join("/")));
      list.appendChild(up);
    }
    if (!entries.length && !fmPath) list.appendChild(el(`<div class="fm-row"><span class="name">empty</span></div>`));
    entries.forEach((e) => {
      const row = el(`<div class="fm-row"><span>${e.isDir ? "📁" : "📄"}</span><span class="name">${escapeHtml(e.name)}</span><span class="size">${e.isDir ? "" : fmtSize(e.size)}</span><span class="row-actions"></span></div>`);
      const acts = row.querySelector(".row-actions");
      const ren = el(`<button title="Rename">✎</button>`); ren.addEventListener("click", async (ev) => { ev.stopPropagation(); const n = await promptDialog("Rename", { label: "New name", value: e.name }); if (n) { await go().RenamePath(state.current, e.path, n).catch((x) => toast(String(x), true)); loadFiles(fmPath); } });
      const del = el(`<button title="Delete">🗑</button>`); del.addEventListener("click", async (ev) => { ev.stopPropagation(); if (await confirmDialog("Delete", "Delete “" + e.name + "”?", { danger: true })) { await go().DeletePath(state.current, e.path).catch((x) => toast(String(x), true)); loadFiles(fmPath); } });
      const dl = el(`<button title="Download">⬇</button>`); dl.addEventListener("click", (ev) => { ev.stopPropagation(); if (!e.isDir) go().DownloadFile(state.current, e.path).catch((x) => toast(String(x), true)); });
      acts.append(ren, del); if (!e.isDir) acts.appendChild(dl);
      row.addEventListener("click", () => { if (e.isDir) loadFiles(e.path); else openEditor(e.path); });
      list.appendChild(row);
    });
  } catch (err) { toast(String(err), true); }
}
function fmtSize(b) { if (b < 1024) return b + " B"; if (b < 1048576) return (b / 1024).toFixed(1) + " KB"; return (b / 1048576).toFixed(1) + " MB"; }

async function openEditor(rel) {
  try {
    const content = await go().ReadFile(state.current, rel);
    document.getElementById("fm-editor").hidden = false;
    document.getElementById("fm-editing").textContent = rel;
    document.getElementById("fm-text").value = content;
    document.getElementById("fm-editor").dataset.rel = rel;
    document.getElementById("fm-text").focus();
  } catch (err) { toast(String(err), true); }
}

// --- properties ---
async function loadProps() {
  const form = document.getElementById("props-form");
  form.innerHTML = "";
  const props = (await go().GetProperties(state.current)) || [];
  if (!props.length) { form.innerHTML = `<p class="muted">No server.properties yet — start the server once to generate it.</p>`; return; }
  props.forEach((p) => {
    const wrap = el(`<div class="prop"><label>${escapeHtml(p.key)}</label></div>`);
    let input;
    if (p.value === "true" || p.value === "false") {
      input = el(`<select><option value="true">true</option><option value="false">false</option></select>`);
      input.value = p.value;
    } else {
      input = el(`<input type="text" />`);
      input.value = p.value;
    }
    input.dataset.key = p.key;
    wrap.appendChild(input);
    form.appendChild(wrap);
  });
}
async function saveProps() {
  const props = [...document.querySelectorAll("#props-form [data-key]")].map((i) => ({ key: i.dataset.key, value: i.value }));
  try { await go().SetProperties(state.current, props); toast("Properties saved"); }
  catch (err) { toast(String(err), true); }
}

// --- content browser ---
async function searchContent() {
  const list = document.getElementById("content-list");
  const q = document.getElementById("content-q").value.trim();
  const type = document.getElementById("content-type").value;
  list.innerHTML = `<div class="empty"><span class="spin"></span> Searching…</div>`;
  try {
    const items = (await go().SearchContent(state.current, q, type)) || [];
    list.innerHTML = "";
    if (!items.length) { list.appendChild(el(`<div class="empty">No results. Try a different term or check compatibility with this server's loader/version.</div>`)); return; }
    items.forEach((it) => {
      const card = el(`
        <div class="content-card">
          <img src="${it.iconURL || ""}" onerror="this.style.visibility='hidden'" />
          <div class="info">
            <div class="ctitle">${escapeHtml(it.title)} <span class="cprov">${it.provider}</span></div>
            <div class="cdesc">${escapeHtml(it.description || "")}</div>
            <div class="cmeta">by ${escapeHtml(it.author || "?")} · ${fmtDownloads(it.downloads)} downloads</div>
          </div>
        </div>`);
      card.appendChild(button("Install", "primary", (e) => act(e, async () => {
        const files = await go().InstallContent(state.current, it.provider, it.id, type);
        toast("Installed: " + (files || []).join(", "));
      })));
      list.appendChild(card);
    });
  } catch (err) { list.innerHTML = ""; toast(String(err), true); }
}
function fmtDownloads(n) { if (n >= 1e6) return (n / 1e6).toFixed(1) + "M"; if (n >= 1e3) return (n / 1e3).toFixed(1) + "k"; return String(n); }

// --- worlds ---
async function loadWorlds() {
  const list = document.getElementById("world-list");
  list.innerHTML = "";
  const worlds = (await go().ListWorlds(state.current)) || [];
  if (!worlds.length) { list.appendChild(el(`<div class="empty">No worlds yet. Start the server to generate one, or import a .zip.</div>`)); return; }
  worlds.forEach((w) => {
    const card = el(`<div class="world-card"><span class="wname">🌍 ${escapeHtml(w)}</span></div>`);
    card.appendChild(button("Export", "", (e) => act(e, () => go().ExportWorld(state.current, w))));
    card.appendChild(button("Duplicate", "", (e) => act(e, async () => { const n = await promptDialog("Duplicate world", { label: "New world name", value: w + "-copy", confirmText: "Duplicate" }); if (n) await go().DuplicateWorld(state.current, w, n); await loadWorlds(); })));
    card.appendChild(button("Reset", "", (e) => act(e, async () => { if (await confirmDialog("Reset world", "Reset “" + w + "”? It regenerates on next start.", { danger: true })) { await go().ResetWorld(state.current, w); await loadWorlds(); } })));
    card.appendChild(button("Delete", "danger", (e) => act(e, async () => { if (await confirmDialog("Delete world", "Delete “" + w + "”? This cannot be undone.", { danger: true })) { await go().DeleteWorld(state.current, w); await loadWorlds(); } })));
    list.appendChild(card);
  });
}

// --- global browse ---
async function browseSearch() {
  const list = document.getElementById("browse-list");
  const q = document.getElementById("br-q").value.trim();
  const type = document.getElementById("br-type").value;
  const loader = document.getElementById("br-loader").value;
  const mc = document.getElementById("br-mc").value.trim();
  // Empty query → show popular (relevance needs a query term to be meaningful).
  const sort = q ? document.getElementById("br-sort").value : "downloads";
  list.innerHTML = `<div class="empty"><span class="spin"></span> Searching…</div>`;
  try {
    const items = (await go().BrowseContent(q, type, loader, mc, sort)) || [];
    list.innerHTML = "";
    if (!items.length) { list.appendChild(el(`<div class="empty">No results. Adjust the filters and try again.</div>`)); return; }
    items.forEach((it) => list.appendChild(contentCard(it, type, mc)));
  } catch (err) { list.innerHTML = ""; toast(String(err), true); }
}

// Fallback: fetch a CurseForge project by ID (for keys blocked from search).
async function cfLookup() {
  const input = document.getElementById("cf-id").value.trim();
  if (!input) return;
  const list = document.getElementById("browse-list");
  const mc = document.getElementById("br-mc").value.trim();
  list.innerHTML = `<div class="empty"><span class="spin"></span> Fetching from CurseForge…</div>`;
  try {
    const it = await go().LookupCurseForge(input);
    list.innerHTML = "";
    list.appendChild(contentCard(it, it.type, mc));
  } catch (err) { list.innerHTML = ""; toast(String(err), true); }
}

function contentCard(it, type, mc) {
  const card = el(`
    <div class="content-card">
      <img src="${it.iconURL || ""}" onerror="this.style.visibility='hidden'" />
      <div class="info">
        <div class="ctitle">${escapeHtml(it.title)} <span class="cprov">${it.provider}</span></div>
        <div class="cdesc">${escapeHtml(it.description || "")}</div>
        <div class="cmeta">by ${escapeHtml(it.author || "?")} · ${fmtDownloads(it.downloads)} downloads</div>
      </div>`);
  card.appendChild(button("Install", "primary", (e) => onInstallClick(e, it, type, mc)));
  return card;
}

async function onInstallClick(e, item, type, mc) {
  const btn = e.currentTarget; // capture now: after an await, e.currentTarget is null
  if (type === "modpack") {
    const name = await promptDialog("Install modpack", { label: "New instance name", value: item.title, confirmText: "Install" });
    if (!name) return;
    btn.disabled = true; btn.innerHTML = `<span class="spin"></span> Installing…`;
    try { await go().InstallModpack(item.provider, item.id, mc, name); toast("Modpack installed as “" + name + "”"); await refresh(); }
    catch (err) { toast(String(err), true); }
    finally { btn.disabled = false; btn.textContent = "Install"; }
    return;
  }
  openPicker(item, type);
}


async function openPicker(item, type) {
  const servers = (await go().ListServers()) || [];
  const body = document.getElementById("picker-body");
  document.getElementById("picker-title").textContent = "Install “" + item.title + "” into…";
  body.innerHTML = "";
  if (!servers.length) { body.appendChild(el(`<p class="muted">No servers yet — create one first, then install content into it.</p>`)); }
  servers.forEach((v) => {
    const row = el(`<div class="picker-item"><span>${escapeHtml(v.Name)}</span><span class="tag">${v.Type}</span><span class="tag">MC ${v.MCVersion}</span></div>`);
    row.addEventListener("click", async () => {
      closePicker();
      toast("Installing " + item.title + " into " + v.Name + "…");
      try { const files = await go().InstallContent(v.ID, item.provider, item.id, type); toast("Installed into " + v.Name + ": " + (files || []).join(", ")); }
      catch (err) { toast(String(err), true); }
    });
    body.appendChild(row);
  });
  document.getElementById("picker").hidden = false;
}
function closePicker() { document.getElementById("picker").hidden = true; }

// --- players ---
async function loadPlayers() {
  const list = document.getElementById("player-list");
  list.innerHTML = "";
  const [online, wl, ops] = await Promise.all([
    go().OnlinePlayers(state.current), go().GetWhitelist(state.current), go().GetOps(state.current),
  ]);
  if (!(online || []).length) list.appendChild(el(`<div class="empty">No players online.</div>`));
  (online || []).forEach((p) => {
    const card = el(`<div class="world-card"><span class="wname">🧍 ${escapeHtml(p)}</span></div>`);
    card.appendChild(button("❤ Heal", "", (e) => act(e, () => go().HealPlayer(state.current, p))));
    card.appendChild(button("🍖 Feed", "", (e) => act(e, () => go().FeedPlayer(state.current, p))));
    card.appendChild(button("🥵 Starve", "", (e) => act(e, () => go().StarvePlayer(state.current, p))));
    card.appendChild(button("✈ Teleport", "", async () => {
      const r = await openDialog({ title: "Teleport " + p, message: "Use a number, or ~ / ^ for relative.", fields: [{ label: "X", value: "~" }, { label: "Y", value: "~" }, { label: "Z", value: "~" }], confirmText: "Teleport" });
      if (r) go().TeleportPlayer(state.current, p, r[0], r[1], r[2]).catch((x) => toast(String(x), true));
    }));
    card.appendChild(button("Op", "", (e) => act(e, () => go().OpPlayer(state.current, p))));
    card.appendChild(button("Kick", "", (e) => act(e, () => go().KickPlayer(state.current, p))));
    card.appendChild(button("Kill", "danger", (e) => act(e, () => go().KillPlayer(state.current, p))));
    card.appendChild(button("Ban", "danger", (e) => act(e, () => go().BanPlayer(state.current, p))));
    list.appendChild(card);
  });
  renderChips("whitelist-chips", wl || [], (n) => go().WhitelistRemove(state.current, n));
  renderChips("ops-chips", ops || [], (n) => go().DeopPlayer(state.current, n));
}
function renderChips(elId, names, onRemove) {
  const box = document.getElementById(elId);
  box.innerHTML = "";
  if (!names.length) { box.appendChild(el(`<span class="muted">none</span>`)); return; }
  names.forEach((n) => {
    const chip = el(`<span class="chip">${escapeHtml(n)}</span>`);
    const x = el(`<button title="Remove">✕</button>`);
    x.addEventListener("click", async () => { await onRemove(n).catch((e) => toast(String(e), true)); setTimeout(loadPlayers, 400); });
    chip.appendChild(x); box.appendChild(chip);
  });
}

// --- settings ---
async function loadSettings() {
  const s = (await go().GetSettings()) || {};
  document.getElementById("set-ram").value = s.default_ram || "2048";
  document.getElementById("set-cfkey").value = s.curseforge_key || "";
  document.getElementById("set-theme").value = s.theme || "dark";
  const sys = await go().SystemInfo();
  document.getElementById("set-datadir").value = sys.dataDir;
}
async function saveSettings() {
  const ram = document.getElementById("set-ram").value;
  const cf = document.getElementById("set-cfkey").value.trim();
  const theme = document.getElementById("set-theme").value;
  try {
    await go().SetSetting("default_ram", ram);
    await go().SetSetting("curseforge_key", cf);
    await go().SetSetting("theme", theme);
    applyTheme(theme);
    toast("Settings saved");
  } catch (e) { toast(String(e), true); }
}
function applyTheme(theme) { document.body.classList.toggle("light", theme === "light"); }

// --- tasks / scheduler ---
async function loadTasks() {
  const list = document.getElementById("task-list");
  list.innerHTML = "";
  const tasks = (await go().ListSchedules(state.current)) || [];
  if (!tasks.length) { list.appendChild(el(`<div class="empty">No scheduled tasks.</div>`)); return; }
  tasks.forEach((t) => {
    const label = t.action + (t.action === "command" ? " (" + t.command + ")" : "");
    const card = el(`<div class="world-card"><span class="wname">⏰ ${escapeHtml(label)}</span><span class="muted">${escapeHtml(t.cron)}</span></div>`);
    card.appendChild(button("Delete", "danger", (e) => act(e, async () => { await go().DeleteSchedule(t.id); await loadTasks(); })));
    list.appendChild(card);
  });
}
async function addTask(e) {
  e.preventDefault();
  const action = document.getElementById("task-action").value;
  const cron = document.getElementById("task-cron").value.trim();
  const command = document.getElementById("task-cmd").value.trim();
  if (!cron) return;
  try {
    await go().AddSchedule({ serverID: state.current, cron, action, command, enabled: true });
    toast("Task added");
    await loadTasks();
  } catch (err) { toast(String(err), true); }
}

// --- backups ---
async function loadBackups() {
  const list = document.getElementById("backup-list");
  list.innerHTML = "";
  const backups = (await go().ListBackups(state.current)) || [];
  if (!backups.length) { list.appendChild(el(`<div class="empty">No backups yet.</div>`)); return; }
  backups.forEach((b) => {
    const card = el(`<div class="world-card"><span class="wname">💾 ${escapeHtml(b.name)}</span><span class="muted">${fmtSize(b.size)}</span></div>`);
    card.appendChild(button("Restore", "", (e) => act(e, async () => { if (await confirmDialog("Restore backup", "Restore “" + b.name + "”? This overwrites current files and stops the server.", { danger: true })) { await go().RestoreBackup(state.current, b.name); toast("Restored"); } })));
    card.appendChild(button("Delete", "danger", (e) => act(e, async () => { if (await confirmDialog("Delete backup", "Delete this backup?", { danger: true })) { await go().DeleteBackup(state.current, b.name); await loadBackups(); } })));
    list.appendChild(card);
  });
}

// --- metrics ---
async function pollMetrics() {
  if (!state.current) return;
  const strip = document.getElementById("metrics-strip");
  try {
    const m = await go().ServerMetrics(state.current);
    if (m.state !== "running") { strip.innerHTML = ""; return; }
    strip.innerHTML =
      metric(m.cpuPercent.toFixed(0) + "%", "CPU") +
      metric(m.ramMB + " MB", "RAM") +
      metric(m.threads, "Threads") +
      metric(fmtUptime(m.uptimeSec), "Uptime") +
      `<canvas id="spark-cpu" width="180" height="44" title="CPU % history"></canvas>`;
    const hist = (await go().MetricsHistory(state.current)) || [];
    drawSpark("spark-cpu", hist.map((h) => h.cpuPercent), 100);
  } catch { strip.innerHTML = ""; }
}
function drawSpark(id, data, max) {
  const c = document.getElementById(id);
  if (!c || !data.length) return;
  const ctx = c.getContext("2d"), w = c.width, h = c.height, pad = 3;
  ctx.clearRect(0, 0, w, h);
  const peak = Math.max(max || 1, ...data);
  const step = w / Math.max(data.length - 1, 1);
  ctx.beginPath();
  data.forEach((v, i) => {
    const x = i * step, y = h - pad - (v / peak) * (h - 2 * pad);
    i ? ctx.lineTo(x, y) : ctx.moveTo(x, y);
  });
  ctx.strokeStyle = "#5b8cff"; ctx.lineWidth = 1.5; ctx.stroke();
  ctx.lineTo(w, h); ctx.lineTo(0, h); ctx.closePath();
  ctx.fillStyle = "rgba(91,140,255,0.12)"; ctx.fill();
}
const metric = (v, l) => `<div class="metric"><span class="m-val">${v}</span><span class="m-lbl">${l}</span></div>`;
function fmtUptime(s) { const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60); return h ? `${h}h ${m}m` : `${m}m`; }

function backToDashboard() {
  if (state.consoleOff) { state.consoleOff(); state.consoleOff = null; }
  state.current = null;
  showView("dashboard");
  refresh();
}

// --- create wizard ---
async function openWizard() {
  const w = document.getElementById("wizard");
  w.hidden = false;
  document.getElementById("w-status").textContent = "";
  const sel = document.getElementById("w-version");
  if (!sel.options.length) {
    sel.innerHTML = `<option>Loading…</option>`;
    try {
      const versions = (await go().ListVersions()) || [];
      const releases = versions.filter((v) => v.Type === "release");
      sel.innerHTML = releases.map((v) => `<option value="${v.ID}">${v.ID}</option>`).join("");
    } catch (e) { sel.innerHTML = `<option>error loading</option>`; toast(String(e), true); }
  }
}

async function doCreate() {
  const req = {
    name: document.getElementById("w-name").value.trim() || "My Server",
    type: document.getElementById("w-type").value,
    mcVersion: document.getElementById("w-version").value,
    memoryMB: parseInt(document.getElementById("w-ram").value, 10) || 2048,
  };
  const status = document.getElementById("w-status");
  const btn = document.getElementById("w-create");
  btn.disabled = true;
  status.innerHTML = `<span class="spin"></span> Installing… downloading Java + server software. This can take a few minutes.`;
  try {
    await go().CreateServer(req);
    document.getElementById("wizard").hidden = true;
    toast("Server created");
    await refresh();
    await loadSysInfo();
  } catch (e) {
    status.textContent = "Failed: " + e;
  } finally {
    btn.disabled = false;
  }
}

// --- download status bar ---
const dlRows = {};
function dlBytes(b) { return b >= 1048576 ? (b / 1048576).toFixed(1) + " MB" : Math.max(0, Math.round(b / 1024)) + " KB"; }
function renderDownloads(list) {
  list = list || [];
  const box = document.getElementById("downloads");
  const listEl = document.getElementById("dl-list");
  if (!list.length) { box.hidden = true; listEl.innerHTML = ""; for (const k in dlRows) delete dlRows[k]; return; }
  box.hidden = false;
  const active = list.filter((j) => j.state === "active").length;
  document.getElementById("dl-title").textContent = active ? `Downloading ${active} item${active > 1 ? "s" : ""}…` : "Downloads";
  box.querySelector(".dl-head .spin").style.visibility = active ? "visible" : "hidden";
  const seen = {};
  list.forEach((j) => {
    seen[j.id] = true;
    let row = dlRows[j.id];
    if (!row) {
      row = el(`<div class="dl-row"><div class="dl-name"><span class="dl-ico"></span><span class="dl-label"></span></div><div class="dl-track"><div class="dl-fill"></div></div><div class="dl-pct"></div></div>`);
      row.querySelector(".dl-label").textContent = j.label;
      dlRows[j.id] = row; listEl.appendChild(row);
    }
    row.className = "dl-row " + j.state;
    const fill = row.querySelector(".dl-fill"), pct = row.querySelector(".dl-pct");
    if (j.state === "error") { pct.textContent = "Failed"; fill.classList.remove("indet"); }
    else if (j.state === "done") { pct.textContent = "Done"; fill.classList.remove("indet"); }
    else if (j.total > 0) { fill.classList.remove("indet"); fill.style.width = Math.min(100, Math.round((j.done / j.total) * 100)) + "%"; pct.textContent = dlBytes(j.done) + " / " + dlBytes(j.total); }
    else { fill.classList.add("indet"); pct.textContent = dlBytes(j.done); }
  });
  for (const id in dlRows) { if (!seen[id]) { dlRows[id].remove(); delete dlRows[id]; } }
}

// --- wiring ---
function boot() {
  document.getElementById("btn-create").addEventListener("click", openWizard);
  document.getElementById("btn-import").addEventListener("click", async () => {
    try { const s = await go().ImportServer(); if (s && s.ID) { toast("Imported " + s.Name); await refresh(); } }
    catch (e) { toast(String(e), true); }
  });
  // sidebar nav
  document.querySelectorAll(".nav-item").forEach((n) => n.addEventListener("click", () => {
    document.querySelectorAll(".nav-item").forEach((x) => x.classList.remove("active"));
    n.classList.add("active");
    const view = n.dataset.view;
    showView(view);
    if (view === "settings") loadSettings();
    else if (view === "dashboard") refresh();
    else if (view === "browse" && !document.getElementById("browse-list").hasChildNodes()) browseSearch();
  }));
  document.getElementById("browse-form").addEventListener("submit", (e) => { e.preventDefault(); browseSearch(); });
  document.getElementById("cf-form").addEventListener("submit", (e) => { e.preventDefault(); cfLookup(); });
  document.getElementById("picker-cancel").addEventListener("click", closePicker);
  document.getElementById("set-save").addEventListener("click", saveSettings);
  document.getElementById("player-whitelist").addEventListener("click", async () => { const n = document.getElementById("player-add").value.trim(); if (n) { await go().WhitelistAdd(state.current, n).catch((e) => toast(String(e), true)); setTimeout(loadPlayers, 400); } });
  document.getElementById("player-op").addEventListener("click", async () => { const n = document.getElementById("player-add").value.trim(); if (n) { await go().OpPlayer(state.current, n).catch((e) => toast(String(e), true)); setTimeout(loadPlayers, 400); } });
  document.getElementById("w-cancel").addEventListener("click", () => (document.getElementById("wizard").hidden = true));
  document.getElementById("w-create").addEventListener("click", doCreate);
  document.getElementById("btn-back").addEventListener("click", backToDashboard);

  // tabs
  document.querySelectorAll(".tab").forEach((t) => t.addEventListener("click", () => switchTab(t.dataset.tab)));
  // file manager toolbar
  document.getElementById("fm-refresh").addEventListener("click", () => loadFiles(fmPath));
  document.getElementById("fm-newfile").addEventListener("click", async () => { const n = await promptDialog("New file", { label: "File name", placeholder: "config.yml", confirmText: "Create" }); if (n) { await go().CreateFile(state.current, (fmPath ? fmPath + "/" : "") + n).catch((x) => toast(String(x), true)); loadFiles(fmPath); } });
  document.getElementById("fm-newfolder").addEventListener("click", async () => { const n = await promptDialog("New folder", { label: "Folder name", placeholder: "config", confirmText: "Create" }); if (n) { await go().CreateFolder(state.current, (fmPath ? fmPath + "/" : "") + n).catch((x) => toast(String(x), true)); loadFiles(fmPath); } });
  document.getElementById("fm-upload").addEventListener("click", async () => { try { const p = await go().UploadFile(state.current, fmPath); if (p) { toast("Uploaded"); loadFiles(fmPath); } } catch (x) { toast(String(x), true); } });
  document.getElementById("fm-save").addEventListener("click", async () => { const rel = document.getElementById("fm-editor").dataset.rel; try { await go().SaveFile(state.current, rel, document.getElementById("fm-text").value); toast("Saved"); } catch (x) { toast(String(x), true); } });
  document.getElementById("fm-close").addEventListener("click", () => (document.getElementById("fm-editor").hidden = true));
  // properties + worlds
  document.getElementById("props-save").addEventListener("click", saveProps);
  document.getElementById("world-import").addEventListener("click", async () => { try { await go().ImportWorld(state.current); toast("World imported"); loadWorlds(); } catch (x) { toast(String(x), true); } });
  document.getElementById("content-form").addEventListener("submit", (e) => { e.preventDefault(); searchContent(); });
  document.getElementById("backup-create").addEventListener("click", (e) => act(e, async () => { await go().CreateBackup(state.current); await loadBackups(); toast("Backup created"); }));
  document.getElementById("task-form").addEventListener("submit", addTask);
  document.getElementById("task-action").addEventListener("change", (e) => { document.getElementById("task-cmd").hidden = e.target.value !== "command"; });

  rt().EventsOn("server:crashed", (data) => {
    const banner = document.getElementById("crash-banner");
    if (state.current === data.id && data.diagnosis && data.diagnosis.length) {
      const d = data.diagnosis[0];
      banner.innerHTML = `<h4>⚠ Server crashed: ${escapeHtml(d.cause)}</h4><div class="fix">${escapeHtml(d.suggestion)}</div>`;
      banner.hidden = false;
    }
    toast("A server crashed — check the details", true);
  });
  document.getElementById("cmd-form").addEventListener("submit", (e) => {
    e.preventDefault();
    const input = document.getElementById("cmd-input");
    const cmd = input.value.trim();
    if (!cmd || !state.current) return;
    go().SendCommand(state.current, cmd).catch((err) => toast(String(err), true));
    input.value = "";
  });

  // console tools: filter / copy / download / clear
  document.getElementById("console-search").addEventListener("input", (e) => {
    const q = e.target.value.toLowerCase();
    document.querySelectorAll("#console .line").forEach((l) => {
      l.style.display = !q || l.textContent.toLowerCase().includes(q) ? "" : "none";
    });
  });
  document.getElementById("console-copy").addEventListener("click", () => {
    navigator.clipboard.writeText(document.getElementById("console").textContent).then(() => toast("Console copied"));
  });
  document.getElementById("console-download").addEventListener("click", () => {
    const blob = new Blob([document.getElementById("console").innerText], { type: "text/plain" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "console-" + (state.current || "log") + ".txt";
    a.click();
    URL.revokeObjectURL(a.href);
  });
  document.getElementById("console-clear").addEventListener("click", () => {
    document.getElementById("console").innerHTML = "";
  });

  rt().EventsOn("playit:authed", () => {
    toast("playit.gg connected");
    const v = state.servers.find((s) => s.ID === state.current);
    if (v) renderShare(v);
  });
  rt().EventsOn("playit:error", (msg) => toast("playit.gg: " + msg, true));
  rt().EventsOn("downloads", renderDownloads);
  rt().EventsOn("provider:error", (m) => toast(m, true));
  document.getElementById("dl-toggle").addEventListener("click", () => {
    const box = document.getElementById("downloads");
    box.classList.toggle("collapsed");
    document.getElementById("dl-toggle").textContent = box.classList.contains("collapsed") ? "▴" : "▾";
  });

  go().GetSettings().then((s) => {
    if (!s) return;
    applyTheme(s.theme || "dark");
    if (s.default_ram) document.getElementById("w-ram").value = s.default_ram;
  });

  loadSysInfo();
  refresh();
  setInterval(() => { if (!document.getElementById("wizard").hidden) return; refresh(); if (state.current) pollMetrics(); }, 2500);
}

// Wait for the Wails runtime bridge to be ready.
if (window.go && window.runtime) boot();
else window.addEventListener("DOMContentLoaded", () => {
  const wait = setInterval(() => { if (window.go && window.runtime) { clearInterval(wait); boot(); } }, 50);
});
