import { closeGaps } from './pageLayout.js';
import { BLOCK_TYPES, HIDEABLE, newBlockId } from './infoBlocks.js';

// Ready-made pages and shared layouts are the same thing: places for the parts
// of the page, info blocks, and slots for groups – g1, g2 … in the order the
// groups have. Nothing in them points to a tile, a group or a picture of
// whoever made them. No imports from the page itself, so it can be tested alone.
//   { name, desktop: { <part|g1|i…>: {x, y, w, h} }, tablet, blocks, hidden, settingsApart, rest }
// rest: how wide the groups are that no slot is left for.

const b = (type, opt = {}, style = {}) => ({ type, opt, style });
const at = (x, y, w, h) => ({ x, y, w, h });

export const TEMPLATES = [
  {
    id: 'start', name: 'Startseite', text: 'Große Uhr und Suche in der Mitte, darunter die Gruppen',
    hidden: ['title', 'greet'], rest: 12,
    blocks: { i1: b('clock', { greet: true }, { bg: 'none' }), i2: b('weather', {}, { bg: 'glass' }), i3: b('status', {}, { bg: 'glass' }) },
    desktop: { boards: at(0, 0, 2, 1), tools: at(9, 0, 3, 2), i1: at(3, 1, 6, 6), search: at(3, 7, 6, 2), i2: at(3, 9, 3, 3), i3: at(6, 9, 3, 3), g1: at(0, 12, 12, 5) },
    tablet: { boards: at(0, 0, 4, 1), tools: at(7, 0, 5, 2), i1: at(1, 2, 10, 6), search: at(1, 8, 10, 2), i2: at(1, 10, 5, 3), i3: at(6, 10, 5, 3), g1: at(0, 13, 12, 5) },
  },
  {
    id: 'control', name: 'Kommandozentrale', text: 'Systemwerte, Status und Termine links, die Gruppen daneben',
    hidden: ['greet'], rest: 12,
    blocks: { i1: b('system'), i2: b('status'), i3: b('agenda'), i4: b('weather') },
    desktop: { title: at(0, 0, 2, 1), boards: at(2, 0, 2, 1), search: at(4, 0, 5, 2), tools: at(9, 0, 3, 2), i1: at(0, 2, 3, 6), i2: at(0, 8, 3, 3), i4: at(0, 11, 3, 5), i3: at(0, 16, 3, 6),
      g1: at(3, 2, 9, 5), g2: at(3, 7, 5, 5), g3: at(8, 7, 4, 5), g4: at(3, 12, 5, 5), g5: at(8, 12, 4, 5) },
    tablet: { title: at(0, 0, 4, 1), boards: at(4, 0, 3, 1), tools: at(7, 0, 5, 2), search: at(0, 2, 12, 2), i1: at(0, 4, 6, 5), i4: at(6, 4, 6, 5), i2: at(0, 9, 6, 4), i3: at(6, 9, 6, 4), g1: at(0, 13, 12, 5) },
  },
  {
    id: 'wall', name: 'Wand-Tablet', text: 'Uhr und Wetter groß, darunter Termine und Status – aus der Entfernung lesbar',
    hidden: ['title', 'greet'], rest: 12,
    blocks: { i1: b('clock'), i2: b('weather'), i3: b('agenda'), i4: b('status') },
    desktop: { i1: at(0, 0, 6, 6), i2: at(6, 0, 6, 6), i3: at(0, 6, 7, 8), i4: at(7, 6, 5, 4), boards: at(7, 10, 2, 1), tools: at(9, 10, 3, 2), search: at(7, 12, 5, 2), g1: at(0, 14, 6, 5), g2: at(6, 14, 6, 5) },
    tablet: { i1: at(0, 0, 6, 6), i2: at(6, 0, 6, 6), i3: at(0, 6, 7, 7), i4: at(7, 6, 5, 4), boards: at(7, 10, 5, 1), tools: at(7, 11, 5, 2), search: at(0, 13, 12, 2), g1: at(0, 15, 12, 5) },
  },
  {
    id: 'family', name: 'Familie', text: 'Fotos, Termine und ein Notizzettel neben Uhr und Wetter',
    hidden: ['title', 'greet'], rest: 12,
    blocks: { i1: b('clock', { greet: true }), i2: b('photo'), i3: b('agenda'), i4: b('weather'), i5: b('text', { look: 'note' }) },
    desktop: { boards: at(0, 0, 2, 1), search: at(3, 0, 6, 2), tools: at(9, 0, 3, 2), i1: at(0, 2, 4, 5), i2: at(4, 2, 8, 9), i4: at(0, 7, 4, 4), i3: at(0, 11, 7, 6), i5: at(7, 11, 5, 6), g1: at(0, 17, 12, 5) },
    tablet: { boards: at(0, 0, 5, 1), tools: at(7, 0, 5, 2), search: at(0, 2, 12, 2), i1: at(0, 4, 5, 5), i2: at(5, 4, 7, 9), i4: at(0, 9, 5, 4), i3: at(0, 13, 6, 6), i5: at(6, 13, 6, 6), g1: at(0, 19, 12, 5) },
  },
  {
    id: 'minimal', name: 'Minimal', text: 'Eine kleine Uhr, die Suche und drei Spalten Gruppen',
    hidden: ['title', 'greet'], rest: 4,
    blocks: { i1: b('clock', { date: false }, { bg: 'none' }) },
    desktop: { i1: at(0, 0, 3, 2), search: at(3, 0, 4, 2), boards: at(7, 0, 2, 1), tools: at(9, 0, 3, 2), g1: at(0, 2, 4, 5), g2: at(4, 2, 4, 5), g3: at(8, 2, 4, 5) },
    tablet: { i1: at(0, 0, 4, 2), boards: at(4, 0, 3, 1), tools: at(7, 0, 5, 2), search: at(0, 2, 12, 2), g1: at(0, 4, 6, 5), g2: at(6, 4, 6, 5) },
  },
];

