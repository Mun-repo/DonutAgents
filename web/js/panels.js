// Everything that opens over the floor: an agent, a delivery, the roadmap, the library, usage, notifications, settings.
import { $, $$, el, esc, S, P, t, act, get, post, del, agent, cat, colorOf, who, tokens, totalTokens, savedTokens, savedPct, num, dur, hm, ago, size, base, rel, kindOf, md, fileURL, activity, prefs, setPref, toast } from './core.js';
import { icon, avatar, kindIcon, logo } from './art.js';
import { hireForm, submitHire } from './setup.js';
import * as world from './world.js';

let sheet = null, modal = null, pop = null, to = 'all', lastHTML = {}, text = {}, libTab = 'all', ntab = 'notifs';
const busy = root => root && root.contains(document.activeElement) && /INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName) || root?.querySelector('[contenteditable]:focus');
function put(node, key, html) { if (!node || lastHTML[key] === html || busy(node)) return false; lastHTML[key] = html; const y = node.querySelector('.scroll')?.scrollTop; node.innerHTML = html; if (y) node.querySelector('.scroll').scrollTop = y; return true; }

// ---------------------------------------------------------------- frame of the workspace
export function shell() {
  $('#app').innerHTML = `<div class="ws"><div id="world"><div id="cam"></div></div>
    <header class="bar"><button class="mark" data-pop="settings" aria-label="${t('settings')}"></button><div class="proj"></div><button class="phase" data-pop="roadmap"></button><div class="stats"></div>
      <div class="tools2"><button class="ib" data-pop="notifs" aria-label="${t('notifs')}">${icon('bell')}<i class="dotn"></i></button><button class="ib" data-modal="library" aria-label="${t('library')}">${icon('grid')}</button><button class="ib" data-pop="settings" aria-label="${t('settings')}">${icon('more')}</button></div></header>
    <div class="zoomer"><button data-z="1.25" aria-label="${t('zoomIn')}">${icon('plus', 16)}</button><button data-z="0.8" aria-label="${t('zoomOut')}">${icon('minus', 16)}</button><button data-z="0" aria-label="${t('fit')}">${icon('fit', 16)}</button></div>
    <div class="dock"><div id="ask"></div><div id="said"></div><form class="composer"><button type="button" class="towho" data-pop="to"></button><textarea rows="1" id="msg"></textarea><button class="go" aria-label="${t('send')}">${icon('up', 18)}</button></form></div>
    <aside class="sheet" id="sheet"></aside><div class="pop" id="pop"></div><div id="tip"></div></div>`;
  world.mount($('#world'));
  world.setHooks({ agent: openAgent, pack: openPack, hire: openHire, bg: () => { closePop(); if (sheet) closeSheet(); } });
  const ws = $('.ws');
  ws.addEventListener('click', onClick); ws.addEventListener('change', onChange); ws.addEventListener('submit', onSubmit); ws.addEventListener('input', onInput);
  $('#msg').addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); $('.composer').requestSubmit(); } });
  lastHTML = {};
}

export function render(app) {
  const p = P(), ph = p.roadmap.findIndex(r => r.status === 'doing'), cur = p.roadmap[ph];
  const lk = S.v.link.state, working = p.agents.filter(a => a.status === 'working' && a.id !== 'director').length;
  put($('.mark'), 'mark', logo(24));
  put($('.proj'), 'proj', `<b>${esc(p.name)}</b><span class="lk ${lk}" title="${lk === 'away' ? t('awayHint') : ''}"><i></i>${t(lk)}${p.paused ? ' · ' + t('paused') : ''}</span>`);
  put($('.phase'), 'phase', `<span class="pn">${cur ? `${ph + 1} / ${p.roadmap.length} · ${esc(cur.title)}` : t(p.roadmap.length && p.roadmap.every(r => r.status === 'done') ? 'phDone' : 'noPhase')}</span><span class="pf">${esc(p.focus || cur?.goal || p.idea)}</span>${icon('road', 18)}`);
  const sv = savedTokens();
  put($('.stats'), 'stats', `<button class="stat" data-modal="usage"><b>${num(totalTokens())}</b><span>${t('tokens')}</span></button>${sv ? `<button class="stat save" data-modal="usage" data-tip="${t('savedTip')}"><b>${num(sv)}</b><span>${t('savedShort')}</span></button>` : ''}<span class="stat"><b>${dur(p.activeSeconds || 0)}</b><span>${t('time')}</span></span><span class="stat"><b>${working}</b><span>${t('atWork')}</span></span>${app?.update ? `<button class="stat upd" data-do="update"><b>${icon('dl', 14)}</b><span>${app.update.version}</span></button>` : ''}`);
  const unread = S.v.events.filter(e => e.notify && e.t > (p.seen || '')).length; $('.dotn').textContent = unread || ''; $('.dotn').classList.toggle('on', unread > 0);
  put($('.towho'), 'to', `<span>${esc(to === 'all' ? t('team') : who(to))}</span>${icon('down', 12)}`);
  $('#msg').placeholder = to === 'all' ? t('phMsg') : t('phMsgTo', who(to));
  const said = S.v.events.filter(e => e.kind === 'say').at(-1), fresh = said && Date.now() - new Date(said.t) < 90000;
  put($('#said'), 'said', fresh ? `<div class="said" style="--c:${colorOf(agent(said.agent))}">${avatar(agent(said.agent)?.hat, colorOf(agent(said.agent)), 22)}<p><b>${esc(who(said.agent))}</b> ${esc(said.text)}</p></div>` : '');
  drawAsk(); if (sheet) drawAgent(); if (pop) drawPop(); if (modal) drawModal();
  document.body.classList.toggle('ro', S.readonly);
}

