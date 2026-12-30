<script>
  // The days of the week something counts on; none chosen means every day.
  import { t } from './i18n.svelte.js';
  import { DAYS, dayName } from './workflow.js';

  let { days = $bindable() } = $props();
  function toggle(d) {
    const i = days.indexOf(d);
    if (i >= 0) days.splice(i, 1);
    else days.push(d);
  }
</script>

<div class="wf-days" role="group" aria-label={t('Wochentage')}>
  {#each DAYS as d (d)}<button type="button" class="small" class:on={days.includes(d)} aria-pressed={days.includes(d)} onclick={() => toggle(d)}>{dayName(d)}</button>{/each}
</div>
