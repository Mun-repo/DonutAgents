// Everything that is drawn: the mark, the characters, their hats, their machines, the icons.
// One line style everywhere: ink outline, paper fill, one accent taken from the category (--c).

export const logo = (size = 28) => `<svg class="logo" width="${size}" height="${size}" viewBox="0 0 100 100" aria-hidden="true"><defs><mask id="dm"><rect width="100" height="100" fill="#fff"/><circle cx="50" cy="50.500" r="17.200" fill="#000"/><circle cx="99" cy="1" r="32" fill="#000"/><circle cx="68.300" cy="12.800" r="5.400" fill="#000"/><circle cx="76.600" cy="23.900" r="7" fill="#000"/><circle cx="87.700" cy="30" r="5.800" fill="#000"/><path d="M26,28.400 L32.800,22.300 M17.200,40.600 L21.900,46.300" stroke="#000" stroke-width="5.400" stroke-linecap="round"/></mask></defs><circle cx="50" cy="50" r="45.500" fill="currentColor" mask="url(#dm)"/></svg>`;

const I = {
  road: '<circle cx="5" cy="6" r="2.200"/><circle cx="19" cy="18" r="2.200"/><path d="M7.200 6H15a3 3 0 0 1 0 6H9a3 3 0 0 0 0 6h7.800"/>',
  bell: '<path d="M6 16V11a6 6 0 0 1 12 0v5l1.500 2h-15z"/><path d="M10 20.500a2.200 2.200 0 0 0 4 0"/>',
  grid: '<rect x="4" y="4" width="7" height="7" rx="2"/><rect x="13" y="4" width="7" height="7" rx="2"/><rect x="4" y="13" width="7" height="7" rx="2"/><rect x="13" y="13" width="7" height="7" rx="2"/>',
  chart: '<path d="M5 20V11M12 20V4M19 20v-6"/>',
  more: '<circle cx="5" cy="12" r="1.300"/><circle cx="12" cy="12" r="1.300"/><circle cx="19" cy="12" r="1.300"/>',
  plus: '<path d="M12 5v14M5 12h14"/>', minus: '<path d="M5 12h14"/>', x: '<path d="M6 6l12 12M18 6L6 18"/>',
  back: '<path d="M14.500 5.500L8 12l6.500 6.500"/>', next: '<path d="M9.500 5.500L16 12l-6.500 6.500"/>', down: '<path d="M5.500 9.500L12 16l6.500-6.500"/>',
  up: '<path d="M12 19V5M5.500 11.500L12 5l6.500 6.500"/>', check: '<path d="M5 12.500l4.500 4.500L19 7.500"/>',
  redo: '<path d="M5 12a7 7 0 1 0 2.300-5.200"/><path d="M5 4v4h4"/>', dl: '<path d="M12 4v11M7 10.500l5 5 5-5M5 20h14"/>',
  folder: '<path d="M3.500 7.500a2 2 0 0 1 2-2h4l2 2.500h7a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z"/>',
  pause: '<path d="M8.500 5.500v13M15.500 5.500v13"/>', play: '<path d="M8 5.500v13l10.500-6.500z"/>',
  moon: '<path d="M20 14.500A8 8 0 0 1 9.500 4a8 8 0 1 0 10.500 10.500z"/>', fit: '<path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5"/>',
  doc: '<path d="M6.500 3.500h7.500l4 4V20.500h-11.500z"/><path d="M14 3.500V8h4M9.500 12.500h5M9.500 16h5"/>',
  image: '<rect x="3.500" y="5" width="17" height="14" rx="2.500"/><circle cx="9" cy="10" r="1.600"/><path d="M4 17l5-4.500 3.500 3 3-2.500 5 4"/>',
  video: '<rect x="3.500" y="5.500" width="17" height="13" rx="2.500"/><path d="M10 9.500v5l4.500-2.500z"/>', audio: '<path d="M9 17.500V6l9-2v11.500"/><circle cx="6.800" cy="17.500" r="2.300"/><circle cx="15.800" cy="15.500" r="2.300"/>',
  code: '<path d="M8.500 7.500L4 12l4.500 4.500M15.500 7.500L20 12l-4.500 4.500"/>', table: '<rect x="3.500" y="5" width="17" height="14" rx="2.500"/><path d="M3.500 10h17M10 5v14"/>',
  box: '<path d="M4 8l8-4 8 4v8l-8 4-8-4z"/><path d="M4 8l8 4 8-4M12 12v8"/>', pen: '<path d="M4 20l1-4.500L16 4.500l3.500 3.500L8.500 19z"/>',
  bolt: '<path d="M13 3L5 13.500h6L10 21l8-10.500h-6z"/>', clock: '<circle cx="12" cy="12" r="8"/><path d="M12 7.500V12l3 2"/>',
  out: '<path d="M14 5h5v5M19 5l-8 8M11 6H6v12h12v-5"/>', chat: '<path d="M4.500 6.500a2 2 0 0 1 2-2h11a2 2 0 0 1 2 2V14a2 2 0 0 1-2 2H11l-4.500 3.500V16a2 2 0 0 1-2-2z"/>',
  swap: '<path d="M7 4L3.500 7.500 7 11M3.500 7.500H17M17 13l3.500 3.500L17 20M20.500 16.500H7"/>', trash: '<path d="M5 7h14M10 7V4.500h4V7M7 7l1 12.500h8L17 7"/>',
};
export const icon = (n, s = 18) => `<svg class="ic" width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.700" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${I[n] || ''}</svg>`;
export const kindIcon = k => ({ doc: 'doc', pdf: 'doc', html: 'code', image: 'image', video: 'video', audio: 'audio', table: 'table', code: 'code', office: 'doc' }[k] || 'box');

