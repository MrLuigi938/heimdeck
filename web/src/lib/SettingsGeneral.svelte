<script>
  import { put } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t, i18n, setLang } from './i18n.svelte.js';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import SetSwitch from './SetSwitch.svelte';

  let { ctx } = $props();
  // svelte-ignore state_referenced_locally
  const { s, setFlag, saveField, onSaved } = ctx;

  // The language switches right away and is saved on its own.
  async function changeLanguage(e) {
    const lang = e.target.value;
    setLang(lang);
    try {
      await put('/settings', { language: lang });
      onSaved({ keepOpen: true });
    } catch (err) {
      toast(err.message, 'bad');
    }
  }
</script>

<SetGroup>
  <SetRow field label={t('Sprache')}>
    <select value={i18n.lang} onchange={changeLanguage}>
      <option value="de">Deutsch</option>
      <option value="en">English</option>
    </select>
  </SetRow>
  <SetRow field label={t('Titel')} help={t('Steht oben auf der Seite und im Browser-Tab.')}>
    <input bind:value={s.title} onchange={saveField('title')} />
  </SetRow>
  <SetSwitch label={t('Links in neuem Tab öffnen')} checked={s.openInNewTab !== 'false'} onChange={setFlag('openInNewTab')} />
</SetGroup>

<SetGroup title={t('Auf der Seite zeigen')}>
  <SetSwitch label={t('Begrüßung, Datum und Uhrzeit')} checked={s.showGreeting !== 'false'} onChange={setFlag('showGreeting')} />
  <SetSwitch label={t('Verfügbarkeit der Dienste')} help={t('Die Übersicht am Ende der Seite.')} checked={s.showUptime !== 'false'} onChange={setFlag('showUptime')} />
  <SetSwitch label={t('Sprungleiste')} help={t('Zeigt die Gruppen unter der Suche, ab drei Gruppen, nicht auf dem Handy. Auf einer frei angeordneten Seite ist sie ein eigener Block und bleibt mit diesem Schalter beim Scrollen oben stehen.')}
    checked={s.jumpBar === 'true'} onChange={setFlag('jumpBar')} />
  <SetSwitch label={t('Sprungknopf auf dem Handy')} help={t('Erscheint unten rechts beim Herunterscrollen und öffnet die Liste der Gruppen.')} checked={s.jumpButton !== 'false'} onChange={setFlag('jumpButton')} />
</SetGroup>
