// The floor: one area per category, a desk and a machine per agent, parcels that really travel.
import { $, $$, el, esc, S, P, t, act, agent, cat, colorOf, who, activity, fileURL, prefs } from './core.js';
import { person, chair, desk, machine, parcel, icon, kindIcon } from './art.js';

const SW = 252, SH = 196, PAD = 34, HEAD = 78, GAP = 44;
const PALETTE = ['#BE0348', '#E8590C', '#E0A100', '#2F9E44', '#0C8599', '#1C7ED6', '#6741D9', '#C2255C', '#8D6E63', '#5C6B7A'];
let sig = '', sim = {}, home = {}, zones = {}, bounds = { w: 1, h: 1 }, view = { x: 0, y: 0, k: 1 }, landed = null, selected = null, hooks = {}, tray = { x: 0, y: 0 };

export const setHooks = h => hooks = h;
export const select = id => { selected = id; paint(); links(); };
export const posOf = id => sim[id];

function layout() {
  const p = P(), list = [];
  const cats = p.categories.filter(c => p.agents.some(a => a.category === c.id));
  for (const c of cats) {
    const as = p.agents.filter(a => a.category === c.id), n = as.length, cols = n <= 4 ? n : Math.min(6, Math.ceil(n / 2)), r = Math.ceil(n / cols);
    list.push({ c, as, cols, w: Math.max(cols * SW + PAD * 2, 330), h: r * SH + HEAD + PAD });
  }
  list.push({ tray: true, w: 420, h: SH + HEAD + PAD });
  // rows are filled up to a width; the width kept is the one whose map has the shape of the screen (16:9 or wider)
  const pack = limit => { const rows = [[]]; let x = 0;
    for (const z of list) { if (x && x + z.w > limit) { rows.push([]); x = 0; } rows.at(-1).push(z); x += z.w + GAP; }
    const widths = rows.map(r => r.reduce((s, z) => s + z.w, 0) + GAP * (r.length - 1));
    return { rows, widths, W: Math.max(...widths), H: rows.reduce((s, r) => s + Math.max(...r.map(z => z.h)) + GAP, -GAP) }; };
  const want = Math.min(Math.max(16 / 9, innerWidth / Math.max(innerHeight - 190, 200)), 2.6), all = list.reduce((s, z) => s + z.w + GAP, 0);
  let best = null;
  for (let limit = Math.max(...list.map(z => z.w)); limit <= all + 80; limit += 80) { const t = pack(limit), d = Math.abs(Math.log(t.W / t.H / want)); if (!best || d < best.d - 1e-9) best = { ...t, d }; }
  const { rows, widths, W } = best;
  let y = 0; zones = {}; home = {};
  rows.forEach((r, i) => {
    let zx = (W - widths[i]) / 2; const h = Math.max(...r.map(z => z.h));
    for (const z of r) {
      z.x = zx; z.y = y; const dy = (h - z.h) / 2; z.h = h; zx += z.w + GAP;
      if (z.tray) { tray = z; continue; }
      zones[z.c.id] = z;
      const inner = z.w - PAD * 2, sw = inner / z.cols;
      const n = z.as.length, full = Math.floor(n / z.cols) * z.cols; // a short last row sits in the middle, and so does a short block in a tall area
      z.as.forEach((a, j) => { const lone = j >= full ? (z.cols - (n - full)) * sw / 2 : 0; home[a.id] = { x: z.x + PAD + lone + (j % z.cols) * sw + sw / 2 - 12, y: z.y + dy + HEAD + Math.floor(j / z.cols) * SH + 118 }; });
    }
    y += h + GAP;
  });
  bounds = { w: W, h: y - GAP };
}

