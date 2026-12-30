<script>
  import { t } from './i18n.svelte.js';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import SetSwitch from './SetSwitch.svelte';
  import { wall, wallState, setWall } from './wall.svelte.js';

  // "This device": what a tablet on the wall does. Kept in this browser.
  const flag = (name) => (e) => setWall(name, e.currentTarget.checked);
  const canWake = typeof navigator !== 'undefined' && !!navigator.wakeLock;
  let timesOk = $derived(!!wall.nightFrom && !!wall.nightTo && wall.nightFrom !== wall.nightTo);
  let awakeHelp = $derived(!canWake
    ? t('Dieser Browser kann das hier nicht – es geht nur über https oder localhost. Eine Kiosk-App wie Fully Kiosk Browser hält den Bildschirm auch ohne an.')
    : wall.awake && !wallState.awake
      ? t('Das Gerät lässt es gerade nicht zu, zum Beispiel weil der Energiesparmodus an ist.')
      : t('Verhindert, dass sich das Gerät von selbst ausschaltet, solange Heimdeck zu sehen ist.'));
</script>

<SetGroup title={t('Wand-Bildschirm')} note={t('Für ein Tablet an der Wand oder einen Bildschirm, der immer läuft. Die Einstellungen hier gelten nur für diesen Browser, nicht für deine anderen Geräte.')}>
  <SetSwitch label={t('Als Wand-Bildschirm verwenden')} checked={wall.on} onChange={flag('on')} />
  {#if wall.on}
    <SetSwitch label={t('Bildschirm anlassen')} help={awakeHelp} checked={wall.awake} onChange={flag('awake')} disabled={!canWake} />
    <SetSwitch label={t('Vor Einbrennen schützen')} help={t('Verschiebt die Seite alle paar Minuten um ein bis zwei Pixel.')} checked={wall.shift} onChange={flag('shift')} />
  {/if}
</SetGroup>

{#if wall.on}
  <SetGroup title={t('Nachtmodus')}>
    <SetSwitch label={t('Nachts nur eine gedimmte Uhr zeigen')} help={t('Eine Berührung weckt die Seite für eine Minute.')} checked={wall.night} onChange={flag('night')} />
    {#if wall.night}
      <SetRow label={t('Zeit')} help={timesOk ? '' : t('Bitte zwei verschiedene Uhrzeiten angeben, sonst gibt es keine Nacht.')}>
        <input class="time" type="time" value={wall.nightFrom} onchange={(e) => setWall('nightFrom', e.currentTarget.value)} aria-label={t('Von')} />
        <span class="muted">{t('bis')}</span>
        <input class="time" type="time" value={wall.nightTo} onchange={(e) => setWall('nightTo', e.currentTarget.value)} aria-label={t('Bis')} />
      </SetRow>
    {/if}
  </SetGroup>

  <SetGroup title={t('Helligkeit')} note={t('Heimdeck legt dafür einen Schatten über die Seite. Die Helligkeit des Geräts selbst kann eine Webseite nicht ändern.')}>
    <SetRow field label={t('Tagsüber abdunkeln')}><input type="range" min="0" max="80" step="5" value={wall.dimDay} oninput={(e) => setWall('dimDay', Number(e.currentTarget.value))} /><span class="pct">{wall.dimDay} %</span></SetRow>
    {#if wall.night}<SetRow field label={t('Nachts abdunkeln, wenn die Seite geweckt ist')}><input type="range" min="0" max="85" step="5" value={wall.dimNight} oninput={(e) => setWall('dimNight', Number(e.currentTarget.value))} /><span class="pct">{wall.dimNight} %</span></SetRow>{/if}
  </SetGroup>

  <SetGroup title={t('Bildschirmschoner')}>
    <SetRow field label={t('Starten')}>
      <select value={wall.saver} onchange={(e) => setWall('saver', Number(e.currentTarget.value))}>
        <option value={0}>{t('nie')}</option>
        {#each [1, 2, 5, 10, 20, 30, 60] as m (m)}<option value={m}>{m === 1 ? t('nach 1 Minute ohne Berührung') : t('nach {n} Minuten ohne Berührung', { n: m })}</option>{/each}
      </select>
    </SetRow>
    <SetSwitch label={t('Hintergrundbilder im Wechsel zeigen')} help={t('Mit Uhr und Wetter. Die Bilder kommen vom Foto-Rahmen auf der Seite, sonst vom Hintergrund des Dashboards. Die erste Berührung weckt nur und löst nichts aus.')} checked={wall.photos} onChange={flag('photos')} />
    <SetRow label={t('Ansehen')}>
      <button type="button" onclick={() => (wallState.preview = 'saver')}>{t('Bildschirmschoner')}</button>
      <button type="button" onclick={() => (wallState.preview = 'night')}>{t('Nachtansicht')}</button>
    </SetRow>
  </SetGroup>
{/if}

<style>
  .time { width: 112px; }
  .pct { min-width: 44px; text-align: right; font-size: 13px; color: var(--muted); font-variant-numeric: tabular-nums; }
</style>