// ---------------------------------------------------------------- characters

const HAT = {
  crown: '<path class="c" d="M-10,-59 V-70 L-5,-64.500 L0,-72 L5,-64.500 L10,-70 V-59 Z"/>',
  beret: '<path class="c" d="M-12,-59 C-13,-70 11,-72 13,-61 C6,-58 -6,-58 -12,-59 Z"/><path class="cl" d="M2,-69 l3,-4"/>',
  cap: '<path class="c" d="M-10,-58 C-10,-70 10,-70 10,-58 Z"/><path class="cl" d="M9,-59 h10"/>',
  beanie: '<path class="c" d="M-10,-57 C-11,-72 11,-72 10,-57 Z"/><circle class="c" cx="0" cy="-71" r="3.200"/>',
  hard: '<path class="c" d="M-12,-58 C-12,-73 12,-73 12,-58 Z"/><path class="cl" d="M-14,-58 h28 M0,-70 v6"/>',
  headset: '<path class="l" d="M-12,-50 C-13,-66 13,-66 12,-50"/><rect class="c" x="-15.500" y="-53" width="5.500" height="9" rx="2.500"/><rect class="c" x="10" y="-53" width="5.500" height="9" rx="2.500"/>',
  detective: '<path class="f" d="M-14,-58 h28 l-4,-2 C9,-70 -9,-70 -10,-60 Z"/><path class="cl" d="M-9,-61 h18"/>',
  grad: '<path class="f" d="M-15,-63 L0,-69 L15,-63 L0,-57 Z"/><path class="cl" d="M11,-62 v8"/><circle class="c" cx="11" cy="-53" r="2"/>',
  wizard: '<path class="f" d="M-14,-58 h28 l-6,-2 L2,-80 L-8,-60 Z"/><circle class="c" cx="1" cy="-66" r="2"/>',
  bow: '<path class="c" d="M0,-61 L-9,-66 V-56 Z M0,-61 L9,-66 V-56 Z"/>',
  party: '<path class="c" d="M-6.500,-60 L0,-78 L6.500,-60 Z"/><circle class="f" cx="0" cy="-79" r="2.400"/>',
  toque: '<path class="s thin" d="M-9,-59 V-65 C-14,-67 -11,-76 -4,-72.500 C-2,-78 5,-78 6,-72.500 C12,-75 14,-66 9,-65 V-59 Z"/><path class="cl" d="M-9,-61.500 h18"/>',
  tophat: '<path class="f" d="M-13,-59 h26 v-2.500 h-5.500 v-13 h-15 v13 h-5.500 Z"/><path class="cl" d="M-7.500,-63.500 h15"/>',
  visor: '<path class="cl" d="M-10,-59 C-10,-67 10,-67 10,-59 M8,-59 h11"/>',
  antenna: '<path class="l" d="M0,-60 V-72"/><circle class="c" cx="0" cy="-74" r="3.200"/>',
  cowboy: '<path class="c" d="M-17,-58 C-10,-55 10,-55 17,-58 C12,-61 9,-60 8,-61 C8,-72 -8,-72 -8,-61 C-9,-60 -12,-61 -17,-58 Z"/>',
  propeller: '<path class="c" d="M-9,-58 C-9,-68 9,-68 9,-58 Z"/><path class="l" d="M0,-66 v-5"/><path class="f prop" d="M-9,-72 h18 v2.400 h-18 z"/>',
  bucket: '<path class="c" d="M-9,-58 L-7,-69 H7 L9,-58 Z"/><path class="cl" d="M-13,-58 h26"/>',
  bun: '<circle class="f" cx="0" cy="-65" r="5.500"/><path class="cl" d="M-4,-61 h8"/>',
  band: '<path class="cl" style="stroke-width:4" d="M-11,-54 C-6,-58 6,-58 11,-54"/>',
};

