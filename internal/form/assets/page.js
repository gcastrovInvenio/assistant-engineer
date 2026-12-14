(function () {
  "use strict";
  var NS = "http://www.w3.org/2000/svg";
  var T = JSON.parse(document.getElementById("texts").textContent);
  var root = document.documentElement;
  var $ = function (id) { return document.getElementById(id); };
  var stage = $("stage"), statusEl = $("status");
  var sWait = $("s-wait"), sForm = $("s-form"), sEnd = $("s-end");
  var progress = $("progress"), submit = $("submit"), missing = $("missing");
  var fmt = function (s, o) { return s.replace(/\{(\w+)\}/g, function (_, k) { return o[k]; }); };

  // ---- Theme (the choice is kept in the browser and sent to the project) ----
  var themeBtn = $("theme"), themeLabel = $("theme-label");
  function showTheme() {
    var dark = root.dataset.theme === "dark";
    themeBtn.setAttribute("aria-pressed", String(dark));
    themeLabel.textContent = dark ? T.themeToLight : T.themeToDark;
  }
  themeBtn.addEventListener("click", function () {
    root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
    try { localStorage.setItem("ae-theme", root.dataset.theme); } catch (e) {}
    showTheme();
    post("/api/theme", { theme: root.dataset.theme });
  });
  showTheme();

  // ---- Rain, rainbow and moon (the approved loading animation) ----
  var rain = $("rain");
  for (var i = 0; i < 16; i++) {
    var x = 158 + i * (100 / 15) + ((i * 5) % 3) - 1;
    var dash = 14 + (i * 7) % 8, gap = 6 + (i * 3) % 5, period = dash + gap;
    var l = document.createElementNS(NS, "line");
    l.setAttribute("x1", x); l.setAttribute("y1", 132); l.setAttribute("x2", x - 12); l.setAttribute("y2", 250);
    l.setAttribute("class", "streak"); l.setAttribute("stroke-dasharray", dash + " " + gap);
    l.style.setProperty("--period", period + "px");
    var ms = Math.round(period / (70 + (i * 13) % 20) * 1000);
    l.style.setProperty("--speed", ms + "ms");
    l.style.animationDelay = "-" + Math.round(((i * 0.618034) % 1) * ms) + "ms";
    rain.appendChild(l);
  }
  var colours = ["#e8838a", "#f2ad7a", "#f3d67a", "#9fd39a", "#86c3e0", "#8fa3e0", "#b493d6"];
  var rainbow = $("rainbow");
  colours.forEach(function (c, i) {
    var rx = 124 - i * 9, ry = rx * 0.72, top = 128 - ry;
    [-1, 1].forEach(function (side) {
      var p = document.createElementNS(NS, "path");
      p.setAttribute("d", "M206 " + top + " A" + rx + " " + ry + " 0 0 " + (side < 0 ? 0 : 1) + " " + (206 + side * rx) + " 128");
      p.setAttribute("pathLength", "1"); p.setAttribute("class", "band"); p.setAttribute("stroke", c);
      rainbow.appendChild(p);
    });
  });
  var moon = $("moon"), MOON = { cx: 206, cy: 112, rx: 125, ry: 72, ms: 800 }, moonAnim = null;
  function moonAt(t) {
    var a = Math.PI - t * Math.PI / 2;
    return "translate(" + (MOON.cx + MOON.rx * Math.cos(a)).toFixed(1) + "px, " + (MOON.cy - MOON.ry * Math.sin(a)).toFixed(1) + "px)";
  }
  function riseMoon(instant) {
    moon.style.opacity = "1";
    if (instant) { moon.style.transform = moonAt(1); return; }
    var frames = [];
    for (var k = 0; k <= 24; k++) frames.push({ transform: moonAt(k / 24) });
    moonAnim = moon.animate(frames, { duration: MOON.ms, easing: "cubic-bezier(.3, 0, .2, 1)", fill: "forwards" });
  }
  function hideMoon() {
    if (moonAnim) { moonAnim.cancel(); moonAnim = null; }
    moon.style.opacity = "0"; moon.style.transform = moonAt(0);
  }
  hideMoon();
  var reduced = function () { return matchMedia("(prefers-reduced-motion: reduce)").matches; };

  function resetStage() {
    stage.classList.remove("is-clearing", "is-rainbow", "is-dry");
    stage.classList.add("is-raining");
    hideMoon();
  }
  // rain stops (0), clouds part (250 ms), rainbow or moon (+280 ms), questions (+900 ms)
  function leaveWait(then) {
    var fast = reduced();
    stage.classList.add("is-dry");
    setTimeout(function () { stage.classList.remove("is-raining"); stage.classList.add("is-clearing"); }, fast ? 0 : 250);
    setTimeout(function () { stage.classList.add("is-rainbow"); riseMoon(fast); }, fast ? 0 : 530);
    setTimeout(function () { statusEl.textContent = ""; then(); }, fast ? 0 : 1430);
  }

  // ---- Talking to the helper (same origin, cookie, custom header) ----
  var lost = 0;
  function post(path, body) {
    return fetch(path, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-AE": "1" }, body: JSON.stringify(body) })
      .then(function (r) { return r.json().catch(function () { return {}; }); });
  }
  function get(path) {
    return fetch(path, { credentials: "same-origin", headers: { "X-AE": "1" } }).then(function (r) {
      if (!r.ok) throw new Error(String(r.status));
      return r.json();
    });
  }

  // ---- Screens ----
  var round = 0, shown = "wait", qs = [], busy = false;
  function show(name) {
    shown = name;
    sWait.hidden = name !== "wait"; sForm.hidden = name !== "form"; sEnd.hidden = name !== "end";
    progress.hidden = name !== "form";
  }
  function showWait() {
    if (shown === "wait") return;
    resetStage(); statusEl.textContent = T.loading; show("wait");
  }
  function showEnd(text, hint) {
    $("end-text").textContent = text; $("end-hint").textContent = hint || "";
    show("end");
  }

  function load(st) {
    $("title").textContent = st.title || T.pageTitle;
    $("questions").innerHTML = st.html;
    round = st.round;
    wire();
    applySaved(st.answers || {});
    refresh();
    show("form");
    window.scrollTo(0, 0);
  }

  // ---- Reading and writing answers ----
  function value(sec) {
    var type = sec.dataset.type;
    var inputs = sec.querySelectorAll(".q-body input, .q-body textarea");
    if (type === "single" || type === "multi") {
      var picked = [], delegate = false;
      sec.querySelectorAll("input[type=radio],input[type=checkbox]").forEach(function (i) {
        if (!i.checked) return;
        if (i.value === "delegate") delegate = true;
        else if (i.value === "other") { var t = sec.querySelector(".other-text input").value.trim(); if (t) picked.push("other:" + t); }
        else picked.push(i.value);
      });
      if (delegate) return { delegate: true };
      if (type === "single") return picked.length ? picked[0] : undefined;
      return picked.length ? picked : undefined;
    }
    if (type === "scale") { var c = sec.querySelector("input:checked"); return c ? Number(c.value) : undefined; }
    if (type === "points") {
      var total = Number(sec.dataset.total), sum = 0, m = {};
      sec.querySelectorAll(".points-row").forEach(function (r) { var n = Number(r.querySelector("output").textContent); m[r.dataset.value] = n; sum += n; });
      return sum === total ? m : undefined;
    }
    if (type === "short") { var v = inputs[0].value.trim(); return v ? v : undefined; }
    if (type === "assumption") {
      var y = sec.querySelector("input[value=yes]:checked"), n = sec.querySelector("input[value=no]:checked");
      if (y) return { approved: true, correction: "" };
      if (n) { var t2 = sec.querySelector("textarea").value.trim(); return t2 ? { approved: false, correction: t2 } : undefined; }
    }
    return undefined;
  }
  function applySaved(saved) {
    document.querySelectorAll(".q").forEach(function (sec) {
      var v = saved[sec.dataset.id]; if (v === undefined || v === null) return;
      var type = sec.dataset.type;
      var check = function (val) { var i = sec.querySelector('input[value="' + val.replace(/"/g, '\\"') + '"]'); if (i) i.checked = true; return i; };
      var other = function (txt) { var i = check("other"); if (i) { var box = sec.querySelector(".other-text"); box.hidden = false; box.querySelector("input").value = txt; } };
      if (v && v.delegate) { check("delegate"); return; }
      if (type === "single") { if (v.indexOf("other:") === 0) other(v.slice(6)); else check(v); }
      else if (type === "multi") v.forEach(function (x) { if (x.indexOf("other:") === 0) other(x.slice(6)); else check(x); });
      else if (type === "scale") check(String(v));
      else if (type === "points") sec.querySelectorAll(".points-row").forEach(function (r) { r.querySelector("output").textContent = v[r.dataset.value] || 0; });
      else if (type === "short") sec.querySelector("input").value = v;
      else if (type === "assumption") { check(v.approved ? "yes" : "no"); if (!v.approved) { sec.querySelector(".correction").hidden = false; sec.querySelector("textarea").value = v.correction; } }
      sec.dataset.answered = "1";
    });
  }
  var timers = {};
  function save(sec) {
    clearTimeout(timers[sec.dataset.id]);
    timers[sec.dataset.id] = setTimeout(function () {
      var v = value(sec);
      sec.dataset.answered = v === undefined ? "" : "1";
      refresh();
      if (v === undefined) return;
      post("/api/answer", { round: round, id: sec.dataset.id, value: v }).then(function (r) {
        if (r && r.ok) { var s = sec.querySelector(".saved"); s.classList.add("on"); setTimeout(function () { s.classList.remove("on"); }, 1200); }
      });
    }, 250);
  }
  function pointsLeft(sec) {
    var total = Number(sec.dataset.total), sum = 0;
    sec.querySelectorAll(".points-row output").forEach(function (o) { sum += Number(o.textContent); });
    var left = total - sum, p = sec.querySelector(".points-left");
    p.textContent = left === 1 ? p.dataset.one : fmt(p.dataset.many, { k: left });
    p.classList.toggle("done", left === 0);
    sec.querySelectorAll(".stepper button").forEach(function (b) {
      var o = b.parentNode.querySelector("output");
      b.disabled = b.dataset.d === "1" ? left <= 0 : Number(o.textContent) <= 0;
    });
  }
  function wire() {
    document.querySelectorAll(".q").forEach(function (sec) {
      var type = sec.dataset.type;
      sec.addEventListener("change", function (e) {
        var box = sec.querySelector(".other-text");
        if (box && (type === "single" || type === "multi")) {
          var o = sec.querySelector('input[value="other"]');
          box.hidden = !o.checked;
          if (o.checked && e.target === o) box.querySelector("input").focus();
        }
        if (type === "assumption") sec.querySelector(".correction").hidden = !sec.querySelector("input[value=no]").checked;
        save(sec);
      });
      sec.addEventListener("input", function (e) {
        var cnt = sec.querySelector(".count");
        if (cnt && (e.target.matches("input[type=text],textarea")) && !e.target.closest(".other-text")) cnt.textContent = e.target.value.length;
        if (e.target.matches("input[type=text],textarea")) save(sec);
      });
      if (type === "points") {
        sec.addEventListener("click", function (e) {
          var b = e.target.closest(".stepper button"); if (!b || b.disabled) return;
          var o = b.parentNode.querySelector("output"); o.textContent = Number(o.textContent) + Number(b.dataset.d);
          pointsLeft(sec); save(sec);
        });
        pointsLeft(sec);
      }
    });
  }
  function refresh() {
    var all = document.querySelectorAll(".q"), done = 0;
    all.forEach(function (s) { if (s.dataset.type === "points") pointsLeft(s); if (s.dataset.answered) done++; });
    progress.textContent = fmt(T.progress, { n: done, m: all.length });
    progress.classList.toggle("complete", done === all.length);
    var left = all.length - done;
    missing.textContent = left === 0 ? "" : (left === 1 ? T.missingOne : fmt(T.missing, { k: left }));
    submit.setAttribute("aria-disabled", String(left !== 0));
  }
  $("form").addEventListener("submit", function (e) {
    e.preventDefault();
    if (submit.getAttribute("aria-disabled") === "true") {
      var first = document.querySelector(".q:not([data-answered='1'])");
      document.querySelectorAll(".q").forEach(function (s) { s.classList.toggle("flag", !s.dataset.answered); });
      if (first) { first.scrollIntoView({ block: "center" }); var f = first.querySelector("input,textarea,button"); if (f) f.focus({ preventScroll: true }); }
      return;
    }
    busy = true;
    post("/api/submit", { round: round }).then(function (r) {
      busy = false;
      if (r && r.ok) { show("wait"); resetStage(); statusEl.textContent = T.loading; poll(); }
    });
  });

  // ---- Following the helper ----
  function poll() {
    if (busy) return setTimeout(poll, 1000);
    get("/api/state").then(function (st) {
      lost = 0;
      if (st.state === "form" && (shown !== "form" || st.round !== round)) {
        var go = function () { load(st); };
        if (shown === "wait") leaveWait(go); else go();
      } else if (st.state === "wait") showWait();
      else if (st.state === "done") return showEnd(T.closeTab, "");
      else if (st.state === "use_chat") return showEnd(T.useChat, "");
      setTimeout(poll, st.state === "form" && shown === "form" ? 2500 : 1000);
    }).catch(function () {
      if (++lost >= 3) return showEnd(T.connectionLost, "");
      setTimeout(poll, 1500);
    });
  }
  poll();
})();
