"use strict";
const $ = (id) => document.getElementById(id);
const icons = {
  overview:
    '<rect x="3" y="3" width="7" height="7" rx="2"/><rect x="14" y="3" width="7" height="7" rx="2"/><rect x="3" y="14" width="7" height="7" rx="2"/><rect x="14" y="14" width="7" height="7" rx="2"/>',
  networks: '<path d="M2 8q10-9 20 0M5 12q7-6 14 0M8 16q4-3 8 0"/><circle cx="12" cy="19" r="1"/>',
  clients:
    '<rect x="2" y="4" width="15" height="12" rx="2"/><path d="M9 16v4m-4 0h8"/><rect x="15" y="10" width="7" height="11" rx="1.5" fill="white"/>',
  control:
    '<circle cx="12" cy="5" r="3"/><rect x="2" y="16" width="7" height="5" rx="1.5"/><rect x="15" y="16" width="7" height="5" rx="1.5"/><path d="M12 8v4M5 16v-4h14v4"/>',
  house: '<path d="M3 10l9-7 9 7v10H3zM10 20v-6h4v6"/>',
  refresh: '<path d="M20 5v5h-5M4 19v-5h5M4 9a8.6 8.6 0 0 1 16 1m0 5a8.6 8.6 0 0 1-16-1"/>',
  lock: '<rect x="5" y="10" width="14" height="11" rx="2"/><path d="M8 10V7a4 4 0 1 1 8 0v3m-4 5v1"/>',
  rx: '<path d="M12 3v17m-7-7 7 7 7-7"/>',
  tx: '<path d="M12 21V4m-7 7 7-7 7 7"/>',
  box: '<path d="M12 2 3 7v10l9 5 9-5V7zM3 7l9 5 9-5m-9 5v10"/>',
  guest:
    '<circle cx="9" cy="8" r="4"/><path d="M2 21v-2a6 6 0 0 1 6-5h2a6 6 0 0 1 6 5v2m3-14v6m-3-3h6"/>',
};
const icon = (name, size = 19) =>
  `<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${icons[name]}</svg>`;