function drawAsk() {
  const k = P().asks.find(a => !a.answer); if (!k) return put($('#ask'), 'ask', '');
  const a = agent(k.from), imgs = k.options.some(o => o.image);
  put($('#ask'), 'ask', `<form class="askc" data-ask="${k.id}" style="--c:${colorOf(a)}"><header>${avatar(a?.hat, colorOf(a), 26)}<span>${t('asks', esc(who(k.from)))}</span></header><h3>${esc(k.q)}</h3>
    <div class="aopts ${imgs ? 'pics' : ''}">${k.options.map(o => `<button type="button" data-ans="${esc(o.label)}">${o.image ? `<img src="${fileURL(o.image)}" alt="">` : ''}<b>${esc(o.label)}</b>${o.detail ? `<em>${esc(o.detail)}</em>` : ''}</button>`).join('')}</div>
    <div class="field"><input name="text" placeholder="${t('phAnswer')}"><button class="go" aria-label="${t('answer')}">${icon('up', 16)}</button></div></form>`);
}

// ---------------------------------------------------------------- an agent
export function openAgent(id) { closePop(); sheet = id; lastHTML.sheet = null; $('#sheet').classList.add('on'); world.select(id); world.focus(id); drawAgent(); }
export function closeSheet() { sheet = null; $('#sheet').classList.remove('on'); world.select(null); world.fit(); }
const spark = series => { const k = Object.keys(series).sort().slice(-24), v = k.map(x => series[x]), m = Math.max(...v, 1); return `<svg class="spark" viewBox="0 0 ${Math.max(k.length, 1) * 8} 30" preserveAspectRatio="none">${v.map((x, i) => `<rect x="${i * 8 + 1}" y="${30 - Math.max(x / m * 28, 1.500)}" width="6" height="${Math.max(x / m * 28, 1.500)}" rx="2"/>`).join('')}</svg>`; };
const stepList = x => x.steps.length ? `<ol class="steps">${x.steps.map(s => `<li class="${s.done ? 'done' : ''}"><i>${s.done ? icon('check', 12) : ''}</i>${esc(s.t)}</li>`).join('')}</ol>` : '';
const packRow = k => `<button class="prow" data-pk="${k.id}"><span class="pi">${icon(k.report ? 'doc' : kindIcon(k.files[0]?.kind), 18)}</span><span><b>${esc(k.title)}</b><em>${t('toWho', esc(who(k.to)))} · ${ago(k.t)}${k.files.length > 1 ? ' · ' + t('files', k.files.length) : ''}</em></span>${k.verdict ? `<i class="vd ${k.verdict}">${t(k.verdict === 'yes' ? 'approved' : 'redoAsked')}</i>` : ''}</button>`;

