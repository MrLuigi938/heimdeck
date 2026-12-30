<script>
  import { symbolOf } from './symbols.js';
  import Sym from './Sym.svelte';
  // The symbol of a dashboard: one of the set, or a character of one's own.
  let { icon = '' } = $props();
  let n = $derived(symbolOf(icon) || (icon ? '' : 'kacheln'));
</script>

{#if n}<Sym {n} />{:else}<span class="own" aria-hidden="true">{icon}</span>{/if}

<style>
  .own { display: inline-block; width: 1.25em; text-align: center; line-height: 1; flex: none; }
</style>
