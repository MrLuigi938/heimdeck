<script>
  import Sym from './Sym.svelte';
  import { t } from './i18n.svelte.js';
  // Shown in place of a page part that could not be loaded.
  let { message = '', onRetry } = $props();
</script>

<div class="load-error" role="alert">
  <span><Sym n="warnung" /> {t('Das ließ sich nicht laden')}: {message}</span>
  <button type="button" class="small" onclick={onRetry}>{t('Erneut versuchen')}</button>
</div>

<style>
  .load-error { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin: 10px 0; padding: 10px 12px; border: 1px solid var(--bad); border-radius: var(--radius); }
  .load-error span { flex: 1 1 220px; min-width: 0; overflow-wrap: anywhere; }
</style>
