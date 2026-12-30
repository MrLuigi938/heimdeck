<script>
  // How a value is compared, and with what: numbers or words.
  import { t } from './i18n.svelte.js';

  // change: "changes" is offered, too (only a trigger can notice that).
  let { op = $bindable(), value = $bindable(), change = false, placeholder = '90 %' } = $props();
</script>

<select bind:value={op} class="wf-op" aria-label={t('Vergleich')}>
  <option value=">">{t('über')}</option>
  <option value="<">{t('unter')}</option>
  <option value="=">{t('ist')}</option>
  <option value="!=">{t('ist nicht')}</option>
  <option value="has">{t('enthält')}</option>
  {#if change}<option value="change">{t('ändert sich')}</option>{/if}
</select>
{#if op !== 'change'}<input bind:value class:wf-num={op === '>' || op === '<'} class:word={op !== '>' && op !== '<'} maxlength="200" placeholder={op === '>' || op === '<' ? placeholder : t('z. B. offen')} aria-label={op === '>' || op === '<' ? t('Grenze') : t('Text zum Vergleichen')} />{/if}

<style>
  .word { flex: 1 1 110px; width: auto; min-width: 0; }
</style>
