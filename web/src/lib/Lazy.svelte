<script module>
  // Parts of the page that are only needed now and then (settings, editors, the
  // AI chat …) are files of their own, so the dashboard itself is there sooner.
  // Once it stands they are fetched in the background: opening one is instant.
  export const parts = {
    TileEditor: () => import('./TileEditor.svelte'),
    Discover: () => import('./Discover.svelte'),
    Settings: () => import('./Settings.svelte'),
    Welcome: () => import('./Welcome.svelte'),
    Tour: () => import('./Tour.svelte'),
    GroupEditor: () => import('./GroupEditor.svelte'),
    AiChat: () => import('./AiChat.svelte'),
    SeasonFx: () => import('./SeasonFx.svelte'),
    DisplayMode: () => import('./DisplayMode.svelte'),
    BlockEditor: () => import('./BlockEditor.svelte'),
    LayoutDialog: () => import('./LayoutDialog.svelte'),
    WallMode: () => import('./WallMode.svelte'),
  };

  let fetched = false;
  export function fetchAhead() {
    if (fetched) return;
    fetched = true;
    const later = window.requestIdleCallback || ((fn) => setTimeout(fn, 1500));
    later(async () => {
      for (const name of ['Settings', 'TileEditor', 'AiChat', 'GroupEditor', 'BlockEditor', 'LayoutDialog', 'Discover']) {
        await parts[name]().catch(() => {});
      }
    });
  }
</script>

<script>
  import { untrack } from 'svelte';
  import { confirmDialog } from './dialog.svelte.js';
  import { t } from './i18n.svelte.js';

  let { part, ...props } = $props();
  let Part = $state.raw(null);

  let gone = false;
  $effect(() => () => (gone = true));
  untrack(() => parts[part]())
    .then((m) => (Part = m.default))
    .catch(async () => {
      if (gone) return;
      // Usually an update: the tab still knows the files of the version before.
      const reload = await confirmDialog(t('Dieser Teil ließ sich nicht laden. Meist wurde Heimdeck gerade aktualisiert – dann hilft es, die Seite neu zu laden.'), {
        title: t('Seite neu laden?'),
        confirmLabel: t('Neu laden'),
      });
      if (reload) location.reload();
      else props.onClose?.();
    });
</script>

{#if Part}<Part {...props} />{/if}
