<script>
  import { t } from './i18n.svelte.js';
  // A few choices next to each other, one of them picked: [[value, name], …].
  let { options, value, label = '', onChange } = $props();
  function keys(e) {
    const d = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
    if (!d) return;
    e.preventDefault();
    const i = options.findIndex((o) => o[0] === value);
    const next = (i + d + options.length) % options.length;
    onChange(options[next][0]);
    e.currentTarget.children[next].focus();
  }
</script>

<!-- svelte-ignore a11y_interactive_supports_focus -->
<div class="choice" role="radiogroup" aria-label={label} onkeydown={keys}>
  {#each options as [id, name] (id)}
    <button type="button" class:on={value === id} role="radio" aria-checked={value === id} tabindex={value === id ? 0 : -1} onclick={() => onChange(id)}>{t(name)}</button>
  {/each}
</div>
