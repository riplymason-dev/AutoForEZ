"use strict";
/* AUTOFOREZ — интерфейс. Без зависимостей, работает офлайн. */

const I18N = {
  ru: {
    openFolder: "Открыть папку", addFiles: "Добавить файлы", outFolder: "Куда сохранять", about: "О программе",
    scans: "Сканы", clearList: "Очистить список", emptyTitle: "Откройте папку со сканами",
    emptyText: "Программа находит фотографии на скане или снимке, выравнивает их и сохраняет каждую отдельным файлом с новым именем.",
    addFrame: "Добавить рамку", delFrame: "Удалить рамку", redetect: "Найти заново",
    editHint: "Тяните за углы, чтобы поправить рамку, внутри — чтобы сдвинуть. Delete удаляет выбранную рамку.",
    settings: "Настройки", sensitivity: "Чувствительность",
    sensHelp: "Выше — находит более бледные фото, ниже — лучше разделяет близкие.",
    fileNames: "Имена файлов", startFrom: "Сквозной счётчик с", example: "Пример:",
    tplHelp: "{name} — имя скана, {n} — номер на скане, {N} — сквозной номер, {date} — дата. Цифры задают нули: {n:3} → 001.",
    tplScan: "Имя скана + номер на скане", tplSeq: "Сквозная нумерация", tplDate: "Дата + сквозная нумерация", tplCustom: "Свой шаблон…",
    connLost: "Нет связи с программой. Закройте окно и запустите AUTOFOREZ заново.",
    trimBorder: "Срезать белую рамку", splitTouch: "Разделять слипшиеся фото", subfolders: "Подпапка для каждого скана",
    extraTrim: "Доп. срез по краю", trimNormal: "Обычный", trimMore: "Больше", trimMax: "Максимум",
    format: "Формат", quality: "Качество JPG", resetSettings: "Сбросить настройки",
    changeOut: "Изменить папку результата", openResult: "Открыть результат", cancel: "Отмена",
    aboutText: "Вырезает каждое фото из отсканированного листа, выравнивает его и срезает белую рамку. Работает без интернета, файлы никуда не отправляются.",
    version: "Версия", developer: "Разработчик", license: "Лицензия", language: "Язык", theme: "Тема",
    found: n => "Найдено фото: " + n, detecting: "Поиск фото…", noPhotos: "Фото не найдено",
    run: n => n > 0 ? "Нарезать (" + n + ")" : "Нарезать", pickScans: "Выберите хотя бы один скан",
    pickOut: "Куда сохранять результат?", done: (p, f) => "Готово: " + p + " фото из " + f + " сканов",
    canceled: "Остановлено", processing: (d, t) => "Обработано " + d + " из " + t,
    outDefault: "Папка результата не выбрана", errFolder: "Не удалось открыть папку", noScans: "В папке нет изображений",
    errors: "Ошибки", pc: "шт.", edited: "изменено"
  },
  en: {
    openFolder: "Open folder", addFiles: "Add files", outFolder: "Output folder", about: "About",
    scans: "Scans", clearList: "Clear list", emptyTitle: "Open a folder with scans",
    emptyText: "Automatically finds the photos on a scan or camera shot, straightens them and saves each one as a separate file under its own new name.",
    addFrame: "Add frame", delFrame: "Delete frame", redetect: "Detect again",
    editHint: "Drag corners to fix a frame, drag inside to move it. Delete removes the selected frame.",
    settings: "Settings", sensitivity: "Sensitivity",
    sensHelp: "Higher finds paler photos, lower separates close photos better.",
    fileNames: "File names", startFrom: "Overall counter starts at", example: "Example:",
    tplHelp: "{name} = scan name, {n} = number on the scan, {N} = overall number, {date} = date. A digit pads zeros: {n:3} → 001.",
    tplScan: "Scan name + number on scan", tplSeq: "Overall numbering", tplDate: "Date + overall numbering", tplCustom: "Custom template…",
    connLost: "Lost connection to the program. Close the window and start AUTOFOREZ again.",
    trimBorder: "Trim white border", splitTouch: "Split touching photos", subfolders: "Subfolder per scan",
    extraTrim: "Extra edge trim", trimNormal: "Normal", trimMore: "More", trimMax: "Max",
    format: "Format", quality: "JPG quality", resetSettings: "Reset settings",
    changeOut: "Change output folder", openResult: "Open result", cancel: "Cancel",
    aboutText: "Cuts every photo out of a scanned sheet, straightens it and trims the white border. Works offline, nothing leaves your computer.",
    version: "Version", developer: "Developer", license: "License", language: "Language", theme: "Theme",
    found: n => "Photos found: " + n, detecting: "Detecting…", noPhotos: "No photos found",
    run: n => n > 0 ? "Process (" + n + ")" : "Process", pickScans: "Select at least one scan",
    pickOut: "Where to save the result?", done: (p, f) => "Done: " + p + " photos from " + f + " scans",
    canceled: "Stopped", processing: (d, t) => "Processed " + d + " of " + t,
    outDefault: "No output folder", errFolder: "Couldn't open the folder", noScans: "No images in this folder",
    errors: "Errors", pc: "", edited: "edited"
  }
};

