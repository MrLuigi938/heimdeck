<script>
  // Flags ("Merker"): the person's own values, which workflows set and check
  // and other programs may change. Seen, set and removed here.
  import Sym from './Sym.svelte';
  import { put, del } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import { confirmDialog } from './dialog.svelte.js';
  import { FLAGS } from './workflow.js';

  let { flags = $bindable([]), used = [] } = $props();
  let name = $state('');
  let value = $state('');
  let busy = $state(false);

  // The workflows that set or check a flag.
  function users(flag) {
    const same = (x) => (x || '').toLowerCase() === flag.toLowerCase();
    const reads = (c) => Number(c?.tile) === FLAGS && same(c.stat);
    const steps = (list) => (list || []).some((s) => same(s.flag) || reads(s.if) || (s.text || '').toLowerCase().includes('· ' + flag.toLowerCase() + '}') || steps(s.then) || steps(s.else));
    return used.filter((r) => r.triggers.some(reads) || r.conds.some(reads) || steps(r.steps)).map((r) => r.name);
  }
  async function set(n, v) {
    busy = true;
    try {
      flags = await put('/rules/flags', { name: n, value: v });
      return true;
    } catch (e) {
      toast(e.message, 'bad');
      return false;
    } finally {
      busy = false;
    }
  }
  async function add() {
    if (await set(name, value)) name = value = '';
  }
  async function remove(f) {
    const by = users(f.name);
    if (by.length && !(await confirmDialog(t('Diese Workflows benutzen ihn: {names}', { names: by.join(', ') }), { title: t('Merker „{name}“ löschen?', { name: f.name }), confirmLabel: t('Löschen'), danger: true }))) return;
    try {
      flags = await del('/rules/flags/' + encodeURIComponent(f.name));
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
</script>

<h4>{t('Merker')} <span class="sub">{t('eigene Werte wie „Urlaub = an“, die Workflows setzen und prüfen')}</span></h4>
<div class="flags">
  {#each flags as f (f.name)}
    <div class="flag">
      <Sym n="flagge" /> <b>{f.name}</b>
      <input value={f.value} maxlength="200" placeholder={t('leer')} aria-label={t('Wert von {name}', { name: f.name })} onchange={(e) => set(f.name, e.currentTarget.value)} />
      <button class="small ghost" onclick={() => remove(f)} title={t('Löschen')} aria-label={t('{name} löschen', { name: f.name })}><Sym n="tonne" /></button>
    </div>
  {/each}
  <form class="flag" onsubmit={(e) => { e.preventDefault(); add(); }}>
    <input bind:value={name} maxlength="40" placeholder={t('Neuer Merker, z. B. Urlaub')} aria-label={t('Name des Merkers')} />
    <input bind:value maxlength="200" placeholder={t('Wert, z. B. an')} aria-label={t('Wert')} />
    <button class="small" disabled={busy || !name.trim()}><Sym n="plus" /> {t('Anlegen')}</button>
  </form>
</div>

<style>
  h4 { margin: 6px 0 0; }
  .sub { font-weight: 400; font-size: 12.5px; color: var(--muted); }
  .flags { display: grid; gap: 6px; }
  .flag { display: grid; grid-template-columns: auto minmax(80px, 1fr) minmax(80px, 1fr) auto; gap: 8px; align-items: center; margin: 0; }
  form.flag { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto; }
  .flag b { overflow-wrap: anywhere; }
  .flag input { min-width: 0; width: 100%; }
</style>
