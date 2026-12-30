<script>
  import SymText from './SymText.svelte';
  import Sym from './Sym.svelte';
  import { t } from './i18n.svelte.js';
  import { confirmDialog } from './dialog.svelte.js';
  import Chart from './Chart.svelte';
  // Renders the generic widget format every integration returns. Long content
  // is folded: one warning (two lines) and three list entries, with an arrow
  // to show the rest.
  let { widget, onAction = null, newTab = true, link = (u) => u, compact = true } = $props();
  let busy = $state('');
  let expanded = $state(false);

  // The boxes of the values fill their rows evenly: six in two rows of three
  // rather than five and one. A long value ("16,0 GB / 31,1 GB") takes two places.
  let statsW = $state(0);
  const long = (s) => [...String(s.value ?? '')].length > 11;
  let statCols = $derived.by(() => {
    if (!statsW || !widget?.stats?.length) return 0;
    const most = Math.max(1, Math.floor((statsW + 6) / 112));
    const units = widget.stats.reduce((n, s) => n + (long(s) && most > 1 ? 2 : 1), 0);
    return Math.max(widget.stats.some(long) && most > 1 ? 2 : 1, Math.ceil(units / Math.ceil(units / most)));
  });
  // How many columns each box takes: placed as the grid does it (first free
  // place), then the last one of the last row fills what is left of that row.
  let spans = $derived.by(() => {
    if (!statCols) return [];
    const free = []; // row → free from this column on, and holes before it
    const at = widget.stats.map((s) => {
      const n = statCols > 1 && long(s) ? 2 : 1;
      for (let y = 0; ; y++) {
        free[y] ??= Array(statCols).fill(true);
        for (let x = 0; x + n <= statCols; x++) {
          if (!free[y].slice(x, x + n).every(Boolean)) continue;
          free[y].fill(false, x, x + n);
          return { n, x, y };
        }
      }
    });
    const last = at.filter((p) => p.y === free.length - 1).sort((a, b) => b.x - a.x)[0];
    return at.map((p) => (p === last ? statCols - p.x : p.n));
  });

  const MAX_ITEMS = 3;
  const LONG_ALERT = 110;

  let alerts = $derived(widget?.alerts || []);
  let items = $derived(widget?.items || []);
  let hiddenAlerts = $derived(compact && !expanded ? Math.max(0, alerts.length - 1) : 0);
  // Pictures are a fixed row of four, never folded.
  let hiddenItems = $derived(compact && !expanded && !widget?.thumbs ? Math.max(0, items.length - MAX_ITEMS) : 0);
  let foldable = $derived(compact && (alerts.length > 1 || (items.length > MAX_ITEMS && !widget?.thumbs) || alerts.some((a) => a.length > LONG_ALERT)));

  async function run(a) {
    if (!onAction) return;
    if (a.confirm && !(await confirmDialog(a.confirm, { confirmLabel: a.label, danger: a.tone === 'danger' }))) return;
    busy = keyOf(a);
    try {
      await onAction(a);
    } finally {
      busy = '';
    }
  }
  const keyOf = (a) => a.id + JSON.stringify(a.params || {});

  // A list that fills its tile (widget.fit, e.g. RSS with "automatic"): in
  // the free grid only as many entries as fit into the tile's size are
  // shown – a taller tile shows more, and nothing is cut in half.
  function fitList(node, on) {
    let ro;
    // New data replaces the entries: fit again.
    const mo = new MutationObserver(() => on && fit());
    mo.observe(node, { childList: true });
    const fit = () => {
      const tile = node.closest('.cell > .tile');
      const rows = [...node.querySelectorAll(':scope > .item')];
      rows.forEach((r) => (r.style.display = ''));
      if (!on || !tile) return;
      for (let i = rows.length - 1; i > 0 && tile.scrollHeight > tile.clientHeight + 1; i--) rows[i].style.display = 'none';
    };
    const start = () => {
      ro?.disconnect();
      const tile = node.closest('.cell > .tile');
      if (!on || !tile) return fit();
      ro = new ResizeObserver(fit);
      ro.observe(tile);
      fit();
    };
    start();
    return {
      update(v) {
        on = v;
        start();
      },
      destroy: () => {
        ro?.disconnect();
        mo.disconnect();
      },
    };
  }
