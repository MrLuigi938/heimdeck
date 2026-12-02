// Short links from the search: when the search holds a web address and the
// user has a tile of a shortener (Hopsling), the search offers to make a
// short link of it. The tiles come from the server (/api/shorten: only the
// user's own tiles), loaded once and again whenever the dashboard changes.
import { get } from './api.js';

export const shortener = $state({ targets: [], loaded: false });
let loading = null;

export function loadShortTargets(force = false) {
  if (loading && !force) return loading;
  loading = get('/shorten')
    .then((list) => {
      shortener.targets = Array.isArray(list) ? list : [];
    })
    .catch(() => {
      shortener.targets = [];
    })
    .finally(() => {
      shortener.loaded = true;
    });
  return loading;
}

// A pasted address: one word that starts with http(s):// or www. and has a
// host with a dot (or localhost). Returns the address with https:// in front
// where it was missing, or ''.
export function linkIn(text) {
  const s = (text || '').trim();
  if (!s || /\s/.test(s)) return '';
  const full = /^www\./i.test(s) ? 'https://' + s : s;
  if (!/^https?:\/\//i.test(full)) return '';
  try {
    const u = new URL(full);
    if (!u.hostname || (!u.hostname.includes('.') && u.hostname !== 'localhost' && !u.hostname.includes(':'))) return '';
    return full;
  } catch {
    return '';
  }
}

// What the dialog chose last time (per browser), so the next link starts the same way.
const LAST = 'heimdeck-shortlink';
export function lastChoice() {
  try {
    return JSON.parse(localStorage.getItem(LAST) || '{}') || {};
  } catch {
    return {};
  }
}
export function keepChoice(c) {
  try {
    localStorage.setItem(LAST, JSON.stringify(c));
  } catch {
    /* private mode */
  }
}
