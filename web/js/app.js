// Entry: which project, which screen.
import { $, el, S, P, t, get, post, follow, onState, applyPrefs, prefs } from './core.js';
import * as setup from './setup.js';
import * as panels from './panels.js';
import * as world from './world.js';

let mode = null;
applyPrefs();

async function loadApp() { try { S.app = await get('/api/app'); } catch (e) { } if (S.v && mode === 'setup') setup.refreshLive(); }

function draw() {
  const p = P(), m = p.stage === 'ready' ? 'work' : 'setup';
  document.title = p.name ? p.name + ' · Donut Agents' : 'Donut Agents';
  let off = $('.offbar'); if (!off) { off = el('<div class="offbar" role="alert"></div>'); document.body.append(off); } off.textContent = t('offline');
  if (m !== mode) {
    const swap = () => { mode = m; if (m === 'work') { panels.reset(); panels.shell(); world.reset(); world.update(true); panels.render(S.app); panels.notify(); } else { $('#app').innerHTML = ''; setup.reset(); setup.render(); } };
    if (mode && document.startViewTransition && prefs.motion) document.startViewTransition(swap); else swap();
    return;
  }
  if (m === 'work') { world.update(false); panels.render(S.app); panels.notify(); } else setup.render();
}
onState(draw);

async function route() {
  const h = location.hash.slice(1);
  mode = null; await loadApp();
  const list = S.app?.projects || [];
  if (h === 'new' || (!h && !list.length)) {
    if (S.app?.readonly) { $('#app').innerHTML = `<main class="setup"><div class="stage"><section class="screen in"><h1>Donut Agents</h1><p class="sub">${t('readonly')}</p></section></div></main>`; return; }
    const r = await post('/api/projects', { lang: S.lang }); return location.replace('#' + r.id);
  }
  if (!h) return location.replace('#' + list[0].ID);
  try { await get('/api/p/' + h); } catch (e) { return location.replace('#'); }
  $('#app').innerHTML = ''; follow(h);
}
addEventListener('hashchange', route);
route();
setInterval(loadApp, 30000);
