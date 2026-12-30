<script>
  import { systemValues } from './infoBlocks.js';
  import { locale } from './i18n.svelte.js';

  // The load of a machine: a ring per percentage, below (when there is room)
  // drives as bars and the other values. The colour follows the tile's own
  // limits; without one it warns from 80 % and 92 %.
  let { widget, opt, it } = $props();
  let v = $derived(systemValues(widget));
  // How many rings fit side by side, and whether there is room below them.
  let rings = $derived(v.gauges.slice(0, Math.max(2, Math.min(6, it.w <= 2 ? 2 : it.w))));
  let rows = $derived(Math.max(0, Math.floor((it.h - 3) * 1.35)));
  let bars = $derived(v.bars.slice(0, rows));
  let rest = $derived(opt.rest ? v.rest.slice(0, Math.max(0, rows - bars.length) * (it.w >= 5 ? 2 : 1)) : []);
  const tone = (g) => g.tone || (g.value >= 92 ? 'bad' : g.value >= 80 ? 'warn' : '');
  const num = (n) => n.toLocaleString(locale(), { maximumFractionDigits: 0 });
  const R = 42;
  const LEN = 2 * Math.PI * R;
</script>

<div class="sys" class:only={!bars.length && !rest.length}>
  {#if rings.length}
    <div class="rings" style:--n={rings.length}>
      {#each rings as g (g.label)}
        <div class="ring {tone(g)}">
          <svg viewBox="0 0 100 100" role="img" aria-label="{g.label}: {num(g.value)} %">
            <circle cx="50" cy="50" r={R} class="track" />
            <circle cx="50" cy="50" r={R} class="fill" stroke-dasharray="{(g.value / 100) * LEN} {LEN}" transform="rotate(-90 50 50)" />
            <text x="50" y="59" text-anchor="middle">{num(g.value)}<tspan class="pc" dx="2">%</tspan></text>
          </svg>
          <span class="label" title={g.label}>{g.label}</span>
        </div>
      {/each}
    </div>
  {/if}
  {#each bars as b (b.label)}
    <div class="bar {tone(b)}"><span class="name" title={b.label}>{b.label}</span><span class="line"><i style:width="{b.value}%"></i></span><b>{num(b.value)} %</b></div>
  {/each}
  {#if rest.length}
    <dl class:two={it.w >= 5}>
      {#each rest as r (r.label)}<div class={r.tone}><dt title={r.label}>{r.label}</dt><dd>{r.value}</dd></div>{/each}
    </dl>
  {/if}
</div>

<style>
  .sys { height: 100%; box-sizing: border-box; padding: clamp(6px, 4cqmin, 16px); display: flex; flex-direction: column; gap: 8px; font-size: calc(clamp(11px, 3.4cqw, 14px) * var(--ib-scale, 1)); min-height: 0; }
  .rings { display: grid; grid-template-columns: repeat(var(--n), minmax(0, 1fr)); gap: 8px; flex: 1 1 0; min-height: 0; }
  .ring { display: flex; flex-direction: column; align-items: center; min-height: 0; min-width: 0; --c: var(--ib-accent); }
  .warn { --c: var(--warn); }
  .bad { --c: var(--bad); }
  .ring svg { flex: 1 1 0; min-height: 0; width: 100%; }
  circle { fill: none; stroke-width: 9; }
  .track { stroke: color-mix(in srgb, var(--text) 12%, transparent); }
  .fill { stroke: var(--c); stroke-linecap: round; transition: stroke-dasharray .6s ease-out; }
  text { font-size: 27px; font-weight: 600; fill: var(--text); font-variant-numeric: tabular-nums; }
  .pc { font-size: 15px; fill: var(--muted); }
  .label { max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--muted); line-height: 1.3; }
  .bar { --c: var(--ib-accent); display: grid; grid-template-columns: minmax(0, 1fr) 2fr auto; gap: 8px; align-items: center; }
  .bar.warn { --c: var(--warn); }
  .bar.bad { --c: var(--bad); }
  .name, dt { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--muted); }
  .line { height: 6px; border-radius: 3px; background: color-mix(in srgb, var(--text) 12%, transparent); overflow: hidden; }
  .line i { display: block; height: 100%; background: var(--c); border-radius: 3px; }
  .bar b, dd { font-weight: 600; font-variant-numeric: tabular-nums; white-space: nowrap; }
  dl { margin: 0; display: grid; gap: 4px 16px; }
  dl.two { grid-template-columns: 1fr 1fr; }
  dl div { display: flex; justify-content: space-between; gap: 8px; min-width: 0; }
  dt { flex: 1 0 auto; max-width: 60%; }
  dd { margin: 0; min-width: 0; overflow: hidden; text-overflow: ellipsis; }
</style>
