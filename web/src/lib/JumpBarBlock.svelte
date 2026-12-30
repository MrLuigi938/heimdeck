<script>
  import { t } from './i18n.svelte.js';
  import { portal } from './portal.js';

  // The jump bar as a block of the free page layout: the groups of the page as
  // chips, the one being read is marked. With sticky (setting jumpBar) the bar
  // stays at the top of the window once its block has scrolled away – drawn
  // over the page at the block's width. Blocks are size containers, which
  // would keep a fixed element inside them, so the stuck bar moves to <body>.
  // nav: bound to the bar, so the dashboard can tell which group is below it.
  let { targets = [], active = 0, onJump, sticky = false, arranging = false, nav = $bindable(), height = $bindable(0) } = $props();

  let slot;
  let stuck = $state(false);
  let box = $state({ left: 0, width: 0 });

  function check() {
    if (!slot) return;
    const r = slot.getBoundingClientRect();
    const on = sticky && !arranging && r.top < 0 && r.width > 0;
    box = { left: Math.round(r.left), width: Math.round(r.width) };
    stuck = on;
  }
  // The marked group stays in view in a bar that scrolls sideways.
  $effect(() => {
    active;
    const row = nav?.firstElementChild;
    const chip = row?.querySelector('.on');
    if (chip) row.scrollTo({ left: chip.offsetLeft - row.offsetLeft - (row.clientWidth - chip.offsetWidth) / 2, behavior: 'smooth' });
  });
  $effect(() => {
    sticky;
    arranging;
    check();
  });
</script>

<svelte:window onscroll={check} onresize={check} />

<div class="jb-slot" bind:this={slot}>
  <nav class="jumpbar-block" class:stuck bind:this={nav} bind:clientHeight={height} use:portal={stuck}
    style:left={stuck ? box.left + 'px' : null} style:width={stuck ? box.width + 'px' : null} aria-label={t('Zu einer Gruppe springen')}>
    <div class="jump-chips">
      {#each targets as g (g.id)}
        <button class="jump-chip" class:on={active === g.id} aria-current={active === g.id ? 'location' : undefined} onclick={() => onJump?.(g.id)}>{g.name}</button>
      {:else}
        <span class="none">{t('Noch keine Gruppen auf dieser Seite')}</span>
      {/each}
    </div>
  </nav>
</div>

<style>
  /* One row, whatever the block: more groups than fit scroll sideways, the
     marked one comes into view. It has the same height stuck and in its place. */
  .jb-slot { width: 100%; height: 100%; display: flex; align-items: center; min-width: 0; }
  .jumpbar-block { position: relative; width: 100%; min-width: 0; }
  .jumpbar-block.stuck { position: fixed; top: 0; z-index: 25; padding: 6px 8px; border-radius: 0 0 var(--r-md) var(--r-md); background: var(--surface-solid); box-shadow: var(--shadow); }
  .jump-chips { display: flex; gap: 4px; justify-content: safe center; overflow-x: auto; scrollbar-width: none; }
  .jump-chip { flex: none; height: 32px; min-height: 0; padding: 0 12px; font-size: 13px; border-radius: var(--r-xs); background: var(--surface); border: 1px solid var(--border); color: var(--muted); white-space: nowrap; }
  .jump-chip:hover { color: var(--text); border-color: var(--border-strong); }
  .jump-chip.on { background: color-mix(in srgb, var(--accent) 20%, var(--surface-solid)); border-color: var(--accent); color: var(--text); font-weight: 500; }
  .none { font-size: 13px; color: var(--muted); }
</style>
