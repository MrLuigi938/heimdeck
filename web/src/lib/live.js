// The light (from Moon Jelly): a form of moving light, a palette and a pattern
// on top, drawn with CSS only (see ambient.css). It is one line of the
// background value, "live:<form>:<palette>:<pattern>:<strength>:<speed>"; the
// other lines are pictures under it (backgrounds.js). Without pictures it
// lies on the theme's own background colour.

export const LIVE_STYLES = [
  { id: 'aurora', name: 'Polarlicht', text: 'Schwingende Lichtbänder wie Nordlicht' },
  { id: 'orbs', name: 'Lichtkugeln', text: 'Weiche Lichter, die durch den Raum treiben' },
  { id: 'waves', name: 'Wellen', text: 'Übereinanderliegende, fließende Wellen' },
  { id: 'rays', name: 'Lichtstrahlen', text: 'Langsam kreisende Strahlen' },
  { id: 'mesh', name: 'Farbstrom', text: 'Kreisender Verlauf aus allen Farben' },
  { id: 'geo', name: 'Geometrie', text: 'Schwebende Ringe und Formen' },
  { id: 'plain', name: 'Schlicht', text: 'Nur die Grundfarbe' },
];

export const LIVE_PALETTES = [
  { id: 'aurora', name: 'Aurora', base: '#070a12', c: ['#4c63ff', '#a855f7', '#0ea5c8', '#ec4899'] },
  { id: 'tiefsee', name: 'Tiefsee', base: '#04101a', c: ['#0ea5e9', '#1d4ed8', '#14b8a6', '#0369a1'] },
  { id: 'abendrot', name: 'Abendrot', base: '#140812', c: ['#f97316', '#db2777', '#7c3aed', '#f59e0b'] },
  { id: 'wald', name: 'Wald', base: '#06110c', c: ['#10b981', '#0d9488', '#84cc16', '#0e7490'] },
  { id: 'rose', name: 'Rosé', base: '#120a10', c: ['#f472b6', '#c084fc', '#fb7185', '#e879f9'] },
  { id: 'neon', name: 'Neon', base: '#05040c', c: ['#22d3ee', '#f0abfc', '#a3e635', '#818cf8'] },
  { id: 'gold', name: 'Gold', base: '#0d0a06', c: ['#f59e0b', '#fbbf24', '#b45309', '#fde68a'] },
  { id: 'graphit', name: 'Graphit', base: '#0b0c0f', c: ['#94a3b8', '#64748b', '#cbd5e1', '#475569'] },
];

export const LIVE_PATTERNS = [
  { id: 'none', name: 'Keins' },
  { id: 'dots', name: 'Punkte' },
  { id: 'grid', name: 'Raster' },
  { id: 'hex', name: 'Waben' },
  { id: 'lines', name: 'Linien' },
  { id: 'grain', name: 'Körnung' },
];

export const LIVE_DEFAULT = { style: 'aurora', palette: 'aurora', pattern: 'dots', strength: 100, speed: 50 };

const ids = (list) => new Set(list.map((x) => x.id));
const styleIds = ids(LIVE_STYLES), paletteIds = ids(LIVE_PALETTES), patternIds = ids(LIVE_PATTERNS);
const clamp = (n, lo, hi, d) => (Number.isFinite(n) ? Math.min(hi, Math.max(lo, Math.round(n))) : d);

/** The living background of a line, or null. Unknown parts take the default. */
export function parseLive(line) {
  const m = /^live:(.*)$/.exec(String(line || '').trim());
  if (!m) return null;
  const [style, palette, pattern, strength, speed] = m[1].split(':');
  return {
    style: styleIds.has(style) ? style : LIVE_DEFAULT.style,
    palette: paletteIds.has(palette) ? palette : LIVE_DEFAULT.palette,
    pattern: patternIds.has(pattern) ? pattern : LIVE_DEFAULT.pattern,
    strength: clamp(Number(strength), 20, 160, LIVE_DEFAULT.strength),
    speed: clamp(Number(speed), 0, 100, LIVE_DEFAULT.speed),
  };
}

export const formatLive = (l) => `live:${l.style}:${l.palette}:${l.pattern}:${l.strength}:${l.speed}`;

/** The light of a whole background value (any of its lines), or null. */
export const liveOf = (value) => String(value || '').split('\n').map(parseLive).find(Boolean) || null;

/** The first colour of the light's palette (the accent "from the light"). */
export const liveAccent = (l) => (LIVE_PALETTES.find((x) => x.id === l?.palette) || LIVE_PALETTES[0]).c[0];

/** CSS variables for a living background, in the dark or light look. */
export function liveVars(l, mode = 'dark') {
  const p = LIVE_PALETTES.find((x) => x.id === l.palette) || LIVE_PALETTES[0];
  const light = mode === 'light';
  return {
    '--amb-1': p.c[0], '--amb-2': p.c[1], '--amb-3': p.c[2], '--amb-4': p.c[3],
    // Light colours on a light ground: a bit less, so text stays readable.
    '--amb-k': String((l.strength / 100) * (light ? 0.7 : 1)),
    // Speed 50 = the designed durations; 0 stands still (see ambient.css).
    '--amb-f': String(Math.pow(3, (50 - l.speed) / 50)),
    '--pat-o': light ? '.10' : '.08',
    '--pat-c': light ? '#1b2033' : '#ffffff',
  };
}

export const liveStyleString = (l, mode) => Object.entries(liveVars(l, mode)).map(([k, v]) => `${k}:${v}`).join(';');
