'use strict';
// assistantengineer local interface. Everything here runs on this computer; the
// page talks only to the program that opened it. No external files are loaded.

const L = {
  next: 'Next', back: 'Back', finish: 'Finish', delegate: 'You decide for me', chat: 'Answer in the chat instead',
  why: 'Why it matters', analogy: 'Think of it like this', progress: 'Question {n} of {total}', left: '{n} points left',
  saved: 'Saved', done: 'All done', doneText: 'Your answers are saved. You can close this tab and go back to the chat.',
  chatText: 'Okay. The chat will continue from here. You can close this tab.', pickOne: 'Pick an option to continue.',
  approve: 'Looks right', change: 'Needs a change', correction: 'What should it say?', optional: 'Optional',
  board: 'What you asked for', security: 'Security and privacy', close: 'You can close this tab when you are done.',
  pass: 'Works', fail: 'Does not work', pending: 'Not checked yet', covered: 'Covered', issue: 'Needs attention', not_applicable: 'Not applicable',
  finished: 'Everything you asked for works.', notFinished: 'The product is not finished yet.', tests: 'Tests', noTests: 'No test yet',
  points: 'points', scan: 'Where to look', loading: 'Loading…', failed: 'Something went wrong. Go back to the chat; your answers are safe.',
  pass_n: 'working', fail_n: 'not working', pending_n: 'not checked', covered_n: 'covered', issue_n: 'to fix', pending_s: 'pending',
  answerHere: 'Write your answer', moreDetail: 'More detail', lessDetail: 'Less detail', typeShort: 'A few words are enough',
};
let S = null;          // session
let idx = 0;           // current question
let draft = {};        // unsaved values by question id
let beat = null;

const app = document.getElementById('app');
const t = (k, v) => String(L[k] ?? k).replace(/\{(\w+)\}/g, (_, n) => (v && v[n] !== undefined ? v[n] : ''));

function h(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (k === 'class') e.className = v;
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (v === true) e.setAttribute(k, '');
    else if (v !== false && v != null) e.setAttribute(k, v);
  }
  for (const kid of kids.flat()) if (kid != null && kid !== false) e.append(kid.nodeType ? kid : document.createTextNode(String(kid)));
  return e;
}
const clear = () => { app.replaceChildren(); };

async function api(path, body) {
  const opt = body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-AE': '1' }, body: JSON.stringify(body) };
  const r = await fetch(path, opt);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw Object.assign(new Error(j.error || r.statusText), { data: j });
  return j;
}

function startBeat() {
  const ping = () => fetch('/api/ping', { method: 'POST', headers: { 'X-AE': '1', 'Content-Type': 'application/json' }, body: '{}' }).catch(() => {});
  ping(); beat = setInterval(ping, 5000);
  addEventListener('pagehide', () => navigator.sendBeacon('/api/bye'));
}

function header(extra) {
  return h('header', {}, h('div', { class: 'brand' }, 'assistantengineer'), h('div', { class: 'meta' }, S.project || '', extra ? ' · ' + extra : ''));
}

// ---------------- questions ----------------

function currentValue(q) { return q.id in draft ? draft[q.id] : (q.answered ? q.answer : undefined); }

function valid(q, v) {
  if (v === undefined || v === null) return !q.required && q.type === 'short';
  switch (q.type) {
    case 'single': return typeof v === 'string' && v !== '';
    case 'multi': return Array.isArray(v) && v.length > 0;
    case 'scale': return Number.isInteger(v);
    case 'points': return Object.values(v).reduce((a, b) => a + b, 0) === q.points;
    case 'short': return typeof v === 'string' && (v.trim() !== '' || !q.required);
    case 'assumption': return v && (v.approved || (v.correction || '').trim() !== '');
  }
  return false;
}

function renderQuestion() {
  clear();
  const qs = S.questions, q = qs[idx];
  const total = qs.length;
  const pct = Math.round((idx / total) * 100);
  const err = h('div', { class: 'error', role: 'alert' });
  const next = h('button', { class: 'primary', onclick: () => go(q, err) }, idx === total - 1 ? t('finish') : t('next'));
  const refresh = () => { next.disabled = !valid(q, currentValue(q)); };

  const card = h('div', { class: 'card' },
    h('div', { class: 'count' }, t('progress', { n: idx + 1, total })),
    h('h1', {}, q.text),
    q.analogy ? h('div', { class: 'analogy' }, h('b', {}, t('analogy')), q.analogy) : null,
    q.why ? h('div', { class: 'why' }, h('b', {}, t('why')), q.why) : null,
    q.detail ? moreDetail(q.detail) : null,
    q.diagramImg ? h('img', { class: 'diagram', src: q.diagramImg, alt: '' }) : null,
    control(q, refresh),
    err,
    h('div', { class: 'actions' },
      idx > 0 ? h('button', { onclick: () => { idx--; renderQuestion(); } }, t('back')) : null,
      next,
      h('span', { class: 'spacer' }),
      q.type !== 'assumption' ? h('button', { class: 'link', onclick: () => delegate(q, err) }, t('delegate')) : null,
      h('button', { class: 'link', onclick: toChat }, t('chat'))));
  app.append(header(), h('div', { class: 'progress', role: 'progressbar', 'aria-valuenow': pct, 'aria-valuemin': 0, 'aria-valuemax': 100 }, h('div', { style: 'width:' + pct + '%' })), card);
  refresh();
  const first = card.querySelector('input,textarea');
  if (first) first.focus({ preventScroll: true });
}

