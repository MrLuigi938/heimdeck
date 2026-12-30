<script>
  import SymText from './SymText.svelte';
  // One setting: name and explanation on the left, the control on the right.
  // stack: the control gets the full width below (lists, long addresses).
  // field: the row holds one input or select, so the name is its label.
  let { label = '', help = '', stack = false, field = false, indent = false, children, below = null } = $props();
</script>

<svelte:element this={field ? 'label' : 'div'} class="set-row" class:stack class:indent data-set={label}>
  {#if label || help}
    <span class="set-text">
      {#if label}<span class="set-label">{label}</span>{/if}
      {#if help}<span class="set-help"><SymText text={help} /></span>{/if}
    </span>
  {/if}
  <span class="set-ctl">{@render children()}</span>
  {#if below}<span class="set-below">{@render below()}</span>{/if}
</svelte:element>