const DEFAULTS = { thresh: 40, border: true, split: true, subfolders: false, inset: 2, format: "jpg", quality: 95, tpl: "{name}_{n:2}", start: 1 };
const $ = id => document.getElementById(id);
const store = {
  get(k, d) { try { const v = localStorage.getItem("af." + k); return v === null ? d : JSON.parse(v); } catch (e) { return d; } },
  set(k, v) { try { localStorage.setItem("af." + k, JSON.stringify(v)); } catch (e) { } }
};

const S = {
  lang: store.get("lang", (navigator.language || "ru").toLowerCase().startsWith("ru") ? "ru" : "en"),
  theme: store.get("theme", "dark"),
  p: Object.assign({}, DEFAULTS, store.get("params", {})),
  files: [], cur: -1, sel: -1,
  outDir: store.get("outDir", ""), outManual: store.get("outManual", false),
  job: null, gen: 0, queue: [], pumping: false
};

const t = (k, ...a) => { const v = I18N[S.lang][k]; return typeof v === "function" ? v(...a) : v; };
const enc = encodeURIComponent;

async function api(name, body) {
  const r = await fetch("api/" + name, { method: "POST", body: JSON.stringify(body || {}) });
  return r.json();
}

/* ---------- язык, тема ---------- */
function applyLang() {
  document.documentElement.lang = S.lang;
  document.querySelectorAll("[data-i18n]").forEach(e => { e.textContent = t(e.dataset.i18n); });
  document.querySelectorAll("[data-i18n-title]").forEach(e => { e.title = t(e.dataset.i18nTitle); });
  $("langLabel").textContent = S.lang.toUpperCase();
  syncNaming();
  renderAll();
}
function applyTheme() {
  document.documentElement.dataset.theme = S.theme;
  $("themeUse").setAttribute("href", S.theme === "dark" ? "#i-sun" : "#i-moon");
}

