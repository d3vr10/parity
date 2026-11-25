/* Parity x Vesper Station: shared demo behaviour.
   Theme (token set), sound, toast, SVG icon sprite, tab navigation. */
(() => {
  const root = document.documentElement;
  const KT = "parity-theme", KS = "parity-sound";

  /* theme is applied immediately (script is in <head>) to avoid a flash */
  root.dataset.theme = localStorage.getItem(KT) || "vesper";

  /* ---------- sound: tiny synthesised blips, off by default ---------- */
  let ctx = null;
  let soundOn = localStorage.getItem(KS) === "1";
  const tone = (f, d = .09, type = "sine", v = .05, when = 0) => {
    if (!soundOn) return;
    ctx ??= new (window.AudioContext || window.webkitAudioContext)();
    const o = ctx.createOscillator(), g = ctx.createGain(), s = ctx.currentTime + when;
    o.type = type; o.frequency.value = f;
    g.gain.setValueAtTime(0, s);
    g.gain.linearRampToValueAtTime(v, s + .01);
    g.gain.exponentialRampToValueAtTime(.0001, s + d);
    o.connect(g).connect(ctx.destination); o.start(s); o.stop(s + d + .02);
  };
  const sfx = {
    select: () => tone(740, .06, "triangle"),
    start: () => { tone(330, .12, "triangle"); tone(495, .16, "triangle", .05, .09); },
    ping: () => tone(1180, .18, "sine", .025),
    found: () => [523, 659, 784, 1046].forEach((f, i) => tone(f, .22, "triangle", .05, i * .09)),
    stop: () => tone(260, .14, "triangle"),
    send: () => tone(880, .05, "triangle", .03),
    recv: () => { tone(620, .07, "sine", .03); tone(930, .09, "sine", .03, .07); },
  };

  /* Optional local sound pack: sfx-local/<name>.ogg (gitignored, never committed).
     If a file is missing, the synthesised fallback plays instead. */
  const PACK = "sfx-local/";
  const fromPack = (name, fallback) => () => {
    if (!soundOn) return;
    const a = new Audio(PACK + name + ".ogg"); a.volume = .7;
    a.addEventListener("error", fallback, { once: true });
    a.play().catch(fallback);
  };
  sfx.matched = fromPack("matched", sfx.found);   /* signal found, match proposed */
  sfx.declined = fromPack("declined", sfx.stop);  /* you passed, or you declined after the call */
  sfx.mutual = fromPack("mutual", sfx.found);     /* both sides approved */

  /* ---------- toast ---------- */
  let tt;
  const TOAST_ICO = {
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5v.5"/>',
    success: '<circle cx="12" cy="12" r="9"/><path d="M7.5 12.5l3 3 6-7"/>',
    warning: '<path d="M12 3l10 18H2z"/><path d="M12 10v5M12 18v.5"/>',
    error: '<path d="M8 2h8l6 6v8l-6 6H8l-6-6V8z"/><path d="M12 7v6M12 16v.5"/>',
  };
  /* toast(message, { type: "info" | "success" | "warning" | "error", action: { label, onClick } }) */
  function toast(msg, opts = {}) {
    const type = opts.type || "info";
    let t = document.getElementById("toast");
    if (!t) {
      t = document.createElement("div");
      t.id = "toast"; t.className = "toast vt"; document.body.append(t);
    }
    t.dataset.type = type;
    t.setAttribute("role", type === "error" ? "alert" : "status");
    t.innerHTML = `<span class="vt-ico" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="square">${TOAST_ICO[type]}</svg></span><div class="vt-body"><span class="vt-title"></span></div>`;
    t.querySelector(".vt-title").textContent = msg;
    if (opts.action) {
      const b = document.createElement("button"); b.className = "vt-act"; b.textContent = opts.action.label;
      b.onclick = () => { t.classList.remove("show"); opts.action.onClick?.(); };
      t.append(b);
    }
    t.classList.remove("show"); void t.offsetWidth; t.classList.add("show");
    clearTimeout(tt); tt = setTimeout(() => t.classList.remove("show"), type === "error" ? 5200 : 2800);
  }

  function setTheme(n) { root.dataset.theme = n; localStorage.setItem(KT, n); }
  function setSound(on) { soundOn = on; localStorage.setItem(KS, on ? "1" : "0"); renderSound(); if (on) sfx.select(); }

  /* ---------- icon sprite: <svg class="ico"><use href="#i-key"/></svg> ---------- */
  const ICONS = {
    key: '<circle cx="8" cy="15" r="4"/><path d="M11 12l9-9M16 7l3 3M14 9l2 2"/>',
    mail: '<rect x="3" y="5" width="18" height="14"/><path d="M3 6l9 7 9-7"/>',
    user: '<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4.4 3.6-7 8-7s8 2.6 8 7"/>',
    ticket: '<path d="M3 8h18v3a2 2 0 000 4v3H3v-3a2 2 0 000-4z"/><path d="M14 8v10" stroke-dasharray="2 2"/>',
    device: '<rect x="3" y="5" width="13" height="10"/><path d="M1 19h17"/><rect x="18" y="9" width="4" height="10"/>',
    search: '<circle cx="11" cy="11" r="6"/><path d="M16 16l5 5"/>',
    send: '<path d="M3 11l18-8-8 18-2-8z"/>',
    phone: '<path d="M5 3h4l2 5-3 2a12 12 0 006 6l2-3 5 2v4a2 2 0 01-2 2A17 17 0 013 5a2 2 0 012-2z"/>',
    video: '<rect x="2" y="6" width="14" height="12"/><path d="M16 10l6-3v10l-6-3"/>',
    back: '<path d="M15 5l-7 7 7 7"/>',
    more: '<circle cx="12" cy="5" r="1.4"/><circle cx="12" cy="12" r="1.4"/><circle cx="12" cy="19" r="1.4"/>',
    camera: '<path d="M3 8h4l2-3h6l2 3h4v11H3z"/><circle cx="12" cy="13" r="3.5"/>',
    copy: '<rect x="8" y="8" width="12" height="12"/><path d="M4 16V4h12"/>',
    logout: '<path d="M9 4H4v16h5M16 8l4 4-4 4M20 12H9"/>',
    trash: '<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    pin: '<path d="M9 3h6l-1 6 3 3H7l3-3zM12 12v9"/>',
    mute: '<path d="M4 9v6h4l5 4V5L8 9zM17 9l4 6M21 9l-4 6"/>',
    archive: '<rect x="3" y="4" width="18" height="4"/><path d="M5 8v12h14V8M10 12h4"/>',
    block: '<circle cx="12" cy="12" r="9"/><path d="M5.6 5.6l12.8 12.8"/>',
    shield: '<path d="M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z"/>',
    check: '<path d="M5 12l5 5 9-10"/>',
    link: '<path d="M10 14a4 4 0 005.7 0l3-3a4 4 0 00-5.7-5.7l-1 1M14 10a4 4 0 00-5.7 0l-3 3a4 4 0 005.7 5.7l1-1"/>',
    hex: '<path d="M12 2l8.7 5v10L12 22l-8.7-5V7z"/><circle cx="12" cy="12" r="2.6" fill="currentColor"/>',
    hexEmpty: '<path d="M12 2l8.7 5v10L12 22l-8.7-5V7z" stroke-dasharray="3 3"/>',
    x: '<path d="M6 6l12 12M18 6L6 18"/>',
    mic: '<rect x="9" y="3" width="6" height="11"/><path d="M5 11a7 7 0 0014 0M12 18v3"/>',
    micOff: '<rect x="9" y="3" width="6" height="11"/><path d="M5 11a7 7 0 0014 0M12 18v3M4 4l16 16"/>',
    videoOff: '<rect x="2" y="6" width="14" height="12"/><path d="M16 10l6-3v10l-6-3M3 3l18 18"/>',
    signal: '<path d="M4 20v-4M10 20v-8M16 20V8M22 20V4"/>',
    phoneDown: '<path d="M3 14c5-5 13-5 18 0l-3 3-3-2v-3a12 12 0 00-6 0v3l-3 2z"/>',
    chat: '<path d="M4 5h16v11H9l-5 4z"/>',
    warn: '<path d="M12 3l10 18H2z"/><path d="M12 10v5M12 18v.5"/>',
  };
  function mountSprite() {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("width", "0"); svg.setAttribute("height", "0"); svg.setAttribute("aria-hidden", "true");
    svg.style.position = "absolute";
    svg.innerHTML = Object.entries(ICONS).map(([k, v]) =>
      `<symbol id="i-${k}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="square" stroke-linejoin="miter">${v}</symbol>`
    ).join("");
    document.body.prepend(svg);
  }

  function renderSound() {
    const b = document.getElementById("snd");
    if (!b) return;
    b.setAttribute("aria-pressed", String(soundOn));
    b.setAttribute("aria-label", soundOn ? "Sound effects on" : "Sound effects off");
    const w = b.querySelector("#snd-wave");
    if (w) w.setAttribute("d", soundOn ? "M16 8a5 5 0 010 8M19 5a9 9 0 010 14" : "M17 9l4 6M21 9l-4 6");
  }

  document.addEventListener("DOMContentLoaded", () => {
    mountSprite();
    renderSound();
    document.getElementById("snd")?.addEventListener("click", () => setSound(!soundOn));
    document.querySelectorAll("[data-href]").forEach((el) => el.addEventListener("click", () => {
      const h = el.dataset.href;
      if (h === "#") toast(`${el.textContent.trim().replace(/\d+$/, "").trim()} comes next in this style`);
      else location.href = h;
    }));
  });

  window.Station = { toast, sfx, setTheme, setSound, get soundOn() { return soundOn; }, get theme() { return root.dataset.theme; } };
})();
