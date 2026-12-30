<script>
  import { PATHS } from './symbols.js';
  // One symbol of the set (symbols.js). As large as the text around it asks
  // for (1.25 em), or a size in px. label: only when it says something the
  // text does not.
  let { n, size = 0, label = '' } = $props();
</script>

<svg class="sym" class:solid={n === 'abspielen' || n === 'herz'} viewBox="0 0 24 24" style:--sym={size ? `${size}px` : null}
  role={label ? 'img' : undefined} aria-label={label || undefined} aria-hidden={label ? undefined : 'true'}><path d={PATHS[n] || PATHS.punkt} /></svg>

<style>
  .sym { width: var(--sym, 1.25em); height: var(--sym, 1.25em); flex: none; display: inline-block; vertical-align: -.26em; fill: none; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
  .solid { fill: currentColor; stroke-width: 1; }
</style>
