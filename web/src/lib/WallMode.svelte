<script>
  import { onMount, untrack } from 'svelte';
  import { t } from './i18n.svelte.js';
  import { wall, wallState, isNight } from './wall.svelte.js';
  import { blockOf } from './infoBlocks.js';
  import InfoBlock from './InfoBlock.svelte';
  import PhotoFrame from './PhotoFrame.svelte';

  // A screen on the wall: stays on, gets darker, shows a dim clock at night and
  // a screen saver (clock, weather, pictures) when nobody touches it. The first
  // touch only wakes it – it never presses what is underneath.
  // page: the page's element. weather: a weather block to show, with its tile.
  // busy: something is being edited, the screen saver waits.
  let { page = null, weather = null, source = null, pictures = '', busy = false } = $props();

  const NIGHT_AFTER = 60; // seconds awake at night before it goes dark again
  let now = $state(new Date());
  let touched = $state(Date.now());
  let night = $derived(wall.night && isNight(now, wall.nightFrom, wall.nightTo));
  let idle = $derived((now - touched) / 1000);
  let mode = $derived.by(() => {
    if (wallState.preview) return wallState.preview;
    if (busy) return '';
    if (night && idle >= NIGHT_AFTER) return 'night';
    return wall.saver > 0 && idle >= wall.saver * 60 ? 'saver' : '';
  });
  let dim = $derived(mode === 'night' ? 0 : Math.max(0, Math.min(85, Number(night ? wall.dimNight : wall.dimDay) || 0)));

  const CLOCK = blockOf({ type: 'clock', opt: { font: 'thin', date: true }, style: { bg: 'none' } });
  let sky = $derived(weather ? blockOf({ ...weather, opt: { ...weather.opt, mood: false, days: false }, style: { bg: 'none', align: 'center' } }) : null);

  // The clock wanders: every minute it sits somewhere else.
  let spot = $derived.by(() => {
    const n = now.getHours() * 60 + now.getMinutes();
    return { x: ((n * 37) % 100) / 100, y: ((n * 61) % 100) / 100 };
  });

  onMount(() => {
    const tick = setInterval(() => (now = new Date()), 1000);
    const touch = () => {
      if (!mode) touched = Date.now();
    };
    const key = (e) => {
      if (!mode) return touch();
      e.preventDefault();
      e.stopPropagation();
      wake();
    };
    const EVENTS = ['pointerdown', 'pointermove', 'wheel', 'touchmove'];
    for (const n of EVENTS) addEventListener(n, touch, { passive: true, capture: true });
    addEventListener('keydown', key, true);
    return () => {
      clearInterval(tick);
      for (const n of EVENTS) removeEventListener(n, touch, { capture: true });
      removeEventListener('keydown', key, true);
      wallState.preview = '';
    };
  });
  function wake() {
    wallState.preview = '';
    now = new Date();
    touched = Date.now();
  }

  // The screen stays on while the page can be seen. The browser takes this
  // back whenever the page is hidden, so it is asked for again.
  $effect(() => {
    if (!wall.awake || !navigator.wakeLock) return;
    let lock = null;
    let stopped = false;
    const ask = async () => {
      if (document.visibilityState !== 'visible' || (lock && !lock.released)) return;
      try {
        const l = await navigator.wakeLock.request('screen');
        if (stopped) return l.release();
        lock = l;
        wallState.awake = true;
        l.addEventListener('release', () => (wallState.awake = false));
      } catch {
        wallState.awake = false; // battery saver, or not allowed
      }
    };
    ask();
    document.addEventListener('visibilitychange', ask);
    const again = setInterval(ask, 60000);
    return () => {
      stopped = true;
      clearInterval(again);
      document.removeEventListener('visibilitychange', ask);
      lock?.release().catch(() => {});
      wallState.awake = false;
    };
  });

  // Against burn-in the page moves by a pixel or two every three minutes. Not
  // with a transform: that would catch everything fixed to the window in it.
  $effect(() => {
    const el = page;
    if (!el || !wall.shift) return;
    const old = [el.style.position, el.style.left, el.style.top];
    let n = 0;
    const move = () => {
      n++;
      el.style.position = 'relative';
      el.style.left = `${[0, -1, -2, -1][n % 4]}px`;
      el.style.top = `${[0, 1, 2, 1][(n >> 1) % 4]}px`;
    };
    const timer = setInterval(() => untrack(move), 180000);
    return () => {
      clearInterval(timer);
      [el.style.position, el.style.left, el.style.top] = old;
    };
  });
</script>

{#if dim}<div class="dim" style:opacity={dim / 100} aria-hidden="true"></div>{/if}
{#if mode}
  <button type="button" class="screen {mode}" onclick={wake} aria-label={t('Bildschirm wecken')}>
    {#if mode === 'saver' && wall.photos}
      <span class="photos"><PhotoFrame {pictures} every={45} /></span>
    {/if}
    <span class="info" style:--x={spot.x} style:--y={spot.y}>
      <span class="clock"><InfoBlock block={CLOCK} it={{ w: 8, h: 6 }} /></span>
      {#if sky && (source || sky.opt.place)}<span class="sky"><InfoBlock block={sky} it={{ w: 4, h: 2 }} {source} /></span>{/if}
    </span>
    {#if mode === 'saver' && dim}<span class="shade" style:opacity={dim / 100}></span>{/if}
  </button>
{/if}

<style>
  .dim, .screen { position: fixed; inset: 0; z-index: 9000; }
  .dim { background: #000; pointer-events: none; }
  .screen { z-index: 9001; display: block; width: 100%; height: 100%; padding: 0; margin: 0; border: 0; border-radius: 0; background: #000; color: #e9edf3; cursor: none; overflow: hidden; animation: come .8s ease-out;
    --text: #e9edf3; --muted: rgba(233, 237, 243, .78); --accent: #e9edf3; }
  .night { --text: #b8502f; --muted: #96452b; --accent: #b8502f; }
  .photos, .shade { position: absolute; inset: 0; }
  .shade { background: #000; }
  .info { position: absolute; display: grid; gap: 1vmin; width: min(82vw, 120vmin); height: 56vmin;
    left: calc(var(--x) * (100vw - min(82vw, 120vmin))); top: calc(var(--y) * (100vh - 56vmin)); grid-template-rows: 2fr 1fr; text-align: center; }
  .night .info { width: min(66vw, 80vmin); height: 38vmin; left: calc(var(--x) * (100vw - min(66vw, 80vmin))); top: calc(var(--y) * (100vh - 38vmin)); }
  /* The blocks take their text colour from the background picture (InfoBlock); here it is always black behind them. */
  .info :global(.ib) { --text: #e9edf3 !important; --muted: rgba(233, 237, 243, .78) !important; color: var(--text); text-shadow: 0 2px 10px rgba(0, 0, 0, .75), 0 0 40px rgba(0, 0, 0, .5); }
  .night .info :global(.ib) { --text: #b8502f !important; --muted: #96452b !important; text-shadow: none; }
  .night .sky { filter: grayscale(1) brightness(.8); }
  .clock, .sky { min-height: 0; min-width: 0; display: block; }
  .sky { width: min(100%, 46vmin); justify-self: center; }
  .night .sky { width: min(100%, 32vmin); }
  @keyframes come { from { opacity: 0; } }
</style>
