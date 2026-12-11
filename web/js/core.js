// State, server calls, words, small helpers.

export const $ = (s, r = document) => r.querySelector(s);
export const $$ = (s, r = document) => [...r.querySelectorAll(s)];
export const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
export const el = html => { const t = document.createElement('template'); t.innerHTML = html.trim(); return t.content.firstElementChild; };

export const S = { id: null, app: null, v: null, lang: (navigator.language || 'en').startsWith('fr') ? 'fr' : 'en', readonly: false };
export const P = () => S.v.project;
const subs = new Set();
export const onState = fn => subs.add(fn);

const req = async (method, path, body) => {
  const r = await fetch(path, { method, headers: body ? { 'Content-Type': 'application/json', 'X-Donut': '1' } : { 'X-Donut': '1' }, body: body ? JSON.stringify(body) : undefined });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || r.statusText);
  return j;
};
export const get = p => req('GET', p);
export const post = (p, b = {}) => req('POST', p, b);
export const del = p => req('DELETE', p);
export const act = (name, extra = {}) => post('/api/p/' + S.id, { do: name, ...extra });
export const fileURL = path => `/files/${S.id}/${String(path).split('/').map(encodeURIComponent).join('/')}`;

function normalize(v) {
  const p = v.project;
  for (const k of ['questions', 'tools', 'categories', 'agents', 'tasks', 'packages', 'asks', 'roadmap', 'names']) p[k] = p[k] || [];
  for (const a of p.agents) a.skills = a.skills || [];
  for (const t of p.tasks) { t.steps = t.steps || []; t.after = t.after || []; }
  for (const k of p.packages) k.files = k.files || [];
  v.events = v.events || []; v.usage = v.usage || {};
  return v;
}
let es = null;
export function follow(id) {
  if (es) es.close();
  S.id = id; S.v = null;
  es = new EventSource(`/api/p/${id}/stream`);
  es.onmessage = e => { S.v = normalize(JSON.parse(e.data)); S.lang = P().lang || S.lang; S.readonly = !!S.v.readonly; document.documentElement.lang = S.lang; document.body.classList.remove('offline'); for (const f of subs) f(); };
  es.onerror = () => document.body.classList.add('offline');
}
export function unfollow() { if (es) es.close(); es = null; S.id = null; S.v = null; }

// ---------------------------------------------------------------- finders
export const agent = id => P().agents.find(a => a.id === id);
export const cat = id => P().categories.find(c => c.id === id) || { id: '', name: '', color: '#8A7F82' };
export const colorOf = a => cat(a?.category).color;
export const who = id => id === 'you' ? t('you') : (agent(id)?.name || id || '');
export const tokens = id => { const u = S.v.usage[id]; return u ? u.in + u.out : 0; };
export const totalTokens = () => Object.keys(S.v.usage).reduce((n, k) => n + tokens(k), 0);
export const savedTokens = () => Object.values(S.v.usage).reduce((n, u) => n + (u.saved || 0), 0);
export const savedPct = () => { const s = savedTokens(), r = Object.values(S.v.usage).reduce((n, u) => n + (u.cache || 0), 0); return s ? Math.round(s / (s + r) * 100) : 0; };