const slotNo = (id) => (/^g\d{1,4}$/.test(id) ? Number(id.slice(1)) : 0);

// The layout a template makes of this page.
//   groupIds: the groups in their order. current: the layout until now – its
//   info blocks are used again where the kind fits (with their settings) and
//   otherwise go below, so no note and no picture is lost.
//   sources: { weather: [{id}], … } to fill blocks that take their data from a tile.
//   keepEmpty: also blocks without a source (they ask for one).
// A block still exactly as a template brings it: nothing of one's own is lost without it.
function untouched(b) {
  const bare = (o) => JSON.stringify(Object.entries(o || {}).sort());
  return TEMPLATES.some((tpl) => Object.values(tpl.blocks || {}).some((x) => x.type === b.type && bare(x.opt) === bare(b.opt) && bare(x.style) === bare(b.style)));
}

export function applyTemplate(tpl, { groupIds = [], current = null, sources = {}, keepEmpty = false } = {}) {
  const blocks = {};
  const idOf = {}; // the template's block → the block on this page
  const left = { ...(current?.blocks || {}) };
  for (const [key, raw] of Object.entries(tpl.blocks || {})) {
    const def = BLOCK_TYPES[raw.type];
    if (!def) continue;
    const old = Object.keys(left).find((id) => left[id].type === raw.type);
    if (old) {
      idOf[key] = old;
      blocks[old] = left[old];
      delete left[old];
      continue;
    }
    const tile = def.source ? sources[def.source]?.[0]?.id || 0 : 0;
    // The weather can be set up for a place of its own; the others are nothing without a tile.
    if (def.source && !tile && raw.type !== 'weather' && !keepEmpty) continue;
    const id = newBlockId({ ...blocks, ...left });
    idOf[key] = id;
    blocks[id] = { type: raw.type, ...(def.source ? { tile } : {}), ...(raw.opt && Object.keys(raw.opt).length ? { opt: { ...raw.opt } } : {}), ...(raw.style && Object.keys(raw.style).length ? { style: { ...raw.style } } : {}) };
  }
  for (const id of Object.keys(left)) if (untouched(left[id])) delete left[id];
  Object.assign(blocks, left);

  const place = (from, before) => {
    const all = [];
    const used = [];
    const taken = new Set();
    for (const [key, p] of Object.entries(from || {})) {
      const n = slotNo(key);
      const id = n ? (groupIds[n - 1] != null ? 'g' + groupIds[n - 1] : null) : key in (tpl.blocks || {}) ? idOf[key] : key;
      all.push({ id: id || '-' + key, ...p });
      if (!id) continue;
      used.push({ id, ...p });
      taken.add(id);
    }
    // Slots nobody fills close up.
    const list = closeGaps(all, used);
    let y = Math.max(0, ...list.map((i) => i.y + i.h));
    let x = 0;
    const w = tpl.rest || 12;
    for (const g of groupIds) {
      if (taken.has('g' + g)) continue;
      if (x + w > 12) { x = 0; y += 5; }
      list.push({ id: 'g' + g, x, y, w, h: 5 });
      x += w;
    }
    y = Math.max(0, ...list.map((i) => i.y + i.h));
    for (const id of Object.keys(left)) {
      const size = before?.[id] || BLOCK_TYPES[left[id].type]?.size || { w: 4, h: 4 };
      list.push({ id, x: 0, y, w: size.w, h: size.h });
      y += size.h;
    }
    return Object.fromEntries(list.map(({ id, x: px, y: py, w: pw, h: ph }) => [id, { x: px, y: py, w: pw, h: ph }]));
  };
  const out = { mode: 'free', desktop: place(tpl.desktop, current?.desktop) };
  if (tpl.tablet) out.tablet = place(tpl.tablet, current?.tablet || current?.desktop);
  if (Object.keys(blocks).length) out.blocks = blocks;
  if (tpl.hidden?.length) out.hidden = [...tpl.hidden];
  if (tpl.settingsApart) out.settingsApart = true;
  return out;
}