// Origin at the hips. Standing feet touch y=23. `sit` lowers the body; the desk hides the legs.
export const person = (hat = 'cap') => `<g class="bd">
<g class="legs"><rect class="s lg a" x="-10.500" y="-8" width="9" height="31" rx="4.500"/><rect class="s lg b" x="1.500" y="-8" width="9" height="31" rx="4.500"/></g>
<path class="s arm la" d="M-15,-30 L-19,-11"/><path class="s arm ra" d="M15,-30 L19,-11"/>
<path class="s shirt" d="M-16,-28 Q-16,-38 -7,-38 H7 Q16,-38 16,-28 V-9 Q16,-4 11,-4 H-11 Q-16,-4 -16,-9 Z"/>
<circle class="s" cx="0" cy="-49" r="11.500"/><g class="hat">${HAT[hat] || HAT.cap}</g>
<g class="hands"><circle class="s thin" cx="-9" cy="-19" r="3.600"/><circle class="s thin" cx="9" cy="-19" r="3.600"/></g>
<g class="held"><rect class="s boxc" x="-13" y="-29" width="26" height="20" rx="5"/><path class="tape" d="M-13,-20 h26 M0,-29 v20"/></g></g>`;

export const avatar = (hat, color, size = 44) => `<svg class="av" width="${size}" height="${size * 1.180}" viewBox="-24 -84 48 96" style="--c:${color}" aria-hidden="true">${person(hat)}</svg>`;

export const chair = '<path class="s soft" d="M-17,-36 Q-17,-42 -11,-42 H11 Q17,-42 17,-36 V-4 H-17 Z"/><path class="l" d="M0,6 V18 M-12,23 L0,18 L12,23"/><ellipse class="s soft" cx="0" cy="4" rx="17" ry="5"/>';

// The desk hides the legs of whoever sits behind it. Machines stand on its top, at y = -14.
export const desk = '<rect class="shadow" x="-52" y="24" width="180" height="9" rx="4.500"/><rect class="s front" x="-48" y="-8" width="172" height="34" rx="9"/><rect class="s" x="-52" y="-14" width="180" height="11" rx="5.500"/><rect class="c" x="-38" y="6" width="26" height="4.500" rx="2.250" opacity=".9"/>';