// ---------------------------------------------------------------- formats
export const num = n => n >= 1e6 ? (n / 1e6).toFixed(n >= 1e7 ? 0 : 1).replace('.', S.lang === 'fr' ? ',' : '.') + ' M' : n >= 1e3 ? Math.round(n / 1e3) + ' k' : String(n);
export const dur = s => s >= 3600 ? Math.floor(s / 3600) + ' h ' + String(Math.floor(s % 3600 / 60)).padStart(2, '0') : Math.floor(s / 60) + ' min';
export const hm = iso => iso ? new Date(iso).toLocaleTimeString(S.lang, { hour: '2-digit', minute: '2-digit' }) : '';
export const day = iso => iso ? new Date(iso).toLocaleDateString(S.lang, { day: 'numeric', month: 'short' }) : '';
export const size = n => n > 1e6 ? (n / 1e6).toFixed(1) + ' Mo' : n > 1e3 ? Math.round(n / 1e3) + ' ko' : n + ' o';
export const base = p => String(p).split(/[\\/]/).pop();
export function ago(iso) {
  const s = (Date.now() - new Date(iso)) / 1000;
  if (s < 60) return t('now');
  if (s < 3600) return t('minAgo', Math.floor(s / 60));
  if (s < 86400) return t('hAgo', Math.floor(s / 3600));
  return day(iso);
}
// A path written by an agent, turned into a path inside the project folder (or null).
export function rel(path) {
  const f = (P().folder || '').replace(/\\/g, '/').toLowerCase(), p = String(path).replace(/\\/g, '/');
  if (!/^([a-z]:)?\//i.test(p)) return p;
  return f && p.toLowerCase().startsWith(f + '/') ? p.slice(f.length + 1) : null;
}
export const kindOf = p => { const e = (String(p).match(/\.(\w+)$/) || [])[1]?.toLowerCase(); return ({ md: 'doc', txt: 'doc', pdf: 'pdf', html: 'html', htm: 'html', png: 'image', jpg: 'image', jpeg: 'image', webp: 'image', gif: 'image', svg: 'image', avif: 'image', mp4: 'video', webm: 'video', mov: 'video', mp3: 'audio', wav: 'audio', ogg: 'audio', m4a: 'audio', csv: 'table', tsv: 'table', glb: 'model', gltf: 'model', fbx: 'model', blend: 'model', obj: 'model', zip: 'archive', docx: 'office', xlsx: 'office', pptx: 'office' })[e] || 'code'; };

// ---------------------------------------------------------------- markdown, safe by construction
export function md(src, dir = '') {
  const out = []; let list = null, pre = false, table = false, para = [];
  const link = u => /^https?:\/\//i.test(u) ? u : null;
  const local = u => /^(https?:|data:|\/)/i.test(u) ? null : fileURL((dir ? dir + '/' : '') + u.replace(/^\.\//, ''));
  const inl = s => esc(s)
    .replace(/!\[([^\]]*)\]\(([^)\s]+)\)/g, (m, a, u) => { const x = local(u.replace(/&amp;/g, '&')); return x ? `<img src="${esc(x)}" alt="${a}" loading="lazy">` : a; })
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (m, a, u) => { const x = link(u.replace(/&amp;/g, '&')); return x ? `<a href="${esc(x)}" target="_blank" rel="noopener noreferrer">${a}</a>` : a; })
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>').replace(/(^|[\s(])\*([^*\s][^*]*)\*/g, '$1<em>$2</em>').replace(/(^|[\s(])_([^_\s][^_]*)_/g, '$1<em>$2</em>');
  const flush = () => { if (para.length) out.push('<p>' + para.join('<br>') + '</p>'); para = []; };
  const close = () => { flush(); if (list) out.push(`</${list}>`); list = null; if (table) out.push('</tbody></table></div>'); table = false; };
  for (const l of String(src).replace(/\r/g, '').split('\n')) {
    if (/^```/.test(l)) { if (!pre) close(); out.push(pre ? '</pre>' : '<pre>'); pre = !pre; continue; }
    if (pre) { out.push(esc(l) + '\n'); continue; }
    const li = l.match(/^\s*(?:([-*+])|(\d+)[.)])\s+(.*)/), h = l.match(/^(#{1,4})\s+(.*)/);
    if (li) { const k = li[1] ? 'ul' : 'ol'; if (list !== k) { close(); out.push(`<${k}>`); list = k; } const c = li[3].match(/^\[( |x)\]\s+(.*)/i); out.push(c ? `<li class="chk ${c[1] !== ' ' ? 'on' : ''}">${inl(c[2])}</li>` : `<li>${inl(li[3])}</li>`); continue; }
    if (/^\s*\|.*\|\s*$/.test(l)) { if (/^[\s|:-]+$/.test(l)) continue; const c = l.trim().slice(1, -1).split('|').map(x => inl(x.trim())); if (!table) { close(); out.push('<div class="tw"><table><thead><tr>' + c.map(x => `<th>${x}</th>`).join('') + '</tr></thead><tbody>'); table = true; } else out.push('<tr>' + c.map(x => `<td>${x}</td>`).join('') + '</tr>'); continue; }
    if (list && /^\s{2,}\S/.test(l)) { out.push(`<li class="cont">${inl(l.trim())}</li>`); continue; }
    close();
    if (h) out.push(`<h${h[1].length}>${inl(h[2])}</h${h[1].length}>`);
    else if (/^\s*(---+|\*\*\*+)\s*$/.test(l)) out.push('<hr>');
    else if (/^>\s?/.test(l)) out.push('<blockquote>' + inl(l.replace(/^>\s?/, '')) + '</blockquote>');
    else if (l.trim()) { para.push(inl(l)); continue; }
    flush();
  }
  close(); if (pre) out.push('</pre>');
  return out.join('');
}

// ---------------------------------------------------------------- words
const W = {
  you: ['Toi', 'You'], now: ["à l'instant", 'just now'], minAgo: ['il y a {0} min', '{0} min ago'], hAgo: ['il y a {0} h', '{0} h ago'],
  continue: ['Continuer', 'Continue'], back: ['Retour', 'Back'], skip: ['Passer', 'Skip'], enter: ['Entrée', 'Enter'], cancel: ['Annuler', 'Cancel'], save: ['Enregistrer', 'Save'], close: ['Fermer', 'Close'], add: ['Ajouter', 'Add'], send: ['Envoyer', 'Send'], open: ['Ouvrir', 'Open'], download: ['Télécharger', 'Download'], remove: ['Retirer', 'Remove'],
  // first steps
  qIdea: ["Qu'est-ce qu'on construit ?", 'What are we building?'], phIdea: ['Une app, une marque, un livre, un jeu…', 'An app, a brand, a book, a game…'],
  resume: ['Reprendre', 'Pick up'], qName: ['Donne-lui un nom.', 'Give it a name.'], subName: ['Tu pourras en changer.', 'You can change it later.'], phName: ['Nom du projet', 'Project name'], naming: ['Claude cherche des noms…', 'Claude is looking for names…'],
  qDepth: ['Comment veux-tu en parler ?', 'How do you want to talk about it?'], askMe: ['Pose-moi des questions', 'Ask me questions'], askSub: ['Claude te guide, une question à la fois.', 'Claude guides you, one question at a time.'],
  questions: ['questions', 'questions'], d1: ["L'essentiel", 'The essentials'], d2: ['En détail', 'In detail'], d3: ['En profondeur', 'In depth'], d4: ['Sans rien laisser au hasard', 'Nothing left to chance'], about: ['environ {0} min', 'about {0} min'],
  start: ['Commencer', 'Start'], tellMe: ['Raconte-moi tout', 'Tell me everything'], tellSub: ['Écris librement. Claude fera le tri.', 'Write freely. Claude will sort it out.'], phTell: ['Décris ton projet comme tu le dirais à un ami…', 'Describe your project the way you would to a friend…'],
  ownAnswer: ['Ou ta propre réponse…', 'Or your own answer…'], several: ['Plusieurs réponses possibles', 'Several answers possible'], preparing: ['Claude prépare la suite…', 'Claude is preparing what comes next…'], preparingQ: ['Claude prépare tes questions…', 'Claude is preparing your questions…'], enough: ["C'est assez, on avance", 'That is enough, move on'],
  qTools: ['Avec quoi travailles-tu ?', 'What do you work with?'], subTools: ['Ceux déjà reliés à Claude sont cochés.', 'The ones already linked to Claude are checked.'], linked: ['relié', 'linked'], otherTools: ['Autres outils, séparés par des virgules', 'Other tools, separated by commas'], toolsWait: ['Claude choisit les outils utiles à ce projet…', 'Claude is picking the tools this project needs…'],
  qUsage: ["Quelle puissance pour l'équipe ?", 'How much power for the team?'], subUsage: ['Plus de puissance, plus de jetons. Tu pourras changer à tout moment.', 'More power, more tokens. You can change it at any time.'],
  u0: ['Sobre', 'Frugal'], u1: ['Léger', 'Light'], u2: ['Équilibré', 'Balanced'], u3: ['Poussé', 'Strong'], u4: ['Sans limite', 'Unlimited'],
  ud0: ['Haiku partout, Sonnet pour ce qui compte. Le plus économe.', 'Haiku everywhere, Sonnet where it matters. The most frugal.'], ud1: ['Sonnet pour le travail, Haiku pour le simple.', 'Sonnet for the work, Haiku for simple tasks.'], ud2: ['Opus décide, Sonnet produit, Haiku range. Le bon réglage pour commencer.', 'Opus decides, Sonnet produces, Haiku tidies. The right place to start.'], ud3: ['Opus presque partout, en réfléchissant plus longtemps.', 'Opus almost everywhere, thinking longer.'], ud4: ['Opus partout, réflexion maximale. Pour ce qui ne tolère aucune erreur.', 'Opus everywhere, maximum thinking. For work that allows no mistake.'],
  qFolder: ["Où l'équipe s'installe-t-elle ?", 'Where does the team settle?'], subFolder: ["Un dossier de ton ordinateur, vide ou non. C'est là que les agents travaillent.", 'A folder on your computer, empty or not. This is where the agents work.'], newFolder: ['Nouveau dossier', 'New folder'], chooseThis: ['Choisir ce dossier', 'Choose this folder'], emptyDir: ['Dossier vide', 'Empty folder'], nFiles: ['{0} fichiers', '{0} files'], nDirs: ['{0} dossiers', '{0} folders'], hasProject: ['Ce dossier contient déjà un projet Donut.', 'This folder already holds a Donut project.'], openIt: ['Ouvrir ce projet', 'Open that project'],
  e_notfound: ['Dossier introuvable.', 'Folder not found.'], e_toowide: ['Choisis un dossier pour ce projet, pas tout le disque.', 'Choose a folder for this project, not the whole disk.'], e_readonly: ["Impossible d'écrire dans ce dossier.", 'This folder cannot be written to.'], e_badname: ['Ce nom ne convient pas.', 'That name does not work.'], e_exists: ['Ce dossier existe déjà.', 'That folder already exists.'],
  qSize: ["Quelle taille d'équipe ?", 'How big a team?'], small: ['Petite', 'Small'], medium: ['Moyenne', 'Medium'], large: ['Grande', 'Large'], sSmall: ["L'essentiel. Rapide et sobre.", 'The essentials. Fast and frugal.'], sMedium: ['Un spécialiste par métier.', 'One specialist per craft.'], sLarge: ['Un expert pour chaque détail.', 'An expert for every detail.'], nAgents: ['{0} agents', '{0} agents'],
  qTeam: ['Voici ton équipe.', 'Here is your team.'], subTeam: ["Claude l'a composée pour ce projet. Ajuste-la comme tu veux.", 'Claude put it together for this project. Adjust it as you like.'], composing: ["Claude compose l'équipe…", 'Claude is putting the team together…'], launch: ['Lancer le projet', 'Launch the project'], addAgent: ['Ajouter un agent', 'Add an agent'], role: ['Rôle', 'Role'], phRole: ['Par exemple : Photographe produit', 'For example: Product photographer'], what: ['Ce qu’il fait', 'What it does'], phWhat: ['Décris son travail en une ou deux phrases.', 'Describe its work in a sentence or two.'], name: ['Prénom', 'Name'], category: ['Catégorie', 'Category'], hiring: ['Claude le prépare…', 'Claude is preparing it…'], always: ['Toujours là', 'Always there'],
  noClaude: ["Claude n'écoute pas. Dans ta conversation Claude Code, tape /donut.", 'Claude is not listening. In your Claude Code conversation, type /donut.'],
  // workspace
  listening: ['Claude écoute', 'Claude is listening'], busy: ['Claude travaille', 'Claude is working'], away: ['Claude est absent', 'Claude is away'], awayHint: ['Tape /donut dans Claude Code pour le relier.', 'Type /donut in Claude Code to link it.'],
  noPhase: ['Mise en route', 'Getting started'], roadmap: ['Feuille de route', 'Roadmap'], later: ['La suite se décidera en chemin.', 'What comes next will be decided on the way.'], phDone: ['Terminée', 'Done'], phNow: ['En cours', 'Now'],
  tokens: ['jetons', 'tokens'], atWork: ['au travail', 'at work'], library: ['Bibliothèque', 'Library'], usage: ['Consommation', 'Usage'], notifs: ['Notifications', 'Notifications'], settings: ['Réglages', 'Settings'], journal: ['Journal', 'Journal'],
  phMsg: ["Écris à l'équipe…", 'Write to the team…'], phMsgTo: ['Écris à {0}…', 'Write to {0}…'], team: ["Toute l'équipe", 'The whole team'], sent: ['Envoyé. Claude le lit.', 'Sent. Claude is reading it.'], sentAway: ["Envoyé. Claude le lira dès qu'il sera relié.", 'Sent. Claude will read it once linked.'],
  forYou: ['Pour toi', 'For you'], forYouSub: ['Ce que l’équipe te remet', 'What the team hands you'], nothingYet: ['Rien pour l’instant.', 'Nothing yet.'], unnamed: ['Nouvelle catégorie', 'New category'], phBlurb: ['Ajouter une description', 'Add a description'],
  st_idle: ['Disponible', 'Available'], st_working: ['Au travail', 'Working'], st_waiting: ['A rendu son travail', 'Handed in'], st_blocked: ['Bloqué', 'Stuck'], st_done: ['Vient de livrer', 'Just delivered'], st_hiring: ['Arrive', 'Joining'], st_away: ['Absent', 'Away'],
  a_read: ['Lit {0}', 'Reading {0}'], a_write: ['Écrit {0}', 'Writing {0}'], a_search: ['Cherche « {0} »', 'Searching “{0}”'], a_web: ['Consulte {0}', 'Browsing {0}'], a_find: ['Fouille le projet', 'Looking through the project'], a_run: ['{0}', '{0}'], a_delegate: ['Confie : {0}', 'Delegating: {0}'], a_tool: ['Utilise {0}', 'Using {0}'],
  rightNow: ['En ce moment', 'Right now'], tasks: ['Tâches', 'Tasks'], made: ['Ce qu’il a produit', 'What it made'], skills: ['Savoir-faire', 'Skills'], activity: ['Activité', 'Activity'], works: ['Travaille avec', 'Works with'], nothingNow: ['Rien en cours.', 'Nothing in progress.'], noTask: ['Aucune tâche.', 'No task.'], noMade: ['Rien encore.', 'Nothing yet.'], writeTo: ['Lui écrire', 'Write to it'], model: ['Modèle', 'Model'], effort: ['Réflexion', 'Thinking'], auto: ['Auto', 'Auto'], session: ['Ta conversation Claude', 'Your Claude conversation'],
  ts_todo: ['À faire', 'To do'], ts_doing: ['En cours', 'In progress'], ts_review: ['En contrôle', 'In review'], ts_done: ['Fait', 'Done'], ts_blocked: ['Bloquée', 'Stuck'],
  e_low: ['Rapide', 'Quick'], e_medium: ['Normale', 'Normal'], e_high: ['Poussée', 'Deep'], e_xhigh: ['Très poussée', 'Very deep'], e_max: ['Maximale', 'Maximum'],
  sent3: ['{0} envoi(s) vers {1}', '{0} delivery(ies) to {1}'], recv3: ['{0} reçu(s) de {1}', '{0} received from {1}'], lastOne: ['Dernier : {0}', 'Latest: {0}'], deliveries: ['{0} livraisons', '{0} deliveries'],
  approve: ['Valider', 'Approve'], redo: ['Demander de refaire', 'Ask for a redo'], phRedo: ['Ce qui doit changer…', 'What should change…'], approved: ['Validé', 'Approved'], redoAsked: ['À refaire', 'Redo asked'], from: ['De {0}', 'From {0}'], toWho: ['pour {0}', 'for {0}'], files: ['{0} fichiers', '{0} files'], noPreview: ["Pas d'aperçu pour ce type de fichier.", 'No preview for this kind of file.'], report: ['Compte rendu', 'Report'],
  edit: ['Modifier', 'Edit'], preview: ['Aperçu', 'Preview'], saved: ['Enregistré', 'Saved'], phComment: ["Dis à l'atelier ce qui doit changer dans ce savoir-faire…", 'Tell the workshop what should change in this skill…'], toWorkshop: ["Envoyer à l'atelier", 'Send to the workshop'], commentSent: ["Transmis à l'atelier.", 'Passed to the workshop.'], newSkill: ['Nouveau savoir-faire', 'New skill'], phSkill: ['Nom du savoir-faire', 'Skill name'], phSkillWhat: ['À quoi sert-il ?', 'What is it for?'],
  all: ['Tout', 'All'], reports: ['Comptes rendus', 'Reports'], images: ['Images', 'Images'], docs: ['Documents', 'Documents'], others: ['Autres', 'Other'], exportZip: ['Tout télécharger', 'Download all'],
  spent: ['Dépensé', 'Spent'], perAgent: ['Par agent', 'By agent'], overTime: ['Au fil du temps', 'Over time'], cached: ['{0} relus en cache', '{0} re-read from cache'], calls: ['{0} appels', '{0} calls'], noUsage: ['Les chiffres arrivent dès que Claude travaille.', 'Figures show up as soon as Claude works.'], usageNote: ['Entrée et sortie, lus dans les journaux de Claude Code sur cet ordinateur.', 'Input and output, read from the Claude Code logs on this computer.'], askSaver: ['Demander un audit', 'Ask for an audit'], saverMsg: ["Fais un audit de consommation : où peut-on économiser sans perdre en qualité ?", 'Run a usage audit: where can we save without losing quality?'], time: ['Temps de travail', 'Working time'],
  noNotif: ['Rien de neuf.', 'Nothing new.'], n_blocked: ['{0} est bloqué', '{0} is stuck'], n_stuck: ['{0} ne répond plus', '{0} went silent'], n_done: ['{0} a terminé', '{0} finished'], n_package: ['{0} te remet quelque chose', '{0} hands you something'], n_ask: ['{0} a une question', '{0} has a question'], n_phase: ['Étape franchie', 'Milestone reached'], n_say: ['{0}', '{0}'],
  baseK: ['départ {0} k', 'starts at {0}k'], ctxK: ['relit {0} k', 're-reads {0}k'], baseTip: ['Jetons chargés avant tout travail : consignes et outils. Au-delà de 40 k, « Alléger » aide.', 'Tokens loaded before any work: instructions and tools. Above 40k, "Lighten" helps.'], ctxTip: ['Jetons relus à chaque appel. Au-delà de 90 k, l\'agent passe le relais à un agent neuf.', 'Tokens re-read on each call. Above 90k, the agent hands over to a fresh one.'],
  savedShort: ['économisés', 'saved'], savedLong: ['jetons non relus, {0} % de lecture en moins', 'tokens not re-read, {0} % less reading'], savedK: ['−{0} grâce aux outils allégés', '−{0} from lighter tools'],
  savedTip: ['Jetons que les agents n\'ont pas eu à relire, comparé à Claude Code seul où chaque agent charge tous les outils installés à chaque appel. Mesuré dans les journaux.', 'Tokens agents did not have to re-read, compared with plain Claude Code where every agent loads every installed tool on each call. Measured in the logs.'],
  costly: ['Tâches les plus chères', 'Costliest tasks'],
  trim: ['Alléger les agents', 'Lighten the agents'], trimTip: ['Chaque agent ne charge plus que les outils qu\'il a vraiment utilisés', 'Each agent loads only the tools it really used'], trimmed: ['Agents allégés', 'Agents lightened'],
  agentSessions: ['Agents visibles dans Claude', 'Agents shown in Claude'], agentSessionsSub: ['Chaque agent au travail apparaît sous son nom dans la liste des sessions, puis disparaît. Coûte environ 100 k jetons de plus par lancement.', 'Each working agent shows by name in the list of sessions, then goes away. Costs about 100k more tokens per launch.'],
  theme: ['Apparence', 'Appearance'], light: ['Clair', 'Light'], dark: ['Sombre', 'Dark'], system: ['Auto', 'Auto'], language: ['Langue', 'Language'], desktopNotif: ['Notifications du système', 'System notifications'], desktopSub: ['Quand un agent est bloqué ou qu’un travail t’attend.', 'When an agent is stuck or work is waiting for you.'], autoUpdate: ['Mises à jour automatiques', 'Automatic updates'], pauseP: ['Mettre le projet en pause', 'Pause the project'], resumeP: ['Reprendre le projet', 'Resume the project'], paused: ['En pause', 'Paused'], projects: ['Projets', 'Projects'], newProject: ['Nouveau projet', 'New project'], version: ['Version {0}', 'Version {0}'], checkUpd: ['Chercher une mise à jour', 'Check for updates'], upToDate: ['À jour.', 'Up to date.'], updAvail: ['La version {0} est prête.', 'Version {0} is ready.'], updNow: ['Mettre à jour', 'Update'], updating: ['Mise à jour…', 'Updating…'], names2: ['Prénoms visibles', 'Names always visible'], motion: ['Animations', 'Animations'], power: ['Puissance', 'Power'], forget: ['Retirer de la liste', 'Remove from the list'], forgetSub: ['Le dossier et ses fichiers restent en place.', 'The folder and its files stay in place.'], folderIs: ['Dossier', 'Folder'],
  offline: ["L'app ne répond plus. Tape /donut dans Claude Code pour la relancer.", 'The app stopped answering. Type /donut in Claude Code to start it again.'], readonly: ['Lecture seule', 'Read only'], answer: ['Répondre', 'Answer'], asks: ['{0} te demande', '{0} asks you'], phAnswer: ['Ou réponds avec tes mots…', 'Or answer in your own words…'], zoomIn: ['Zoomer', 'Zoom in'], zoomOut: ['Dézoomer', 'Zoom out'], fit: ['Tout voir', 'See everything'], removeAgent: ["Retirer de l'équipe", 'Remove from the team'], sure: ['Confirmer', 'Confirm'],
};
export function t(k, ...a) {
  const w = W[k]; if (!w) return k;
  return w[S.lang === 'fr' ? 0 : 1].replace(/\{(\d)\}/g, (m, i) => a[i] ?? '');
}
export const activity = a => a && a.kind ? t('a_' + a.kind, a.text) : '';

// ---------------------------------------------------------------- preferences kept in this browser
export const prefs = Object.assign({ theme: 'system', names: true, motion: true, notify: false }, JSON.parse(localStorage.getItem('donut') || '{}'));
export function setPref(k, v) { prefs[k] = v; localStorage.setItem('donut', JSON.stringify(prefs)); applyPrefs(); }
export function applyPrefs() {
  const dark = prefs.theme === 'dark' || (prefs.theme === 'system' && matchMedia('(prefers-color-scheme: dark)').matches);
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  document.body.classList.toggle('names', !!prefs.names);
  document.body.classList.toggle('still', !prefs.motion);
}
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', applyPrefs);

let toastTimer;
export function toast(text, kind = '') {
  let n = $('#toast'); if (!n) { n = el('<div id="toast" role="status"></div>'); document.body.append(n); }
  n.textContent = text; n.className = 'on ' + kind; clearTimeout(toastTimer); toastTimer = setTimeout(() => n.className = '', 3600);
}
