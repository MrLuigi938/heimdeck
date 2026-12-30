// Workflows (automations): shared helpers of the list and the flow view.
import { t, i18n } from './i18n.svelte.js';

export const DAYS = [1, 2, 3, 4, 5, 6, 0];
// 7 January 2024 was a Sunday.
export const dayName = (d) => new Date(2024, 0, 7 + d).toLocaleDateString(i18n.lang, { weekday: 'short' });
export const EVENTS = ['Bewegung', 'Person', 'Fahrzeug', 'Tier', 'Klingel', 'Bereich betreten', 'Sabotage'];
export const COOLDOWNS = [5, 15, 60, 360, 1440];

export const blankTrigger = (kind = 'time') => ({ kind, time: '07:00', days: [], tile: 0, for: kind === 'value' ? 0 : 2, stat: '', op: '>', value: '', event: '', match: '', gone: false, prompt: '', every: 60, ext: false, date: '', yearly: false, shift: 0, within: kind === 'forecast' ? 14 : 60 });
export const FLAGS = -(2 ** 52); // the "tile" of the person's own flags (flagsTile on the server)
export const EVERY = [5, 10, 15, 30, 60, 120, 180, 240, 360, 720];
export const SPANS = [15, 30, 60, 180, 360, 720, 1440, 4320, 10080];
export const WATCH_EVERY = [15, 30, 60, 180, 360, 1440];
export const blankCond = () => ({ kind: 'value', tile: 0, stat: '', op: '>', value: '', ext: false, event: 'day', from: '22:00', to: '06:00', days: [] });
export const blankStep = (kind = 'notify') => {
  switch (kind) {
    case 'wait':
      return { kind, minutes: 10 };
    case 'until':
      return { kind, if: blankCond(), minutes: 60, onFail: '' };
    case 'ask':
      return { kind, text: '', options: [t('Ja'), t('Nein')], minutes: 60, onFail: '' };
    case 'ai':
      return { kind, text: '', report: false, retry: 0, onFail: '' };
    case 'flag':
      return { kind, flag: '', op: '=', value: '' };
    case 'if':
      return { kind, if: blankCond(), then: [], else: [] };
    case 'button':
      return { kind, tile: 0, action: '', params: null, confirm: '', retry: 0, onFail: '' };
    case 'scene':
      return { kind, scene: '' };
    case 'http':
      return { kind, method: 'POST', url: '', text: '', headers: '', pick: '', retry: 0, onFail: '' };
    default:
      return { kind: 'notify', text: '', report: false, review: false, camera: 0, channels: [] };
  }
};
export const blankWorkflow = () => ({
  name: '', on: true, noAsk: false, all: false, anyCond: false, cooldown: 60,
  triggers: [blankTrigger()], only: { from: '', to: '', days: [] }, conds: [], steps: [blankStep()],
});

// A copy with every field the editor shows, from a saved workflow or an AI draft.
export function editable(w) {
  const fill = (s) => {
    const b = blankStep(s.kind);
    const out = { ...b, ...s };
    if (s.kind === 'until') out.if = { ...blankCond(), ...(s.if || {}) };
    if (s.kind === 'if') {
      out.if = { ...blankCond(), ...(s.if || {}) };
      out.then = (s.then || []).map(fill);
      out.else = (s.else || []).map(fill);
    }
    return out;
  };
  const c = JSON.parse(JSON.stringify(w));
  return {
    ...blankWorkflow(), ...c,
    triggers: (c.triggers?.length ? c.triggers : [blankTrigger()]).map((x) => ({ ...blankTrigger(x.kind), ...x })),
    only: { from: '', to: '', days: [], ...(c.only || {}) },
    conds: (c.conds || []).map((x) => ({ ...blankCond(), ...x })),
    steps: (c.steps || []).map(fill),
  };
}

