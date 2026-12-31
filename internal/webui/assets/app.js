const $ = (id) => document.getElementById(id);

let state = null;
let busy = false;
let lastQR = "";
let networkDirty = false;
let autostartDirty = false;

async function api(path, body) {
  const res = await fetch(path, {
    method: body === undefined ? "GET" : "POST",
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await res.text();
  let data = {};
  try {
    data = text ? JSON.parse(text) : {};
  } catch (e) {
    data = { error: text };
  }
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

function toast(msg, isError) {
  const t = $("toast");
  t.textContent = msg;
  t.className = "toast show" + (isError ? " error" : "");
  clearTimeout(toast._t);
  toast._t = setTimeout(() => {
    t.className = "toast";
  }, 3500);
}

function setText(id, v) {
  $(id).textContent = v === undefined || v === null || v === "" ? "—" : v;
}

function esc(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#39;",
  }[c]));
}

function splitList(text) {
  return String(text || "")
    .split(/[\n,]/)
    .map((s) => s.trim())
    .filter(Boolean);
}

function isEditingNetwork() {
  const a = document.activeElement;
  return a && a.id && a.id.startsWith("net-");
}

function fillNetwork(net) {
  if (networkDirty || isEditingNetwork()) return;
  $("net-name").value = net.network_name || "";
  $("net-secret").value = net.network_secret || "";
  $("net-ipv4").value = net.ipv4 || "";
  $("net-hostname").value = net.hostname || "";
  $("net-peers").value = (net.peers || []).join("\n");
  $("net-listeners").value = (net.listeners || []).join(",");
}

function render(s) {
  state = s;
  setText("version", `v${s.version} · ${s.platform}`);

  const badges = [
    `<span class="badge ${s.network.configured ? "ok" : "bad"}">${s.network.configured ? "网络已配置" : "未配置网络"}</span>`,
    `<span class="badge ${s.easytier.running ? "ok" : "bad"}">EasyTier ${s.easytier.running ? "运行中" : "未运行"}</span>`,
    `<span class="badge ${s.tailremote.running ? "ok" : "bad"}">TailRemote ${s.tailremote.running ? "运行中" : "未运行"}</span>`,
  ];
  $("badges").innerHTML = badges.join("");

  fillNetwork(s.network);

  if (!s.network.configured) {
    $("et-status").textContent = "请先在上方填写网络配置并保存";
  } else {
    $("et-status").textContent = s.easytier.running
      ? "运行中"
      : s.easytier.error || "未运行";
  }
  $("et-status").className = "status " + (s.easytier.running ? "ok" : "bad");
  setText("et-ip", s.easytier.virtual_ip);
  setText("et-host", s.easytier.hostname);
  setText("et-version", s.easytier.version);

  const peers = s.easytier.peers || [];
  $("peers").innerHTML = peers.length
    ? peers
        .map(
          (p) =>
            `<div class="peer"><span>${esc(p.hostname || "未知节点")}</span><span class="mono">${esc(p.ip || "")}</span></div>`
        )
        .join("")
    : '<div class="muted">暂无在线节点</div>';

  $("tr-status").textContent = s.tailremote.running
    ? s.tailremote.direct_enabled
      ? `运行中 · 直连端口 ${s.tailremote.direct_port}`
      : "运行中 · 直连未开启"
    : s.tailremote.error || "未运行";
  $("tr-status").className = "status " + (s.tailremote.running ? "ok" : "bad");

  const url = s.tailremote.url || "";
  $("tr-url-box").classList.toggle("hidden", !url);
  if (url) {
    setText("tr-url", url);
    if (url !== lastQR) {
      lastQR = url;
      $("tr-qr").src = "/api/qr?text=" + encodeURIComponent(url);
    }
  }

  if (!autostartDirty) {
    $("as-client").checked = s.autostart.client;
    $("as-easytier").checked = s.autostart.easytier;
    $("as-tailremote").checked = s.autostart.tailremote;
  }
}

async function refresh() {
  try {
    render(await api("/api/state"));
  } catch (e) {
    // 忽略轮询错误
  }
}

