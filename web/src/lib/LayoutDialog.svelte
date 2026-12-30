<script>
  import SymText from './SymText.svelte';
  import Sym from './Sym.svelte';
  import Modal from './Modal.svelte';
  import { t } from './i18n.svelte.js';
  import { toast } from './toast.svelte.js';
  import { TEMPLATES, readShared } from './pageTemplates.js';
  import { PATHS } from './symbols.js';
  import { BLOCK_TYPES } from './infoBlocks.js';

  // Ready-made pages to choose from, and layouts as a file: to pass one on and
  // to use one somebody else made.
  let { onUse, onExport, onClose } = $props();
  let file = $state();

  const rowsOf = (tpl) => Math.max(14, ...Object.values(tpl.desktop).map((p) => p.y + p.h));
  const NAMES = { search: 'suche' };
  const sign = (tpl, id) => NAMES[id] || BLOCK_TYPES[tpl.blocks?.[id]?.type]?.icon || '';

  async function load(e) {
    const f = e.currentTarget.files?.[0];
    e.currentTarget.value = '';
    if (!f) return;
    const tpl = f.size < 512 * 1024 ? readShared(await f.text()) : null;
    if (!tpl) return toast(t('Das ist keine Layout-Datei von Heimdeck.'), 'bad');
    onUse(tpl, true);
  }
</script>

<Modal title={t('Vorlagen und Teilen')} {onClose} wide>
  <p class="help"><SymText text={t('Eine Vorlage ordnet die Seite neu an und legt passende Blöcke dazu. Deine Gruppen kommen der Reihe nach auf ihre Plätze, deine Blöcke bleiben erhalten. Mit ↶ geht es zurück, gespeichert wird erst mit „Fertig“.')} /></p>
  <div class="gallery">
    {#each TEMPLATES as tpl (tpl.id)}
      <button type="button" class="tpl" onclick={() => onUse(tpl, false)}>
        <svg viewBox="0 0 120 {rowsOf(tpl) * 4.4}" aria-hidden="true">
          {#each Object.entries(tpl.desktop) as [id, p] (id)}
            <rect x={p.x * 10 + 0.8} y={p.y * 4.4 + 0.6} width={p.w * 10 - 1.6} height={p.h * 4.4 - 1.2} rx="1.4" class:group={id.startsWith('g')} class:info={id in tpl.blocks} />
            {#if sign(tpl, id) && p.h > 1}<path class="sign" d={PATHS[sign(tpl, id)]} transform="translate({(p.x + p.w / 2) * 10 - 4} {(p.y + p.h / 2) * 4.4 - 4}) scale(.333)" />{/if}
          {/each}
        </svg>
        <b>{t(tpl.name)}</b>
        <span class="help">{t(tpl.text)}</span>
      </button>
    {/each}
  </div>
  <h3>{t('Layout teilen')}</h3>
  <p class="help">{t('Die Datei enthält nur Anordnung, Blöcke und ihr Aussehen – keine Kacheln, Texte, Orte oder Bilder.')}</p>
  <div class="share">
    <button type="button" onclick={onExport}><Sym n="laden" /> {t('Dieses Layout als Datei sichern')}</button>
    <button type="button" onclick={() => file.click()}><Sym n="hochladen" /> {t('Layout aus einer Datei laden')}</button>
    <input type="file" accept=".json,application/json" bind:this={file} onchange={load} hidden />
  </div>
</Modal>

<style>
  .gallery { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 10px; }
  .tpl { display: grid; gap: 6px; align-content: start; text-align: left; padding: 12px; border-radius: var(--r-md); white-space: normal; }
  svg { width: 100%; max-height: 150px; background: color-mix(in srgb, var(--text) 5%, transparent); border-radius: var(--r-xs); }
  rect { fill: color-mix(in srgb, var(--text) 16%, transparent); }
  rect.group { fill: color-mix(in srgb, var(--text) 9%, transparent); stroke: color-mix(in srgb, var(--text) 25%, transparent); stroke-width: .5; }
  rect.info { fill: color-mix(in srgb, var(--accent) 38%, transparent); }
  .sign { fill: none; stroke: var(--text); stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
  h3 { margin: 18px 0 4px; }
  .share { display: flex; flex-wrap: wrap; gap: 8px; }
</style>
