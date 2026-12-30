<script>
  import { t } from './i18n.svelte.js';
  import { wall, wallState, setWall } from './wall.svelte.js';

  // "This device": what a tablet on the wall does. Kept in this browser.
  const flag = (name) => (e) => setWall(name, e.currentTarget.checked);
  const canWake = typeof navigator !== 'undefined' && !!navigator.wakeLock;
  let timesOk = $derived(!!wall.nightFrom && !!wall.nightTo && wall.nightFrom !== wall.nightTo);
</script>

<h3>{t('Dieses Gerät ist ein Wand-Bildschirm')}</h3>
<p class="help">{t('Für ein Tablet an der Wand oder einen Bildschirm, der immer läuft. Die Einstellungen hier gelten nur für diesen Browser, nicht für deine anderen Geräte.')}</p>
<label class="check"><input type="checkbox" checked={wall.on} onchange={flag('on')} /> {t('Als Wand-Bildschirm verwenden')}</label>

{#if wall.on}
  <label class="check"><input type="checkbox" checked={wall.awake} onchange={flag('awake')} disabled={!canWake} /> {t('Bildschirm anlassen')}</label>
  <p class="help indent">
    {#if !canWake}{t('Dieser Browser kann das hier nicht – es geht nur über https oder localhost. Eine Kiosk-App wie Fully Kiosk Browser hält den Bildschirm auch ohne an.')}
    {:else if wall.awake && !wallState.awake}{t('Das Gerät lässt es gerade nicht zu, zum Beispiel weil der Energiesparmodus an ist.')}
    {:else}{t('Verhindert, dass sich das Gerät von selbst ausschaltet, solange Heimdeck zu sehen ist.')}{/if}
  </p>
  <label class="check"><input type="checkbox" checked={wall.shift} onchange={flag('shift')} /> {t('Vor Einbrennen schützen')}</label>
  <p class="help indent">{t('Verschiebt die Seite alle paar Minuten um ein bis zwei Pixel.')}</p>

  <h3>{t('Nachtmodus')}</h3>
  <label class="check"><input type="checkbox" checked={wall.night} onchange={flag('night')} /> {t('Nachts nur eine gedimmte Uhr zeigen')}</label>
  {#if wall.night}
    <div class="times">
      <label class="field"><span>{t('Von')}</span><input type="time" value={wall.nightFrom} onchange={(e) => setWall('nightFrom', e.currentTarget.value)} /></label>
      <label class="field"><span>{t('Bis')}</span><input type="time" value={wall.nightTo} onchange={(e) => setWall('nightTo', e.currentTarget.value)} /></label>
    </div>
    {#if !timesOk}<p class="help warn">{t('Bitte zwei verschiedene Uhrzeiten angeben, sonst gibt es keine Nacht.')}</p>{/if}
    <p class="help">{t('Eine Berührung weckt die Seite für eine Minute.')}</p>
  {/if}

  <h3>{t('Helligkeit')}</h3>
  <label class="field"><span>{t('Tagsüber abdunkeln')}: {wall.dimDay} %</span><input type="range" min="0" max="80" step="5" value={wall.dimDay} oninput={(e) => setWall('dimDay', Number(e.currentTarget.value))} /></label>
  {#if wall.night}<label class="field"><span>{t('Nachts abdunkeln, wenn die Seite geweckt ist')}: {wall.dimNight} %</span><input type="range" min="0" max="85" step="5" value={wall.dimNight} oninput={(e) => setWall('dimNight', Number(e.currentTarget.value))} /></label>{/if}
  <p class="help">{t('Heimdeck legt dafür einen Schatten über die Seite. Die Helligkeit des Geräts selbst kann eine Webseite nicht ändern.')}</p>

  <h3>{t('Bildschirmschoner')}</h3>
  <label class="field"><span>{t('Starten')}</span>
    <select value={wall.saver} onchange={(e) => setWall('saver', Number(e.currentTarget.value))}>
      <option value={0}>{t('nie')}</option>
      {#each [1, 2, 5, 10, 20, 30, 60] as m (m)}<option value={m}>{m === 1 ? t('nach 1 Minute ohne Berührung') : t('nach {n} Minuten ohne Berührung', { n: m })}</option>{/each}
    </select>
  </label>
  <label class="check"><input type="checkbox" checked={wall.photos} onchange={flag('photos')} /> {t('Hintergrundbilder im Wechsel zeigen')}</label>
  <p class="help indent">{t('Mit Uhr und Wetter. Die Bilder kommen vom Foto-Rahmen auf der Seite, sonst vom Hintergrund des Dashboards. Die erste Berührung weckt nur und löst nichts aus.')}</p>
  <div class="try">
    <button type="button" class="small" onclick={() => (wallState.preview = 'saver')}>{t('Bildschirmschoner ansehen')}</button>
    <button type="button" class="small" onclick={() => (wallState.preview = 'night')}>{t('Nachtansicht ansehen')}</button>
  </div>
{/if}

<style>
  .times { display: flex; gap: 12px; flex-wrap: wrap; }
  .try { display: flex; gap: 8px; flex-wrap: wrap; margin-top: 10px; }
  h3 { margin-top: 20px; }
  h3:first-child { margin-top: 0; }
  .warn { color: var(--warn-text, var(--warn)); }
</style>
