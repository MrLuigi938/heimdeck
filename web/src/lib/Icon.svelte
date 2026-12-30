<script module>
  // Icon addresses the icon collection does not have (e.g. anubis.svg, while
  // anubis.png exists). Remembered for a week, so a tile shows the right
  // picture right away instead of trying the missing ones on every visit.
  // Only a confirmed 404 counts: a load that failed because the network
  // hiccuped must not hide an icon that exists (that happened with v1).
  const MISS_KEY = 'heimdeck-icon-miss-v2';
  const MISS_TTL = 7 * 24 * 3600 * 1000;
  let misses = {};
  try {
    localStorage.removeItem('heimdeck-icon-miss');
    misses = JSON.parse(localStorage.getItem(MISS_KEY) || '{}');
    const now = Date.now();
    for (const [url, at] of Object.entries(misses)) if (now - at > MISS_TTL) delete misses[url];
  } catch {
    misses = {};
  }
  // Some icons are plain white (or plain black) and vanish on a tile of the
  // same colour. Each picture is measured once: "light" or "dark" when it is
  // almost one colour without hue, otherwise "". The CSS below then inverts
  // a light icon in light themes and a dark one in dark themes – coloured
  // logos stay as they are. Pictures from other sites that do not allow
  // reading them (no CORS) are simply left alone.
  const tones = new Map();
  function toneOf(url) {
    if (!tones.has(url)) tones.set(url, measure(url).catch(() => ''));
    return tones.get(url);
  }
  async function measure(url) {
    const img = new Image();
    if (!url.startsWith('/') && !url.startsWith('data:')) img.crossOrigin = 'anonymous';
    img.src = url;
    await img.decode();
    const n = 32;
    const c = document.createElement('canvas');
    c.width = c.height = n;
    const x = c.getContext('2d', { willReadFrequently: true });
    x.drawImage(img, 0, 0, n, n);
    const d = x.getImageData(0, 0, n, n).data; // throws for pictures without CORS
    let count = 0, lum = 0, sat = 0, light = 0, dark = 0;
    for (let i = 0; i < d.length; i += 4) {
      if (d[i + 3] < 100) continue; // transparent: the tile shows through
      const r = d[i] / 255, g = d[i + 1] / 255, b = d[i + 2] / 255;
      const l = 0.2126 * r + 0.7152 * g + 0.0722 * b;
      count++;
      lum += l;
      sat += Math.max(r, g, b) - Math.min(r, g, b);
      if (l > 0.8) light++;
      if (l < 0.2) dark++;
    }
    // A picture that fills its whole square (a photo, an app icon with its own
    // background) can be seen on any tile.
    if (count < 16 || count > n * n * 0.92) return '';
    if (sat / count > 0.18) return ''; // coloured
    if (light / count > 0.85 && lum / count > 0.8) return 'light';
    if (dark / count > 0.85 && lum / count < 0.2) return 'dark';
    return '';
  }

  async function checkMiss(url) {
    // Only addresses of the icon collection; Heimdeck's own favicon route may work again any time.
    if (!url.startsWith('https://')) return;
    try {
      const res = await fetch(url, { method: 'HEAD', cache: 'no-store' });
      if (res.status !== 404) return;
    } catch {
      return; // offline or blocked: not a reason to give up on the icon
    }
    misses[url] = Date.now();
    try {
      localStorage.setItem(MISS_KEY, JSON.stringify(misses));
    } catch {
      /* private mode */
    }
  }
</script>