function drawAgent() {
  const a = agent(sheet); if (!a) return closeSheet();
  const p = P(), c = cat(a.category), u = S.v.usage[a.id], tk = tokens(a.id), tot = totalTokens() || 1, isDir = a.model === 'session';
  const ts = p.tasks.filter(x => x.owner === a.id), doing = ts.find(x => x.status === 'doing'), now = a.status === 'working' ? activity(u?.now) : '';
  const packs = p.packages.filter(k => k.from === a.id).reverse(), inPack = new Set(packs.flatMap(k => k.files.map(f => f.path)));
  const made = (u?.made || []).map(rel).filter(x => x && !inPack.has(x) && !x.startsWith('.donut/')).reverse().slice(0, 12);
  const pairs = {}; for (const k of p.packages) { const o = k.from === a.id ? k.to : k.to === a.id ? k.from : null; if (o && o !== 'you' && o !== a.id) pairs[o] = (pairs[o] || 0) + 1; }
  const ev = [...(u?.trail || []).map(x => ({ t: x.t, text: activity(x) })), ...S.v.events.filter(e => e.agent === a.id && e.kind !== 'step').map(e => ({ t: e.t, text: e.text, strong: 1 }))].sort((x, y) => x.t < y.t ? 1 : -1).slice(0, 30);
  const order = ['doing', 'blocked', 'review', 'todo', 'done'];
  put($('#sheet'), 'sheet', `<div class="scroll" style="--c:${c.color}">
    <header class="ah"><div class="avw">${avatar(a.hat, c.color, 64)}</div><div><h2 contenteditable="plaintext-only" spellcheck="false" data-aedit="name">${esc(a.name)}</h2><p contenteditable="plaintext-only" spellcheck="false" data-aedit="role">${esc(a.role)}</p>
      <span class="chipc"><i></i>${esc(c.name)}</span><span class="badge st-${a.status}">${t('st_' + a.status)}</span></div><button class="ib x" data-do="close-sheet" aria-label="${t('close')}">${icon('x', 16)}</button></header>
    <p class="about" contenteditable="plaintext-only" spellcheck="false" data-aedit="about">${esc(a.about)}</p>
    <div class="ctl">${isDir ? `<span class="soft">${t('session')}</span>` : `<label>${t('model')}<select data-set="model">${[['auto', t('auto')], ['haiku', 'Haiku'], ['sonnet', 'Sonnet'], ['opus', 'Opus'], ['fable', 'Fable']].map(([v, n]) => `<option value="${v}" ${(a.pinned ? a.model : 'auto') === v ? 'selected' : ''}>${n}${v === 'auto' ? ' · ' + a.model[0].toUpperCase() + a.model.slice(1) : ''}</option>`).join('')}</select></label>
      <label>${t('effort')}<select data-set="effort" ${a.model === 'haiku' ? 'disabled' : ''}>${['low', 'medium', 'high', 'xhigh', 'max'].map(v => `<option value="${v}" ${a.effort === v ? 'selected' : ''}>${t('e_' + v)}</option>`).join('')}</select></label>`}
      <button class="btn sm" data-do="write-to">${icon('chat', 15)}${t('writeTo')}</button></div>
    <h4>${t('rightNow')}</h4>
    <div class="nowc ${a.status}">${now ? `<p class="live"><i></i>${esc(now)}</p>` : ''}${doing ? `<b>${esc(doing.title)}</b>${stepList(doing)}` : a.status === 'blocked' ? `<p class="warn">${esc(a.note || '')}</p>` : now ? '' : `<p class="soft">${t('nothingNow')}</p>`}</div>
    <h4>${t('tasks')}<span>${ts.filter(x => x.status === 'done').length} / ${ts.length}</span></h4>
    ${ts.slice().sort((x, y) => order.indexOf(x.status) - order.indexOf(y.status)).map(x => `<details class="task ${x.status}"><summary><i class="td"></i><span>${esc(x.title)}</span><em>${t('ts_' + x.status)}${x.tokens ? ' · ' + num(x.tokens) : ''}</em></summary>${x.detail ? `<p>${esc(x.detail)}</p>` : ''}${x.accept ? `<p class="soft">${icon('check', 12)} ${esc(x.accept)}</p>` : ''}${x.note ? `<p class="warn">${esc(x.note)}</p>` : ''}${x.status !== 'doing' ? stepList(x) : ''}</details>`).join('') || `<p class="soft">${t('noTask')}</p>`}
    <h4>${t('made')}<span>${packs.length || ''}</span></h4>
    ${packs.map(packRow).join('')}${made.map(f => `<button class="prow file" data-file="${esc(f)}"><span class="pi">${icon(kindIcon(kindOf(f)), 18)}</span><span><b>${esc(base(f))}</b><em>${esc(f)}</em></span></button>`).join('') || (packs.length ? '' : `<p class="soft">${t('noMade')}</p>`)}
    <h4>${t('skills')}</h4>
    <div class="skills">${a.skills.map(s => `<button class="skill" data-skill="${esc(s.file)}"><b>${esc(s.name)}</b><em>${esc(s.description)}</em></button>`).join('')}${isDir ? '' : `<button class="skill addk" data-do="skill-add">${icon('plus', 16)}${t('newSkill')}</button>`}</div>
    ${Object.keys(pairs).length ? `<h4>${t('works')}</h4><div class="pairs">${Object.entries(pairs).map(([id, n]) => `<button data-agent="${id}" style="--c:${colorOf(agent(id))}">${avatar(agent(id)?.hat, colorOf(agent(id)), 24)}<b>${esc(who(id))}</b><em>${n}</em></button>`).join('')}</div>` : ''}
    <h4>${t('usage')}</h4>
    <div class="usec">${u ? `<div><b>${num(tk)}</b><span>${t('tokens')} · ${Math.round(tk / tot * 100)} %</span></div>${spark(u.series)}<p class="soft">${esc(u.model || '')} · ${t('calls', u.calls)} · ${t('cached', num(u.cache))}</p>` : `<p class="soft">${t('noUsage')}</p>`}</div>
    <h4>${t('activity')}</h4><div class="trail">${ev.map(e => `<p class="${e.strong ? 'strong' : ''}"><time>${hm(e.t)}</time>${esc(e.text)}</p>`).join('') || `<p class="soft">${t('nothingYet')}</p>`}</div>
    ${a.core ? '' : `<button class="btn ghost danger sm" data-do="remove-agent">${icon('trash', 14)}${t('removeAgent')}</button>`}</div>`);
}

// ---------------------------------------------------------------- viewer: a delivery, a file, a skill
export function openPack(id, i = 0) { const k = P().packages.find(x => x.id === id); if (!k) return; modal = { kind: 'pack', id, i }; if (k.to === 'you' && k.open) act('opened', { id }); showModal(); }
export function openFile(path) { modal = { kind: 'file', path }; showModal(); }
export function openSkill(aid, file) { modal = { kind: 'skill', aid, file, edit: false }; showModal(); }
function showModal() { closePop(); let m = $('#modal'); if (!m) { m = el('<div id="modal"><div class="mbox"></div></div>'); $('.ws').append(m); m.addEventListener('mousedown', e => { if (e.target === m) closeModal(); }); } lastHTML.modal = null; text = {}; requestAnimationFrame(() => m.classList.add('on')); drawModal(); }
export function closeModal() { const m = $('#modal'); modal = null; if (m) { m.classList.remove('on'); setTimeout(() => !modal && m.remove(), 220); } }

async function load(path) { if (text[path] === undefined) { text[path] = null; try { text[path] = await (await fetch(fileURL(path))).text(); } catch (e) { text[path] = ''; } lastHTML.modal = null; drawModal(); } return text[path]; }
function csv(src, sep) { const rows = src.trim().split(/\r?\n/).slice(0, 400).map(l => { const out = []; let cur = '', q = false; for (const ch of l) { if (ch === '"') q = !q; else if (ch === sep && !q) { out.push(cur); cur = ''; } else cur += ch; } out.push(cur); return out; });
  return `<div class="tw"><table><thead><tr>${(rows[0] || []).map(c => `<th>${esc(c)}</th>`).join('')}</tr></thead><tbody>${rows.slice(1).map(r => `<tr>${r.map(c => `<td>${esc(c)}</td>`).join('')}</tr>`).join('')}</tbody></table></div>`; }