// the longer explanation stays hidden until the user asks for it (SwR-023)
function moreDetail(text) {
  const box = h('div', { class: 'detail', hidden: true }, text);
  const btn = h('button', { type: 'button', class: 'link', 'aria-expanded': 'false', onclick: () => {
    box.hidden = !box.hidden; btn.setAttribute('aria-expanded', String(!box.hidden)); btn.textContent = box.hidden ? t('moreDetail') : t('lessDetail');
  } }, t('moreDetail'));
  return h('div', { class: 'more' }, btn, box);
}

function control(q, refresh) {
  const v = currentValue(q);
  const set = (x) => { draft[q.id] = x; refresh(); };
  switch (q.type) {
    case 'single':
    case 'multi': {
      const multi = q.type === 'multi';
      const cur = multi ? new Set(Array.isArray(v) ? v : []) : v;
      return h('div', { class: 'options', role: multi ? 'group' : 'radiogroup' }, q.options.map(o => {
        const input = h('input', { type: multi ? 'checkbox' : 'radio', name: 'q', value: o.value, checked: multi ? cur.has(o.value) : cur === o.value,
          onchange: () => {
            if (multi) { const s = new Set(Array.isArray(currentValue(q)) ? currentValue(q) : []); input.checked ? s.add(o.value) : s.delete(o.value); set([...s]); }
            else set(o.value);
          } });
        return h('label', { class: 'opt' }, input, h('span', {}, o.label, o.hint ? h('span', { class: 'hint' }, o.hint) : null));
      }));
    }
    case 'scale': {
      const items = [];
      for (let i = q.min; i <= q.max; i++) {
        const input = h('input', { type: 'radio', name: 'q', value: i, checked: v === i, onchange: () => set(i) });
        items.push(h('label', {}, input, String(i)));
      }
      return h('div', {}, h('div', { class: 'scale', role: 'radiogroup' }, items), h('div', { class: 'scale-ends' }, h('span', {}, q.lowLabel || ''), h('span', {}, q.highLabel || '')));
    }
    case 'points': {
      const val = Object.assign(Object.fromEntries(q.options.map(o => [o.value, 0])), v || {});
      const left = h('div', { class: 'left' });
      const upd = () => { const used = Object.values(val).reduce((a, b) => a + b, 0); left.textContent = t('left', { n: q.points - used }); draft[q.id] = { ...val }; refresh(); };
      const rows = q.options.map(o => {
        const out = h('output', {}, String(val[o.value]));
        const step = (d) => () => { const used = Object.values(val).reduce((a, b) => a + b, 0); const nv = val[o.value] + d; if (nv < 0 || used + d > q.points) return; val[o.value] = nv; out.textContent = String(nv); upd(); };
        return h('div', { class: 'row' }, h('span', {}, o.label), h('span', { class: 'stepper' }, h('button', { type: 'button', 'aria-label': '-', onclick: step(-1) }, '−'), out, h('button', { type: 'button', 'aria-label': '+', onclick: step(1) }, '+')));
      });
      setTimeout(upd, 0);
      return h('div', {}, h('div', { class: 'points' }, rows), left);
    }
    case 'short': {
      const input = h('input', { type: 'text', maxlength: 200, placeholder: q.required ? t('typeShort') : t('optional'), value: typeof v === 'string' ? v : '', 'aria-label': q.text,
        oninput: () => set(input.value) });
      input.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); document.querySelector('button.primary')?.click(); } });
      return input;
    }
    case 'assumption': {
      const cur = v || { approved: true, correction: '' };
      if (v === undefined) draft[q.id] = cur;
      const box = h('input', { type: 'text', maxlength: 200, placeholder: t('correction'), value: cur.correction || '', 'aria-label': t('correction'), oninput: () => { set({ approved: false, correction: box.value }); radios[1].checked = true; } });
      const radios = [
        h('input', { type: 'radio', name: 'q', checked: cur.approved, onchange: () => set({ approved: true, correction: '' }) }),
        h('input', { type: 'radio', name: 'q', checked: !cur.approved && v !== undefined, onchange: () => { set({ approved: false, correction: box.value }); box.focus(); } }),
      ];
      setTimeout(refresh, 0);
      return h('div', {}, h('div', { class: 'options' }, h('label', { class: 'opt' }, radios[0], h('span', {}, t('approve'))), h('label', { class: 'opt' }, radios[1], h('span', {}, t('change')))), box);
    }
  }
  return h('div', {}, '?');
}