const screen = inner => `<rect class="s" x="38" y="-72" width="66" height="46" rx="7"/>${inner}<path class="l" d="M71,-26 v8 M58,-16 h26"/>`;
const M = {
  podium: `<rect class="s" x="26" y="-76" width="86" height="52" rx="9"/><circle class="ring" cx="69" cy="-50" r="11"/><path class="l" d="M69,-24 v8 M54,-16 h30"/><circle class="led" cx="102" cy="-66" r="3"/>`,
  code: screen('<path class="cl ln" d="M47,-60 h24"/><path class="t" d="M47,-51 h40 M53,-43 h22 M47,-35 h30"/>'),
  design: `<rect class="s" x="34" y="-70" width="74" height="50" rx="9" transform="rotate(-4 71 -45)"/><circle class="c grow" cx="56" cy="-48" r="9"/><rect class="cl nf" x="72" y="-58" width="22" height="22" rx="5"/><path class="l pen" d="M98,-24 l9,-15"/>`,
  paint: `<path class="l" d="M52,-14 l9,-64 M94,-14 l-9,-64 M73,-80 v66"/><rect class="s" x="46" y="-70" width="54" height="42" rx="4"/><circle class="c grow" cx="61" cy="-54" r="7"/><circle class="c" cx="78" cy="-44" r="9" opacity=".45"/><circle class="f" cx="88" cy="-58" r="4"/>`,
  model3d: `<path class="l" d="M44,-14 v-62 h58 v62 M44,-58 h58"/><rect class="c rise" x="62" y="-34" width="22" height="18" rx="2"/><g class="head"><rect class="f" x="58" y="-63" width="12" height="9" rx="2"/><path class="cl" d="M64,-54 v5"/></g>`,
  write: `<rect class="s paper" x="56" y="-62" width="34" height="34" rx="3"/><path class="t paper" d="M62,-54 h22 M62,-47 h22 M62,-40 h14"/><rect class="s" x="42" y="-36" width="62" height="22" rx="7"/><path class="cl" d="M52,-25 h42"/>`,
  research: `<circle class="s" cx="62" cy="-46" r="19"/><path class="t" d="M43,-46 h38 M62,-65 c-10,10 -10,28 0,38 M62,-65 c10,10 10,28 0,38"/><path class="l" d="M62,-27 v11 M52,-16 h20"/><g class="scan"><circle class="cl nf" cx="96" cy="-42" r="9.500"/><path class="l" d="M103,-35 l8,10"/></g>`,
  data: screen('<rect class="c b1" x="48" y="-48" width="9" height="16" rx="2"/><rect class="c b2" x="62" y="-60" width="9" height="28" rx="2"/><rect class="c b3" x="76" y="-52" width="9" height="20" rx="2"/><rect class="c b1" x="90" y="-42" width="6" height="10" rx="2" opacity=".5"/>'),
  finance: `<rect class="s" x="40" y="-62" width="48" height="48" rx="8"/><circle class="cl nf" cx="64" cy="-38" r="11"/><path class="l dial" d="M64,-38 v-8"/><ellipse class="c" cx="106" cy="-18" rx="11" ry="4"/><ellipse class="c coin" cx="106" cy="-24" rx="11" ry="4"/><ellipse class="c coin2" cx="106" cy="-30" rx="11" ry="4"/>`,
  audio: `<rect class="s" x="36" y="-36" width="56" height="22" rx="7"/><path class="t" d="M48,-31 v12 M60,-31 v12 M72,-31 v12 M84,-31 v12"/><circle class="c k1" cx="48" cy="-27" r="3"/><circle class="c k2" cx="60" cy="-22" r="3"/><circle class="c k1" cx="72" cy="-25" r="3"/><circle class="c k2" cx="84" cy="-28" r="3"/><rect class="s" x="96" y="-62" width="22" height="48" rx="7"/><circle class="c pulse" cx="107" cy="-30" r="6.500"/><circle class="f" cx="107" cy="-50" r="3"/>`,
  video: `<path class="l" d="M68,-38 l-13,24 M68,-38 l13,24 M68,-38 v24"/><rect class="s" x="46" y="-66" width="44" height="28" rx="7"/><circle class="cl nf" cx="68" cy="-52" r="8.500"/><path class="s" d="M90,-58 l12,-6 v24 l-12,-6 z"/><circle class="rec" cx="54" cy="-60" r="2.800"/>`,
  marketing: `<path class="s" d="M42,-48 l36,-17 v42 l-36,-17 z"/><path class="l" d="M52,-36 v14 h9"/><path class="cl nf wave" d="M87,-52 q8,8 0,16"/><path class="cl nf wave w2" d="M95,-59 q13,15 0,30"/>`,
  qa: `<rect class="s" x="38" y="-70" width="44" height="56" rx="7"/><rect class="f" x="52" y="-74" width="16" height="8" rx="3"/><path class="cl nf tick" d="M47,-52 l4,4 l8,-9"/><path class="cl nf tick t2" d="M47,-35 l4,4 l8,-9"/><path class="t" d="M64,-50 h10 M64,-33 h10"/><g class="stamp"><path class="l" d="M100,-30 v-16"/><circle class="s" cx="100" cy="-50" r="5"/><rect class="f" x="89" y="-30" width="22" height="9" rx="3"/></g>`,
  servers: `<rect class="s" x="46" y="-82" width="50" height="68" rx="8"/><path class="t" d="M46,-65 h50 M46,-48 h50 M46,-31 h50"/><circle class="led" cx="57" cy="-73.500" r="3"/><circle class="led d2" cx="57" cy="-56.500" r="3"/><circle class="led d3" cx="57" cy="-39.500" r="3"/><circle class="led d2" cx="57" cy="-22.500" r="3"/><path class="t" d="M68,-73.500 h18 M68,-56.500 h18 M68,-39.500 h18 M68,-22.500 h18"/>`,
  legal: `<path class="l" d="M72,-78 v62 M58,-16 h28"/><g class="swing"><path class="l" d="M46,-66 h52"/><path class="t" d="M46,-66 l-8,18 M46,-66 l8,18 M98,-66 l-8,18 M98,-66 l8,18"/><path class="c" d="M36,-48 h20 q-10,11 -20,0 z"/><path class="c" d="M88,-48 h20 q-10,11 -20,0 z"/></g><circle class="f" cx="72" cy="-78" r="3"/>`,
  workshop: `<g class="gear"><circle class="cl nf" cx="60" cy="-40" r="16" stroke-dasharray="7 5.560" style="stroke-width:6"/><circle class="s" cx="60" cy="-40" r="6"/></g><g class="gear rev"><circle class="l nf" cx="92" cy="-30" r="10" stroke-dasharray="5 3.980" style="stroke-width:5"/></g><path class="l" d="M40,-16 h70"/>`,
  meter: `<path class="s" d="M38,-20 a34,34 0 0 1 68,0 z"/><path class="t" d="M46,-24 l5,-1 M52,-40 l4,3 M72,-50 v5 M92,-40 l-4,3 M98,-24 l-5,-1"/><path class="cl needle" d="M72,-22 L58,-42"/><circle class="f" cx="72" cy="-22" r="3.500"/>`,
  lab: `<path class="s" d="M64,-76 h16 M67,-76 v20 l-15,30 q-3,10 7,10 h30 q10,0 7,-10 l-15,-30 v-20"/><path class="c" d="M57,-34 h30 l8,16 q2,6 -5,6 h-36 q-7,0 -5,-6 z" opacity=".85"/><circle class="c bub" cx="68" cy="-44" r="3"/><circle class="c bub b2" cx="77" cy="-50" r="2.200"/><circle class="s thin bub b3" cx="72" cy="-58" r="2.600"/>`,
  people: `<rect class="s" x="36" y="-72" width="46" height="30" rx="12"/><path class="s" d="M48,-43 l-4,9 l12,-9"/><circle class="f dot" cx="50" cy="-57" r="2.400"/><circle class="f dot d2" cx="59" cy="-57" r="2.400"/><circle class="f dot d3" cx="68" cy="-57" r="2.400"/><rect class="c" x="68" y="-46" width="42" height="26" rx="11"/><path class="c" d="M98,-22 l5,8 l-13,-7"/>`,
  archive: `<rect class="s" x="44" y="-78" width="48" height="64" rx="7"/><path class="t" d="M44,-36 h48"/><path class="cl" d="M62,-26 h12"/><g class="drawer"><rect class="s" x="44" y="-60" width="48" height="22" rx="4"/><path class="cl" d="M62,-49 h12"/><rect class="s thin" x="52" y="-72" width="18" height="14" rx="2"/></g>`,
  planning: `<rect class="s" x="34" y="-78" width="76" height="56" rx="8"/><path class="t" d="M59,-78 v56 M85,-78 v56"/><rect class="c" x="40" y="-70" width="13" height="10" rx="2.500"/><rect class="f" x="40" y="-56" width="13" height="10" rx="2.500" opacity=".25"/><rect class="c note" x="65" y="-70" width="13" height="10" rx="2.500" opacity=".6"/><rect class="f" x="91" y="-70" width="13" height="10" rx="2.500" opacity=".25"/><path class="l" d="M46,-22 l-4,8 M98,-22 l4,8"/>`,
  support: `<path class="l nf" d="M50,-36 a22,22 0 0 1 44,0"/><rect class="c" x="43" y="-40" width="11" height="20" rx="5.500"/><rect class="c" x="90" y="-40" width="11" height="20" rx="5.500"/><path class="l nf" d="M95,-20 q0,8 -16,8"/><circle class="f" cx="77" cy="-12" r="3"/><path class="cl nf wave" d="M108,-46 q6,6 0,12"/><path class="cl nf wave w2" d="M36,-46 q-6,6 0,12"/>`,
  shop: `<path class="l" d="M44,-14 v-44 M104,-14 v-44"/><path class="c" d="M36,-62 h76 l-6,-16 h-64 z"/><path class="s" d="M36,-62 q9.500,11 19,0 q9.500,11 19,0 q9.500,11 19,0 q9.500,11 19,0"/><rect class="s" x="60" y="-36" width="28" height="22" rx="5"/><path class="cl" d="M68,-28 h12"/><circle class="c coin" cx="74" cy="-42" r="3.500"/>`,
};
export const machine = kind => M[kind] || M.write;
export const STATIONS = Object.keys(M);
export const HATS = Object.keys(HAT);

// A parcel on a desk. Reports and documents look like a page, the rest like a box.
export const parcel = page => page
  ? '<path class="s" d="M-9,-22 h12 l6,6 v18 h-18 z"/><path class="t" d="M3,-22 v6 h6 M-4,-9 h8 M-4,-4 h8"/><rect class="c" x="-9" y="-1" width="18" height="3" rx="1.500"/>'
  : '<rect class="s boxc" x="-12" y="-17" width="24" height="18" rx="4.500"/><path class="tape" d="M-12,-9 h24 M0,-17 v18"/>';
