<script>
  import { put } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import { ACTIONS, keymap, usableKey, keyLabel, isModifier } from './shortcuts.js';
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import SetSwitch from './SetSwitch.svelte';

  let { ctx, settings } = $props();
  // svelte-ignore state_referenced_locally
  const { flash, onSaved } = ctx;

  // A click on a key waits for the next key press. Saved right away.
  // svelte-ignore state_referenced_locally
  let keys = $state(keymap(settings));
  // svelte-ignore state_referenced_locally
  let on = $state(settings.shortcutsOff !== 'true');
  let recording = $state('');
  async function save() {
    try {
      await put('/settings', { shortcuts: JSON.stringify($state.snapshot(keys)), shortcutsOff: String(!on) });
      flash();
      onSaved({ keepOpen: true });
    } catch (err) {
      toast(err.message, 'bad');
    }
  }
  function record(e) {
    if (!recording) return;
    e.preventDefault();
    e.stopPropagation();
    if (isModifier(e.key)) return;
    const id = recording;
    recording = '';
    if (e.key === 'Escape') return;
    if (e.key === 'Backspace' || e.key === 'Delete') {
      keys[id] = '';
    } else if (!usableKey(e.key)) {
      toast(t('Diese Taste geht nicht – bitte eine Buchstaben-, Zeichen- oder Satzzeichen-Taste wählen (Ziffern 1–9 wechseln das Dashboard).'), 'bad');
      return;
    } else {
      const other = ACTIONS.find((a) => a.id !== id && keys[a.id] === e.key);
      if (other) {
        keys[other.id] = ''; // a key does one thing; the other action loses it
        toast(t('„{key}“ war für „{action}“ belegt – dort ist es jetzt leer.', { key: keyLabel(e.key), action: t(other.label) }));
      }
      keys[id] = e.key;
    }
    save();
  }
  // One shortcut back to its default; another action using that key gives it up.
  function reset(a) {
    const other = ACTIONS.find((o) => o.id !== a.id && keys[o.id] === a.key);
    if (other) keys[other.id] = '';
    keys[a.id] = a.key;
    save();
  }
  function resetAll() {
    keys = keymap({});
    save();
  }
  let changed = $derived(ACTIONS.some((a) => keys[a.id] !== a.key));
</script>

<!-- Capture phase: a key being recorded never reaches the dialog's own Esc handling. -->
<svelte:window onkeydowncapture={record} />

<SetGroup>
  <SetSwitch label={t('Tastenkürzel verwenden')} help={t('Die Ziffern 1–9 öffnen immer das Dashboard mit dieser Nummer.')} checked={on} onChange={(e) => { on = e.target.checked; save(); }} />
</SetGroup>
{#if on}
  <SetGroup title={t('Belegung')} note={t('Auf eine Taste klicken und die neue drücken. Entf löscht ein Kürzel, Esc bricht ab.')}>
    {#each ACTIONS as a (a.id)}
      <SetRow label={t(a.label)}>
        {#if keys[a.id] !== a.key}
          <button class="ghost icon" onclick={() => reset(a)} title={t('Zurücksetzen auf {key}', { key: keyLabel(a.key) })} aria-label={t('Zurücksetzen auf {key}', { key: keyLabel(a.key) })}><Sym n="zurueck" size={16} /></button>
        {/if}
        <button class="key" class:primary={recording === a.id} onclick={() => (recording = recording === a.id ? '' : a.id)}>{recording === a.id ? t('Taste drücken …') : keyLabel(keys[a.id])}</button>
      </SetRow>
    {/each}
    {#if changed}<SetRow label={t('Alle Kürzel')}><button onclick={resetAll}>{t('Standard wiederherstellen')}</button></SetRow>{/if}
  </SetGroup>
{/if}

<style>
  .key { min-width: 72px; font-family: ui-monospace, monospace; font-weight: 600; }
</style>
