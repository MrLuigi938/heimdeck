<script>
  // Other programs: keys for the API under /api/v1, and ready examples with
  // this Heimdeck's own address.
  import Sym from './Sym.svelte';
  import SetGroup from './SetGroup.svelte';
  import { get, post, del } from './api.js';
  import { toast } from './toast.svelte.js';
  import { t, i18n } from './i18n.svelte.js';
  import { confirmDialog } from './dialog.svelte.js';

  let { active = false, canRun = true } = $props();

  const SCOPES = [
    { id: 'read', label: 'Lesen', help: 'Kacheln, Werte, Merker und die Liste der Workflows' },
    { id: 'run', label: 'Workflows und Merker', help: 'Workflows starten und Merker setzen' },
    { id: 'notify', label: 'Nachrichten schicken', help: 'Nachrichten über deine Kanäle schicken' },
  ];
  let keys = $state(null);
  let workflows = $state([]);
  let name = $state('');
  let scopes = $state(['read']);
  let fresh = $state(null); // { key, name } – shown once
  let busy = $state(false);
  let example = $state('ha');

  let loaded = false;
  $effect(() => {
    if (!active || loaded) return;
    loaded = true;
    get('/keys').then((x) => (keys = x)).catch((e) => toast(e.message, 'bad'));
    if (canRun) get('/rules').then((r) => (workflows = r.rules.filter((x) => x.triggers.some((y) => y.kind === 'call' || y.kind === 'manual')))).catch(() => {});
  });

  async function create() {
    busy = true;
    try {
      const r = await post('/keys', { name, scopes });
      fresh = { key: r.key, name: r.entry.name };
      keys = [...(keys || []), r.entry];
      name = '';
    } catch (e) {
      toast(e.message, 'bad');
    }
    busy = false;
  }
  async function remove(k) {
    if (!(await confirmDialog(t('Das Programm, das ihn benutzt, kommt danach nicht mehr an Heimdeck heran.'), { title: t('Schlüssel „{name}“ löschen?', { name: k.name }), confirmLabel: t('Löschen'), danger: true }))) return;
    try {
      await del('/keys/' + k.id);
      keys = keys.filter((x) => x.id !== k.id);
    } catch (e) {
      toast(e.message, 'bad');
    }
  }
  async function copy(text) {
    try {
      await navigator.clipboard.writeText(text);
      toast(t('Kopiert'));
    } catch {
      toast(t('Kopieren geht hier nicht – bitte den Text markieren'), 'bad'); // only over HTTPS
    }
  }
  const day = (unix) => new Date(unix * 1000).toLocaleDateString(i18n.lang, { dateStyle: 'medium' });
  const scopeName = (id) => t(SCOPES.find((x) => x.id === id)?.label || id);

  const base = location.origin + '/api/v1';
  let wf = $derived(workflows[0]?.id || 'ID');
  // The key itself never goes into an example: it is shown once, above.
  let examples = $derived([
    { id: 'ha', name: 'Home Assistant', text: `# configuration.yaml
rest_command:
  heimdeck_workflow:
    url: "${base}/workflows/${wf}/run"
    method: POST
    headers:
      Authorization: "Bearer ${t('DEIN_SCHLÜSSEL')}"
    content_type: "application/json"
    payload: '{"text": "{{ text }}"}'

rest:
  - resource: "${base}/tiles"
    headers:
      Authorization: "Bearer ${t('DEIN_SCHLÜSSEL')}"
    scan_interval: 60
    sensor:
      - name: "${t('Dienste offline')}"
        value_template: "{{ value_json.tiles | selectattr('online', 'defined') | rejectattr('online') | list | count }}"` },
    { id: 'curl', name: 'curl', text: `curl -X POST "${base}/workflows/${wf}/run" \\
  -H "Authorization: Bearer ${t('DEIN_SCHLÜSSEL')}" \\
  -d '${t('Backup fertig')}'` },
    { id: 'ps', name: 'PowerShell', text: `$h = @{ Authorization = "Bearer ${t('DEIN_SCHLÜSSEL')}" }
Invoke-RestMethod "${base}/notify" -Method Post -Headers $h -ContentType "application/json; charset=utf-8" -Body '{"title": "PC", "text": "${t('Backup fertig')}"}'` },
    { id: 'n8n', name: 'n8n · Node-RED', text: `${t('HTTP-Request-Knoten')}
POST  ${base}/workflows/${wf}/run
Header  Authorization: Bearer ${t('DEIN_SCHLÜSSEL')}
Body (JSON)  {"text": "${t('Backup fertig')}"}` },
    { id: 'prom', name: 'Prometheus · Grafana', text: `scrape_configs:
  - job_name: heimdeck
    scrape_interval: 60s
    scheme: ${location.protocol.slice(0, -1)}
    metrics_path: /api/v1/metrics
    authorization:
      credentials: "${t('DEIN_SCHLÜSSEL')}"
    static_configs:
      - targets: ["${location.host}"]` },
    { id: 'phone', name: t('Handy'), text: `${t('iPhone Kurzbefehle: „Inhalte von URL abrufen“ · Android: Tasker „HTTP Request“')}
PUT  ${base}/flags/${t('Zuhause')}
Header  Authorization: Bearer ${t('DEIN_SCHLÜSSEL')}
Body  ${t('ja')}` },
  ]);
  let shown = $derived(examples.find((x) => x.id === example));
  const ROUTES = [
    ['GET', '/tiles', 'alle Kacheln mit Zustand und Werten', 'read'],
    ['GET', '/tiles/{Name}', 'eine Kachel, auch mit ihrer Liste', 'read'],
    ['GET', '/metrics', 'alle Zahlen für Prometheus', 'read'],
    ['GET', '/flags', 'alle Merker', 'read'],
    ['PUT', '/flags/{Name}', 'einen Merker setzen, mit ?op=add zählen', 'run'],
    ['GET', '/workflows', 'die Workflows mit ihrer ID', 'read'],
    ['POST', '/workflows/{ID}/run', 'einen Workflow starten', 'run'],
    ['POST', '/notify', 'eine Nachricht schicken', 'notify'],
  ];