export function build() {
  const p = P();
  layout();
  const zs = Object.values(zones).map(z => `<section class="zone" data-cat="${z.c.id}" style="left:${z.x}px;top:${z.y}px;width:${z.w}px;height:${z.h}px;--c:${z.c.color}">
      <header><button class="zdot" aria-label="${t('category')}"></button><h2 class="zname" contenteditable="plaintext-only" spellcheck="false" data-edit="name">${esc(z.c.name)}</h2><button class="zadd" data-add="${z.c.id}" aria-label="${t('addAgent')}">${icon('plus', 16)}</button>
      <p class="zblurb" contenteditable="plaintext-only" spellcheck="false" data-edit="blurb" data-ph="${t('phBlurb')}">${esc(z.c.blurb || '')}</p></header></section>`).join('');
  const slots = p.agents.filter(a => home[a.id]).map(a => { const h = home[a.id]; return `<div class="slot" id="sl-${a.id}" style="left:${h.x}px;top:${h.y}px;--c:${colorOf(a)}"><svg class="back">${chair}</svg><svg class="front">${desk}<g class="mach">${machine(a.station)}</g></svg></div>`; }).join('');
  const people = p.agents.filter(a => home[a.id]).map(a => `<button class="ag" id="ag-${a.id}" data-id="${a.id}" style="--c:${colorOf(a)}"><svg>${person(a.hat)}</svg><span class="tag"><b>${esc(a.name)}</b><i></i></span><span class="flag"></span></button>`).join('');
  $('#cam').innerHTML = `<div class="floor" style="width:${bounds.w}px;height:${bounds.h}px">${zs}
    <section class="zone tray" style="left:${tray.x}px;top:${tray.y}px;width:${tray.w}px;height:${tray.h}px"><header><span class="zdot"></span><h2>${t('forYou')}</h2><p class="zblurb">${t('forYouSub')}</p></header><div class="cards" id="tray"></div></section>
    <svg id="links" width="${bounds.w}" height="${bounds.h}"></svg><div id="lseat">${slots}</div><div id="lsit"></div><div id="lfront"></div><div id="lbox"></div><div id="lwalk">${people}</div></div>`;
  for (const s of $$('#lseat .slot')) { const f = el('<div class="slot fr"></div>'); f.id = 'f-' + s.id.slice(3); f.setAttribute('style', s.getAttribute('style')); f.append($('.front', s)); $('#lfront').append(f); }
  const old = sim; sim = {};
  for (const a of p.agents) { const h = home[a.id]; if (!h) continue; const o = old[a.id];
    sim[a.id] = { x: o ? o.x : h.x - 84, y: o ? o.y : h.y + 10, q: [], face: 1, el: $('#ag-' + a.id), seated: false, carry: false, wait: 2 + Math.random() * 6, hx: h.x, hy: h.y, rx: h.x - 84, ry: h.y + 10 };
    place(sim[a.id]); }
  if (landed === null) landed = new Set(p.packages.map(k => k.id));
}

const place = s => { s.el.style.transform = `translate(${s.x.toFixed(1)}px,${s.y.toFixed(1)}px)`; s.el.firstElementChild.style.transform = `scaleX(${s.face})`; s.el.style.zIndex = Math.round(s.y); };

export function update(first) {
  const p = P(), k = p.agents.map(a => a.id + a.category + a.station + a.hat + a.name).join() + p.categories.map(c => c.id + c.color).join();
  if (k !== sig) { sig = k; build(); if (first) fit(); else cam(); }
  for (const z of Object.values(zones)) { const n = $(`.zone[data-cat="${z.c.id}"]`), c = cat(z.c.id); if (!n) continue;
    for (const [sel, v] of [['.zname', c.name], ['.zblurb', c.blurb || '']]) { const e = $(sel, n); if (e !== document.activeElement && e.textContent !== v) e.textContent = v; } }
  for (const a of p.agents) { const s = sim[a.id]; if (!s) continue;
    const want = a.status === 'working' && a.id !== 'director' || (a.id === 'director' && a.status === 'working');
    if (want && !s.seated && !s.q.length) s.q = [{ x: s.hx, y: s.hy, f: () => seat(s, true) }];
    if (!want && s.seated && !s.q.length) { seat(s, false); s.q = [{ x: s.rx, y: s.ry }]; } }
  for (const k of p.packages) if (!landed.has(k.id)) { landed.add(k.id); send(k); }
  paint(); boxes(); links();
}
function seat(s, on) { s.seated = on; (on ? $('#lsit') : $('#lwalk')).append(s.el); if (on) { s.face = 1; place(s); } paint(); }

