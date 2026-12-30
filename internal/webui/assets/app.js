const $ = (id) => document.getElementById(id);

let state = null;
let busy = false;
let lastQR = "";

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

function render(s) {
  state = s;
  setText("version", `v${s.version} · ${s.platform}`);

  const badges = [
    `<span class="badge ${s.license.activated ? "ok" : "bad"}">${s.license.activated ? "已授权" : "未授权"}</span>`,
    `<span class="badge ${s.easytier.running ? "ok" : "bad"}">EasyTier ${s.easytier.running ? "运行中" : "未运行"}</span>`,
    `<span class="badge ${s.tailremote.running ? "ok" : "bad"}">TailRemote ${s.tailremote.running ? "运行中" : "未运行"}</span>`,
  ];
  $("badges").innerHTML = badges.join("");

  setText("hwid", s.hwid || s.hwid_error);
  $("license-active").classList.toggle("hidden", !s.license.activated);
  $("license-inactive").classList.toggle("hidden", s.license.activated);
  if (s.license.activated) {
    setText("lic-name", s.license.name);
    setText("lic-network", s.license.network_name);
    setText("lic-expires", s.license.expires_at ? s.license.expires_at.slice(0, 10) : "永久");
    $("license-error").textContent = "";
  } else {
    $("license-error").textContent = s.license.error || "";
  }

  $("et-status").textContent = s.easytier.running
    ? "运行中"
    : s.easytier.error || "未运行";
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

  $("as-client").checked = s.autostart.client;
  $("as-easytier").checked = s.autostart.easytier;
  $("as-tailremote").checked = s.autostart.tailremote;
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

$("copy-hwid").onclick = () => {
  navigator.clipboard.writeText(state?.hwid || "").then(
    () => toast("已复制硬件码"),
    () => toast("复制失败，请手动选择复制", true)
  );
};
$("activate").onclick = () =>
  action("/api/activate", { code: $("license-code").value }, "授权已激活");
$("deactivate").onclick = () => {
  if (confirm("确定清除本机授权？")) action("/api/deactivate", {}, "授权已清除");
};
$("et-start").onclick = () =>
  action("/api/easytier/start", {}, "EasyTier 启动命令已发送");
$("et-stop").onclick = () =>
  action("/api/easytier/stop", {}, "EasyTier 已停止");
$("tr-start").onclick = () =>
  action("/api/tailremote/start", {}, "TailRemote 已启动");
$("tr-stop").onclick = () =>
  action("/api/tailremote/stop", {}, "TailRemote 已停止");
$("save-autostart").onclick = () =>
  action(
    "/api/autostart",
    {
      client: $("as-client").checked,
      easytier: $("as-easytier").checked,
      tailremote: $("as-tailremote").checked,
    },
    "开机启动设置已保存"
  );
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