</script>

{#if widget}
  <div class="widget">
    {#if widget.stats?.length}
      <div class="stats" bind:clientWidth={statsW} style:grid-template-columns={statCols ? `repeat(${statCols}, minmax(0, 1fr))` : null}>
        {#each widget.stats as s, i}
          <div class="stat" style:grid-column={spans[i] > 1 ? `span ${spans[i]}` : null} title="{s.label}: {s.value}">
            <div class="value {s.tone || ''}" style="--n:{[...String(s.value)].length}"><SymText text={s.value} /></div>
            <div class="label" style="--w:{Math.max(...String(s.label).split(/[\s-]+/).map((x) => x.length))}">{s.label}</div>
          </div>
        {/each}
      </div>
    {/if}

    {#if widget.charts?.length}
      <div class="charts">
        {#each widget.charts as c, i (c.id || i)}<Chart chart={c} height={c.kind === 'bar' || c.kind === 'donut' ? 0 : 118} />{/each}
      </div>
    {/if}

    {#if alerts.length}
      <ul class="alerts" class:clamped={compact && !expanded}>
        {#each alerts.slice(0, alerts.length - hiddenAlerts) as a}<li title={a}><Sym n="warnung" /> {a}</li>{/each}
      </ul>
    {/if}

    {#if items.length && widget.thumbs}
      <!-- Pictures (camera snapshots, photos): a small grid instead of a list. -->
      <div class="items">
        {#if widget.itemsTitle}<div class="items-title">{widget.itemsTitle}</div>{/if}
        <div class="thumbs">
          {#each items.slice(0, 4) as it}
            <a class="thumb" href={it.url ? link(it.url) : undefined} target={newTab ? '_blank' : undefined} rel="noopener noreferrer" title={it.title}>
              {#if it.image}<img src={link(it.image)} alt="" loading="lazy" onerror={(e) => (e.currentTarget.style.visibility = 'hidden')} />{/if}
              <span class="thumb-caption"><SymText text={it.title} />{#if it.badge} · {it.badge}{/if}</span>
            </a>
          {/each}
        </div>
      </div>
    {:else if items.length}
      <div class="items" use:fitList={!compact && !!widget.fit}>
        {#if widget.itemsTitle}<div class="items-title">{widget.itemsTitle}</div>{/if}
        {#each items.slice(0, items.length - hiddenItems) as it}
          <div class="item">
            <div class="item-main">
              <div class="item-head">
                {#if it.url}
                  <a class="item-title" href={link(it.url)} target={newTab ? '_blank' : undefined} rel="noopener noreferrer" title={it.title}><SymText text={it.title} /></a>
                {:else}
                  <span class="item-title" title={it.title}><SymText text={it.title} /></span>
                {/if}
                {#if it.badge}<span class="badge"><SymText text={it.badge} /></span>{/if}
              </div>
              {#if it.subtitle}<div class="item-sub" title={it.subtitle}><SymText text={it.subtitle} /></div>{/if}
              {#if it.progress != null}
                <div class="bar"><div style="width:{it.progress}%"></div></div>
              {/if}
            </div>
            {#if it.actions?.length && onAction}
              <div class="item-actions">
                {#each it.actions as a}
                  <button class="small {a.tone || ''}" disabled={busy === keyOf(a)} onclick={() => run(a)}><SymText text={a.label} /></button>
                {/each}
              </div>
            {/if}
          </div>
        {/each}
      </div>
    {/if}

    {#if foldable}
      <button class="fold" onclick={() => (expanded = !expanded)} aria-expanded={expanded}>
        {#if expanded}<Sym n="oben" /> {t('weniger anzeigen')}{:else}<Sym n="unten" /> {hiddenItems + hiddenAlerts > 0 ? t('{n} weitere anzeigen', { n: hiddenItems + hiddenAlerts }) : t('alles anzeigen')}{/if}
      </button>
    {/if}

    {#if widget.actions?.length && onAction}
      <div class="row">
        {#each widget.actions as a}
          <button class="small {a.tone || ''}" disabled={busy === keyOf(a)} onclick={() => run(a)}><SymText text={a.label} /></button>
        {/each}
      </div>
    {/if}
  </div>
{/if}

<style>
  .charts { display: grid; gap: 12px; min-width: 0; }
  /* minmax(0, 1fr) keeps long, unbreakable text from widening the tile. */
  .widget { display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; min-width: 0; }
  .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(88px, 1fr)); gap: 6px; grid-auto-flow: row dense; }
  /* The value shrinks with its length so it fits the box (100cqi = box width). */
  .stat { background: var(--surface-2); border-radius: var(--r-sm); padding: 8px 10px; min-width: 0; container-type: inline-size; }
  .value { font-size: clamp(11px, calc(100cqi / (var(--n, 4) * 0.6)), 17px); font-weight: 650; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; font-variant-numeric: tabular-nums; }
  /* The longest word still fits in one line, down to 10.5 px. */
  .label { font-size: clamp(10.5px, calc(100cqi / (var(--w, 8) * .56)), 12px); line-height: 1.3; color: var(--muted); display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; hyphens: auto; overflow-wrap: break-word; }
  .alerts { margin: 0; padding: 8px 10px; list-style: none; font-size: 12.5px; line-height: 1.4; color: var(--warn-text); background: color-mix(in srgb, var(--warn) 10%, transparent); border-radius: var(--r-sm); display: grid; gap: 4px; min-width: 0; overflow-wrap: anywhere; }
  .alerts.clamped li { display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
  .items { display: grid; grid-template-columns: minmax(0, 1fr); gap: 2px; min-width: 0; }
  .items-title { font-size: 12px; color: var(--muted); margin-bottom: 4px; }
  .item { display: flex; flex-wrap: wrap; gap: 6px 8px; align-items: center; padding: 6px 0; border-top: 1px solid var(--border); min-width: 0; }
  .item:first-of-type { border-top: 0; }
  .item-main { flex: 1 1 160px; min-width: 0; }
  .item-head { display: flex; gap: 6px; align-items: center; min-width: 0; }
  .item-title { font-size: 13.5px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  a.item-title:hover { color: var(--accent-text); }
  .item-sub { font-size: 12px; color: var(--muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .badge { font-size: 10.5px; padding: 1px 6px; border-radius: 6px; background: var(--surface-2); color: var(--muted); white-space: nowrap; flex: none; }
  .bar { height: 4px; background: var(--surface-2); border-radius: 4px; margin-top: 5px; overflow: hidden; }
  .bar > div { height: 100%; background: var(--accent); border-radius: 4px; transition: width .4s; }
  .item-actions { display: flex; gap: 4px; flex: none; margin-left: auto; }
  .thumbs { display: grid; grid-template-columns: repeat(auto-fill, minmax(110px, 1fr)); gap: 6px; }
  .thumb { position: relative; aspect-ratio: 16 / 10; border-radius: var(--r-xs); overflow: hidden; background: var(--surface-2); display: block; }
  .thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
  .thumb-caption { position: absolute; inset: auto 0 0 0; padding: 14px 7px 4px; font-size: 12px; color: #fff; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
    background: linear-gradient(transparent, rgba(0, 0, 0, .65)); }
  .fold { justify-self: start; background: none; border: 0; padding: 0; font-size: 12.5px; color: var(--muted); }
  .fold:hover { color: var(--accent-text); }
</style>