// A new parcel: its maker stands up, carries it to the desk it is meant for, and comes back.
function send(k) {
  const s = sim[k.from], to = k.to === 'you' ? { x: tray.x + tray.w / 2, y: tray.y + tray.h - 24 } : sim[k.to] && { x: sim[k.to].hx - 62, y: sim[k.to].hy + 44 };
  if (!s || !to) return; k._moving = true; const was = s.seated;
  if (was) seat(s, false);
  s.carry = true; s.kid = k.id;
  s.q = [{ x: to.x, y: to.y, f: () => { s.carry = false; moving.delete(k.id); boxes(); paint(); } }, was ? { x: s.hx, y: s.hy, f: () => seat(s, P().agents.find(a => a.id === k.from)?.status === 'working') } : { x: s.rx, y: s.ry }];
  moving.add(k.id); paint();
}
const moving = new Set();

function paint() {
  const p = P();
  for (const a of p.agents) { const s = sim[a.id]; if (!s) continue;
    const walk = s.q.length > 0, on = s.seated && a.status === 'working';
    s.el.className = ['ag', 'st-' + a.status, walk ? 'walk' : '', s.seated ? 'sit' : '', on ? 'work' : '', s.carry ? 'carry' : '', selected === a.id ? 'sel' : '', selected && selected !== a.id && !linked(a.id) ? 'dim' : ''].join(' ');
    $('i', s.el).textContent = a.status === 'working' ? (activity(S.v.usage[a.id]?.now) || '') : a.status === 'blocked' ? t('st_blocked') : a.status === 'hiring' ? t('st_hiring') : '';
    const sl = $('#f-' + a.id), sb = $('#sl-' + a.id); if (sl) { sl.classList.toggle('on', on); sl.classList.toggle('dim', !!selected && selected !== a.id && !linked(a.id)); sb.classList.toggle('dim', sl.classList.contains('dim')); } }
}

// ---------------------------------------------------------------- parcels
function boxes() {
  const p = P(), by = {};
  for (const k of p.packages) if (k.to !== 'you' && k.open && !moving.has(k.id) && home[k.to]) (by[k.to] = by[k.to] || []).push(k);
  let h = '';
  for (const [id, list] of Object.entries(by)) { const o = home[id];
    list.slice(-4).forEach((k, i) => { h += `<button class="pk" data-pk="${k.id}" style="left:${o.x - 34 + (i % 2) * 13}px;top:${o.y - 15 - Math.floor(i / 2) * 15 - (i % 2) * 2}px;--c:${colorOf(agent(k.from))}" title="${esc(k.title)}"><svg>${parcel(k.report || k.files.every(f => f.kind === 'doc'))}</svg></button>`; });
    if (list.length > 4) h += `<span class="pkn" style="left:${o.x - 12}px;top:${o.y - 52}px">+${list.length - 4}</span>`; }
  const lb = $('#lbox'); if (lb.dataset.h !== h) { lb.dataset.h = h; lb.innerHTML = h; }
  const mine = p.packages.filter(k => k.to === 'you' && !moving.has(k.id)).slice(-6).reverse();
  const th = mine.map(k => { const f = k.files.find(x => x.kind === 'image'), a = agent(k.from);
    return `<button class="card ${k.open ? 'new' : ''} ${k.verdict || ''}" data-pk="${k.id}" style="--c:${colorOf(a)}">${f ? `<img src="${fileURL(f.path)}" alt="" loading="lazy">` : `<span class="ph">${icon(k.report ? 'doc' : kindIcon(k.files[0]?.kind), 22)}</span>`}<b>${esc(k.title)}</b><em>${esc(a?.name || '')}</em></button>`; }).join('') || `<p class="soft">${t('nothingYet')}</p>`;
  const tr = $('#tray'); if (tr.dataset.h !== th) { tr.dataset.h = th; tr.innerHTML = th; }
}