async function save(q, body, err) {
  try { await api('/api/answer', { id: q.id, ...body }); q.answered = true; if (body.value !== undefined) q.answer = body.value; return true; }
  catch (e) { err.textContent = e.message; return false; }
}

async function go(q, err) {
  err.textContent = '';
  const v = currentValue(q);
  if (!valid(q, v)) { err.textContent = t('pickOne'); return; }
  if (!(await save(q, { value: v === undefined ? '' : v }, err))) return;
  if (idx < S.questions.length - 1) { idx++; renderQuestion(); return; }
  try { await api('/api/finish', {}); finishScreen(t('doneText')); }
  catch (e) {
    const miss = (e.data && e.data.missing) || [];
    const i = S.questions.findIndex(x => miss.includes(x.id));
    if (i >= 0) { idx = i; renderQuestion(); } else err.textContent = e.message;
  }
}

async function delegate(q, err) {
  err.textContent = '';
  if (await save(q, { delegate: true }, err)) {
    if (idx < S.questions.length - 1) { idx++; renderQuestion(); }
    else { try { await api('/api/finish', {}); finishScreen(t('doneText')); } catch (e) { err.textContent = e.message; } }
  }
}

async function toChat() { try { await api('/api/mode', { mode: 'chat' }); } catch (e) { /* the program may already be closing */ } finishScreen(t('chatText')); }

function finishScreen(text) {
  clearInterval(beat);
  clear(); app.append(header(), h('div', { class: 'card center' }, h('h1', {}, t('done')), h('p', {}, text)));
}

// ---------------- dashboard ----------------

async function renderShow(tab) {
  clear();
  const tabs = h('div', { class: 'tabs', role: 'tablist' },
    h('button', { role: 'tab', 'aria-selected': String(tab === 'board'), onclick: () => renderShow('board') }, t('board')),
    h('button', { role: 'tab', 'aria-selected': String(tab === 'security'), onclick: () => renderShow('security') }, t('security')));
  const box = h('div', { class: 'card' }, t('loading'));
  app.append(header(), tabs, box);
  try {
    const data = await api(tab === 'board' ? '/api/board' : '/api/report');
    box.replaceChildren(...(tab === 'board' ? boardView(data) : securityView(data)), h('p', { class: 'saved' }, t('close')));
  } catch (e) { box.replaceChildren(t('failed')); }
}

function pill(cls, text) { return h('span', { class: 'pill ' + cls }, text); }

function boardView(b) {
  const out = [h('div', { class: 'banner ' + (b.finished ? 'ok' : 'no') }, b.finished ? t('finished') : t('notFinished')),
    h('div', { class: 'summary' }, pill('pass', b.pass + ' ' + t('pass_n')), pill('fail', b.fail + ' ' + t('fail_n')), pill('pending', b.pending + ' ' + t('pending_n')))];
  for (const r of b.rows || []) {
    out.push(h('div', { class: 'light' }, h('span', { class: 'dot ' + r.status, title: t(r.status) }),
      h('div', { class: 'body' }, h('div', { class: 'title' }, r.text), h('div', { class: 'sub' }, t(r.status) + ' · ' + r.id),
        (r.tests || []).length === 0 ? h('div', { class: 'sub' }, t('noTests')) : null,
        (r.tests || []).map(x => h('div', {}, h('span', { class: 'tag' }, x.status === 'pass' ? '✓' : x.status === 'fail' ? '✗' : '…'), x.name,
          x.status === 'fail' && x.explain ? h('div', { class: 'explain' }, x.explain) : null)))));
  }
  return out;
}

function securityView(r) {
  const out = [h('div', { class: 'summary' }, pill('covered', r.covered + ' ' + t('covered_n')), pill('issue', r.issues + ' ' + t('issue_n')), pill('pending', r.pending + ' ' + t('pending_s')))];
  for (const it of r.items) {
    out.push(h('div', { class: 'light' }, h('span', { class: 'dot ' + it.status, title: t(it.status) }),
      h('div', { class: 'body' }, h('div', { class: 'title' }, it.title), h('div', { class: 'sub' }, t(it.status) + ' · ' + it.plain),
        it.note ? h('div', { class: 'sub' }, it.note) : null,
        (it.evidence || []).length ? h('div', {}, h('div', { class: 'sub' }, t('scan')), it.evidence.slice(0, 20).map(e => h('span', { class: 'tag' }, e.file + (e.line ? ':' + e.line : '')))) : null)));
  }
  return out;
}

// ---------------- start ----------------

(async function main() {
  try {
    S = await api('/api/session');
    Object.assign(L, S.labels || {});
    document.documentElement.lang = (S.labels && S.labels.lang) || 'en';
    startBeat();
    if (S.mode === 'show') return renderShow((S.labels && S.labels.startTab) === 'security' ? 'security' : 'board');
    if (!S.questions.length) return finishScreen(t('doneText'));
    idx = Math.max(0, S.questions.findIndex(q => !q.answered));
    renderQuestion();
  } catch (e) {
    clear(); app.append(h('div', { class: 'card center' }, h('p', {}, t('failed'))));
  }
})();