// Groups measured on the page are often lower than their slot: what is below
// follows up, so an empty group leaves no hole.
export function tighten(before, after) {
  const list = (p) => Object.entries(p).map(([id, v]) => ({ id, ...v }));
  return Object.fromEntries(closeGaps(list(before), list(after)).map(({ id, ...v }) => [id, v]));
}

// ---- sharing ----
// What a shared block takes along: how it looks and works. Not: texts, places,
// dates, pictures, or which tile it belongs to.
const SHARED_OPTS = {
  clock: ['face', 'font', 'seconds', 'date', 'greet'],
  weather: ['mood', 'hours', 'days', 'units'],
  text: ['look'],
  countdown: ['yearly'],
  photo: ['every', 'zoom'],
  system: ['rest'],
  heatmap: ['days'],
};
const STYLES = ['bg', 'scale', 'align', 'accent', 'phone'];
const plain = (v) => typeof v === 'boolean' || (typeof v === 'number' && Number.isFinite(v)) || (typeof v === 'string' && v.length <= 60);
const pick = (from, keys) => Object.fromEntries(keys.filter((k) => from && typeof from === 'object' && plain(from[k])).map((k) => [k, from[k]]));
const PARTS = ['title', 'boards', 'greet', 'search', 'tools', 'settings'];

export function shareLayout(layout, groupIds, name = '') {
  const slot = Object.fromEntries(groupIds.map((g, i) => ['g' + g, 'g' + (i + 1)]));
  const kinds = Object.entries(layout.blocks || {}).filter(([, x]) => BLOCK_TYPES[x?.type]);
  const key = Object.fromEntries(kinds.map(([id], i) => [id, 'i' + (i + 1)]));
  const places = (from) => {
    if (!from) return undefined;
    const out = {};
    for (const [id, p] of Object.entries(from)) {
      const k = slot[id] || key[id] || (PARTS.includes(id) ? id : null);
      if (k) out[k] = { x: p.x, y: p.y, w: p.w, h: p.h };
    }
    return out;
  };
  return {
    heimdeckLayout: 1,
    name,
    desktop: places(layout.desktop),
    tablet: places(layout.tablet),
    blocks: Object.fromEntries(kinds.map(([id, x]) => [key[id], { type: x.type, opt: pick(x.opt, SHARED_OPTS[x.type] || []), style: pick(x.style, STYLES) }])),
    hidden: (layout.hidden || []).filter((h) => HIDEABLE.includes(h)),
    settingsApart: !!layout.settingsApart,
  };
}

// Reads a shared layout; anything unknown in it is left out. null: not one.
export function readShared(text) {
  let v;
  try {
    v = JSON.parse(text);
  } catch {
    return null;
  }
  if (!v || typeof v !== 'object' || v.heimdeckLayout !== 1) return null;
  const blocks = {};
  for (const [id, x] of Object.entries(v.blocks || {}).slice(0, 40)) {
    if (!/^i\d{1,3}$/.test(id) || !Object.hasOwn(BLOCK_TYPES, x?.type)) continue;
    const style = pick(x.style, STYLES);
    if (style.accent && !/^#[0-9a-f]{6}$/i.test(style.accent)) delete style.accent;
    if (style.bg && !['card', 'glass', 'none'].includes(style.bg)) delete style.bg;
    if (style.align && !['left', 'center', 'right'].includes(style.align)) delete style.align;
    if ('scale' in style && !(style.scale >= 0.5 && style.scale <= 3)) delete style.scale;
    blocks[id] = { type: x.type, opt: pick(x.opt, SHARED_OPTS[x.type] || []), style };
  }
  const int = (n, lo, hi) => Math.max(lo, Math.min(hi, Math.round(Number(n)) || 0));
  const places = (from) => {
    if (!from || typeof from !== 'object') return undefined;
    const out = {};
    for (const [k, p] of Object.entries(from).slice(0, 200)) {
      if (!p || !(PARTS.includes(k) || slotNo(k) || Object.hasOwn(blocks, k))) continue;
      const w = int(p.w, 1, 12);
      out[k] = { x: int(p.x, 0, 12 - w), y: int(p.y, 0, 1000), w, h: int(p.h, 1, 80) };
    }
    return Object.keys(out).length ? out : undefined;
  };
  const desktop = places(v.desktop);
  const tablet = places(v.tablet);
  if (!desktop && !tablet) return null;
  return {
    name: String(v.name || '').slice(0, 60), desktop: desktop || tablet, tablet, blocks, rest: 12,
    hidden: (Array.isArray(v.hidden) ? v.hidden : []).filter((h) => HIDEABLE.includes(h)), settingsApart: v.settingsApart === true,
  };
}