const tile = (name, soft = false) => `<span class="ico ${soft ? "soft" : ""}">${icon(name)}</span>`;
const esc = (s) => String(s ?? "").replace(/[<>"'&]/g, (c) => `&#${c.charCodeAt(0)};`);
const band = (b) => (b === "ng" ? tr("band24") : tr("band5"));
const clock = (t, seconds = false) =>
  new Date(t * 1000).toLocaleTimeString(locales[lang], {
    hour: "2-digit",
    hourCycle: "h23",
    minute: "2-digit",
    ...(seconds ? { second: "2-digit" } : {}),
  });
const ago = (s) => {
  if (s < 0) return tr("noHandshake");
  if (s < 60) return tr("seconds", { n: s });
  const result = [];
  if (s >= 86400) result.push(tr("days", { n: Math.floor(s / 86400) }));
  if (s >= 3600) result.push(tr("hours", { n: Math.floor(s / 3600) % 24 }));
  result.push(tr("minutes", { n: Math.floor(s / 60) % 60 }));
  return result.join(" ");
};
const number = (x) =>
  x.toLocaleString(locales[lang], { minimumFractionDigits: 1, maximumFractionDigits: 1 });
const stat = (key, value) => `<div class="stat"><span>${key}</span><span>${esc(value)}</span></div>`;
const badge = (label, kind = "") => `<span class="badge ${kind}">${esc(label)}</span>`;
const pageIds = ["overview", "clients", "networks", "control"];
const phaseName = () => tr(data.Demo ? "demo" : data.Phase);
const routers = {
  "RT-AX88U": { file: "rt-ax88u.png", name: "ASUS RT-AX88U", className: "rt" },
  "TUF-AX5400": { file: "tuf-ax5400.png", name: "ASUS TUF Gaming AX5400", className: "tuf" },
};
let stale = false,
  authError = "",
  loadError = "";
let data = null,
  token = "",
  period = 15,
  clients = [],
  toastTimeout,
  busy = false;
try {
  token = sessionStorage.getItem("link") || "";
} catch {}
translatePage();
$("language").onchange = () => {
  changeLanguage($("language").value);
  $("toast").hidden = true;
  $("autherror").textContent = authError ? tr(authError) : "";
  if (loadError) $("loading").textContent = tr(loadError);
  render();
};
$("refresh").innerHTML = icon("refresh");
$("lock").innerHTML = icon("lock");
function flash(msg) {
  $("toast").hidden = false;
  $("toast").textContent = msg;
  clearTimeout(toastTimeout);
  toastTimeout = setTimeout(() => ($("toast").hidden = true), 3600);
}
function auth() {
  try {
    sessionStorage.removeItem("link");
  } catch {}
  authError = "";
  $("autherror").textContent = "";
  token = "";
  data = null;
  $("app").hidden = $("lock").hidden = $("loading").hidden = true;
  $("mode").textContent = "";
  $("auth").hidden = false;
  $("modal").close();
  $("fields").replaceChildren();
  $("token").value = "";
}
async function request(payload) {
  const opts = { headers: { "X-Merlin-Link": "1", Authorization: "Bearer " + token } };
  if (payload) {
    opts.method = "POST";
    opts.body = JSON.stringify(payload);
    opts.headers["Content-Type"] = "application/json";
  }
  let res;
  try {
    res = await fetch("/api/" + (payload ? "action" : "status"), opts);
  } catch {
    throw Error(tr("disconnected"));
  }
  if (res.status === 401) {
    const invalid = !!token;
    auth();
    authError = invalid ? "badKey" : "";
    throw Error(tr(invalid ? "badKey" : "enterKey"));
  }
  if (res.status === 503) throw Error(tr("agentBusy"));
  const d = await res.json();
  if (!res.ok) throw Error(diagnostic(d.error) || tr("failed"));
  return d;
}
async function refresh() {
  if (busy) return;
  busy = true;
  try {
    data = await request();
    stale = false;
    authError = "";
    loadError = "";
    if (token) {
      try {
        sessionStorage.setItem("link", token);
      } catch {}
      $("token").value = "";
    }
    $("auth").hidden = $("loading").hidden = true;
    $("lock").hidden = data.Demo;
    $("app").hidden = false;
    render();
  } catch (e) {
    if (!$("auth").hidden) {
      if (!authError && token) authError = "failed";
      $("autherror").textContent = authError ? tr(authError) : "";
    } else if (data) {
      stale = true;
      renderConnection();
    } else {
      loadError = e.message === tr("agentBusy") ? "agentBusy" : "disconnected";
      $("loading").textContent = tr(loadError);
    }
  } finally {
    busy = false;
  }
}
$("login").onsubmit = (e) => {
  e.preventDefault();
  token = $("token").value.trim();
  refresh();
};
$("lock").onclick = auth;
$("refresh").onclick = () => refresh();
const current = () => (pageIds.includes(location.hash.slice(1)) ? location.hash.slice(1) : "overview");
function renderConnection() {
  if (stale) {
    $("notice").textContent = tr("stale");
    $("mode").innerHTML = badge(tr("disconnected"), "grey");
    return;
  }
  $("mode").innerHTML = badge(phaseName(), data.Phase === "connected" ? "" : "blue");
  $("notice").textContent = [
    diagnostic(data.Problem),
    ...(data.Device.Warnings || []).map(diagnostic),
    data.Locating ? tr("locating") : "",
  ]
    .filter(Boolean)
    .join(" · ");
}
function render() {
  if (!data) return;
  const d = data.Device,
    page = current();
  clients = (d.Networks || []).flatMap((v) => v.Clients || []);
  $("site").innerHTML =
    `${tile("house")}<div><b>${esc(d.Model || "ASUS")}</b><small>${esc(d.IP)}</small></div>`;
  $("sidefoot").innerHTML =
    `${badge(data.Sampled ? tr("running") : tr("noData"), data.Sampled ? "" : "grey")}<br>Merlin Link · 0.1.0`;
  renderConnection();
  document.querySelector("nav").innerHTML = pageIds
    .map(
      (id) =>
        `<a href="#${id}" title="${tr(id)}" class="${page === id ? "active" : ""}">${icon(id, 20)}<span>${tr(id)}</span>${id === "clients" ? `<span class="count">${clients.length}</span>` : ""}</a>`,
    )
    .join("");
  document.querySelectorAll("main section").forEach((el) => (el.hidden = el.id !== page));
  document.querySelector("h1").textContent = tr(page);
  $("time").textContent = data.Sampled
    ? tr("updated", { time: clock(data.Sampled, true) })
    : tr("noData");
  if (page === "overview") overview(d);
  if (page === "clients") listClients();
  if (page === "networks") networks(d);
  if (page === "control") controller();
}
function overview(d) {
  const model = Object.hasOwn(routers, d.Model) ? routers[d.Model] : null;
  const hardware = $("hardware");
  // Keep the product image mounted across status polls, including language changes.
  if (!hardware.childElementCount || hardware.dataset.model !== d.Model) {
    hardware.dataset.model = d.Model;
    hardware.innerHTML = `<div class="row" id="routerTitle"></div>
      ${model ? `<div class="deviceArt"><img class="${model.className}" src="/${model.file}" alt="${model.name}"></div>` : ""}
      <div class="identity"><b>${model?.name || "ASUS"}</b></div>
      <div id="routerFacts"></div>`;
  }
  $("routerTitle").innerHTML =
    `<h2>${tr("router")}</h2>${badge(data.Sampled ? tr("online") : tr("noData"), data.Sampled ? "" : "grey")}`;
  $("routerFacts").innerHTML =
    stat(tr("ip"), d.IP) + stat(tr("uptime"), ago(d.Uptime)) + stat(tr("firmware"), d.Firmware);
  const memory = d.Total ? Math.round((d.Used / d.Total) * 100) : 0;
  $("health").innerHTML =
    `<h2>${tr("system")}</h2>${stat(tr("cpu"), d.CPU + " %")}<div class="meter"><i style="width:${d.CPU}%"></i></div>${stat(tr("memory"), memory + " %")}<div class="meter teal"><i style="width:${memory}%"></i></div><div class="divider">${stat(tr("wifiClients"), clients.length)}${(d.VPN || []).map((t) => stat("WireGuard · " + esc(t.Name), t.Age < 0 ? tr("noHandshake") : tr("elapsed", { time: ago(t.Age) }))).join("") || stat("WireGuard", tr("noData"))}</div>`;
  $("wifi").innerHTML =
    `<div class="row"><h2>${tr("networks")}</h2><a href="#networks">${tr("manage")} →</a></div>
 <div class="scroll"><table><thead><tr><th>${tr("name")}</th><th>${tr("band")}</th><th>${tr("channel")}</th><th>${tr("clients")}</th></tr></thead><tbody>${(d.Networks || []).map((v) => `<tr><td><span class="netname">${tile("networks", v.Band === "na")}${esc(v.SSID) || "—"}</span></td><td>${band(v.Band)}</td><td>${d.Radios.find((r) => r.Band === v.Band)?.Channel || "—"}</td><td>${v.Up ? (v.Clients || []).length : tr("off")}</td></tr>`).join("")}</tbody></table></div>${d.Networks?.length ? "" : `<p>${tr("noNetworks")}</p>`}`;
  chart();
}
function chart() {
  if (!data || current() !== "overview") return;
  const last = data.History?.at(-1);
  $("rates").innerHTML = [
    ["rx", tr("receive"), last?.RX],
    ["tx", tr("transmit"), last?.TX],
  ]
    .map(
      ([c, label, v]) =>
        `<div><span class="label"><span class="${c}">${icon(c, 16)}</span>${label}</span><div class="value">${v == null ? "—" : number(v)}<small>${tr("mbps")}</small></div></div>`,
    )
    .join("");
  const svg = $("chart"),
    w = svg.clientWidth,
    h = svg.clientHeight;
  const top = 12,
    bottom = h - 23,
    left = 34,
    right = w - 24;
  if (!last || w < 100 || data.History.length < 2) {
    svg.innerHTML = `<text x="50%" y="50%" text-anchor="middle" fill="#72819a">${tr("collecting")}</text>`;
    return;
  }
  const span = Math.min(period * 60, Math.max(30, last.T - data.History[0].T)),
    start = last.T - span,
    points = data.History.filter((p) => p.T >= start);
  const peak = Math.max(1, ...points.flatMap((p) => [p.RX, p.TX]));
  const factor = 10 ** Math.floor(Math.log10(peak));
  const max = [1, 1.2, 1.6, 2, 2.4, 3.2, 4, 5, 6, 8, 10].find((v) => v * factor >= peak) * factor;
  const x = (t) => left + ((t - start) / (last.T - start)) * (right - left),
    y = (v) => bottom - (v / max) * (bottom - top);
  let str = "",
    ticks = w > 470 ? 5 : 3;
  for (let i = 0; i < 5; i++) {
    const n = (i * max) / 4;
    str += `<path d="M${left},${y(n)}H${right}" stroke="#e8eef5" stroke-dasharray="${i ? "4 4" : "none"}"/><text x="${left - 8}" y="${y(n) + 4}" text-anchor="end">${n.toLocaleString(locales[lang], { maximumFractionDigits: 2 })}</text>`;
  }
  for (let i = 0; i <= ticks; i++) {
    const t = start + (span * i) / ticks;
    str += `<text x="${x(t)}" y="${h - 2}" text-anchor="middle">${clock(t, span < 300)}</text>`;
  }
  for (const [key, color] of [
    ["RX", "#1674fa"],
    ["TX", "#0bb89f"],
  ]) {
    const path = points
      .map((p, i) => (i ? "L" : "M") + x(p.T).toFixed(2) + "," + y(p[key]).toFixed(2))
      .join("");
    str += `<defs><linearGradient id="${key}" x1="0" x2="0" y1="0" y2="1"><stop stop-color="${color}" stop-opacity=".19"/><stop offset="1" stop-color="${color}" stop-opacity=".01"/></linearGradient></defs>
  <path d="${path}V${bottom}H${x(points[0].T)}Z" fill="url(#${key})"/><path d="${path}" fill="none" stroke="${color}" stroke-width="2.2" stroke-linejoin="round"/><circle cx="${right}" cy="${y(last[key])}" r="3.5" fill="${color}" stroke="white"/>`;
  }
  svg.innerHTML = `<g font-size="11.5" fill="#75849a">${str}</g><path id="cursor" stroke="#71839a" stroke-dasharray="3 4"/>`;
  const tip = $("tip");
  tip.hidden = true;
  svg.onpointermove = (e) => {
    const px = e.clientX - svg.getBoundingClientRect().left;
    const p = points.reduce((a, b) => (Math.abs(x(a.T) - px) < Math.abs(x(b.T) - px) ? a : b));
    $("cursor").setAttribute("d", `M${x(p.T)},${top}V${bottom}`);
    tip.innerHTML = `${clock(p.T, true)}<br><b class="rx">↓ ${number(p.RX)}</b> &nbsp; <b class="tx">↑ ${number(p.TX)}</b> ${tr("mbps")}`;
    tip.hidden = false;
    tip.style.left = Math.max(0, Math.min(w - tip.offsetWidth, px + 12)) + "px";
  };
  svg.onpointerleave = () => {
    tip.hidden = true;
    $("cursor").removeAttribute("d");
  };
}
$("period").onclick = (e) => {
  if (!e.target.dataset.min) return;
  period = Number(e.target.dataset.min);
  for (const btn of $("period").children) btn.classList.toggle("active", btn === e.target);
  chart();
};
new ResizeObserver(chart).observe($("chart"));

function listClients() {
  const q = $("search").value.toLowerCase(),
    b = $("band").value;
  const list = clients.filter(
    (c) => (!b || b === c.Band) && [c.Name, c.IP, c.MAC, c.SSID].join(" ").toLowerCase().includes(q),
  );
  $("clientList").innerHTML =
    `<table><thead><tr><th>${tr("device")}</th><th>${tr("ip")}</th><th>${tr("mac")}</th><th>${tr("network")}</th><th>${tr("band")}</th><th>${tr("signal")}</th></tr></thead><tbody>${list.map((c) => `<tr><td><span class="netname">${tile("clients")}${esc(c.Name || tr("unnamed"))}</span></td><td>${esc(c.IP) || "—"}</td><td>${esc(c.MAC)}</td><td>${esc(c.SSID)}</td><td>${band(c.Band)}</td><td>${c.RSSI ? c.RSSI + " " + tr("dbm") : "—"}</td></tr>`).join("")}</tbody></table>${list.length ? "" : `<p>${tr("noMatches")}</p>`}`;
}
$("search").oninput = $("band").onchange = listClients;
function networks(d) {
  $("radios").innerHTML = (d.Radios || [])
    .map(
      (r) =>
        `<article class="card"><div class="row"><h2 class="title">${tile("networks", r.Band === "na")}${band(r.Band)}</h2>${badge(r.Up ? tr("active") : tr("disabled"), r.Up ? "" : "grey")}</div><div class="divider">${stat(tr("channel"), r.Channel || tr("auto"))}${stat(tr("width"), r.Width ? r.Width + " " + tr("mhz") : "—")}${stat(tr("clients"), clients.filter((c) => c.Band === r.Band).length)}</div></article>`,
    )
    .join("");
  $("profileList").innerHTML = ["guest", "iot"]
    .map(
      (k) => `<article class="card">
 <div class="title">${tile(k === "guest" ? "guest" : "box", k === "iot")}<h2>${tr(k)}</h2></div>
 <p>${k === "guest" ? tr("guestInfo") : tr("iotInfo")}<br>${tr("security")}</p>
 ${stat(tr("profileSSID"), data.ProfileErrors?.[k] ? diagnostic(data.ProfileErrors[k]) : data.Profiles[k] || tr("unset"))}
 <div class="actions">${data.Profiles[k] ? `<button class="danger" data-remove="${k}" ${data.Write && !data.ProfileErrors?.[k] ? "" : "disabled"}>${tr("remove")}</button>` : ""}
 <button class="primary" data-edit="${k}" ${data.Write && !data.ProfileErrors?.[k] ? "" : "disabled"}>${tr("configure")}</button></div></article>`,
    )
    .join("");
  $("sources").innerHTML = `${data.Write ? "" : `<div class="hint">${tr("readOnlyInfo")}</div>`}
 <h2>${tr("unifiConfig")}</h2><p>${tr("importHelp")}</p>
 ${(data.Offers || []).map((n) => stat(esc(n.SSID), n.Import && n.Two ? (n.Five ? tr("either") : tr("iotOnly")) : tr("readOnly"))).join("") || `<a href="#control">${tr("checkLink")} →</a>`}`;
}
function controller() {
  $("details").innerHTML =
    stat(tr("status"), phaseName()) +
    stat(tr("profile"), "U6 Pro · UAP6MP") +
    stat(tr("virtualMAC"), data.MAC) +
    stat(tr("control"), data.Controller || tr("notSet")) +
    stat(tr("lastReply"), data.Last ? clock(data.Last, true) : "—") +
    stat(tr("protocol"), data.GCM ? "inform · AES-GCM" : "inform") +
    stat(tr("configVersion"), data.Version);
  $("pair").hidden = data.Demo || data.Paired;
  $("forget").hidden = data.Demo || !data.Controller;
  if (!$("url").value && document.activeElement !== $("url")) $("url").value = data.Controller;
  $("events").innerHTML = (data.Events || []).map((e) => `<div>${esc(eventText(e))}</div>`).join("");
}
let action = null;
const close = () => {
  $("modal").close();
  $("fields").replaceChildren();
  action = null;
};
$("close").onclick = $("cancel").onclick = close;
$("modal").oncancel = (e) => {
  e.preventDefault();
  if (!$("submit").disabled) close();
};
function dialog(title, html, button, callback) {
  $("modalTitle").textContent = title;
  $("fields").innerHTML = html + '<p class="error" id="formerror" role="alert"></p>';
  $("submit").textContent = button;
  action = callback;
  $("modal").showModal();
}
$("editor").onsubmit = async (e) => {
  e.preventDefault();
  const fn = action;
  if (!fn || $("submit").disabled) return;
  $("submit").disabled = $("cancel").disabled = $("close").disabled = true;
  try {
    await request(fn());
    close();
    flash(data.Demo ? tr("demoSaved") : tr("saved"));
    await refresh();
  } catch (e) {
    if ($("formerror")) $("formerror").textContent = e.message;
  } finally {
    $("submit").disabled = $("cancel").disabled = $("close").disabled = false;
  }
};
$("pair").onsubmit = (e) => {
  e.preventDefault();
  const URL = $("url").value.trim();
  dialog(tr("connectTitle"), `<p>${esc(URL)}</p><p>${tr("connectWarning")}</p>`, tr("connect"), () => ({
    Action: "connect",
    URL,
  }));
};
$("forget").onclick = () =>
  dialog(tr("forgetTitle"), `<p>${tr("forgetWarning")}</p>`, tr("unlink"), () => {
    $("url").value = "";
    return { Action: "forget" };
  });
$("profileList").onclick = (e) => {
  const k = e.target.dataset.edit || e.target.dataset.remove;
  if (!k) return;
  const warn = data.Demo ? tr("demoWarning") : tr("restartWarning");
  if (e.target.dataset.remove) {
    dialog(
      tr("removeTitle"),
      `<p>${tr("restorePrompt", { ssid: esc(data.Profiles[k]) })}</p><p class="hint">${warn}</p>`,
      tr("restore"),
      () => ({ Action: "remove", Kind: k }),
    );
    return;
  }
  const list = (data.Offers || []).filter((n) => n.Import && n.Two && (k === "iot" || n.Five));
  const version = data.Version;
  dialog(
    tr(k),
    `
 <label for="source">${tr("source")}</label><select id="source"><option value="">${tr("manual")}</option>${list.map((n) => `<option value="${esc(n.ID)}">UniFi · ${esc(n.SSID)}</option>`).join("")}</select>
 <div id="manual"><label for="ssid">${tr("ssid")}</label><input id="ssid" required maxlength="32" value="${esc(data.Profiles[k])}" ${data.Profiles[k] ? "readonly" : ""}>
 <label for="password">${tr("password")}</label><input id="password" type="password" minlength="8" maxlength="63" required autocomplete="new-password"></div>
 ${k === "guest" ? `<label for="hours">${tr("duration")}</label><select id="hours"><option value="4">${tr("fourHours")}</option><option value="24">${tr("oneDay")}</option><option value="168">${tr("sevenDays")}</option><option value="0">${tr("unlimited")}</option></select>` : ""}
 <p>${tr("profileNote", { slots: k === "guest" ? tr("bothSlots") : "wl0.3" })}</p><p class="hint">${warn}</p>`,
    tr("apply"),
    () => {
      const n = list.find((n) => n.ID === $("source").value);
      return {
        Action: "apply",
        Kind: k,
        Source: n?.ID || "",
        SSID: n?.SSID || $("ssid").value,
        Password: n ? "" : $("password").value,
        Hours: Number($("hours")?.value || 0),
        Version: version,
      };
    },
  );
  $("source").onchange = () => {
    const imported = !!$("source").value;
    $("manual").hidden = $("ssid").disabled = $("password").disabled = imported;
  };
};
window.onhashchange = () => {
  render();
  window.scrollTo(0, 0);
};
refresh();
setInterval(() => {
  if (!document.hidden && $("auth").hidden) refresh();
}, 5000);
