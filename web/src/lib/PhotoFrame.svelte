<script>
  import { untrack } from 'svelte';
  import { backgroundImages } from './backgrounds.js';

  // Pictures taking turns: the next one is loaded first and then faded in, a
  // picture that does not load is skipped. zoom: a slow move into the picture.
  // pictures: like a background (backgrounds.js) – one entry per line.
  let { pictures = '', every = 60, zoom = true, empty = null } = $props();

  let shown = $state([]); // at most two: the one leaving and the one coming
  let none = $state(false);
  let key = 0;

  const load = (url) => new Promise((ok, no) => {
    const img = new Image();
    img.onload = () => ok(url);
    img.onerror = no;
    img.src = url;
  });

  $effect(() => {
    const value = pictures;
    const wait = Math.max(5, Number(every) || 60) * 1000;
    let stopped = false;
    let timer;
    let list = [];
    let at = 0;
    async function next() {
      if (stopped) return;
      if (document.visibilityState === 'visible' || !untrack(() => shown.length)) {
        for (let tries = 0; tries < Math.min(5, list.length); tries++) {
          const url = list[at++ % list.length];
          if (list.length === 1 && untrack(() => shown.at(-1)?.url) === url) break;
          try {
            await load(url);
          } catch {
            continue;
          }
          if (stopped) return;
          shown = [...untrack(() => shown).slice(-1), { url, id: ++key, from: key % 4 }];
          break;
        }
        none = !untrack(() => shown.length);
      }
      timer = setTimeout(next, wait);
    }
    shown = [];
    none = false;
    backgroundImages(value).then((images) => {
      if (stopped) return;
      // Shuffled once: an album does not run in upload order.
      list = images.map((u) => [Math.random(), u]).sort((a, b) => a[0] - b[0]).map((x) => x[1]);
      if (list.length) next();
      else none = true;
    });
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  });
</script>

<div class="frame">
  {#each shown as p, i (p.id)}
    <img src={p.url} alt="" class="from{p.from}" class:zoom class:last={i === shown.length - 1} style:--t="{Math.max(5, Number(every) || 60) + 4}s" />
  {/each}
  {#if none && empty}{@render empty()}{/if}
</div>

<style>
  .frame { position: relative; height: 100%; width: 100%; overflow: hidden; }
  img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
  img.last { animation: fade 1.6s ease-out both; }
  img.zoom { animation: drift var(--t) linear both; }
  img.zoom.last { animation: fade 1.6s ease-out both, drift var(--t) linear both; }
  .from0 { transform-origin: 20% 20%; }
  .from1 { transform-origin: 80% 30%; }
  .from2 { transform-origin: 30% 80%; }
  .from3 { transform-origin: 75% 75%; }
  @keyframes fade { from { opacity: 0; } }
  @keyframes drift { from { transform: scale(1); } to { transform: scale(1.1); } }
  @media (prefers-reduced-motion: reduce) {
    img, img.zoom, img.zoom.last { animation: none; }
  }
</style>
