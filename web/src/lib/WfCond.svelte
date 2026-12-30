<script>
  // One condition: a value of a tile or flag, whether a service answers, the
  // time or the sun – and, inside the steps, how the step before went.
  import { t } from './i18n.svelte.js';
  import WfCompare from './WfCompare.svelte';
  import WfDays from './WfDays.svelte';

  let { cond = $bindable(), tiles = [], inRun = false } = $props();
  const tileById = (id) => tiles.find((x) => x.id === Number(id));
  const needsTile = (k) => ['value', 'online', 'offline', 'sun'].includes(k);
  let choices = $derived(tiles.filter((x) => (cond.kind === 'value' ? x.stats.length : cond.kind === 'sun' ? x.kind === 'weather' : x.monitored)));
  // Another kind may need another tile: keep the chosen one only if it fits.
  function kindChanged() {
    if (!needsTile(cond.kind) || !choices.some((x) => x.id === Number(cond.tile))) cond.tile = cond.kind === 'sun' && choices.length === 1 ? choices[0].id : 0;
    cond.stat = '';
    cond.ext = false;
  }
</script>

<div class="wf-fields">
  <div class="wf-row">
    <select bind:value={cond.kind} onchange={kindChanged} aria-label={t('Bedingung')}>
      <option value="value">{t('ein Wert einer Kachel oder ein Merker')}</option>
      <option value="online">{t('ein Dienst ist erreichbar')}</option>
      <option value="offline">{t('ein Dienst ist nicht erreichbar')}</option>
      <option value="time">{t('die Uhrzeit liegt zwischen')}</option>
      <option value="sun">{t('es ist hell oder dunkel')}</option>
      {#if inRun}
        <option value="result">{t('das Ergebnis des letzten Schritts')}</option>
        <option value="failed">{t('der letzte Schritt ist fehlgeschlagen')}</option>
      {/if}
    </select>
    {#if needsTile(cond.kind)}
      <select bind:value={cond.tile} onchange={() => { cond.stat = ''; cond.ext = false; }} aria-label={cond.kind === 'sun' ? t('Ort (Wetter-Kachel)') : t('Kachel')}>
        <option value={0}>{cond.kind === 'sun' ? t('Ort wählen …') : t('Kachel wählen …')}</option>
        {#each choices as x (x.id)}<option value={x.id}>{x.name} ({x.group})</option>{/each}
      </select>
    {/if}
  </div>
  {#if cond.kind === 'value'}
    <div class="wf-row">
      <select bind:value={cond.stat} disabled={!cond.tile} aria-label={t('Wert')}>
        <option value="">{t('Wert wählen …')}</option>
        {#each tileById(cond.tile)?.stats || [] as st (st.label)}<option value={st.label}>{st.label} ({st.value || '–'})</option>{/each}
      </select>
      <WfCompare bind:op={cond.op} bind:value={cond.value} placeholder="0" />
    </div>
  {:else if cond.kind === 'result'}
    <div class="wf-row"><WfCompare bind:op={cond.op} bind:value={cond.value} placeholder="0" /></div>
    <span class="help">{t('Das Ergebnis ist die Antwort auf eine Frage, der Text der KI oder was eine aufgerufene Adresse geantwortet hat.')}</span>
  {:else if cond.kind === 'time'}
    <div class="wf-row">
      <input type="time" bind:value={cond.from} aria-label={t('von')} /> <span>{t('bis')}</span> <input type="time" bind:value={cond.to} aria-label={t('bis')} />
      <WfDays bind:days={cond.days} />
    </div>
  {:else if cond.kind === 'sun'}
    <select bind:value={cond.event} aria-label={t('hell oder dunkel')}>
      <option value="day">{t('hell – zwischen Sonnenaufgang und Sonnenuntergang')}</option>
      <option value="night">{t('dunkel – nach Sonnenuntergang')}</option>
    </select>
    {#if !choices.length}<span class="help">{t('Dafür braucht es eine Wetter-Kachel oder einen Wetter-Block – daher kommt der Ort.')}</span>{/if}
  {:else if (cond.kind === 'online' || cond.kind === 'offline') && tileById(cond.tile)?.public}
    <label class="check"><input type="checkbox" bind:checked={cond.ext} /> {t('über die öffentliche Adresse')}</label>
  {/if}
</div>