async function action(path, body, okMsg) {
  if (busy) return;
  busy = true;
  try {
    const s = await api(path, body);
    render(s);
    if (okMsg) toast(okMsg);
  } catch (e) {
    toast(e.message, true);
  } finally {
    busy = false;
  }
}

["net-name", "net-secret", "net-ipv4", "net-hostname", "net-peers", "net-listeners"].forEach((id) => {
  $(id).addEventListener("input", () => {
    networkDirty = true;
  });
});

$("save-network").onclick = () => {
  const body = {
    network_name: $("net-name").value.trim(),
    network_secret: $("net-secret").value,
    ipv4: $("net-ipv4").value.trim(),
    hostname: $("net-hostname").value.trim(),
    peers: splitList($("net-peers").value),
    listeners: splitList($("net-listeners").value),
  };
  networkDirty = false;
  action("/api/network", body, "网络配置已保存");
};

function networkBody() {
  return {
    network_name: $("net-name").value.trim(),
    network_secret: $("net-secret").value,
    ipv4: $("net-ipv4").value.trim(),
    hostname: $("net-hostname").value.trim(),
    peers: splitList($("net-peers").value),
    listeners: splitList($("net-listeners").value),
  };
}

$("save-network-restart").onclick = async () => {
  networkDirty = false;
  try {
    const s = await api("/api/network", networkBody());
    render(s);
    await api("/api/easytier/restart", {});
    toast("网络配置已保存，EasyTier 已重启");
    refresh();
  } catch (e) {
    toast(e.message, true);
  }
};

$("et-restart").onclick = () =>
  action("/api/easytier/restart", {}, "EasyTier 重启命令已发送");
$("tr-rotate").onclick = () =>
  action("/api/tailremote/rotate-token", {}, "直连 Token 已重置");

async function checkUpdate() {
  const el = $("update-status");
  el.textContent = "检查中…";
  try {
    const r = await api("/api/update/check");
    if (r.error) {
      el.textContent = "检查失败：" + r.error;
    } else if (r.available) {
      el.innerHTML = `发现新版本 <b>${esc(r.latest)}</b>，<a href="${esc(r.url)}" target="_blank" rel="noopener">前往下载</a>`;
    } else {
      el.textContent = `已是最新版本（${esc(r.current)}）`;
    }
  } catch (e) {
    el.textContent = "检查失败：" + e.message;
  }
}

$("check-update").onclick = checkUpdate;
$("export-diagnostics").onclick = () => {
  window.open("/api/diagnostics", "_blank");
};

$("et-start").onclick = () =>
  action("/api/easytier/start", {}, "EasyTier 启动命令已发送");
$("et-stop").onclick = () =>
  action("/api/easytier/stop", {}, "EasyTier 已停止");
$("tr-start").onclick = () =>
  action("/api/tailremote/start", {}, "TailRemote 已启动");
$("tr-stop").onclick = () =>
  action("/api/tailremote/stop", {}, "TailRemote 已停止");
["as-client", "as-easytier", "as-tailremote"].forEach((id) => {
  $(id).addEventListener("change", () => {
    autostartDirty = true;
  });
});

$("save-autostart").onclick = () => {
  autostartDirty = false;
  action(
    "/api/autostart",
    {
      client: $("as-client").checked,
      easytier: $("as-easytier").checked,
      tailremote: $("as-tailremote").checked,
    },
    "开机启动设置已保存"
  );
};
$("copy-url").onclick = () => {
  navigator.clipboard.writeText(state?.tailremote?.url || "").then(
    () => toast("已复制访问地址"),
    () => toast("复制失败，请手动选择复制", true)
  );
};
$("open-url").onclick = () => {
  if (state?.tailremote?.url) window.open(state.tailremote.url, "_blank");
};
$("load-logs").onclick = async () => {
  try {
    const r = await api(
      "/api/logs?name=" + encodeURIComponent($("log-name").value) + "&lines=300"
    );
    $("logs").textContent = r.text || "（暂无日志）";
  } catch (e) {
    toast(e.message, true);
  }
};

setInterval(refresh, 2000);
refresh();
setTimeout(checkUpdate, 3000);