function view(f) {
  const u = fileURL(f.path), k = f.kind || kindOf(f.path), dir = f.path.split('/').slice(0, -1).join('/');
  if (k === 'image') return `<div class="vimg"><img src="${u}" alt="${esc(base(f.path))}" data-do="zoom"></div>`;
  if (k === 'video') return `<div class="vmedia"><video src="${u}" controls playsinline></video></div>`;
  if (k === 'audio') return `<div class="vmedia"><div class="disc">${icon('audio', 44)}</div><audio src="${u}" controls></audio></div>`;
  if (k === 'pdf') return `<iframe class="vframe" src="${u}" title="${esc(base(f.path))}"></iframe>`;
  if (k === 'html') return `<iframe class="vframe white" sandbox="allow-scripts" src="${u}" title="${esc(base(f.path))}"></iframe>`;
  if (k === 'doc' || k === 'code' || k === 'table') { const s = text[f.path]; if (s === undefined) { load(f.path); return `<div class="vload"><span class="pulse3"><i></i><i></i><i></i></span></div>`; } if (s === null) return `<div class="vload"><span class="pulse3"><i></i><i></i><i></i></span></div>`;
    if (k === 'table') return `<article class="doc wide">${csv(s, f.path.endsWith('.tsv') ? '\t' : s.split('\n')[0].split(';').length > s.split('\n')[0].split(',').length ? ';' : ',')}</article>`;
    if (/\.md$/i.test(f.path)) return `<article class="doc">${md(s, dir)}</article>`;
    if (k === 'doc') return `<article class="doc"><p class="plain">${esc(s)}</p></article>`;
    return `<pre class="codev">${esc(s.slice(0, 400000)).split('\n').map(l => `<span>${l || ' '}</span>`).join('\n')}</pre>`; }
  return `<div class="vnone"><span>${icon(kindIcon(k), 40)}</span><p>${t('noPreview')}</p><a class="btn" href="${u}?download=1">${icon('dl', 16)}${t('download')} · ${size(f.size || 0)}</a></div>`;
}
function drawModal() {
  const box = $('#modal .mbox'); if (!box || !modal) return; const p = P(); let h = '';
  if (modal.kind === 'pack' || modal.kind === 'file') {
    const k = modal.kind === 'pack' ? p.packages.find(x => x.id === modal.id) : { title: base(modal.path), files: [{ path: modal.path, kind: kindOf(modal.path) }], from: '', to: '' };
    if (!k) return closeModal(); const f = k.files[Math.min(modal.i || 0, k.files.length - 1)], a = agent(k.from), judge = k.to === 'you' && !k.verdict && !S.readonly;
    h = `<header class="mh" style="--c:${colorOf(a)}">${a ? avatar(a.hat, colorOf(a), 34) : ''}<div><h2>${esc(k.title)}</h2><p>${a ? `${t('from', esc(a.name))} ${t('toWho', esc(who(k.to)))} · ${ago(k.t)}` : esc(modal.path)}${k.report ? ' · ' + t('report') : ''}</p></div>
        ${f ? `<a class="ib" href="${fileURL(f.path)}?download=1" aria-label="${t('download')}">${icon('dl')}</a>` : ''}<button class="ib" data-do="close-modal" aria-label="${t('close')}">${icon('x')}</button></header>
      <div class="mb ${k.files.length > 1 ? 'side' : ''}">${k.files.length > 1 ? `<nav class="flist scroll">${k.files.map((x, i) => `<button class="${x === f ? 'on' : ''}" data-fi="${i}">${x.kind === 'image' ? `<img src="${fileURL(x.path)}" alt="" loading="lazy">` : `<span>${icon(kindIcon(x.kind), 18)}</span>`}<b>${esc(base(x.path))}</b></button>`).join('')}</nav>` : ''}
        <div class="vw scroll">${k.note ? `<p class="note">${esc(k.note)}</p>` : ''}${f ? view(f) : ''}</div></div>
      ${judge ? `<form class="mf judge"><input name="text" placeholder="${t('phRedo')}"><button type="submit" name="v" value="redo" class="btn ghost">${icon('redo', 15)}${t('redo')}</button><button type="submit" name="v" value="yes" class="btn">${icon('check', 15)}${t('approve')}</button></form>` : k.verdict ? `<footer class="mf"><span class="vd ${k.verdict}">${t(k.verdict === 'yes' ? 'approved' : 'redoAsked')}</span><span class="soft">${esc(k.feedback || '')}</span></footer>` : ''}`;
  }
  if (modal.kind === 'skill') {
    const a = agent(modal.aid); if (!a) return closeModal(); const s = a.skills.find(x => x.file === modal.file) || a.skills[0], key = 'skill:' + a.id + ':' + s?.file;
    if (s && text[key] === undefined) { text[key] = null; get(`/api/p/${S.id}/skill?agent=${a.id}&file=${encodeURIComponent(s.file)}`).then(r => { text[key] = r.text; lastHTML.modal = null; drawModal(); }).catch(() => text[key] = ''); }
    h = `<header class="mh" style="--c:${colorOf(a)}">${avatar(a.hat, colorOf(a), 34)}<div><h2>${esc(s?.name || '')}</h2><p>${t('skills')} · ${esc(a.name)}, ${esc(a.role)}</p></div>
        ${S.readonly ? '' : `<button class="btn sm ghost" data-do="skill-edit">${icon(modal.edit ? 'doc' : 'pen', 15)}${t(modal.edit ? 'preview' : 'edit')}</button>${modal.edit ? `<button class="btn sm" data-do="skill-save">${t('save')}</button>` : ''}`}<button class="ib" data-do="close-modal" aria-label="${t('close')}">${icon('x')}</button></header>
      <div class="mb side"><nav class="flist scroll text">${a.skills.map(x => `<button class="${x === s ? 'on' : ''}" data-sk="${esc(x.file)}"><b>${esc(x.name)}</b><em>${esc(x.description)}</em></button>`).join('')}</nav>
        <div class="vw scroll">${text[key] == null ? `<div class="vload"><span class="pulse3"><i></i><i></i><i></i></span></div>` : modal.edit ? `<textarea class="editor" id="sked" spellcheck="false">${esc(text[key])}</textarea>` : `<article class="doc">${md(text[key])}</article>`}</div></div>
      ${S.readonly ? '' : `<form class="mf comment"><input name="text" placeholder="${t('phComment')}"><button class="btn">${t('toWorkshop')}</button></form>`}`;
  }
  if (modal.kind === 'library') {
    const tabs = [['all', 'all'], ['reports', 'reports'], ['images', 'images'], ['docs', 'docs'], ['others', 'others']];
    const is = k => libTab === 'all' || (libTab === 'reports' ? k.report : libTab === 'images' ? k.files.some(f => f.kind === 'image') : libTab === 'docs' ? !k.report && k.files.some(f => ['doc', 'pdf', 'office', 'table'].includes(f.kind)) : !k.report && !k.files.some(f => ['image', 'doc', 'pdf', 'office', 'table'].includes(f.kind)));
    const list = p.packages.filter(is).reverse();
    h = `<header class="mh"><div><h2>${t('library')}</h2><p>${t('deliveries', p.packages.length)}</p></div><div class="seg">${tabs.map(([k, w]) => `<button class="${libTab === k ? 'on' : ''}" data-lib="${k}">${t(w)}</button>`).join('')}</div>
        ${S.readonly ? '' : `<a class="btn sm ghost" href="/api/p/${S.id}/export">${icon('dl', 15)}${t('exportZip')}</a>`}<button class="ib" data-do="close-modal" aria-label="${t('close')}">${icon('x')}</button></header>
      <div class="mb"><div class="vw scroll"><div class="gal">${list.map(k => { const f = k.files.find(x => x.kind === 'image'), a = agent(k.from); return `<button class="card" data-pk="${k.id}" style="--c:${colorOf(a)}">${f ? `<img src="${fileURL(f.path)}" alt="" loading="lazy">` : `<span class="ph">${icon(k.report ? 'doc' : kindIcon(k.files[0]?.kind), 26)}</span>`}<b>${esc(k.title)}</b><em>${esc(a?.name || '')} · ${ago(k.t)}</em></button>`; }).join('') || `<p class="soft">${t('nothingYet')}</p>`}</div></div></div>`;
  }
  if (modal.kind === 'usage') {
    const tot = totalTokens(), rows = p.agents.map(a => [a, tokens(a.id)]).filter(x => x[1]).sort((x, y) => y[1] - x[1]), max = rows[0]?.[1] || 1, all = {};
    for (const u of Object.values(S.v.usage)) for (const [k, v] of Object.entries(u.series)) all[k] = (all[k] || 0) + v;
    const costly = p.tasks.filter(x => x.tokens).sort((x, y) => y.tokens - x.tokens).slice(0, 6);
    const keys = Object.keys(all).sort().slice(-36), mx = Math.max(...keys.map(k => all[k]), 1);
    h = `<header class="mh"><div><h2>${t('usage')}</h2><p>${t('usageNote')}</p></div>${S.readonly ? '' : `<button class="btn sm ghost" data-do="trim" data-tip="${t('trimTip')}">${icon('bolt', 15)}${t('trim')}</button><button class="btn sm ghost" data-do="audit">${icon('bolt', 15)}${t('askSaver')}</button>`}<button class="ib" data-do="close-modal" aria-label="${t('close')}">${icon('x')}</button></header>
      <div class="mb"><div class="vw scroll pad">${tot ? `<div class="big3"><div><b>${num(tot)}</b><span>${t('tokens')}</span></div><div><b>${dur(p.activeSeconds || 0)}</b><span>${t('time')}</span></div><div><b>${p.packages.length}</b><span>${t('deliveries', '').trim()}</span></div>${savedTokens() ? `<div class="save" data-tip="${t('savedTip')}"><b>${num(savedTokens())}</b><span>${t('savedLong', savedPct())}</span></div>` : ''}</div>
        <h4>${t('overTime')}</h4><div class="tl">${keys.map(k => `<i style="height:${Math.max(all[k] / mx * 100, 2)}%" data-tip="${k.slice(11)} · ${num(all[k])}"></i>`).join('')}</div><div class="tlx"><span>${keys[0]?.slice(11) || ''}</span><span>${keys.at(-1)?.slice(11) || ''}</span></div>
        ${costly.length ? `<h4>${t('costly')}</h4>${costly.map(x => { const a = agent(x.owner); return `<div class="urow" style="--c:${colorOf(a)}">${avatar(a?.hat, colorOf(a), 28)}<span><b>${esc(x.title)}</b><em>${esc(x.id)} · ${esc(a?.name || x.owner)} · ${t('ts_' + x.status)}</em></span><div class="ub"><i style="width:${x.tokens / costly[0].tokens * 100}%"></i></div><b class="un">${num(x.tokens)}</b><em class="up"></em></div>`; }).join('')}` : ''}
        <h4>${t('perAgent')}</h4>${rows.map(([a, n]) => { const u = S.v.usage[a.id]; return `<button class="urow" data-agent="${a.id}" style="--c:${colorOf(a)}">${avatar(a.hat, colorOf(a), 28)}<span><b>${esc(a.name)}</b><em>${esc(a.role)} · ${esc(u.model.replace('claude-', ''))}${u.base ? ` · <span class="${u.base > 40000 ? 'warn' : ''}" data-tip="${t('baseTip')}">${t('baseK', Math.round(u.base / 1000))}</span>` : ''}${u.ctx ? ` · <span class="${u.ctx > 90000 ? 'warn' : ''}" data-tip="${t('ctxTip')}">${t('ctxK', Math.round(u.ctx / 1000))}</span>` : ''}${u.saved ? ` · <span class="ok" data-tip="${t('savedTip')}">${t('savedK', num(u.saved))}</span>` : ''}</em></span><div class="ub"><i style="width:${n / max * 100}%"></i></div><b class="un">${num(n)}</b><em class="up">${Math.round(n / tot * 100)} %</em></button>`; }).join('')}` : `<p class="soft">${t('noUsage')}</p>`}</div></div>`;
  }
  if (lastHTML.modal === h || busy(box)) return; lastHTML.modal = h;
  const y = $('.vw', box)?.scrollTop, keep = modal._k === (modal.id || modal.file || modal.kind) + ':' + (modal.i || 0); modal._k = (modal.id || modal.file || modal.kind) + ':' + (modal.i || 0);
  box.className = 'mbox ' + modal.kind; box.innerHTML = h; if (keep && y) $('.vw', box).scrollTop = y;
}

