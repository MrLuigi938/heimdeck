<script>
  // Settings of the living background: the form (small moving previews), the
  // palette, a pattern on top, strength and speed.
  import { t } from './i18n.svelte.js';
  import Ambient from './Ambient.svelte';
  import { LIVE_STYLES, LIVE_PALETTES, LIVE_PATTERNS } from './live.js';

  let { live, mode = 'dark', showSpeed = true, onChange } = $props();
  const set = (change) => onChange({ ...live, ...change });
  const speedText = (v) => (v === 0 ? t('steht still') : v < 30 ? t('langsam') : v < 70 ? t('mittel') : t('schnell'));
  let strength = $state(0), speed = $state(0);
  $effect.pre(() => {
    strength = live.strength;
    speed = live.speed;
  });
</script>

<div class="live">
  <div class="forms" role="radiogroup" aria-label={t('Form')}>
    {#each LIVE_STYLES as st (st.id)}
      <button class="form" class:on={live.style === st.id} role="radio" aria-checked={live.style === st.id} title={t(st.text)} onclick={() => set({ style: st.id })}>
        <Ambient live={{ ...live, style: st.id }} {mode} box />
        <span>{t(st.name)}</span>
      </button>
    {/each}
  </div>
  <div class="row wrap pals" role="radiogroup" aria-label={t('Farben')}>
    {#each LIVE_PALETTES as p (p.id)}
      <button class="pal" class:on={live.palette === p.id} role="radio" aria-checked={live.palette === p.id} title={t(p.name)} aria-label={t(p.name)}
        style="background: conic-gradient({p.c[0]}, {p.c[1]}, {p.c[2]}, {p.c[3]}, {p.c[0]})" onclick={() => set({ palette: p.id })}></button>
    {/each}
    <span class="muted">{t(LIVE_PALETTES.find((p) => p.id === live.palette)?.name || '')}</span>
  </div>
  <div class="row wrap" role="radiogroup" aria-label={t('Muster')}>
    <span class="muted lbl">{t('Muster')}</span>
    {#each LIVE_PATTERNS as p (p.id)}
      <button class="chip" class:on={live.pattern === p.id} role="radio" aria-checked={live.pattern === p.id} onclick={() => set({ pattern: p.id })}>{t(p.name)}</button>
    {/each}
  </div>
  <label class="slider">
    <span>{t('Leuchtkraft')}</span>
    <input type="range" min="20" max="160" step="5" bind:value={strength} onchange={() => set({ strength })} />
    <span class="val">{strength} %</span>
  </label>
  {#if showSpeed}
  <label class="slider">
    <span>{t('Bewegung')}</span>
    <input type="range" min="0" max="100" step="5" bind:value={speed} onchange={() => set({ speed })} />
    <span class="val">{speedText(speed)}</span>
  </label>
  {/if}
</div>

<style>
  .live { display: flex; flex-direction: column; gap: 12px; }
  .forms { display: grid; grid-template-columns: repeat(auto-fill, minmax(118px, 1fr)); gap: 8px; }
  .form { position: relative; height: 74px; padding: 0; border-radius: var(--r-sm); overflow: hidden; border: 2px solid var(--border); background: none; cursor: pointer; }
  .form.on { border-color: var(--accent); box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 35%, transparent); }
  .form span { position: absolute; left: 8px; bottom: 5px; font-size: 12px; font-weight: 600; color: #fff; text-shadow: 0 1px 3px rgba(0, 0, 0, .85); }
  .pals { gap: 8px; align-items: center; }
  .pal { width: 34px; height: 34px; min-width: 0; padding: 0; border-radius: 50%; border: 2px solid transparent; cursor: pointer; }
  .pal.on { border-color: var(--text); box-shadow: 0 0 0 2px var(--accent); }
  .chip { padding: 5px 12px; border-radius: 999px; font-size: 13px; }
  .chip.on { background: var(--accent); border-color: var(--accent); color: var(--on-accent); }
  .lbl { margin-right: 4px; }
  .slider { display: grid; grid-template-columns: 110px minmax(0, 1fr) 90px; align-items: center; gap: 12px; font-size: 14px; }
  .slider input { width: 100%; accent-color: var(--accent); }
  .val { color: var(--muted); font-size: 13px; }
</style>
