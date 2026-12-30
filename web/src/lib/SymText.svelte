<script>
  import { splitSymbols } from './symbols.js';
  import Sym from './Sym.svelte';
  // A text of the server whose old picture characters are drawn as symbols.
  let { text = '' } = $props();
  let parts = $derived(splitSymbols(text));
</script>

{#each parts as p, i (i)}{#if p.sym}<Sym n={p.sym} />{:else}{p.text}{/if}{/each}