// ---------------------------------------------------------------- popovers
function openPop(kind, anchor) { if (pop?.kind === kind) return closePop(); pop = { kind }; lastHTML.pop = null; const n = $('#pop'), r = anchor.getBoundingClientRect(); n.className = 'pop on ' + kind;
  n.style.cssText = kind === 'to' ? `left:${r.left}px;bottom:${innerHeight - r.top + 10}px` : kind === 'roadmap' ? `left:${Math.max(16, r.left + r.width / 2 - 230)}px;top:${r.bottom + 10}px` : kind === 'hire' ? `left:${Math.min(r.left, innerWidth - 480)}px;top:${Math.min(r.bottom + 8, innerHeight - 400)}px` : kind === 'settings' && anchor.classList.contains('mark') ? `left:16px;top:${r.bottom + 10}px` : `right:16px;top:${r.bottom + 10}px`;
  drawPop(); if (kind === 'notifs') act('seen'); }
function closePop() { pop = null; const n = $('#pop'); if (n) n.className = 'pop'; }
function openHire(c, anchor) { pop = null; openPop('hire', anchor); pop.cat = c; lastHTML.pop = null; drawPop(); $('#pop [data-auto]')?.focus(); }
const sw = (k, on, label, sub = '') => `<label class="setr"><span>${label}${sub ? `<em>${sub}</em>` : ''}</span><input type="checkbox" class="swt" data-pref="${k}" ${on ? 'checked' : ''}></label>`;
const segm = (k, cur, opts) => `<div class="seg">${opts.map(([v, n]) => `<button class="${cur === v ? 'on' : ''}" data-seg="${k}" data-v="${v}">${n}</button>`).join('')}</div>`;
function drawPop() {
  const n = $('#pop'), p = P(); let h = '';
  if (pop.kind === 'roadmap') h = `<h3>${t('roadmap')}</h3><div class="road scroll">${p.roadmap.map((r, i) => `<div class="rp ${r.status}"><i>${r.status === 'done' ? icon('check', 13) : i + 1}</i><div><b>${esc(r.title)}</b><em>${t(r.status === 'done' ? 'phDone' : r.status === 'doing' ? 'phNow' : '') === '' ? '' : `<span>${r.status === 'done' ? t('phDone') : r.status === 'doing' ? t('phNow') : ''}</span>`}${esc(r.goal || '')}</em>${r.status !== 'todo' && (r.steps || []).length ? `<ul>${r.steps.map(s => `<li class="${s.done ? 'done' : ''}">${esc(s.t)}</li>`).join('')}</ul>` : ''}${r.status === 'doing' && p.focus ? `<p class="focus">${icon('next', 12)}${esc(p.focus)}</p>` : ''}</div></div>`).join('') || `<p class="soft">${t('noPhase')}</p>`}<div class="rp fade"><i></i><div><em>${t('later')}</em></div></div></div>`;
  if (pop.kind === 'to') h = `<div class="scroll"><button class="mi ${to === 'all' ? 'on' : ''}" data-to="all"><b>${t('team')}</b></button>${p.categories.map(c => { const as = p.agents.filter(a => a.category === c.id && a.model !== 'session'); return as.length ? `<h6 style="--c:${c.color}"><i></i>${esc(c.name)}</h6>` + as.map(a => `<button class="mi ${to === a.id ? 'on' : ''}" data-to="${a.id}">${avatar(a.hat, c.color, 20)}<b>${esc(a.name)}</b><em>${esc(a.role)}</em></button>`).join('') : ''; }).join('')}</div>`;
  if (pop.kind === 'hire') h = `<h3>${t('addAgent')}</h3>${hireForm(pop.cat)}`;
  if (pop.kind === 'notifs') { const ev = (ntab === 'notifs' ? S.v.events.filter(e => e.notify) : S.v.events.filter(e => e.kind !== 'step')).slice(-60).reverse();
    h = `<div class="seg wide">${[['notifs', t('notifs')], ['journal', t('journal')]].map(([k, w]) => `<button class="${ntab === k ? 'on' : ''}" data-ntab="${k}">${w}</button>`).join('')}</div><div class="scroll evs">${ev.map(e => { const a = agent(e.agent), title = ntab === 'notifs' && e.kind !== 'say' ? t('n_' + e.kind, esc(a?.name || '')) : esc(e.agent === 'you' ? t('you') : a?.name || (e.kind === 'you' ? t('you') : ''));
      return `<button class="ev k-${e.kind}" ${e.ref?.startsWith('P') ? `data-pk="${e.ref}"` : e.agent && a ? `data-agent="${a.id}"` : ''} style="--c:${colorOf(a)}">${a ? avatar(a.hat, colorOf(a), 24) : '<span class="av"></span>'}<span><b>${e.kind === 'you' ? t('you') + (a ? ' → ' + esc(a.name) : '') : title}</b><em>${esc(e.text)}</em></span><time>${ago(e.t)}</time></button>`; }).join('') || `<p class="soft">${t('noNotif')}</p>`}</div>`; }
  if (pop.kind === 'settings') { const app = S.app || {}, pr = app.prefs || {};
    h = `<div class="scroll"><div class="setr"><span>${t('theme')}</span>${segm('theme', prefs.theme, [['light', t('light')], ['dark', t('dark')], ['system', t('system')]])}</div>
      <div class="setr"><span>${t('language')}</span>${segm('lang', S.lang, [['fr', 'Français'], ['en', 'English']])}</div>
      ${sw('names', prefs.names, t('names2'))}${sw('motion', prefs.motion, t('motion'))}${sw('notify', prefs.notify && Notification?.permission === 'granted', t('desktopNotif'), t('desktopSub'))}
      ${S.readonly ? '' : `<div class="setr col"><span>${t('power')}<em>${t('u' + p.usage)} · ${t('ud' + p.usage)}</em></span><input type="range" min="0" max="4" step="1" value="${p.usage}" data-set="usage"></div>
      <button class="mi" data-do="pause">${icon(p.paused ? 'play' : 'pause', 16)}<b>${t(p.paused ? 'resumeP' : 'pauseP')}</b></button>
      <h6>${t('projects')}</h6>${(app.projects || []).filter(x => x.Name).slice(0, 6).map(x => `<a class="mi ${x.ID === S.id ? 'on' : ''}" href="#${x.ID}"><b>${esc(x.Name)}</b><em>${x.Agents} agents</em></a>`).join('')}<a class="mi" href="#new">${icon('plus', 16)}<b>${t('newProject')}</b></a>
      <h6>${t('folderIs')}</h6><p class="soft path">${esc(p.folder)}</p>
      ${sw('sessions', pr.agentSessions, t('agentSessions'), t('agentSessionsSub'))}${sw('auto', pr.autoUpdate, t('autoUpdate'))}<div class="setr"><span class="soft">${t('version', S.v.version)}</span><button class="btn sm ghost" data-do="${app.update ? 'update' : 'check'}">${app.update ? t('updNow') + ' · ' + app.update.version : t('checkUpd')}</button></div>`}</div>`; }
  put(n, 'pop', h);
}

