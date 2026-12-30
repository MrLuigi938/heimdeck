<script>
  import { put } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t } from './i18n.svelte.js';
  import { detectLocal } from './network.svelte.js';
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetRow from './SetRow.svelte';
  import SetSwitch from './SetSwitch.svelte';

  // For the whole Heimdeck (admins): network, Docker, updates and the log.
  let { ctx, docker, debug, debugForced } = $props();
  // svelte-ignore state_referenced_locally
  const { s, setFlag, saveField, onSaved } = ctx;
  let home = $derived(detectLocal(s.localHosts));

  // The debug mode switches right away and is saved on its own, like the language.
  async function toggleDebug(e) {
    try {
      await put('/settings', { debug: String(e.target.checked) });
      toast(e.target.checked ? t('Debug-Modus eingeschaltet') : t('Debug-Modus ausgeschaltet'));
      onSaved({ keepOpen: true });
    } catch (err) {
      e.target.checked = !e.target.checked;
      toast(err.message, 'bad');
    }
  }
</script>

<SetGroup title={t('Zuhause oder unterwegs')} note={t('Hat eine Kachel auch eine öffentliche Adresse, öffnet Heimdeck unterwegs diese. „Zuhause“ heißt: Du hast das Dashboard über eine lokale Adresse geöffnet (z. B. 192.168.…, localhost, *.local).')}>
  <SetRow label={t('Gerade erkannt')}><span class="now"><Sym n={home ? 'haus' : 'globus'} /> {home ? t('Zuhause') : t('Unterwegs')} <span class="muted">{location.hostname}</span></span></SetRow>
  <SetRow field stack label={t('Weitere Adressen, die als „zuhause“ gelten')} help={t('Mit Komma trennen. Nützlich, wenn du das Dashboard zuhause über einen eigenen Hostnamen öffnest.')}>
    <input bind:value={s.localHosts} onchange={saveField('localHosts')} placeholder={t('z. B. dashboard.home, 10.8.0.1')} />
  </SetRow>
  <SetSwitch label={t('Auch die öffentlichen Adressen prüfen')} help={t('Bei allen Kacheln. Sonst nur bei denen, bei denen du es im Kachel-Editor einschaltest.')} checked={s.monitorExternal === 'true'} onChange={setFlag('monitorExternal')} />
</SetGroup>

<SetGroup title="Docker" note={docker ? '' : t('Kein Docker-Socket eingebunden – siehe Anleitung in der docker-compose.yml')}>
  <SetSwitch label={t('Nach Container-Updates suchen')} help={t('Vergleicht alle 6 Stunden die Images deiner Container mit der Registry (Docker Hub, ghcr.io …). Es wird nichts heruntergeladen oder aktualisiert.')} checked={s.dockerUpdates === 'true'} onChange={setFlag('dockerUpdates')} disabled={!docker} />
  <SetSwitch label={t('Container starten, stoppen und neu starten')} help={t('Knöpfe auf der Docker-Kachel und in der Suche. Jeder, der das Dashboard mit der Docker-Kachel sehen und dessen Knöpfe benutzen darf, kann dann deine Container steuern.')} checked={s.dockerControl === 'true'} onChange={setFlag('dockerControl')} disabled={!docker} />
</SetGroup>

<SetGroup title={t('Wartung')}>
  <SetSwitch label={t('Auf neue Heimdeck-Versionen hinweisen')} help={t('Der Server fragt zweimal am Tag bei GitHub nach. Es wird nichts automatisch installiert.')} checked={s.updateCheck !== 'false'} onChange={setFlag('updateCheck')} />
  <SetSwitch label={t('Debug-Modus')} help={debugForced ? t('Eingeschaltet über HEIMDECK_DEBUG=true – lässt sich hier nicht ausschalten.') : t('Schreibt jede Anfrage, das Abholen der Live-Daten und die Statusprüfungen ins Protokoll. Nur zur Fehlersuche einschalten.')} checked={debug} onChange={toggleDebug} disabled={debugForced} />
  <SetRow stack label={t('Protokoll ansehen')}>
    <dl>
      <dt>Docker</dt><dd><code>docker logs heimdeck</code></dd>
      <dt>{t('Installationsskript und Proxmox')}</dt><dd><code>journalctl -u heimdeck</code></dd>
    </dl>
  </SetRow>
</SetGroup>

<style>
  .now { display: inline-flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  dl { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 4px 16px; margin: 0; font-size: 13px; }
  dt { color: var(--muted); }
  dd { margin: 0; overflow-wrap: anywhere; }
</style>