// For saving: numbers as numbers, nothing the server does not need.
export function forSave(w) {
  const num = (v) => Number(v) || 0;
  const step = (s) => {
    const out = { ...s, tile: num(s.tile), camera: num(s.camera), minutes: num(s.minutes), retry: num(s.retry) };
    if (s.kind === 'until') out.if = { ...s.if, tile: num(s.if.tile) };
    if (s.kind === 'if') {
      out.if = { ...s.if, tile: num(s.if.tile) };
      out.then = s.then.map(step);
      out.else = s.else.map(step);
    }
    return out;
  };
  return {
    ...w,
    cooldown: num(w.cooldown) || 60,
    triggers: w.triggers.map((x) => ({ ...x, tile: num(x.tile), for: num(x.for), every: num(x.every), shift: num(x.shift), within: num(x.within) })),
    conds: w.conds.map((x) => ({ ...x, tile: num(x.tile) })),
    steps: w.steps.map(step),
  };
}

export function hostOf(u) {
  try {
    return new URL(u).host;
  } catch {
    return '';
  }
}

function days(list) {
  if (!list?.length || list.length === 7) return '';
  return DAYS.filter((d) => list.includes(d)).map(dayName).join(', ');
}
const tileName = (x, tiles) => (Number(x.tile) === FLAGS ? t('Merker') : '') || x.tileName || tiles?.find((y) => y.id === Number(x.tile))?.name || '…';
const opText = (op) => ({ '<': '<', '=': '=', '!=': '≠', has: t('enthält') })[op] || '>';
const ext = (x) => (x.ext ? ' (' + t('öffentliche Adresse') + ')' : '');
export const everyName = (m) => (m === 60 ? t('Jede Stunde') : m % 60 === 0 ? t('Alle {n} Stunden', { n: m / 60 }) : t('Alle {n} Minuten', { n: m }));
export const spanName = (m) => (m % 1440 === 0 ? (m === 1440 ? t('1 Tag') : t('{n} Tagen', { n: m / 1440 })) : m % 60 === 0 ? (m === 60 ? t('1 Stunde') : t('{n} Stunden', { n: m / 60 })) : t('{n} Min.', { n: m }));
export function sunName(event, shift) {
  const sun = event === 'set' ? t('Sonnenuntergang') : t('Sonnenaufgang');
  const n = Number(shift) || 0;
  return n < 0 ? t('{n} Min. vor {sun}', { n: -n, sun }) : n > 0 ? t('{n} Min. nach {sun}', { n, sun }) : sun;
}
const dateName = (tr) => (tr.date ? new Date(tr.date + 'T12:00').toLocaleDateString(i18n.lang, tr.yearly ? { day: 'numeric', month: 'long' } : { dateStyle: 'medium' }) : '…');