// ---------------------------------------------------------------- events
async function onClick(e) {
  const b = e.target.closest('[data-pop],[data-modal],[data-do],[data-z],[data-pk],[data-file],[data-skill],[data-agent],[data-to],[data-fi],[data-sk],[data-lib],[data-ntab],[data-seg],[data-ans],.hire [data-do]'); if (!b) { if (pop && !e.target.closest('#pop')) closePop(); return; }
  const d = b.dataset;
  if (d.pop) return openPop(d.pop, b);
  if (pop && !e.target.closest('#pop')) closePop();
  if (d.modal) { modal = { kind: d.modal }; return showModal(); }
  if (d.z) return d.z === '0' ? world.fit() : world.zoom(+d.z);
  if (d.pk && !e.target.closest('#world')) return openPack(d.pk);
  if (d.file) return openFile(d.file);
  if (d.skill) return openSkill(sheet, d.skill);
  if (d.agent) { closeModal(); return openAgent(d.agent); }
  if (d.to) { to = d.to; closePop(); lastHTML.to = null; render(S.app); return $('#msg').focus(); }
  if (d.fi) { modal.i = +d.fi; lastHTML.modal = null; return drawModal(); }
  if (d.sk) { modal.file = d.sk; modal.edit = false; lastHTML.modal = null; return drawModal(); }
  if (d.lib) { libTab = d.lib; return drawModal(); }
  if (d.ntab) { ntab = d.ntab; return drawPop(); }
  if (d.seg === 'theme') { setPref('theme', d.v); lastHTML.pop = null; return drawPop(); }
  if (d.seg === 'lang') { S.lang = d.v; await act('lang', { text: d.v }); return location.reload(); }
  if (d.ans) return act('ask.answer', { id: b.closest('form').dataset.ask, text: d.ans });
  const a = agent(sheet);
  switch (d.do) {
    case 'close-sheet': return closeSheet();
    case 'close-modal': return closeModal();
    case 'zoom': return b.closest('.vimg').classList.toggle('full');
    case 'write-to': to = sheet; lastHTML.to = null; render(S.app); return $('#msg').focus();
    case 'remove-agent': if (b.dataset.sure) { await act('agent.remove', { id: sheet }); return closeSheet(); } b.dataset.sure = 1; b.lastChild.textContent = t('sure'); return;
    case 'skill-add': { const f = el(`<form class="hire addskill"><label>${t('newSkill')}<input name="name" required placeholder="${t('phSkill')}" maxlength="60"></label><label>${t('phSkillWhat')}<textarea name="text" rows="2"></textarea></label><div class="row end"><button class="btn sm">${t('add')}</button></div></form>`); b.replaceWith(f); return f.name.focus(); }
    case 'skill-edit': modal.edit = !modal.edit; lastHTML.modal = null; document.activeElement.blur(); return drawModal();
    case 'skill-save': { const key = 'skill:' + modal.aid + ':' + modal.file, v = $('#sked').value; await act('skill.save', { id: modal.aid, file: modal.file, text: v }); text[key] = v; modal.edit = false; document.activeElement.blur(); lastHTML.modal = null; drawModal(); return toast(t('saved')); }
    case 'trim': await act('trim'); return toast(t('trimmed'));
    case 'audit': await act('message', { to: 'saver', text: t('saverMsg') }); closeModal(); return toast(t('sent'));
    case 'pause': return act('pause', { mode: P().paused ? 'off' : 'on' });
    case 'check': { const r = await post('/api/update?check=1'); if (r.update) { S.app.update = r.update; lastHTML.pop = null; drawPop(); } else toast(t('upToDate')); return; }
    case 'update': toast(t('updating')); await post('/api/update').catch(x => toast(x.message, 'bad')); return setTimeout(() => location.reload(), 3500);
    case 'hire-x': return closePop();
  }
}
async function onChange(e) {
  const d = e.target.dataset;
  if (d.set === 'usage') return act('usage', { n: +e.target.value });
  if (d.set && sheet) return act('agent.edit', { id: sheet, [d.set]: e.target.value });
  if (d.pref === 'sessions') { S.app.prefs = await post('/api/prefs', { agentSessions: e.target.checked }); return; }
  if (d.pref === 'auto') { S.app.prefs = await post('/api/prefs', { autoUpdate: e.target.checked }); return; }
  if (d.pref === 'notify') { if (e.target.checked && Notification.permission !== 'granted') { const r = await Notification.requestPermission(); if (r !== 'granted') e.target.checked = false; } return setPref('notify', e.target.checked); }
  if (d.pref) setPref(d.pref, e.target.checked);
}
function onInput(e) { if (e.target.id === 'msg') { e.target.style.height = 'auto'; e.target.style.height = Math.min(e.target.scrollHeight, 150) + 'px'; } }
async function onSubmit(e) {
  e.preventDefault(); const f = e.target;
  if (f.matches('.composer')) { const v = $('#msg').value.trim(); if (!v) return; await act('message', { to: to === 'all' ? '' : to, text: v }); $('#msg').value = ''; $('#msg').style.height = 'auto'; return toast(t(S.v.link.state === 'away' ? 'sentAway' : 'sent')); }
  if (f.matches('.askc')) { const v = f.text.value.trim(); if (v) act('ask.answer', { id: f.dataset.ask, text: v }); return; }
  if (f.matches('.judge')) { const v = e.submitter?.value || 'yes', txt = f.text.value.trim(); if (v === 'redo' && !txt) return f.text.focus(); await act('verdict', { id: modal.id, mode: v, text: txt }); document.activeElement.blur(); return closeModal(); }
  if (f.matches('.comment')) { const v = f.text.value.trim(); if (!v) return f.text.focus(); await act('skill.comment', { id: modal.aid, file: modal.file, text: v }); f.text.value = ''; document.activeElement.blur(); return toast(t('commentSent')); }
  if (f.matches('.addskill')) { await act('skill.add', { id: sheet, name: f.name.value, text: f.text.value }); document.activeElement.blur(); lastHTML.sheet = null; return; }
  if (f.matches('.hire')) { if (await submitHire(f)) { document.activeElement.blur(); closePop(); } }
}
// Names, roles and descriptions are edited where they are read.
document.addEventListener('focusout', e => { const k = e.target.dataset?.aedit; if (!k || !sheet) return; const v = e.target.textContent.trim(), a = agent(sheet); if (a && v && v !== a[k]) act('agent.edit', { id: sheet, [k]: v }); else if (a) e.target.textContent = a[k]; });
document.addEventListener('keydown', e => {
  if (e.target.dataset?.aedit && e.key === 'Enter') { e.preventDefault(); e.target.blur(); }
  if (e.key === 'Escape') { if (/INPUT|TEXTAREA/.test(document.activeElement.tagName) || document.activeElement.isContentEditable) return document.activeElement.blur(); if (modal) return closeModal(); if (pop) return closePop(); if (sheet) closeSheet(); }
  if (!$('.ws') || /INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName) || document.activeElement.isContentEditable || e.metaKey || e.ctrlKey) return;
  if (e.key === '/') { e.preventDefault(); $('#msg').focus(); } if (e.key === '0') world.fit(); if (e.key === 'l') { modal = { kind: 'library' }; showModal(); } if (e.key === 'u') { modal = { kind: 'usage' }; showModal(); } if (e.key === 'r') openPop('roadmap', $('.phase'));
});

// ---------------------------------------------------------------- notifications
let seenAt = null;
export function notify() {
  const ev = S.v.events; if (seenAt === null) { seenAt = ev.at(-1)?.t || ''; return; }
  for (const e of ev.filter(x => x.t > seenAt && (x.notify || x.kind === 'say'))) {
    const a = agent(e.agent), title = e.kind === 'say' ? (a?.name || '') : t('n_' + e.kind, a?.name || '');
    if (e.kind !== 'say') toast(title + (e.text ? ' · ' + e.text : ''), e.kind === 'blocked' || e.kind === 'stuck' ? 'bad' : '');
    if (prefs.notify && window.Notification?.permission === 'granted' && (document.hidden || e.kind !== 'say')) { try { const n = new Notification(title + ' · ' + P().name, { body: e.text, icon: '/icon.svg', tag: e.t }); n.onclick = () => { window.focus(); if (e.ref?.startsWith('P')) openPack(e.ref); else if (a) openAgent(a.id); }; } catch (x) { } }
  }
  seenAt = ev.at(-1)?.t || seenAt;
}
export const reset = () => { sheet = modal = pop = null; to = 'all'; lastHTML = {}; seenAt = null; };
