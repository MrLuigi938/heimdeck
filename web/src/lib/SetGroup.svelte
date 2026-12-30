<script>
  import SymText from './SymText.svelte';
  // A titled block of settings. The rows inside (SetRow, SetSwitch) are
  // separated by lines; anything else gets the same padding.
  let { title = '', note = '', children, action = null } = $props();
</script>

<div class="set-group">
  {#if title || action}
    <div class="set-head"><h4>{title}</h4>{#if action}{@render action()}{/if}</div>
  {/if}
  {#if note}<p class="set-note"><SymText text={note} /></p>{/if}
  <div class="set-box">{@render children()}</div>
</div>
