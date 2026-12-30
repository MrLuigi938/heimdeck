<script>
  import SymText from './SymText.svelte';
  // A setting that is on or off. onChange gets the event, like a checkbox:
  // the caller can set it back when saving fails.
  let { label, help = '', checked = $bindable(false), disabled = false, indent = false, onChange } = $props();
</script>

<label class="set-row switchrow" class:indent class:off={disabled} data-set={label}>
  <span class="set-text">
    <span class="set-label">{label}</span>
    {#if help}<span class="set-help"><SymText text={help} /></span>{/if}
  </span>
  <input class="switch" type="checkbox" role="switch" bind:checked {disabled} onchange={onChange} />
</label>