export function triggerText(tr, tiles) {
  const name = tileName(tr, tiles);
  switch (tr.kind) {
    case 'time':
      return days(tr.days) ? t('{days} um {time}', { days: days(tr.days), time: tr.time }) : t('Täglich um {time}', { time: tr.time });
    case 'every':
      return everyName(Number(tr.every) || 60);
    case 'date':
      return tr.yearly ? t('Jedes Jahr am {date} um {time}', { date: dateName(tr), time: tr.time }) : t('Am {date} um {time}', { date: dateName(tr), time: tr.time });
    case 'sun':
      return (days(tr.days) ? days(tr.days) + ': ' : '') + sunName(tr.event, tr.shift);
    case 'call':
      return t('Ein anderes Programm ruft');
    case 'trend':
      return (tr.op === '<' ? t('{what} fällt um {by} in {span}', { what: name + ' · ' + (tr.stat || '…'), by: tr.value || '…', span: spanName(Number(tr.within) || 60) }) : t('{what} steigt um {by} in {span}', { what: name + ' · ' + (tr.stat || '…'), by: tr.value || '…', span: spanName(Number(tr.within) || 60) }));
    case 'forecast':
      return t('{what} erreicht {limit} in {n} Tagen', { what: name + ' · ' + (tr.stat || '…'), limit: tr.value || '…', n: tr.within || 14 });
    case 'down':
      return t('{tile} antwortet {n} Min. nicht', { tile: name + ext(tr), n: tr.for || 2 });
    case 'up':
      return t('{tile} ist wieder erreichbar', { tile: name + ext(tr) });
    case 'manual':
      return t('Von Hand gestartet (Szene)');
    case 'ai':
      return t('KI-Wächter: {text}', { text: (tr.prompt || '…').slice(0, 80) });
    case 'item':
      return tr.gone ? t('{tile}: ein Eintrag ist weg', { tile: name }) : t('{tile}: neuer Eintrag', { tile: name });
    case 'camera':
      return `${name}: ${tr.event ? t(tr.event) : t('jedes Ereignis')}`;
    case 'webhook':
      return `${name}${tr.match ? ` „${tr.match}“` : ''}`;
    default:
      if (tr.op === 'change') return t('{what} ändert sich', { what: name + ' · ' + (tr.stat || '…') });
      return `${name} · ${tr.stat} ${opText(tr.op)} ${tr.value}` + (Number(tr.for) > 0 ? ' ' + t('seit {n} Min.', { n: tr.for }) : '');
  }
}
export const triggerIcon = (kind) => ({ time: 'uhr', every: 'wieder', date: 'kalender', sun: 'sonne', call: 'stecker', trend: 'verlauf', forecast: 'verlauf', down: 'fehler', up: 'gut', value: 'verlauf', camera: 'video', webhook: 'brief', ai: 'roboter', item: 'liste', manual: 'szene' })[kind] || 'blitz';
export const stepIcon = (s) => ({ button: 'abspielen', http: 'globus', scene: 'szene', wait: 'sanduhr', until: 'sanduhr', ask: 'frage', ai: 'stift', flag: 'flagge', if: 'zweig' })[s.kind] || (s.report ? 'liste' : s.review && !s.text ? 'kalender' : 'brief');

export function condText(c, tiles) {
  const name = tileName(c, tiles);
  if (c.kind === 'online') return t('{tile} ist erreichbar', { tile: name + ext(c) });
  if (c.kind === 'offline') return t('{tile} ist nicht erreichbar', { tile: name + ext(c) });
  if (c.kind === 'time') return (days(c.days) ? days(c.days) + ', ' : '') + t('zwischen {from} und {to}', { from: c.from, to: c.to });
  if (c.kind === 'sun') return c.event === 'night' ? t('Es ist dunkel') : t('Es ist hell');
  if (c.kind === 'failed') return t('Der letzte Schritt ist fehlgeschlagen');
  if (c.kind === 'result') return `${t('Ergebnis')} ${opText(c.op)} ${c.value || '…'}`;
  return `${name} · ${c.stat || '…'} ${opText(c.op)} ${c.value || '…'}`;
}

export function stepText(s, tiles, scenes) {
  switch (s.kind) {
    case 'button':
      return (s.label || (tiles?.find((x) => x.id === Number(s.tile))?.actions.find((a) => a.id === s.action)?.label) || t('Knopf wählen …'));
    case 'scene':
      return (s.label || scenes?.find((x) => x.id === s.scene)?.name || t('Szene wählen …'));
    case 'wait':
      return t('{n} Min. warten', { n: s.minutes || 1 });
    case 'until':
      return t('Warten, bis {cond}', { cond: condText(s.if || {}, tiles) });
    case 'ask':
      return s.text || t('Frage …');
    case 'ai':
      return t('KI-Text') + ': ' + (s.text || '…');
    case 'flag':
      return (s.flag || t('Merker …')) + (s.op === '+' ? ' + ' : s.op === '-' ? ' − ' : ' = ') + (s.value || '…');
    case 'http':
      return (s.method || 'POST') + ' ' + (hostOf(s.url) || t('Adresse …'));
    case 'if':
      return t('Wenn {cond}', { cond: condText(s.if || {}, tiles) });
    default:
      return (s.report ? t('Lagebericht') : s.review && !s.text ? t('Wochenrückblick') : s.text || t('Nachricht')) + (s.camera ? ' + ' + t('Kamerabild') : '');
  }
}

export const cooldownName = (m) => (m < 60 ? t('{n} Min.', { n: m }) : m === 60 ? t('1 Stunde') : t('{n} Stunden', { n: m / 60 }));