/* ---------- настройки ---------- */
const sensFromThresh = th => Math.round(Math.min(100, Math.max(0, (80 - th) / 0.7)));
const threshFromSens = s => Math.round(80 - 0.7 * s);
function syncSettings() {
  const p = S.p;
  $("sens").value = sensFromThresh(p.thresh); $("sensVal").textContent = sensFromThresh(p.thresh);
  syncNaming();
  $("swBorder").checked = p.border; $("swSplit").checked = p.split; $("swSub").checked = p.subfolders;
  $("quality").value = p.quality; $("qVal").textContent = p.quality;
  document.querySelectorAll("#segTrim button").forEach(b => b.classList.toggle("on", +b.dataset.v === p.inset));
  document.querySelectorAll("#segFmt button").forEach(b => b.classList.toggle("on", b.dataset.v === p.format));
  $("qField").hidden = p.format !== "jpg";
}
const PRESETS = [["tplScan", "{name}_{n:2}"], ["tplSeq", "photo_{N:4}"], ["tplDate", "{date}_{N:4}"]];
function tplExample(tpl, n, N, stem) {
  const out = (tpl.trim() || "{name}_{n:2}").replace(/\{(name|n|N|date)(?::(\d{1,2}))?\}/g, (m, k, w) => {
    const pad = v => String(v).padStart(+w || 0, "0");
    return k === "name" ? stem : k === "n" ? pad(n) : k === "N" ? pad(N) : new Date().toISOString().slice(0, 10);
  }).replace(/[<>:"\/\\|?*]/g, "_").trim().replace(/^[. ]+|[. ]+$/g, "");
  return out || stem + "_" + String(n).padStart(2, "0");
}
function syncNaming() {
  const sel = $("tplPreset");
  const cur = PRESETS.find(x => x[1] === S.p.tpl);
  sel.innerHTML = PRESETS.map(x => `<option value="${x[1]}">${t(x[0])}</option>`).join("") + `<option value="">${t("tplCustom")}</option>`;
  sel.value = cur ? cur[1] : "";
  if (document.activeElement !== $("tplInput")) $("tplInput").value = S.p.tpl;
  $("tplStart").value = S.p.start;
  $("startRow").hidden = !/\{N(:\d+)?\}/.test(S.p.tpl);
  const f = S.files[S.cur] || S.files[0];
  const stem = f ? f.name.replace(/\.[^.]*$/, "") : "scan";
  const ext = { jpg: ".jpg", png: ".png", tif: ".tif" }[S.p.format] || ".jpg";
  const s0 = Math.max(0, parseInt(S.p.start) || 0);
  $("tplPreview").textContent = [1, 2].map(i => tplExample(S.p.tpl, i, s0 + i - 1, stem) + ext).join(", ") + ", …";
}
const apiParams = () => ({ thresh: S.p.thresh, minArea: 0.8, inset: S.p.inset, quality: S.p.quality, border: S.p.border, split: S.p.split });
let reTimer = 0;
function settingsChanged(redetect) {
  store.set("params", S.p); syncSettings();
  if (!redetect) return;
  clearTimeout(reTimer);
  reTimer = setTimeout(() => {
    S.gen++;
    S.files.forEach(f => { if (!f.edited) { f.quads = null; f.count = null; } });
    renderList();
    if (S.cur >= 0) ensureDetect(S.cur, true);
    queueAll();
  }, 350);
}

/* ---------- список сканов ---------- */
function setFiles(list, replace) {
  if (replace) { S.files = []; S.cur = -1; }
  const have = new Set(S.files.map(f => f.path));
  list.forEach(f => { if (!have.has(f.path)) S.files.push({ path: f.path, name: f.name, size: f.size, checked: true, quads: null, count: null, status: "idle", edited: false }); });
  renderAll();
  if (S.cur < 0 && S.files.length) selectFile(0);
  queueAll();
}
function renderList() {
  const box = $("list");
  box.textContent = "";
  S.files.forEach((f, i) => {
    const row = document.createElement("div");
    row.className = "item" + (i === S.cur ? " sel" : "");
    const chk = document.createElement("label");
    chk.className = "chk";
    chk.innerHTML = '<input type="checkbox"><span class="box"><svg class="ic"><use href="#i-check"/></svg></span>';
    const cb = chk.firstChild; cb.checked = f.checked;
    cb.onclick = e => e.stopPropagation(); chk.onclick = e => e.stopPropagation();
    cb.onchange = () => { f.checked = cb.checked; updateRun(); };
    const th = document.createElement("div"); th.className = "thumb";
    const im = document.createElement("img"); im.loading = "lazy"; im.alt = "";
    im.src = "thumb?path=" + enc(f.path); th.appendChild(im);
    const nm = document.createElement("div"); nm.className = "iname";
    const b = document.createElement("b"); b.textContent = f.name; b.title = f.path;
    const sp = document.createElement("span"); sp.textContent = (f.size / 1048576).toFixed(1) + " MB" + (f.edited ? " · " + t("edited") : "");
    nm.append(b, sp);
    const bd = document.createElement("span"); bd.className = "badge";
    if (f.status === "ok") { bd.classList.add("ok"); bd.textContent = "✓ " + f.done; }
    else if (f.status === "err") { bd.classList.add("err"); bd.textContent = "!"; }
    else if (f.status === "run") { bd.classList.add("run"); bd.textContent = "…"; }
    else if (f.count !== null) bd.textContent = f.count;
    else bd.textContent = "·";
    row.append(chk, th, nm, bd);
    row.onclick = () => selectFile(i);
    box.appendChild(row);
  });
  $("scanCount").textContent = S.files.length;
  $("chkAll").checked = S.files.length > 0 && S.files.every(f => f.checked);
  updateRun();
}
function updateRun() {
  const n = S.files.filter(f => f.checked).length;
  $("runLabel").textContent = t("run", n);
  $("outText").textContent = S.outDir || t("outDefault");
  $("outPath").title = S.outDir || t("changeOut");
}
function renderAll() { renderList(); renderViewer(); updateRun(); }

/* ---------- определение фото ---------- */
async function ensureDetect(i, show) {
  const f = S.files[i]; if (!f) return;
  const g = S.gen;
  if (f.quads && !show) return;
  if (f.quads && f.edited) { if (i === S.cur) renderViewer(); return; }
  if (i === S.cur) setLoading(true);
  try {
    const r = await api("detect", { path: f.path, params: apiParams() });
    if (g !== S.gen && !f.edited) return;
    if (r.error) { f.status = "err"; f.error = r.error; }
    else {
      f.w = r.width; f.h = r.height; f.pw = r.pw; f.ph = r.ph;
      if (!f.edited) { f.quads = r.quads || []; f.count = f.quads.length; }
    }
  } catch (e) { f.status = "err"; }
  renderList();
  if (i === S.cur) { setLoading(false); renderViewer(); }
}
function queueAll() {
  S.queue = S.files.map((f, i) => i).filter(i => !S.files[i].quads);
  pump();
}
async function pump() {
  if (S.pumping) return; S.pumping = true;
  while (S.queue.length) {
    const i = S.queue.shift();
    if (S.files[i] && !S.files[i].quads) await ensureDetect(i, false);
  }
  S.pumping = false;
}

/* ---------- просмотр и правка рамок ---------- */
function setLoading(v) { $("loading").hidden = !v; }
function selectFile(i) {
  S.cur = i; S.sel = -1;
  const f = S.files[i];
  syncNaming();
  renderList(); renderViewer();
  if (f && !f.quads) { S.queue = S.queue.filter(x => x !== i); ensureDetect(i, true); }
}
const SVGNS = "http://www.w3.org/2000/svg";
function renderViewer() {
  const f = S.files[S.cur];
  $("empty").hidden = !!f; $("viewer").hidden = !f;
  if (!f) return;
  $("fname").textContent = f.name;
  const img = $("pimg");
  const src = "preview?path=" + enc(f.path);
  if (img.dataset.src !== src) { img.dataset.src = src; setLoading(true); img.src = src; img.onload = () => { if (S.files[S.cur] === f && f.quads) setLoading(false); }; }
  else if (f.quads) setLoading(false);
  $("found").textContent = f.quads ? (f.quads.length ? t("found", f.quads.length) : t("noPhotos")) : t("detecting");
  drawOverlay();
}
function drawOverlay() {
  const f = S.files[S.cur], ov = $("ov");
  ov.textContent = "";
  if (!f || !f.quads || !f.pw) return;
  ov.setAttribute("viewBox", "0 0 " + f.pw + " " + f.ph);
  const k = f.pw / f.w;
  f.quads.forEach((q, qi) => {
    const sel = qi === S.sel;
    const pts = orderQuad(q).map(p => [p[0] * k, p[1] * k]);
    const g = document.createElementNS(SVGNS, "g");
    const col = sel ? "#ffcc4d" : "#2ee6c5";
    const mk = (tag, attrs) => { const e = document.createElementNS(SVGNS, tag); for (const a in attrs) e.setAttribute(a, attrs[a]); return e; };
    const poly = mk("polygon", { points: pts.map(p => p.join(",")).join(" "), fill: sel ? "rgba(255,204,77,.16)" : "rgba(46,230,197,.10)", stroke: "#000", "stroke-width": 4.5, "vector-effect": "non-scaling-stroke", "stroke-linejoin": "round" });
    const poly2 = mk("polygon", { points: poly.getAttribute("points"), fill: "none", stroke: col, "stroke-width": 2.2, "vector-effect": "non-scaling-stroke", "stroke-linejoin": "round", "pointer-events": "none" });
    poly.style.cursor = "move";
    poly.addEventListener("pointerdown", e => startDrag(e, qi, -1));
    g.append(poly, poly2);
    const cx = (pts[0][0] + pts[2][0]) / 2, cy = (pts[0][1] + pts[2][1]) / 2;
    const lab = mk("text", { x: pts[0][0] + 8 * (f.pw / 900), y: pts[0][1] + 22 * (f.pw / 900), fill: col, "font-size": 18 * (f.pw / 900), "font-weight": 700, "pointer-events": "none", stroke: "#000", "stroke-width": 3 * (f.pw / 900), "paint-order": "stroke" });
    lab.textContent = qi + 1;
    g.append(lab);
    if (sel) pts.forEach((p, ci) => {
      const h = mk("circle", { cx: p[0], cy: p[1], r: 7 * (f.pw / 900), fill: "#fff", stroke: "#000", "stroke-width": 2, "vector-effect": "non-scaling-stroke" });
      h.style.cursor = "crosshair";
      h.addEventListener("pointerdown", e => startDrag(e, qi, ci));
      g.append(h);
    });
    ov.appendChild(g);
  });
}
/* порядок углов: лв, пв, пн, лн — чтобы многоугольник не «закручивался» */
function orderQuad(q) {
  const c = q.reduce((a, p) => [a[0] + p[0] / 4, a[1] + p[1] / 4], [0, 0]);
  return q.slice().sort((a, b) => Math.atan2(a[1] - c[1], a[0] - c[0]) - Math.atan2(b[1] - c[1], b[0] - c[0]));
}
function startDrag(e, qi, ci) {
  e.preventDefault(); e.stopPropagation();
  const f = S.files[S.cur], ov = $("ov");
  const sameSel = S.sel === qi;
  S.sel = qi;
  const ordered = orderQuad(f.quads[qi]); f.quads[qi] = ordered;
  const k = f.pw / f.w;
  const toSvg = ev => { const r = ov.getBoundingClientRect(); return [(ev.clientX - r.left) / r.width * f.pw, (ev.clientY - r.top) / r.height * f.ph]; };
  const start = toSvg(e), orig = ordered.map(p => p.slice());
  let moved = false;
  const move = ev => {
    moved = true;
    const p = toSvg(ev), dx = (p[0] - start[0]) / k, dy = (p[1] - start[1]) / k;
    const clamp = (v, m) => Math.max(0, Math.min(m, v));
    if (ci >= 0) f.quads[qi][ci] = [clamp(orig[ci][0] + dx, f.w), clamp(orig[ci][1] + dy, f.h)];
    else f.quads[qi] = orig.map(q => [clamp(q[0] + dx, f.w), clamp(q[1] + dy, f.h)]);
    drawOverlay();
  };
  const up = () => {
    window.removeEventListener("pointermove", move); window.removeEventListener("pointerup", up);
    if (moved) { f.edited = true; renderList(); }
    drawOverlay();
  };
  window.addEventListener("pointermove", move); window.addEventListener("pointerup", up);
  drawOverlay();
}
function addFrame() {
  const f = S.files[S.cur]; if (!f || !f.quads) return;
  const w = f.w * 0.3, h = f.h * 0.25, x = (f.w - w) / 2, y = (f.h - h) / 2;
  f.quads.push([[x, y], [x + w, y], [x + w, y + h], [x, y + h]]);
  f.edited = true; S.sel = f.quads.length - 1; f.count = f.quads.length;
  renderList(); renderViewer();
}
function delFrame() {
  const f = S.files[S.cur]; if (!f || !f.quads || S.sel < 0) return;
  f.quads.splice(S.sel, 1); S.sel = -1; f.edited = true; f.count = f.quads.length;
  renderList(); renderViewer();
}
function redetect() {
  const f = S.files[S.cur]; if (!f) return;
  f.edited = false; f.quads = null; f.count = null; S.sel = -1;
  renderList(); renderViewer(); ensureDetect(S.cur, true);
}

/* ---------- диалоги выбора ---------- */
async function openFolder() {
  const r = await api("pick-folder", { title: t("openFolder"), path: S.files[0] ? S.files[0].path.replace(/[\\/][^\\/]*$/, "") : "" });
  if (!r.path) return;
  const l = await api("list", { path: r.path });
  if (l.error) return toast(t("errFolder"));
  if (!l.files.length) return toast(t("noScans"));
  if (!S.outManual) setOut(l.out, false);
  setFiles(l.files, true);
}
async function addFiles() {
  const r = await api("pick-files", { title: t("addFiles") });
  if (!r.files || !r.files.length) return;
  if (!S.outManual && !S.outDir) setOut(r.files[0].path.replace(/[\\/][^\\/]*$/, "") + "\\AUTOFOREZ", false);
  setFiles(r.files, false);
}
async function pickOut() {
  const r = await api("pick-folder", { title: t("pickOut"), path: S.outDir });
  if (r.path) setOut(r.path, true);
}
function setOut(p, manual) { S.outDir = p; if (manual) S.outManual = true; store.set("outDir", p); store.set("outManual", S.outManual); updateRun(); }

/* ---------- обработка ---------- */
async function run() {
  const items = S.files.filter(f => f.checked);
  if (!items.length) return toast(t("pickScans"));
  if (!S.outDir) { await pickOut(); if (!S.outDir) return; }
  items.forEach(f => { f.status = "idle"; });
  const r = await api("process", {
    items: items.map(f => ({ path: f.path, quads: f.edited ? f.quads : null })),
    outDir: S.outDir, format: S.p.format, subfolders: S.p.subfolders, template: S.p.tpl, start: parseInt(S.p.start) || 0, params: apiParams()
  });
  if (r.error) return toast(r.error);
  S.job = { id: r.id, items };
  $("btnRun").hidden = true; $("btnOpenResult").hidden = true; $("btnCancel").hidden = false;
  poll();
}
async function poll() {
  if (!S.job) return;
  const r = await (await fetch("api/job?id=" + S.job.id)).json();
  if (r.error) { S.job = null; return finish(); }
  const total = r.total || 1;
  $("bar").style.width = Math.round(r.done / total * 100) + "%";
  $("pstat").textContent = t("processing", r.done, r.total);
  S.job.items.forEach(f => {
    if (r.perFile && f.path in r.perFile) { f.status = "ok"; f.done = r.perFile[f.path]; }
    else if (f.name === r.current) f.status = "run";
  });
  renderList();
  if (r.status === "running") return setTimeout(poll, 350);
  const errs = r.errors || [];
  errs.forEach(e => { const f = S.job.items.find(x => e.startsWith(x.name + ":")); if (f) f.status = "err"; });
  S.lastJob = r; S.job = null;
  $("bar").style.width = r.status === "done" ? "100%" : $("bar").style.width;
  $("pstat").textContent = r.status === "done" ? t("done", r.photos, r.done) : t("canceled");
  finish(errs, r);
}
function finish(errs, r) {
  $("btnCancel").hidden = true; $("btnRun").hidden = false;
  if (r && r.status === "done") $("btnOpenResult").hidden = false;
  renderList();
  if (errs && errs.length) toast(t("errors") + ": " + errs.slice(0, 3).join("; "), 6000);
  else if (r && r.status === "done") toast(t("done", r.photos, r.done));
}
async function cancel() { if (S.job) await api("cancel", { id: S.job.id }); }

let toastT = 0;
function toast(msg, ms) {
  const el = $("toast"); el.textContent = msg; el.hidden = false;
  clearTimeout(toastT); toastT = setTimeout(() => { el.hidden = true; }, ms || 3200);
}

/* ---------- события ---------- */
function bind() {
  $("btnOpen").onclick = $("btnOpen2").onclick = openFolder;
  $("btnAdd").onclick = $("btnAdd2").onclick = addFiles;
  $("btnOut").onclick = $("outPath").onclick = pickOut;
  $("btnRun").onclick = run; $("btnCancel").onclick = cancel;
  $("btnOpenResult").onclick = () => api("open", { path: S.lastJob ? S.lastJob.outDir : S.outDir });
  $("btnAddFrame").onclick = addFrame; $("btnDelFrame").onclick = delFrame; $("btnRedetect").onclick = redetect;
  $("btnClear").onclick = () => { S.files = []; S.cur = -1; S.queue = []; $("bar").style.width = "0"; $("pstat").textContent = ""; renderAll(); };
  $("chkAll").onchange = e => { S.files.forEach(f => f.checked = e.target.checked); renderList(); };
  $("btnLang").onclick = () => { S.lang = S.lang === "ru" ? "en" : "ru"; store.set("lang", S.lang); applyLang(); };
  $("btnTheme").onclick = () => { S.theme = S.theme === "dark" ? "light" : "dark"; store.set("theme", S.theme); applyTheme(); };
  $("btnAbout").onclick = () => { $("modal").hidden = false; };
  $("repoLink").onclick = e => { e.preventDefault(); api("open-repo"); };
  $("modalClose").onclick = () => { $("modal").hidden = true; };
  $("modal").onclick = e => { if (e.target === $("modal")) $("modal").hidden = true; };
  $("sens").oninput = e => { S.p.thresh = threshFromSens(+e.target.value); settingsChanged(true); };
  $("swBorder").onchange = e => { S.p.border = e.target.checked; settingsChanged(true); };
  $("swSplit").onchange = e => { S.p.split = e.target.checked; settingsChanged(true); };
  $("tplPreset").onchange = e => { if (e.target.value) { S.p.tpl = e.target.value; settingsChanged(false); } else $("tplInput").focus(); };
  $("tplInput").oninput = e => { S.p.tpl = e.target.value; settingsChanged(false); };
  $("tplStart").oninput = e => { S.p.start = Math.max(0, parseInt(e.target.value) || 0); store.set("params", S.p); syncNaming(); };
  $("swSub").onchange = e => { S.p.subfolders = e.target.checked; settingsChanged(false); };
  $("quality").oninput = e => { S.p.quality = +e.target.value; settingsChanged(false); };
  document.querySelectorAll("#segTrim button").forEach(b => b.onclick = () => { S.p.inset = +b.dataset.v; settingsChanged(true); });
  document.querySelectorAll("#segFmt button").forEach(b => b.onclick = () => { S.p.format = b.dataset.v; settingsChanged(false); });
  $("btnReset").onclick = () => { S.p = Object.assign({}, DEFAULTS); settingsChanged(true); };
  $("ov").addEventListener("pointerdown", e => { if (e.target === $("ov")) { S.sel = -1; drawOverlay(); } });
  window.addEventListener("keydown", e => {
    if (e.key === "Delete" || e.key === "Backspace") { if (document.activeElement.tagName !== "INPUT") delFrame(); }
    else if (e.key === "Escape") { $("modal").hidden = true; S.sel = -1; drawOverlay(); }
    else if (e.key === "ArrowDown" && S.cur < S.files.length - 1 && document.activeElement.tagName !== "INPUT") selectFile(S.cur + 1);
    else if (e.key === "ArrowUp" && S.cur > 0 && document.activeElement.tagName !== "INPUT") selectFile(S.cur - 1);
  });
  window.addEventListener("contextmenu", e => e.preventDefault());
}

async function init() {
  bind(); applyTheme(); syncSettings(); applyLang();
  const info = await api("info"); $("verText").textContent = info.version;
  let fails = 0;
  const ping = () => fetch("api/ping", { method: "POST" }).then(() => { fails = 0; }).catch(() => { if (++fails === 3) toast(t("connLost"), 600000); });
  ping(); setInterval(ping, 2000);
}
init();
