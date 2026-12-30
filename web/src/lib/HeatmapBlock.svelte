<script>
  import Sym from './Sym.svelte';
  import { get } from './api.js';
  import { t, locale, i18n } from './i18n.svelte.js';

  // When is a lot going on? A recorded value by weekday and hour: the server
  // hands out hourly averages, sorted here into the week of this device.
  let { source, opt } = $props();
  let data = $state(null);
  let error = $state('');
  let tip = $state(null);

  $effect(() => {
    const path = `/tiles/${source.id}/hours?${new URLSearchParams({ days: String(opt.days || 28), series: opt.series || '' })}`;
    i18n.lang;
    let stopped = false;
    const load = async () => {
      try {
        const res = await get(path);
        if (stopped) return;
        data = res;
        error = '';
      } catch (e) {
        if (!stopped) error = e.message;
      }
    };
    data = null;
    load();
    const timer = setInterval(() => document.visibilityState === 'visible' && load(), 15 * 60000);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  });

  // Monday first. cells[day][hour] = average, or null without values.
  let cells = $derived.by(() => {
    const sum = Array.from({ length: 7 }, () => Array(24).fill(0));
    const n = Array.from({ length: 7 }, () => Array(24).fill(0));
    for (const [ts, v] of data?.hours || []) {
      const d = new Date(ts);
      const day = (d.getDay() + 6) % 7;
      sum[day][d.getHours()] += v;
      n[day][d.getHours()]++;
    }
    return sum.map((row, d) => row.map((v, h) => (n[d][h] ? v / n[d][h] : null)));
  });
  let flat = $derived(cells.flat().filter((v) => v != null));
  let lo = $derived(Math.min(...flat));
  let hi = $derived(Math.max(...flat));
  const strength = (v) => (hi > lo ? (v - lo) / (hi - lo) : 0.5);
  let days = $derived(Array.from({ length: 7 }, (_, i) => new Date(2024, 0, 1 + i).toLocaleDateString(locale(), { weekday: 'short' })));
  function fmt(v) {
    if (data?.bytes) {
      const u = ['B', 'KB', 'MB', 'GB', 'TB'];
      let i = 0;
      while (Math.abs(v) >= 1024 && i < u.length - 1) { v /= 1024; i++; }
      return `${v.toLocaleString(locale(), { maximumFractionDigits: v < 10 && i ? 1 : 0 })} ${u[i]}`;
    }
    return v.toLocaleString(locale(), { maximumFractionDigits: Math.abs(v) < 10 ? 1 : 0 }) + (data?.unit ? ' ' + data.unit : '');
  }
  const hour = (h) => String(h).padStart(2, '0');
  let top = $derived.by(() => {
    let best = null;
    cells.forEach((row, d) => row.forEach((v, h) => { if (v != null && (!best || v > best.v)) best = { v, d, h }; }));
    return best;
  });
  const say = (c) => `${t('{day} {from}–{to} Uhr', { day: days[c.d], from: hour(c.h), to: hour((c.h + 1) % 24) })}: ${c.v == null ? t('keine Werte') : 'Ø ' + fmt(c.v)}`;
</script>

{#if error || (data && !flat.length)}
  <div class="hint">{#if error}<span><Sym n="warnung" /> {error}</span>{:else}{t('Noch keine Werte aufgezeichnet – die Heatmap füllt sich mit der Zeit.')}{/if}</div>
{:else if !data}
  <div class="hint">{t('Lade …')}</div>
{:else}
  <div class="heat">
    <div class="head"><b>{data.label}</b><span class="info">{tip ? say(tip) : top ? t('Am meisten: {when}', { when: say(top) }) : ''}</span></div>
    <div class="grid" role="img" aria-label="{data.label}. {top ? t('Am meisten: {when}', { when: say(top) }) : ''}" onpointerleave={() => (tip = null)}>
      {#each cells as row, d (d)}
        <span class="day">{days[d]}</span>
        {#each row as v, h (h)}
          <i role="presentation" class:none={v == null} style:--s={v == null ? 0 : strength(v)} onpointerenter={() => (tip = { d, h, v })}></i>
        {/each}
      {/each}
      <span></span>
      {#each { length: 24 }, h (h)}<span class="hour">{h % 6 === 0 ? hour(h) : ''}</span>{/each}
    </div>
    <div class="scale" aria-hidden="true"><span>{fmt(lo)}</span><i></i><span>{fmt(hi)}</span></div>
  </div>
{/if}

<style>
  .heat { height: 100%; box-sizing: border-box; padding: clamp(6px, 3cqmin, 14px); display: flex; flex-direction: column; gap: 6px; font-size: calc(clamp(10px, 2.4cqw, 13px) * var(--ib-scale, 1)); }
  .head { display: flex; flex-wrap: wrap; gap: 2px 12px; justify-content: space-between; min-width: 0; }
  .info { color: var(--muted); font-variant-numeric: tabular-nums; }
  .grid { flex: 1 1 0; min-height: 0; display: grid; grid-template-columns: auto repeat(24, minmax(0, 1fr)); grid-template-rows: repeat(7, minmax(0, 1fr)) auto; gap: 2px; }
  .day { color: var(--muted); align-self: center; padding-right: 4px; line-height: 1; }
  .hour { color: var(--muted); line-height: 1.2; white-space: nowrap; width: 0; }
  .grid i { border-radius: 2px; background: color-mix(in srgb, var(--ib-accent) calc(8% + var(--s) * 92%), color-mix(in srgb, var(--text) 8%, transparent)); }
  .grid i:hover { outline: 2px solid var(--text); outline-offset: -1px; }
  .grid i.none { background: none; border: 1px dashed color-mix(in srgb, var(--text) 16%, transparent); box-sizing: border-box; }
  .scale { display: flex; align-items: center; gap: 6px; color: var(--muted); align-self: flex-end; font-variant-numeric: tabular-nums; }
  .scale i { width: 90px; height: 7px; border-radius: 4px; background: linear-gradient(90deg, color-mix(in srgb, var(--ib-accent) 8%, color-mix(in srgb, var(--text) 8%, transparent)), var(--ib-accent)); }
  .hint { height: 100%; display: grid; place-items: center; padding: 10px; text-align: center; font-size: 13px; opacity: .8; box-sizing: border-box; }
</style>
