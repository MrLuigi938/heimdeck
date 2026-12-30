<script>
  import { onDestroy } from 'svelte';
  import { i18n, t } from './i18n.svelte.js';

  // A camera tile: a still picture (refreshed as set on the tile), ▶ for the
  // live stream and the latest events. Pictures come either as the camera's
  // own JPEG or – for cameras with only RTSP – as one H.264/H.265 key frame in
  // a tiny MP4, which the browser decodes and turns into a picture here.
  // fill: in the free grid the picture takes the tile's height instead of 16:9.
  let { tileId, view, fill = false } = $props();

  let still = $state(''); // object URL of the picture shown
  let stillAt = $state(0);
  let busy = $state(false);
  let error = $state('');
  let live = $state(false);
  let liveWaiting = $state(false);
  let shown = $state(null); // an event whose picture is shown instead
  let now = $state(Date.now());
  let box = $state();
  let video = $state();

  // Privacy (setting "Bild verschwommen zeigen"): picture, live view and event
  // pictures stay blurred until uncovered; covered again after the chosen
  // time, and always when the page is left (another tab, phone locked).
  let uncovered = $state(false);
  let veiled = $derived(!!view?.blur && !uncovered);
  $effect(() => {
    if (!uncovered || !view?.blur || !view.blurFor) return;
    const timer = setTimeout(() => (uncovered = false), view.blurFor * 1000);
    return () => clearTimeout(timer);
  });
  $effect(() => {
    if (!view?.blur) return;
    const cover = () => document.visibilityState === 'hidden' && (uncovered = false);
    document.addEventListener('visibilitychange', cover);
    return () => document.removeEventListener('visibilitychange', cover);
  });

  const MS = typeof window !== 'undefined' ? window.ManagedMediaSource || window.MediaSource : null;
  const base = () => `/api/tiles/${tileId}/camera`;

  async function fetchPicture(url) {
    const res = await fetch(url, { headers: { 'X-Lang': i18n.lang }, credentials: 'same-origin', cache: 'no-store' });
    if (!res.ok) {
      let msg = t('Fehler {code}', { code: res.status });
      try { msg = (await res.json()).error || msg; } catch { /* not JSON */ }
      throw new Error(msg);
    }
    const type = res.headers.get('Content-Type') || '';
    const taken = Date.parse(res.headers.get('X-Taken') || '') || Date.now();
    const data = await res.arrayBuffer();
    if (type.startsWith('image/')) return { url: URL.createObjectURL(new Blob([data], { type })), taken };
    return { url: URL.createObjectURL(await frameToImage(data, res.headers.get('X-Codec') || 'avc1.42e01e')), taken };
  }

  // Decodes the key frame in an MP4 with the browser's video decoder and
  // returns it as a JPEG.
  function frameToImage(data, codec) {
    return new Promise((resolve, reject) => {
      const type = `video/mp4; codecs="${codec}"`;
      if (!MS || !MS.isTypeSupported(type)) return reject(new Error(unsupported(codec)));
      const v = document.createElement('video');
      v.muted = true;
      v.playsInline = true;
      v.disableRemotePlayback = true;
      const ms = new MS();
      const src = URL.createObjectURL(ms);
      const done = (err, blob) => {
        clearTimeout(timer);
        v.removeAttribute('src');
        v.load();
        URL.revokeObjectURL(src);
        err ? reject(err) : resolve(blob);
      };
      const timer = setTimeout(() => done(new Error(t('Das Bild der Kamera ließ sich nicht anzeigen'))), 8000);
      ms.addEventListener('sourceopen', () => {
        try {
          const sb = ms.addSourceBuffer(type);
          sb.addEventListener('updateend', () => {
            try { ms.endOfStream(); } catch { /* already ended */ }
            if (sb.buffered.length) v.currentTime = sb.buffered.start(0);
          }, { once: true });
          sb.appendBuffer(data);
        } catch (e) {
          done(e);
        }
      }, { once: true });
      const grab = () => {
        if (!v.videoWidth) return;
        const c = document.createElement('canvas');
        c.width = v.videoWidth;
        c.height = v.videoHeight;
        c.getContext('2d').drawImage(v, 0, 0);
        c.toBlob((b) => (b ? done(null, b) : done(new Error('canvas'))), 'image/jpeg', 0.88);
      };
      v.addEventListener('loadeddata', grab, { once: true });
      v.addEventListener('seeked', grab, { once: true });
      v.src = src;
    });
  }

  function unsupported(codec) {
    return codec.startsWith('hvc1') || codec.startsWith('hev1')
      ? t('Dieser Browser kann H.265 nicht abspielen – im Kamera-Menü den Substream (H.264) wählen oder Chrome, Edge oder Safari nehmen.')
      : t('Dieser Browser kann das Video der Kamera nicht abspielen.');
  }

  // Pictures the browser keeps until they are given back: also those that
  // arrive after the tile has gone.
  let gone = false;
  function setShown(v) {
    if (shown?.url) URL.revokeObjectURL(shown.url);
    if (gone && v?.url) URL.revokeObjectURL(v.url);
    shown = gone ? null : v;
  }
  function setStill(url, taken = Date.now()) {
    if (gone) return URL.revokeObjectURL(url);
    if (still) URL.revokeObjectURL(still);
    still = url;
    stillAt = taken;
  }

  // loadStill gets a new picture. The server may hand out one it took a
  // moment ago (fresh = seconds) so several viewers do not each wake the
  // camera; a click on ⟳ (force) always asks for a new one.
  async function loadStill(force = false) {
    if (busy || live) return;
    busy = true;
    const every = Number(view.still) || 60;
    const fresh = force ? 1 : Math.max(2, Math.floor(every / 2));
    try {
      const p = await fetchPicture(`${base()}/still?fresh=${fresh}`);
      setStill(p.url, p.taken);
      error = '';
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }

  // --- live stream ---
  let abort = null;
  let ms = null;

  // Pressing play or picking an event means you want to see it: uncover.
  async function startLive() {
    if (live) return;
    uncovered = true;
    setShown(null);
    error = '';
    live = true;
    liveWaiting = true;
    abort = new AbortController();
    let res;
    try {
      res = await fetch(base() + '/live', { headers: { 'X-Lang': i18n.lang }, credentials: 'same-origin', signal: abort.signal });
      if (!res.ok) {
        let msg = t('Fehler {code}', { code: res.status });
        try { msg = (await res.json()).error || msg; } catch { /* not JSON */ }
        throw new Error(msg);
      }
      const codec = res.headers.get('X-Codec') || 'avc1.42e01e';
      const type = `video/mp4; codecs="${codec}"`;
      if (!MS || !MS.isTypeSupported(type)) throw new Error(unsupported(codec));
      ms = new MS();
      video.disableRemotePlayback = true;
      const src = URL.createObjectURL(ms);
      video.src = src;
      await new Promise((r) => ms.addEventListener('sourceopen', r, { once: true }));
      URL.revokeObjectURL(src); // attached: the address would only keep the whole stream in memory
      const sb = ms.addSourceBuffer(type);
      sb.mode = 'segments';
      const queue = [];
      let first = true;
      const pump = () => {
        if (sb.updating || !queue.length || ms.readyState !== 'open') return;
        // Keep about 20 s behind the live edge, drop the rest.
        if (sb.buffered.length && video.currentTime - sb.buffered.start(0) > 30) {
          sb.remove(sb.buffered.start(0), video.currentTime - 20);
          return;
        }
        sb.appendBuffer(queue.shift());
      };
      sb.addEventListener('updateend', () => {
        if (sb.buffered.length) {
          const end = sb.buffered.end(sb.buffered.length - 1);
          if (first) {
            first = false;
            video.currentTime = sb.buffered.start(0);
            video.play().catch(() => {});
          } else if (end - video.currentTime > 1.5) {
            video.currentTime = end - 0.3; // stay close to the live picture
          }
          if (liveWaiting && video.readyState >= 2) liveWaiting = false;
        }
        pump();
      });
      video.addEventListener('playing', () => (liveWaiting = false), { once: true });
      const reader = res.body.getReader();
      for (;;) {
        const { value, done } = await reader.read();
        if (done) break;
        queue.push(value);
        pump();
      }
      if (live) error = t('Die Kamera hat die Verbindung beendet');
    } catch (e) {
      if (e.name !== 'AbortError') error = e.message;
    }
    stopLive(true);
  }

  // stopLive ends the stream; the last picture stays as the still.
  function stopLive(keepPicture = true) {
    if (!live) return;
    if (keepPicture && video?.videoWidth) {
      const c = document.createElement('canvas');
      c.width = video.videoWidth;
      c.height = video.videoHeight;
      c.getContext('2d').drawImage(video, 0, 0);
      c.toBlob((b) => b && setStill(URL.createObjectURL(b), Date.now()), 'image/jpeg', 0.88);
    }
    live = false;
    liveWaiting = false;
    abort?.abort();
    abort = null;
    if (video) {
      video.pause();
      video.removeAttribute('src');
      video.load();
    }
    ms = null;
  }

  async function showEvent(e) {
    if (!e.image) return;
    if (shown?.id === e.id) return setShown(null);
    uncovered = true;
    stopLive();
    try {
      setShown({ ...e, url: (await fetchPicture(`${base()}/events/${e.id}`)).url });
    } catch (err) {
      error = err.message;
    }
  }

  // Full screen, and back: the same button, plus ✕ in the corner – Esc alone
  // is no way out on a phone. Where a page may not go full screen (iPhone),
  // the picture fills the window instead.
  let full = $state(false); // the browser's full screen
  let maxed = $state(false); // filling the window instead
  function onFullChange() {
    full = (document.fullscreenElement || document.webkitFullscreenElement) === box;
  }
  async function toggleFull() {
    if (full) {
      (document.exitFullscreen || document.webkitExitFullscreen)?.call(document);
      return;
    }
    if (maxed) {
      maxed = false;
      return;
    }
    const enter = box.requestFullscreen || box.webkitRequestFullscreen;
    try {
      if (!enter) throw new Error('no full screen');
      await enter.call(box);
    } catch {
      maxed = true;
    }
  }
  // While filling the window the picture moves to <body>: tiles have a
  // transform (and themes a backdrop filter), which would keep a fixed
  // element inside the tile. A placeholder marks where it goes back to.
  function portal(node, on) {
    const mark = document.createComment('camera');
    const apply = (v) => {
      if (v && !mark.parentNode) {
        node.before(mark);
        document.body.appendChild(node);
      } else if (!v && mark.parentNode) {
        mark.replaceWith(node);
      }
    };
    apply(on);
    return { update: apply, destroy: () => mark.remove() };
  }
  function closeFull() {
    if (full) (document.exitFullscreen || document.webkitExitFullscreen)?.call(document);
    maxed = false;
  }
  $effect(() => {
    document.addEventListener('fullscreenchange', onFullChange);
    document.addEventListener('webkitfullscreenchange', onFullChange);
    const esc = (e) => e.key === 'Escape' && maxed && (maxed = false);
    window.addEventListener('keydown', esc);
    return () => {
      document.removeEventListener('fullscreenchange', onFullChange);
      document.removeEventListener('webkitfullscreenchange', onFullChange);
      window.removeEventListener('keydown', esc);
    };
  });

  // --- refreshing ---
  let timer = null;
  let scheduled = null; // the setting the timer runs with
  function schedule(mode) {
    // The tile's data comes again every 20 s with a new view object; only a
    // changed setting restarts the timer (a restart on each reload meant a
    // timer of 30 s or more never fired).
    if (mode === scheduled) return;
    scheduled = mode;
    clearInterval(timer);
    const every = Number(mode);
    if (every > 0) {
      timer = setInterval(() => {
        if (document.visibilityState === 'visible') loadStill();
      }, every * 1000);
    }
  }
  const visible = () => {
    // A tab in the background does not keep the camera awake.
    if (document.visibilityState === 'hidden') stopLive();
  };
  const clock = setInterval(() => (now = Date.now()), 5000);

  let started = false;
  $effect(() => {
    if (!started && view) {
      started = true;
      if (view.still !== 'click') loadStill();
      document.addEventListener('visibilitychange', visible);
    }
  });
  // The timer follows the tile's setting, also after it was changed.
  $effect(() => schedule(view?.still));
  onDestroy(() => {
    clearInterval(timer);
    clearInterval(clock);
    if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', visible);
    stopLive(false);
    gone = true;
    if (still) URL.revokeObjectURL(still);
    setShown(null);
  });

  const icons = { Bewegung: '🏃', Motion: '🏃', Person: '🧍', Fahrzeug: '🚗', Vehicle: '🚗', Tier: '🐾', Animal: '🐾', Klingel: '🔔', Doorbell: '🔔', Sabotage: '⚠️', Tampering: '⚠️', 'Bereich betreten': '🚧', 'Area entered': '🚧' };
  const icon = (k) => icons[k] || '•';
  function ago(iso) {
    const s = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000));
    if (s < 60) return t('gerade eben');
    if (s < 3600) return t('vor {n} Min.', { n: Math.round(s / 60) });
    if (s < 86400) return new Date(iso).toLocaleTimeString(i18n.lang, { hour: '2-digit', minute: '2-digit' });
    return new Date(iso).toLocaleString(i18n.lang, { weekday: 'short', hour: '2-digit', minute: '2-digit' });
  }
  // When the picture was taken – the exact time, so each refresh is visible.
  function age(ms) {
    const d = new Date(ms);
    const time = d.toLocaleTimeString(i18n.lang, { hour: '2-digit', minute: '2-digit', second: '2-digit' });
    return now - ms < 86400000 ? t('Bild von {time}', { time }) : t('Bild von {time}', { time: d.toLocaleString(i18n.lang, { dateStyle: 'short', timeStyle: 'short' }) });
  }

  let events = $derived(view?.events || []);
  let latest = $derived(events[0]);
  let fresh = $derived(latest && now - new Date(latest.at).getTime() < 10 * 60 * 1000);