<script>
  import Sym from './Sym.svelte';
  import { symbolOf } from './symbols.js';
  // Shows an icon from the dashboard-icons collection (by name), a URL, an
  // emoji, then the service's own favicon (`favicon`, served by Heimdeck),
  // and the first letter of the name as last resort. The letter stays
  // visible until an image has loaded, so slow or offline CDNs never leave a gap.
  let { icon = '', name = '', size = 40, favicon = '' } = $props();

  const CDN = 'https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons';

  // Heimdeck's own icons for tiles that are no app of their own ("hd:…").
  // "⏻" is what the first Wake-on-LAN tiles stored.
  const svg = (body) => 'data:image/svg+xml,' + encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">${body}</svg>`);
  const tileBg = (a, b) => `<defs><linearGradient id="g" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient></defs><rect width="64" height="64" rx="15" fill="url(#g)"/>`;
  const POWER = svg(tileBg('#34d399', '#059669') +
    '<g fill="none" stroke="#fff" stroke-width="5.5" stroke-linecap="round"><path d="M32 15v16"/><path d="M22 21.5a15 15 0 1 0 20 0"/></g>');
  const EMBED = svg(tileBg('#60a5fa', '#2563eb') +
    '<rect x="12" y="15" width="40" height="34" rx="5" fill="#fff"/><rect x="12" y="15" width="40" height="8" rx="4" fill="#dbeafe"/>' +
    '<circle cx="17.5" cy="19" r="1.6" fill="#2563eb"/><circle cx="22.5" cy="19" r="1.6" fill="#2563eb"/>' +
    '<g fill="none" stroke="#2563eb" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"><path d="M27 31l-5 5 5 5"/><path d="M37 31l5 5-5 5"/></g>');
  const BUILTIN = { 'hd:power': POWER, '⏻': POWER, 'hd:embed': EMBED };

  // Only a single emoji (or one or two characters) is drawn as text; longer
  // text like "Paperless NGX" or "sonarr.png" is turned into an icon name,
  // so it can never overflow the tile.
  const isEmoji = (s) => /\p{Extended_Pictographic}/u.test(s) && [...new Intl.Segmenter().segment(s)].length <= 2;
  function iconSources(i) {
    if (BUILTIN[i]) return [BUILTIN[i]];
    if (!i || isEmoji(i) || symbolOf(i)) return [];
    if (/^(https?:)?\/\//.test(i) || i.startsWith('/') || i.startsWith('data:')) return [i];
    const slug = i.toLowerCase().replace(/\.(svg|png|webp|jpe?g)$/, '').replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
    if (!slug) return [];
    return [`${CDN}/svg/${slug}.svg`, `${CDN}/png/${slug}.png`, `${CDN}/webp/${slug}.webp`];
  }
  let sources = $derived.by(() => {
    const i = (icon || '').trim();
    if ((isEmoji(i) || symbolOf(i)) && !BUILTIN[i]) return [];
    const list = favicon ? [...iconSources(i), favicon] : iconSources(i);
    const known = list.filter((s) => !misses[s]);
    return known.length ? known : list; // all failed before: try again rather than show nothing
  });
  // Characters stored before (📈, 🎬 …) are drawn from the symbol set.
  let sym = $derived(BUILTIN[(icon || '').trim()] ? '' : symbolOf(icon));
  let emoji = $derived(icon && isEmoji(icon.trim()) && !BUILTIN[icon.trim()] ? icon.trim() : '');

  // Load state is remembered per URL instead of being reset in an effect:
  // a cached image can finish loading before an effect runs, which used to
  // leave the placeholder letter visible for good.
  let failed = $state({});
  let loadedSrc = $state('');
  let src = $derived(sources.find((s) => !failed[s]) || '');
  let loaded = $derived(src !== '' && loadedSrc === src);
  let tone = $state('');
  $effect(() => {
    const s = src;
    tone = '';
    if (s) toneOf(s).then((t) => s === src && (tone = t));
  });

  // Catches images that were already complete when they were inserted.
  function checkComplete(img) {
    if (img.complete && img.naturalWidth > 0) loadedSrc = img.getAttribute('src');
  }

  const palette = ['#5b8cff', '#3ecf8e', '#f5b942', '#f2555a', '#a78bfa', '#22c3d6', '#fb7d4b'];
  let color = $derived(palette[[...(name || '?')].reduce((a, c) => a + c.charCodeAt(0), 0) % palette.length]);
</script>

<div class="icon" style="--size:{size}px">
  {#if sym}
    <span class="symbol"><Sym n={sym} /></span>
  {:else if emoji}
    <span style="font-size:{size * 0.7}px">{emoji}</span>
  {:else}
    {#if !loaded}
      <span class="letter" style="background:{color};font-size:{size * 0.45}px">{(name || '?').trim().charAt(0).toUpperCase()}</span>
    {/if}
    {#if src}
      {#key src}
        <img {src} alt="" class:hidden={!loaded} class:tone-light={tone === 'light'} class:tone-dark={tone === 'dark'} use:checkComplete
          onload={() => (loadedSrc = src)} onerror={(e) => {
            // The address of the image that failed – `src` already points to the next one afterwards.
            const bad = e.currentTarget.getAttribute('src');
            failed[bad] = true;
            checkMiss(bad);
          }} />
      {/key}
    {/if}
  {/if}
</div>

<style>
  /* Fixed tracks: with "auto" rows a tall image (e.g. a portrait logo) set the
     row height itself and was cropped instead of scaled down. */
  /* --icon-max lets a surrounding container shrink the icon (small free-grid cells). */
  .icon {
    --s: min(var(--size), var(--icon-max, var(--size)));
    width: var(--s); height: var(--s); display: grid; grid-template: 100% / 100%; place-items: center; flex: none; overflow: hidden;
  }
  .icon span { line-height: 1; }
  .icon > * { grid-area: 1 / 1; }
  img { width: 100%; height: 100%; min-width: 0; min-height: 0; object-fit: contain; }
  img.hidden { visibility: hidden; }
  /* A white icon on a light theme, a black one on a dark theme: inverted, so
     it can be seen (hue-rotate keeps a slight tint as it was). */
  :global(html[data-theme='light']) img.tone-light,
  :global(html[data-theme='dark']) img.tone-dark { filter: invert(1) hue-rotate(180deg); }
  .symbol { width: 100%; height: 100%; border-radius: 25%; display: grid; place-items: center; background: color-mix(in srgb, var(--accent) 18%, transparent); color: var(--accent-text, var(--accent)); --sym: calc(var(--s) * .58); }
  .letter { width: 100%; height: 100%; border-radius: 25%; display: grid; place-items: center; color: #fff; font-weight: 700; }
</style>
