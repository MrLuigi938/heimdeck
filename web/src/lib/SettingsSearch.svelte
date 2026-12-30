<script>
  import { t } from './i18n.svelte.js';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import SetSwitch from './SetSwitch.svelte';

  let { ctx } = $props();
  // svelte-ignore state_referenced_locally
  const { s, saveSetting, setFlag } = ctx;

  // A custom search engine is only saved together with its address: picking
  // "Custom …" first shows the field, leaving the filled field saves both.
  function pickEngine() {
    if (s.searchEngine !== 'custom' || (s.searchUrl || '').trim()) saveSetting({ searchEngine: s.searchEngine, searchUrl: s.searchUrl || '' });
  }
  function saveCustomEngine() {
    if ((s.searchUrl || '').trim()) saveSetting({ searchEngine: 'custom', searchUrl: s.searchUrl.trim() });
  }
</script>

<SetGroup title={t('Ergebnisse')}>
  <SetRow field label={t('Darstellung')}>
    <select value={s.searchView || 'window'} onchange={(e) => saveSetting({ searchView: e.target.value })}>
      <option value="window">{t('Suchfenster mit Filtern und Vorschau')}</option>
      <option value="columns">{t('Spalten, eine pro Dienst')}</option>
      <option value="list">{t('Liste unter dem Suchfeld')}</option>
    </select>
  </SetRow>
  {#if (s.searchView || 'window') === 'window'}
    <!-- Stored as "searchJump" (jump up = true); the switch shows the default, opening in place, as on. -->
    <SetSwitch label={t('Suchfenster dort öffnen, wo du gerade bist')} help={t('Gilt für das Tastenkürzel. Aus: Es springt nach oben zum Suchfeld.')} checked={s.searchJump !== 'true'} onChange={(e) => saveSetting({ searchJump: String(!e.target.checked) })} />
  {/if}
  <SetSwitch label={t('Cursor beim Laden in die Suche setzen')} help={t('Dann kannst du sofort lostippen, auch in einem neuen Tab mit dem Heimdeck-Plugin. Nur am Computer.')} checked={s.searchFocus === 'true'} onChange={setFlag('searchFocus')} />
  <SetSwitch label={t('Letzte Suchen merken')} help={t('Nur in diesem Browser. Ausschalten löscht auch, was schon gemerkt ist.')} checked={s.searchHistory !== 'false'} onChange={setFlag('searchHistory')} />
</SetGroup>

<SetGroup title={t('Websuche')} note={t('Findet die Suche nichts in deinen Kacheln und Diensten, öffnet Enter diese Suchmaschine.')}>
  <SetRow field label={t('Suchmaschine')}>
    <select bind:value={s.searchEngine} onchange={pickEngine}>
      <option value="duckduckgo">DuckDuckGo</option>
      <option value="brave">Brave Search</option>
      <option value="startpage">Startpage</option>
      <option value="google">Google</option>
      <option value="bing">Bing</option>
      <option value="ecosia">Ecosia</option>
      <option value="qwant">Qwant</option>
      <option value="kagi">Kagi</option>
      <option value="custom">{t('Benutzerdefiniert …')}</option>
    </select>
  </SetRow>
  {#if s.searchEngine === 'custom'}
    <SetRow field stack label={t('Adresse der Suchmaschine')} help={t('{q} wird durch den Suchbegriff ersetzt, z. B. für deine eigene SearXNG-Instanz.')}>
      <!-- svelte-ignore a11y_autofocus -->
      <input bind:value={s.searchUrl} onchange={saveCustomEngine} placeholder="https://searx.example.com/search?q={'{q}'}" inputmode="url" autofocus={!s.searchUrl} />
    </SetRow>
  {/if}
</SetGroup>
