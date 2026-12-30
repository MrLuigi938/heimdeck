<script>
  import SymText from './SymText.svelte';
  import Sym from './Sym.svelte';
  import { post, put, del } from './api.js';
  import { toast } from './toast.svelte.js';
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';

  // Tools by Heimdeck's own developer, pointed out in the service picker.
  const OWN = {
    tubesy: { repo: 'https://github.com/MrLuigi938/tubesy', note: 'Vom Heimdeck-Entwickler: Videos herunterladen – auch direkt aus der Suche, einfach den Link einfügen.' },
    hivornet: { repo: 'https://github.com/MrLuigi938/hivornet', note: 'Vom Heimdeck-Entwickler: ein Honeypot, der Angreifer anlockt und zeigt, wer es versucht – Angriffe, Logins und Herkunft direkt auf dem Dashboard, IPs in der Suche.' },
  };
  import Widget from './Widget.svelte';
  import { APPS, ANDROID_APPS, androidApp, packageOf, shortcutLink } from './apps.js';
  import { platform } from './network.svelte.js';
  import { uploadImage } from './upload.js';
  import { t } from './i18n.svelte.js';
  import { onMount, tick } from 'svelte';
  import { confirmDialog } from './dialog.svelte.js';

  let { tile, groups, integrations, onClose, onSaved } = $props();

  // A fresh copy so cancelling leaves the dashboard untouched.
  // svelte-ignore state_referenced_locally
  let form = $state({
    id: 0, groupId: groups[0]?.id, name: '', url: '', externalUrl: '', apiUrl: '', icon: '', description: '',
    integration: '', config: {}, insecure: false, showWidget: true, monitor: true, monitorExternal: false, secretsSet: [], hide: [], appAndroid: '', appIos: '',
    ...structuredClone($state.snapshot(tile)),
  });
  form.config ??= {};
  form.hide ??= [];
  // The Android field shows only the package name; the server turns it into the link.
  form.appAndroid = packageOf(form.appAndroid);
  let secrets = $state({});
  let step = $state(form.integration || form.id ? 'form' : 'pick');
  let filter = $state('');
  let advanced = $state(!!(form.apiUrl || form.insecure || form.appAndroid || form.appIos));
  let testing = $state(false);
  let test = $state(null);
  let saving = $state(false);

  // Changes are not thrown away without asking (picking a kind of tile is none).
  const snapshot = () => JSON.stringify([$state.snapshot(form), $state.snapshot(secrets)]);
  // Taken once the form is drawn: its select boxes fill in their first choice.
  let asOpened = '';
  const opened = () => tick().then(() => (asOpened = snapshot()));
  onMount(opened);
  async function close() {
    if (snapshot() === asOpened || (await confirmDialog(t('Die Kachel ist noch nicht gespeichert.'), { title: t('Änderungen verwerfen?'), confirmLabel: t('Verwerfen'), danger: true }))) onClose();
  }

  let def = $derived(integrations.find((d) => d.id === (form.integration || 'link')));
  let app = $derived(APPS[form.integration]);

  // Own icon: uploaded, scaled down in the browser, then used by its address.
  let iconFile = $state();
  let iconUploading = $state(false);
  async function uploadIcon(e) {
    const file = e.currentTarget.files?.[0];
    e.currentTarget.value = '';
    if (!file) return;
    iconUploading = true;
    try {
      form.icon = (await uploadImage(file, 'icon')).url;
    } catch (err) {
      toast(err.message, 'bad');
    } finally {
      iconUploading = false;
    }
  }

  // Tries the Android app link right away on the phone: the page goes to the
  // background when the app opens; if not, Chrome comes back to this page
  // (the fallback only changes the #), so the result can be shown here.
  let appTest = $state('');
  function testApp() {
    const back = '#app-test-failed';
    let link = androidApp(form.appAndroid);
    if (/^intent:/i.test(link) && /;end$/.test(link) && !link.includes('S.browser_fallback_url=')) {
      link = link.replace(/;end$/, `;S.browser_fallback_url=${encodeURIComponent(location.href.split('#')[0] + back)};end`);
    }
    let opened = false;
    const hidden = () => { if (document.hidden) opened = true; };
    document.addEventListener('visibilitychange', hidden);
    appTest = 'trying';
    location.href = link;
    setTimeout(() => {
      document.removeEventListener('visibilitychange', hidden);
      if (location.hash === back) history.replaceState(null, '', location.pathname + location.search);
      appTest = opened ? 'ok' : 'failed';
    }, 2500);
  }
  let general = $derived(t('Allgemein'));
  let categories = $derived.by(() => {
    const f = filter.trim().toLowerCase();
    const list = integrations.filter((d) => !f || d.name.toLowerCase().includes(f) || d.category.toLowerCase().includes(f));
    const out = {};
    for (const d of list) (out[d.category] ??= []).push(d);
    return Object.entries(out).sort(([a], [b]) => (a === general ? -1 : b === general ? 1 : a.localeCompare(b)));
  });

  function pick(d) {
    form.integration = d.id;
    if (!form.name || integrations.some((x) => x.name.split(' /')[0] === form.name)) form.name = d.id === 'link' ? '' : d.name.split(' /')[0];
    if (!form.icon || integrations.some((x) => x.icon === form.icon)) form.icon = d.icon;
    test = null;
    step = 'form';
    if (!form.url && !Object.keys(secrets).length) opened();
  }

  function payload() {
    return { ...$state.snapshot(form), secrets: $state.snapshot(secrets) };
  }

  async function runTest() {
    testing = true;
    test = null;
    try {
      test = await post('/tiles/test', payload());
    } catch (e) {
      test = { ok: false, error: e.message };
    }
    testing = false;
  }

  // "Live data on the tile": the values and sections the service delivers,
  // asked for once when the section is opened. Unticked ones go to form.hide.
  let parts = $state(null);
  let partsError = $state('');
  let partsLoading = $state(false);
  async function loadParts() {
    partsLoading = true;
    partsError = '';
    try {
      parts = (await post('/tiles/parts', payload())).parts;
    } catch (e) {
      parts = null;
      partsError = e.message;
    }
    partsLoading = false;
  }
  function togglePart(key, show) {
    form.hide = show ? form.hide.filter((k) => k !== key) : [...form.hide, key];
  }
  // Values whose history Heimdeck records are marked in the same list ("~rec:<value>").
  const REC = '~rec:';
  let hidden = $derived(form.hide.filter((k) => !k.startsWith(REC)));
  const recording = (key) => form.hide.includes(REC + key);
  const toggleRec = (key) => (form.hide = recording(key) ? form.hide.filter((k) => k !== REC + key) : [...form.hide, REC + key]);
  // Hidden parts the service does not deliver right now (e.g. an empty list) stay listed.
  let hiddenElsewhere = $derived(parts ? hidden.filter((k) => !parts.some((p) => p.key === k)) : []);
  let displayFields = $derived((def?.fields || []).filter((f) => f.display));
  // Display options: sections to show (checkboxes, e.g. FRITZ!Box) and
  // choices like how many entries or days (selects, e.g. RSS, calendar).
  let displaySections = $derived(displayFields.filter((f) => f.type === 'checkbox'));
  let displayChoices = $derived(displayFields.filter((f) => f.type === 'select'));
  // Empty or old values (a former checkbox stored "true") start at the default.
  $effect(() => {
    for (const f of displayChoices) {
      if (f.options?.length && !f.options.includes(form.config[f.key])) form.config[f.key] = f.options[0];
    }
  });

  // Pick list for fields like Home Assistant entities: search and tick instead of typing IDs.
  let picking = $state('');
  let pickQuery = $state('');
  let choices = $state(null);
  let pickError = $state('');
  let pickLoading = $state(false);
  let pickTimer;
  let pickSeq = 0;

  // Pick fields hold entries like "sensor.temp = Wohnzimmer, light.kueche":
  // an ID with an optional display name of the user's own.
  function entriesOf(key) {
    const out = [];
    for (const part of (form.config[key] || '').split(/[,;\n]+/)) {
      const eq = part.indexOf('=');
      if (eq >= 0) {
        const id = part.slice(0, eq).trim();
        if (id) out.push({ id, name: part.slice(eq + 1).trim() });
      } else {
        for (const id of part.split(/\s+/).filter(Boolean)) out.push({ id, name: '' });
      }
    }
    return out;
  }
  function writeEntries(key, list) {
    form.config[key] = list.map((e) => (e.name ? `${e.id} = ${e.name}` : e.id)).join(', ');
  }
  const ids = (key) => entriesOf(key).map((e) => e.id);
  // Separators would break the list, so they turn into spaces in a name.
  const setName = (key, id, name) =>
    writeEntries(key, entriesOf(key).map((e) => (e.id === id ? { id, name: name.replace(/[,;=\n]+/g, ' ').replace(/\s+/g, ' ').trim() } : e)));
  const removeEntry = (key, id) => writeEntries(key, entriesOf(key).filter((e) => e.id !== id));
  // The service's own names, seen in the pick list, as hints for the name fields.
  let knownNames = $state({});

  // Webhook tiles get a secret key for their own address right away.
  const newHookKey = () =>
    btoa(String.fromCharCode(...crypto.getRandomValues(new Uint8Array(24)))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  $effect(() => {
    for (const f of def?.fields || []) if (f.type === 'hook' && !form.config[f.key]) form.config[f.key] = newHookKey();
  });
  const hookUrl = (key) => `${location.origin}/hook/${form.config[key] || ''}`;
  async function copy(text) {
    try {
      await navigator.clipboard.writeText(text);
      toast(t('Kopiert'));
    } catch {
      toast(t('Kopieren geht hier nicht – bitte die Adresse markieren und von Hand kopieren'), 'bad');
    }
  }

  function openPicker(key) {
    if (picking === key) {
      picking = '';
      return;
    }
    picking = key;
    pickQuery = '';
    choices = null; // not the list of the field before
    loadChoices();
  }

  async function loadChoices() {
    const seq = ++pickSeq;
    pickLoading = true;
    pickError = '';
    try {
      const list = await post('/tiles/choices', { ...payload(), field: picking, query: pickQuery });
      if (seq === pickSeq) {
        choices = list;
        for (const c of list) if (c.name) knownNames[c.id] = c.name;
      }
    } catch (e) {
      if (seq === pickSeq) { choices = null; pickError = e.message; }
    }
    if (seq === pickSeq) pickLoading = false;
  }

  function searchChoices() {
    clearTimeout(pickTimer);
    pickTimer = setTimeout(loadChoices, 300);
  }

  function toggleChoice(key, id) {
    const list = entriesOf(key);
    writeEntries(key, list.some((e) => e.id === id) ? list.filter((e) => e.id !== id) : [...list, { id, name: '' }]);
  }

  let groupedChoices = $derived.by(() => {
    const out = {};
    for (const c of choices || []) (out[c.group || ''] ??= []).push(c);
    return Object.entries(out);
  });

  async function save(e) {
    e?.preventDefault();
    saving = true;
    try {
      if (form.id) await put(`/tiles/${form.id}`, payload());
      else await post('/tiles', payload());
      toast(form.id ? t('Gespeichert') : t('„{name}“ hinzugefügt', { name: form.name }));
      onSaved();
    } catch (err) {
      toast(err.message, 'bad');
    }
    saving = false;
  }

  async function remove() {
    if (!(await confirmDialog(t('„{name}“ wirklich löschen?', { name: form.name }), { danger: true }))) return;
    try {
      await del(`/tiles/${form.id}`);
      toast(t('Gelöscht'));
      onSaved();
    } catch (err) {
      toast(err.message, 'bad');
    }
  }
</script>

<Modal title={form.id ? t('{name} bearbeiten', { name: form.name }) : t('Kachel hinzufügen')} onClose={close} wide={step === 'pick'}>
  {#if step === 'pick'}
    <!-- svelte-ignore a11y_autofocus -->
    <input placeholder={t('Dienst suchen … (z. B. Radarr)')} bind:value={filter} autofocus />
    {#each categories as [cat, defs]}
      <div class="cat">{cat}</div>
      <div class="picker">
        {#each defs as d}
          {@const own = OWN[d.id]}
          <!-- The developer's own tools get a badge and a note with the project link; the card still picks the service. -->
          <div class="pick-wrap" class:own>
            <button class="pick" onclick={() => pick(d)}>
              <Icon icon={d.icon} name={d.name} size={30} />
              <span class="pick-name">{d.name}</span>
              {#if d.hasWidget}<span class="tag">{t('Live-Daten')}</span>{/if}
            </button>
            {#if own}
              <span class="own-badge" aria-hidden="true"><Sym n="funke" /> {t('Neu')}</span>
              <div class="own-note" role="note">
                <span>{t(own.note)}</span>
                <a href={own.repo} target="_blank" rel="noopener noreferrer">{t('Auf GitHub ansehen')} <Sym n="aussen" /></a>
              </div>
            {/if}
          </div>
        {/each}
      </div>
    {/each}
  {:else}
    <form id="tile-form" onsubmit={save} class="form">
      <button type="button" class="type" onclick={() => (step = 'pick')}>
        <Icon icon={def?.icon} name={def?.name} size={28} />
        <div class="grow">
          <div><b>{def?.name}</b></div>
          {#if def?.description}<div class="help">{def.description}</div>{/if}
        </div>
        <span class="muted">{t('ändern')}</span>
      </button>

      {#if def?.setup?.length}
        <details class="setup" open={!form.id}>
          <summary>{t('So richtest du {name} ein', { name: def.name })}</summary>
          <ol>{#each def.setup as step}<li>{step}</li>{/each}</ol>
        </details>
      {/if}

      <div class="grid2">
        <label class="field"><span>{t('Name')}</span><input bind:value={form.name} required /></label>
        <label class="field">
          <span>{t('Gruppe')}</span>
          <select bind:value={form.groupId}>
            {#each groups as g}<option value={g.id}>{g.name}</option>{/each}
          </select>
        </label>
      </div>

      <div class="grid2">
        <label class="field">
          <span>{t('Lokale Adresse')}{def?.noUrl ? ` (${t('optional')})` : ''}</span>
          <input bind:value={form.url} placeholder="http://192.168.1.10:7878" inputmode="url" />
          <span class="help">{t('Wird zuhause geöffnet.')}</span>
        </label>
        <label class="field">
          <span>{t('Öffentliche Adresse (optional)')}</span>
          <input bind:value={form.externalUrl} placeholder={t('https://radarr.deinedomain.de')} inputmode="url" />
          <span class="help">{t('Wird unterwegs geöffnet und ebenfalls überwacht.')}</span>
        </label>
      </div>

      {#each (def?.fields || []).filter((f) => !f.display) as f}
        {#if f.type === 'checkbox'}
          <label class="check">
            <input type="checkbox" checked={form.config[f.key] === 'true'} onchange={(e) => (form.config[f.key] = e.currentTarget.checked ? 'true' : '')} />
            {f.label}
          </label>
          {#if f.help}<span class="help check-help">{f.help}</span>{/if}
        {:else}
        <label class="field">
          <span>{f.label}{f.required ? '' : ` (${t('optional')})`}</span>
          {#if f.secret && f.type === 'textarea'}
            <textarea rows="2" bind:value={secrets[f.key]} autocomplete="off" spellcheck="false"
              placeholder={form.secretsSet?.includes(f.key) ? '•••••••• ' + t('gespeichert – leer lassen zum Beibehalten') : ''}></textarea>
          {:else if f.secret}
            <input type="password" bind:value={secrets[f.key]} autocomplete="off"
              placeholder={form.secretsSet?.includes(f.key) ? '•••••••• ' + t('gespeichert – leer lassen zum Beibehalten') : ''} />
          {:else if f.type === 'textarea'}
            <textarea rows="3" bind:value={form.config[f.key]} autocomplete="off" spellcheck="false"></textarea>
          {:else if f.type === 'select'}
            <select bind:value={form.config[f.key]}>
              {#each f.options || [] as o}<option value={o}>{t(o)}</option>{/each}
            </select>
          {:else if f.type === 'hook'}
            <div class="row">
              <input value={hookUrl(f.key)} readonly onfocus={(e) => e.currentTarget.select()} />
              <button type="button" onclick={() => copy(hookUrl(f.key))}>{t('Kopieren')}</button>
              <button type="button" onclick={() => (form.config[f.key] = newHookKey())} title={t('Die alte Adresse funktioniert danach nicht mehr')}>{t('Neu erzeugen')}</button>
            </div>
            {#if form.integration === 'datasource'}
              <span class="help">{t('POST mit JSON {"temperatur": 21.4}, als InfluxDB-Zeile (temperatur value=21.4) – oder GET mit ?temperatur=21.4. Gilt nach dem Speichern.')}</span>
              <code class="example">curl -d '&#123;"temperatur": 21.4&#125;' {hookUrl(f.key)}</code>
            {:else}
              <span class="help">{t('POST mit JSON {"title": "…", "message": "…"}, als Formular oder Text – oder GET mit ?title=…&message=…. Gilt nach dem Speichern.')}</span>
            {/if}
          {:else if f.pick}
            <div class="row">
              <input bind:value={form.config[f.key]} autocomplete="off" />
              <button type="button" class:primary={picking === f.key} onclick={() => openPicker(f.key)}
                disabled={!form.url && !form.apiUrl}>{t('Auswählen')}</button>
            </div>
          {:else}
            <input bind:value={form.config[f.key]} autocomplete="off" />
          {/if}
          {#if f.help}<span class="help">{f.help}</span>{/if}
        </label>
        {#if picking === f.key}
          <div class="chooser">
            <!-- svelte-ignore a11y_autofocus -->
            <input type="search" placeholder={t('Suchen … (Name oder ID)')} bind:value={pickQuery} oninput={searchChoices} autofocus />
            {#if pickError}
              <div class="help bad">{pickError}</div>
            {:else if choices && !choices.length && !pickLoading}
              <div class="help">{pickQuery ? t('Nichts gefunden.') : t('Gib einen Suchbegriff ein, z. B. einen Raum oder Gerätenamen.')}</div>
            {:else if choices}
              <div class="choices" class:dim={pickLoading}>
                {#each groupedChoices as [group, list]}
                  {#if group}<div class="cgroup">{group}</div>{/if}
                  {#each list as c}
                    <label class="choice">
                      <input type="checkbox" checked={ids(f.key).includes(c.id)} onchange={() => toggleChoice(f.key, c.id)} />
                      <span class="cname">
                        <span>{c.name || c.id}</span>
                        {#if c.name}<span class="cid">{c.id}</span>{/if}
                      </span>
                      {#if c.value}<span class="cval">{c.value}</span>{/if}
                    </label>
                  {/each}
                {/each}
              </div>
            {:else}
              <div class="help">{t('Lade …')}</div>
            {/if}
          </div>
        {/if}
        {#if f.pick && entriesOf(f.key).length}
          <div class="entries">
            <span class="help">{t('Anzeigenamen auf der Kachel – leer lassen für den Namen aus {name}', { name: def.name })}</span>
            {#each entriesOf(f.key) as e (e.id)}
              <div class="entry">
                <input value={e.name} placeholder={knownNames[e.id] || t('Anzeigename (optional)')} aria-label={t('Anzeigename für {id}', { id: e.id })}
                  onchange={(ev) => setName(f.key, e.id, ev.currentTarget.value)} />
                <span class="eid" title={e.id}>{e.id}</span>
                <button type="button" class="ghost small" onclick={() => removeEntry(f.key, e.id)} aria-label={t('Entfernen')} title={t('Entfernen')}><Sym n="kreuz" /></button>
              </div>
            {/each}
          </div>
        {/if}
        {/if}
      {/each}

      {#if def?.hasWidget}
        <label class="check"><input type="checkbox" bind:checked={form.showWidget} /> {t('Live-Daten auf der Kachel anzeigen')}</label>
        {#if form.showWidget}
          <details class="setup parts" ontoggle={(e) => e.currentTarget.open && !parts && !partsLoading && loadParts()}>
            <summary>
              {t('Live-Daten auswählen')}
              {#if hidden.length}<span class="muted">· {t('{n} ausgeblendet', { n: hidden.length })}</span>{/if}
              {#if hidden.length !== form.hide.length}<span class="muted">· <Sym n="verlauf" /> {form.hide.length - hidden.length}</span>{/if}
            </summary>
            {#if displayChoices.length}
              <div class="part-group">{t('Anzeige')}</div>
              {#each displayChoices as f}
                <label class="field choice-field">
                  <span>{f.label}</span>
                  <select bind:value={form.config[f.key]}>
                    {#each f.options || [] as o}<option value={o}>{t(o)}</option>{/each}
                  </select>
                  {#if f.help}<span class="help">{f.help}</span>{/if}
                </label>
              {/each}
            {/if}
            {#if displaySections.length}
              <div class="part-group">{t('Bereiche')}</div>
              {#each displaySections as f}
                <label class="check">
                  <input type="checkbox" checked={form.config[f.key] === 'true'} onchange={(e) => (form.config[f.key] = e.currentTarget.checked ? 'true' : '')} />
                  {f.label}
                </label>
              {/each}
              <span class="help">{t('Ohne Haken zeigt die Kachel alle Bereiche.')}</span>
            {/if}
            <div class="part-group">
              {t('Werte')}
              <button type="button" class="ghost small" onclick={loadParts} disabled={partsLoading}>{partsLoading ? t('Lade …') : t('Neu laden')}</button>
            </div>
            {#if partsError}
              <div class="help bad">{partsError}</div>
            {:else if parts && !parts.length}
              <div class="help">{t('Der Dienst liefert gerade keine Werte.')}</div>
            {:else if parts}
              {#each parts as p (p.key)}
                <label class="check part">
                  <input type="checkbox" checked={!form.hide.includes(p.key)} onchange={(e) => togglePart(p.key, e.currentTarget.checked)} />
                  <span class:section={p.section}>{p.label}</span>
                  {#if p.value}<span class="pval">{p.value}</span>{/if}
                  {#if !p.section && /^\s*[-+]?\d/.test(p.value || '') && form.integration !== 'datasource'}
                    <button type="button" class="ghost rec" class:on={recording(p.key)} aria-pressed={recording(p.key)}
                      title={recording(p.key) ? t('Verlauf wird aufgezeichnet – klicken zum Beenden') : t('Verlauf aufzeichnen: Heimdeck merkt sich den Wert alle 5 Minuten und zeigt ihn als Diagramm')}
                      onclick={(e) => { e.preventDefault(); toggleRec(p.key); }}><Sym n="verlauf" /></button>
                  {/if}
                </label>
              {/each}
              {#each hiddenElsewhere as k (k)}
                <label class="check part">
                  <input type="checkbox" checked={false} onchange={() => togglePart(k, true)} />
                  <span class="muted">{k.startsWith('#') ? t('Abschnitt') : k} – {t('gerade nicht geliefert')}</span>
                </label>
              {/each}
            {:else if !partsLoading}
              <div class="help">{t('Adresse und Zugangsdaten eintragen, dann zeigt Heimdeck hier, was der Dienst liefert.')}</div>
            {/if}
          </details>
        {/if}
      {/if}
      <label class="check"><input type="checkbox" bind:checked={form.monitor} /> {t('Online-Status prüfen und anzeigen')}</label>
      {#if form.monitor && form.externalUrl?.trim()}
        <label class="check indent"><input type="checkbox" bind:checked={form.monitorExternal} /> {t('Auch die öffentliche Adresse prüfen')}</label>
      {/if}

      <button type="button" class="ghost small more" onclick={() => (advanced = !advanced)}><Sym n={advanced ? 'unten' : 'rechts'} /> {t('Weitere Optionen')}</button>
      {#if advanced}
        <div class="advanced">
          <div class="grid2">
            <label class="field">
              <span>{t('Icon')}</span>
              <div class="row">
                <Icon icon={form.icon} name={form.name} size={34} /><input bind:value={form.icon} placeholder={t('z. B. radarr oder eine Bild-Adresse')} />
                <button type="button" class="small" title={t('Eigenes Bild hochladen')} aria-label={t('Eigenes Bild hochladen')} disabled={iconUploading} onclick={() => iconFile.click()}>{#if iconUploading}…{:else}<Sym n="hochladen" />{/if}</button>
                <input type="file" accept="image/*" hidden bind:this={iconFile} onchange={uploadIcon} />
              </div>
              <span class="help">{t('Name aus')} <a href="https://dashboardicons.com" target="_blank" rel="noopener noreferrer">dashboardicons.com</a>, {t('Bild-Adresse')} – <SymText text={t('oder mit ⬆ ein eigenes Bild hochladen.')} /></span>
            </label>
            <label class="field"><span>{t('Beschreibung')}</span><input bind:value={form.description} placeholder={t('z. B. Filme')} /></label>
          </div>
          <label class="field">
            <span>{t('Interne Adresse (optional)')}</span>
            <input bind:value={form.apiUrl} placeholder="http://radarr:7878" />
            <span class="help">{t('Falls das Dashboard den Dienst anders erreicht als dein Browser – z. B. über den Containernamen im selben Docker-Netzwerk.')}</span>
          </label>
          <label class="check"><input type="checkbox" bind:checked={form.insecure} /> {t('Zertifikat nicht prüfen (selbstsignierte HTTPS-Zertifikate)')}</label>
          <!-- A side option, folded away: on phones the tile can open the service's app. -->
          <details class="setup app" open={!!(form.appAndroid || form.appIos)}>
            <summary><Sym n="handy" /> {t('Auf dem Handy die App öffnen')} <span class="muted">({t('optional')})</span></summary>
            <span class="help">{t('Auf dem Handy öffnet ein Tipp auf die Kachel dann die App statt der Webseite. Am Computer bleibt alles wie gehabt.')}</span>
            <label class="field">
              <span>Android</span>
              <div class="row">
                <input bind:value={form.appAndroid} oninput={() => (appTest = '')} list="android-apps" placeholder={t('z. B. {pkg}', { pkg: 'dev.jdtech.jellyfin' })} spellcheck="false" autocomplete="off" autocapitalize="off" />
                {#if app?.android && form.appAndroid !== app.android}
                  <button type="button" class="small" onclick={() => { form.appAndroid = app.android; appTest = ''; }}>{t('{app}-App', { app: app.name })}</button>
                {/if}
                {#if platform === 'android' && form.appAndroid.trim()}
                  <button type="button" class="small" disabled={appTest === 'trying'} onclick={testApp}>{t('Testen')}</button>
                {/if}
              </div>
              <datalist id="android-apps">
                {#each ANDROID_APPS as a (a.android)}<option value={a.android}>{a.name}</option>{/each}
              </datalist>
              {#if appTest === 'ok'}
                <span class="help ok"><Sym n="haken" /> {t('Die App hat sich geöffnet.')}</span>
              {:else if appTest === 'failed'}
                <span class="help bad">{t('Die App hat sich nicht geöffnet. Entweder ist sie nicht installiert, der Paketname stimmt nicht – oder die App lässt sich nicht von einer Webseite aus öffnen. Dann öffnet die Kachel weiter die Webseite.')}</span>
              {/if}
              <span class="help">{t('Den Paketnamen der App eintragen – er steht in der Play-Store-Adresse hinter „id=“ (die ganze Adresse einfügen geht auch).')}</span>
              <span class="help"><Sym n="warnung" /> {t('Android lässt Webseiten nur Apps öffnen, die das erlauben – viele Apps tun das nicht. Dann öffnet die Kachel einfach weiter die Webseite; an Heimdeck liegt das nicht.')}{platform === 'android' ? ' ' + t('Mit „Testen“ siehst du sofort, ob es klappt.') : ' ' + t('Ob es klappt, kannst du im Editor auf dem Android-Handy mit „Testen“ prüfen.')}</span>
            </label>
            <label class="field">
              <span>iPhone / iPad</span>
              <div class="row">
                <input bind:value={form.appIos} placeholder="shortcuts://run-shortcut?name=…" spellcheck="false" autocomplete="off" />
                {#if app?.ios && form.appIos !== app.ios}
                  <button type="button" class="small" onclick={() => (form.appIos = app.ios)}>{t('{app}-App', { app: app.name })}</button>
                {:else if form.name.trim() && form.appIos !== shortcutLink(form.name)}
                  <button type="button" class="small" onclick={() => (form.appIos = shortcutLink(form.name))}>{t('Kurzbefehl')}</button>
                {/if}
              </div>
              <span class="help">{t('Die meisten Apps lassen sich auf dem iPhone nur über einen Kurzbefehl öffnen: In der Kurzbefehle-App einen neuen Kurzbefehl mit der Aktion „App öffnen“ anlegen und ihn genau wie die Kachel nennen. Beim ersten Mal fragt iOS nach.')}</span>
            </label>
          </details>
        </div>
      {/if}

      {#if test}
        <div class="test {test.ok ? 'pass' : 'fail'}">
          {#if test.ok}
            <Sym n="haken" /> {t('Verbindung erfolgreich')}{test.ms != null ? ` (${test.ms} ms)` : ''}
            {#if test.widget}<div class="preview"><Widget widget={test.widget} /></div>{/if}
          {:else}
            <Sym n="kreuz" /> {test.error}
          {/if}
        </div>
      {/if}
    </form>
  {/if}

  {#snippet footer()}
    {#if step === 'form'}
      {#if form.id}<button class="danger" onclick={remove}>{t('Löschen')}</button>{/if}
      <span class="spacer"></span>
      <button onclick={runTest} disabled={testing || (!form.url && !form.apiUrl && !def?.noUrl)}>{testing ? t('Teste …') : t('Verbindung testen')}</button>
      <button class="primary" type="submit" form="tile-form" disabled={saving}>{t('Speichern')}</button>
    {:else}
      <span class="help">{t("Nicht dabei? Einfach „Nur Link“ wählen – Status-Anzeige gibt es trotzdem.")}</span>
    {/if}
  {/snippet}
</Modal>

<style>
  .cat { font-size: 11.5px; text-transform: uppercase; letter-spacing: .06em; color: var(--muted); margin-bottom: -6px; }
  .picker { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 8px; }
  .pick { display: flex; flex-direction: column; align-items: center; gap: 6px; padding: 14px 8px; background: var(--surface-2); }
  .pick-name { font-size: 13.5px; text-align: center; }
  .tag { font-size: 10.5px; color: var(--accent-text); }
  /* The developer's own tools: a glowing frame, a "✨ New" badge and, on hover, a note with the project link. */
  .pick-wrap { position: relative; display: grid; }
  .pick-wrap .pick { width: 100%; }
  .own .pick { border-color: color-mix(in srgb, var(--accent) 60%, transparent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 14%, transparent); }
  .own-badge {
    position: absolute; top: -8px; right: -6px; padding: 2px 8px; border-radius: 999px; font-size: 11px; font-weight: 600; pointer-events: none;
    background: var(--accent); color: var(--on-accent, #fff); box-shadow: var(--shadow); animation: sparkle 2.4s ease-in-out infinite;
  }
  @keyframes sparkle { 50% { filter: brightness(1.25); transform: scale(1.06); } }
  @media (prefers-reduced-motion: reduce) { .own-badge { animation: none; } }
  /* The note stays while the pointer moves up to it: an invisible bridge closes
     the gap, and it only hides after a short delay. */
  .own-note {
    position: absolute; left: 50%; bottom: calc(100% + 8px); transform: translateX(-50%); z-index: 5; width: 230px;
    display: grid; gap: 6px; padding: 10px 12px; border-radius: var(--r-sm); font-size: 12.5px; line-height: 1.4;
    background: var(--surface-solid); border: 1px solid var(--border-strong); box-shadow: var(--shadow);
    opacity: 0; visibility: hidden; transition: opacity .15s .6s, visibility 0s .75s;
  }
  .own-note::after { content: ''; position: absolute; left: 0; right: 0; top: 100%; height: 12px; }
  .own-note a { color: var(--accent-text); font-weight: 600; }
  .own:hover .own-note, .own:focus-within .own-note { opacity: 1; visibility: visible; transition: opacity .15s, visibility 0s; }
  /* Touch screens have no hover: the link sits under the card instead. */
  @media (hover: none) {
    .own-note { position: static; transform: none; width: auto; display: grid; margin-top: 6px; box-shadow: none; opacity: 1; visibility: visible; }
  }
  .form { display: grid; gap: 14px; }
  .type { display: flex; gap: 12px; align-items: center; text-align: left; padding: 10px 12px; }
  .grow { flex: 1; min-width: 0; }
  /* align-items: start keeps both inputs of a row at the same height and line,
     even when only one of them has a help text below. */
  .grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; align-items: start; }
  .more { justify-self: start; color: var(--muted); padding-left: 0; }
  .advanced { display: grid; gap: 14px; padding: 12px; border: 1px solid var(--border); border-radius: var(--r-md); }
  .help a { color: var(--accent-text); }
  .check-help { display: block; margin: -4px 0 4px 26px; }
  textarea { width: 100%; resize: vertical; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12.5px; line-height: 1.5; }
  .setup { background: var(--surface-2); border-radius: var(--r-md); padding: 10px 14px; font-size: 13.5px; }
  .setup summary { cursor: pointer; font-weight: 600; }
  .setup ol { margin: 8px 0 2px; padding-left: 20px; display: grid; gap: 6px; color: var(--muted); }
  .row { display: flex; gap: 8px; align-items: center; }
  .row input { flex: 1; min-width: 0; }
  .chooser { display: grid; gap: 8px; margin-top: -6px; padding: 10px; border: 1px solid var(--border); border-radius: var(--r-md); }
  .choices { max-height: 280px; overflow: auto; display: grid; gap: 2px; }
  .parts { display: grid; gap: 8px; }
  .parts[open] summary { margin-bottom: 4px; }
  .example { display: block; font-size: 12px; padding: 6px 8px; border-radius: var(--r-xs); background: var(--surface-2); overflow-x: auto; white-space: nowrap; }
  .choice-field { max-width: 260px; }
  .part-group { display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600; text-transform: uppercase; letter-spacing: .06em; color: var(--muted); margin-top: 6px; }
  .part { display: flex; align-items: center; gap: 8px; }
  .part .section { font-style: italic; }
  .rec { padding: 2px 6px; font-size: 13px; opacity: .45; filter: grayscale(1); }
  .rec.on { opacity: 1; filter: none; border-color: var(--accent); }
  .pval { margin-left: auto; font-size: 12.5px; color: var(--muted); font-variant-numeric: tabular-nums; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 45%; }
  .entries { display: grid; gap: 6px; margin-top: -6px; }
  .entry { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto; gap: 8px; align-items: center; }
  .eid { font-size: 12px; color: var(--muted); font-family: ui-monospace, monospace; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  @media (max-width: 520px) { .entry { grid-template-columns: minmax(0, 1fr) auto; } .eid { grid-row: 2; grid-column: 1 / -1; } }
  .choices.dim { opacity: .6; }
  .cgroup { font-size: 11px; text-transform: uppercase; letter-spacing: .06em; color: var(--muted); margin: 6px 0 2px; }
  .choice { display: flex; gap: 10px; align-items: center; padding: 5px 6px; border-radius: var(--r-xs); cursor: pointer; font-size: 13.5px; }
  .choice:hover { background: var(--surface-2); }
  .cname { flex: 1; min-width: 0; display: grid; }
  .cname > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .cid { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 11.5px; color: var(--muted); }
  .cval { color: var(--muted); font-size: 12.5px; white-space: nowrap; }
  .bad { color: var(--bad-text); }
  .help.ok { color: var(--ok-text); }
  .app .row { flex-wrap: wrap; }
  .app .row input { min-width: 180px; }
  .test { padding: 12px; border-radius: var(--r-md); font-size: 14px; }
  .pass { background: color-mix(in srgb, var(--ok) 12%, transparent); color: var(--ok-text); }
  .fail { background: color-mix(in srgb, var(--bad) 12%, transparent); color: var(--bad-text); }
  .preview { margin-top: 10px; color: var(--text); }
  @media (max-width: 520px) { .grid2 { grid-template-columns: 1fr; } }
  .check.indent { margin: -6px 0 0 26px; font-size: 13.5px; }
</style>
