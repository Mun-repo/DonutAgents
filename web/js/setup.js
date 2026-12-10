// The first minutes: one question per screen, nothing else on the page.
import { $, $$, el, esc, S, P, t, act, get, post, cat, toast } from './core.js';
import { logo, icon, avatar } from './art.js';
import { MARKS, ALIAS } from './marks.js';

const ORDER = ['idea', 'name', 'depth', 'questions', 'tools', 'usage', 'folder', 'size', 'team'];
let shown = null, qi = 0, dirs = null, hireOpen = false, local = {};

export const mark = name => {
  const k = name.toLowerCase().trim(), slug = ALIAS[k] ?? k.replace(/[^a-z0-9]/g, ''), d = MARKS[slug] || MARKS[k.split(/[\s(]/)[0]];
  return d ? `<svg class="tm" viewBox="0 0 24 24" aria-hidden="true"><path d="${d}"/></svg>` : `<span class="tm mono">${esc(name.trim()[0] || '?').toUpperCase()}</span>`;
};

function frame() {
  let m = $('.setup');
  if (!m) {
    $('#app').innerHTML = `<main class="setup"><header class="su-top"><button class="su-back" aria-label="${t('back')}">${icon('back', 20)}</button><span class="su-mark"><svg class="ringp" viewBox="0 0 44 44"><circle cx="22" cy="22" r="20"/><circle class="pr" cx="22" cy="22" r="20" pathLength="100"/></svg>${logo(22)}</span><span class="su-link"></span></header><div class="stage"></div></main>`;
    m = $('.setup');
    $('.su-back').onclick = goBack;
    m.addEventListener('click', onClick); m.addEventListener('input', onInput); m.addEventListener('keydown', onKey);
  }
  return m;
}
const go = (stage) => act('stage', { text: stage });
function goBack() {
  const p = P(), i = ORDER.indexOf(p.stage);
  if (p.stage === 'questions' && qi > 0) { qi--; shown = null; return render(); }
  if (p.stage === 'idea') return location.hash = '';
  let to = ORDER[i - 1];
  if (to === 'questions' && !p.depth) to = 'depth';
  if (to) go(to);
}

export function render() {
  const p = P(), m = frame(), key = p.stage + (p.stage === 'questions' ? ':' + qi : '');
  const i = ORDER.indexOf(p.stage);
  $('.pr', m).style.strokeDashoffset = 100 - (i + (p.stage === 'questions' ? Math.min(qi / Math.max(p.depth, 1), 1) : 0)) / (ORDER.length - 1) * 100;
  $('.su-link', m).innerHTML = S.v.link.state === 'away' ? `<span class="warn">${t('noClaude')}</span>` : '';
  if (key !== shown) {
    shown = key; local = {};
    const old = $('.screen', m), n = el(`<section class="screen s-${p.stage}">${screens[p.stage]()}</section>`);
    if (old) { old.classList.add('out'); old.inert = true; old.querySelectorAll('[id]').forEach(x => x.removeAttribute('id')); setTimeout(() => old.remove(), 260); }
    $('.stage', m).prepend(n); live[p.stage]?.();
    requestAnimationFrame(() => { n.classList.add('in'); const f = $('[data-auto]', n); if (f) { f.focus(); if (f.value) f.setSelectionRange(f.value.length, f.value.length); } });
    if (p.stage === 'folder') browse(p.folder || '');
  } else live[p.stage]?.();
}
export const reset = () => { shown = null; qi = 0; };

// ---------------------------------------------------------------- screens
const screens = {
  idea: () => `<h1>${t('qIdea')}</h1>
    <div class="field xl"><textarea data-auto data-enter="idea" rows="1" placeholder="${t('phIdea')}">${esc(P().idea)}</textarea><button class="go" data-do="idea" aria-label="${t('continue')}">${icon('up', 20)}</button></div>
    <div class="recent"></div>`,
  name: () => `<h1>${t('qName')}</h1><p class="sub">${t('subName')}</p>
    <div class="field xl center"><input data-auto data-enter="name" maxlength="60" placeholder="${t('phName')}" value="${esc(P().name)}"><button class="go" data-do="name" aria-label="${t('continue')}">${icon('up', 20)}</button></div>
    <div class="chips" id="names"></div>`,
  depth: () => { const n = P().depth || 12; return `<h1>${t('qDepth')}</h1>
    <div class="split">
      <div class="pane"><h2>${t('askMe')}</h2><p class="sub">${t('askSub')}</p>
        <div class="count"><b id="dn">${n}</b><span>${t('questions')}</span></div>
        <input type="range" id="depth" min="8" max="200" value="${n}" aria-label="${t('questions')}"><p class="sub" id="dd"></p>
        <button class="btn" data-do="ask">${t('start')}</button></div>
      <div class="or"><span></span></div>
      <div class="pane"><h2>${t('tellMe')}</h2><p class="sub">${t('tellSub')}</p>
        <textarea id="tell" placeholder="${t('phTell')}">${esc(P().brief)}</textarea>
        <button class="btn" data-do="tell">${t('continue')}</button></div>
    </div>`; },
  questions: () => {
    const p = P(), q = p.questions[qi], total = Math.max(p.depth, 1);
    if (!q) return `<div class="waiting"><span class="pulse3"><i></i><i></i><i></i></span><h1>${t(p.questions.length ? 'preparing' : 'preparingQ')}</h1>${p.questions.length ? `<button class="btn ghost" data-do="qdone">${t('enough')}</button>` : ''}</div>`;
    const ans = q.answer || [];
    return `<div class="qhead"><span>${qi + 1} / ${total}</span><div class="qbar"><i style="width:${(qi + 1) / total * 100}%"></i></div></div>
      <h1 class="q">${esc(q.q)}</h1>${q.why ? `<p class="sub">${esc(q.why)}</p>` : ''}${q.multi ? `<p class="sub small">${t('several')}</p>` : ''}
      <div class="opts ${q.multi ? 'multi' : ''}">${(q.options || []).map((o, i) => `<button class="opt ${ans.includes(o) ? 'on' : ''}" data-opt="${esc(o)}"><kbd>${i + 1}</kbd><span>${esc(o)}</span><i class="tick">${icon('check', 16)}</i></button>`).join('')}</div>
      <div class="field"><input data-auto data-enter="qnext" id="free" placeholder="${t('ownAnswer')}" value="${esc(q.free || '')}"></div>
      <div class="row"><button class="btn ghost" data-do="qskip">${t('skip')}</button><button class="btn" data-do="qnext">${t('continue')}</button></div>`;
  },
  tools: () => `<h1>${t('qTools')}</h1><p class="sub">${t('subTools')}</p><div class="tools" id="tools"></div>
    <div class="field"><input id="other" data-enter="tools" placeholder="${t('otherTools')}"></div><div class="row"><button class="btn" data-do="tools">${t('continue')}</button></div>`,
  usage: () => `<h1>${t('qUsage')}</h1><p class="sub">${t('subUsage')}</p>
    <div class="power"><div class="mix" id="mix"></div><b id="ul"></b><p id="ud"></p>
      <input type="range" id="usage" min="0" max="4" step="1" value="${P().usage}" aria-label="${t('power')}"><div class="ticks">${[0, 1, 2, 3, 4].map(i => `<span>${t('u' + i)}</span>`).join('')}</div></div>
    <div class="row"><button class="btn" data-do="usage">${t('continue')}</button></div>`,
  folder: () => `<h1>${t('qFolder')}</h1><p class="sub">${t('subFolder')}</p><div class="browser" id="browser"></div>`,
  size: () => `<h1>${t('qSize')}</h1><div class="sizes">${[['small', 4, '3 – 5'], ['medium', 9, '7 – 10'], ['large', 18, '14 – 20']].map(([k, n, r]) => `<button class="size ${P().size === k && P().agents.length ? 'on' : ''}" data-size="${k}"><span class="dots n${n}">${'<i></i>'.repeat(n)}</span><b>${t(k)}</b><em>${t('nAgents', r)}</em><p>${t('s' + k[0].toUpperCase() + k.slice(1))}</p></button>`).join('')}</div>`,
  team: () => `<h1>${t('qTeam')}</h1><p class="sub">${t('subTeam')}</p><div class="team" id="team"></div>
    <div class="launch"><span id="composing"></span><button class="btn big" data-do="launch">${t('launch')}</button></div>`,
};

// what changes while a screen stays up
const live = {
  idea() { const r = $('.recent'); if (!r || !S.app) return; const list = S.app.projects.filter(x => x.ID !== S.id && x.Name).slice(0, 4);
    r.innerHTML = list.length ? `<span>${t('resume')}</span>` + list.map(x => `<a href="#${x.ID}">${esc(x.Name)}</a>`).join('') : ''; },
  name() { const n = $('#names'); if (!n) return; const names = P().names;
    const html = names.length ? names.map(x => `<button class="chip" data-name="${esc(x)}">${esc(x)}</button>`).join('') : S.v.link.state === 'away' ? '' : `<span class="soft">${t('naming')}</span>`;
    if (n.dataset.h !== html) { n.dataset.h = html; n.innerHTML = html; } },
  depth() { const v = +$('#depth').value; $('#dn').textContent = v; $('#dd').textContent = t(v < 14 ? 'd1' : v < 40 ? 'd2' : v < 100 ? 'd3' : 'd4') + ' · ' + t('about', Math.max(2, Math.round(v * .35))); },
  questions() { if (!$('.opts') && P().questions[qi]) { shown = null; render(); } },
  tools() { const box = $('#tools'); if (!box) return; const list = P().tools;
    if (!list.length) { box.innerHTML = `<p class="soft">${t(S.v.link.state === 'away' ? 'noClaude' : 'toolsWait')}</p>`; return; }
    if (box.dataset.n == list.length) return; box.dataset.n = list.length;
    local.picked = local.picked || new Set(list.filter(x => x.picked || (x.installed && !list.some(y => y.picked))).map(x => x.name));
    box.innerHTML = list.map(x => `<button class="tool ${local.picked.has(x.name) ? 'on' : ''}" data-tool="${esc(x.name)}">${mark(x.name)}<span><b>${esc(x.name)}</b>${x.why ? `<em>${esc(x.why)}</em>` : ''}</span>${x.installed ? `<i class="badge">${t('linked')}</i>` : ''}<i class="tick">${icon('check', 14)}</i></button>`).join(''); },
  usage() { const v = +$('#usage').value, m = [[70, 30, 0], [35, 65, 0], [20, 50, 30], [0, 30, 70], [0, 0, 100]][v];
    $('#ul').textContent = t('u' + v); $('#ud').textContent = t('ud' + v);
    $('#mix').innerHTML = ['Haiku', 'Sonnet', 'Opus'].map((n, i) => `<div class="m${i}" style="flex:${m[i] || .0001};opacity:${m[i] ? 1 : 0}"><span>${n}</span></div>`).join(''); },
  folder() {},
  size() {},
  team() { const box = $('#team'); if (!box) return; const p = P();
    const html = p.categories.map(c => { const as = p.agents.filter(a => a.category === c.id); return as.length ? `<div class="tcat" style="--c:${c.color}"><h3><i></i>${esc(c.name)}<span>${esc(c.blurb || '')}</span></h3>${as.map(row).join('')}</div>` : ''; }).join('')
      + (hireOpen ? hireForm() : `<button class="addrow" data-do="hire">${icon('plus', 18)}${t('addAgent')}</button>`);
    if (box.dataset.h !== html && !box.contains(document.activeElement)) { box.dataset.h = html; box.innerHTML = html; }
    const extra = p.agents.filter(a => !a.core).length;
    $('#composing').innerHTML = S.v.link.state === 'away' ? '' : !extra ? `<span class="pulse3"><i></i><i></i><i></i></span>${t('composing')}` : ''; },
};
const row = a => `<div class="trow ${a.status === 'hiring' ? 'hiring' : ''}">${avatar(a.hat, cat(a.category).color, 38)}<div><b>${esc(a.name)}</b><span>${esc(a.role)}</span><p>${a.status === 'hiring' ? t('hiring') : esc(a.about)}</p></div>
  <em>${a.core ? t('always') : ''}</em>${a.core ? '' : `<button class="x" data-rm="${a.id}" aria-label="${t('remove')}">${icon('x', 15)}</button>`}</div>`;
export const hireForm = (c = '') => `<form class="hire"><div class="two"><label>${t('role')}<input name="role" required maxlength="60" placeholder="${t('phRole')}" data-auto></label><label>${t('name')}<input name="name" maxlength="30" value="${esc(freeName())}"></label></div>
  <label>${t('what')}<textarea name="about" rows="2" placeholder="${t('phWhat')}"></textarea></label>
  <div class="two"><label>${t('category')}<select name="category">${P().categories.map(x => `<option value="${x.id}" ${x.id === c ? 'selected' : ''}>${esc(x.name)}</option>`).join('')}</select></label><div class="row end"><button type="button" class="btn ghost" data-do="hire-x">${t('cancel')}</button><button class="btn">${t('add')}</button></div></div></form>`;
const POOL = 'Ada Basile Capucine Dario Elio Fanny Gaspard Hana Ilan Jade Kenzo Malo Nour Oscar Paloma Rosa Sacha Tessa Ugo Yuna Alba Dune Eden Flore Gus Jules Lou Milo Nina Otis Suzie Tom Iris Mina Axel Lila Theo Maya'.split(' ');
const freeName = () => { const used = new Set(P().agents.map(a => a.name)), f = POOL.filter(n => !used.has(n)); return f[Math.floor(Math.random() * f.length)] || ''; };
export async function submitHire(form) {
  const d = Object.fromEntries(new FormData(form)); if (!d.role.trim()) return false;
  await act('agent.new', d); return true;
}

// ---------------------------------------------------------------- folder browser
async function browse(path) {
  const box = $('#browser'); if (!box) return;
  try { dirs = await get('/api/dirs?path=' + encodeURIComponent(path)); } catch (e) { if (path) return browse(''); return; }
  const parts = dirs.path.split(/[\\/]/).filter(Boolean), sep = dirs.path.includes('\\') ? '\\' : '/';
  const crumb = parts.map((x, i) => `<button data-dir="${esc((sep === '/' ? '/' : '') + parts.slice(0, i + 1).join(sep) + (i === 0 && sep === '\\' ? '\\' : ''))}">${esc(x)}</button>`).join(`<i>${icon('next', 12)}</i>`);
  box.innerHTML = `<div class="places">${dirs.places.map(d => `<button class="chip ${d.path === dirs.path ? 'on' : ''}" data-dir="${esc(d.path)}">${esc(d.name)}</button>`).join('')}</div>
    <div class="crumb">${crumb}</div>
    <div class="dirs">${dirs.dirs.map(d => `<button class="dir" data-dir="${esc(d.path)}">${icon('folder', 18)}<span>${esc(d.name)}</span>${d.donut ? `<i class="badge">Donut</i>` : ''}${icon('next', 14)}</button>`).join('') || `<p class="soft">${t('emptyDir')}</p>`}</div>
    <div class="bfoot"><form class="nf"><input name="name" placeholder="${t('newFolder')}" maxlength="60"><button class="btn ghost" aria-label="${t('add')}">${icon('plus', 16)}</button></form>
      <span class="soft">${dirs.dirs.length ? t('nDirs', dirs.dirs.length) + ' · ' : ''}${dirs.files ? t('nFiles', dirs.files) : t('emptyDir')}</span><button class="btn" data-do="folder">${t('chooseThis')}</button></div><p class="err" id="ferr"></p>`;
}
async function chooseFolder() {
  try { await act('folder', { text: dirs.path }); }
  catch (e) {
    const m = String(e.message);
    if (m.startsWith('exists:')) { $('#ferr').innerHTML = `${t('hasProject')} <a href="#${m.slice(7)}">${t('openIt')}</a>`; return; }
    $('#ferr').textContent = t('e_' + m) === 'e_' + m ? m : t('e_' + m);
  }
}

// ---------------------------------------------------------------- events
async function answer(skip) {
  const q = P().questions[qi]; if (!q) return;
  const list = $$('.opt.on').map(b => b.dataset.opt), text = $('#free').value.trim();
  if (!skip && !list.length && !text) return $('#free').focus();
  await act('answer', { id: q.id, list: skip ? [] : list, text: skip ? '' : text, mode: skip ? 'skip' : '' });
  qi++; if (qi >= P().depth) return act('answers.done');
  shown = null; render();
}
async function onClick(e) {
  const b = e.target.closest('button,[data-do]'); if (!b) return;
  const p = P(), d = b.dataset;
  if (d.dir) return browse(d.dir);
  if (d.name) { $('.s-name input').value = d.name; return act('name', { text: d.name }); }
  if (d.opt !== undefined) { const multi = $('.opts').classList.contains('multi'); if (!multi) $$('.opt.on').forEach(x => x !== b && x.classList.remove('on')); b.classList.toggle('on'); if (!multi && b.classList.contains('on')) { $('#free').value = ''; setTimeout(() => answer(false), 220); } return; }
  if (d.tool) { b.classList.toggle('on'); local.picked[b.classList.contains('on') ? 'add' : 'delete'](d.tool); return; }
  if (d.size) { $$('.size').forEach(x => x.classList.toggle('on', x === b)); return setTimeout(() => act('size', { text: d.size }), 260); }
  if (d.rm) return act('agent.remove', { id: d.rm });
  switch (d.do) {
    case 'idea': { const v = $('.s-idea textarea').value.trim(); if (v) act('idea', { text: v }); break; }
    case 'name': { const v = $('.s-name input').value.trim(); if (v) act('name', { text: v }); break; }
    case 'ask': qi = p.questions.findIndex(q => !(q.answer || []).length && !q.free && !q.skipped); if (qi < 0) qi = p.questions.length; act('depth', { n: +$('#depth').value }); break;
    case 'tell': { const v = $('#tell').value.trim(); if (v) act('depth', { mode: 'describe', text: v }); else $('#tell').focus(); break; }
    case 'qnext': answer(false); break;
    case 'qskip': answer(true); break;
    case 'qdone': act('answers.done'); break;
    case 'tools': act('tools', { list: [...(local.picked || [])], text: $('#other').value }); break;
    case 'usage': act('usage', { n: +$('#usage').value }); break;
    case 'folder': chooseFolder(); break;
    case 'hire': hireOpen = true; live.team(); $('.hire [data-auto]')?.focus(); break;
    case 'hire-x': hireOpen = false; document.activeElement.blur(); live.team(); break;
    case 'launch': b.disabled = true; act('launch'); break;
  }
}
function onInput(e) {
  if (e.target.id === 'depth') live.depth();
  if (e.target.id === 'usage') live.usage();
  if (e.target.tagName === 'TEXTAREA' && e.target.rows === 1) { e.target.style.height = 'auto'; e.target.style.height = e.target.scrollHeight + 'px'; }
}
function onKey(e) {
  const a = e.target.dataset?.enter;
  if (e.key === 'Enter' && !e.shiftKey && a) { e.preventDefault(); onClick({ target: el(`<button data-do="${a}"></button>`) }); }
  if (P().stage === 'questions' && /^[1-9]$/.test(e.key) && (e.target.id !== 'free' || !e.target.value)) { const b = $$('.opt')[+e.key - 1]; if (b) { e.preventDefault(); b.click(); } }
  if (e.key === 'Escape') goBack();
}
document.addEventListener('submit', async e => {
  if (e.target.matches('.setup .hire')) { e.preventDefault(); if (await submitHire(e.target)) { hireOpen = false; document.activeElement.blur(); live.team(); } }
  if (e.target.matches('.nf')) { e.preventDefault(); try { const r = await post('/api/dirs', { path: dirs.path, name: e.target.name.value }); browse(r.path); } catch (x) { $('#ferr').textContent = t('e_' + x.message); } }
});
export const refreshLive = () => live[P().stage]?.();
