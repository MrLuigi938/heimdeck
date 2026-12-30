<script>
  import { keepIn } from './keepIn.js';
  import { tick } from 'svelte';
  import { t } from './i18n.svelte.js';
  import { BOARD_SYMBOLS, symbolOf } from './symbols.js';
  import Sym from './Sym.svelte';
  import BoardIcon from './BoardIcon.svelte';

  // Choosing the symbol of a dashboard from the set. A character of one's own
  // (a letter, an emoji) is still possible, at the bottom.
  let { value = '', label = '', onChange } = $props();
  let open = $state(false);
  let query = $state('');
  let own = $state('');
  let root = $state();
  let current = $derived(symbolOf(value));
  let shown = $derived.by(() => {
    const q = query.trim().toLowerCase();
    return q ? BOARD_SYMBOLS.filter(([n, l]) => (t(l) + ' ' + l + ' ' + n).toLowerCase().includes(q)) : BOARD_SYMBOLS;
  });

  async function toggle() {
    open = !open;
    if (!open) return;
    query = '';
    own = current ? '' : value;
    await tick();
    const box = root.querySelector('.panel');
    box.scrollIntoView({ block: 'nearest' });
    (box.querySelector('.sy.on') || box.querySelector('input')).focus({ preventScroll: true });
  }
  function choose(v) {
    onChange(v);
    close();
  }
  function close() {
    open = false;
    root?.querySelector('.now')?.focus();
  }
  function keys(e) {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      return close();
    }
    if (!e.target.classList.contains('sy')) return;
    const all = [...root.querySelectorAll('.sy')];
    const cols = Math.max(1, all.filter((x) => x.offsetTop === all[0].offsetTop).length);
    const d = { ArrowRight: 1, ArrowLeft: -1, ArrowDown: cols, ArrowUp: -cols }[e.key];
    if (!d) return;
    e.preventDefault();
    all[Math.max(0, Math.min(all.length - 1, all.indexOf(e.target) + d))].focus();
  }
</script>

<svelte:window onpointerdown={(e) => open && !root?.contains(e.target) && (open = false)} />

<div class="picker" bind:this={root}>
  <button type="button" class="now" onclick={toggle} aria-expanded={open} aria-label={label || t('Symbol wählen')} title={label || t('Symbol wählen')}><BoardIcon icon={value} /><Sym n="unten" size={12} /></button>
  {#if open}
    <div class="panel card" use:keepIn role="dialog" tabindex="-1" aria-label={t('Symbol wählen')} onkeydown={keys}>
      <input type="search" bind:value={query} placeholder={t('Symbol suchen')} aria-label={t('Symbol suchen')} />
      <div class="grid">
        {#each shown as [n, l] (n)}
          <button type="button" class="sy" class:on={current === n} aria-pressed={current === n} title={t(l)} aria-label={t(l)} onclick={() => choose('sym:' + n)}><Sym {n} size={20} /></button>
        {:else}
          <p class="help">{t('Kein passendes Symbol.')}</p>
        {/each}
      </div>
      <div class="own">
        <input bind:value={own} maxlength="8" placeholder={t('Eigenes Zeichen')} aria-label={t('Eigenes Zeichen')} onkeydown={(e) => e.key === 'Enter' && (e.preventDefault(), own.trim() && choose(own.trim()))} />
        <button type="button" class="small" disabled={!own.trim()} onclick={() => choose(own.trim())}>{t('Übernehmen')}</button>
      </div>
    </div>
  {/if}
</div>

<style>
  .picker { position: relative; flex: none; }
  .now { display: inline-flex; align-items: center; gap: 6px; font-size: 16px; padding-inline: 10px; }
  .panel { position: absolute; z-index: 30; top: calc(100% + 6px); left: 0; width: min(316px, 80vw); padding: 10px; display: grid; gap: 10px; background: var(--surface-solid); box-shadow: var(--shadow); }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(40px, 1fr)); gap: 4px; max-height: 232px; overflow-y: auto; }
  .sy { aspect-ratio: 1; padding: 0; display: grid; place-items: center; background: none; border-color: transparent; }
  .sy:hover { background: var(--surface-2); }
  .sy.on { background: color-mix(in srgb, var(--accent) 22%, transparent); border-color: var(--accent); }
  .own { display: flex; gap: 8px; }
  .own input { min-width: 0; flex: 1; }
  .help { grid-column: 1 / -1; margin: 6px; }
</style>