// ---------------------------------------------------------------- who works with whom
function pairs(id) {
  const p = P(), out = {};
  const add = (other, dir, title) => { if (!other || other === id || other === 'you' || !home[other]) return; const o = out[other] = out[other] || { sent: 0, recv: 0, last: '' }; o[dir]++; o.last = title; };
  for (const k of p.packages) { if (k.from === id) add(k.to, 'sent', k.title); if (k.to === id) add(k.from, 'recv', k.title); }
  for (const x of p.tasks) for (const dep of x.after) { const d = p.tasks.find(y => y.id === dep); if (!d) continue; if (x.owner === id) add(d.owner, 'recv', d.title); if (d.owner === id) add(x.owner, 'sent', d.title); }
  return out;
}
let pairCache = {};
const linked = id => !!pairCache[id];
function links() {
  const svg = $('#links'); if (!svg) return;
  if (!selected || !home[selected]) { pairCache = {}; svg.innerHTML = ''; return; }
  pairCache = pairs(selected); const a = home[selected]; let h = '';
  for (const [id, o] of Object.entries(pairCache)) { const b = home[id], mx = (a.x + b.x) / 2, my = (a.y + b.y) / 2, dx = b.x - a.x, dy = b.y - a.y, d = Math.hypot(dx, dy) || 1, bend = Math.min(140, d * .28);
    const path = `M${a.x},${a.y - 46} Q${mx - dy / d * bend},${my - 46 + dx / d * bend} ${b.x},${b.y - 46}`;
    const tip = [o.sent ? t('sent3', o.sent, who(id)) : '', o.recv ? t('recv3', o.recv, who(id)) : '', t('lastOne', o.last)].filter(Boolean).join(' · ');
    h += `<g class="lk" style="--c:${colorOf(agent(id))}"><path class="hit" d="${path}" data-tip="${esc(tip)}"/><path class="ln ${o.sent && !o.recv ? 'out' : o.recv && !o.sent ? 'in' : ''}" d="${path}" style="stroke-width:${Math.min(2 + (o.sent + o.recv) * .7, 6)}"/></g>`; }
  svg.innerHTML = h; paint();
}

// ---------------------------------------------------------------- time
let last = performance.now();
function frame(now) {
  const dt = Math.min((now - last) / 1000, .1); last = now;
  if (S.v && P().stage === 'ready') for (const a of P().agents) { const s = sim[a.id]; if (!s) continue;
    if (s.q.length) { const g = s.q[0], dx = g.x - s.x, dy = g.y - s.y, d = Math.hypot(dx, dy), sp = (s.carry ? 120 : 170) * dt * (prefs.motion ? 1 : 40);
      if (d <= sp) { s.x = g.x; s.y = g.y; s.q.shift(); g.f && g.f(); if (!s.q.length) paint(); } else { s.x += dx / d * sp; s.y += dy / d * sp; if (Math.abs(dx) > 3) s.face = dx < 0 ? -1 : 1; if (!s.el.classList.contains('walk')) paint(); }
      place(s);
    } else if (!s.seated && prefs.motion && a.status !== 'hiring') { s.wait -= dt;
      if (s.wait <= 0) { s.wait = 5 + Math.random() * 9; s.q = [{ x: s.rx + (Math.random() - .6) * 46, y: s.ry + (Math.random() - .3) * 30 }]; } } }
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);

// ---------------------------------------------------------------- camera
function cam() { const c = $('#cam'); if (c) c.style.transform = `translate(${view.x}px,${view.y}px) scale(${view.k})`; }
export function fit() { const dock = Math.max($('.dock')?.offsetHeight || 0, 60), w = innerWidth - (selected ? 460 : 0), h = innerHeight - 130 - dock; view.k = Math.min(w * .94 / bounds.w, h / bounds.h, 1.150); view.x = (w - bounds.w * view.k) / 2; view.y = 84 + (h - bounds.h * view.k) / 2; cam(); }
export function zoom(f, cx = innerWidth / 2, cy = innerHeight / 2) { const k = Math.max(.25, Math.min(2.400, view.k * f)); view.x = cx - (cx - view.x) * k / view.k; view.y = cy - (cy - view.y) * k / view.k; view.k = k; cam(); }
export function focus(id) { const s = sim[id]; if (!s) return; const k = Math.max(view.k, .9), tx = (innerWidth - 460) / 2 - s.hx * k, ty = innerHeight / 2 - s.hy * k, x0 = view.x, y0 = view.y, k0 = view.k, t0 = performance.now();
  (function step(n) { const q = Math.min((n - t0) / 480, 1), e = 1 - Math.pow(1 - q, 3); view.x = x0 + (tx - x0) * e; view.y = y0 + (ty - y0) * e; view.k = k0 + (k - k0) * e; cam(); if (q < 1) requestAnimationFrame(step); })(t0); }

