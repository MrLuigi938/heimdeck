<script>
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import WallSettings from './WallSettings.svelte';

  // What belongs to this device or browser: the wall tablet and the Chrome extension.
  async function copyOrigin() {
    try {
      await navigator.clipboard.writeText(location.origin);
      toast(t('Adresse kopiert'), 'ok');
    } catch {
      toast(location.origin);
    }
  }
</script>

<WallSettings />

<!-- The Chrome extension (extras/chrome-newtab): Heimdeck as the new tab,
     with the cursor in its search instead of the address bar. -->
<SetGroup title={t('Heimdeck als neuer Tab in Chrome')} note={t('Chrome setzt den Cursor in einem neuen Tab immer in die Adressleiste. Mit dem Heimdeck-Plugin tippst du sofort in die Suche, wenn unter „Suche“ der Cursor beim Laden eingeschaltet ist. Für Chrome und Edge.')}>
  <div class="ext" data-set={t('Heimdeck als neuer Tab in Chrome')}>
    <ol>
      <li>{t('Plugin herunterladen und den ZIP-Ordner entpacken.')}</li>
      <li>{@html t('In Chrome {page} öffnen und oben rechts den <b>Entwicklermodus</b> einschalten.', { page: '<code>chrome://extensions</code>' })}</li>
      <li>{@html t('<b>Entpackte Erweiterung laden</b> und den entpackten Ordner wählen.')}</li>
      <li>{t('Auf der Seite, die sich öffnet, diese Adresse eintragen:')} <code>{location.origin}</code></li>
    </ol>
    <div class="row wrap">
      <a class="button" href="/api/extension/chrome.zip" download><Sym n="laden" size={16} /> {t('Plugin herunterladen')}</a>
      <button onclick={copyOrigin}><Sym n="kopieren" size={16} /> {t('Adresse kopieren')}</button>
    </div>
  </div>
</SetGroup>

<style>
  .ext { padding: 14px 16px; display: grid; gap: 14px; font-size: 14px; }
  ol { margin: 0; padding-left: 20px; display: grid; gap: 6px; }
  .wrap { flex-wrap: wrap; }
</style>
