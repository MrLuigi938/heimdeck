<script>
  import { put, post, del } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import { confirmDialog } from './dialog.svelte.js';
  import { parseBackgrounds } from './backgrounds.js';
  import { THEMES } from './themes.js';
  import Sym from './Sym.svelte';
  import SymbolPicker from './SymbolPicker.svelte';
  import BackgroundPicker from './BackgroundPicker.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import Shares from './Shares.svelte';

  let { ctx, boards, boardId, groups, photoTiles, onSwitchBoard, onClose } = $props();
  // svelte-ignore state_referenced_locally
  const { s, saveSetting, flash, onSaved } = ctx;

  // Editable copy of the user's own dashboards (shared ones are listed under "Shared with you").
  // svelte-ignore state_referenced_locally
  let rows = $state(boards.filter((b) => !b.shared).map((b) => ({ ...b, name: t(b.name) })));
  let fresh = $state({ name: '', icon: 'sym:koffer' });
  let openRow = $state(0);

  async function saveBoard(b) {
    try {
      if (!b.name.trim()) return;
      await put(`/boards/${b.id}`, { name: b.name, icon: b.icon, background: b.background, theme: b.theme || '' });
      flash();
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function addBoard(e) {
    e.preventDefault();
    try {
      const b = await post('/boards', $state.snapshot(fresh));
      rows.push(b);
      fresh = { name: '', icon: 'sym:koffer' };
      toast(t('Dashboard „{name}“ angelegt', { name: b.name }));
      onSaved({ keepOpen: true });
    } catch (err) {
      toast(err.message, 'bad');
    }
  }
  async function removeBoard(b) {
    const ok = await confirmDialog(t('Dashboard „{name}“ mit allen Gruppen und Kacheln löschen?', { name: b.name }), { danger: true });
    if (!ok) return;
    try {
      await del(`/boards/${b.id}`);
      rows.splice(rows.indexOf(b), 1);
      onSaved({ keepOpen: true });
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  // Page width per dashboard, kept as one setting {"boardId": width}.
  let widths = $derived.by(() => { try { return JSON.parse(s.pageWidthBoards || '{}') || {}; } catch { return {}; } });
  function saveWidth(id, width) {
    const next = { ...widths };
    if (width) next[id] = width; else delete next[id];
    saveSetting({ pageWidthBoards: Object.keys(next).length ? JSON.stringify(next) : '' });
  }
  // What a dashboard has of its own, in a few words.
  function own(b) {
    const list = [];
    if (b.theme) list.push(t(THEMES.find((th) => th.id === b.theme)?.name || b.theme));
    if (parseBackgrounds(b.background).length) list.push(t('eigener Hintergrund'));
    if (widths[b.id]) list.push(t('eigene Breite'));
    return list.length ? list.join(' · ') : t('Aussehen wie überall');
  }
</script>

<SetGroup title={t('Deine Dashboards')} note={t('Gewechselt wird oben neben dem Titel. Jeder Browser merkt sich das zuletzt benutzte.')}>
  {#each rows as b (b.id)}
    <div class="board" data-set={b.name}>
      <div class="line">
        <SymbolPicker value={b.icon} label={t('Symbol von {name}', { name: b.name })} onChange={(v) => { b.icon = v; saveBoard(b); }} />
        <input bind:value={b.name} onchange={() => saveBoard(b)} aria-label={t('Name')} />
        <button onclick={() => (openRow = openRow === b.id ? 0 : b.id)} aria-expanded={openRow === b.id} title={own(b)}><span class="own">{own(b)}</span><Sym n={openRow === b.id ? 'oben' : 'unten'} size={16} /></button>
        {#if b.id !== boardId}<button onclick={() => { onSwitchBoard(b.id); onClose(); }}>{t('Öffnen')}</button>{:else}<span class="here">{t('geöffnet')}</span>{/if}
      </div>
      {#if openRow === b.id}
        <div class="more">
          <SetRow field label={t('Theme')}>
            <select bind:value={b.theme} onchange={() => saveBoard(b)}>
              <option value="">{t('Allgemeines Theme')}</option>
              {#each THEMES.filter((th) => th.id !== 'auto') as th}<option value={th.id}>{t(th.name)}</option>{/each}
            </select>
          </SetRow>
          <SetRow field label={t('Seitenbreite')}>
            <select value={widths[b.id] || ''} onchange={(e) => saveWidth(b.id, e.target.value)}>
              <option value="">{t('Allgemeine Seitenbreite')}</option>
              <option value="normal">{t('Normal (1400 px)')}</option>
              <option value="wide">{t('Breit (1920 px)')}</option>
              <option value="full">{t('Volle Breite')}</option>
            </select>
          </SetRow>
          <SetRow stack label={t('Hintergrund')} help={t('Ohne eigenes Bild gilt das allgemeine aus „Aussehen“.')}>
            <BackgroundPicker compact value={b.background} {photoTiles} onChange={(v) => { b.background = v; saveBoard(b); }} />
          </SetRow>
          {#if rows.length > 1}
            <SetRow label={t('Dashboard löschen')} help={t('Mit allen Gruppen und Kacheln.')}><button class="danger" onclick={() => removeBoard(b)}><Sym n="tonne" size={16} /> {t('Löschen')}</button></SetRow>
          {/if}
        </div>
      {/if}
    </div>
  {/each}
  <form class="line add" onsubmit={addBoard}>
    <SymbolPicker value={fresh.icon} onChange={(v) => (fresh.icon = v)} />
    <input bind:value={fresh.name} placeholder={t('Name, z. B. Arbeit')} aria-label={t('Name')} required />
    <button class="primary"><Sym n="plus" size={16} /> {t('Anlegen')}</button>
  </form>
</SetGroup>
<Shares pageLayout={s.pageLayout} boards={rows} {groups} {onSaved} {onSwitchBoard} {onClose} />

<style>
  .line { display: flex; align-items: center; gap: 8px; padding: 12px 16px; }
  .line input { flex: 1 1 140px; min-width: 0; }
  .line > button { flex: none; max-width: 230px; }
  .own { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--muted); }
  .here { flex: none; min-width: 74px; text-align: center; font-size: 13px; color: var(--muted); }
  .more { border-top: 1px solid var(--border); background: color-mix(in srgb, var(--text) 3%, transparent); }
  @media (max-width: 640px) {
    .board .line { flex-wrap: wrap; }
    .board .line input { flex-basis: calc(100% - 80px); }
    .board .line > button { flex: 1 1 0; max-width: none; }
    .here { flex: 1 1 0; }
  }
</style>