export function mount(w) {
  let drag = null, moved = false;
  w.addEventListener('pointerdown', e => { if (e.target.closest('[contenteditable],.sw')) return; drag = { x: e.clientX, y: e.clientY, vx: view.x, vy: view.y }; moved = false; });
  addEventListener('pointermove', e => { if (!drag) return; const dx = e.clientX - drag.x, dy = e.clientY - drag.y; if (Math.abs(dx) + Math.abs(dy) > 5) { moved = true; w.classList.add('drag'); } if (moved) { view.x = drag.vx + dx; view.y = drag.vy + dy; cam(); } });
  addEventListener('pointerup', () => { drag = null; w.classList.remove('drag'); });
  w.addEventListener('wheel', e => { e.preventDefault(); if (e.ctrlKey || Math.abs(e.deltaY) >= 50 && !e.shiftKey && !e.deltaX) zoom(e.deltaY < 0 ? 1.120 : .890, e.clientX, e.clientY); else { view.x -= e.deltaX; view.y -= e.deltaY; cam(); } }, { passive: false });
  w.addEventListener('click', e => {
    if (moved) return;
    const g = e.target.closest('.ag'), k = e.target.closest('[data-pk]'), add = e.target.closest('[data-add]'), dot = e.target.closest('button.zdot'), sw = e.target.closest('.sw');
    if (sw) { act('cat', { id: sw.closest('.zone').dataset.cat, color: sw.dataset.c }); return $('.swatches')?.remove(); }
    $('.swatches')?.remove();
    if (g) return hooks.agent(g.dataset.id);
    if (k) return hooks.pack(k.dataset.pk);
    if (add) return hooks.hire(add.dataset.add, add);
    if (dot && !S.readonly) { const z = dot.closest('.zone'); z.querySelector('header').append(el(`<div class="swatches">${PALETTE.map(c => `<button class="sw" data-c="${c}" style="background:${c}" aria-label="${c}"></button>`).join('')}</div>`)); return; }
    if (!e.target.closest('[contenteditable]')) hooks.bg();
  });
  // Category titles are edited in place: click, type, leave.
  w.addEventListener('keydown', e => { if (e.target.dataset?.edit && (e.key === 'Enter' || e.key === 'Escape')) { e.preventDefault(); if (e.key === 'Escape') e.target.textContent = e.target.dataset.was; e.target.blur(); } });
  w.addEventListener('focusin', e => { if (e.target.dataset?.edit) e.target.dataset.was = e.target.textContent; });
  w.addEventListener('focusout', e => { const n = e.target; if (!n.dataset?.edit) return; const v = n.textContent.trim(), id = n.closest('.zone').dataset.cat;
    if (v === n.dataset.was) return; if (n.dataset.edit === 'name') { if (!v) return n.textContent = n.dataset.was; act('cat', { id, name: v }); } else act('cat', { id, blurb: v }); });
  const tip = $('#tip');
  w.addEventListener('mousemove', e => { const h = e.target.closest('[data-tip]'); if (!h || drag) return tip.classList.remove('on'); tip.textContent = h.dataset.tip; tip.style.left = Math.min(e.clientX + 14, innerWidth - 330) + 'px'; tip.style.top = e.clientY + 16 + 'px'; tip.classList.add('on'); });
  w.addEventListener('mouseleave', () => tip.classList.remove('on'));
  addEventListener('resize', () => { if (!selected) fit(); });
}
export const reset = () => { sig = ''; sim = {}; landed = null; selected = null; moving.clear(); };
