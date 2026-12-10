import { person, chair, desk, machine, parcel } from './art.js';

const fr = (navigator.language || '').startsWith('fr');
if (fr) { document.documentElement.lang = 'fr'; for (const n of document.querySelectorAll('[data-fr]')) n.textContent = n.dataset.fr; }

// The right download for this computer.
const ua = navigator.userAgent, mac = /Mac/.test(ua), linux = /Linux/.test(ua) && !/Android/.test(ua);
const sh = 'curl -fsSL https://raw.githubusercontent.com/Mun-repo/DonutAgents/main/scripts/install.sh | sh';
const dl = document.querySelector('#dl'), line = document.querySelector('#line'), copied = document.querySelector('#copied');
if (mac || linux) {
  line.textContent = sh;
  dl.href = '#get';
  dl.firstElementChild.textContent = fr ? 'Copier la commande' : 'Copy the command';
  dl.addEventListener('click', e => { e.preventDefault(); copy(); });
}
async function copy() { try { await navigator.clipboard.writeText(line.textContent); copied.textContent = fr ? 'Copié' : 'Copied'; setTimeout(() => copied.textContent = fr ? 'Copier' : 'Copy', 1800); } catch (e) { } }
document.querySelector('#copy').addEventListener('click', copy);

// A small team at work, drawn with the app's own pencil.
const team = [
  ['Dario', fr ? 'Direction' : 'Lead', '#BE0348', 'crown', 'podium'],
  ['Ugo', fr ? 'Design' : 'Design', '#E8590C', 'beret', 'design'],
  ['Rosa', fr ? 'Code' : 'Code', '#1C7ED6', 'headset', 'code'],
  ['Mina', fr ? 'Recherche' : 'Research', '#2F9E44', 'detective', 'research'],
  ['Alba', fr ? 'Contrôle' : 'Review', '#6741D9', 'cap', 'qa'],
];
document.querySelector('#scene').innerHTML = team.map(([name, role, c, hat, m], i) => `
  <figure class="seat on work" style="--c:${c};--d:${i * .12}s">
    <svg viewBox="-70 -104 216 146" role="img" aria-label="${name}, ${role}">${chair}<g class="ag work">${person(hat)}</g><g class="slot on">${desk}<g class="mach">${machine(m)}</g></g>${i % 2 ? `<g transform="translate(-30,-14)">${parcel(i === 1)}</g>` : ''}</svg>
    <figcaption><b>${name}</b><span>${role}</span></figcaption>
  </figure>`).join('');