</script>

<div class="cam" class:fill>
  <div class="screen" class:maxed class:veiled class:full={full || maxed} bind:this={box} use:portal={maxed}>
    <!-- svelte-ignore a11y_media_has_caption -->
    <video bind:this={video} muted playsinline class:on={live}></video>
    {#if !live}
      {#if shown}
        <img src={shown.url} alt={shown.kind} />
      {:else if still}
        <img src={still} alt={t('Kamerabild')} />
      {:else if busy}
        <div class="placeholder"><span class="spin"></span></div>
      {:else}
        <button class="placeholder load" onclick={() => loadStill(true)}>📷 {t('Bild laden')}</button>
      {/if}
    {/if}

    {#if liveWaiting}<div class="placeholder over"><span class="spin"></span></div>{/if}

    {#if veiled && (still || shown || live)}
      <button class="uncover" onclick={() => (uncovered = true)} title={t('Bild ist verdeckt')}>
        <span class="eye" aria-hidden="true">👁</span> {t('Aufdecken')}
      </button>
    {/if}

    {#if shown}
      <div class="tag top">{icon(shown.kind)} {shown.kind} · {ago(shown.at)}</div>
      <button class="chip close" onclick={() => (shown = null)} aria-label={t('Schließen')}>✕</button>
    {:else if latest && fresh && !live}
      <button class="tag top event" onclick={() => showEvent(latest)} title={t('Bild des Ereignisses zeigen')}>{icon(latest.kind)} {latest.kind} · {ago(latest.at)}</button>
    {/if}
    {#if live}<div class="tag top live">● {t('Live')}</div>{/if}

    <div class="controls">
      {#if !live && still && !shown}<span class="age">{age(stillAt)}</span>{/if}
      <span class="grow"></span>
      {#if view.blur && uncovered}
        <button class="chip" onclick={() => (uncovered = false)} title={t('Wieder verdecken')} aria-label={t('Wieder verdecken')}>
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9.9 4.24A9.1 9.1 0 0 1 12 4c7 0 10 8 10 8a13.2 13.2 0 0 1-1.67 2.68" /><path d="M6.61 6.61A13.5 13.5 0 0 0 2 12s3 8 10 8a9.7 9.7 0 0 0 5.39-1.61" /><path d="M14.12 14.12a3 3 0 1 1-4.24-4.24" /><path d="m2 2 20 20" /></svg>
        </button>
      {/if}
      {#if !live && !shown}
        <button class="chip" onclick={() => loadStill(true)} disabled={busy} title={t('Bild aktualisieren')} aria-label={t('Bild aktualisieren')}>⟳</button>
      {/if}
      {#if view.hasLive}
        {#if live}
          <button class="chip main" onclick={() => stopLive()} title={t('Livebild beenden')} aria-label={t('Livebild beenden')}>■</button>
        {:else}
          <button class="chip main play" onclick={startLive} title={t('Livebild')} aria-label={t('Livebild')}>▶</button>
        {/if}
      {/if}
      <button class="chip main" onclick={toggleFull} title={full || maxed ? t('Vollbild beenden') : t('Vollbild')} aria-label={full || maxed ? t('Vollbild beenden') : t('Vollbild')}>{full || maxed ? '⤡' : '⛶'}</button>
    </div>
    {#if full || maxed}
      <button class="chip exit" onclick={closeFull} title={t('Vollbild beenden')} aria-label={t('Vollbild beenden')}>✕</button>
    {/if}
  </div>

  {#if error}<div class="error">{error}</div>{/if}

  {#if view.list > 0 && events.length}
    <ul class="events">
      {#each events.slice(0, view.list) as e (e.id)}
        <li>
          <button disabled={!e.image} class:active={shown?.id === e.id} onclick={() => showEvent(e)}>
            <span class="ic">{icon(e.kind)}</span><span class="kind">{e.kind}</span><span class="when">{ago(e.at)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {:else if view.detect && !events.length}
    <div class="quiet">{view.detect === 'stream' ? t('Bewegungserkennung aktiv – noch keine Ereignisse') : t('Ereignisse der Kamera aktiv – noch keine')}</div>
  {/if}
</div>

<style>
  .cam { display: grid; gap: 8px; min-width: 0; }
  .screen { position: relative; aspect-ratio: 16 / 9; background: #000; border-radius: var(--r-sm); overflow: hidden; container: screen / size; }
  /* Free grid: the picture fills the height the tile has (no 16:9 box whose
     height follows the width – with a scrollbar coming and going that made
     the tile jump back and forth). The list goes first when space runs out. */
  .cam.fill { display: flex; flex-direction: column; flex: 1; min-height: 0; container: cam / size; }
  .cam.fill .screen { flex: 1 1 0; min-height: 0; aspect-ratio: auto; }
  .cam.fill .events, .cam.fill .quiet, .cam.fill .error { flex: none; }
  @container cam (max-height: 230px) { .events, .quiet { display: none; } }
  .screen:fullscreen { border-radius: 0; aspect-ratio: auto; }
  .screen.maxed { position: fixed; inset: 0; z-index: 150; border-radius: 0; aspect-ratio: auto; }
  .chip.exit { position: absolute; top: 12px; right: 12px; width: 40px; height: 40px; font-size: 18px; z-index: 2; }
  /* Full screen is never "small": the buttons always show. */
  .screen.full .controls { opacity: 1 !important; padding: 24px 16px 16px; }
  .screen.full .chip { width: 40px; height: 40px; font-size: 16px; }
  .screen.full .chip.close { top: 12px; right: 64px; }
  .screen img, .screen video { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: contain; display: block; }
  .screen video { visibility: hidden; }
  /* Covered: strongly blurred (scaled up a little, so the edges do not show through). */
  .screen.veiled img, .screen.veiled video { filter: blur(28px) saturate(.7); transform: scale(1.15); }
  .screen img, .screen video { transition: filter .25s, transform .25s; }
  .uncover {
    position: absolute; left: 50%; top: 50%; transform: translate(-50%, -50%); z-index: 1;
    display: inline-flex; align-items: center; gap: 8px; padding: 8px 16px; border-radius: 999px; font-size: 13.5px; font-weight: 600;
    color: #fff; background: rgba(0, 0, 0, .55); border: 1px solid rgba(255, 255, 255, .35); backdrop-filter: blur(6px); white-space: nowrap;
  }
  .uncover:hover { background: rgba(0, 0, 0, .7); }
  .eye { font-size: 16px; }
  .screen video.on { visibility: visible; }
  .placeholder { position: absolute; inset: 0; display: grid; place-items: center; color: #ddd; background: #111; border: 0; border-radius: 0; font-size: 13px; }
  .placeholder.over { background: transparent; }
  .placeholder.load:hover { color: #fff; background: #1a1a1a; }
  .spin { width: 22px; height: 22px; border: 2px solid rgba(255, 255, 255, .25); border-top-color: #fff; border-radius: 50%; animation: spin 0.9s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
  @media (prefers-reduced-motion: reduce) { .spin { animation-duration: 3s; } }
  .tag { position: absolute; left: 8px; font-size: 12px; color: #fff; background: rgba(0, 0, 0, .55); padding: 3px 8px; border-radius: 999px; border: 0; backdrop-filter: blur(4px); white-space: nowrap; max-width: calc(100% - 60px); overflow: hidden; text-overflow: ellipsis; }
  .tag.top { top: 8px; }
  .tag.event { cursor: pointer; background: color-mix(in srgb, var(--warn) 75%, rgba(0, 0, 0, .4)); color: #111; font-weight: 600; }
  .tag.live { color: #fff; background: rgba(220, 38, 38, .85); font-weight: 600; }
  .controls { position: absolute; inset: auto 0 0 0; display: flex; align-items: center; gap: 6px; padding: 18px 8px 8px; background: linear-gradient(transparent, rgba(0, 0, 0, .55)); }
  .grow { flex: 1; }
  .age { font-size: 11.5px; color: rgba(255, 255, 255, .85); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .chip { flex: none; box-sizing: border-box; min-width: 0; min-height: 0; width: 30px; height: 30px; padding: 0; display: grid; place-items: center; border-radius: 50%; border: 0; color: #fff; background: rgba(0, 0, 0, .5); font-size: 14px; line-height: 1; }
  .chip:hover:not(:disabled) { background: rgba(0, 0, 0, .75); }
  .chip.play { width: 38px; height: 38px; font-size: 16px; background: var(--accent); color: var(--on-accent, #fff); }
  .chip.close { position: absolute; top: 6px; right: 6px; }
  /* Small pictures: only the picture – the buttons come on hover (or when
     tapped/focused), the time and long labels go. */
  @container screen (max-width: 260px) or (max-height: 150px) {
    .age { display: none; }
    .controls { padding: 10px 5px 5px; gap: 4px; }
    .chip { width: 26px; height: 26px; font-size: 12px; }
    .chip.play { width: 30px; height: 30px; font-size: 13px; }
    .tag { font-size: 11px; padding: 2px 6px; left: 5px; }
    .tag.top { top: 5px; }
  }
  @media (hover: hover) {
    @container screen (max-width: 260px) or (max-height: 150px) {
      .controls { opacity: 0; transition: opacity .15s; }
      .screen:hover .controls, .screen:focus-within .controls { opacity: 1; }
    }
  }
  @container screen (max-width: 150px) or (max-height: 90px) {
    .tag:not(.live), .chip:not(.main) { display: none; }
  }
  .error { font-size: 12.5px; color: var(--bad-text); line-height: 1.4; }
  .events { list-style: none; margin: 0; padding: 0; display: grid; gap: 2px; }
  .events button { width: 100%; display: flex; gap: 8px; align-items: center; padding: 5px 6px; border: 0; background: none; border-radius: var(--r-xs); font-size: 13px; text-align: left; color: inherit; }
  .events button:hover:not(:disabled), .events button.active { background: var(--surface-2); }
  .events button:disabled { opacity: 1; cursor: default; }
  .ic { width: 18px; text-align: center; flex: none; }
  .kind { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .when { font-size: 12px; color: var(--muted); white-space: nowrap; }
  .quiet { font-size: 12px; color: var(--muted); }
</style>
