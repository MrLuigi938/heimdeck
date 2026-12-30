import { i18n, t } from './i18n.svelte.js';

// Small wrapper around fetch for the JSON API. The X-Lang header makes the
// backend answer (widget texts, error messages) in the selected language.
// Debug mode (setting): every API call is written to the browser console.
let debug = false;
export const setDebug = (on) => (debug = on);

export async function api(method, path, body) {
  const opts = { method, headers: { 'X-Lang': i18n.lang }, credentials: 'same-origin' };
  // Reading never takes this long; a request that hangs must not hold up the others.
  if (method === 'GET' && AbortSignal.timeout) opts.signal = AbortSignal.timeout(45000);
  if (body !== undefined) {
    opts.headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(body);
  } else if (method !== 'GET') {
    opts.headers['Content-Type'] = 'application/json';
  }
  const start = performance.now();
  let res;
  try {
    res = await fetch('/api' + path, opts);
  } catch (err) {
    if (debug) console.error(`[Heimdeck] ${method} ${path} – keine Verbindung zum Server (${err.message})`);
    // The browser only says "Failed to fetch".
    throw new Error(t('Keine Verbindung zu Heimdeck – bitte gleich noch einmal versuchen'), { cause: err });
  }
  if (debug) {
    const line = `[Heimdeck] ${method} ${path} → ${res.status} (${Math.round(performance.now() - start)} ms)`;
    res.ok ? console.debug(line) : console.warn(line);
  }
  if (res.status === 401 && path !== '/login') {
    window.dispatchEvent(new Event('heimdeck:logout'));
  }
  let data = null;
  try {
    data = await res.json();
  } catch {
    /* empty body */
  }
  if (!res.ok) {
    const err = new Error(data?.error || t('Fehler {code}', { code: res.status }));
    // e.g. {field} of a setting a service refused
    err.data = data;
    throw err;
  }
  return data;
}

export const get = (p) => api('GET', p);
export const post = (p, b) => api('POST', p, b ?? {});
export const put = (p, b) => api('PUT', p, b ?? {});
export const del = (p) => api('DELETE', p);

// Reads an answer that comes line by line, each a JSON value.
export async function lines(path, signal, onLine) {
  const res = await fetch('/api' + path, { headers: { 'X-Lang': i18n.lang }, credentials: 'same-origin', signal });
  if (res.status === 401) window.dispatchEvent(new Event('heimdeck:logout'));
  if (!res.ok) throw new Error((await res.json().catch(() => null))?.error || t('Fehler {code}', { code: res.status }));
  const reader = res.body.getReader();
  const text = new TextDecoder();
  let rest = '';
  for (;;) {
    const { done, value } = await reader.read();
    rest += text.decode(value, { stream: !done });
    const parts = rest.split('\n');
    rest = parts.pop();
    for (const p of parts) if (p.trim()) onLine(JSON.parse(p));
    if (done) return;
  }
}

// The service's own favicon, the icon fallback for tiles with an address.
export const faviconUrl = (tile) => (tile?.id && (tile.url || tile.apiUrl) ? `/api/tiles/${tile.id}/favicon` : '');