</script>

<p class="help">{t('Andere Programme können lesen, was dein Dashboard zeigt, deine Workflows starten und Nachrichten schicken. Jedes bekommt einen eigenen Schlüssel, den du jederzeit löschen kannst. Der andere Weg geht auch: Ein Workflow ruft mit „Eine Adresse aufrufen“ jedes Programm mit Webhook.')}</p>

<SetGroup title={t('Zugangsschlüssel')} note={t('Ein Schlüssel handelt für dein Konto und sieht, was deine Workflows sehen: keine gesperrten oder ausgeblendeten Gruppen. Knöpfe drückt er nie direkt, nur über einen Workflow.')}>
  {#if fresh}
    <div class="fresh" role="status">
      <b>{t('Der Schlüssel für „{name}“', { name: fresh.name })}</b>
      <span class="help">{t('Er wird nur jetzt angezeigt. Trag ihn gleich im anderen Programm ein.')}</span>
      <code>{fresh.key}</code>
      <div class="row"><button class="small" onclick={() => copy(fresh.key)}><Sym n="kopieren" /> {t('Kopieren')}</button><button class="small ghost" onclick={() => (fresh = null)}>{t('Fertig')}</button></div>
    </div>
  {/if}
  {#each keys || [] as k (k.id)}
    <div class="key">
      <span class="ktext"><b>{k.name}</b><small>{k.scopes.map(scopeName).join(' · ')} · {k.lastUsed ? t('zuletzt benutzt am {date}', { date: day(k.lastUsed) }) : t('noch nie benutzt')}</small></span>
      <button class="small ghost" onclick={() => remove(k)} title={t('Löschen')} aria-label={t('{name} löschen', { name: k.name })}><Sym n="tonne" /></button>
    </div>
  {/each}
  <form class="new" onsubmit={(e) => { e.preventDefault(); create(); }}>
    <input bind:value={name} maxlength="60" placeholder={t('Wofür? Z. B. Home Assistant')} aria-label={t('Name des Schlüssels')} />
    {#each SCOPES as sc (sc.id)}
      {#if sc.id !== 'run' || canRun}
        <label class="check"><input type="checkbox" value={sc.id} bind:group={scopes} /> <span>{t(sc.label)}<small>{t(sc.help)}</small></span></label>
      {/if}
    {/each}
    <div><button class="small primary" disabled={busy || !name.trim() || !scopes.length}><Sym n="schluessel" /> {t('Schlüssel erstellen')}</button></div>
  </form>
</SetGroup>

<SetGroup title={t('Beispiele')}>
  <div class="ex">
    <div class="tabs" role="group" aria-label={t('Programm')}>
      {#each examples as x (x.id)}<button class="small" class:on={example === x.id} aria-pressed={example === x.id} onclick={() => (example = x.id)}>{x.name}</button>{/each}
    </div>
    <pre>{shown.text}</pre>
    <div><button class="small" onclick={() => copy(shown.text)}><Sym n="kopieren" /> {t('Kopieren')}</button></div>
    {#if canRun && !workflows.length}<span class="help">{t('Zum Starten braucht ein Workflow den Auslöser „ein anderes Programm ruft“. Sobald es einen gibt, steht hier seine ID.')}</span>{/if}
  </div>
</SetGroup>

<SetGroup title={t('Was die Schnittstelle kann')} note={base}>
  {#each ROUTES as [method, path, text, scope] (method + path)}
    <div class="route"><code>{method} {path}</code><span>{t(text)}</span><small>{scopeName(scope)}</small></div>
  {/each}
</SetGroup>

<style>
  .help { margin: 0 0 4px; }
  .fresh, .new, .ex { display: grid; gap: 8px; padding: 12px 14px; }
  .fresh { background: color-mix(in srgb, var(--accent) 12%, transparent); }
  .fresh code { overflow-wrap: anywhere; user-select: all; font-size: 13px; }
  .row { display: flex; gap: 8px; }
  .key, .route { display: flex; gap: 10px; align-items: center; justify-content: space-between; padding: 10px 14px; border-bottom: 1px solid var(--border); }
  .route:last-child { border-bottom: 0; }
  .ktext { display: grid; min-width: 0; }
  small { color: var(--muted); font-size: 12px; }
  .check { display: flex; gap: 8px; align-items: flex-start; }
  .check span { display: grid; }
  .tabs { display: flex; flex-wrap: wrap; gap: 6px; }
  .tabs .on { background: var(--accent); color: var(--on-accent, #fff); }
  pre { margin: 0; padding: 10px 12px; overflow-x: auto; font-size: 12.5px; line-height: 1.5; border: 1px solid var(--border); border-radius: var(--r-sm); background: var(--surface-2); }
  .route code { font-size: 12.5px; flex: 0 0 210px; overflow-wrap: anywhere; }
  .route span { flex: 1; }
  @media (max-width: 640px) { .route { flex-wrap: wrap; gap: 2px 10px; } .route code { flex-basis: 100%; } }
</style>
